// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "bytes"
    "crypto/tls"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "mime/multipart"
    "net"
    "net/http"
    "os"
    "path/filepath"
    "runtime"
    "strconv"
    "strings"
    "time"
)

func sendRequest(request *http.Request, retryCount int) (*http.Response, error) {
    var isTargetApi bool
    if retryCount != -1 {
        isTargetApi = true
    } else {
        retryCount = 0
    }

    client := buildHttpClient(TimeoutMap[config.ReadTimeout], TimeoutMap[config.ConnectTimeout])
    request.Header.Add(userAgentKey, fmt.Sprintf(userAgentValue, config.GetVersion(), runtime.GOOS, runtime.GOARCH))
    for i := 0; i < retryCount+1; i++ {
        response, err := client.Do(request)
        if err != nil {
            if strings.Contains(err.Error(), "No connection") || strings.Contains(err.Error(), "i/o timeout") {
                continue
            } else if strings.Contains(err.Error(), "Client.Timeout") {
                return response, util.UseError.FomatError(util.GetMessage(util.MSG_READ_TIMEOUT_TIP))
            } else {
                return response, util.OpenApiError.FomatError(err)
            }
        } else if response != nil && isConnectError(response.StatusCode) {
            if i < retryCount {
                continue
            }
            if isTargetApi {
                return nil, util.OpenApiError.FomatError(util.GetMessageWithThreeParam(util.MSG_SERVICE_RETRY_ERROR,
                    strconv.Itoa(i+1), strconv.Itoa(i), response.Status))
            }
        }
        return response, nil
    }
    if isTargetApi {
        return nil, util.OpenApiError.FomatError(util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_RETRY_ERROR,
            strconv.Itoa(retryCount+1), strconv.Itoa(retryCount)))
    }
    return nil, util.OpenApiError.FomatError(util.GetMessage(util.MSG_CONNECT_TIMEOUT_ERROR))
}

func buildHttpClient(readTimeout, connectTimeout time.Duration) *http.Client {
    client := &http.Client{
        // 指定此客户端请求的时间限制。超时包括连接时间、任何重定向和读取响应正文。零表示没有超时
        Timeout: readTimeout,
        Transport: &http.Transport{
            Proxy: http.ProxyFromEnvironment,
            DialContext: (&net.Dialer{
                // 拨号等待连接完成的最大时间，零表示没有超时
                Timeout: connectTimeout,
                // 指定活动网络连接的保活探测间隔。如果为零，则使用默认值（当前为15秒）发送保活探测（如果协议和操作系统支持）。
                KeepAlive: 30 * time.Second,
                DualStack: true,
            }).DialContext,
            ForceAttemptHTTP2: true,
            MaxIdleConns:      100,
            // 空闲（保持活动）连接在关闭它之前保持空闲的最长时间。
            IdleConnTimeout: 90 * time.Second,
            // 等待TLS握手的最大时长，零表示没有超时
            TLSHandshakeTimeout: 10 * time.Second,
            // 指定在请求具有“Expect: 100-continue”标头时，在完全写入请求标头后等待服务器的第一个响应标头的时间量。零表示没有超时，并导致立即发送正文，而无需等待服务器批准。此时间不包括发送请求头的时间。
            ExpectContinueTimeout: 1 * time.Second,
            TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12, MaxVersion: tls.VersionTLS13},
        },
    }

    if InnerRequestFlag {
        client = &http.Client{
            Timeout: readTimeout,
            Transport: &http.Transport{
                DialContext: (&net.Dialer{
                    // 拨号等待连接完成的最大时间，零表示没有超时
                    Timeout: connectTimeout,
                }).DialContext,
                TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
            },
        }
    }
    return client
}

func buildRequest(endpoint string, path string, mode meta.AuthMode) *meta.CLIRequest {
    cliRequest := new(meta.CLIRequest)
    cliRequest.Method = getMethod
    cliRequest.Scheme = tagHttps
    cliRequest.Host = endpoint
    cliRequest.Path = path
    cliRequest.AuthMode = mode
    return cliRequest
}

func (ctx *Context) buildHost(cliRequest *meta.CLIRequest) {
    if !strings.EqualFold(obsServer, ctx.command.service) {
        return
    }
    bucket := getItemValueByName(ctx.headerParams, util.HeaderHost)
    if len(bucket) > 0 {
        strArr := strings.Split(bucket, util.Separator)
        if util.IsSelfDefHost(bucket) {
            cliRequest.Host = strArr[0]
            return
        }
        cliRequest.Host = strArr[0] + util.Separator + cliRequest.Host
    }
}

func (ctx *Context) buildPath(cliRequest *meta.CLIRequest) error {
    if !strings.Contains(cliRequest.Path, "{{") {
        return nil
    }
    templateCtx := make(map[string]string, 10)
    if ctx.jsonInput != nil && ctx.jsonInput.Path != nil {
        templateCtx = ctx.jsonInput.Path
    } else {
        for index := 0; index < len(ctx.pathParams); index++ {
            param := ctx.pathParams[index]
            paramKey, paramValue := getParamDetail(param)
            if strings.EqualFold(ctx.command.service, obsServer) {
                paramValue = filepath.Base(paramValue)
            }
            templateCtx[paramKey] = paramValue
        }
    }

    // 使用用户输入的project-id或配置文件中的project_id处理路径中的{{project_id}}参数
    if strings.Contains(cliRequest.Path, "{{project_id}}") && config.IsKeyEmpty(templateCtx, userProjectId) {
        if isSpecialCategory(ctx.command.serviceCategory) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, userProjectId))
        }
        // token模式、用户名密码模式调用时，在生成token或切换token的过程中生成projectId，所以在此处获取
        if len(ctx.profile.ProjectId) == 0 && ctx.profile.AuthMode == meta.XAuthToken {
            setProjectIdByRemote(ctx.profile)
        }
        if len(ctx.profile.ProjectId) == 0 {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, userProjectId))
        }
        templateCtx[userProjectId] = ctx.profile.ProjectId
    }

    // 使用用户输入的domain-id或配置文件中的domain_id处理路径中的{{domain_id}}参数
    if strings.Contains(cliRequest.Path, "{{domain_id}}") && config.IsKeyEmpty(templateCtx, userDomainId) {
        if len(ctx.profile.DomainId) == 0 {
            setDomainIdByRemote(ctx.profile)
            if len(ctx.profile.DomainId) == 0 {
                return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, userDomainId))
            }
        }
        templateCtx[userDomainId] = ctx.profile.DomainId
    }

    cliRequest.Path = assignmentToPath(cliRequest.Path, templateCtx)

    return isPathValid(cliRequest.Path)
}

func (ctx *Context) buildQuery(cliRequest *meta.CLIRequest) error {
    var queryStr string

    if ctx.jsonInput != nil && ctx.jsonInput.Query != nil {
        for queryKey, queryValue := range ctx.jsonInput.Query {
            // json中 数据类型有数字 字符串 布尔 Null(匹配字符串转成空字符串"") 数组 和 对象(json对象)
            // query我们这里不支持复杂对象
            queryStrTemp, err := addQueryParameters(queryKey, queryValue)
            if err != nil {
                return err
            }
            queryStr += queryStrTemp
        }
    } else {
        for index := 0; index < len(ctx.queryParams); index++ {
            param := ctx.queryParams[index]
            paramKey, paramValue := getParamDetail(param)
            queryStr += addSign + paramKey + util.EqualSign + paramValue
        }
    }

    if len(queryStr) == 0 {
        return nil
    }

    cliRequest.Query = "?" + queryStr[1:]
    return nil
}

func (ctx *Context) buildRequestBody(cliRequest *meta.CLIRequest) (err error) {
    if ctx.jsonInput != nil && ctx.jsonInput.Body != nil {
        cliRequest.Body, err = util.ConvertMapToJsonStr(ctx.jsonInput.Body)
        if err != nil {
            return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_PARAM_JSON_PARSE_FAILED_ERROR, err.Error()))
        }

        return
    }

    requestBody, err := getRequestTemplateBody(ctx.command.definition)
    if err != nil {
        return util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_REQUEST_BODY_PARSE_ERROR, err.Error()))
    }

    if requestBody == nil {
        return
    }

    cliRequest.BodyMap, err = buildBody(ctx.bodyParams, requestBody)
    if err != nil {
        return err
    }

    cliRequest.Body, err = util.ConvertMapToJsonStr(cliRequest.BodyMap[paramPositionBody])
    if err != nil {
        return util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_REQUEST_BODY_PARSE_ERROR, err.Error()))
    }

    return
}

func (ctx *Context) buildFormData(cliRequest *meta.CLIRequest) error {
    // 解析jsonInput中的formData字段
    if ctx.jsonInput != nil && ctx.jsonInput.FormData != nil {
        ctx.formData = ctx.formData[0:0]
        for queryKey, queryValue := range ctx.jsonInput.FormData {
            ctx.formData = append(ctx.formData, util.ParamPrefix+queryKey+util.EqualSign+queryValue)
        }
    }
    if len(ctx.formData) == 0 {
        return nil
    }

    formDataBuff := &bytes.Buffer{}
    mpWriter := multipart.NewWriter(formDataBuff)

    for index := 0; index < len(ctx.formData); index++ {

        param := ctx.formData[index]
        paramKey, paramValue := getParamDetail(param)
        innerParam, err := getInnerParam(param)
        if err != nil {
            return util.UseError.FomatError(err)
        }

        if innerParam.ParamType != string(fileParamType) {
            err = mpWriter.WriteField(paramKey, paramValue)
            if err != nil {
                return util.CliError.FomatError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, paramKey, err.Error()))
            }
            continue
        }

        // 对文件名及文件大小进行校验
        realPath, err := util.CheckUploadFileSize(paramValue, paramKey, util.MaxUploadFileSize)
        if err != nil {
            return util.UseError.FomatError(err)
        }
        formFile, formFileErr := mpWriter.CreateFormFile(paramKey, filepath.Base(realPath))
        if formFileErr != nil {
            return util.CliError.FomatError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, paramKey, formFileErr.Error()))
        }
        file, fileErr := os.Open(realPath)
        if fileErr != nil {
            return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_PARAM_FILE_CANNOT_FIND_ERROR, paramKey))
        }

        _, fileCopyErr := io.Copy(formFile, file)
        if fileCopyErr != nil {
            _ = file.Close()
            return util.CliError.FomatError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, paramKey, fileCopyErr.Error()))
        }
        _ = file.Close()
    }
    err := mpWriter.Close()
    if err != nil {
        return util.CliError.FomatError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, util.NullString, err.Error()))
    }
    cliRequest.ContentType = mpWriter.FormDataContentType()
    cliRequest.Body = formDataBuff

    return nil
}

// 以dry-run模式调用接口时打印当前request的信息
func buildRequestWhenDryRun(request *http.Request, preRequest *meta.CLIRequest, url string, write io.Writer) {
    util.WarnWrite(write, util.GetMessage(util.MSG_SKIP_INVOKE_IN_DRYRUN_MODE_TIP))
    fmt.Fprintf(write, "%s %s\n", request.Method, url)
    for k, v := range request.Header {
        if util.IsContainParam(k, authRequestHeader) {
            fmt.Fprintf(write, "%s%s %s\n", k, config.Colon, util.AnonymousString)
        } else {
            fmt.Fprintf(write, "%s%s %s\n", k, config.Colon, strings.Join(v, config.Semicolon))
        }
    }
    if bodyStr, ok := preRequest.Body.(string); ok && bodyStr != util.NullString {
        fmt.Println()
        util.PrintPrettyJson(bodyStr, write)
    }
}

func (ctx *Context) getRequestHeader(cliRequest *meta.CLIRequest) {
    if ctx.jsonInput != nil && ctx.jsonInput.Header != nil {
        for headerKey, headerValue := range ctx.jsonInput.Header {
            cliRequest.Headers = append(cliRequest.Headers, util.ParamPrefix+headerKey+util.EqualSign+headerValue)
        }
    } else {
        cliRequest.Headers = ctx.headerParams
    }
}
