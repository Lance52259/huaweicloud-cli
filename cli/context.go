package cli

import (
    "bytes"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "mime/multipart"
    "net/http"
    "os"
    "path/filepath"
    "sort"
    "strconv"
    "strings"
    "time"
)

type Context struct {
    command      *Command
    inputParams  []string // 参数列表字符串
    options      []string // 选项列表字符串
    pathParams   []string // 在path中的参数字符串
    bodyParams   []string // 在body中的参数字符串
    queryParams  []string // 在query中的参数字符串
    headerParams []string // 在header中的参数字符串
    formData     []string // 在formdata中的参数字符串
    authParams   []string // use Anonymous profile

    jsonInput map[string]interface{} // 添加json 输入
    profile   *config.Profile        // 当前配置

    region    string // 命令当前region
    projectId string // 操作的projectId

}

func (ctx *Context) transformInputParams(inputParams []string) (err error) {

    // parse params and options
    for index := 0; index < len(inputParams); index++ {

        if isNoValueParam(inputParams[index]) {
            continue
        }

        paramKey, paramValue := getParamDetail(inputParams[index])
        if isAuthParam(paramKey) {
            ctx.authParams = append(ctx.authParams, inputParams[index])
            continue
        }

        item, paramPosition, err := transformParam(paramKey, paramValue)
        if err != nil {
            return err
        }

        switch paramPosition {
        case BODY:
            ctx.bodyParams = append(ctx.bodyParams, item)
        case OPTION:
            ctx.options = append(ctx.options, item)
        case PATH:
            ctx.pathParams = append(ctx.pathParams, item)
        case QUERY:
            ctx.queryParams = append(ctx.queryParams, item)
        case HEADER:
            ctx.headerParams = append(ctx.headerParams, item)
        case FORM_DATA:
            ctx.formData = append(ctx.formData, item)
        default:
            return fmt.Errorf(util.GetMessage2(util.MSG_PARAM_INVALID_POSITION_ERROR, config.Language, item, string(paramPosition)))
        }
    }

    jsonInputMap, err := getInputJsonFile(inputParams)
    if err != nil {
        return err
    }

    sort.Strings(ctx.bodyParams)
    ctx.jsonInput = jsonInputMap
    ctx.inputParams = inputParams

    return
}

func (ctx *Context) useAnonymousProfile(targetParam []string) bool {
    for index := 0; index < len(ctx.authParams); index++ {
        paramKey, _ := getParamDetail(ctx.authParams[index])
        if util.IsContainParam(paramKey, targetParam) {
            return true
        }
    }

    return false
}

func (ctx *Context) useAnonymousParamCheck(targetParam []string) []string {

    targetParamTemp := targetParam
    for index := 0; index < len(ctx.authParams); index++ {
        paramKey, _ := getParamDetail(ctx.authParams[index])
        if contain, indexTemp := util.IsContainAndIndex(paramKey, targetParam); contain {
            targetParamTemp = append(targetParamTemp[:indexTemp], targetParamTemp[indexTemp+1:]...)
        }

    }

    return targetParamTemp
}

func (ctx *Context) getAnonymousAKSK() (string, string, string) {

    var accessKey, secretKey, domainId string
    for index := 0; index < len(ctx.authParams); index++ {
        authParam := ctx.authParams[index]
        paramKey, paramValue := getParamDetail(authParam)
        if strings.EqualFold(config.ACCESS_KEY, paramKey) {
            accessKey = paramValue
            continue
        }
        if config.IsGlobalService && strings.EqualFold(config.DOMAIN_ID, paramKey) {
            domainId = paramValue
            continue
        }
        if strings.EqualFold(config.SECRET_KEY, paramKey) {
            secretKey = paramValue
            continue
        }
    }

    return accessKey, secretKey, domainId
}

func (ctx *Context) getRegion() (string, error) {

    region := getValueFromOptions(config.REGION, ctx.options)

    // only support global endpoint
    if !strings.EqualFold(meta.EnvType, "beta") && isNormalGlobalService(ctx.command.service) {
        region = meta.GlobalRegion
    }

    // find profile
    if len(region) == 0 {
        region = ctx.profile.Region
        if len(region) == 0 {
            // support global endpoint
            if !strings.EqualFold(meta.EnvType, "beta") && isSpecialGlobalService(ctx.command.service) {
                region = meta.GlobalRegion
            } else {
                return "", fmt.Errorf(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIP, config.Language))
            }
        }
    }

    return region, nil
}

// there are three authentication ways.one is AK/SK input directly, the other is username/password,
// and the third is configuration profile
func (ctx *Context) setProfile() error {
    var err error

    // AK/SK can be entered using only anonymous profiles, and only AK/SK mode can be used
    if ctx.useAnonymousProfile(AkskAuthentication) {
        err = createAndSetAnonymousProfile(ctx)
    } else if ctx.useAnonymousProfile(UserAuthentication) {
        err = createAndSetUserProfile(ctx)
    } else {
        err = setProfileFromConfig(ctx)
    }

    return err
}

func (ctx *Context) buildHost(cliRequest *meta.CLIRequest) error {

    region, err := ctx.getRegion()
    if err != nil {
        return err
    }
    ctx.region = region

    endpoint, err := GetEndPoint(ctx.command.service, region, ctx.command.definition.GroupId)
    if err != nil {
        return err
    }

    if len(endpoint) == 0 {
        return fmt.Errorf(util.GetMessage2(util.MSG_PARAM_UNSUPPORT_REGION_ERROR, config.Language, ctx.command.service, region))
    }

    if strings.EqualFold(OBS_SERVER, ctx.command.service) {
        bucket := getItemValueByName(ctx.headerParams, "Host")
        if len(bucket) > 0 {
            strArr := strings.Split(bucket, ".")
            // self defined host
            if util.IsSelfDefHost(bucket) {
                cliRequest.Host = strArr[0]
                return nil
            }
            cliRequest.Host = strArr[0] + "."
        }
    }

    cliRequest.Host += endpoint
    util.CLIDebug("endpoint: " + endpoint)

    return nil
}

func getValueFromOptions(targetKey string, options []string) string {
    for index := 0; index < len(options); index++ {
        key, value := getParamDetail(options[index])
        if key == targetKey {
            return value
        }
    }
    return ""
}

func (ctx *Context) buildPath(cliRequest *meta.CLIRequest) error {

    // nothing to do
    if !strings.Contains(cliRequest.Path, "{{") {
        return nil
    }

    // find path
    var project string
    templateCtx := make(map[string]string, 10)
    for index := 0; index < len(ctx.pathParams); index++ {
        param := ctx.pathParams[index]
        paramKey, paramValue := getParamDetail(param)
        if strings.EqualFold(ctx.command.service, OBS_SERVER) {
            paramValue = filepath.Base(paramValue)
        }
        templateCtx[paramKey] = paramValue
        if strings.EqualFold(paramKey, PROJECT_ID) {
            project = paramValue
        }
    }

    // find jsonInput
    project = ctx.buildJsonInputPath(project, templateCtx)

    // find profile
    if strings.Contains(cliRequest.Path, "{{project_id}}") && (0 == len(templateCtx[PROJECT_ID])) {
        project = getValueFromOptions(config.PROJECT_ID, ctx.options)
        if len(project) != 0 {
            templateCtx[PROJECT_ID] = project
        } else {
            project = ctx.profile.ProjectId
            templateCtx[PROJECT_ID] = project
            if len(project) == 0 {
                return fmt.Errorf(util.GetMessage1(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.Language, PROJECT_ID))
            }
        }
    }

    // fill other filed
    ctx.projectId = project
    if ctx.jsonInput != nil {
        cliRequest.Path = util.Render(cliRequest.Path, ctx.jsonInput["path"])
    } else {
        cliRequest.Path = util.Render(cliRequest.Path, templateCtx)
    }
    return nil
}

func (ctx *Context) buildJsonInputPath(project string, templateCtx map[string]string) string {
    if project == config.NullString && ctx.jsonInput != nil {
        if projectPath, ok := ctx.jsonInput["path"].(map[string]interface{}); ok {
            for paramKey, paramValue := range projectPath {
                if projectStr, ok := paramValue.(string); ok && (strings.EqualFold(paramKey, PROJECT_ID) || strings.EqualFold(paramKey, config.PROJECT_ID)) {
                    projectPath[PROJECT_ID] = projectStr
                    templateCtx[PROJECT_ID] = projectStr
                    return projectStr
                }
            }
        }
    }
    return project
}

// 如果单个的key对应的是数组 遍历数组拼接query字符串
func addQueryParameters(queryKey string, values []interface{}) (queryStr string, err error) {
    for _, item := range values {
        if v, ok := item.(string); ok {
            queryStr += "&" + queryKey + "=" + v
        } else if v, ok := item.(float64); ok {
            queryStr += "&" + queryKey + "=" + strconv.FormatFloat(v, 'f', -1, 64)
        } else if v, ok := item.(bool); ok {
            queryStr += "&" + queryKey + "=" + strconv.FormatBool(v)
        } else {
            return queryStr, fmt.Errorf(util.GetMessage1(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR, config.Language, queryKey))
        }
    }
    return queryStr, nil
}

func (ctx *Context) buildQuery(cliRequest *meta.CLIRequest) (err error) {
    var queryStr string
    if nil != ctx.jsonInput {
        queryInput := ctx.jsonInput["query"]
        if queryParam, ok := queryInput.(map[string]interface{}); ok {
            for queryKey, queryValue := range queryParam {
                // json中 数据类型有数字 字符串 布尔 Null(匹配字符串转成空字符串"") 数组 和 对象(json对象)
                // query我们这里不支持复杂对象
                if strValue, ok := queryValue.(string); ok {
                    queryStr += "&" + queryKey + "=" + strValue
                } else if floatValue, ok := queryValue.(float64); ok {
                    queryStr += "&" + queryKey + "=" + strconv.FormatFloat(floatValue, 'f', -1, 64)
                } else if boolValue, ok := queryValue.(bool); ok {
                    queryStr += "&" + queryKey + "=" + strconv.FormatBool(boolValue)
                } else if arrayValue, ok := queryValue.([]interface{}); ok {
                    paramStr, err := addQueryParameters(queryKey, arrayValue)
                    if (err != nil) {
                        return err
                    }
                    queryStr += paramStr
                } else {
                    return fmt.Errorf(util.GetMessage1(util.MSG_PARAM_UNKNOW_TYPE_ERROR, config.Language, queryKey))
                }
            }
        }
    } else {
        for index := 0; index < len(ctx.queryParams); index++ {
            param := ctx.queryParams[index]
            paramKey, paramValue := getParamDetail(param)
            queryStr += "&" + paramKey + "=" + paramValue
        }
    }

    if 0 == len(queryStr) {
        return nil
    }

    cliRequest.Query = "?" + queryStr[1:]
    return nil
}

func (ctx *Context) buildRequestBody(cliRequest *meta.CLIRequest) (err error) {

    if ctx.jsonInput != nil {
        if jsonBody, ok := ctx.jsonInput["body"].(map[string]interface{}); ok {
            cliRequest.Body, err = util.ConvertMapToJsonStr(jsonBody)
            if err != nil {
                return fmt.Errorf(util.GetMessage(util.MSG_PARAM_JSON_PARSE_FAILED_ERROR, config.Language))
            }
            if util.IsDebug() {
                fmt.Println("---------------------------debug info begin-----------------------------------")
                util.PrintPrettyJson(cliRequest.Body.(string))
                fmt.Println("---------------------------debug info end-----------------------------------")
            }
        }

        return
    }

    requestBody, err := getRequestTemplateBody(ctx.command.definition)
    if err != nil {
        return fmt.Errorf(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR, config.Language))
    }

    if requestBody == nil {
        return
    }

    cliRequest.Bodymap, err = buildBody(ctx.bodyParams, requestBody)
    if err != nil {
        return err
    }

    cliRequest.Body, err = util.ConvertMapToJsonStr(cliRequest.Bodymap["body"])
    if err != nil {
        return fmt.Errorf("parse body str failed")
    }

    if util.IsDebug() {
        fmt.Println("---------------------------debug info begin-----------------------------------")
        util.PrintPrettyJson(cliRequest.Body.(string))
        fmt.Println("---------------------------debug info end-----------------------------------")
    }

    return
}

func (ctx *Context) buildFormData(cliRequest *meta.CLIRequest) (err error) {
    // 解析jsonInput中的formData字段
    if ctx.jsonInput != nil {
        queryInput := ctx.jsonInput["formData"]
        if queryParam, ok := queryInput.(map[string]interface{}); ok {
            for queryKey, queryValue := range queryParam {
                ctx.formData = append(ctx.formData, config.ParamPrefix+queryKey+"="+queryValue.(string))
            }
        }
    }
    if len(ctx.formData) == 0 {
        return
    }

    formDataBuff := &bytes.Buffer{}
    mpWriter := multipart.NewWriter(formDataBuff)

    for index := 0; index < len(ctx.formData); index++ {

        param := ctx.formData[index]
        paramKey, paramValue := getParamDetail(param)
        innerParam, err := getInnerParam(param)
        if err != nil {
            return err
        }

        if string(FILE) != innerParam.ParamType {
            err = mpWriter.WriteField(paramKey, paramValue)
            if err != nil {
                return err
            }
            continue
        }

        formFile, formFileErr := mpWriter.CreateFormFile(paramKey, filepath.Base(paramValue))
        if formFileErr != nil {
            return formFileErr
        }
        // 对文件名进行校验
        dir, filename, err := GetFileDirAndName(paramValue)
        if err != nil {
            return fmt.Errorf(util.GetMessage(util.MSG_GET_CURRENT_FILE_PATH_ERROR, config.Language))
        }
        file, fileErr := os.Open(dir + string(os.PathSeparator) + filename)
        if fileErr != nil {
            return fmt.Errorf(util.GetMessage1(util.MSG_FILE_CANNOT_FIND_ERROR, config.Language, paramKey))
        }

        _, fileCopyErr := io.Copy(formFile, file)
        if fileCopyErr != nil {
            return fileCopyErr
        }
        _ = file.Close()
    }

    err = mpWriter.Close()
    if err != nil {
        return
    }
    cliRequest.ContentType = mpWriter.FormDataContentType()
    cliRequest.Body = formDataBuff

    return
}

func (ctx *Context) getRequestHeader(cliRequest *meta.CLIRequest) {

    if ctx.jsonInput != nil {
        headerInput := ctx.jsonInput["header"]
        if headerParam, ok := headerInput.(map[string]interface{}); ok {
            for headerKey, headerValue := range headerParam {
                // transformParam
                cliRequest.Headers = append(cliRequest.Headers, config.ParamPrefix+headerKey+"="+headerValue.(string))
            }
        }
    } else {
        cliRequest.Headers = ctx.headerParams
    }
}

func (ctx *Context) getAuthMode() meta.AuthMode {

    // obs is special, only support ak/sk mode
    if strings.EqualFold(OBS_SERVER, ctx.command.service) {
        return meta.OBS_AKSK
    }

    // input first
    optionValue := getValueFromOptions(config.MODE, ctx.options)
    if len(optionValue) != 0 {
        return meta.AuthMode(optionValue)
    }

    // profile next
    return ctx.profile.AuthMode
}

func (ctx *Context) buildRequest(cliRequest *meta.CLIRequest) (err error) {

    err = ctx.buildHost(cliRequest)
    if err != nil {
        return
    }

    err = ctx.buildPath(cliRequest)
    if err != nil {
        return
    }

    err = ctx.buildQuery(cliRequest)
    if err != nil {
        return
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

    cliRequest.Scheme = TAG_HTTPS
    authMode := ctx.getAuthMode()
    cliRequest.AuthMode = authMode

    err = ctx.addDomainIdHeader(cliRequest, authMode, config.IsGlobalService)
    return err
}

func (ctx *Context) addDomainIdHeader(cliRequest *meta.CLIRequest, authMode meta.AuthMode, globalService bool) error {
    // 全局服务的AK/SK模式时，请求头添加 "X-Domain-Id"
    if globalService && authMode == meta.AKSK {
        if len(ctx.authParams) > 0 {
            for _, value := range ctx.authParams {
                paramKey, paramValue := getParamDetail(value)
                if strings.EqualFold(config.DOMAIN_ID, paramKey) {
                    cliRequest.Headers = append(cliRequest.Headers, config.ParamPrefix+config.X_DOMAIN_ID+"="+paramValue)
                    return nil
                }
            }
        }
        if ctx.profile.DomainId != config.NullString {
            cliRequest.Headers = append(cliRequest.Headers, config.ParamPrefix+config.X_DOMAIN_ID+"="+ctx.profile.DomainId)
            return nil
        }
        return fmt.Errorf(util.GetMessage(util.MSG_CONFIG_AKSK_GLOBAL_MUST_ERROR, config.Language))
    }
    return nil
}

func (ctx *Context) constructCLIRequest() (meta.CLIRequest, error) {

    var cliRequest meta.CLIRequest
    var err error
    cliRequest = ctx.command.definition.Request

    err = ctx.buildRequest(&cliRequest)

    return cliRequest, err
}

// 获取endopoint
// endpoint没拿到的场景有两种，一种是返回err；一种是err为nil，但是没有匹配到region，返回的endpoint是空
func GetEndPoint(service, region, groupId string) (endpoint string, err error) {

    endpoint = tryGetEndpoint(service, region, groupId)
    if len(endpoint) > 0 {
        return
    }

    serviceEndpoint, err := GetServiceEndpoint(service)
    if err != nil {
        return "", err
    }

    return serviceEndpoint.MatchEndpoint(region, groupId), nil
}

func tryGetEndpoint(service, region, groupId string) (endpoint string) {

    endpointCache, cacheErr := meta.GetEndpointCache(service)
    if cacheErr == nil && !endpointCache.IsExpired() {
        if serviceEndpoint, ok := endpointCache.Data.(*meta.ServiceEndpointInfo); ok {
            endpoint = serviceEndpoint.MatchEndpoint(region, groupId)
            if len(endpoint) > 0 {
                return endpoint
            }
        }
    }

    return ""
}

func GetServiceEndpoint(service string) (*meta.ServiceEndpointInfo, error) {

    remoteEndpoint, remoteErr := getRemoteEndpoint(service)
    if remoteErr == nil {
        // save file
        filename := meta.GetFullFileName(service, meta.EndpointFile)
        newCache := meta.NewFileCache(meta.FC_HOST, filename)
        newCache.SetCacheData(remoteEndpoint)
        util.MakeDirIfNotExist(meta.GetServicePath(service))
        _ = newCache.UpdateTime()
        return remoteEndpoint, nil
    }

    // get remote endpoint failed,  we will try expired endpoint
    endpointCache, cacheErr := meta.GetEndpointCache(service)
    if cacheErr == nil && endpointCache.IsExpired() {
        if util.IsDebug() {
            fmt.Println(util.GetMessage(util.MSG_ENDPOINT_REMOTE_FAILED_ERROR, config.Language))
        }

        _ = endpointCache.UpdateTime()
        return endpointCache.Data.(*meta.ServiceEndpointInfo), nil
    }

    return nil, fmt.Errorf(util.GetMessage(util.MSG_ENDPOINT_FAILED_ERROR, config.Language))
}

func SetInnerRequestFlag() {
    if strings.EqualFold(meta.EnvType, "beta") {
        InnerRequestFlag = true
    } else {
        InnerRequestFlag = false
    }
}

func getRemoteEndpoint(service string) (*meta.ServiceEndpointInfo, error) {
    // one page is enough
    offset := 0
    endpointUrl := fmt.Sprintf("%s?productshort=%s&limit=%d&offset=%d", config.EndPointsUrl, getServiceName(service), meta.MaxRegionNum, offset)
    util.CLIDebug(fmt.Sprintf("EndPointsUrl=%v", endpointUrl))
    request, err := http.NewRequest(METHOD_GET, endpointUrl, bytes.NewBuffer([]byte("")))
    if err != nil {
        return nil, err
    }
    response, err := sendRequest(request)
    if err != nil {
        if config.EndPointsUrl == config.ApiExplorerDomain+"/v1/groups" {
            config.EndPointsUrl = config.ApiExplorerBackup + "/v1/groups"
            return getRemoteEndpoint(service)
        }
        config.EndPointsUrl = config.ApiExplorerDomain + "/v1/groups"
        return nil, err
    }

    bodyByte, err := parseResponseBody(response)
    if err != nil {
        if config.EndPointsUrl == config.ApiExplorerDomain+"/v1/groups" {
            config.EndPointsUrl = config.ApiExplorerBackup + "/v1/groups"
            return getRemoteEndpoint(service)
        }
        config.EndPointsUrl = config.ApiExplorerDomain + "/v1/groups"
        return nil, err
    }

    groupInfo, err := parseEndpoint(bodyByte)
    if err != nil {
        return nil, err
    }

    endpointInfo := meta.ServiceEndpointInfo{}
    endpointInfo.Service = service
    endpointInfo.GroupInfo = groupInfo
    endpointInfo.UpdateTime = time.Now().Unix()

    return &endpointInfo, nil
}
