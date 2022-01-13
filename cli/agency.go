// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "bytes"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net/http"
    "strings"
)

func buildEcsAgencyProfile() (*config.Profile, error) {
    agencyProfile := &config.Profile{AuthMode: meta.AkSk}
    if err := config.SetConfigKeyAndNonce(agencyProfile); err != nil {
        return agencyProfile, util.CliError.FormatError(err)
    }
    if err := getEcsAgencyTempAKSK(agencyProfile); err != nil {
        return agencyProfile, err
    }
    return agencyProfile, nil
}

// 通过在ECS服务器中发送请求获取临时AK/SK和securityToken
func getEcsAgencyTempAKSK(agencyProfile *config.Profile) error {
    util.CLIDebug("Obtaining ECS agency credential…")
    request, err := http.NewRequest(util.GetMethod, ecsAgencyAKSKUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, err.Error()))
    }
    response, err := sendRequest(request, -1)
    if err != nil {
        return injectOneMessageForExistError(err.Error(), util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR)
    }
    err = util.CheckResponseBody(response)
    if err != nil {
        return util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, err.Error()))
    }
    responseBody, err := ResponseBodyToMap(response)
    if err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, err.Error()))
    }
    return getAgencyCredentialFromResponse(responseBody, agencyProfile)
}

// 对于已存在的err,向其错误分类标志和内容之间插入新的信息,新的信息格式为xxxx:%s,并返回新的error
func injectOneMessageForExistError(errMessage, injectMess string) error {
    if strings.Contains(errMessage, string(util.OpenApiError)) {
        return util.OpenApiError.FormatError(util.GetMessageWithOneParam(injectMess, strings.ReplaceAll(errMessage, string(util.OpenApiError), util.NullString)))
    }
    if strings.Contains(errMessage, string(util.UseError)) {
        return util.UseError.FormatError(util.GetMessageWithOneParam(injectMess, strings.ReplaceAll(errMessage, string(util.UseError), util.NullString)))
    }
    if strings.Contains(errMessage, string(util.CliError)) {
        return util.CliError.FormatError(util.GetMessageWithOneParam(injectMess, strings.ReplaceAll(errMessage, string(util.CliError), util.NullString)))
    }
    return util.UseError.FormatError(util.GetMessageWithOneParam(injectMess, errMessage))
}

// 从response中获取ECS委托的临时AK/SK和securityToken
func getAgencyCredentialFromResponse(responseBody map[string]interface{}, agencyProfile *config.Profile) error {
    credential, ok := responseBody["credential"]
    if !ok {
        util.CLIDebug("Response body does not contain 'credential' field.")
        return util.OpenApiError.FormatError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
    }
    credentialMap, ok := credential.(map[string]interface{})
    if !ok {
        util.CLIDebug("The value of 'credential' in the response is not a map.")
        return util.OpenApiError.FormatError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
    }
    credentialParams := make([]string, 3)
    for index, param := range []string{"access", "secret", "securitytoken"} {
        accessKey, ok := credentialMap[param]
        if !ok {
            util.CLIDebug("Response body does not contain '" + param + "' field.")
            return util.OpenApiError.FormatError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
        }
        paramStr, ok := accessKey.(string)
        if !ok {
            util.CLIDebug("The value of '" + param + "' in the response is not a string.")
            return util.OpenApiError.FormatError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
        }
        credentialParams[index] = paramStr
    }
    agencyProfile.AuthMode = meta.AkSk
    err := agencyProfile.SetEncryptAkAndSk(config.AccessKeyWithCli, config.SecretKeyWithCli, []byte(credentialParams[0]), []byte(credentialParams[1]))
    if err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    err = agencyProfile.SetEncryptSecurityToken(config.SecurityTokenWithCli, []byte(credentialParams[2]))
    if err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    util.CLIDebug("ECS agency credential obtained.")
    return nil
}

// 当传入cli-agency-domain-id/cli-agency-domain-name, cli-agency-name, cli-source-profile进行认证时，构建mode为agency的profile
func createAndSetProfileByAgency(cliContext *Context, tempProfile *config.Profile, regionValue *meta.UserParamValue) error {
    if err := buildTempAgencyProfile(cliContext, tempProfile); err != nil {
        return err
    }
    if err := getAgencyToken(cliContext, tempProfile, regionValue); err != nil {
        return err
    }
    cliContext.profile = tempProfile
    return nil
}

// 根据命令中的agency相关入参构造临时profile
func buildTempAgencyProfile(cliContext *Context, tempProfile *config.Profile) error {
    if config.AnyTargetParamExist(config.DelegatingAuthentication, cliContext.authParams) {
        if err := config.AllParamForAgencyExist(cliContext.authParams); err != nil {
            return util.UseError.FormatError(err)
        }
    }
    modeKey, modeValue := config.GetReservedParamValue(cliContext.options, config.Mode)
    if modeKey != util.NullString && modeValue.Value != string(meta.Agency) {
        return util.UseError.FormatError(util.GetMessageWithThreeParam(util.MSG_MODE_CANNOT_DIFFERENT_WITH_OTHERS_ERROR, string(meta.Agency), modeKey, string(meta.Agency)))
    }

    tempProfile.AuthMode = meta.XAuthToken
    if err := config.SetConfigKeyAndNonce(tempProfile); err != nil {
        return util.CliError.FormatError(err)
    }
    return nil
}

// 根据具体入参，获取委托方的token
func getAgencyToken(cliContext *Context, tempProfile *config.Profile, regionValue *meta.UserParamValue) error {
    sourceProfileKey, sourceProfileName := config.GetReservedParamValue(cliContext.authParams, config.SourceProfile)
    var err error
    if sourceProfileKey != util.NullString {
        err = getAgencyTokenBySourceProfile(cliContext, tempProfile, sourceProfileName.Value, regionValue)
    } else if config.AnyTargetParamExist(config.AkSkAuthentication, cliContext.authParams) {
        err = getAgencyTokenByAkSk(cliContext, tempProfile, regionValue)
    } else if config.AnyTargetParamExist(config.AccountAuthentication, cliContext.authParams) {
        err = getAgencyTokenByAccount(cliContext, tempProfile, regionValue)
    } else if config.AnyTargetParamExist(config.TokenAuthentication, cliContext.authParams) {
        err = getAgencyTokenByToken(cliContext, tempProfile, regionValue)
    } else {
        err = getAgencyTokenByProfile(cliContext, tempProfile, regionValue)
    }
    return err
}

// 入参中有cli-source-profile时，根据其值构造获取agency委托方的token的profile
func getAgencyTokenBySourceProfile(cliContext *Context, tempProfile *config.Profile, sourceProfileName string, regionValue *meta.UserParamValue) error {
    if config.AnyTargetParamExist(config.AkSkAuthentication, cliContext.authParams) ||
        config.AnyTargetParamExist(config.AccountAuthentication, cliContext.authParams) ||
        config.AnyTargetParamExist(config.TokenAuthentication, cliContext.authParams) {
        return util.UseError.FormatError(util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_SPECIFY_WITH_OTHERS_ERROR))
    }
    sourceProfile, err := config.SourceProfileValid(cliContext.options, sourceProfileName)
    if err != nil {
        return err
    }
    if !config.AnyTargetParamExist(config.DelegatingAuthentication, cliContext.authParams) {
        if cliContext.command.customProfile == nil {
            tempProfile, err := getCurrentProfile(cliContext.options)
            if err != nil {
                return err
            }
            cliContext.command.customProfile = &tempProfile
        }
        if cliContext.command.customProfile.AgencyDomainId == util.NullString && cliContext.command.customProfile.AgencyDomainName == util.NullString {
            return util.UseError.FormatError(util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(meta.Agency), cliContext.command.customProfile.ProfileName, config.AgencyDomainId+util.RefSeparator+config.AgencyDomainName))
        }
        if cliContext.command.customProfile.AgencyName == util.NullString {
            return util.UseError.FormatError(util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(meta.Agency), cliContext.command.customProfile.ProfileName, config.AgencyName))
        }
        if cliContext.command.customProfile.AgencyDomainId != util.NullString {
            cliContext.authParams[config.AgencyDomainId] = &meta.UserParamValue{Value: cliContext.command.customProfile.AgencyDomainId, IsCustom: false, IsEncrypt: false, HasParsed: true}
        }
        if cliContext.command.customProfile.AgencyDomainName != util.NullString {
            cliContext.authParams[config.AgencyDomainName] = &meta.UserParamValue{Value: cliContext.command.customProfile.AgencyDomainName, IsCustom: false, IsEncrypt: false, HasParsed: true}
        }
        cliContext.authParams[config.AgencyName] = &meta.UserParamValue{Value: cliContext.command.customProfile.AgencyName, IsCustom: false, IsEncrypt: false, HasParsed: true}
    }
    if err = exchangeCurrentToken(cliContext.command.hasProjectIdParam, true, &sourceProfile, regionValue); err != nil {
        util.CliLogWarning("Failed to exchange token. Cause: " + err.Error())
        util.CLIDebug("Failed to exchange token. Cause: " + err.Error())
        util.Warnln(util.GetMessage(util.MSG_EXCHANGE_CURRENT_TOKEN_FAILED_TIP))
    }
    if err = obtainAgencyToken(cliContext, tempProfile, regionValue, sourceProfile); err != nil {
        util.CliLogError("Failed to get agency token. Cause: " + err.Error())
        util.CLIDebug("Failed to get agency token. Cause: " + err.Error())
        return err
    }
    return err
}

// 命令中有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name和AkSk时,根据AkSk构造sourceProfile,获取agency委托方的token
func getAgencyTokenByAkSk(cliContext *Context, tempProfile *config.Profile, regionValue *meta.UserParamValue) error {
    // 生产环境暂不支持使用AK/SK作为被委托方的认证信息来获取委托方的token
    if !util.InnerFlag {
        return util.UseError.FormatError(util.GetMessage(util.MSG_DELEGATED_CAN_NOT_BE_AK_OR_ECSAG_MODE_ERROR))
    }
    sourceProfile := config.Profile{}
    err := buildTempAKSKProfile(cliContext, &sourceProfile)
    if err != nil {
        return err
    }
    if err = obtainAgencyToken(cliContext, tempProfile, regionValue, sourceProfile); err != nil {
        util.CliLogError("Failed to get agency token. Cause: " + err.Error())
        util.CLIDebug("Failed to get agency token. Cause: " + err.Error())
        return err
    }
    return nil
}

// 命令中有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name和Account时,根据Account构造sourceProfile,获取agency委托方的token
func getAgencyTokenByAccount(cliContext *Context, tempProfile *config.Profile, regionValue *meta.UserParamValue) error {
    sourceProfile := config.Profile{}
    err := buildTempTokenProfile(cliContext, &sourceProfile)
    if err != nil {
        return err
    }
    sourceProfile.AuthMode = meta.Agency
    if err := getIamToken(cliContext.authParams, cliContext.command.hasProjectIdParam, &sourceProfile, regionValue); err != nil {
        util.CliLogError("Failed to get token. Cause: " + err.Error())
        util.CLIDebug("Failed to get token. Cause: " + err.Error())
        return err
    }
    sourceProfile.AuthMode = meta.XAuthToken
    if err = obtainAgencyToken(cliContext, tempProfile, regionValue, sourceProfile); err != nil {
        util.CliLogError("Failed to get agency token. Cause: " + err.Error())
        util.CLIDebug("Failed to get agency token. Cause: " + err.Error())
        return err
    }
    return nil
}

// 命令中有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name和Token时,根据Token构造sourceProfile,获取agency委托方的token
func getAgencyTokenByToken(cliContext *Context, tempProfile *config.Profile, regionValue *meta.UserParamValue) error {
    sourceProfile := config.Profile{}
    err := buildTempInputTokenProfile(cliContext, &sourceProfile)
    if err != nil {
        return err
    }
    if err = exchangeCurrentToken(cliContext.command.hasProjectIdParam, true, &sourceProfile, regionValue); err != nil {
        util.CliLogWarning("Failed to exchange token. Cause: " + err.Error())
        util.CLIDebug("Failed to exchange token. Cause: " + err.Error())
        util.Warnln(util.GetMessage(util.MSG_EXCHANGE_CURRENT_TOKEN_FAILED_TIP))
    }
    if err = obtainAgencyToken(cliContext, tempProfile, regionValue, sourceProfile); err != nil {
        util.CliLogError("Failed to get agency token. Cause: " + err.Error())
        util.CLIDebug("Failed to get agency token. Cause: " + err.Error())
        return err
    }
    return nil
}

// 命令中只有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name,取入参中的cli-profile/默认profile的sourceProfile,获取agency委托方的token
func getAgencyTokenByProfile(cliContext *Context, tempProfile *config.Profile, regionValue *meta.UserParamValue) error {
    if cliContext.command.customProfile == nil {
        tempProfile, err := getCurrentProfile(cliContext.options)
        if err != nil {
            return err
        }
        cliContext.command.customProfile = &tempProfile
    }
    if cliContext.command.customProfile.SourceProfile == util.NullString {
        return util.UseError.FormatError(util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(meta.Agency), cliContext.command.customProfile.ProfileName, config.SourceProfile))
    }
    sourceProfile, err := config.SourceProfileValid(cliContext.options, cliContext.command.customProfile.SourceProfile)
    if err != nil {
        return err
    }
    if err = exchangeCurrentToken(cliContext.command.hasProjectIdParam, true, &sourceProfile, regionValue); err != nil {
        util.CliLogWarning("Failed to exchange token. Cause: " + err.Error())
        util.CLIDebug("Failed to exchange token. Cause: " + err.Error())
        util.Warnln(util.GetMessage(util.MSG_EXCHANGE_CURRENT_TOKEN_FAILED_TIP))
    }
    if err = obtainAgencyToken(cliContext, tempProfile, regionValue, sourceProfile); err != nil {
        util.CliLogError("Failed to get agency token. Cause: " + err.Error())
        util.CLIDebug("Failed to get agency token. Cause: " + err.Error())
        return err
    }
    return nil
}

// 命令中认证参数只有cli-profile/默认profile,且当前配置项为agency模式时,根据其委托参数获取agency委托方的token,将该token设置到当前配置项中,并切换当前的配置项为token认证模式
func changeAgencyProfileToTokenProfile(cliContext *Context, regionValue *meta.UserParamValue) error {
    if err := cliContext.command.customProfile.IsValid(); err != nil {
        return util.UseError.FormatError(err)
    }
    sourceProfile, err := config.SourceProfileValid(cliContext.options, cliContext.command.customProfile.SourceProfile)
    if err != nil {
        return err
    }
    if err = exchangeCurrentToken(cliContext.command.hasProjectIdParam, true, &sourceProfile, regionValue); err != nil {
        util.CliLogWarning("Failed to exchange token. Cause: " + err.Error())
        util.CLIDebug("Failed to exchange token. Cause: " + err.Error())
        util.Warnln(util.GetMessage(util.MSG_EXCHANGE_CURRENT_TOKEN_FAILED_TIP))
    }
    if cliContext.command.customProfile.AgencyDomainId != util.NullString {
        cliContext.authParams[config.AgencyDomainId] = &meta.UserParamValue{Value: cliContext.command.customProfile.AgencyDomainId, IsCustom: false, IsEncrypt: false, HasParsed: true}
    }
    if cliContext.command.customProfile.AgencyDomainName != util.NullString {
        cliContext.authParams[config.AgencyDomainName] = &meta.UserParamValue{Value: cliContext.command.customProfile.AgencyDomainName, IsCustom: false, IsEncrypt: false, HasParsed: true}
    }
    cliContext.authParams[config.AgencyName] = &meta.UserParamValue{Value: cliContext.command.customProfile.AgencyName, IsCustom: false, IsEncrypt: false, HasParsed: true}
    if err = obtainAgencyToken(cliContext, cliContext.command.customProfile, regionValue, sourceProfile); err != nil {
        util.CliLogError("Failed to get agency token. Cause: " + err.Error())
        util.CLIDebug("Failed to get agency token. Cause: " + err.Error())
        return err
    }

    return nil
}

// 根据入参和认证方式，获取agency委托方的token
func obtainAgencyToken(cliContext *Context, tempProfile *config.Profile, regionValue *meta.UserParamValue, sourceProfile config.Profile) error {
    getAgencyTokenCtx := initializeNewCLIContext()
    getAgencyTokenCtx.profile = tempProfile
    err := getAgencyTokenParam(getAgencyTokenCtx, cliContext.authParams, cliContext.command.hasProjectIdParam, regionValue)
    if err != nil {
        return err
    }
    token, err := processAgencyToken(getAgencyTokenCtx, regionValue, sourceProfile)
    if err != nil {
        return err
    }
    tempProfile.AuthMode = meta.XAuthToken
    if err = tempProfile.SetEncryptToken(config.XAuthTokenWithCli, []byte(token)); err != nil {
        return util.CliError.FormatError(err)
    }
    util.ClearStringMemory(token)
    util.CLIDebug("Agency token obtained.")
    return nil
}

// 获取委托方token时，构造request请求的参数，确定api可用
func getAgencyTokenParam(getAgencyTokenCtx *Context, authParam meta.UserParams, hasProjectId bool, regionValue *meta.UserParamValue) error {
    bodyParams, err := replaceObtainAgencyTokenParam(authParam, hasProjectId, getAgencyTokenCtx.profile)
    if err != nil {
        return util.UseError.FormatError(err)
    }
    getAgencyTokenCtx.bodyParams = bodyParams
    return checkAndGetAuthYaml(getAgencyTokenApi, getAgencyTokenCtx, regionValue)
}

// 构造获取agency委托方token的request参数
func replaceObtainAgencyTokenParam(authParam meta.UserParams, hasProjectId bool, tempProfile *config.Profile) (meta.UserParams, error) {
    paramMap := make(map[string]string)
    params := meta.UserParams{authIdentityMethods: &meta.UserParamValue{Value: "assume_role", IsCustom: false, IsEncrypt: false, HasParsed: true}}

    buildAgencyTokenMap(paramMap)
    for key, authParamValue := range authParam {
        if targetKey, ok := paramMap[key]; ok {
            params[targetKey] = authParamValue
        }
    }
    if config.IsGlobalService {
        buildGlobalScopeForAgencyToken(authParam, params)
        return params, nil
    }
    err := buildAuthScopeParam(params, hasProjectId, paramMap, tempProfile)
    return params, err
}

// 认证模式为agency,且为全局服务时,选择cli-agency-domain-id和cli-agency-domain-name作为获取委托方token时的scope参数
func buildGlobalScopeForAgencyToken(authParam meta.UserParams, targetParams meta.UserParams) {
    agencyDomainIdKey, agencyDomainIdValue := config.GetReservedParamValue(authParam, config.AgencyDomainId)
    if agencyDomainIdKey != util.NullString {
        targetParams[domainIdScope] = agencyDomainIdValue
    }
    agencyDomainNameKey, agencyDomainNameValue := config.GetReservedParamValue(authParam, config.AgencyDomainName)
    if agencyDomainNameKey != util.NullString {
        targetParams[domainNameScope] = agencyDomainNameValue
    }
}

func processAgencyToken(getAgencyTokenCtx *Context, regionValue *meta.UserParamValue, sourceProfile config.Profile) (string, error) {
    request, err := buildTokenRequest(getAgencyTokenCtx, regionValue)
    if err != nil {
        return util.NullString, err
    }
    if sourceProfile.AuthMode == meta.EcsAgency {
        if err := getEcsAgencyTempAKSK(&sourceProfile); err != nil {
            return util.NullString, err
        }
    }
    err = getCredential(request, &sourceProfile, sourceProfile.AuthMode, getAgencyTokenCtx.debugRequest.Host)
    if err != nil {
        return util.NullString, err
    }
    response, err := sendRequest(request, -1)
    if err != nil {
        return util.NullString, err
    }
    return getToken(response)
}
