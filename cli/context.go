// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "bytes"
    "encoding/json"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "io/ioutil"
    "mime/multipart"
    "net/http"
    "os"
    "path/filepath"
    "sort"
    "strconv"
    "strings"
)

type Context struct {
    command      *Command
    inputParams  []string        // 参数列表字符串
    options      []string        // 选项列表字符串
    pathParams   []string        // 在path中的参数字符串
    bodyParams   []string        // 在body中的参数字符串
    queryParams  []string        // 在query中的参数字符串
    headerParams []string        // 在header中的参数字符串
    formData     []string        // 在formdata中的参数字符串
    authParams   []string        // use Anonymous profile
    jsonInput    *JsonInputMap   // 添加json 输入
    profile      *config.Profile // 当前配置
    Write        io.Writer
}

type JsonInputMap struct {
    Path     map[string]string      `json:"path"`     // 请求的query位置上的参数
    Query    map[string]interface{} `json:"query"`    // 请求的query位置上的参数
    Body     map[string]interface{} `json:"body"`     // 请求的body位置上的参数
    FormData map[string]string      `json:"formData"` // 请求的formData位置上的参数
    Header   map[string]string      `json:"header"`   // 请求的header位置上的参数
}

// 构建Context对象：处理参数存放位置和profile信息
func NewCLIContext(command *Command, inputParams []string, regionValue string) (*Context, error) {

    cliContext := &Context{command: command}

    err := cliContext.transformInputParams(inputParams)
    if err != nil {
        return nil, err
    }

    err = cliContext.setProfile(regionValue)
    if err != nil {
        return nil, err
    }

    // 是否需要赋值重试次数
    retryCountValue, retryCountKey := getReservedItemValueByName(inputParams, config.RetryCount)
    if len(retryCountValue) > 0 {
        retryCountInt, err := config.CheckRetryCount(retryCountKey, retryCountValue)
        if err != nil {
            return nil, util.UseError.FomatError(err)
        }
        cliContext.profile.RetryCount = retryCountInt
    }

    return cliContext, nil
}

func (ctx *Context) transformInputParams(inputParams []string) (err error) {
    // 入参转换为map,方便后续处理
    paramMap := parseInputParamToMap(inputParams)
    // parse params and options
    for paramKey, paramValue := range paramMap {
        cliReservedParam, nonCliReservedParam := checkIsReservedParam(paramKey)
        if cliReservedParam {
            if err := ctx.putParamToCtxByPosition(false, option, paramKey, util.ParamPrefix+paramKey+util.EqualSign+paramValue); err != nil {
                return err
            }
            continue
        }
        if nonCliReservedParam {
            if _, ok := paramMap[config.ReservedParamLib[paramKey]]; ok {
                // 同时存在cli-xx和xx参数时，xx参数默认为接口参数
                util.Warnln(util.GetMessageWithThreeParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIP, config.ReservedParamLib[paramKey], paramKey, config.ReservedParamLib[paramKey]))
                err = ctx.transformParam(paramKey, paramValue, true, true)
            } else {
                // 只存在xx参数时，xx为region时默认为接口参数（此时如果接口中确实有region，参数会放入接口中；如接口无region，参数会轮空），其他参数(如username...)默认为系统参数
                err = ctx.transformParam(paramKey, paramValue, true, paramKey == config.Region)
            }
        } else {
            err = ctx.transformParam(paramKey, paramValue, false, false)
        }

        if err != nil {
            return err
        }
    }

    if err := ctx.getInputJsonFile(); err != nil {
        return util.UseError.FomatError(err)
    }
    // 排序
    sort.Sort(UserParamSlice(ctx.bodyParams))
    return
}

// 按位置信息将参数放入ctx对象的指定位置
func (ctx *Context) putParamToCtxByPosition(both bool, paramPosition ParamPosition, paramKey, item string) error {
    if both || paramPosition == option || paramKey == userProjectId {
        if authParam, _ := isAuthParamWithCli(paramKey); authParam {
            ctx.authParams = append(ctx.authParams, item)
        } else {
            ctx.options = append(ctx.options, item)
        }
    }
    ctx.inputParams = append(ctx.inputParams, item)
    switch paramPosition {
    case body:
        ctx.bodyParams = append(ctx.bodyParams, item)
    case path:
        ctx.pathParams = append(ctx.pathParams, item)
    case query:
        ctx.queryParams = append(ctx.queryParams, item)
    case header:
        ctx.headerParams = append(ctx.headerParams, item)
    case formData:
        ctx.formData = append(ctx.formData, item)
    case option:
        return nil
    default:
        return util.CliError.FomatError(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_POSITION_ERROR, paramKey, string(paramPosition)))
    }
    return nil
}

// 判断入参是否与CLI预留权限参数重名: authParam 权限相关参数
func isAuthParamWithCli(input string) (authParam, authParamWithCli bool) {
    for _, authParam := range authReservedCommand {
        if input == authParam {
            return true, false
        }
        if input == config.ReservedParamLib[authParam] {
            return true, true
        }
    }
    return false, false
}

// 查看ctx.authParams的参数中是否有目标参数
func (ctx *Context) useAnonymousProfile(targetParam []string) bool {
    for index := 0; index < len(ctx.authParams); index++ {
        paramKey, _ := getParamDetail(ctx.authParams[index])
        for _, v := range targetParam {
            if paramKey == v || paramKey == config.ReservedParamLib[v] {
                return true
            }
        }
    }
    return false
}

// 校验入参是否缺少获取权限信息相关的参数
func (ctx *Context) useAnonymousParamCheck() []string {
    targetParamTemp := []string{config.UserName, config.Password, config.Domain}
    for _, v := range ctx.authParams {
        paramKey, _ := getParamDetail(v)
        for k, v := range targetParamTemp {
            if paramKey == v || paramKey == config.ReservedParamLib[v] {
                targetParamTemp = append(targetParamTemp[:k], targetParamTemp[k+1:]...)
                break
            }
        }
    }
    return targetParamTemp
}

func (ctx *Context) getInputJsonFile() error {
    inputFilePath, inputFileKey := getReservedItemValueByName(ctx.options, config.JsonInput)
    if inputFilePath == util.NullString {
        return nil
    }
    // 校验文件类型
    if !strings.HasSuffix(inputFilePath, meta.JsonSuffix) {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_INCORRECT_FILE_TYPE_ERROR, inputFileKey, meta.JsonSuffix))
    }
    realPath, err := util.CheckUploadFileSize(inputFilePath, inputFileKey, util.MaxMetadataFileSize)
    if err != nil {
        return err
    }
    jsonBytes, err := ioutil.ReadFile(realPath)
    if err != nil {
        if os.IsPermission(err) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_PARAM_FILE_PERMISSION_ERROR, inputFileKey))
        }
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, inputFileKey, err.Error()))
    }

    err = json.Unmarshal(jsonBytes, &ctx.jsonInput)
    if err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_JSONINPUT_FILE_PARSE_ERROR, inputFileKey))
    }
    // 校验jsonInput文件的格式是否正确
    if ctx.jsonInput.Query == nil && ctx.jsonInput.Header == nil && ctx.jsonInput.Body == nil && ctx.jsonInput.FormData == nil && ctx.jsonInput.Path == nil {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_JSONINPUT_FORMAT_ERROR, inputFileKey, supportJsonInputUrl))
    }
    return nil
}

// 从ctx.authParams获取AK,SK
func (ctx *Context) getAnonymousAKSK() (accessKey, secretKey string) {
    for index := 0; index < len(ctx.authParams); index++ {
        authParam := ctx.authParams[index]
        paramKey, paramValue := getParamDetail(authParam)
        if (accessKey == util.NullString && paramKey == config.AccessKey) || paramKey == config.AccessKeyWithCli {
            accessKey = paramValue
        } else if (secretKey == util.NullString && paramKey == config.SecretKey) || paramKey == config.SecretKeyWithCli {
            secretKey = paramValue
        }
    }
    return
}

// 设置profile信息
func (ctx *Context) setProfile(regionValue string) error {
    var err error
    tempProfile := &config.Profile{Region: regionValue}
    if ctx.command.hasProjectIdParam {
        projectIdKey, projectIdValue := ctx.getInputProjectId()
        if err = tempProfile.SetProjectId(projectIdKey, projectIdValue); err != nil {
            return util.UseError.FomatError(err)
        }
    }
    if ctx.command.hasDomainIdParam {
        domainIdKey, domainIdValue := ctx.getInputDomainId()
        if err = tempProfile.SetDomainId(domainIdKey, domainIdValue); err != nil {
            return util.UseError.FomatError(err)
        }
    }

    if ctx.useAnonymousProfile(AkSkAuthentication) {
        err = createAndSetAnonymousProfile(ctx, tempProfile)
    } else if ctx.useAnonymousProfile(UserAuthentication) {
        err = createAndSetUserProfile(ctx, tempProfile)
    } else {
        err = setProfileFromConfig(ctx, tempProfile)
    }
    return err
}

func (ctx *Context) getInputProjectId() (string, string) {
    // 从jsonInput获取project_id,project-id
    systemProjectIdKey, systemProjectIdValue := ctx.getJsonInputProjectId()
    if systemProjectIdValue != util.NullString {
        return systemProjectIdKey, systemProjectIdValue
    }
    // 从命令行获取project_id,project-id,cli-project-id
    for index := 0; index < len(ctx.authParams); index++ {
        projectIdKey, projectIdValue := getParamDetail(ctx.authParams[index])
        if ctx.command.hasProjectIdParam && projectIdKey == userProjectId {
            return projectIdKey, projectIdValue
        } else if projectIdKey == config.SystemProjectIdWithCli || (projectIdKey == config.SystemProjectId && systemProjectIdValue == util.NullString) {
            systemProjectIdKey = projectIdKey
            systemProjectIdValue = projectIdValue
        }
    }
    return systemProjectIdKey, systemProjectIdValue
}

func (ctx *Context) getJsonInputProjectId() (string, string) {
    var projectIdKey, projectIdValue string
    if ctx.jsonInput == nil || ctx.jsonInput.Path == nil {
        return projectIdKey, projectIdValue
    }
    for paramKey, paramValue := range ctx.jsonInput.Path {
        if paramKey == userProjectId {
            return paramKey, paramValue
        } else if paramKey == config.SystemProjectId {
            projectIdKey = paramKey
            projectIdValue = paramValue
        }
    }
    return projectIdKey, projectIdValue
}

func (ctx *Context) getInputDomainId() (string, string) {
    // 从jsonInput获取domain-id
    systemDomainIdValue := ctx.getJsonInputDomainId()
    if systemDomainIdValue != util.NullString {
        return systemDomainIdValue, config.DomainId
    }

    // 从命令行获取domain-id,cli-domain-id
    return getReservedItemValueByName(ctx.authParams, config.DomainId)
}

func (ctx *Context) getJsonInputDomainId() string {
    if ctx.jsonInput == nil || ctx.jsonInput.Path == nil {
        return util.NullString
    }
    for paramKey, paramValue := range ctx.jsonInput.Path {
        if paramKey == config.DomainId {
            return paramValue
        }
    }
    return util.NullString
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
        if isSpecialCategory(ctx.command.serviceCategory) || len(ctx.profile.ProjectId) == 0 {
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

// 拼接request的query参数；如果单个的key对应的是数组,遍历数组拼接query字符串
func addQueryParameters(queryKey string, values interface{}) (queryStr string, err error) {

    if v, ok := values.(string); ok {
        queryStr += addSign + queryKey + util.EqualSign + v
    } else if v, ok := values.(float64); ok {
        queryStr += addSign + queryKey + util.EqualSign + strconv.FormatFloat(v, 'f', -1, 64)
    } else if v, ok := values.(bool); ok {
        queryStr += addSign + queryKey + util.EqualSign + strconv.FormatBool(v)
    } else if arrayValue, ok := values.([]interface{}); ok {
        for _, value := range arrayValue {
            if _, ok := value.([]interface{}); ok {
                // 参数不能出现数组嵌套
                return queryStr, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_UNKNOW_TYPE_ERROR, queryKey))
            }
            paramStr, err := addQueryParameters(queryKey, value)
            if err != nil {
                return queryStr, err
            }
            queryStr += paramStr
        }
    } else {
        return queryStr, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_UNKNOW_TYPE_ERROR, queryKey))
    }

    return queryStr, nil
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

    if 0 == len(queryStr) {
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

func (ctx *Context) getRequestHeader(cliRequest *meta.CLIRequest) {
    if ctx.jsonInput != nil && ctx.jsonInput.Header != nil {
        for headerKey, headerValue := range ctx.jsonInput.Header {
            cliRequest.Headers = append(cliRequest.Headers, util.ParamPrefix+headerKey+util.EqualSign+headerValue)
        }
    } else {
        cliRequest.Headers = ctx.headerParams
    }
}

func (ctx *Context) getAuthMode() meta.AuthMode {
    // obs服务只支持特定aksk模式
    if strings.EqualFold(obsServer, ctx.command.service) {
        return meta.ObsAkSk
    }
    return ctx.profile.AuthMode
}

func (ctx *Context) buildRequest(cliRequest *meta.CLIRequest) (err error) {
    ctx.buildHost(cliRequest)

    err = ctx.buildPath(cliRequest)
    if err != nil {
        return util.UseError.FomatError(err)
    }

    err = ctx.buildQuery(cliRequest)
    if err != nil {
        return util.UseError.FomatError(err)
    }
    err = ctx.buildRequestBody(cliRequest)
    if err != nil {
        return
    }

    err = ctx.buildFormData(cliRequest)
    if err != nil {
        return
    }

    ctx.getRequestHeader(cliRequest)

    cliRequest.Scheme = tagHttps
    authMode := ctx.getAuthMode()
    cliRequest.AuthMode = authMode
    if ctx.profile.AuthMode != meta.AkSk {
        return nil
    }

    if config.IsGlobalService {
        return ctx.addDomainIdHeader(cliRequest)
    }

    ctx.addProjectIdHeader(cliRequest)
    return nil
}

// 全局服务的AK/SK模式时，请求头添加 "X-Domain-Id"
func (ctx *Context) addDomainIdHeader(cliRequest *meta.CLIRequest) error {
    if len(ctx.authParams) > 0 {
        domainId, _ := getReservedItemValueByName(ctx.authParams, config.DomainId)
        if err := ctx.profile.SetDomainId(config.DomainId, domainId); err != nil {
            return util.UseError.FomatError(err)
        }
    }
    if ctx.profile.DomainId == util.NullString {
        setDomainIdByRemote(ctx.profile)
    }
    if ctx.profile.DomainId != util.NullString {
        cliRequest.Headers = append(cliRequest.Headers, util.ParamPrefix+xDomainId+util.EqualSign+ctx.profile.DomainId)
        return nil
    }
    return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_AKSK_GLOBAL_MUST_ERROR))
}

// 非全局服务的AK/SK模式时，请求头添加 "X-Project-Id"
func (ctx *Context) addProjectIdHeader(cliRequest *meta.CLIRequest) {
    if !ctx.command.hasProjectIdParam {
        setProjectIdByRemote(ctx.profile)
    }
    if ctx.profile.ProjectId != util.NullString {
        cliRequest.Headers = append(cliRequest.Headers, util.ParamPrefix+xProjectId+util.EqualSign+ctx.profile.ProjectId)
    }
}

func (ctx *Context) constructCLIRequest() (meta.CLIRequest, error) {
    var cliRequest meta.CLIRequest
    var err error
    cliRequest = ctx.command.definition.Request

    err = ctx.buildRequest(&cliRequest)

    return cliRequest, err
}

// 将cli输入参数转换为内部API可识别参数
// param为注入参数
// paramsLib 内存param集合
// optionLib 内部option集合
func (ctx *Context) transformParam(paramKey, paramValue string, isReservedParam, isInterfaceParam bool) error {
    var err error
    asOptionParam := false
    // 将参数中数组的索引转为模板中的[N]
    originParamKey := replaceDigits(paramKey)
    // 将参数放到ctx的对应位置
    for index := 0; index < len(ParamsLib); index++ {
        innerParam := ParamsLib[index]
        requireParam := innerParam.ParamName
        paramMach, containsParamObject := checkIsParamObject(requireParam, originParamKey)
        if !paramMach {
            continue
        }
        predictResult := isReservedParam && !isInterfaceParam
        // 当前参数与无cli前缀的CLI系统参数重名，且无法确定为接口参数时，需询问用户参数位置归属
        if checkNeedAskUser(requireParam, predictResult, containsParamObject) {
            var systemParam bool
            systemParam, _, asOptionParam, err = isInCustomizeBody(paramKey, paramValue, containsParamObject)
            if err != nil {
                return err
            }
            if systemParam {
                return ctx.putParamToCtxByPosition(asOptionParam, option, paramKey, util.ParamPrefix+paramKey+util.EqualSign+paramValue)
            }
        }
        if err = checkNotBodyParam(paramValue, innerParam); err != nil {
            return util.UseError.FomatError(err)
        }
        if !containsParamObject {
            tmpParamKey := resumeDigits(paramKey, innerParam.ParamName)
            tmpParamKey, err = transArrayQueryParam(tmpParamKey, paramValue, &innerParam)
            if err != nil {
                return util.UseError.FomatError(err)
            }
            return ctx.putParamToCtxByPosition(asOptionParam, ParamPosition(innerParam.Position), paramKey, util.ParamPrefix+tmpParamKey+util.EqualSign+paramValue)
        } else {
            return ctx.putParamToCtxByPosition(asOptionParam, ParamPosition(innerParam.Position), paramKey, util.ParamPrefix+paramKey+util.EqualSign+paramValue)
        }

    }
    if isInterfaceParam {
        // 接口参数中不存在当前系统参数的同名参数，且入参中有cli-xx和xx时，忽略当前参数
        return nil
    }
    if isReservedParam || paramKey == userProjectId {
        return ctx.putParamToCtxByPosition(asOptionParam, option, paramKey, util.ParamPrefix+paramKey+util.EqualSign+paramValue)
    }
    return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
}

// 证书处理：beta环境自动忽略证书
func SetInnerRequestFlag() {
    if strings.EqualFold(meta.EnvType, meta.BetaEnvironment) {
        InnerRequestFlag = true
    } else {
        InnerRequestFlag = false
    }
}

// 从切片中获取目标预留的OutPut相关CLI系统参数的值，有cli-xx时取cli-xx的值，没有cli-xx时取原预留系统参数的值，两者都有时提示用户cli-xx优先识别
// tableParam:0.output-rows的值; 1.output-cols的值; 2.output-num的值;
func getOutPutParamsFromSlice(paramSlice []string) (tableParam [3]string) {
    if len(paramSlice) == 0 {
        return
    }
    for _, inputParam := range paramSlice {
        paramKey, paramValue := getParamDetail(inputParam)
        for k, v := range config.ConfigureListParam {
            if paramKey == v {
                tableParam[k] = paramValue
            }
            if paramKey == config.ReservedParamLib[v] {
                tableParam[k] = paramValue
                break
            }
        }
    }
    return
}

// 检查当前入参是否是CLI系统参数
func checkIsReservedParam(targetParam string) (cliReservedParam, nonCliReservedParam bool) {
    for _, v := range config.ConflictReservedParamLib {
        if targetParam == v {
            return false, true
        }
        if targetParam == config.ReservedParamLib[v] {
            return true, false
        }
    }
    return false, false
}

// 校验当前参数是否是带{*}的参数且参数名匹配正确
func checkIsParamObject(requireParam, originParamKey string) (paramMach, containsParamObject bool) {
    if strings.Contains(requireParam, util.ParamObject) {
        return util.IsParameterMatchName(originParamKey, requireParam), true
    }
    return originParamKey == requireParam, false
}

// 判断当前参数是否需要询问用户参数位置信息
func checkNeedAskUser(requireParam string, predict, containsParamObject bool) bool {
    if containsParamObject {
        return requireParam == util.ParamObject && predict
    }
    return predict
}

// 从命令行中获取region和profile参数
// regionAndProfileValue索引位与对应的值: 0.cli-region的值;1.region的值;2.cli-profile的值;3.profile的值
func getRegionAndProfileValue(paramSlice []string) (regionAndProfileValue [4]string, regionIndex int) {
    regionIndex = config.IndexInitValue
    if len(paramSlice) == 0 {
        return
    }

    for index, inputParam := range paramSlice {
        paramKey, paramValue := getParamDetail(inputParam)
        if paramValue == util.NullString {
            continue
        }
        if paramKey == config.RegionWithCli {
            // 如果发现有cli-region,将regionIndex的值改为-2，作为标识
            regionAndProfileValue[0] = paramValue
            regionIndex = config.CliRegionMark
            return
        }
        if paramKey == config.Region {
            regionAndProfileValue[1] = paramValue
            regionIndex = index
        }
        if paramKey == config.ProfileFieldWithCli {
            regionAndProfileValue[2] = paramValue
        }
        if paramKey == config.ProfileField {
            regionAndProfileValue[3] = paramValue
        }
    }
    return
}

// 判断当前调用的接口是否是特殊接口
func isSpecialServiceApi(service, operation string) (isSpecialServerApi, isCustomizeBodyApi bool) {
    operate := service + util.RefSeparator + operation
    if util.IsContainParam(operate, regionConflictApi) {
        return true, false
    }
    if util.IsContainParam(operate, CustomizeBodyApi) {
        return true, true
    }
    return false, false
}

// 根据入参target名称从切片中获取相应参数，有cli-xxx的优先考虑cli-xxx
func getReservedItemValueByName(inputs []string, target string) (targetValue, targetKey string) {
    for index := 0; index < len(inputs); index++ {
        inputKey, inputValue := getParamDetail(inputs[index])
        if inputKey == config.ReservedParamLib[target] {
            return inputValue, inputKey
        } else if inputKey == target {
            targetValue = inputValue
            targetKey = inputKey
        }
    }
    return
}

// 参看当前参数是否包含在切片中或是否与切片中的参数加cli-前缀后重名,返回标准参数名（即无前缀参数名）
func isContainReservedParam(key string, param []string) string {
    for _, v := range param {
        if key == v || key == config.ReservedParamLib[v] {
            return v
        }
    }
    return util.NullString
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

func parseInputParamToMap(commandStr []string) map[string]string {
    paramMap := make(map[string]string)
    for i := 0; i < len(commandStr); i++ {
        paramKey, paramValue := getParamDetail(commandStr[i])
        if paramKey != util.NullString {
            paramMap[paramKey] = paramValue
        }
    }
    return paramMap
}
