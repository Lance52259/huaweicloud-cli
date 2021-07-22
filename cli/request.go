// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "bytes"
    "crypto/tls"
    "encoding/xml"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "mime/multipart"
    "net"
    "net/http"
    "net/http/cookiejar"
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

    client, err := buildHttpClient(TimeoutMap[config.ReadTimeout], TimeoutMap[config.ConnectTimeout])
    if err != nil {
        return nil, util.CliError.FormatError(err.Error())
    }
    request.Header.Add(userAgentKey, fmt.Sprintf(userAgentValue, config.GetVersion(), runtime.GOOS, runtime.GOARCH))
    for i := 0; i < retryCount+1; i++ {
        response, err := client.Do(request)
        if err != nil {
            if strings.Contains(err.Error(), "No connection") || strings.Contains(err.Error(), "i/o timeout") {
                continue
            } else if strings.Contains(err.Error(), "Client.Timeout") {
                return response, util.UseError.FormatError(util.GetMessage(util.MSG_READ_TIMEOUT_TIP))
            } else {
                return response, util.OpenApiError.FormatError(err)
            }
        } else if response != nil && isConnectError(response.StatusCode) {
            if i < retryCount {
                continue
            }
            if isTargetApi {
                return nil, util.OpenApiError.FormatError(util.GetMessageWithThreeParam(util.MSG_SERVICE_RETRY_ERROR,
                    strconv.Itoa(i+1), strconv.Itoa(i), response.Status))
            }
        }
        return response, nil
    }
    if isTargetApi {
        return nil, util.OpenApiError.FormatError(util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_RETRY_ERROR,
            strconv.Itoa(retryCount+1), strconv.Itoa(retryCount)))
    }
    return nil, util.OpenApiError.FormatError(util.GetMessage(util.MSG_CONNECT_TIMEOUT_ERROR))
}

func buildHttpClient(readTimeout, connectTimeout time.Duration) (*http.Client, error) {
    jar, err := cookiejar.New(nil)
    if err != nil {
        return nil, err
    }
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
        Jar: jar,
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
    return client, nil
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
        result, err := assembleJsonInputParams(ctx.jsonInput.Path)
        if err != nil {
            return err
        }
        ctx.pathParams = result
    }
    if err := ctx.buildPathParams(cliRequest, templateCtx); err != nil {
        return err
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

func assembleJsonInputParams(params map[string]interface{}) ([]string, error) {
    var result []string
    for key, value := range params {
        arrayParam, ok := value.([]interface{})
        if !ok {
            val, err := util.InterfaceToString(key, value)
            if err != nil {
                return nil, err
            }
            result = append(result, fmt.Sprintf("--%s=%s", key, val))
            continue
        }
        for i, v := range arrayParam {
            val, err := util.InterfaceToString(key, v)
            if err != nil {
                return nil, err
            }
            result = append(result, fmt.Sprintf("--%s.%v=%s", key, i+1, val))
        }
    }
    return result, nil
}

func (ctx *Context) buildQuery(cliRequest *meta.CLIRequest) error {
    if ctx.jsonInput != nil && ctx.jsonInput.Query != nil {
        result, err := assembleJsonInputParams(ctx.jsonInput.Query)
        if err != nil {
            return err
        }
        ctx.queryParams = result
    }
    queryStr, err := ctx.getRequestQuery()
    if err != nil {
        return err
    }

    if len(queryStr) == 0 {
        return nil
    }

    cliRequest.Query = "?" + queryStr[1:]
    return nil
}

func buildHeader(headers []string, addHeader func(string)) {
    headerLen := len(headers)
    for index := 0; index < headerLen; index++ {
        addHeader(headers[index])
    }
}

func buildCookie(cookies []string, r *http.Request) {
    for _, cookie := range cookies {
        cookieKey, cookieValue := getParamDetail(cookie)
        r.AddCookie(&http.Cookie{Name: cookieKey, Value: cookieValue, HttpOnly: true})
    }
}

func buildBody(bodyParams []string, bodyTemplate map[string]interface{}) (map[string]interface{}, error) {
    var tempParams []string
    for index := 0; index < len(bodyParams); index++ {
        tempParam := util.ParamPrefix + addBodyPrefix(bodyParams[index][2:])
        tempParams = append(tempParams, tempParam)
    }

    targetBody, err := buildBodyInner(tempParams, bodyTemplate)
    if err != nil {
        return nil, err
    }
    if bodyMap, ok := targetBody.(map[string]interface{}); ok {
        return bodyMap, nil
    }
    util.CLIDebug("The target request body is not a map.")
    return nil, util.CliError.FormatError(util.GetMessage(util.MSG_META_BODY_STR_PARSE_FAILED_ERROR))
}

func (ctx *Context) getRequestQuery() (string, error) {
    var result string
    var queryStr string
    for _, v := range ctx.command.definition.Params {
        if v.Position != paramPositionQuery {
            continue
        }
        if len(ctx.queryParams) <= 0 && v.Required && !isInParamWhitelist(v, ctx.command.serviceCategory) {
            return util.NullString, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, v.ParamName))
        }
        if paramTypeIsItem(v.ParamType) {
            queryStr = ctx.assembleQueryArrayParam(v)
        } else {
            queryStr = ctx.assembleQueryBasicParam(v)
        }
        if len(queryStr) <= 0 && v.Required && !isInParamWhitelist(v, ctx.command.serviceCategory) {
            return util.NullString, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, v.ParamName))
        }
        result += queryStr
    }
    return result, nil
}

func (ctx *Context) assembleQueryArrayParam(v meta.InnerParam) string {
    isSpecialArray := (v.Style == util.SwaggerThreeFormStyle && !v.Explode) || v.CollectionFormat == util.CollectionFormatCSV
    return ctx.assembleSpecialsQueryArrayParams(v, isSpecialArray)
}

func (ctx *Context) assembleQueryBasicParam(v meta.InnerParam) string {
    var queryStr string
    for _, param := range ctx.queryParams {
        paramKey, paramValue := getParamDetail(param)
        if paramKey == v.ParamName {
            queryStr += addSign + paramKey + util.EqualSign + paramValue
            break
        }
    }
    return queryStr
}

func (ctx *Context) assembleSpecialsQueryArrayParams(v meta.InnerParam, isSpecialArray bool) string {
    var queryStr string
    isSpecialsFlag := false
    for _, param := range ctx.queryParams {
        paramKey, paramValue := getParamDetail(param)
        tempKey := replaceLastDigits(paramKey)
        if v.ParamName == tempKey {
            if isSpecialArray {
                queryStr += paramValue + util.Comma
                isSpecialsFlag = true
                continue
            }
            queryStr += addSign + strings.TrimSuffix(v.ParamName, util.ArraySuffx) + util.EqualSign + paramValue
        }
    }
    if isSpecialsFlag && len(queryStr) > 0 {
        queryStr = addSign + strings.TrimSuffix(v.ParamName, util.ArraySuffx) + util.EqualSign + strings.TrimSuffix(queryStr, util.Comma)
    }
    return queryStr
}

func (ctx *Context) buildRequestBody(cliRequest *meta.CLIRequest) (err error) {
    if ctx.jsonInput != nil && ctx.jsonInput.Body != nil {
        cliRequest.Body, err = util.ConvertMapToJsonStr(ctx.jsonInput.Body)
        if err != nil {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_JSON_PARSE_FAILED_ERROR, err.Error()))
        }

        return
    }

    requestBody, err := getRequestTemplateBody(ctx.command.definition)
    if err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_REQUEST_BODY_PARSE_ERROR, err.Error()))
    }

    if requestBody == nil {
        return
    }

    cliRequest.BodyMap, err = buildBody(ctx.bodyParams, requestBody)
    if err != nil {
        return err
    }
    if strings.Contains(cliRequest.ContentType, xmlContentType) {
        if bodyMap, ok := cliRequest.BodyMap[paramPositionBody].(map[string]interface{}); ok {
            cliRequest.Body, err = xml.MarshalIndent(ApiRequestBodyMap(bodyMap), util.NullString, util.Tabs)
        } else if bodyMap, ok := cliRequest.BodyMap[paramPositionBody].([]interface{}); ok {
            cliRequest.Body, err = xml.MarshalIndent(ApiRequestBodyItem(bodyMap), util.NullString, util.Tabs)
        } else {
            return util.CliError.FormatError(util.GetMessage(util.MSG_XML_REQUEST_BODY_PARSE_UNKNOW_BODY_TYPE_ERROR))
        }
    } else {
        cliRequest.Body, err = util.ConvertMapToJsonStr(cliRequest.BodyMap[paramPositionBody])
    }
    if err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_REQUEST_BODY_PARSE_ERROR, err.Error()))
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

    if err := ctx.buildFormDataParams(mpWriter); err != nil {
        return err
    }

    if err := mpWriter.Close(); err != nil {
        return util.CliError.FormatError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, util.NullString, err.Error()))
    }
    cliRequest.ContentType = mpWriter.FormDataContentType()
    cliRequest.Body = formDataBuff

    return nil
}

func (ctx *Context) buildFormDataParams(mpWriter *multipart.Writer) error {
    for _, param := range ctx.formData {
        paramKey, paramValue := getParamDetail(param)
        innerParam, err := getInnerParam(param)
        if err != nil {
            return util.UseError.FormatError(err)
        }

        if innerParam.ParamType != string(fileParamType) {
            if err = mpWriter.WriteField(paramKey, paramValue); err != nil {
                return util.CliError.FormatError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, paramKey, err.Error()))
            }
            continue
        }

        // 对文件名及文件大小进行校验
        realPath, err := util.CheckUploadFileSize(paramValue, paramKey, util.MaxUploadFileSize)
        if err != nil {
            return util.UseError.FormatError(err)
        }
        formFile, formFileErr := mpWriter.CreateFormFile(paramKey, filepath.Base(realPath))
        if formFileErr != nil {
            return util.CliError.FormatError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, paramKey, formFileErr.Error()))
        }
        file, fileErr := os.Open(realPath)
        if fileErr != nil {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_FILE_CANNOT_FIND_ERROR, paramKey))
        }

        if _, fileCopyErr := io.Copy(formFile, file); fileCopyErr != nil {
            _ = file.Close()
            return util.CliError.FormatError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, paramKey, fileCopyErr.Error()))
        }
        _ = file.Close()
    }
    return nil
}

// 以dry-run模式调用接口时打印当前request的信息
func buildRequestWhenDryRun(request *http.Request, preRequest *meta.CLIRequest, url string, write io.Writer) {
    util.WarnWrite(write, util.GetMessage(util.MSG_SKIP_INVOKE_IN_DRYRUN_MODE_TIP))
    fmt.Fprintf(write, "%s %s\n", request.Method, url)
    for k, v := range request.Header {
        if util.IsContainParam(k, authRequestHeader) {
            if len(v) == 1 {
                fmt.Fprintf(write, "%s%s %s\n", k, config.Colon, util.AnonymousString)
            } else {
                fmt.Fprintf(write, "%s%s %s\n", k, config.Colon, strings.TrimSuffix(strings.Repeat(util.AnonymousString+util.Semicolon, len(v)), util.Semicolon))
            }
        } else {
            fmt.Fprintf(write, "%s%s %s\n", k, config.Colon, strings.Join(v, util.Semicolon))
        }
    }
    if bodyStr, ok := preRequest.Body.(string); ok && len(bodyStr) > 0 {
        fmt.Println()
        util.PrintPrettyJson(bodyStr, write)
    } else if bodyStr, ok := preRequest.Body.([]uint8); ok && len(bodyStr) > 0 && strings.Contains(preRequest.ContentType, xmlContentType) {
        fmt.Println()
        fmt.Println(string(bodyStr))
    }
}

func (ctx *Context) buildHeader(cliRequest *meta.CLIRequest) error {
    if ctx.jsonInput != nil && ctx.jsonInput.Header != nil {
        result, err := assembleJsonInputParams(ctx.jsonInput.Header)
        if err != nil {
            return err
        }
        ctx.headerParams = result
    }
    return ctx.getRequestHeader(cliRequest)
}

func (ctx *Context) getRequestHeader(cliRequest *meta.CLIRequest) error {
    var err error
    for _, v := range ctx.command.definition.Params {
        if v.Position != paramPositionHeader {
            continue
        }
        if paramTypeIsItem(v.ParamType) {
            err = ctx.assembleHeaderArrayParam(v, cliRequest)
        } else {
            err = ctx.assembleHeaderBasicParam(v, cliRequest)
        }
        if err != nil {
            return err
        }
    }
    return nil
}

func (ctx *Context) assembleHeaderArrayParam(v meta.InnerParam, cliRequest *meta.CLIRequest) error {
    if len(v.Style) > 0 && len(v.CollectionFormat) == 0 {
        return ctx.assembleHeader(v, cliRequest, util.Comma)
    }
    return ctx.assembleHeader(v, cliRequest, util.CollectionFormat[v.CollectionFormat])
}

func (ctx *Context) assembleHeader(v meta.InnerParam, cliRequest *meta.CLIRequest, symbol string) error {
    headerArrayParam := util.ParamPrefix + strings.TrimSuffix(v.ParamName, util.ArraySuffx) + util.EqualSign
    flag := false
    for i := 0; i < len(ctx.headerParams); i++ {
        paramKey, paramValue := getParamDetail(ctx.headerParams[i])
        tempKey := replaceLastDigits(paramKey)
        if tempKey == v.ParamName {
            headerArrayParam += paramValue + symbol
            flag = true
        }
    }
    if flag {
        cliRequest.Headers = append(cliRequest.Headers, strings.TrimSuffix(headerArrayParam, symbol))
    }
    if !flag && v.Required && !isInParamWhitelist(v, ctx.command.serviceCategory) {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, v.ParamName))
    }
    return nil
}

func (ctx *Context) assembleHeaderBasicParam(v meta.InnerParam, cliRequest *meta.CLIRequest) error {
    isMissRequiredParams := true
    for i := 0; i < len(ctx.headerParams); i++ {
        paramKey, _ := getParamDetail(ctx.headerParams[i])
        if paramKey == v.ParamName {
            cliRequest.Headers = append(cliRequest.Headers, ctx.headerParams[i])
            isMissRequiredParams = false
            break
        }
    }
    if isMissRequiredParams && v.Required && !isInParamWhitelist(v, ctx.command.serviceCategory) {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, v.ParamName))
    }
    return nil
}

func (ctx *Context) buildPathParams(cliRequest *meta.CLIRequest, templateCtx map[string]string) error {
    for _, v := range ctx.command.definition.Params {
        if v.Position != paramPositionPath {
            continue
        }
        if paramTypeIsItem(v.ParamType) {
            ctx.assemblePathArrayParam(v, templateCtx)
        } else {
            ctx.assemblePathBasicParam(v, templateCtx)
        }
        if _, ok := templateCtx[strings.TrimSuffix(v.ParamName, util.ArraySuffx)]; !ok && v.Required && !isInParamWhitelist(v, ctx.command.serviceCategory) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, v.ParamName))
        }
    }
    return nil
}

func (ctx *Context) assemblePathArrayParam(v meta.InnerParam, templateCtx map[string]string) {
    if len(v.Style) > 0 && len(v.CollectionFormat) == 0 {
        ctx.assemblePathSwaggerThree(v, templateCtx)
    } else {
        ctx.assemblePathSwaggerTwo(v, templateCtx)
    }
}

func (ctx *Context) assemblePathBasicParam(v meta.InnerParam, templateCtx map[string]string) {
    for i := 0; i < len(ctx.pathParams); i++ {
        paramKey, paramValue := getParamDetail(ctx.pathParams[i])
        if paramKey == v.ParamName {
            if strings.EqualFold(ctx.command.service, obsServer) {
                paramValue = filepath.Base(paramValue)
            }
            templateCtx[v.ParamName] = paramValue
            break
        }
    }
}

func (ctx *Context) assemblePathSwaggerTwo(v meta.InnerParam, templateCtx map[string]string) {
    var headerArrayParam string
    for i := 0; i < len(ctx.pathParams); i++ {
        paramKey, paramValue := getParamDetail(ctx.pathParams[i])
        tempKey := replaceLastDigits(paramKey)
        if tempKey == v.ParamName {
            headerArrayParam += paramValue + util.CollectionFormat[v.CollectionFormat]
        }
    }
    if headerArrayParam != util.NullString {
        templateCtx[strings.TrimSuffix(v.ParamName, util.ArraySuffx)] = strings.TrimSuffix(headerArrayParam, util.CollectionFormat[v.CollectionFormat])
    }
}

func (ctx *Context) assemblePathSwaggerThree(v meta.InnerParam, templateCtx map[string]string) {
    var headerArrayParam string
    for i := 0; i < len(ctx.pathParams); i++ {
        paramKey, paramValue := getParamDetail(ctx.pathParams[i])
        tempKey := replaceLastDigits(paramKey)
        if tempKey != v.ParamName {
            continue
        }
        for key, val := range util.StyleMap {
            if v.Style == key {
                headerArrayParam += paramValue + val
            }
        }
        if v.Style == util.SwaggerThreeMatrixStyle && v.Explode {
            headerArrayParam += strings.TrimSuffix(tempKey, util.ArraySuffx) + util.EqualSign + paramValue + util.Semicolon
        }
        if v.Style == util.SwaggerThreeMatrixStyle && !v.Explode {
            headerArrayParam += paramValue + util.Comma
        }
    }
    if headerArrayParam == util.NullString {
        return
    }
    for key, val := range util.StyleMap {
        if v.Style == key {
            templateCtx[strings.TrimSuffix(v.ParamName, util.ArraySuffx)] = strings.TrimSuffix(headerArrayParam, val)
        }
    }

    if v.Style == util.SwaggerThreeMatrixStyle {
        if v.Explode {
            templateCtx[strings.TrimSuffix(v.ParamName, util.ArraySuffx)] = strings.TrimSuffix(headerArrayParam, util.Semicolon)
        } else {
            templateCtx[strings.TrimSuffix(v.ParamName, util.ArraySuffx)] = strings.TrimSuffix(v.ParamName, util.ArraySuffx) + util.EqualSign + strings.TrimSuffix(headerArrayParam, util.Comma)
        }
    }
}

// 将参数中最后一个字段为数组的索引转为模板中的N
func replaceLastDigits(srcString string) string {
    lastField := srcString[strings.LastIndex(srcString, util.Separator)+1:]
    if util.IsDigits(lastField) {
        return srcString[:strings.LastIndex(srcString, util.Separator)+1] + util.ParamArray
    }
    return srcString
}

func (ctx *Context) buildCookie(cliRequest *meta.CLIRequest) error {
    if ctx.jsonInput == nil || ctx.jsonInput.Cookie == nil {
        return ctx.getRequestCookie(cliRequest)
    } else {
        for cookieKey, cookieValue := range ctx.jsonInput.Cookie {
            val, err := util.InterfaceToString(cookieKey, cookieValue)
            if err != nil {
                return err
            }
            cliRequest.Cookie = append(cliRequest.Cookie, fmt.Sprintf("--%s=%s", cookieKey, val))
        }
    }
    return nil
}

func (ctx *Context) getRequestCookie(cliRequest *meta.CLIRequest) error {
    if len(ctx.cookieParams) <= 0 {
        return nil
    }
    for _, v := range ctx.command.definition.Params {
        if v.Position != paramPositionCookie {
            continue
        }
        if paramTypeIsItem(v.ParamType) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_UNKNOW_TYPE_ERROR, v.ParamName))
        }
        ctx.assembleCookieBasicParam(v, cliRequest)
    }
    return nil
}

func (ctx *Context) assembleCookieBasicParam(v meta.InnerParam, cliRequest *meta.CLIRequest) {
    for _, cookieValue := range ctx.cookieParams {
        paramKey, _ := getParamDetail(cookieValue)
        if paramKey == v.ParamName {
            cliRequest.Cookie = append(cliRequest.Cookie, cookieValue)
            break
        }
    }
}

// 给path中的变量赋值
func assignmentToPath(source string, context map[string]string) string {
    for key, value := range context {
        if strings.Contains(source, "{{"+key+"}}") {
            source = strings.Replace(source, "{{"+key+"}}", value, -1)
        }
    }
    return source
}

func isPathValid(path string) error {
    split := strings.Split(path, "{{")
    if len(split) <= 1 {
        if strings.Contains(path, "{") {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARSE_PATH_FAILED_ERROR, path))
        }
        return nil
    }
    key := strings.Split(split[1], "}}")
    if len(key) > 1 {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, key[0]))
    }
    return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARSE_PATH_FAILED_ERROR, path))
}
