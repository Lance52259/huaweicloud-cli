// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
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
    region       string          // 命令当前region
    projectId    string          // 操作的projectId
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

    cliContext := &Context{command: command, region: regionValue}

    err := cliContext.transformInputParams(inputParams)
    if err != nil {
        return nil, err
    }

    err = cliContext.setProfile()
    if err != nil {
        return nil, err
    }

    return cliContext, nil
}

func (ctx *Context) transformInputParams(inputParams []string) (err error) {
    // 入参转换为map,方便后续处理
    paramMap := parseInputParamToMap(inputParams, false)
    // parse params and options
    for paramKey, paramValue := range paramMap {
        cliReservedParam, nonCliReservedParam := checkIsReservedParam(paramKey)
        if cliReservedParam {
            if err := ctx.putParamToCtxByPosition(false, option, paramKey, util.ParamPrefix+paramKey+util.EqualSign+paramValue); err != nil {
                return err
            }
            continue
        }
        var item string
        var paramPosition ParamPosition
        var both bool
        if nonCliReservedParam {
            if _, ok := paramMap[config.ReservedParamLib[paramKey]]; ok {
                // 同时存在cli-xx和xx参数时，xx参数默认为接口参数
                util.Warnln(util.GetMessageWithThreeParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIP, config.Language, config.ReservedParamLib[paramKey], paramKey, config.ReservedParamLib[paramKey]))
                item, paramPosition, both, err = transformParam(paramKey, paramValue, true, true)
            } else {
                // 只存在xx参数时，xx为region时默认为接口参数（此时如果接口中确实有region，参数会放入接口中；如接口无region，参数会轮空），其他参数(如username...)默认为系统参数
                item, paramPosition, both, err = transformParam(paramKey, paramValue, true, paramKey == config.Region)
            }
        } else {
            item, paramPosition, both, err = transformParam(paramKey, paramValue, false, false)
        }

        if err != nil {
            return err
        }
        if item == util.NullString {
            continue
        }
        if err := ctx.putParamToCtxByPosition(both, paramPosition, paramKey, item); err != nil {
            return err
        }
    }

    if err := ctx.getInputJsonFile(); err != nil {
        return err
    }
    // 排序
    sort.Sort(UserParamSlice(ctx.bodyParams))
    return
}

// 按位置信息将参数方入ctx对象的指定位置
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
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_POSITION_ERROR, config.Language, item, string(paramPosition)))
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

// 从ctx.authParams获取AK,SK,domain-id
func (ctx *Context) getAnonymousAKSK() (accessKey, secretKey, domainId string) {

    for index := 0; index < len(ctx.authParams); index++ {
        authParam := ctx.authParams[index]
        paramKey, paramValue := getParamDetail(authParam)
        if (accessKey == util.NullString && paramKey == config.AccessKey) || paramKey == config.AccessKeyWithCli {
            accessKey = paramValue
            continue
        }
        if (secretKey == util.NullString && paramKey == config.SecretKey) || paramKey == config.SecretKeyWithCli {
            secretKey = paramValue
            continue
        }
        if config.IsGlobalService && ((domainId == util.NullString && paramKey == config.DomainId) || paramKey == config.DomainIdWithCli) {
            domainId = paramValue
            continue
        }
    }

    return
}

func (ctx *Context) getRegion() (string, error) {
    region := getValueFromOptions(config.Region, ctx.options)

    if !strings.EqualFold(meta.EnvType, meta.BetaEnvironment) && isNormalGlobalService(ctx.command.service) {
        region = meta.GlobalRegion
    }

    if len(region) == 0 {
        region = ctx.profile.Region
        if len(region) == 0 {
            if !strings.EqualFold(meta.EnvType, meta.BetaEnvironment) && isSpecialGlobalService(ctx.command.service) {
                region = meta.GlobalRegion
            } else {
                return util.NullString, fmt.Errorf(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIP, config.Language))
            }
        }
    }

    return region, nil
}

// 设置profile信息
func (ctx *Context) setProfile() error {
    var err error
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
        bucket := getItemValueByName(ctx.headerParams, util.HeaderHost)
        if len(bucket) > 0 {
            strArr := strings.Split(bucket, util.Separator)
            if util.IsSelfDefHost(bucket) {
                cliRequest.Host = strArr[0]
                return nil
            }
            cliRequest.Host = strArr[0] + util.Separator + cliRequest.Host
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
    return util.NullString
}

func (ctx *Context) buildPath(cliRequest *meta.CLIRequest) error {
    if !strings.Contains(cliRequest.Path, "{{") {
        return nil
    }
    var project string
    templateCtx := make(map[string]string, 10)
    if ctx.jsonInput != nil && ctx.jsonInput.Path != nil {
        // 用jsonInput文件中的project_id或project-id处理路径中的{project_id}参数
        project = ctx.buildJsonInputPath(templateCtx)
    } else {
        // 根据用户输入的project_id处理路径中的{project_id}参数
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

    // 用用户输入的project-id或配置文件中的project_id处理路径中的{{project_id}}参数
    if strings.Contains(cliRequest.Path, "{{project_id}}") && (len(templateCtx[userProjectId]) == 0) {
        project, _ = getReservedItemValueByName(ctx.authParams, config.SystemProjectId)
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

    ctx.projectId = project
    cliRequest.Path = util.Render(cliRequest.Path, templateCtx)
    return nil
}

func (ctx *Context) buildJsonInputPath(templateCtx map[string]string) string {
    tempProject := util.NullString
    for paramKey, paramValue := range ctx.jsonInput.Path {
        if paramKey == userProjectId || paramKey == config.SystemProjectId {
            templateCtx[userProjectId] = paramValue
            tempProject = paramValue
            continue
        }
        templateCtx[paramKey] = paramValue
    }
    return tempProject
}

// 如果单个的key对应的是数组 遍历数组拼接query字符串
func addQueryParameters(queryKey string, values []interface{}) (queryStr string, err error) {
    for _, item := range values {
        if v, ok := item.(string); ok {
            queryStr += addSign + queryKey + util.EqualSign + v
        } else if v, ok := item.(float64); ok {
            queryStr += addSign + queryKey + util.EqualSign + strconv.FormatFloat(v, 'f', -1, 64)
        } else if v, ok := item.(bool); ok {
            queryStr += addSign + queryKey + util.EqualSign + strconv.FormatBool(v)
        } else {
            return queryStr, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR, config.Language, queryKey))
        }
    }
    return queryStr, nil
}

func (ctx *Context) buildQuery(cliRequest *meta.CLIRequest) (err error) {
    var queryStr string

    if ctx.jsonInput != nil && ctx.jsonInput.Query != nil {
        for queryKey, queryValue := range ctx.jsonInput.Query {
            // json中 数据类型有数字 字符串 布尔 Null(匹配字符串转成空字符串"") 数组 和 对象(json对象)
            // query我们这里不支持复杂对象
            if strValue, ok := queryValue.(string); ok {
                queryStr += addSign + queryKey + util.EqualSign + strValue
            } else if floatValue, ok := queryValue.(float64); ok {
                queryStr += addSign + queryKey + util.EqualSign + strconv.FormatFloat(floatValue, 'f', -1, 64)
            } else if boolValue, ok := queryValue.(bool); ok {
                queryStr += addSign + queryKey + util.EqualSign + strconv.FormatBool(boolValue)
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
            return fmt.Errorf(util.GetMessage(util.MSG_PARAM_JSON_PARSE_FAILED_ERROR, config.Language))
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
            return err
        }

        if innerParam.ParamType != string(fileParamType) {
            err = mpWriter.WriteField(paramKey, paramValue)
            if err != nil {
                return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, config.Language, err.Error()))
            }
            continue
        }

        // 对文件名及文件大小进行校验
        realPath, err := util.CheckUploadFileSize(paramValue, paramKey, util.MaxUploadFileSize)
        if err != nil {
            return err
        }
        formFile, formFileErr := mpWriter.CreateFormFile(paramKey, filepath.Base(realPath))
        if formFileErr != nil {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, config.Language, formFileErr.Error()))
        }
        file, fileErr := os.Open(realPath)
        if fileErr != nil {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_FILE_CANNOT_FIND_ERROR, config.Language, paramKey))
        }

        _, fileCopyErr := io.Copy(formFile, file)
        if fileCopyErr != nil {
            _ = file.Close()
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, config.Language, fileCopyErr.Error()))
        }
        _ = file.Close()
    }
    err := mpWriter.Close()
    if err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, config.Language, err.Error()))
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
        return meta.ObAkSk
    }

    // 默认以用户输入的mode为准
    optionValue, _ := getReservedItemValueByName(ctx.options, config.Mode)
    if len(optionValue) != 0 {
        return meta.AuthMode(optionValue)
    }

    // 用户未输入mode时以配置文件中的mode为准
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
            if targetValue, _ := getReservedItemValueByName(ctx.authParams, config.DomainId); targetValue != util.NullString {
                cliRequest.Headers = append(cliRequest.Headers, util.ParamPrefix+xDomainId+util.EqualSign+targetValue)
                return nil
            }
        }
        if ctx.profile.DomainId != util.NullString {
            cliRequest.Headers = append(cliRequest.Headers, util.ParamPrefix+xDomainId+util.EqualSign+ctx.profile.DomainId)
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

// 获取接口region列表
func GetApiRegionList(service, operation string, isMultiple bool) (*meta.ApiRegionList, bool, error) {
    isLocalCache := false
    split := strings.Split(operation, refSeparator)
    apiVersion := util.NullString
    if len(split) == 2 {
        // 入参版本中可能存在“：”, 不能把“：”作为文件名的一部分，所以将版本信息的“：”全部替换为“@”
        // 将版本信息赋值给版本的全局变量
        apiVersion = strings.ReplaceAll(split[1], config.Colon, atSign)
    }

    suffix := getTemplateSuffix(meta.RegionListFile, apiVersion)
    fileName := meta.GetServicePath(service) + meta.RegionList + string(os.PathSeparator) + split[0] + suffix + meta.JsonSuffix
    fileCache := meta.NewFileCache(meta.RegionCacheType, fileName, &meta.ApiRegionList{}, false)
    fileErr := fileCache.Load()
    if fileErr == nil && !fileCache.IsExpired() {
        isLocalCache := true
        return fileCache.Data.(*meta.ApiRegionList), isLocalCache, nil
    }

    remoteRegionList, err := getApiRegionListFromRemote(service, config.RegionListUrl, split, isMultiple)
    if err == nil {
        regionListPath := meta.GetServicePath(service) + meta.RegionList
        if err = util.MakeDirIfNotExist(regionListPath); err == nil {
            newCache := meta.NewFileCache(meta.RegionCacheType, fileName, remoteRegionList, true)
            _ = newCache.Write()
        }
        return remoteRegionList, isLocalCache, nil
    }

    if fileErr == nil && fileCache.IsExpired() {
        _ = fileCache.Write()
        return fileCache.Data.(*meta.ApiRegionList), isLocalCache, nil
    }

    return nil, isLocalCache, err
}

// 证书处理：beta环境自动忽略证书
func SetInnerRequestFlag() {
    if strings.EqualFold(meta.EnvType, meta.BetaEnvironment) {
        InnerRequestFlag = true
    } else {
        InnerRequestFlag = false
    }
}

func getApiRegionListFromRemote(service, requestUrl string, operation []string, isMultiple bool) (*meta.ApiRegionList, error) {
    if isMultiple && len(operation) == 1 {
        // 如果服务是多版本服务，则接口调用时必须传入版本信息
        return nil, fmt.Errorf(util.GetMessage(util.MSG_NO_API_VERSION_ERROR, config.Language))
    }
    regionListUrl := fmt.Sprintf("%s?product_short=%s&api_name=%s", requestUrl, getServiceName(service), operation[0])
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
        if requestUrl == config.RegionListUrl {
            requestUrl = config.RegionListUrlBackup
            return getApiRegionListFromRemote(service, requestUrl, operation, isMultiple)
        }
        return nil, err
    }

    bodyByte, err := parseResponseBody(response)
    if err != nil {
        if requestUrl == config.RegionListUrl {
            requestUrl = config.RegionListUrlBackup
            return getApiRegionListFromRemote(service, requestUrl, operation, isMultiple)
        }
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
func checkIsParamObject(requireAlias, aliasParamKey string) (paramMach, containsParamObject bool) {
    if strings.Contains(requireAlias, util.ParamObject) {
        return util.IsParameterMatchAlias(aliasParamKey, requireAlias), true
    }
    return aliasParamKey == requireAlias, false
}

// 判断当前参数是否需要询问用户参数位置信息
func checkNeedAskUser(requireAlias string, predict, containsParamObject bool) bool {
    if containsParamObject {
        return requireAlias == util.ParamObject && predict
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
    operate := service + refSeparator + operation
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
func buildRequestWhenDryRun(request *http.Request, preRequest *meta.CLIRequest, url string) {
    util.Warnln(util.GetMessage(util.MSG_SKIP_INVOKE_IN_DRYRUN_MODE_TIP, config.Language))
    fmt.Println(request.Method, url)
    for k, v := range request.Header {
        if util.IsContainParam(k, authRequestHeader) {
            fmt.Println(k + config.Colon + config.OneSpaceStr + util.AnonymousString)
        } else {
            fmt.Println(k + config.Colon + config.OneSpaceStr + strings.Join(v, config.Semicolon))
        }
    }
    if preRequest.Body != nil {
        if bodyStr, ok := preRequest.Body.(string); ok && bodyStr != util.NullString {
            fmt.Println(util.NullString)
            util.PrintPrettyJson(bodyStr)
        }
    }
}
