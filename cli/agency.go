// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2021-2026. All rights reserved.
package cli

import (
	"bytes"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"net/http"
)

func buildEcsAgProfile(localDea util.Dea, authEncrypt string) (*config.Profile, error) {
	agProfile := &config.Profile{AuthMode: common.AkSk}
	err := buildProfileByEcsAgency(agProfile, localDea, authEncrypt)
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
	for index, param := range []string{"access", "secret", "securitytoken"} {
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
	agProfile.AuthMode = common.AkSk
	err := agProfile.SetAkAndSk(config.AccessKeyParam, config.SecretKeyParam, []byte(credParams[0]), []byte(credParams[1]))
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	if err = agProfile.SetSecToken(config.SecurityTokenParam, []byte(credParams[2])); err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	util.CLIDebug("ECS agency credential obtained.")
	return nil
}

// 当传入cli-agency-domain-id/cli-agency-domain-name, cli-agency-name, cli-source-profile时，构建mode为委托的profile
func buildProfileByAg(ctx *model.Context) error {
	if err := buildTempAgProfile(ctx); err != nil {
		return err
	}
	return getAgToken(ctx)
}

// 获取当前配置信息中的LocalDea属性值
func getCtxLocalDea(ctx *model.Context) util.Dea {
	if ctx.Command.Conf == nil || ctx.Command.Conf.Configuration == nil || ctx.Command.Conf.Configuration.LocalDea == util.UnknownDea {
		return util.IntlDea
	}
	return ctx.Command.Conf.Configuration.LocalDea
}

// 获取当前配置信息中的AuthEncrypt属性值
func getCtxAuthEncrypt(ctx *model.Context) string {
	if ctx.Command.Conf == nil || ctx.Command.Conf.Configuration == nil || ctx.Command.Conf.Configuration.AuthEncrypt == util.NullString {
		return util.TrueStr
	}
	return ctx.Command.Conf.Configuration.AuthEncrypt
}

// 根据命令中的委托相关入参构造临时profile
func buildTempAgProfile(ctx *model.Context) error {
	var err error
	if config.AnyTargetParamExist(config.DelegatingAuthentication, ctx.AuthParams) {
		if err = config.AllParamForAgExist(ctx.AuthParams); err != nil {
			return err
		}
	}
	if err = checkModeByAuthParams(ctx.Options, common.Agency); err != nil {
		return err
	}
	ctx.Command.Profile.AuthMode = common.XAuthToken
	return ctx.Command.Profile.SetKeyAndNonceByDea(getCtxLocalDea(ctx), getCtxAuthEncrypt(ctx))
}

// 根据具体入参，获取委托方的token
func getAgToken(ctx *model.Context) error {
	sourceProfileKey, sourceProfileName := config.GetReservedParamValue(ctx.AuthParams, config.SourceProfile)
	if sourceProfileKey != util.NullString {
		return getAgTokenBySourceProfile(ctx, sourceProfileName.Value)
	}
	if config.AnyTargetParamExist(config.AkSkAuthentication, ctx.AuthParams) {
		return getAgTokenByAkSk(ctx)
	}
	if config.AnyTargetParamExist(config.AccountAuthentication, ctx.AuthParams) {
		return getAgTokenByAccount(ctx)
	}
	if config.AnyTargetParamExist(config.TokenAuthentication, ctx.AuthParams) {
		return getAgTokenByToken(ctx)
	}
	return getAgTokenByProfile(ctx)
}

// 入参中有cli-source-profile时，根据其值构造获取委托方的token的profile
func getAgTokenBySourceProfile(ctx *model.Context, sourceProfileName string) error {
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
		modeStr := string(common.Agency)
		if ctx.Command.Profile.AuthMode == common.AkSk {
			modeStr = string(common.AssumeRole)
		}
		if customProfile.AgencyDomainId == util.NullString && customProfile.AgencyDomainName == util.NullString {
			return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR,
				modeStr, customProfile.ProfileName, config.AgDomainId+util.RefSeparator+config.AgDomainName))
		}
		if customProfile.AgencyName == util.NullString {
			return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR,
				modeStr, customProfile.ProfileName, config.AgName))
		}
		if customProfile.AgencyDomainId != util.NullString {
			ctx.AuthParams[config.AgDomainId] = &common.InputParam{
				Value: customProfile.AgencyDomainId, IsCustom: false, IsEncrypt: false, HasParsed: true}
		}
		if customProfile.AgencyDomainName != util.NullString {
			ctx.AuthParams[config.AgDomainName] = &common.InputParam{
				Value: customProfile.AgencyDomainName, IsCustom: false, IsEncrypt: false, HasParsed: true}
		}
		ctx.AuthParams[config.AgName] = &common.InputParam{
			Value: customProfile.AgencyName, IsCustom: false, IsEncrypt: false, HasParsed: true}
	}
	if ctx.Command.Profile.AuthMode == common.AkSk {
		if err = obtainAssumeRoleAKSK(ctx, sourceProfile); err != nil {
			util.DebugAndLog("Failed to get temporary access keys and security tokens. Cause: " + err.Error())
		}
		return err
	}
	if err = obtainAgToken(ctx, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
	}
	return err
}

// 命令中有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name和AkSk时,根据AkSk构造sourceProfile,获取委托方的Token
func getAgTokenByAkSk(ctx *model.Context) error {
	sourceProfile := config.Profile{}
	err := buildTempAKSKProfile(ctx, &sourceProfile)
	if err != nil {
		return err
	}
	if ctx.Command.Profile.AuthMode == common.AkSk {
		if err = obtainAssumeRoleAKSK(ctx, sourceProfile); err != nil {
			util.DebugAndLog("Failed to get temporary access keys and security tokens. Cause: " + err.Error())
		}
		return err
	}
	if err = obtainAgToken(ctx, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
	}
	return err
}

// 命令中有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name和Account时,根据Account构造sourceProfile,获取委托方的Token
func getAgTokenByAccount(ctx *model.Context) error {
	sourceProfile := config.Profile{}
	err := buildTempTokenProfile(ctx, &sourceProfile)
	if err != nil {
		return err
	}
	if err = obtainAccountToken(ctx, &sourceProfile, true); err != nil {
		util.DebugAndLog("Failed to get token. Cause: " + err.Error())
		return err
	}
	if ctx.Command.Profile.AuthMode == common.AkSk {
		if err = obtainAssumeRoleAKSK(ctx, sourceProfile); err != nil {
			util.DebugAndLog("Failed to get temporary access keys and security tokens. Cause: " + err.Error())
		}
		return err
	}
	if err = obtainAgToken(ctx, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
	}
	return err
}

// 命令中有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name和Token时,根据Token构造sourceProfile,获取委托方的Token
func getAgTokenByToken(ctx *model.Context) error {
	sourceProfile := config.Profile{}
	err := buildTempInputTokenProfile(ctx, &sourceProfile)
	if err != nil {
		return err
	}
	if ctx.Command.Profile.AuthMode == common.AkSk {
		if err = obtainAssumeRoleAKSK(ctx, sourceProfile); err != nil {
			util.DebugAndLog("Failed to get temporary access keys and security tokens. Cause: " + err.Error())
		}
		return err
	}
	if err = obtainAgToken(ctx, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
	}
	return err
}

// 命令中只有cli-agency-domain-id/cli-agency-domain-name,cli-agency-name,取入参中的cli-profile/默认profile的sourceProfile,获取委托方的Token
func getAgTokenByProfile(ctx *model.Context) error {
	err := ctx.Command.SetCustomProfile(ctx.Options)
	if err != nil {
		return err
	}
	sourceProfileName := ctx.Command.Conf.CustomProfile.SourceProfile
	modeStr := string(common.Agency)
	if ctx.Command.Profile.AuthMode == common.AkSk {
		modeStr = string(common.AssumeRole)
	}
	if sourceProfileName == util.NullString {
		return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR,
			modeStr, ctx.Command.Conf.CustomProfile.ProfileName, config.SourceProfile))
	}
	sourceProfile, err := config.SourceProfileValid(ctx.Command.Conf, ctx.Options, sourceProfileName)
	if err != nil {
		return err
	}
	if ctx.Command.Profile.AuthMode == common.AkSk {
		if err = obtainAssumeRoleAKSK(ctx, sourceProfile); err != nil {
			util.DebugAndLog("Failed to get temporary access keys and security tokens. Cause: " + err.Error())
		}
		return err
	}
	if err = obtainAgToken(ctx, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
	}
	return err
}

// 命令中Auth参数只有cli-profile/默认profile,且当前配置项为委托模式时,根据其委托参数获取委托方的Token,将该Token设置到当前配置项中,并切换当前配置项的模式
func convertAgProfileToTokenProfile(ctx *model.Context) error {
	if ctx.Command.Profile.AuthMode != common.Agency {
		return nil
	}
	if err := ctx.Command.Profile.IsValid(); err != nil {
		return err
	}
	sourceProfile, err := config.SourceProfileValid(ctx.Command.Conf, ctx.Options, ctx.Command.Profile.SourceProfile)
	if err != nil {
		return err
	}
	if ctx.Command.Profile.AgencyDomainId != util.NullString {
		ctx.AuthParams[config.AgDomainId] = &common.InputParam{Value: ctx.Command.Profile.AgencyDomainId, IsCustom: false, IsEncrypt: false, HasParsed: true}
	}
	if ctx.Command.Profile.AgencyDomainName != util.NullString {
		ctx.AuthParams[config.AgDomainName] = &common.InputParam{Value: ctx.Command.Profile.AgencyDomainName, IsCustom: false, IsEncrypt: false, HasParsed: true}
	}
	ctx.AuthParams[config.AgName] = &common.InputParam{Value: ctx.Command.Profile.AgencyName, IsCustom: false, IsEncrypt: false, HasParsed: true}
	if err = obtainAgToken(ctx, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get agency token. Cause: " + err.Error())
	}
	return err
}

// 根据入参，获取委托方的Token
func obtainAgToken(ctx *model.Context, sourceProfile config.Profile) error {
	getAgTokenCtx := model.NewMiddleContext(ctx.Command.Conf, ctx.Command.Profile)
	err := prepareObtainAgTokenParam(getAgTokenCtx, ctx.AuthParams, ctx.Command.HasProjectIdParam)
	if err != nil {
		return err
	}
	token, err := processObtainAgToken(getAgTokenCtx, sourceProfile)
	if err != nil {
		return err
	}
	ctx.Command.Profile.AuthMode = common.XAuthToken
	if err = ctx.Command.Profile.SetToken(config.XAuthTokenParam, token); err != nil {
		return util.CliTagError(err)
	}
	util.ClearByteMemory(token)
	util.CLIDebug("Agency token obtained.")
	return nil
}

// 构造获取委托方Token所需的参数
func prepareObtainAgTokenParam(getAgTokenCtx *model.Context, certParam common.InputParams, hasProjectId bool) error {
	bodyParams, err := replaceObtainAgTokenParam(certParam, hasProjectId, getAgTokenCtx.Command.Profile)
	if err != nil {
		return util.UseTagError(err)
	}
	getAgTokenCtx.BodyParams = bodyParams
	return buildIamCommand(getAgTokenCtx, getAgTokenApi)
}

// 构造获取委托方Token的request参数
func replaceObtainAgTokenParam(certParam common.InputParams, hasProjectId bool, tempProfile *config.Profile) (common.InputParams, error) {
	paramMap := make(map[string]string)
	params := common.InputParams{identityMethods: &common.InputParam{Value: "assume_role", IsCustom: false, IsEncrypt: false, HasParsed: true}}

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
func buildGlobalScopeForAgToken(certParam common.InputParams, targetParams common.InputParams) {
	agDomainIdKey, agDomainIdValue := config.GetReservedParamValue(certParam, config.AgDomainId)
	if agDomainIdKey != util.NullString {
		targetParams[domainIdScope] = agDomainIdValue
	}
	agDomainNameKey, agDomainNameValue := config.GetReservedParamValue(certParam, config.AgDomainName)
	if agDomainNameKey != util.NullString {
		targetParams[domainNameScope] = agDomainNameValue
	}
}

func processObtainAgToken(getAgTokenCtx *model.Context, sourceProfile config.Profile) ([]byte, error) {
	if sourceProfile.AuthMode == common.EcsAgency {
		if err := getEcsAgTempAKSK(&sourceProfile); err != nil {
			return nil, err
		}
	}
	return obtainAgencyTokenFromRemote(getAgTokenCtx, sourceProfile)
}

// 构造获取委托Token时的request并获取token
func obtainAgencyTokenFromRemote(ctx *model.Context, sourceProfile config.Profile) ([]byte, error) {
	var token []byte
	cliRequest, bodyStr, err := prepareForObtainToken(ctx)
	if err != nil {
		return token, err
	}
	var agTokenUrl string
	var request *http.Request
	for _, host := range cliRequest.HostList {
		agTokenUrl = model.ConstructUrl(cliRequest.Scheme, host, cliRequest.Path, cliRequest.Query)
		if request, err = http.NewRequest(cliRequest.Method, agTokenUrl, bytes.NewBuffer([]byte(bodyStr))); err != nil {
			util.CLIDebug(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
			err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
			continue
		}
		if err = model.GetCred(request, &sourceProfile, sourceProfile.AuthMode); err != nil {
			return token, err
		}
		util.CLIDebug("RequestUrl: " + agTokenUrl)
		if token, err = obtainTokenFromReq(request); err != nil {
			util.CLIDebug(err.Error())
			err = util.OpenApiTagError(err)
			continue
		}
	}
	return token, err
}
