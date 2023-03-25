// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package cli

import (
	"bytes"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
	"net/http"
)

const (
	ecsAgRspAKName = "access"
	ecsAgRspSKName = "secret"
	ecsAgRspSTName = "securitytoken"
)

func buildEcsAgProfile() (*config.Profile, error) {
	agProfile := &config.Profile{AuthMode: meta.AkSk}
	err := buildProfileByEcsAgency(agProfile)
	return agProfile, err
}

// 通过在ECS服务器中发送请求获取临时AK/SK和临时Token
func getEcsAgTempAKSK(agProfile *config.Profile) error {
	util.CLIDebug("Obtaining ECS agency credential…")
	request, err := http.NewRequest(util.GetMethod, ecsAgencyAKSKUrl, bytes.NewBuffer([]byte(util.NullString)))
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, err.Error()))
	}
	response, err := model.SendRequest(request, 0, false)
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
func buildProfileByAg(ctx *model.Context, regionValue *meta.InputParam) error {
	if err := buildTempAgProfile(ctx); err != nil {
		return err
	}
	return getAgToken(ctx, regionValue)
}

// 根据命令中的委托相关入参构造临时profile
func buildTempAgProfile(ctx *model.Context) error {
	var err error
	if config.AnyTargetParamExist(config.DelegatingAuthentication, ctx.AuthParams) {
		if err = config.AllParamForAgExist(ctx.AuthParams); err != nil {
			return util.UseTagError(err)
		}
	}
	if err = checkModeByAuthParams(ctx.Options, meta.Agency); err != nil {
		return err
	}
	ctx.Command.Profile.AuthMode = meta.XAuthToken
	if err = config.SetConfigKeyAndNonce(ctx.Command.Profile); err != nil {
		return util.CliTagError(err)
	}
	return nil
}

// 根据具体入参，获取委托方的token
func getAgToken(ctx *model.Context, regionValue *meta.InputParam) error {
	sourceProfileKey, sourceProfileName := config.GetReservedParamValue(ctx.AuthParams, config.SourceProfile)
	if sourceProfileKey != util.NullString {
		return getAgTokenBySourceProfile(ctx, sourceProfileName.Value, regionValue)
	} else if config.AnyTargetParamExist(config.AkSkAuthentication, ctx.AuthParams) {
		return getAgTokenByAkSk(ctx, regionValue)
	} else if config.AnyTargetParamExist(config.AccountAuthentication, ctx.AuthParams) {
		return getAgTokenByAccount(ctx, regionValue)
	} else if config.AnyTargetParamExist(config.TokenAuthentication, ctx.AuthParams) {
		return getAgTokenByToken(ctx, regionValue)
	} else {
		return getAgTokenByProfile(ctx, regionValue)
	}
}

// 入参中有cli-source-profile时，根据其值构造获取委托方的token的profile
func getAgTokenBySourceProfile(ctx *model.Context, sourceProfileName string, regionValue *meta.InputParam) error {
	if config.AnyTargetParamExist(config.AkSkAuthentication, ctx.AuthParams) ||
		config.AnyTargetParamExist(config.AccountAuthentication, ctx.AuthParams) ||
		config.AnyTargetParamExist(config.TokenAuthentication, ctx.AuthParams) {
		return util.UseTagError(util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_SPECIFY_WITH_OTHERS_ERROR))
	}
	sourceProfile, err := config.SourceProfileValid(ctx.Command.Conf, ctx.Options, sourceProfileName)
	if err != nil {
		return err
	}
	if !config.AnyTargetParamExist(config.DelegatingAuthentication, ctx.AuthParams) {
		err = ctx.Command.SetCustomProfile(ctx.Options)
		if err != nil {
			return err
		}
		customProfile := ctx.Command.Conf.CustomProfile
		if customProfile.AgencyDomainId == util.NullString && customProfile.AgencyDomainName == util.NullString {
			return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(meta.Agency), customProfile.ProfileName, config.AgDomainId+util.RefSeparator+config.AgDomainName))
		}
		if customProfile.AgencyName == util.NullString {
			return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(meta.Agency), customProfile.ProfileName, config.AgName))
		}
		if customProfile.AgencyDomainId != util.NullString {
			ctx.AuthParams[config.AgDomainId] = &meta.InputParam{Value: customProfile.AgencyDomainId, IsCustom: false, IsEncrypt: false, HasParsed: true}
		}
		if customProfile.AgencyDomainName != util.NullString {
			ctx.AuthParams[config.AgDomainName] = &meta.InputParam{Value: customProfile.AgencyDomainName, IsCustom: false, IsEncrypt: false, HasParsed: true}
		}
		ctx.AuthParams[config.AgName] = &meta.InputParam{Value: customProfile.AgencyName, IsCustom: false, IsEncrypt: false, HasParsed: true}
	}
	return exchangeOriginThenGetAgToken(ctx, regionValue, sourceProfile)
}

// 命令中有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name和AkSk时,根据AkSk构造sourceProfile,获取委托方的Token
func getAgTokenByAkSk(ctx *model.Context, regionValue *meta.InputParam) error {
	sourceProfile := config.Profile{}
	err := buildTempAKSKProfile(ctx, &sourceProfile)
	if err != nil {
		return err
	}
	if err = obtainAgToken(ctx, regionValue, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
		return err
	}
	return nil
}

// 命令中有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name和Account时,根据Account构造sourceProfile,获取委托方的Token
func getAgTokenByAccount(ctx *model.Context, regionValue *meta.InputParam) error {
	sourceProfile := config.Profile{}
	err := buildTempTokenProfile(ctx, &sourceProfile)
	if err != nil {
		return err
	}
	sourceProfile.AuthMode = meta.Agency
	if err := obtainAccountToken(ctx, &sourceProfile, regionValue); err != nil {
		util.DebugAndLog("Failed to get token. Cause: " + err.Error())
		return err
	}
	sourceProfile.AuthMode = meta.XAuthToken
	if err = obtainAgToken(ctx, regionValue, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
		return err
	}
	return nil
}

// 命令中有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name和Token时,根据Token构造sourceProfile,获取委托方的Token
func getAgTokenByToken(ctx *model.Context, regionValue *meta.InputParam) error {
	sourceProfile := config.Profile{}
	if err := buildTempInputTokenProfile(ctx, &sourceProfile); err != nil {
		return err
	}
	return exchangeOriginThenGetAgToken(ctx, regionValue, sourceProfile)
}

// 命令中只有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name,取入参中的cli-profile/默认profile的sourceProfile,获取委托方的Token
func getAgTokenByProfile(ctx *model.Context, regionValue *meta.InputParam) error {
	err := ctx.Command.SetCustomProfile(ctx.Options)
	if err != nil {
		return err
	}
	sourceProfileName := ctx.Command.Conf.CustomProfile.SourceProfile
	if sourceProfileName == util.NullString {
		return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(meta.Agency), ctx.Command.Conf.CustomProfile.ProfileName, config.SourceProfile))
	}
	sourceProfile, err := config.SourceProfileValid(ctx.Command.Conf, ctx.Options, sourceProfileName)
	if err != nil {
		return err
	}
	return exchangeOriginThenGetAgToken(ctx, regionValue, sourceProfile)
}

// 命令中Auth参数只有cli-profile/默认profile,且当前配置项为委托模式时,根据其委托参数获取委托方的Token,将该Token设置到当前配置项中,并切换当前配置项的模式
func convertAgProfileToTokenProfile(ctx *model.Context, regionValue *meta.InputParam) error {
	if ctx.Command.Profile.AuthMode != meta.Agency {
		return nil
	}
	customProfile := ctx.Command.Conf.CustomProfile
	if err := customProfile.IsValid(); err != nil {
		return util.UseTagError(err)
	}
	sourceProfile, err := config.SourceProfileValid(ctx.Command.Conf, ctx.Options, customProfile.SourceProfile)
	if err != nil {
		return err
	}
	if err = exchangeCurrentToken(ctx, true, &sourceProfile, regionValue); err != nil {
		logWhenExchangeTokenFailed(err)
	}
	if customProfile.AgencyDomainId != util.NullString {
		ctx.AuthParams[config.AgDomainId] = &meta.InputParam{Value: customProfile.AgencyDomainId, IsCustom: false, IsEncrypt: false, HasParsed: true}
	}
	if customProfile.AgencyDomainName != util.NullString {
		ctx.AuthParams[config.AgDomainName] = &meta.InputParam{Value: customProfile.AgencyDomainName, IsCustom: false, IsEncrypt: false, HasParsed: true}
	}
	ctx.AuthParams[config.AgName] = &meta.InputParam{Value: customProfile.AgencyName, IsCustom: false, IsEncrypt: false, HasParsed: true}
	if err = obtainAgToken(ctx, regionValue, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
		return err
	}
	return nil
}

// 切换被委托方Token，并以此获取委托方的Token
func exchangeOriginThenGetAgToken(ctx *model.Context, regionValue *meta.InputParam, sourceProfile config.Profile) error {
	err := exchangeCurrentToken(ctx, true, &sourceProfile, regionValue)
	if err != nil {
		logWhenExchangeTokenFailed(err)
	}
	if err = obtainAgToken(ctx, regionValue, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
		return err
	}
	return nil
}

// 根据入参，获取委托方的Token
func obtainAgToken(ctx *model.Context, regionValue *meta.InputParam, sourceProfile config.Profile) error {
	getAgTokenCtx := model.InitializeMiddleContext(ctx.Command.Conf, ctx.Command.Profile)
	err := prepareObtainAgTokenParam(getAgTokenCtx, ctx.AuthParams, ctx.Command.HasProjectIdParam)
	if err != nil {
		return err
	}
	token, err := processObtainAgToken(getAgTokenCtx, regionValue, sourceProfile)
	if err != nil {
		return err
	}
	ctx.Command.Profile.AuthMode = meta.XAuthToken
	if err = ctx.Command.Profile.SetEncryptToken(config.XAuthTokenWithCli, token); err != nil {
		return util.CliTagError(err)
	}
	util.ClearByteMemory(token)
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
	params := meta.InputParams{identityMethods: &meta.InputParam{Value: "assume_role", IsCustom: false, IsEncrypt: false, HasParsed: true}}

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

func processObtainAgToken(getAgTokenCtx *model.Context, regionValue *meta.InputParam, sourceProfile config.Profile) ([]byte, error) {
	if sourceProfile.AuthMode == meta.EcsAgency {
		if err := getEcsAgTempAKSK(&sourceProfile); err != nil {
			return nil, err
		}
	}
	return obtainAgencyTokenFromRemote(getAgTokenCtx, sourceProfile, regionValue)
}

// 构造获取委托Token时的request并获取token
func obtainAgencyTokenFromRemote(ctx *model.Context, sourceProfile config.Profile, regionValue *meta.InputParam) ([]byte, error) {
	var token []byte
	cliRequest, bodyStr, err := prepareForObtainToken(ctx, regionValue)
	if err != nil {
		return token, err
	}
	var url string
	var debugUrl string
	var body io.Reader
	var request *http.Request
	for _, host := range cliRequest.HostList {
		url = model.ConstructUrl(cliRequest.Scheme, host, cliRequest.Path, cliRequest.Query)
		debugUrl = model.ConstructUrl(cliRequest.Scheme, host, ctx.DebugRequest.Path, ctx.DebugRequest.Query)
		if body, err = formatRequestData(bodyStr); err != nil {
			return token, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
		}
		if request, err = http.NewRequest(cliRequest.Method, url, body); err != nil {
			util.CLIDebug(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
			err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
			continue
		}
		if err = model.GetCred(request, &sourceProfile, sourceProfile.AuthMode); err != nil {
			return nil, err
		}
		util.CLIDebug("RequestUrl: " + debugUrl)
		if token, err = obtainTokenFromReq(request); err != nil {
			util.CLIDebug(err.Error())
			err = util.OpenApiTagError(err)
			continue
		}
	}
	return token, err
}
