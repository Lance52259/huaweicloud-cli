package cli

import (
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net/http"
    "strings"
)

const (
    scopeDomain              = "scope_domain"
    TOKEN                    = "token"
    paramAuthIdentityMethods = "--auth.identity.methods=token"
    paramAuthTokenEqual      = "--auth.identity.token.id="
    paramRegionEqual         = "--region="
    xSubjectToken            = "X-Subject-Token"
)

func isContainProject(command []string) ([]string, bool, string) {
    inputSlice := command[:]
    projectIdParamValue := config.NullString
    project := config.ParamPrefix + config.SystemProjectId + equalSign
    for index := 0; index < len(inputSlice); index++ {
        param := inputSlice[index]
        if strings.Contains(param, project) {
            _, projectIdValue := getParamDetail(param)
            return command, true, projectIdValue
        }
        // 如果存在 --project_id参数
        if strings.Contains(param, config.ParamPrefix+userProjectId+equalSign) {
            _, projectIdParamValue = getParamDetail(param)
        }
    }
    // 如果 --project-id不存在  但存在 --project_id参数
    if projectIdParamValue != config.NullString {
        command = append(command, project+projectIdParamValue)
        return command, true, projectIdParamValue
    }
    return command, false, config.NullString
}

func getParamByFormat(key string, value string) string {
    return config.ParamPrefix + key + equalSign + value
}

func buildUserAuthMap(paramMap map[string]string) {

    paramMap[config.UserName] = "auth.identity.password.user.name"
    paramMap[config.Password] = "auth.identity.password.user.password"
    paramMap[config.Domain] = "auth.identity.password.user.domain.name"
    paramMap[scopeDomain] = "auth.scope.domain.name"
    paramMap[config.Region] = config.Region
    paramMap[config.SystemProjectId] = "auth.scope.project.id"
}

func buildExchangeTokenMap(paramMap map[string]string) {
    paramMap[config.XAuthToken] = "auth.identity.token.id"
    paramMap[config.DomainId] = "auth.scope.domain.id"
    paramMap[config.Region] = "auth.scope.project.name"
    paramMap[config.SystemProjectId] = "auth.scope.project.id"
}

func isDomainToken(isProject bool, key string, paramMap map[string]string) bool {

    return !isProject && key == config.Domain && !config.IsKeyEmpty(paramMap, scopeDomain)
}

func replaceParam(inputSlice []string, paramSlice []string) ([]string, error) {
    paramMap := make(map[string]string)

    buildUserAuthMap(paramMap)
    isProject := false

    if !config.IsGlobalService {
        // 全局服务获取token时不加projectId
        inputSlice, isProject, _ = isContainProject(inputSlice)
    }

    userAuthParam := append(UserAuthentication, config.Region)
    userAuthParam = append(userAuthParam, config.SystemProjectId)
    for index := 0; index < len(inputSlice); index++ {
        key, value := getParamDetail(inputSlice[index])

        if !util.IsContainParam(key, userAuthParam) || (config.IsGlobalService && strings.EqualFold(key, config.SystemProjectId)) {
            continue
        }

        paramSlice = append(paramSlice, getParamByFormat(paramMap[key], value))
        if isDomainToken(isProject, key, paramMap) {
            paramSlice = append(paramSlice, getParamByFormat(paramMap[scopeDomain], value))
        }
    }

    return paramSlice, nil
}

func replaceExchangeTokenParam(globalService, hasProjectParam bool, profile config.Profile) ([]string, error) {
    var paramSlice []string
    if len(profile.Region) > 0 {
        paramSlice = append(paramSlice, paramRegionEqual+profile.Region)
    }
    paramSlice = append(paramSlice, paramAuthIdentityMethods)
    // 添加token信息
    paramSlice = append(paramSlice, paramAuthTokenEqual+profile.XAuthToken)
    if globalService {
        return paramSlice, nil
    }

    paramMap := make(map[string]string)
    buildExchangeTokenMap(paramMap)
    if hasProjectParam {
        if len(profile.ProjectId) > 0 {
            paramSlice = append(paramSlice, getParamByFormat(paramMap[config.SystemProjectId], profile.ProjectId))
            return paramSlice, nil
        } else {
            return paramSlice, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.Language, userProjectId))
        }
    }
    if len(profile.Region) > 0 {
        paramSlice = append(paramSlice, getParamByFormat(paramMap[config.Region], profile.Region))
    } else {
        return paramSlice, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.Language, config.Region))
    }
    return paramSlice, nil
}

func setAuthParamsByPosition(inputParams []string, ctx *Context) {
    for index := 0; index < len(inputParams); index++ {
        paramKey, _ := getParamDetail(inputParams[index])
        if strings.EqualFold(paramKey, config.Region) {
            ctx.options = append(ctx.options, inputParams[index])
        } else {
            ctx.bodyParams = append(ctx.bodyParams, inputParams[index])
        }

    }
}

func getUserAuthParam(input []string, ctx *Context) error {
    var paramSlice []string
    var err error
    str := config.ParamPrefix + "auth.identity.methods" + equalSign + config.Password
    paramSlice = append(paramSlice, str)
    paramSlice, err = replaceParam(input, paramSlice)
    if err != nil {
        util.Errorln(err)
        return nil
    }

    ctx.inputParams = paramSlice[:]
    setAuthParamsByPosition(ctx.inputParams, ctx)

    var region string
    if strings.EqualFold(meta.EnvType, "beta") {
        region = "cn-north-7"
    } else {
        region = getValueFromOptions(config.Region, ctx.inputParams)
        if len(region) == 0 {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.Language, config.Region))
        }
    }

    var command Command
    command.service = iamServer
    flag, isMultiple, operation := isOperationValid(iamServer, getTokenByPassword)
    if !flag {
        return fmt.Errorf("iam operation KeystoneCreateUserTokenByPassword is not found")
    }
    command.definition, err = getProductTemplate(command.service, operation, region, isMultiple)
    if err != nil {
        return err
    }

    getAuthTemplate(command.definition, ctx.bodyParams)
    ctx.command = &command

    return nil
}

// 构建用原有token换取调用接口的token时需要的参数
func getExchangeUserAuthParam(profile config.Profile, ctx *Context, hasProjectIdParam bool) error {
    paramSlice, err := replaceExchangeTokenParam(config.IsGlobalService, hasProjectIdParam, profile)
    if err != nil {
        return err
    }
    ctx.inputParams = paramSlice[:]
    setAuthParamsByPosition(ctx.inputParams, ctx)

    var region string
    if strings.EqualFold(meta.EnvType, "beta") {
        region = "cn-north-7"
    } else {
        region = getValueFromOptions(config.Region, ctx.inputParams)
        if len(region) == 0 {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.Language, config.Region))
        }
    }

    var command Command
    command.service = iamServer
    flag, isMultiple, operation := isOperationValid(iamServer, exchangeToken)
    if !flag {
        return fmt.Errorf("iam operation KeystoneCreateScopedToken is not found")
    }
    command.definition, err = getProductTemplate(command.service, operation, region, isMultiple)
    if err != nil {
        return err
    }
    getAuthTemplate(command.definition, ctx.bodyParams)
    ctx.command = &command
    return nil
}

func getToken(response *http.Response) (string, error) {
    if isSuccess(response.StatusCode) && response.Header[xSubjectToken] != nil {
        return response.Header[xSubjectToken][0], nil
    }

    return config.NullString, fmt.Errorf(util.GetMessage(util.MSG_AUTH_FAILED_ERROR, config.Language))
}

func processUserAuth(ctx *Context) (string, error) {
    // construct api request
    cliRequest := ctx.command.definition.Request

    err := ctx.buildPath(&cliRequest)
    if err != nil {
        return config.NullString, err
    }

    bodyStr, err := util.ConvertMapToJsonStr(cliRequest.Body)
    if err != nil {
        return config.NullString, fmt.Errorf(util.GetMessage(util.MSG_AUTH_FAILED_ERROR, config.Language))
    }
    body, err := formatRequestData(bodyStr)
    if err != nil {
        return config.NullString, fmt.Errorf(util.GetMessage(util.MSG_AUTH_FAILED_ERROR, config.Language))
    }

    url := constructUrl(cliRequest.Scheme, cliRequest.Host, cliRequest.Path, config.NullString)
    request, err := http.NewRequest(postMethod, url, body)
    if err != nil {
        return config.NullString, fmt.Errorf(util.GetMessage(util.MSG_AUTH_FAILED_ERROR, config.Language))
    }
    util.CLIDebug("processUserAuth by url:" + url)
    response, err := sendRequest(request)
    if err != nil {
        return config.NullString, fmt.Errorf(util.GetMessage(util.MSG_AUTH_FAILED_ERROR, config.Language))
    }
    return getToken(response)
}

func getBodyMap(strArr []string, value string, outParamMap map[string]interface{}) {
    if len(strArr) == 1 {
        if strArr[0] == "methods" {
            tmpValue := make([]interface{}, 1)
            outParamMap[strArr[0]] = tmpValue
            tmpValue[0] = value
        } else {
            outParamMap[strArr[0]] = value
        }
    } else {
        key := strArr[0]
        paramMap := outParamMap
        if tmpMap, ok := outParamMap[key].(map[string]interface{}); ok {
            paramMap = tmpMap
            getBodyMap(strArr[1:], value, paramMap)
        } else {
            tmpKeyMap := make(map[string]interface{})
            paramMap[key] = tmpKeyMap
            getBodyMap(strArr[1:], value, tmpKeyMap)
            return
        }
    }
}

func getAuthBody(params []string) map[string]interface{} {

    outParamMap := make(map[string]interface{})
    for index := 0; index < len(params); index++ {
        paramKey, paramValue := getParamDetail(params[index])
        strArr := strings.Split(paramKey, config.Separator)
        getBodyMap(strArr, paramValue, outParamMap)
    }

    return outParamMap
}

func getAuthTemplate(apiDef *meta.ApiDefinition, params []string) {
    var tmpParam meta.InnerParam
    var tmpParams []meta.InnerParam
    for index := 0; index < len(params); index++ {
        tmpParam.ParamName = params[index]
        tmpParams = append(tmpParams, tmpParam)
    }

    apiDef.Params = tmpParams
    apiDef.Request.Body = getAuthBody(params)
}

func getIamToken(singleCmd []string) (string, error) {

    var ctx = &Context{}
    err := getUserAuthParam(singleCmd, ctx)
    if err != nil {
        return config.NullString, err
    }

    token, err := processUserAuth(ctx)
    if err != nil {
        return config.NullString, err
    }

    return token, nil
}

// 用原有token换取调用接口的token
func exchangeCurrentToken(profile config.Profile, cliContext *Context) (config.Profile, error) {
    if string(profile.AuthMode) != TOKEN || len(profile.XAuthToken) == 0 {
        return profile, nil
    }
    paramCmd := cliContext.inputParams[:]
    tmpProfile := config.Profile{
        AuthMode:     meta.XAuthToken,
        OutputFormat: config.RawFormat,
        Region:       profile.Region,
        ProjectId:    profile.ProjectId,
        XAuthToken:   profile.GetEncryptToken(),
    }
    // 全局服务获取token时不加projectId
    paramCmd, isProject, projectId := isContainProject(paramCmd)
    if isProject && len(projectId) > 0 {
        tmpProfile.ProjectId = projectId
    }

    if regionValue := getItemValueByName(paramCmd, config.Region); len(regionValue) > 0 {
        tmpProfile.Region = regionValue
    }
    var ctx = &Context{}
    hasProjectIdParam := cliContext.command.definition.HasProjectIdParam
    err := getExchangeUserAuthParam(tmpProfile, ctx, hasProjectIdParam)
    if err != nil {
        return profile, err
    }
    token, err := processUserAuth(ctx)
    if err != nil {
        return profile, err
    }
    profile.SetEncryptToken(token)
    config.SetCurrentProfile(profile)
    util.CLIDebug("cli.Exchange Current Token successful!")
    return profile, nil
}
