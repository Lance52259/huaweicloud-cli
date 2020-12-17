// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "net/http"
    "strconv"
    "strings"
)

const (
    scopeDomain              = "scope_domain"
    TOKEN                    = "token"
    paramAuthIdentityMethods = "--auth.identity.methods=token"
    paramAuthTokenEqual      = "--auth.identity.token.id="
    xSubjectToken            = "X-Subject-Token"
)

func isContainProject(command []string) ([]string, string) {
    userProjectIdValue := util.NullString
    systemProjectIdValue := util.NullString
    for index := 0; index < len(command); index++ {
        projectIdKey, projectIdValue := getParamDetail(command[index])
        if projectIdKey == config.SystemProjectIdWithCli {
            return command, projectIdValue
        } else if projectIdKey == config.SystemProjectId {
            // 如果存在 --project-id参数
            systemProjectIdValue = projectIdValue
        } else if projectIdKey == userProjectId {
            // 如果存在 --project_id参数
            userProjectIdValue = projectIdValue
        }
    }
    // 如果 --project-id不存在  但存在 --project_id参数
    if systemProjectIdValue == util.NullString && userProjectIdValue != util.NullString {
        command = append(command, util.ParamPrefix+config.SystemProjectId+util.EqualSign+userProjectIdValue)
        return command, userProjectIdValue
    }
    return command, systemProjectIdValue
}

func getParamByFormat(key string, value string) string {
    return util.ParamPrefix + key + util.EqualSign + value
}

func buildUserAuthMap(paramMap map[string]string) {

    paramMap[config.UserName] = "auth.identity.password.user.name"
    paramMap[config.Password] = "auth.identity.password.user.password"
    paramMap[config.Domain] = "auth.identity.password.user.domain.name"
    paramMap[scopeDomain] = "auth.scope.domain.name"
    paramMap[config.SystemProjectId] = "auth.scope.project.id"
}

func buildExchangeTokenMap(paramMap map[string]string) {
    paramMap[config.XAuthToken] = "auth.identity.token.id"
    paramMap[config.DomainId] = "auth.scope.domain.id"
    paramMap[config.Region] = "auth.scope.project.name"
    paramMap[config.SystemProjectId] = "auth.scope.project.id"
}

func isDomainToken(isProject, key string, paramMap map[string]string) bool {
    return isProject == util.NullString && key == config.Domain && !config.IsKeyEmpty(paramMap, scopeDomain)
}

func replaceParam(inputSlice []string, paramSlice []string) []string {
    paramMap := make(map[string]string)

    buildUserAuthMap(paramMap)
    projectIdTemp := util.NullString
    userAuthParam := UserAuthentication

    if !config.IsGlobalService {
        // 全局服务获取token时不加projectId
        inputSlice, projectIdTemp = isContainProject(inputSlice)
        userAuthParam = append(userAuthParam, config.SystemProjectId)
    }

    for index := 0; index < len(inputSlice); index++ {
        key, value := getParamDetail(inputSlice[index])
        if standardParamKey := isContainReservedParam(key, userAuthParam); standardParamKey != util.NullString {
            // 有cli-xx时取cli-xx的值，没有的话取xx的值
            paramSlice = append(paramSlice, getParamByFormat(paramMap[standardParamKey], value))
            if isDomainToken(projectIdTemp, standardParamKey, paramMap) {
                paramSlice = append(paramSlice, getParamByFormat(paramMap[scopeDomain], value))
            }
        }
    }

    return paramSlice
}

func replaceExchangeTokenParam(globalService, hasProjectParam bool, profile config.Profile) ([]string, error) {
    var paramSlice []string
    if len(profile.Region) > 0 {
        paramSlice = append(paramSlice, paramRegion+util.EqualSign+profile.Region)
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
            return paramSlice, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, userProjectId))
        }
    }
    if len(profile.Region) > 0 {
        paramSlice = append(paramSlice, getParamByFormat(paramMap[config.Region], profile.Region))
    } else {
        return paramSlice, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.Region))
    }
    return paramSlice, nil
}

func getUserAuthParam(input []string, ctx *Context) error {
    var paramSlice []string
    var err error
    str := util.ParamPrefix + "auth.identity.methods" + util.EqualSign + config.Password
    paramSlice = append(paramSlice, str)
    ctx.bodyParams = replaceParam(input, paramSlice)

    var region string
    if strings.EqualFold(meta.EnvType, meta.BetaEnvironment) {
        region = defaultRegionValue
    } else {
        region = ctx.region
        if len(region) == 0 {
            return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.Region))
        }
    }

    var command Command
    tempLang := util.Language
    command.service = iamServer
    operation, operationList, opeErr := isOperationValid(iamServer, getTokenByPassword)
    if opeErr != nil {
        if util.Language != util.LangEn {
            return util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_SERVICE_UNAVAILABLE_ERROR, getTokenByPassword))
        }
        util.Language = util.LangCn
        operation, operationList, opeErr = isOperationValid(iamServer, getTokenByPassword)
        if opeErr != nil {
            return util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_SERVICE_UNAVAILABLE_ERROR, getTokenByPassword))
        }
    }

    command.definition, err = getProductTemplate(command.service, operation, region, operationList.IsMultiple)
    if err != nil {
        return err
    }
    util.Language = tempLang
    getAuthTemplate(command.definition, ctx.bodyParams)
    ctx.command = &command

    return nil
}

// 构建用原有token换取调用接口的token时需要的参数
func getExchangeUserAuthParam(profile config.Profile, ctx *Context, hasProjectIdParam bool) (err error) {
    ctx.bodyParams, err = replaceExchangeTokenParam(config.IsGlobalService, hasProjectIdParam, profile)
    if err != nil {
        return util.UseError.FomatError(err)
    }

    var region string
    if strings.EqualFold(meta.EnvType, meta.BetaEnvironment) {
        region = defaultRegionValue
    } else {
        region = profile.Region
        if len(region) == 0 {
            return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.Region))
        }
    }

    var command Command
    command.service = iamServer
    tempLang := util.Language
    operation, operationList, opeErr := isOperationValid(iamServer, exchangeToken)
    if opeErr != nil {
        if util.Language != util.LangEn {
            return util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_SERVICE_UNAVAILABLE_ERROR, exchangeToken))
        }
        util.Language = util.LangCn
        operation, operationList, opeErr = isOperationValid(iamServer, exchangeToken)
        if opeErr != nil {
            return util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_SERVICE_UNAVAILABLE_ERROR, exchangeToken))
        }
    }

    command.definition, err = getProductTemplate(command.service, operation, region, operationList.IsMultiple)
    if err != nil {
        return
    }
    util.Language = tempLang
    getAuthTemplate(command.definition, ctx.bodyParams)
    ctx.command = &command
    return nil
}

func getToken(response *http.Response) (string, error) {
    if isSuccess(response.StatusCode) && response.Header[xSubjectToken] != nil {
        return response.Header[xSubjectToken][0], nil
    }
    if response.Body == nil {
        return util.NullString, util.OpenApiError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, strconv.Itoa(response.StatusCode)))
    }
    bodyByte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        return util.NullString, util.OpenApiError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }

    defer func() {
        if response != nil {
            err = response.Body.Close()
        }
    }()

    return util.NullString, util.OpenApiError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, string(bodyByte)))
}

func processUserAuth(ctx *Context) (string, error) {
    // 构建api请求
    cliRequest := ctx.command.definition.Request

    err := ctx.buildPath(&cliRequest)
    if err != nil {
        return util.NullString, util.UseError.FomatError(err)
    }

    bodyStr, err := util.ConvertMapToJsonStr(cliRequest.Body)
    if err != nil {
        return util.NullString, util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    body, err := formatRequestData(bodyStr)
    if err != nil {
        return util.NullString, util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }

    url := constructUrl(cliRequest.Scheme, cliRequest.Host, cliRequest.Path, util.NullString)
    request, err := http.NewRequest(postMethod, url, body)
    if err != nil {
        return util.NullString, util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    util.CLIDebug("Request url: " + url)
    response, err := sendRequest(request, false)
    if err != nil {
        return util.NullString, err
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
        strArr := strings.Split(paramKey, util.Separator)
        getBodyMap(strArr, paramValue, outParamMap)
    }

    return outParamMap
}

func getAuthTemplate(apiDef *meta.ApiDefinition, params []string) {
    var tmpParam meta.InnerParam
    var tmpParams []meta.InnerParam
    for index := 0; index < len(params); index++ {
        paramKey, _ := getParamDetail(params[index])
        tmpParam.ParamName = paramKey
        tmpParams = append(tmpParams, tmpParam)
    }

    apiDef.Params = tmpParams
    apiDef.Request.Body = getAuthBody(params)
}

func getIamToken(singleCmd []string, regionId string) (string, error) {

    var ctx = &Context{region: regionId}
    err := getUserAuthParam(singleCmd, ctx)
    if err != nil {
        return util.NullString, err
    }

    token, err := processUserAuth(ctx)
    if err != nil {
        return util.NullString, err
    }

    return token, nil
}

// 用原有token换取调用接口的token
func exchangeCurrentToken(profile config.Profile, cliContext *Context) (config.Profile, error) {
    if string(profile.AuthMode) != TOKEN || len(profile.XAuthToken) == 0 {
        return profile, nil
    }
    paramCmd := cliContext.inputParams[:]
    currentToken, err := profile.GetEncryptToken()
    if err != nil || currentToken == util.NullString {
        return profile, util.CliError.FomatError(err)
    }
    tmpProfile := config.Profile{
        AuthMode:   meta.XAuthToken,
        Region:     profile.Region,
        ProjectId:  profile.ProjectId,
        XAuthToken: currentToken,
    }
    // 全局服务获取token时不加projectId
    _, projectId := isContainProject(paramCmd)
    if len(projectId) > 0 {
        tmpProfile.ProjectId = projectId
    }

    if len(cliContext.region) > 0 {
        tmpProfile.Region = cliContext.region
    }
    var ctx = &Context{}
    hasProjectIdParam := cliContext.command.definition.HasProjectIdParam
    err = getExchangeUserAuthParam(tmpProfile, ctx, hasProjectIdParam)
    if err != nil {
        return profile, err
    }
    token, err := processUserAuth(ctx)
    if err != nil {
        return profile, err
    }
    if err := profile.SetEncryptToken(token); err != nil {
        return profile, util.CliError.FomatError(err)
    }
    config.SetCurrentProfile(profile)
    util.CLIDebug("Exchange successful.")
    return profile, nil
}

func getCredential(request *http.Request, authMode meta.AuthMode) (err error) {
    currentProfile := config.GetCurrentProfile()

    switch authMode {
    case meta.XAuthToken:
        token, err := currentProfile.GetEncryptToken()
        if err != nil {
            return util.CliError.FomatError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.XAuthToken, err.Error()))
        }
        if token == util.NullString {
            return util.UseError.FomatError(util.GetMessageWithTwoParam(util.MSG_CONFIG_PARAM_EMPTY_ERROR, string(meta.XAuthToken), config.XAuthToken))
        }
        request.Header.Add(config.XAuthToken, token)
    case meta.ObAkSk:
        accessKeyId, secretAccessKey, securityToken, obsAkSkErr := currentProfile.GetProfileEncryptAKSKSecToken()
        if obsAkSkErr != nil {
            return obsAkSkErr
        }
        err = util.GetCredentialOBSAKSK(request, accessKeyId, secretAccessKey, securityToken)
    case meta.AkSk:
        fallthrough
    default:
        accessKeyId, secretAccessKey, AkSkErr := currentProfile.GetProfileEncryptAKSK()
        if AkSkErr != nil {
            return AkSkErr
        }
        err = util.GetCredentialAKSK(request, accessKeyId, secretAccessKey)
    }

    return err
}

// 当传入AKSK进行授权时，构建mode为AKSK的profile
func createAndSetAnonymousProfile(cliContext *Context) error {
    inputProfile, profileKey := getReservedItemValueByName(cliContext.options, config.ProfileField)
    if len(inputProfile) > 0 {
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_PROFILE_FORBID_ERROR, profileKey))
    }

    anonymousProfile := config.Profile{
        AuthMode: meta.AkSk,
    }
    key, err := util.GenerateRandomData(util.WorkCrypterLen)
    if err != nil {
        util.CLIDebug("Failed to generate key.")
        return util.CliError.FomatError(util.GetMessage(util.MSG_AUTH_FAILED_PARAM_SET_ERROR))
    }
    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
    if err != nil {
        util.CLIDebug("Failed to generate nonce.")
        return util.CliError.FomatError(util.GetMessage(util.MSG_AUTH_FAILED_ERROR))
    }
    anonymousProfile.SetConfiguration(&config.Configuration{Crypter: key, Nonce: nonceStr})
    ak, sk, domainId := cliContext.getAnonymousAKSK()
    if ak == util.NullString {
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_AKSK_REQUIRED_MISSING_ERROR, config.AccessKey))
    }
    if sk == util.NullString {
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_AKSK_REQUIRED_MISSING_ERROR, config.SecretKey))
    }
    if config.IsGlobalService && len(domainId) == 0 {
        return util.UseError.FomatError(util.GetMessage(util.MSG_DOMAINId_REQUIRED_MISSING_ERROR))
    }
    if err := anonymousProfile.SetEncryptAkAndSk(ak, sk); err != nil {
        return util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    if err := anonymousProfile.SetDomainId(domainId); err != nil {
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    cliContext.profile = &anonymousProfile
    config.SetCurrentProfile(anonymousProfile)

    return nil
}

// 当传入username,password,domain进行授权时，构建mode为token的profile
func createAndSetUserProfile(cliContext *Context) error {
    paramCheck := cliContext.useAnonymousParamCheck()
    if len(paramCheck) != 0 {
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_USERNAME_REQUIRED_MISSING_ERROR, strings.Join(paramCheck, util.Comma)))
    }

    inputProfile, profileKey := getReservedItemValueByName(cliContext.options, config.ProfileField)
    if len(inputProfile) > 0 {
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_PROFILE_FORBID_WHEN_USERNAME_ERROR, profileKey))
    }

    anonymousProfile := config.Profile{
        AuthMode: meta.XAuthToken,
    }
    key, err := util.GenerateRandomData(util.WorkCrypterLen)
    if err != nil {
        util.CLIDebug("Failed to generate key.")
        return util.CliError.FomatError(util.GetMessage(util.MSG_AUTH_FAILED_PARAM_SET_ERROR))
    }
    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
    if err != nil {
        util.CLIDebug("Failed to generate nonce.")
        return util.CliError.FomatError(util.GetMessage(util.MSG_AUTH_FAILED_PARAM_SET_ERROR))
    }
    anonymousProfile.SetConfiguration(&config.Configuration{Crypter: key, Nonce: nonceStr})

    // ParamsLib为全局变量，在getIamToken时会被修改。然后执行getLamToken操作后，需要恢复ParamsLib。
    // 所以在做getIamToken之前，使用临时变量apiParamsLib保存paramsLib的值
    apiParamsLib := ParamsLib
    token, err := getIamToken(cliContext.authParams, cliContext.region)
    if err != nil {
        return err
    }

    ParamsLib = apiParamsLib
    if err := anonymousProfile.SetEncryptToken(token); err != nil {
        return util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    cliContext.profile = &anonymousProfile
    config.SetCurrentProfile(anonymousProfile)
    return nil
}
