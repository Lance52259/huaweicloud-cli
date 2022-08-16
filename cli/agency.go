// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
	"bytes"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"net/http"
)

func buildEcsAgencyProfile() (*config.Profile, error) {
	agencyProfile := &config.Profile{AuthMode: meta.AkSk}
	if err := config.SetConfigKeyAndNonce(agencyProfile); err != nil {
		return agencyProfile, util.CliTagError(err)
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
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, err.Error()))
	}
	response, err := model.SendRequest(request, -1)
	if err != nil {
		return util.OpenApiTagError(util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, err.Error())))
	}
	bodyMap, err := model.GetResponseBodyMap(response)
	if err != nil {
		return util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, err.Error()))
	}
	return getAgencyCredentialFromResponse(bodyMap, agencyProfile)
}

// 从response中获取ECS委托的临时AK/SK和securityToken
func getAgencyCredentialFromResponse(responseBody map[string]interface{}, agencyProfile *config.Profile) error {
	credential, ok := responseBody["credential"]
	if !ok {
		util.CLIDebug("Response body does not contain 'credential' field.")
		return util.OpenApiTagError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
	}
	credentialMap, ok := credential.(map[string]interface{})
	if !ok {
		util.CLIDebug("The value of 'credential' in the response is not a map.")
		return util.OpenApiTagError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
	}
	credentialParams := make([]string, 3)
	for index, param := range []string{"access", "secret", "securitytoken"} {
		accessKey, ok := credentialMap[param]
		if !ok {
			util.CLIDebug("Response body does not contain '" + param + "' field.")
			return util.OpenApiTagError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
		}
		paramStr, ok := accessKey.(string)
		if !ok {
			util.CLIDebug("The value of '" + param + "' in the response is not a string.")
			return util.OpenApiTagError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
		}
		credentialParams[index] = paramStr
	}
	agencyProfile.AuthMode = meta.AkSk
	err := agencyProfile.SetEncryptAkAndSk(config.AccessKeyWithCli, config.SecretKeyWithCli, []byte(credentialParams[0]), []byte(credentialParams[1]))
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	err = agencyProfile.SetEncryptSecurityToken(config.SecurityTokenWithCli, []byte(credentialParams[2]))
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	util.CLIDebug("ECS agency credential obtained.")
	return nil
}

// 当传入cli-agency-domain-id/cli-agency-domain-name, cli-agency-name, cli-source-profile进行认证时，构建mode为agency的profile
func createAndSetProfileByAgency(cliContext *model.Context, regionValue *meta.UserParamValue) error {
	if err := buildTempAgencyProfile(cliContext); err != nil {
		return err
	}
	if err := getAgencyToken(cliContext, regionValue); err != nil {
		return err
	}
	return nil
}

// 根据命令中的agency相关入参构造临时profile
func buildTempAgencyProfile(cliContext *model.Context) error {
	if config.AnyTargetParamExist(config.DelegatingAuthentication, cliContext.AuthParams) {
		if err := config.AllParamForAgencyExist(cliContext.AuthParams); err != nil {
			return util.UseTagError(err)
		}
	}
	if err := checkModeByAuthParams(cliContext.Options, meta.Agency); err != nil {
		return err
	}
	cliContext.Command.Profile.AuthMode = meta.XAuthToken
	if err := config.SetConfigKeyAndNonce(cliContext.Command.Profile); err != nil {
		return util.CliTagError(err)
	}
	return nil
}

// 根据具体入参，获取委托方的token
func getAgencyToken(cliContext *model.Context, regionValue *meta.UserParamValue) error {
	sourceProfileKey, sourceProfileName := config.GetReservedParamValue(cliContext.AuthParams, config.SourceProfile)
	var err error
	if sourceProfileKey != util.NullString {
		err = getAgencyTokenBySourceProfile(cliContext, sourceProfileName.Value, regionValue)
	} else if config.AnyTargetParamExist(config.AkSkAuthentication, cliContext.AuthParams) {
		err = getAgencyTokenByAkSk(cliContext, regionValue)
	} else if config.AnyTargetParamExist(config.AccountAuthentication, cliContext.AuthParams) {
		err = getAgencyTokenByAccount(cliContext, regionValue)
	} else if config.AnyTargetParamExist(config.TokenAuthentication, cliContext.AuthParams) {
		err = getAgencyTokenByToken(cliContext, regionValue)
	} else {
		err = getAgencyTokenByProfile(cliContext, regionValue)
	}
	return err
}

// 入参中有cli-source-profile时，根据其值构造获取agency委托方的token的profile
func getAgencyTokenBySourceProfile(cliContext *model.Context, sourceProfileName string, regionValue *meta.UserParamValue) error {
	if config.AnyTargetParamExist(config.AkSkAuthentication, cliContext.AuthParams) ||
		config.AnyTargetParamExist(config.AccountAuthentication, cliContext.AuthParams) ||
		config.AnyTargetParamExist(config.TokenAuthentication, cliContext.AuthParams) {
		return util.UseTagError(util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_SPECIFY_WITH_OTHERS_ERROR))
	}
	sourceProfile, err := config.SourceProfileValid(cliContext.Command.Conf, cliContext.Options, sourceProfileName)
	if err != nil {
		return err
	}
	if !config.AnyTargetParamExist(config.DelegatingAuthentication, cliContext.AuthParams) {
		err = cliContext.Command.SetCustomProfile(cliContext.Options)
		if err != nil {
			return err
		}
		customProfile := cliContext.Command.Conf.CustomProfile
		if customProfile.AgencyDomainId == util.NullString && customProfile.AgencyDomainName == util.NullString {
			return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(meta.Agency), customProfile.ProfileName, config.AgencyDomainId+util.RefSeparator+config.AgencyDomainName))
		}
		if customProfile.AgencyName == util.NullString {
			return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(meta.Agency), customProfile.ProfileName, config.AgencyName))
		}
		if customProfile.AgencyDomainId != util.NullString {
			cliContext.AuthParams[config.AgencyDomainId] = &meta.UserParamValue{Value: customProfile.AgencyDomainId, IsCustom: false, IsEncrypt: false, HasParsed: true}
		}
		if customProfile.AgencyDomainName != util.NullString {
			cliContext.AuthParams[config.AgencyDomainName] = &meta.UserParamValue{Value: customProfile.AgencyDomainName, IsCustom: false, IsEncrypt: false, HasParsed: true}
		}
		cliContext.AuthParams[config.AgencyName] = &meta.UserParamValue{Value: customProfile.AgencyName, IsCustom: false, IsEncrypt: false, HasParsed: true}
	}
	return exchangeOriginThenGetAgencyToken(cliContext, regionValue, sourceProfile)
}

// 命令中有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name和AkSk时,根据AkSk构造sourceProfile,获取agency委托方的token
func getAgencyTokenByAkSk(cliContext *model.Context, regionValue *meta.UserParamValue) error {
	sourceProfile := config.Profile{}
	err := buildTempAKSKProfile(cliContext, &sourceProfile)
	if err != nil {
		return err
	}
	if err = obtainAgencyToken(cliContext, regionValue, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
		return err
	}
	return nil
}

// 命令中有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name和Account时,根据Account构造sourceProfile,获取agency委托方的token
func getAgencyTokenByAccount(cliContext *model.Context, regionValue *meta.UserParamValue) error {
	sourceProfile := config.Profile{}
	err := buildTempTokenProfile(cliContext, &sourceProfile)
	if err != nil {
		return err
	}
	sourceProfile.AuthMode = meta.Agency
	if err := getIamToken(cliContext, &sourceProfile, regionValue); err != nil {
		util.DebugAndLog("Failed to get token. Cause: " + err.Error())
		return err
	}
	sourceProfile.AuthMode = meta.XAuthToken
	if err = obtainAgencyToken(cliContext, regionValue, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
		return err
	}
	return nil
}

// 命令中有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name和Token时,根据Token构造sourceProfile,获取agency委托方的token
func getAgencyTokenByToken(cliContext *model.Context, regionValue *meta.UserParamValue) error {
	sourceProfile := config.Profile{}
	err := buildTempInputTokenProfile(cliContext, &sourceProfile)
	if err != nil {
		return err
	}
	return exchangeOriginThenGetAgencyToken(cliContext, regionValue, sourceProfile)
}

// 命令中只有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name,取入参中的cli-profile/默认profile的sourceProfile,获取agency委托方的token
func getAgencyTokenByProfile(cliContext *model.Context, regionValue *meta.UserParamValue) error {
	err := cliContext.Command.SetCustomProfile(cliContext.Options)
	if err != nil {
		return err
	}
	sourceProfileName := cliContext.Command.Conf.CustomProfile.SourceProfile
	if sourceProfileName == util.NullString {
		return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(meta.Agency), cliContext.Command.Conf.CustomProfile.ProfileName, config.SourceProfile))
	}
	sourceProfile, err := config.SourceProfileValid(cliContext.Command.Conf, cliContext.Options, sourceProfileName)
	if err != nil {
		return err
	}
	return exchangeOriginThenGetAgencyToken(cliContext, regionValue, sourceProfile)
}

// 命令中认证参数只有cli-profile/默认profile,且当前配置项为agency模式时,根据其委托参数获取agency委托方的token,将该token设置到当前配置项中,并切换当前的配置项为token认证模式
func changeAgencyProfileToTokenProfile(cliContext *model.Context, regionValue *meta.UserParamValue) error {
	customProfile := cliContext.Command.Conf.CustomProfile
	if err := customProfile.IsValid(); err != nil {
		return util.UseTagError(err)
	}
	sourceProfile, err := config.SourceProfileValid(cliContext.Command.Conf, cliContext.Options, customProfile.SourceProfile)
	if err != nil {
		return err
	}
	if err = exchangeCurrentToken(cliContext, true, &sourceProfile, regionValue); err != nil {
		logWhenExchangeTokenFailed(err)
	}
	if customProfile.AgencyDomainId != util.NullString {
		cliContext.AuthParams[config.AgencyDomainId] = &meta.UserParamValue{Value: customProfile.AgencyDomainId, IsCustom: false, IsEncrypt: false, HasParsed: true}
	}
	if customProfile.AgencyDomainName != util.NullString {
		cliContext.AuthParams[config.AgencyDomainName] = &meta.UserParamValue{Value: customProfile.AgencyDomainName, IsCustom: false, IsEncrypt: false, HasParsed: true}
	}
	cliContext.AuthParams[config.AgencyName] = &meta.UserParamValue{Value: customProfile.AgencyName, IsCustom: false, IsEncrypt: false, HasParsed: true}
	if err = obtainAgencyToken(cliContext, regionValue, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
		return err
	}
	return nil
}

// 切换agency被委托方token，并以此获取委托方的token
func exchangeOriginThenGetAgencyToken(cliContext *model.Context, regionValue *meta.UserParamValue, sourceProfile config.Profile) error {
	err := exchangeCurrentToken(cliContext, true, &sourceProfile, regionValue)
	if err != nil {
		logWhenExchangeTokenFailed(err)
	}
	if err = obtainAgencyToken(cliContext, regionValue, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
		return err
	}
	return nil
}

// 根据入参和认证方式，获取agency委托方的token
func obtainAgencyToken(cliContext *model.Context, regionValue *meta.UserParamValue, sourceProfile config.Profile) error {
	getAgencyTokenCtx := model.InitializeMiddleContext(cliContext.Command.Conf, cliContext.Command.Profile)
	err := getAgencyTokenParam(getAgencyTokenCtx, cliContext.AuthParams, cliContext.Command.HasProjectIdParam)
	if err != nil {
		return err
	}
	token, err := processAgencyToken(getAgencyTokenCtx, regionValue, sourceProfile)
	if err != nil {
		return err
	}
	cliContext.Command.Profile.AuthMode = meta.XAuthToken
	if err = cliContext.Command.Profile.SetEncryptToken(config.XAuthTokenWithCli, []byte(token)); err != nil {
		return util.CliTagError(err)
	}
	util.ClearStringMemory(token)
	util.CLIDebug("Agency token obtained.")
	return nil
}

// 获取委托方token时，构造request请求的参数，确定api可用
func getAgencyTokenParam(getAgencyTokenCtx *model.Context, authParam meta.UserParams, hasProjectId bool) error {
	bodyParams, err := replaceObtainAgencyTokenParam(authParam, hasProjectId, getAgencyTokenCtx.Command.Profile)
	if err != nil {
		return util.UseTagError(err)
	}
	getAgencyTokenCtx.BodyParams = bodyParams
	return buildIAMCommand(getAgencyTokenCtx, getAgencyTokenApi)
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

func processAgencyToken(getAgencyTokenCtx *model.Context, regionValue *meta.UserParamValue, sourceProfile config.Profile) (string, error) {
	request, err := buildTokenRequest(getAgencyTokenCtx, regionValue)
	if err != nil {
		return util.NullString, err
	}
	if sourceProfile.AuthMode == meta.EcsAgency {
		if err := getEcsAgencyTempAKSK(&sourceProfile); err != nil {
			return util.NullString, err
		}
	}
	err = model.GetCredential(request, &sourceProfile, sourceProfile.AuthMode, getAgencyTokenCtx.DebugRequest.Host)
	if err != nil {
		return util.NullString, err
	}
	response, err := model.SendRequest(request, 1)
	if err != nil {
		return util.NullString, util.OpenApiTagError(err)
	}
	return getToken(response)
}
