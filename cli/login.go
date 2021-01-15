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
    exchangeTokenMethods = "--auth.identity.methods=token"
    getTokenMethods      = "--auth.identity.methods=password"
    xSubjectToken        = "X-Subject-Token"
)

func getParamByFormat(key string, value string) string {
    return util.ParamPrefix + key + util.EqualSign + value
}

func buildUserAuthMap(paramMap map[string]string) {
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

func isDomainToken(key string) bool {
    return config.IsGlobalService && key == config.Domain
}

func buildAuthScopeParam(hasProjectIdParam bool, paramMap map[string]string, profile *config.Profile) (string, error) {
    if hasProjectIdParam {
        if len(profile.ProjectId) > 0 {
            return getParamByFormat(paramMap[config.SystemProjectId], profile.ProjectId), nil
        }
    }
    if len(profile.Region) > 0 {
        return getParamByFormat(paramMap[config.Region], profile.Region), nil
    } else {
        return util.NullString, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.Region))
    }
}

func replaceObtainTokenParam(inputSlice []string, hasProjectIdParam bool, profile *config.Profile) ([]string, error) {
    paramMap := make(map[string]string)
    paramSlice := []string{getTokenMethods}

    buildUserAuthMap(paramMap)
    for index := 0; index < len(inputSlice); index++ {
        key, value := getParamDetail(inputSlice[index])
        if standardParamKey := isContainReservedParam(key, UserAuthentication); standardParamKey != util.NullString {
            // 有cli-xx时取cli-xx的值，没有的话取xx的值
            paramSlice = append(paramSlice, getParamByFormat(paramMap[standardParamKey], value))
        }
    }
    if config.IsGlobalService {
        return paramSlice, nil
    }
    authScopeParam, err := buildAuthScopeParam(hasProjectIdParam, paramMap, profile)
    if err != nil {
        return paramSlice, err
    }
    paramSlice = append(paramSlice, authScopeParam)
    return paramSlice, nil
}

func replaceExchangeTokenParam(hasProjectIdParam bool, profile *config.Profile) ([]string, error) {
    var paramSlice []string
    paramSlice = append(paramSlice, exchangeTokenMethods)
    // 添加token信息
    tempToken, err := profile.GetEncryptToken()
    if err != nil {
        return paramSlice, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.XAuthToken, err.Error()))
    }

    if tempToken == util.NullString {
        return paramSlice, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_PARAM_EMPTY_ERROR, string(meta.XAuthToken), config.XAuthToken))
    }

    paramMap := make(map[string]string)
    buildExchangeTokenMap(paramMap)
    paramSlice = append(paramSlice, getParamByFormat(paramMap[config.XAuthToken], tempToken))
    if config.IsGlobalService {
        return paramSlice, nil
    }
    authScopeParam, err := buildAuthScopeParam(hasProjectIdParam, paramMap, profile)
    if err != nil {
        return paramSlice, err
    }
    paramSlice = append(paramSlice, authScopeParam)
    return paramSlice, nil
}

func getUserAuthParam(input []string, hasProjectIdParam bool, getTokenCtx *Context) error {
    bodyParams, err := replaceObtainTokenParam(input, hasProjectIdParam, getTokenCtx.profile)
    if err != nil {
        return util.UseError.FomatError(err)
    }
    getTokenCtx.bodyParams = bodyParams
    region := getTokenCtx.profile.Region
    if strings.EqualFold(meta.EnvType, meta.BetaEnvironment) {
        region = defaultRegionValue
    }
    return checkAndGetAuthYaml(getTokenByPassword, region, getTokenCtx)
}

func buildExchangeTokenCtx(hasProjectIdParam bool, changeTokenCtx *Context) error {
    bodyParam, err := replaceExchangeTokenParam(hasProjectIdParam, changeTokenCtx.profile)
    if err != nil {
        return util.UseError.FomatError(err)
    }
    changeTokenCtx.bodyParams = bodyParam

    region := changeTokenCtx.profile.Region
    if strings.EqualFold(meta.EnvType, meta.BetaEnvironment) {
        region = defaultRegionValue
    }
    return checkAndGetAuthYaml(exchangeToken, region, changeTokenCtx)
}

func checkAndGetAuthYaml(operation, region string, ctx *Context) error {
    var command Command
    command.service = iamServer
    command.operation = operation
    tempLang := requestHeaderLang
    operation, operationList, opeErr := isOperationValid(iamServer, operation)
    if opeErr != nil {
        if requestHeaderLang == requestHeaderCn {
            return util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_SERVICE_UNAVAILABLE_ERROR, operation))
        }
        requestHeaderLang = requestHeaderCn
        operation, operationList, opeErr = isOperationValid(iamServer, operation)
        if opeErr != nil {
            return util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_SERVICE_UNAVAILABLE_ERROR, operation))
        }
    }

    definition, err := getProductTemplate(command.service, operation, region, operationList.IsMultiple)
    if err != nil {
        return err
    }
    command.definition = definition
    requestHeaderLang = tempLang
    getAuthTemplate(command.definition, ctx.bodyParams)
    ctx.command = &command
    return nil
}

func getToken(response *http.Response) (string, error) {
    if isSuccess(response.StatusCode) && len(response.Header[xSubjectToken]) > 0 {
        if response.Header[xSubjectToken][0] != util.NullString {
            return response.Header[xSubjectToken][0], nil
        }
        return util.NullString, util.OpenApiError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "response token is empty."))
    }
    if response.Body == nil {
        return util.NullString, util.OpenApiError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "api response status code: "+strconv.Itoa(response.StatusCode)))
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
    err = ctx.buildQuery(&cliRequest)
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

    url := constructUrl(cliRequest.Scheme, cliRequest.Host, cliRequest.Path, cliRequest.Query)
    request, err := http.NewRequest(cliRequest.Method, url, body)
    if err != nil {
        return util.NullString, util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    util.CLIDebug("Request url: " + url)
    if ctx.command.operation == getProjectId || ctx.command.operation == getDomainId {
        if err := getCredential(request, *ctx.profile, ctx.profile.AuthMode); err != nil {
            return util.NullString, err
        }
    }
    response, err := sendRequest(request, -1)
    if err != nil {
        return util.NullString, err
    }
    if ctx.command.operation == getProjectId {
        return parseProjectOrDomainId(response, "projects")
    }
    if ctx.command.operation == getDomainId {
        return parseProjectOrDomainId(response, "domains")
    }

    return getToken(response)
}

func parseProjectOrDomainId(response *http.Response, key string) (string, error) {
    if !isSuccess(response.StatusCode) {
        return util.NullString, fmt.Errorf("api response status code: %v", response.StatusCode)
    }
    if response.Body == nil {
        return util.NullString, fmt.Errorf("response body is empty")
    }
    bodyByte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        return util.NullString, err
    }

    defer func() {
        if response != nil {
            err = response.Body.Close()
        }
    }()
    var dataMap map[string]interface{}
    if err = util.ConvertStrToMap(string(bodyByte), &dataMap); err != nil {
        return util.NullString, err
    }
    idInterface, ok := dataMap[key]
    if !ok {
        return util.NullString, fmt.Errorf("response body is incorrect")
    }
    idList, ok := idInterface.([]interface{})
    if !ok || len(idList) == 0 {
        return util.NullString, fmt.Errorf("response body not contain project id")
    }
    if len(idList) > 1 {
        return util.NullString, fmt.Errorf("response body has multiple project IDs")
    }
    idMap, ok := idList[0].(map[string]interface{})
    if !ok {
        return util.NullString, fmt.Errorf("response body not contain project id")
    }
    if idStr, ok := idMap["id"].(string); ok {
        return idStr, nil
    }
    return util.NullString, fmt.Errorf("response body not contain project id")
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

func getIamToken(singleCmd []string, hasProjectIdParam bool, profile *config.Profile) error {
    var getTokenCtx = &Context{profile: profile}
    if err := getUserAuthParam(singleCmd, hasProjectIdParam, getTokenCtx); err != nil {
        return err
    }

    token, err := processUserAuth(getTokenCtx)
    if err != nil {
        return err
    }
    if err := getTokenCtx.profile.SetEncryptToken(token); err != nil {
        return err
    }
    if hasProjectIdParam && getTokenCtx.profile.ProjectId == util.NullString {
        setProjectIdByRemote(getTokenCtx.profile)
        if getTokenCtx.profile.ProjectId == util.NullString {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.SystemProjectId))
        }
        if config.IsGlobalService {
            return nil
        }
        if err = exchangeCurrentToken(hasProjectIdParam, getTokenCtx.profile); err != nil {
            return err
        }
    }
    return nil
}

// 用原有token换取调用接口的token
func exchangeCurrentToken(hasProjectId bool, profile *config.Profile) error {
    if profile.AuthMode != meta.XAuthToken || len(profile.XAuthToken) == 0 {
        return nil
    }
    var exchangeTokenCtx = &Context{profile: profile}
    if err := buildExchangeTokenCtx(hasProjectId, exchangeTokenCtx); err != nil {
        return err
    }
    token, err := processUserAuth(exchangeTokenCtx)
    if err != nil {
        return err
    }
    if err := profile.SetEncryptToken(token); err != nil {
        return util.CliError.FomatError(err)
    }
    util.CLIDebug("Exchange successful.")
    return nil
}

func getCredential(request *http.Request, currentProfile config.Profile, authMode meta.AuthMode) (err error) {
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
    case meta.ObsAkSk:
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
func createAndSetAnonymousProfile(cliContext *Context, regionValue, projectId string) error {
    inputProfile, profileKey := getReservedItemValueByName(cliContext.options, config.ProfileField)
    if len(inputProfile) > 0 {
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_PROFILE_FORBID_ERROR, profileKey))
    }

    anonymousProfile := &config.Profile{
        AuthMode:  meta.AkSk,
        Region:    regionValue,
        ProjectId: projectId,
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
    if err := anonymousProfile.SetEncryptAkAndSk(ak, sk); err != nil {
        return util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    if config.IsGlobalService && len(domainId) == 0 {
        setDomainIdByRemote(anonymousProfile)
        if anonymousProfile.DomainId == util.NullString {
            return util.UseError.FomatError(util.GetMessage(util.MSG_CONFIG_AKSK_GLOBAL_MUST_ERROR))
        }
    }
    if cliContext.command.hasProjectIdParam && projectId == util.NullString {
        setProjectIdByRemote(anonymousProfile)
    }
    cliContext.profile = anonymousProfile

    return nil
}

// 当传入username,password,domain进行授权时，构建mode为token的profile
func createAndSetUserProfile(cliContext *Context, regionValue, projectId string) error {
    paramCheck := cliContext.useAnonymousParamCheck()
    if len(paramCheck) != 0 {
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_USERNAME_REQUIRED_MISSING_ERROR, strings.Join(paramCheck, util.Comma)))
    }

    inputProfile, profileKey := getReservedItemValueByName(cliContext.options, config.ProfileField)
    if len(inputProfile) > 0 {
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_PROFILE_FORBID_WHEN_USERNAME_ERROR, profileKey))
    }

    anonymousProfile := config.Profile{
        AuthMode:  meta.XAuthToken,
        Region:    regionValue,
        ProjectId: projectId,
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

    if err = getIamToken(cliContext.authParams, cliContext.command.hasProjectIdParam, &anonymousProfile); err != nil {
        return err
    }

    ParamsLib = apiParamsLib
    cliContext.profile = &anonymousProfile
    return nil
}

func getInputProjectId(cliContext *Context, command []string) string {
    systemProjectIdValue := util.NullString
    // 从jsonInput获取project_id,project-id
    projectId := cliContext.getJsonInputProjectId()
    if projectId != util.NullString {
        return projectId
    }

    // 从命令行获取project_id,project-id
    for index := 0; index < len(command); index++ {
        projectIdKey, projectIdValue := getParamDetail(command[index])
        if cliContext.command.hasProjectIdParam && projectIdKey == userProjectId {
            return projectIdValue
        } else if projectIdKey == config.SystemProjectIdWithCli || (projectIdKey == config.SystemProjectId && systemProjectIdValue == util.NullString) {
            systemProjectIdValue = projectIdValue
        }
    }
    return systemProjectIdValue
}

func setProjectIdByRemote(profile *config.Profile) {
    region := profile.Region
    if region == util.NullString {
        util.CLIDebug("Get project id failed.")
        return
    }
    var getProjectIdCtx = &Context{queryParams: []string{"--name=" + region}, profile: profile}
    if strings.EqualFold(meta.EnvType, meta.BetaEnvironment) {
        region = defaultRegionValue
    }
    if err := checkAndGetAuthYaml(getProjectId, region, getProjectIdCtx); err != nil {
        util.CLIDebug("Get project id failed: " + err.Error())
        return
    }
    projectId, err := processUserAuth(getProjectIdCtx)
    if err != nil {
        util.CLIDebug("Get project id failed: " + err.Error())
        return
    }
    if err = profile.SetProjectId(projectId); err != nil {
        util.CLIDebug("Get project id failed: " + err.Error())
        return
    }
    util.CLIDebug("Get project id succeeded.")
    return
}

func setDomainIdByRemote(profile *config.Profile) {
    var getDomainIdCtx = &Context{profile: profile}
    region := profile.Region
    if strings.EqualFold(meta.EnvType, meta.BetaEnvironment) {
        region = defaultRegionValue
    }
    if err := checkAndGetAuthYaml(getDomainId, region, getDomainIdCtx); err != nil {
        util.CLIDebug("Get domain id failed: " + err.Error())
        return
    }
    domainId, err := processUserAuth(getDomainIdCtx)
    if err != nil {
        util.CLIDebug("Get domain id failed: " + err.Error())
        return
    }

    if err = profile.SetDomainId(domainId); err != nil {
        util.CLIDebug("Get domain id failed: " + err.Error())
        return
    }
    util.CLIDebug("Get domain id succeeded.")
    return
}
