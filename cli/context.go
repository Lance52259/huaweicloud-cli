// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "encoding/json"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "io/ioutil"
    "os"
    "reflect"
    "strings"
)

type Context struct {
    command                *Command
    inputParams            meta.UserParams // 参数列表字符串
    options                meta.UserParams // 选项列表字符串
    pathParams             meta.UserParams // 在path中的参数字符串
    bodyParams             meta.UserParams // 在body中的参数字符串
    queryParams            meta.UserParams // 在query中的参数字符串
    headerParams           meta.UserParams // 在header中的参数字符串
    formData               meta.UserParams // 在formdata中的参数字符串
    cookieParams           meta.UserParams // 在cookie中的参数字符串
    authParams             meta.UserParams // use Anonymous profile
    profile                *config.Profile // 当前配置
    confirmCustomJsonInput bool            // 检测到jsonInput文件中有custom参数时，由用户确认是否继续解析的结果
    Write                  io.Writer
    debugRequest           meta.CLIRequest      // 保存用于debug信息的request数据
    projectIdParam         *meta.UserParamValue // 保存解析后的project_id或cli-project-id或project-id参数
    domainIdParam          *meta.UserParamValue // 保存解析后的cli-domain-id或domain-id参数
}

type JsonInputMap struct {
    Path     map[string]interface{} `json:"path"`     // 请求的path位置上的参数
    Query    map[string]interface{} `json:"query"`    // 请求的query位置上的参数
    Body     map[string]interface{} `json:"body"`     // 请求的body位置上的参数
    FormData map[string]string      `json:"formData"` // 请求的formData位置上的参数
    Header   map[string]interface{} `json:"header"`   // 请求的header位置上的参数
    Cookie   map[string]interface{} `json:"cookie"`   // 请求的cookie位置上的参数
}

type jsonInputInfo struct {
    key     string        // jsonInput参数的参数名
    value   string        // jsonInput参数的值，即文件名称
    content *JsonInputMap // jsonInput参数解析后的结构体
}

var jsonInputParamPosition = []string{"Path", "Header", "FormData", "Query", "Body", "Cookie"}

// 初始化空context和其各参数集合
func initializeNewCLIContext() *Context {
    return &Context{
        inputParams:    make(meta.UserParams),
        options:        make(meta.UserParams),
        pathParams:     make(meta.UserParams),
        queryParams:    make(meta.UserParams),
        headerParams:   make(meta.UserParams),
        formData:       make(meta.UserParams),
        cookieParams:   make(meta.UserParams),
        authParams:     make(meta.UserParams),
        bodyParams:     make(meta.UserParams),
        command:        &Command{},
        debugRequest:   meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}},
        projectIdParam: &meta.UserParamValue{},
        domainIdParam:  &meta.UserParamValue{},
    }
}

// 初始化context
func initializeCLIContext(command *Command, writer io.Writer, inputParams meta.UserParams) *Context {
    context := initializeNewCLIContext()
    context.command = command
    context.Write = writer
    context.inputParams = inputParams
    return context
}

// 构建Context对象：处理参数存放位置和profile信息
func NewCLIContext(cliContext *Context, regionValue *meta.UserParamValue) error {

    err := cliContext.transformInputParams(cliContext.inputParams)
    if err != nil {
        return err
    }
    if err := checkAndSetOutputParams(cliContext.options, cliContext.command); err != nil {
        return util.UseError.FormatError(err.Error())
    }

    err = cliContext.setProfile(regionValue)
    if err != nil {
        return err
    }

    // 是否需要赋值重试次数
    retryCountKey, retryCountValue := config.GetReservedParamValue(cliContext.options, config.RetryCount)
    if len(retryCountKey) > 0 {
        retryCountInt, err := config.CheckRetryCount(retryCountKey, retryCountValue)
        if err != nil {
            return err
        }
        cliContext.profile.RetryCount = retryCountInt
    }

    return nil
}

func (ctx *Context) transformInputParams(paramMap meta.UserParams) (err error) {
    for paramKey, paramValue := range paramMap {
        cliReservedParam, nonCliReservedParam := checkIsReservedParam(paramKey)
        if cliReservedParam {
            err := parseCustomParamValue(paramValue, ctx.command, ctx.inputParams, paramKey)
            if err != nil {
                return err
            }
            err = ctx.putParamToCtxByPosition(option, paramKey, paramValue)
            if err != nil {
                return err
            }
        } else if nonCliReservedParam {
            checkHasCliReservedParam(paramMap, paramKey, paramValue)
            // 只存在xx参数时，xx为region时默认为接口参数（此时如果接口中确实有region，参数会放入接口中；如接口无region，参数会轮空），其他参数(如username...)默认为系统参数
            err = ctx.transformParam(paramKey, paramValue, true)
            if err != nil {
                return err
            }
        } else {
            err = ctx.transformParam(paramKey, paramValue, false)
            if err != nil {
                return err
            }
        }
    }
    if err = ctx.checkAuthTypes(); err != nil {
        return util.UseError.FormatError(err)
    }

    if err = ctx.getInputJsonFile(); err != nil {
        return util.UseError.FormatError(err)
    }
    return
}

// 判断当前命令中是否同时存在cli-xx和xx参数，存在时，xx参数默认为接口参数
func checkHasCliReservedParam(paramMap meta.UserParams, paramKey string, paramValue *meta.UserParamValue) {
    if paramValue.ParamType != util.NullString {
        return
    }
    cliParamKey, ok := config.ReservedParamLib[paramKey]
    if !ok {
        return
    }
    _, ok = paramMap[cliParamKey]
    if !ok {
        return
    }
    if paramValue.ParamType != meta.ApiTypeParam {
        util.Warnln(util.GetMessageWithThreeParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIP, cliParamKey, paramKey, cliParamKey))
    }
    // 同时存在cli-xx和xx参数时，xx参数默认为接口参数
    paramValue.ParamType = meta.ApiTypeParam
}

func (ctx *Context) checkAuthTypes() error {
    var errMessage string
    for key := range ctx.authParams {
        if key == config.XAuthToken || key == config.XAuthTokenWithCli {
            if !strings.Contains(errMessage, TokenAuthMode) {
                errMessage += TokenAuthMode + util.VerticalLine
            }
            continue
        }
        key = strings.TrimPrefix(key, config.CLIParamPrefix)
        if util.IsElemInSlice(key, AkSkAuthentication) {
            if !strings.Contains(errMessage, AKSKAuthMode) {
                errMessage += AKSKAuthMode + util.VerticalLine
            }
            continue
        }
        if util.IsElemInSlice(key, userAuthentication) && !strings.Contains(errMessage, AccountAuthMode) {
            errMessage += AccountAuthMode + util.VerticalLine
        }
    }
    if strings.Count(errMessage, util.VerticalLine) > 1 {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_MORE_THAN_ONE_AUTH_TYPE_ERROR, strings.TrimSuffix(errMessage, util.VerticalLine)))
    }
    return nil
}

// 按位置信息将参数放入ctx对象的指定位置
func (ctx *Context) putParamToCtxByPosition(paramPosition ParamPosition, paramKey string, paramValue *meta.UserParamValue) error {
    if paramValue.Value == util.NullString {
        if paramPosition == body {
            paramValue.Value = util.ParamWithEmptyValue
        } else {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey))
        }
    }
    if paramPosition == option || paramKey == userProjectId {
        if authParam, _ := isAuthParamWithCli(paramKey); authParam {
            ctx.authParams[paramKey] = paramValue
        } else {
            ctx.options[paramKey] = paramValue
        }
    }
    switch paramPosition {
    case body:
        ctx.bodyParams[paramKey] = paramValue
    case path:
        ctx.pathParams[paramKey] = paramValue
    case query:
        ctx.queryParams[paramKey] = paramValue
    case header:
        ctx.headerParams[paramKey] = paramValue
    case formData:
        ctx.formData[paramKey] = paramValue
    case cookie:
        ctx.cookieParams[paramKey] = paramValue
    case option:
        return nil
    default:
        return util.CliError.FormatError(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_POSITION_ERROR, paramKey, string(paramPosition)))
    }
    return nil
}

// 判断入参是否与CLI预留权限参数重名: authParam 权限相关参数
func isAuthParamWithCli(input string) (authParam, authParamWithCli bool) {
    for _, authParam := range authReservedCommand {
        if input == authParam {
            return true, false
        }
        cliAuthParam, ok := config.ReservedParamLib[authParam]
        if ok && input == cliAuthParam {
            return true, true
        }
    }
    return false, false
}

// 查看ctx.authParams的参数中是否有目标参数
func useAnonymousProfile(targetParam []string, authParams meta.UserParams) bool {
    for _, v := range targetParam {
        if _, ok := authParams[v]; ok {
            return true
        }
        if cliParamKey, ok := config.ReservedParamLib[v]; ok {
            if _, ok := authParams[cliParamKey]; ok {
                return true
            }
        }
    }
    return false
}

// 校验入参是否缺少获取权限信息相关的参数
func useAnonymousParamCheck(authParams meta.UserParams) string {
    var targetParamTemp string
    for _, v := range []string{config.UserName, config.Password, config.Domain} {
        if _, ok := authParams[v]; ok {
            continue
        }
        if cliParamKey, ok := config.ReservedParamLib[v]; ok {
            if _, ok := authParams[cliParamKey]; ok {
                continue
            }
        }
        targetParamTemp += v + util.Comma
    }
    return strings.TrimSuffix(targetParamTemp, util.Comma)
}

func (ctx *Context) getInputJsonFile() error {
    if ctx.command == nil || ctx.command.jsonInputInfo == nil || ctx.command.jsonInputInfo.key == util.NullString {
        return nil
    }
    // 校验文件类型
    if !strings.HasSuffix(ctx.command.jsonInputInfo.value, meta.JsonSuffix) {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_INCORRECT_FILE_TYPE_ERROR, ctx.command.jsonInputInfo.key, meta.JsonSuffix))
    }
    realPath, err := util.CheckUploadFileSize(ctx.command.jsonInputInfo.value, ctx.command.jsonInputInfo.key, util.MaxMetadataFileSize)
    if err != nil {
        return err
    }
    jsonBytes, err := ioutil.ReadFile(realPath)
    if err != nil {
        if os.IsPermission(err) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_PARAM_FILE_PERMISSION_ERROR, ctx.command.jsonInputInfo.key))
        }
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, ctx.command.jsonInputInfo.key, err.Error()))
    }

    err = json.Unmarshal(jsonBytes, &ctx.command.jsonInputInfo.content)
    if err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_JSONINPUT_FILE_PARSE_ERROR, ctx.command.jsonInputInfo.key))
    }

    // 校验jsonInput文件的格式是否正确
    for _, v := range jsonInputParamPosition {
        if reflect.Indirect(reflect.ValueOf(ctx.command.jsonInputInfo.content)).FieldByName(v).Len() > 0 {
            return nil
        }
    }
    return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_JSONINPUT_FORMAT_ERROR, ctx.command.jsonInputInfo.key, supportJsonInputUrl))
}

// 设置profile信息
func (ctx *Context) setProfile(regionValue *meta.UserParamValue) error {
    var err error
    tempProfile := &config.Profile{Region: regionValue.Value}
    if ctx.command.hasProjectIdParam {
        projectIdKey, projectIdValue, err := ctx.getInputProjectId()
        if err != nil {
            return err
        }
        if err = tempProfile.SetProjectId(projectIdKey, projectIdValue); err != nil {
            return util.UseError.FormatError(err)
        }
    }
    if ctx.command.hasDomainIdParam || config.IsGlobalService {
        domainIdKey, domainIdValue := config.GetReservedParamValue(ctx.authParams, config.DomainId)
        if domainIdKey != util.NullString {
            ctx.domainIdParam = domainIdValue
            if err = tempProfile.SetDomainId(domainIdKey, domainIdValue.Value); err != nil {
                return util.UseError.FormatError(err)
            }
        }
    }

    if useAnonymousProfile(AkSkAuthentication, ctx.authParams) {
        err = createAndSetProfileWithAKSK(ctx, tempProfile, regionValue)
    } else if useAnonymousProfile(userAuthentication, ctx.authParams) {
        err = createAndSetProfileWithUsername(ctx, tempProfile, regionValue)
    } else if useAnonymousProfile(TokenAuthentication, ctx.authParams) {
        err = createAndSetProfileWithToken(ctx, tempProfile, regionValue)
    } else {
        err = setProfileFromConfig(ctx, tempProfile, regionValue)
    }
    return err
}

func (ctx *Context) getInputProjectId() (string, string, error) {
    // 从jsonInput获取project_id,project-id
    systemProjectIdKey, systemProjectIdValue := ctx.getJsonInputProjectId()
    if systemProjectIdKey != util.NullString {
        if systemProjectIdValue == util.NullString {
            return systemProjectIdKey, systemProjectIdValue, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, systemProjectIdKey))
        }
        err := executionWhenCustomInJsonInput(ctx, systemProjectIdValue, false)
        if err != nil {
            return systemProjectIdKey, systemProjectIdValue, util.UseError.FormatError(err)
        }
        ctx.pathParams[userProjectId] = &meta.UserParamValue{Value: systemProjectIdValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
        ctx.projectIdParam = &meta.UserParamValue{Value: systemProjectIdValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
        return systemProjectIdKey, systemProjectIdValue, nil
    }
    // 从命令行获取project_id,cli-project-id,project-id
    userParamValue, ok := ctx.authParams[userProjectId]
    if ctx.command.hasProjectIdParam && ok {
        ctx.projectIdParam = userParamValue
        return userProjectId, userParamValue.Value, nil
    }
    projectIdKey, projectIdValue := config.GetReservedParamValue(ctx.authParams, config.SystemProjectId)
    if projectIdKey != util.NullString {
        ctx.projectIdParam = projectIdValue
        return projectIdKey, projectIdValue.Value, nil
    }
    return systemProjectIdKey, systemProjectIdValue, nil
}

func (ctx *Context) getJsonInputProjectId() (string, string) {
    var projectIdKey, projectIdValue string
    if !ctx.haveParsedJsonInput() || ctx.command.jsonInputInfo.content.Path == nil {
        return projectIdKey, projectIdValue
    }
    for paramKey, paramValue := range ctx.command.jsonInputInfo.content.Path {
        if _, ok := paramValue.([]interface{}); ok {
            continue
        }
        val, err := util.InterfaceToString(paramKey, paramValue)
        if err != nil {
            continue
        }
        if paramKey == userProjectId {
            return paramKey, val
        } else if paramKey == config.SystemProjectId {
            projectIdKey = paramKey
            projectIdValue = val
        }
    }
    return projectIdKey, projectIdValue
}

func (ctx *Context) getAuthMode() meta.AuthMode {
    // obs服务只支持特定AKSK模式
    if strings.EqualFold(obsServer, ctx.command.service) {
        return meta.ObsAkSk
    }
    return ctx.profile.AuthMode
}

// 校验用户是否已经使用jsonInput传入参数
func (ctx *Context) haveParsedJsonInput() bool {
    return ctx.command != nil && ctx.command.jsonInputInfo != nil && ctx.command.jsonInputInfo.content != nil
}

func (ctx *Context) buildRequest(cliRequest *meta.CLIRequest, regionValue *meta.UserParamValue) (err error) {
    // Host,Path,Query三个参数可能会出现在debug信息中，故同时构造ctx.debugRequest的此三部分参数；其余信息只会出现在dryRun中，故只处理dryRun的情形
    ctx.buildHost(cliRequest)

    err = ctx.buildPath(cliRequest, regionValue)
    if err != nil {
        return util.UseError.FormatError(err)
    }

    err = ctx.buildQuery(cliRequest)
    if err != nil {
        return util.UseError.FormatError(err)
    }
    err = ctx.buildRequestBody(cliRequest)
    if err != nil {
        return
    }

    err = ctx.buildFormData(cliRequest)
    if err != nil {
        return
    }

    err = ctx.buildHeader(cliRequest)
    if err != nil {
        return util.UseError.FormatError(err)
    }

    err = ctx.buildCookie(cliRequest)
    if err != nil {
        return util.UseError.FormatError(err)
    }

    cliRequest.Scheme = tagHttps
    authMode := ctx.getAuthMode()
    cliRequest.AuthMode = authMode
    if ctx.profile.AuthMode == meta.XAuthToken {
        return nil
    }

    if config.IsGlobalService {
        return ctx.addDomainIdHeader(cliRequest, regionValue)
    }

    ctx.addProjectIdHeader(cliRequest, regionValue)
    return nil
}

// 全局服务的AK/SK模式时，请求头添加 "X-Domain-Id"
func (ctx *Context) addDomainIdHeader(cliRequest *meta.CLIRequest, regionValue *meta.UserParamValue) error {
    if ctx.domainIdParam != nil && ctx.domainIdParam.Value != util.NullString {
        cliRequest.Headers[xDomainId] = ctx.domainIdParam
        return nil
    }
    if ctx.profile.DomainId == util.NullString {
        setDomainIdByRemote(ctx, ctx.profile, regionValue)
    }
    if ctx.profile.DomainId != util.NullString {
        cliRequest.Headers[xDomainId] = &meta.UserParamValue{Value: ctx.profile.DomainId, IsCustom: false, IsEncrypt: false, HasParsed: true}
        return nil
    }
    return util.UseError.FormatError(util.GetMessage(util.MSG_CONFIG_AKSK_GLOBAL_MUST_ERROR))
}

// 非全局服务的AK/SK模式时，请求头添加 "X-Project-Id"
func (ctx *Context) addProjectIdHeader(cliRequest *meta.CLIRequest, regionValue *meta.UserParamValue) {
    if ctx.projectIdParam != nil && ctx.projectIdParam.Value != util.NullString {
        cliRequest.Headers[xProjectId] = ctx.projectIdParam
        return
    }
    if !ctx.command.hasProjectIdParam {
        setProjectIdByRemote(ctx, ctx.profile, regionValue)
    }
    if ctx.profile.ProjectId != util.NullString {
        cliRequest.Headers[xProjectId] = &meta.UserParamValue{Value: ctx.profile.ProjectId, IsCustom: false, IsEncrypt: false, HasParsed: true}
    }
}

func (ctx *Context) constructCLIRequest(regionValue *meta.UserParamValue) (meta.CLIRequest, error) {
    var cliRequest meta.CLIRequest
    var err error
    cliRequest = getCliRequestFromCtx(ctx)
    err = ctx.buildRequest(&cliRequest, regionValue)

    return cliRequest, err
}

// 将cli输入参数转换为内部API可识别参数
// param为注入参数
// paramsLib 内存param集合
// optionLib 内部option集合
func (ctx *Context) transformParam(paramKey string, paramValue *meta.UserParamValue, isReservedParam bool) error {
    var err error
    sysAndApi := false
    // 将参数放到ctx的对应位置
    for _, innerParam := range ParamsLib {
        requireParam := innerParam.ParamName
        paramMach, containsParamObject := checkIsParamObject(requireParam, paramKey)
        if !paramMach {
            continue
        }
        if requireParam == config.XAuthToken && ParamPosition(innerParam.Position) == header {
            return ctx.parseAndAddSysParamToCtx(paramKey, paramValue, innerParam.Format == meta.PasswordFormat)
        }
        if !isReservedParam {
            return ctx.checkAndAddApiParamToCtx(paramKey, paramValue, innerParam, containsParamObject, innerParam.Format == meta.PasswordFormat)
        }
        // 当前参数与无cli前缀的CLI系统参数重名，且无法确定为接口参数时，需询问用户参数位置归属
        if checkNeedAskUser(requireParam, paramValue.ParamType == util.NullString, containsParamObject) {
            var systemParam bool
            systemParam, sysAndApi, err = isInCustomizeBody(paramKey, paramValue.Value, containsParamObject)
            if err != nil {
                return err
            }
            if systemParam {
                paramValue.ParamType = meta.SystemTypeParam
            } else if sysAndApi {
                paramValue.ParamType = meta.SysAndApiTypeParam
            } else {
                paramValue.ParamType = meta.ApiTypeParam
            }
        }
        if paramValue.ParamType == meta.SystemTypeParam {
            return ctx.parseAndAddSysParamToCtx(paramKey, paramValue, false)
        } else if paramValue.ParamType == meta.ApiTypeParam {
            return ctx.checkAndAddApiParamToCtx(paramKey, paramValue, innerParam, containsParamObject, innerParam.Format == meta.PasswordFormat)
        } else if paramValue.ParamType == meta.SysAndApiTypeParam {
            return ctx.checkAndAddSysPlusApiParamToCtx(paramKey, paramValue, innerParam, containsParamObject, innerParam.Format == meta.PasswordFormat)
        }
    }
    if paramValue.ParamType == meta.ApiTypeParam {
        // 接口参数中不存在当前系统参数的同名参数，且入参中有cli-xx和xx时，忽略当前参数
        return nil
    }
    if isReservedParam || paramKey == userProjectId {
        return ctx.parseAndAddSysParamToCtx(paramKey, paramValue, false)
    }
    return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
}

// 解析，并向ctx添加：系统参数
func (ctx *Context) parseAndAddSysParamToCtx(paramKey string, paramValue *meta.UserParamValue, isPasswordFormat bool) error {
    if err := parseCustomParamValue(paramValue, ctx.command, ctx.inputParams, paramKey); err != nil {
        return err
    }
    if isPasswordFormat {
        paramValue.IsEncrypt = true
    }
    return ctx.putParamToCtxByPosition(option, paramKey, paramValue)
}

// 解析，校验，并向ctx添加：Api参数
func (ctx *Context) checkAndAddApiParamToCtx(paramKey string, paramValue *meta.UserParamValue, innerParam meta.InnerParam, containsParamObject, isPasswordFormat bool) error {
    if err := parseCustomParamValue(paramValue, ctx.command, ctx.inputParams, paramKey); err != nil {
        return err
    }
    if isPasswordFormat {
        paramValue.IsEncrypt = true
    }
    return ctx.checkApiParamToCtx(paramKey, paramValue, innerParam, containsParamObject)
}

// 校验，并向ctx添加：Api参数
func (ctx *Context) checkApiParamToCtx(paramKey string, paramValue *meta.UserParamValue, innerParam meta.InnerParam, containsParamObject bool) error {
    err := checkNotBodyParam(paramValue.Value, innerParam)
    if err != nil {
        return util.UseError.FormatError(err)
    }
    if !containsParamObject {
        tmpParamKey := resumeDigits(paramKey, innerParam.ParamName)
        if err = transArrayQueryParam(tmpParamKey, paramValue.Value, &innerParam); err != nil {
            return util.UseError.FormatError(err)
        }
        return ctx.putParamToCtxByPosition(ParamPosition(innerParam.Position), paramKey, paramValue)
    } else {
        return ctx.putParamToCtxByPosition(ParamPosition(innerParam.Position), paramKey, paramValue)
    }
}

// 解析，校验，并向ctx添加：系统参数 + Api参数
func (ctx *Context) checkAndAddSysPlusApiParamToCtx(paramKey string, paramValue *meta.UserParamValue, innerParam meta.InnerParam, containsParamObject, isPasswordFormat bool) error {
    if err := ctx.parseAndAddSysParamToCtx(paramKey, paramValue, false); err != nil {
        return err
    }
    if isPasswordFormat {
        paramValue.IsEncrypt = true
    }
    return ctx.checkApiParamToCtx(paramKey, paramValue, innerParam, containsParamObject)
}

// 证书处理：beta环境自动忽略证书
func SetInnerRequestFlag() {
    util.InnerRequestFlag = strings.EqualFold(meta.EnvType, meta.BetaEnvironment)
}

// 从切片中获取与表格化输出相关的CLI系统参数的值,入参的切片参数已做优先级筛选：cli-xx优先于xx
// tableParam:0.output-rows的值; 1.output-cols的值; 2.output-num的值;
func getOutPutParamsFromSlice(paramSlice []string) (tableParam [4]string) {
    if len(paramSlice) == 0 {
        return
    }
    for _, inputParam := range paramSlice {
        paramKey, paramValue := getParamDetail(inputParam)
        for k, v := range config.OutputFormatParams {
            if paramKey == v || paramKey == config.ReservedParamLib[v] {
                tableParam[k] = paramValue
                break
            }
        }
    }
    return
}

// 检查当前入参是否是CLI系统参数
func checkIsReservedParam(targetParam string) (isCliSysParam, isSysParam bool) {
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
func checkIsParamObject(requireParam, paramKey string) (paramMach, containsParamObject bool) {
    originParamKey := paramKey
    if paramKey != requireParam {
        // 将参数中数组的索引转为模板中的[N]
        originParamKey = replaceDigits(paramKey)
    }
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

// 判断当前调用的接口是否是特殊接口
func isSpecialServiceApi(service, operation string) (regionConflictApi, customizeBodyApi bool) {
    operate := service + util.RefSeparator + operation
    for _, regionConflictApi := range regionConflictApis {
        if len(regionConflictApi) >= len(operate) && strings.EqualFold(regionConflictApi[:len(operate)], operate) {
            if len(regionConflictApi) == len(operate) || regionConflictApi[len(operate)] == '/' {
                return true, false
            }
        }

    }
    for _, customizeBodyApi := range customizeBodyApis {
        if len(customizeBodyApi) >= len(operate) && strings.EqualFold(customizeBodyApi[:len(operate)], operate) {
            if len(customizeBodyApi) == len(operate) || customizeBodyApi[len(operate)] == '/' {
                return true, true
            }
        }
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
        if key == v {
            return v
        }
        cliParamKey, ok := config.ReservedParamLib[v]
        if ok && key == cliParamKey {
            return v
        }
    }
    return util.NullString
}

func parseInputParamToUserParams(command *Command, inputParams []string) (meta.UserParams, error) {
    userParams := make(meta.UserParams, len(inputParams))
    for _, param := range inputParams {
        paramKey, paramValue := getParamDetail(param)
        if paramKey == util.NullString {
            return userParams, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_FORMAT_ERROR, param))
        }
        if paramKey == paramHelp && paramValue == util.NullString {
            command.isHelp = true
        }
        if command.isAutoComplete {
            paramValue = unquoteValue(paramValue)
        }
        userParams[paramKey] = &meta.UserParamValue{Value: paramValue, IsCustom: config.IsCustom(paramValue)}
    }
    return userParams, nil
}
