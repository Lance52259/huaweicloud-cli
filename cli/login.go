// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "math"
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
    // 如果是使用agency认证模式，或者是全局服务，可省略scope字段，IAM默认获取domain级别的token
    if profile.AuthMode == meta.Agency || config.IsGlobalService {
        return params, nil
    }
    err := buildAuthScopeParam(params, hasProjectIdParam, paramMap, profile)
    return params, err
}

func replaceExchangeTokenParam(hasProjectIdParam, forAgency bool, profile *config.Profile) (meta.UserParams, error) {
    params := meta.UserParams{authIdentityMethods: &meta.UserParamValue{Value: "token", IsCustom: false, IsEncrypt: false, HasParsed: true}}
    // 添加token信息
    tempToken, err := profile.GetEncryptToken()
    if err != nil {
        return params, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.XAuthToken, err.Error()))
    }

    if tempToken == nil {
        return params, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.XAuthToken), config.XAuthTokenWithCli))
    }

    paramMap := make(map[string]string)
    buildExchangeTokenMap(paramMap)
    params[paramMap[config.XAuthToken]] = &meta.UserParamValue{Value: string(tempToken), IsCustom: false, IsEncrypt: true, HasParsed: true}
    if forAgency || config.IsGlobalService {
        return params, nil
    }
    err = buildAuthScopeParam(params, hasProjectIdParam, paramMap, profile)
    return params, err
}

func getAccountAuthParam(authParam meta.UserParams, hasProjectIdParam bool, getTokenCtx *Context, regionValue *meta.UserParamValue) error {
    bodyParams, err := replaceObtainTokenParam(authParam, hasProjectIdParam, getTokenCtx.profile)
    if err != nil {
        return util.UseTagError(err)
    }
    getTokenCtx.bodyParams = bodyParams
    return buildIAMCommand(getAccountTokenApi, getTokenCtx, regionValue)
}

func buildExchangeTokenCtx(hasProjectIdParam, forAgency bool, changeTokenCtx *Context, regionValue *meta.UserParamValue) error {
    bodyParam, err := replaceExchangeTokenParam(hasProjectIdParam, forAgency, changeTokenCtx.profile)
    if err != nil {
        return util.UseTagError(err)
    }
    changeTokenCtx.bodyParams = bodyParam
    return buildIAMCommand(exchangeTokenApi, changeTokenCtx, regionValue)
}

// 构建访问iam服务时使用的command对象
func buildIAMCommand(apiName string, iamContext *Context, regionValue *meta.UserParamValue) error {
    iamCommand := &Command{service: iamServer, operation: apiName, isAutoComplete: util.InteractiveMode,
        customProfile: iamContext.profile,
        definition: &meta.ApiDefinition{Request: meta.CLIRequest{
            Scheme: tagHttps, XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8",
        }}}
    region := regionValue
    if meta.IsBetaEnv() {
        region = &meta.UserParamValue{Value: defaultRegionValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
    }
    if iamApiHost == util.NullString {
        iamApiHost = buildIAMServiceHost(iamCommand, region.Value)
    }
    iamCommand.definition.Request.Host = iamApiHost
    err := buildIAMApiCommand(iamCommand, apiName)
    if err != nil {
        return err
    }
    if len(iamContext.bodyParams) > 0 {
        iamCommand.definition.Request.Body = getAuthBody(iamContext.bodyParams)
    }
    iamContext.command = iamCommand
    return nil
}

// 构建调用IAM服务的API所需的请求模板
func buildIAMApiCommand(iamCommand *Command, apiName string) error {
    switch apiName {
    case getAccountTokenApi, exchangeTokenApi, getAgencyTokenApi:
        iamCommand.definition.Request.Path = "/v3/auth/tokens"
        iamCommand.definition.Request.Method = util.PostMethod
        return nil
    case getDomainIdApi:
        iamCommand.definition.Request.Path = "/v3/auth/domains"
        iamCommand.definition.Request.Method = util.GetMethod
        return nil
    case createProjectIdApi:
        iamCommand.definition.Request.Path = "/v3/projects"
        iamCommand.definition.Request.Method = util.PostMethod
        return nil
    case listRegionsApi:
        iamCommand.definition.Request.Path = "/v3/regions"
        iamCommand.definition.Request.Method = util.GetMethod
        return nil
    case getProjectIdApi:
        iamCommand.definition.Request.Path = "/v3/projects"
        iamCommand.definition.Request.Method = util.GetMethod
        iamCommand.definition.Params = []meta.InnerParam{
            {ParamName: "name", ParamType: string(stringType), Position: string(query), Required: false, SpecType: meta.CommonFormat, Explode: false},
            {ParamName: "parent_id", ParamType: string(stringType), Position: string(query), Required: false, SpecType: meta.CommonFormat, Explode: false},
            {ParamName: "per_page", ParamType: string(integerType), Position: string(query), Required: false, Minimum: 1, Maximum: 5000, SpecType: meta.CommonFormat, Explode: false},
            {ParamName: "page", ParamType: string(integerType), Position: string(query), Required: false, Minimum: 1, Maximum: math.MaxInt64, SpecType: meta.CommonFormat, Explode: false},
        }
        return nil
    default:
        return util.CliTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, apiName))
    }
}

func getToken(response *http.Response) (string, error) {
    if response == nil {
        return util.NullString, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "response is null."))
    }
    util.RecordRequestId(response, true)
    if util.IsSuccess(response.StatusCode) && len(response.Header[xSubjectToken]) > 0 {
        if response.Header[xSubjectToken][0] != util.NullString {
            return response.Header[xSubjectToken][0], nil
        }
        return util.NullString, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "there is no token in the response header."))
    }
    util.CLIDebug(fmt.Sprintf("API response status code is %v.", response.StatusCode))
    if response.Body == nil {
        return util.NullString, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "API response status code is "+strconv.Itoa(response.StatusCode)))
    }
    bodyByte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        return util.NullString, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    defer response.Body.Close()
    return util.NullString, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, string(bodyByte)))
}

// 构造获取token时的request
func buildTokenRequest(ctx *Context, regionValue *meta.UserParamValue) (*http.Request, error) {
    var request *http.Request
    // 构建api请求
    if ctx == nil || ctx.command == nil || ctx.command.definition == nil {
        return request, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "failed to obtain API details"))
    }
    cliRequest := getCliRequestFromCtx(ctx)

    err := ctx.buildPath(&cliRequest, regionValue)
    if err != nil {
        return request, util.UseTagError(err)
    }

    bodyStr, err := util.ConvertMapToJsonStr(cliRequest.Body)
    if err != nil {
        return request, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    body, err := formatRequestData(bodyStr)
    if err != nil {
        return request, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }

    url := constructUrl(cliRequest.Scheme, cliRequest.Host, cliRequest.Path, cliRequest.Query)
    debugUrl := constructUrl(cliRequest.Scheme, ctx.debugRequest.Host, ctx.debugRequest.Path, ctx.debugRequest.Query)
    request, err = http.NewRequest(cliRequest.Method, url, body)
    if err != nil {
        return request, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    util.CLIDebug("RequestUrl: " + debugUrl)
    return request, nil
}

func processAccountAuth(ctx *Context, regionValue *meta.UserParamValue) (string, error) {
    request, err := buildTokenRequest(ctx, regionValue)
    if err != nil {
        return util.NullString, err
    }
    response, err := sendRequest(request, 1)
    if err != nil {
        return util.NullString, util.OpenApiTagError(err)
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
        return err
    }
    util.ClearStringMemory(token)
    util.CLIDebug("Token obtained.")
    return nil
}

// 用原有token换取调用接口的token
func exchangeCurrentToken(hasProjectId, forAgency bool, profile *config.Profile, regionValue *meta.UserParamValue) error {
    if profile.AuthMode != meta.XAuthToken || len(profile.XAuthToken) == 0 {
        return nil
    }
    exchangeTokenCtx := initializeNewCLIContext()
    exchangeTokenCtx.profile = profile
    if err := buildExchangeTokenCtx(hasProjectId, forAgency, exchangeTokenCtx, regionValue); err != nil {
        return err
    }
    token, err := processAccountAuth(exchangeTokenCtx, regionValue)
    if err != nil {
        return err
    }
    if err = profile.SetEncryptToken(config.XAuthToken, []byte(token)); err != nil {
        return util.CliTagError(err)
    }
    util.ClearStringMemory(token)
    util.CLIDebug("Token exchanged.")
    return nil
}

func getCredential(request *http.Request, currentProfile *config.Profile, authMode meta.AuthMode, debugRequestHost string) (err error) {
    switch authMode {
    case meta.XAuthToken:
        token, err := currentProfile.GetEncryptToken()
        if err != nil {
            return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.XAuthToken, err.Error()))
        }
        if token == nil {
            return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.XAuthToken), config.XAuthTokenWithCli))
        }
        request.Header.Add(config.XAuthToken, string(token))
        util.ClearByteMemory(token)
    case meta.ObsAkSk:
        accessKeyId, secretAccessKey, securityToken, obsAkSkErr := currentProfile.GetProfileEncryptAKSKSecToken()
        if obsAkSkErr != nil {
            return util.UseTagError(obsAkSkErr)
        }
        err = util.GetCredentialOBSAKSK(request, accessKeyId, secretAccessKey, securityToken, debugRequestHost)
        util.ClearByteMemory(accessKeyId, secretAccessKey, securityToken)
    case meta.DerivedAkSk:
        accessKeyId, secretAccessKey, _, akSkErr := currentProfile.GetProfileEncryptAKSKSecToken()
        if akSkErr != nil {
            return util.UseTagError(akSkErr)
        }
        request.Header.Add(util.HeaderHost, "test")
        err = util.SignDerivedAKSK(request, string(accessKeyId), string(secretAccessKey), "iotdm", currentProfile.Region)
        util.ClearByteMemory(accessKeyId, secretAccessKey)
    case meta.AkSk:
        fallthrough
    default:
        accessKeyId, secretAccessKey, securityToken, akSkErr := currentProfile.GetProfileEncryptAKSKSecToken()
        if akSkErr != nil {
            return util.UseTagError(akSkErr)
        }
        err = util.GetCredentialAKSK(request, accessKeyId, secretAccessKey, securityToken)
        util.ClearByteMemory(accessKeyId, secretAccessKey, securityToken)
    }
    return err
}

// 当传入AK/SK进行认证时，构建mode为AKSK的profile
func createAndSetProfileByAKSK(cliContext *Context, tempProfile *config.Profile) error {
    modeKey, modeValue := config.GetReservedParamValue(cliContext.options, config.Mode)
    if modeKey != util.NullString && modeValue.Value != string(meta.AkSk) {
        return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_MODE_CANNOT_DIFFERENT_WITH_OTHERS_ERROR, string(meta.AkSk), modeKey, string(meta.AkSk)))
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
        return util.UseTagError(err)
    }
    tempProfile.AuthMode = meta.AkSk
    err = config.SetConfigKeyAndNonce(tempProfile)
    if err != nil {
        return util.CliTagError(err)
    }
    return config.SetAKSKAuthParam(cliContext.authParams, tempProfile)
}

// 根据命令中的用户名密码预构造临时profile
func buildTempTokenProfile(cliContext *Context, tempProfile *config.Profile) error {
    err := allParamForAccountExist(cliContext.authParams)
    if err != nil {
        return util.UseTagError(err)
    }
    tempProfile.AuthMode = meta.XAuthToken
    if err := config.SetConfigKeyAndNonce(tempProfile); err != nil {
        return util.CliTagError(err)
    }
    return nil
}

// 当传入username,password,domain进行认证时,构建mode为token的profile
func createAndSetProfileByAccount(cliContext *Context, tempProfile *config.Profile, regionValue *meta.UserParamValue) error {
    if err := buildTempTokenProfile(cliContext, tempProfile); err != nil {
        return err
    }
    if err := getIamToken(cliContext.authParams, cliContext.command.hasProjectIdParam, tempProfile, regionValue); err != nil {
        util.DebugAndLog("Failed to get token. Cause: " + err.Error())
        return util.ResetErrorMessage(err, util.GetMessageWithTwoParam(util.MSG_USER_PASSWORD_ACCESS_FAILED_ERROR, err.Error(), config.SupportAuthUrl))
    }
    cliContext.profile = tempProfile
    return nil
}

// 根据命令中的入参token创建临时profile
func buildTempInputTokenProfile(cliContext *Context, tempProfile *config.Profile) error {
    tokenKey, tokenValue := config.GetReservedParamValue(cliContext.authParams, config.XAuthToken)
    if err := config.SetConfigKeyAndNonce(tempProfile); err != nil {
        return util.CliTagError(err)
    }

    if err := tempProfile.SetEncryptToken(tokenKey, []byte(tokenValue.Value)); err != nil {
        return util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    tempProfile.AuthMode = meta.XAuthToken
    return nil
}

// 当传入X-Auth-Token进行认证时，构建mode为token的profile
func createAndSetProfileByToken(cliContext *Context, tempProfile *config.Profile, regionValue *meta.UserParamValue) error {
    modeKey, modeValue := config.GetReservedParamValue(cliContext.options, config.Mode)
    if modeKey != util.NullString && modeValue.Value != string(meta.XAuthToken) {
        return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_MODE_CANNOT_DIFFERENT_WITH_OTHERS_ERROR, string(meta.XAuthToken), modeKey, string(meta.XAuthToken)))
    }
    if err := buildTempInputTokenProfile(cliContext, tempProfile); err != nil {
        return err
    }
    if err := exchangeCurrentToken(cliContext.command.hasProjectIdParam, false, tempProfile, regionValue); err != nil {
        logWhenExchangeTokenFailed(err)
    }

    cliContext.profile = tempProfile
    return nil
}
