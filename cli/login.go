// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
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
    authIdentityMethods = "auth.identity.methods"
    domainIdScope       = "auth.scope.domain.id"
    domainNameScope     = "auth.scope.domain.name"
    xSubjectToken       = "X-Subject-Token"
)

func buildAgencyTokenMap(paramMap map[string]string) {
    paramMap[config.AgencyDomainId] = "auth.identity.assume_role.domain_id"
    paramMap[config.AgencyDomainName] = "auth.identity.assume_role.domain_name"
    paramMap[config.AgencyName] = "auth.identity.assume_role.agency_name"
    paramMap[config.SystemProjectId] = "auth.scope.project.id"
    paramMap[config.Region] = "auth.scope.project.name"
}

func buildAccountTokenMap(paramMap map[string]string) {
    paramMap[config.UserName] = "auth.identity.password.user.name"
    paramMap[config.Password] = "auth.identity.password.user.password"
    paramMap[config.Domain] = "auth.identity.password.user.domain.name"
    paramMap[config.SystemProjectId] = "auth.scope.project.id"
    paramMap[config.Region] = "auth.scope.project.name"
}

func buildExchangeTokenMap(paramMap map[string]string) {
    paramMap[config.XAuthToken] = "auth.identity.token.id"
    paramMap[config.Region] = "auth.scope.project.name"
    paramMap[config.SystemProjectId] = "auth.scope.project.id"
}

func buildAuthScopeParam(params meta.UserParams, hasProjectIdParam bool, paramMap map[string]string, profile *config.Profile) error {
    if hasProjectIdParam && profile.ProjectId != util.NullString {
        params[paramMap[config.SystemProjectId]] = &meta.UserParamValue{Value: profile.ProjectId, IsCustom: false, IsEncrypt: false, HasParsed: true}
        return nil
    }
    if profile.Region != util.NullString {
        params[paramMap[config.Region]] = &meta.UserParamValue{Value: profile.Region, IsCustom: false, IsEncrypt: false, HasParsed: true}
        return nil
    }
    return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli))
}

func replaceObtainTokenParam(authParam meta.UserParams, hasProjectIdParam bool, profile *config.Profile) (meta.UserParams, error) {
    paramMap := make(map[string]string)
    params := meta.UserParams{authIdentityMethods: &meta.UserParamValue{Value: "password", IsCustom: false, IsEncrypt: false, HasParsed: true}}

    buildAccountTokenMap(paramMap)
    for key, authParamValue := range authParam {
        if standardParamKey := isContainReservedParam(key, config.AccountAuthentication); standardParamKey != util.NullString {
            // 有cli-xx时取cli-xx的值，没有的话取xx的值
            params[paramMap[standardParamKey]] = authParamValue
        }
    }
    if profile.AuthMode == meta.Agency || config.IsGlobalService {
        buildTokenScopeWhenAgencyOrGlobal(authParam, params)
        return params, nil
    }
    err := buildAuthScopeParam(params, hasProjectIdParam, paramMap, profile)
    return params, err
}

func replaceExchangeTokenParam(hasProjectIdParam bool, profile *config.Profile) (meta.UserParams, error) {
    params := meta.UserParams{authIdentityMethods: &meta.UserParamValue{Value: "token", IsCustom: false, IsEncrypt: false, HasParsed: true}}
    // 添加token信息
    tempToken, err := profile.GetEncryptToken()
    if err != nil {
        return params, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.XAuthToken, err.Error()))
    }

    if tempToken == util.NullString {
        return params, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.XAuthToken), config.XAuthTokenWithCli))
    }

    paramMap := make(map[string]string)
    buildExchangeTokenMap(paramMap)
    params[paramMap[config.XAuthToken]] = &meta.UserParamValue{Value: tempToken, IsCustom: false, IsEncrypt: true, HasParsed: true}
    if config.IsGlobalService {
        return params, nil
    }
    err = buildAuthScopeParam(params, hasProjectIdParam, paramMap, profile)
    return params, err
}

func getAccountAuthParam(authParam meta.UserParams, hasProjectIdParam bool, getTokenCtx *Context, regionValue *meta.UserParamValue) error {
    bodyParams, err := replaceObtainTokenParam(authParam, hasProjectIdParam, getTokenCtx.profile)
    if err != nil {
        return util.UseError.FormatError(err)
    }
    getTokenCtx.bodyParams = bodyParams
    return checkAndGetAuthYaml(getAccountTokenApi, getTokenCtx, regionValue)
}

func buildExchangeTokenCtx(hasProjectIdParam bool, changeTokenCtx *Context, regionValue *meta.UserParamValue) error {
    bodyParam, err := replaceExchangeTokenParam(hasProjectIdParam, changeTokenCtx.profile)
    if err != nil {
        return util.UseError.FormatError(err)
    }
    changeTokenCtx.bodyParams = bodyParam
    return checkAndGetAuthYaml(exchangeTokenApi, changeTokenCtx, regionValue)
}

func checkAndGetAuthYaml(apiName string, getTokenCtx *Context, regionValue *meta.UserParamValue) error {
    authCommand := &Command{service: iamServer, operation: apiName, isAutoComplete: util.InteractiveMode}
    tempLang := util.RequestHeaderLang
    operationList, err := isOperationValid(authCommand)
    if err != nil {
        if util.RequestHeaderLang == util.RequestHeaderCn || internationalFlag == config.TrueStr {
            return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_SERVICE_UNAVAILABLE_ERROR, apiName))
        }
        util.RequestHeaderLang = util.RequestHeaderCn
        operationList, err = isOperationValid(authCommand)
        if err != nil {
            return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_SERVICE_UNAVAILABLE_ERROR, apiName))
        }
    }
    authCommand.isMultiple = operationList.IsMultiple
    region := regionValue
    if util.InnerFlag {
        region = &meta.UserParamValue{Value: defaultRegionValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
    }
    addApiVersionInfo(authCommand, region.Value)
    authCommand.definition, err = getProductTemplate(authCommand, region)
    if err != nil {
        return err
    }
    util.RequestHeaderLang = tempLang
    if len(getTokenCtx.bodyParams) > 0 {
        if err = getAuthTemplate(authCommand.definition, getTokenCtx.bodyParams); err != nil {
            return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_SERVICE_API_PARAM_CHANGED_ERROR, apiName))
        }
    }
    getTokenCtx.command = authCommand
    return nil
}

func getToken(response *http.Response) (string, error) {
    if response == nil {
        return util.NullString, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "response is null."))
    }
    if util.IsSuccess(response.StatusCode) && len(response.Header[xSubjectToken]) > 0 {
        if response.Header[xSubjectToken][0] != util.NullString {
            return response.Header[xSubjectToken][0], nil
        }
        return util.NullString, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "there is no token in the response header."))
    }
    if response.Body == nil {
        return util.NullString, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "API response status code is "+strconv.Itoa(response.StatusCode)))
    }
    bodyByte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        return util.NullString, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }

    defer response.Body.Close()

    return util.NullString, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, string(bodyByte)))
}

// 构造获取token时的request
func buildTokenRequest(ctx *Context, regionValue *meta.UserParamValue) (*http.Request, error) {
    var request *http.Request
    // 构建api请求
    if ctx == nil || ctx.command == nil || ctx.command.definition == nil {
        return request, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "failed to obtain API details"))
    }
    cliRequest := getCliRequestFromCtx(ctx)

    err := ctx.buildPath(&cliRequest, regionValue)
    if err != nil {
        return request, util.UseError.FormatError(err)
    }

    bodyStr, err := util.ConvertMapToJsonStr(cliRequest.Body)
    if err != nil {
        return request, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    body, err := formatRequestData(bodyStr)
    if err != nil {
        return request, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }

    url := constructUrl(cliRequest.Scheme, cliRequest.Host, cliRequest.Path, cliRequest.Query)
    debugUrl := constructUrl(cliRequest.Scheme, ctx.debugRequest.Host, ctx.debugRequest.Path, ctx.debugRequest.Query)
    request, err = http.NewRequest(cliRequest.Method, url, body)
    if err != nil {
        return request, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    util.CLIDebug("RequestUrl: " + debugUrl)
    return request, nil
}

func processAccountAuth(ctx *Context, regionValue *meta.UserParamValue) (string, error) {
    request, err := buildTokenRequest(ctx, regionValue)
    if err != nil {
        return util.NullString, err
    }
    response, err := sendRequest(request, -1)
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

func getAuthBody(params meta.UserParams) map[string]interface{} {
    outParamMap := make(map[string]interface{})
    for paramKey, paramValue := range params {
        strArr := strings.Split(paramKey, util.Separator)
        getBodyMap(strArr, paramValue.Value, outParamMap)
    }
    return outParamMap
}

func getAuthTemplate(apiDef *meta.ApiDefinition, params meta.UserParams) error {
    for paramKey := range params {
        if paramKey == authIdentityMethods {
            paramKey = paramKey + ".1"
        }
        _, err := getInnerParam(paramKey, apiDef.Params)
        if err != nil {
            return err
        }
    }
    apiDef.Request.Body = getAuthBody(params)
    return nil
}

func getIamToken(authParam meta.UserParams, hasProjectIdParam bool, profile *config.Profile, regionValue *meta.UserParamValue) error {
    getTokenCtx := initializeNewCLIContext()
    getTokenCtx.profile = profile
    if err := getAccountAuthParam(authParam, hasProjectIdParam, getTokenCtx, regionValue); err != nil {
        return err
    }

    token, err := processAccountAuth(getTokenCtx, regionValue)
    if err != nil {
        return err
    }
    if err = profile.SetEncryptToken(config.XAuthTokenWithCli, []byte(token)); err != nil {
        return util.CliError.FormatError(err)
    }
    return nil
}

// 用原有token换取调用接口的token
func exchangeCurrentToken(hasProjectId bool, profile *config.Profile, regionValue *meta.UserParamValue) error {
    if profile.AuthMode != meta.XAuthToken || len(profile.XAuthToken) == 0 {
        return nil
    }
    exchangeTokenCtx := initializeNewCLIContext()
    exchangeTokenCtx.profile = profile
    if err := buildExchangeTokenCtx(hasProjectId, exchangeTokenCtx, regionValue); err != nil {
        return err
    }
    token, err := processAccountAuth(exchangeTokenCtx, regionValue)
    if err != nil {
        return err
    }
    if err := profile.SetEncryptToken(config.XAuthToken, []byte(token)); err != nil {
        return util.CliError.FormatError(err)
    }
    util.CLIDebug("Token exchanged.")
    return nil
}

func getCredential(request *http.Request, currentProfile *config.Profile, authMode meta.AuthMode, debugRequestHost string) (err error) {
    switch authMode {
    case meta.XAuthToken:
        token, err := currentProfile.GetEncryptToken()
        if err != nil {
            return util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.XAuthToken, err.Error()))
        }
        if token == util.NullString {
            return util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.XAuthToken), config.XAuthTokenWithCli))
        }
        request.Header.Add(config.XAuthToken, token)
    case meta.ObsAkSk:
        accessKeyId, secretAccessKey, securityToken, obsAkSkErr := currentProfile.GetProfileEncryptAKSKSecToken()
        if obsAkSkErr != nil {
            return util.UseError.FormatError(obsAkSkErr)
        }
        err = util.GetCredentialOBSAKSK(request, []byte(accessKeyId), []byte(secretAccessKey), []byte(securityToken), debugRequestHost)
        util.ClearStringMemory(accessKeyId, secretAccessKey, securityToken)
    case meta.AkSk:
        fallthrough
    default:
        accessKeyId, secretAccessKey, securityToken, akSkErr := currentProfile.GetProfileEncryptAKSKSecToken()
        if akSkErr != nil {
            return util.UseError.FormatError(akSkErr)
        }
        err = util.GetCredentialAKSK(request, []byte(accessKeyId), []byte(secretAccessKey), []byte(securityToken))
        util.ClearStringMemory(accessKeyId, secretAccessKey, securityToken)
    }

    return err
}

// 当传入AK/SK进行认证时，构建mode为AKSK的profile
func createAndSetProfileByAKSK(cliContext *Context, tempProfile *config.Profile, regionValue *meta.UserParamValue) error {
    modeKey, modeValue := config.GetReservedParamValue(cliContext.options, config.Mode)
    if modeKey != util.NullString && modeValue.Value != string(meta.AkSk) {
        return util.UseError.FormatError(util.GetMessageWithThreeParam(util.MSG_MODE_CANNOT_DIFFERENT_WITH_OTHERS_ERROR, string(meta.AkSk), modeKey, string(meta.AkSk)))
    }
    if err := buildTempAKSKProfile(cliContext, tempProfile); err != nil {
        return err
    }
    cliContext.profile = tempProfile

    return nil
}

// 根据命令中的AK/SK构造临时profile
func buildTempAKSKProfile(cliContext *Context, tempProfile *config.Profile) error {
    err := config.AllParamForAkSkExist(cliContext.authParams)
    if err != nil {
        return util.UseError.FormatError(err)
    }
    tempProfile.AuthMode = meta.AkSk
    err = config.SetConfigKeyAndNonce(tempProfile)
    if err != nil {
        return util.CliError.FormatError(err)
    }
    err = config.SetAKSKAuthParam(cliContext.authParams, tempProfile)
    if err != nil {
        util.CliLogError(err)
    }
    return err
}

// 根据命令中的用户名密码预构造临时profile
func buildTempTokenProfile(cliContext *Context, tempProfile *config.Profile) error {
    err := allParamForAccountExist(cliContext.authParams)
    if err != nil {
        return util.UseError.FormatError(err)
    }
    tempProfile.AuthMode = meta.XAuthToken
    if err := config.SetConfigKeyAndNonce(tempProfile); err != nil {
        return util.CliError.FormatError(err)
    }
    return nil
}

// 当传入username,password,domain进行认证时,构建mode为token的profile
func createAndSetProfileByAccount(cliContext *Context, tempProfile *config.Profile, regionValue *meta.UserParamValue) error {
    if err := buildTempTokenProfile(cliContext, tempProfile); err != nil {
        return err
    }
    if err := getIamToken(cliContext.authParams, cliContext.command.hasProjectIdParam, tempProfile, regionValue); err != nil {
        return err
    }
    util.CLIDebug("Token obtained.")
    cliContext.profile = tempProfile
    return nil
}

// 根据命令中的入参token创建临时profile
func buildTempInputTokenProfile(cliContext *Context, tempProfile *config.Profile) error {
    tokenKey, tokenValue := config.GetReservedParamValue(cliContext.authParams, config.XAuthToken)
    if err := config.SetConfigKeyAndNonce(tempProfile); err != nil {
        return util.CliError.FormatError(err)
    }

    if err := tempProfile.SetEncryptToken(tokenKey, []byte(tokenValue.Value)); err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    tempProfile.AuthMode = meta.XAuthToken
    return nil
}

// 当传入X-Auth-Token进行认证时，构建mode为token的profile
func createAndSetProfileByToken(cliContext *Context, tempProfile *config.Profile, regionValue *meta.UserParamValue) error {
    modeKey, modeValue := config.GetReservedParamValue(cliContext.options, config.Mode)
    if modeKey != util.NullString && modeValue.Value != string(meta.XAuthToken) {
        return util.UseError.FormatError(util.GetMessageWithThreeParam(util.MSG_MODE_CANNOT_DIFFERENT_WITH_OTHERS_ERROR, string(meta.XAuthToken), modeKey, string(meta.XAuthToken)))
    }
    if err := buildTempInputTokenProfile(cliContext, tempProfile); err != nil {
        return err
    }
    if err := exchangeCurrentToken(cliContext.command.hasProjectIdParam, tempProfile, regionValue); err != nil {
        util.CliLogWarning("Failed to exchange token. Cause: " + err.Error())
        util.CLIDebug("Failed to exchange token. Cause: " + err.Error())
        util.Warnln(util.GetMessage(util.MSG_EXCHANGE_CURRENT_TOKEN_FAILED_TIP))
    }

    cliContext.profile = tempProfile
    return nil
}
