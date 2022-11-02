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

const (
	ecsAgRspAKName = "access"
	ecsAgRspSKName = "secret"
	ecsAgRspSTName = "securitytoken"
)

func buildEcsAgProfile() (*config.Profile, error) {
	agProfile := &config.Profile{AuthMode: meta.AkSk}
	if err := config.SetConfigKeyAndNonce(agProfile); err != nil {
		return agProfile, util.CliTagError(err)
	}
	if err := getEcsAgTempAKSK(agProfile); err != nil {
		return agProfile, err
	}
	return agProfile, nil
}

// 通过在ECS服务器中发送请求获取临时AK/SK和临时Token
func getEcsAgTempAKSK(agProfile *config.Profile) error {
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
	return getAgCredFromResponse(bodyMap, agProfile)
}

// 从response中获取ECS委托的临时AK/SK
func getAgCredFromResponse(responseBody map[string]interface{}, agProfile *config.Profile) error {
	cred, ok := responseBody["credential"]
	if !ok {
		util.CLIDebug("Response body does not contain 'credential' field.")
		return util.OpenApiTagError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
	}
	credMap, ok := cred.(map[string]interface{})
	if !ok {
		util.CLIDebug("The value of 'credential' in the response is not a map.")
		return util.OpenApiTagError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
	}
	credParams := make([]string, 3)
	for index, param := range []string{ecsAgRspAKName, ecsAgRspSKName, ecsAgRspSTName} {
		value, ok := credMap[param]
		if !ok {
			util.CLIDebug("Response body does not contain '" + param + "' field.")
			return util.OpenApiTagError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
		}
		paramStr, ok := value.(string)
		if !ok {
			util.CLIDebug("The value of '" + param + "' in the response is not a string.")
			return util.OpenApiTagError(util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR))
		}
		credParams[index] = paramStr
	}
	agProfile.AuthMode = meta.AkSk
	err := agProfile.SetEncryptAkAndSk(config.AccessKeyWithCli, config.SecretKeyWithCli, []byte(credParams[0]), []byte(credParams[1]))
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	err = agProfile.SetEncryptSecurityToken(config.SecurityTokenWithCli, []byte(credParams[2]))
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	util.CLIDebug("ECS agency credential obtained.")
	return nil
}

// 当传入cli-agency-domain-id/cli-agency-domain-name, cli-agency-name, cli-source-profile时，构建mode为委托的profile
func buildProfileByAg(cliContext *model.Context, regionValue *meta.InputParamValue) error {
	if err := buildTempAgProfile(cliContext); err != nil {
		return err
	}
	return getAgToken(cliContext, regionValue)
}

// 根据命令中的委托相关入参构造临时profile
func buildTempAgProfile(cliContext *model.Context) error {
	if config.AnyTargetParamExist(config.DelegatingAuthentication, cliContext.AuthParams) {
		if err := config.AllParamForAgExist(cliContext.AuthParams); err != nil {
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
func getAgToken(cliContext *model.Context, regionValue *meta.InputParamValue) error {
	sourceProfileKey, sourceProfileName := config.GetReservedParamValue(cliContext.AuthParams, config.SourceProfile)
	if sourceProfileKey != util.NullString {
		return getAgTokenBySourceProfile(cliContext, sourceProfileName.Value, regionValue)
	} else if config.AnyTargetParamExist(config.AkSkAuthentication, cliContext.AuthParams) {
		return getAgTokenByAkSk(cliContext, regionValue)
	} else if config.AnyTargetParamExist(config.AccountAuthentication, cliContext.AuthParams) {
		return getAgTokenByAccount(cliContext, regionValue)
	} else if config.AnyTargetParamExist(config.TokenAuthentication, cliContext.AuthParams) {
		return getAgTokenByToken(cliContext, regionValue)
	} else {
		return getAgTokenByProfile(cliContext, regionValue)
	}
}

// 入参中有cli-source-profile时，根据其值构造获取委托方的token的profile
func getAgTokenBySourceProfile(cliContext *model.Context, sourceProfileName string, regionValue *meta.InputParamValue) error {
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
			return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(meta.Agency), customProfile.ProfileName, config.AgDomainId+util.RefSeparator+config.AgDomainName))
		}
		if customProfile.AgencyName == util.NullString {
			return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(meta.Agency), customProfile.ProfileName, config.AgName))
		}
		if customProfile.AgencyDomainId != util.NullString {
			cliContext.AuthParams[config.AgDomainId] = &meta.InputParamValue{Value: customProfile.AgencyDomainId, IsCustom: false, IsEncrypt: false, HasParsed: true}
		}
		if customProfile.AgencyDomainName != util.NullString {
			cliContext.AuthParams[config.AgDomainName] = &meta.InputParamValue{Value: customProfile.AgencyDomainName, IsCustom: false, IsEncrypt: false, HasParsed: true}
		}
		cliContext.AuthParams[config.AgName] = &meta.InputParamValue{Value: customProfile.AgencyName, IsCustom: false, IsEncrypt: false, HasParsed: true}
	}
	return exchangeOriginThenGetAgToken(cliContext, regionValue, sourceProfile)
}

// 命令中有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name和AkSk时,根据AkSk构造sourceProfile,获取委托方的Token
func getAgTokenByAkSk(cliContext *model.Context, regionValue *meta.InputParamValue) error {
	sourceProfile := config.Profile{}
	err := buildTempAKSKProfile(cliContext, &sourceProfile)
	if err != nil {
		return err
	}
	if err = obtainAgToken(cliContext, regionValue, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
		return err
	}
	return nil
}

// 命令中有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name和Account时,根据Account构造sourceProfile,获取委托方的Token
func getAgTokenByAccount(cliContext *model.Context, regionValue *meta.InputParamValue) error {
	sourceProfile := config.Profile{}
	err := buildTempTokenProfile(cliContext, &sourceProfile)
	if err != nil {
		return err
	}
	sourceProfile.AuthMode = meta.Agency
	if err := obtainAccountToken(cliContext, &sourceProfile, regionValue); err != nil {
		util.DebugAndLog("Failed to get token. Cause: " + err.Error())
		return err
	}
	sourceProfile.AuthMode = meta.XAuthToken
	if err = obtainAgToken(cliContext, regionValue, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
		return err
	}
	return nil
}

// 命令中有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name和Token时,根据Token构造sourceProfile,获取委托方的Token
func getAgTokenByToken(cliContext *model.Context, regionValue *meta.InputParamValue) error {
	sourceProfile := config.Profile{}
	err := buildTempInputTokenProfile(cliContext, &sourceProfile)
	if err != nil {
		return err
	}
	return exchangeOriginThenGetAgToken(cliContext, regionValue, sourceProfile)
}

// 命令中只有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name,取入参中的cli-profile/默认profile的sourceProfile,获取委托方的Token
func getAgTokenByProfile(cliContext *model.Context, regionValue *meta.InputParamValue) error {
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
	return exchangeOriginThenGetAgToken(cliContext, regionValue, sourceProfile)
}

// 命令中Auth参数只有cli-profile/默认profile,且当前配置项为委托模式时,根据其委托参数获取委托方的Token,将该Token设置到当前配置项中,并切换当前配置项的模式
func changeAgProfileToTokenProfile(cliContext *model.Context, regionValue *meta.InputParamValue) error {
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
		cliContext.AuthParams[config.AgDomainId] = &meta.InputParamValue{Value: customProfile.AgencyDomainId, IsCustom: false, IsEncrypt: false, HasParsed: true}
	}
	if customProfile.AgencyDomainName != util.NullString {
		cliContext.AuthParams[config.AgDomainName] = &meta.InputParamValue{Value: customProfile.AgencyDomainName, IsCustom: false, IsEncrypt: false, HasParsed: true}
	}
	cliContext.AuthParams[config.AgName] = &meta.InputParamValue{Value: customProfile.AgencyName, IsCustom: false, IsEncrypt: false, HasParsed: true}
	if err = obtainAgToken(cliContext, regionValue, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
		return err
	}
	return nil
}

// 切换被委托方Token，并以此获取委托方的Token
func exchangeOriginThenGetAgToken(cliContext *model.Context, regionValue *meta.InputParamValue, sourceProfile config.Profile) error {
	err := exchangeCurrentToken(cliContext, true, &sourceProfile, regionValue)
	if err != nil {
		logWhenExchangeTokenFailed(err)
	}
	if err = obtainAgToken(cliContext, regionValue, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
		return err
	}
	return nil
}

// 根据入参，获取委托方的Token
func obtainAgToken(cliCtx *model.Context, regionValue *meta.InputParamValue, sourceProfile config.Profile) error {
	getAgTokenCtx := model.InitializeMiddleContext(cliCtx.Command.Conf, cliCtx.Command.Profile)
	err := prepareObtainAgTokenParam(getAgTokenCtx, cliCtx.AuthParams, cliCtx.Command.HasProjectIdParam)
	if err != nil {
		return err
	}
	token, err := processObtainAgToken(getAgTokenCtx, regionValue, sourceProfile)
	if err != nil {
		return err
	}
	cliCtx.Command.Profile.AuthMode = meta.XAuthToken
	if err = cliCtx.Command.Profile.SetEncryptToken(config.XAuthTokenWithCli, []byte(token)); err != nil {
		return util.CliTagError(err)
	}
	util.ClearStringMemory(token)
	util.CLIDebug("Agency token obtained.")
	return nil
}

// 构造获取委托方Token所需的参数
func prepareObtainAgTokenParam(getAgTokenCtx *model.Context, certParam meta.InputParams, hasProjectId bool) error {
	bodyParams, err := replaceObtainAgTokenParam(certParam, hasProjectId, getAgTokenCtx.Command.Profile)
	if err != nil {
		return util.UseTagError(err)
	}
	getAgTokenCtx.BodyParams = bodyParams
	return buildIamCommand(getAgTokenCtx, getAgTokenApi)
}

// 构造获取委托方Token的request参数
func replaceObtainAgTokenParam(certParam meta.InputParams, hasProjectId bool, tempProfile *config.Profile) (meta.InputParams, error) {
	paramMap := make(map[string]string)
	params := meta.InputParams{identityMethods: &meta.InputParamValue{Value: "assume_role", IsCustom: false, IsEncrypt: false, HasParsed: true}}

	buildAgTokenMap(paramMap)
	for paramKey, paramValue := range certParam {
		if targetKey, ok := paramMap[paramKey]; ok {
			params[targetKey] = paramValue
		}
	}
	if config.IsGlobalService {
		buildGlobalScopeForAgToken(certParam, params)
		return params, nil
	}
	err := buildAuthScopeParam(params, hasProjectId, paramMap, tempProfile)
	return params, err
}

// Auth模式为委托,且为全局服务时,选择cli-agency-domain-id和cli-agency-domain-name作为获取委托方Token时的scope参数
func buildGlobalScopeForAgToken(certParam meta.InputParams, targetParams meta.InputParams) {
	agDomainIdKey, agDomainIdValue := config.GetReservedParamValue(certParam, config.AgDomainId)
	if agDomainIdKey != util.NullString {
		targetParams[domainIdScope] = agDomainIdValue
	}
	agDomainNameKey, agDomainNameValue := config.GetReservedParamValue(certParam, config.AgDomainName)
	if agDomainNameKey != util.NullString {
		targetParams[domainNameScope] = agDomainNameValue
	}
}

func processObtainAgToken(getAgTokenCtx *model.Context, regionValue *meta.InputParamValue, sourceProfile config.Profile) (string, error) {
	request, err := buildObtainTokenReq(getAgTokenCtx, regionValue)
	if err != nil {
		return util.NullString, err
	}
	if sourceProfile.AuthMode == meta.EcsAgency {
		if err := getEcsAgTempAKSK(&sourceProfile); err != nil {
			return util.NullString, err
		}
	}
	err = model.GetCred(request, &sourceProfile, sourceProfile.AuthMode, getAgTokenCtx.DebugRequest.Host)
	if err != nil {
		return util.NullString, err
	}
	response, err := model.SendRequest(request, 1)
	if err != nil {
		return util.NullString, util.OpenApiTagError(err)
	}
	return obtainTokenFromRsp(response)
}
