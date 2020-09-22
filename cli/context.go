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

const (
    xDomainId = "X-Domain-Id"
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

func NewCLIContext(command *Command, inputParams []string) (*Context, error) {

    cliContext := &Context{}
    cliContext.command = command

    err := cliContext.transformInputParams(inputParams)
    if err != nil {
        return nil, err
    }
    err = hasDuplicateReservedParam(cliContext.authParams, cliContext.options)
    if err != nil {
        return nil, err
    }
    err = cliContext.setProfile()
    if err != nil {
        return nil, err
    }

    return cliContext, nil
}

// 校验是否有重复参数
func hasDuplicateReservedParam(params ...[]string) error {
    for _, authParams := range params {
        sort.Strings(authParams)
        for index := 0; index < len(authParams)-1; index++ {
            paramKeyCur, _ := getParamDetail(authParams[index])
            paramKeyPost, _ := getParamDetail(authParams[index+1])
            if paramKeyCur != config.NullString && paramKeyCur == paramKeyPost {
                return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, config.Language, paramKeyCur))
            }
        }
    }
    return nil
}

func (ctx *Context) transformInputParams(inputParams []string) (err error) {

    // parse params and options
    for index := 0; index < len(inputParams); index++ {

        if isNoValueParam(inputParams[index]) {
            continue
        }

        paramKey, paramValue := getParamDetail(inputParams[index])
        if paramKey == config.XAuthToken {
            paramKey = userXAuthToken
        }

        item, paramPosition, err := transformParam(paramKey, paramValue)

        if err != nil {
            return err
        }

        if reservedParam, authParam := isReservedParam(paramKey); reservedParam {
            if paramPosition != option {
                return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_JSONINPUT_INVOKE_TIP, config.Language, paramKey))
            }
            if authParam {
                ctx.authParams = append(ctx.authParams, item)
                continue
            }
        }

        switch paramPosition {
        case body:
            ctx.bodyParams = append(ctx.bodyParams, item)
        case option:
            ctx.options = append(ctx.options, item)
        case path:
            ctx.pathParams = append(ctx.pathParams, item)
        case query:
            ctx.queryParams = append(ctx.queryParams, item)
        case header:
            ctx.headerParams = append(ctx.headerParams, item)
        case formData:
            ctx.formData = append(ctx.formData, item)
        default:
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_POSITION_ERROR, config.Language, item, string(paramPosition)))
        }
    }

    jsonInputMap, err := getInputJsonFile(inputParams)
    if err != nil {
        return err
    }
    // 排序
    sort.Sort(UserParamSlice(ctx.bodyParams))
    ctx.jsonInput = jsonInputMap
    ctx.inputParams = inputParams

    return
}

// 判断入参是否与cli预留参数重名 reservedParam 预留参数；authParam 权限相关参数
func isReservedParam(input string) (reservedParam bool, authParam bool) {
    for _, authParam := range AuthReservedCommand {
        if input == authParam {
            return true, true
        }
    }
    for _, nonAuthParam := range nonAuthReservedCommand {
        if input == nonAuthParam {
            return true, false
        }
    }
    return false, false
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
        if strings.EqualFold(config.AccessKey, paramKey) {
            accessKey = paramValue
            continue
        }
        if config.IsGlobalService && strings.EqualFold(config.DomainId, paramKey) {
            domainId = paramValue
            continue
        }
        if strings.EqualFold(config.SecretKey, paramKey) {
            secretKey = paramValue
            continue
        }
    }

    return accessKey, secretKey, domainId
}

func (ctx *Context) getRegion() (string, error) {

    region := getValueFromOptions(config.Region, ctx.options)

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
                return config.NullString, fmt.Errorf(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIP, config.Language))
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
    if ctx.useAnonymousProfile(AkSkAuthentication) {
        err = createAndSetAnonymousProfile(ctx)
    } else if ctx.useAnonymousProfile(UserAuthentication) {
        err = createAndSetUserProfile(ctx)
    } else {
        err = setProfileFromConfig(ctx)
    }

    return err
}

func (ctx *Context) buildHost(cliRequest *meta.CLIRequest) error {
    if strings.EqualFold(obsServer, ctx.command.service) {
        bucket := getItemValueByName(ctx.headerParams, "Host")
        if len(bucket) > 0 {
            strArr := strings.Split(bucket, config.Separator)
            // self defined host
            if util.IsSelfDefHost(bucket) {
                cliRequest.Host = strArr[0]
                return nil
            }
            cliRequest.Host = strArr[0] + config.Separator + cliRequest.Host
        }
    }

    return nil
}

func getValueFromOptions(targetKey string, options []string) string {
    for index := 0; index < len(options); index++ {
        key, value := getParamDetail(options[index])
        if key == targetKey {
            return value
        }
    }
    return config.NullString
}

func (ctx *Context) buildPath(cliRequest *meta.CLIRequest) error {

    // nothing to do
    if !strings.Contains(cliRequest.Path, "{{") {
        return nil
    }
    var project string
    templateCtx := make(map[string]string, 10)
    if ctx.jsonInput != nil && ctx.jsonInput[paramPositionPath] != nil {
        // find jsonInput
        project = ctx.buildJsonInputPath(templateCtx)
    } else {
        // find path
        for index := 0; index < len(ctx.pathParams); index++ {
            param := ctx.pathParams[index]
            paramKey, paramValue := getParamDetail(param)
            if strings.EqualFold(ctx.command.service, obsServer) {
                paramValue = filepath.Base(paramValue)
            }
            templateCtx[paramKey] = paramValue
            if strings.EqualFold(paramKey, userProjectId) {
                project = paramValue
            }
        }
    }

    // find profile
    if strings.Contains(cliRequest.Path, "{{project_id}}") && (len(templateCtx[userProjectId]) == 0) {
        project = getValueFromOptions(config.SystemProjectId, ctx.options)
        if len(project) != 0 {
            templateCtx[userProjectId] = project
        } else {
            project = ctx.profile.ProjectId
            templateCtx[userProjectId] = project
            if len(project) == 0 {
                return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.Language, userProjectId))
            }
        }
    }

    // fill other filed
    ctx.projectId = project
    cliRequest.Path = util.Render(cliRequest.Path, templateCtx)
    return nil
}

func (ctx *Context) buildJsonInputPath(templateCtx map[string]string) string {
    tempProject := config.NullString
    if projectPath, ok := ctx.jsonInput[paramPositionPath].(map[string]interface{}); ok {
        for paramKey, paramValue := range projectPath {
            if projectStr, ok := paramValue.(string); ok {
                if strings.EqualFold(paramKey, userProjectId) || strings.EqualFold(paramKey, config.SystemProjectId) {
                    templateCtx[userProjectId] = projectStr
                    tempProject = projectStr
                    continue
                }
                templateCtx[paramKey] = projectStr
            }
        }
    }
    return tempProject
}

// 如果单个的key对应的是数组 遍历数组拼接query字符串
func addQueryParameters(queryKey string, values []interface{}) (queryStr string, err error) {
    for _, item := range values {
        if v, ok := item.(string); ok {
            queryStr += addSign + queryKey + equalSign + v
        } else if v, ok := item.(float64); ok {
            queryStr += addSign + queryKey + equalSign + strconv.FormatFloat(v, 'f', -1, 64)
        } else if v, ok := item.(bool); ok {
            queryStr += addSign + queryKey + equalSign + strconv.FormatBool(v)
        } else {
            return queryStr, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR, config.Language, queryKey))
        }
    }
    return queryStr, nil
}

func (ctx *Context) buildQuery(cliRequest *meta.CLIRequest) (err error) {
    var queryStr string

    if ctx.jsonInput != nil && ctx.jsonInput[paramPositionQuery] != nil {
        if queryParam, ok := ctx.jsonInput[paramPositionQuery].(map[string]interface{}); ok {
            for queryKey, queryValue := range queryParam {
                // json中 数据类型有数字 字符串 布尔 Null(匹配字符串转成空字符串"") 数组 和 对象(json对象)
                // query我们这里不支持复杂对象
                if strValue, ok := queryValue.(string); ok {
                    queryStr += addSign + queryKey + equalSign + strValue
                } else if floatValue, ok := queryValue.(float64); ok {
                    queryStr += addSign + queryKey + equalSign + strconv.FormatFloat(floatValue, 'f', -1, 64)
                } else if boolValue, ok := queryValue.(bool); ok {
                    queryStr += addSign + queryKey + equalSign + strconv.FormatBool(boolValue)
                } else if arrayValue, ok := queryValue.([]interface{}); ok {
                    paramStr, err := addQueryParameters(queryKey, arrayValue)
                    if err != nil {
                        return err
                    }
                    queryStr += paramStr
                } else {
                    return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_UNKNOW_TYPE_ERROR, config.Language, queryKey))
                }
            }
        }
    } else {
        for index := 0; index < len(ctx.queryParams); index++ {
            param := ctx.queryParams[index]
            paramKey, paramValue := getParamDetail(param)
            queryStr += addSign + paramKey + equalSign + paramValue
        }
    }

    if 0 == len(queryStr) {
        return nil
    }

    cliRequest.Query = "?" + queryStr[1:]
    return nil
}

func (ctx *Context) buildRequestBody(cliRequest *meta.CLIRequest) (err error) {

    if ctx.jsonInput != nil && ctx.jsonInput[paramPositionBody] != nil {
        if jsonBody, ok := ctx.jsonInput[paramPositionBody].(map[string]interface{}); ok {
            cliRequest.Body, err = util.ConvertMapToJsonStr(jsonBody)
            if err != nil {
                return fmt.Errorf(util.GetMessage(util.MSG_PARAM_JSON_PARSE_FAILED_ERROR, config.Language))
            }
            if util.IsDebug() {
                fmt.Println("------------------------ debug request body begin ------------------------------")
                util.PrintPrettyJson(cliRequest.Body.(string))
                fmt.Println("------------------------- debug request body end -------------------------------")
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

    cliRequest.BodyMap, err = buildBody(ctx.bodyParams, requestBody)
    if err != nil {
        return err
    }

    cliRequest.Body, err = util.ConvertMapToJsonStr(cliRequest.BodyMap[paramPositionBody])
    if err != nil {
        return fmt.Errorf(util.GetMessage(util.MSG_META_BODY_STR_PARSE_FAILED_ERROR, config.Language))
    }

    if util.IsDebug() {
        fmt.Println("------------------------ debug request body begin ------------------------------")
        util.PrintPrettyJson(cliRequest.Body.(string))
        fmt.Println("------------------------- debug request body end -------------------------------")
    }

    return
}

func (ctx *Context) buildFormData(cliRequest *meta.CLIRequest) (err error) {
    // 解析jsonInput中的formData字段
    if ctx.jsonInput != nil && ctx.jsonInput[paramPositionFormData] != nil {
        if queryParam, ok := ctx.jsonInput[paramPositionFormData].(map[string]interface{}); ok {
            ctx.formData = ctx.formData[0:0]
            for queryKey, queryValue := range queryParam {
                ctx.formData = append(ctx.formData, config.ParamPrefix+queryKey+equalSign+queryValue.(string))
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

        if string(fileParamType) != innerParam.ParamType {
            err = mpWriter.WriteField(paramKey, paramValue)
            if err != nil {
                return err
            }
            continue
        }

        // 对文件名及文件大小进行校验
        dir, filename, err := GetFileDirAndName(paramValue)
        if err != nil {
            return fmt.Errorf(util.GetMessage(util.MSG_GET_CURRENT_FILE_PATH_ERROR, config.Language))
        }
        err = util.CheckUpdateFileSize(dir+string(os.PathSeparator)+filename, paramKey)
        if err != nil {
            return err
        }
        formFile, formFileErr := mpWriter.CreateFormFile(paramKey, filepath.Base(paramValue))
        if formFileErr != nil {
            return formFileErr
        }
        file, fileErr := os.Open(dir + string(os.PathSeparator) + filename)
        if fileErr != nil {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_FILE_CANNOT_FIND_ERROR, config.Language, paramKey))
        }
        defer file.Close()

        _, fileCopyErr := io.Copy(formFile, file)
        if fileCopyErr != nil {
            return fileCopyErr
        }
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

    if ctx.jsonInput != nil && ctx.jsonInput[paramPositionHeader] != nil {
        if headerParam, ok := ctx.jsonInput[paramPositionHeader].(map[string]interface{}); ok {
            for headerKey, headerValue := range headerParam {
                // transformParam
                cliRequest.Headers = append(cliRequest.Headers, config.ParamPrefix+headerKey+equalSign+headerValue.(string))
            }
        }
    } else {
        cliRequest.Headers = ctx.headerParams
    }
}

func (ctx *Context) getAuthMode() meta.AuthMode {

    // obs is special, only support ak/sk mode
    if strings.EqualFold(obsServer, ctx.command.service) {
        return meta.ObAkSk
    }

    // input first
    optionValue := getValueFromOptions(config.Mode, ctx.options)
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

    cliRequest.Scheme = tagHttps
    authMode := ctx.getAuthMode()
    cliRequest.AuthMode = authMode

    err = ctx.addDomainIdHeader(cliRequest, authMode, config.IsGlobalService)
    return err
}

func (ctx *Context) addDomainIdHeader(cliRequest *meta.CLIRequest, authMode meta.AuthMode, globalService bool) error {
    // 全局服务的AK/SK模式时，请求头添加 "X-Domain-Id"
    if globalService && authMode == meta.AkSk {
        if len(ctx.authParams) > 0 {
            for _, value := range ctx.authParams {
                paramKey, paramValue := getParamDetail(value)
                if strings.EqualFold(config.DomainId, paramKey) {
                    cliRequest.Headers = append(cliRequest.Headers, config.ParamPrefix+xDomainId+equalSign+paramValue)
                    return nil
                }
            }
        }
        if ctx.profile.DomainId != config.NullString {
            cliRequest.Headers = append(cliRequest.Headers, config.ParamPrefix+xDomainId+equalSign+ctx.profile.DomainId)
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

func GetApiRegionList(service, operation string, isMultiple bool) (*meta.ApiRegionList, error) {
    split := strings.Split(operation, refSeparator)
    apiVersion := config.NullString
    if len(split) == 2 {
        // 入参版本中可能存在“：”, 不能把“：”作为文件名的一部分，所以将版本信息的“：”全部替换为“@”
        // 将版本信息赋值给版本的全局变量
        apiVersion = strings.ReplaceAll(split[1], config.Colon, atSign)
    }

    suffix := getTemplateSuffix(meta.RegionListFile, apiVersion)
    fileName := meta.GetServicePath(service) + meta.RegionList + string(os.PathSeparator) + split[0] + suffix + ".json"
    fileCache, err := meta.GetTemplateCache(fileName, meta.RegionCacheType)
    if err == nil && !fileCache.IsExpired() {
        return fileCache.Data.(*meta.ApiRegionList), nil
    }

    remoteRegionList, err := getApiRegionListFromRemote(service, split, isMultiple)
    if err == nil {
        regionListPath := meta.GetServicePath(service) + meta.RegionList
        err = util.MakeDirIfNotExist(regionListPath)
        if err == nil {
            newCache := meta.NewFileCache(meta.RegionCacheType, fileName)
            newCache.SetCacheData(remoteRegionList)
            _ = newCache.UpdateTime()
        }
        return remoteRegionList, nil
    }

    if fileCache != nil && fileCache.IsExpired() {
        _ = fileCache.UpdateTime()
        return fileCache.Data.(*meta.ApiRegionList), nil
    }

    return nil, err
}

func SetInnerRequestFlag() {
    if strings.EqualFold(meta.EnvType, "beta") {
        InnerRequestFlag = true
    } else {
        InnerRequestFlag = false
    }
}

func getApiRegionListFromRemote(service string, operation []string, isMultiple bool) (*meta.ApiRegionList, error) {
    if isMultiple && len(operation) == 1 {
        // 如果服务是多版本服务，则接口调用时必须传入版本信息
        return nil, fmt.Errorf(util.GetMessage(util.MSG_NO_API_VERSION_ERROR, config.Language))
    }
    regionListUrl := fmt.Sprintf("%s?product_short=%s&api_name=%s", config.RegionListUrl, getServiceName(service), operation[0])
    if len(operation) == 2 {
        regionListUrl += "&info_version=" + operation[1]
    }
    util.CLIDebug(fmt.Sprintf("RegionListUrl=%v", regionListUrl))
    request, err := http.NewRequest("GET", regionListUrl, bytes.NewBuffer([]byte("")))
    if err != nil {
        return nil, err
    }

    request.Header.Add("X-language", setFormatLang(config.Language))
    response, err := sendRequest(request)
    if err != nil {
        if config.RegionListUrl == config.ApiExplorerDomain+config.RegionListUrlSuffix {
            config.RegionListUrl = config.ApiExplorerBackup + config.RegionListUrlSuffix
            return getApiRegionListFromRemote(service, operation, isMultiple)
        }
        config.RegionListUrl = config.ApiExplorerDomain + config.RegionListUrlSuffix
        return nil, err
    }

    bodyByte, err := parseResponseBody(response)
    if err != nil {
        if config.RegionListUrl == config.ApiExplorerDomain+config.RegionListUrlSuffix {
            config.RegionListUrl = config.ApiExplorerBackup + config.RegionListUrlSuffix
            return getApiRegionListFromRemote(service, operation, isMultiple)
        }
        config.RegionListUrl = config.ApiExplorerDomain + config.RegionListUrlSuffix
        return nil, err
    }

    regionList, err := parseRegionList(bodyByte)
    if err != nil {
        return nil, err
    }

    regionListInfo := meta.ApiRegionList{}
    regionListInfo.Service = service
    regionListInfo.ApiName = operation[0]
    regionListInfo.RegionList = regionList
    regionListInfo.UpdateTime = time.Now().Unix()

    return &regionListInfo, nil
}
