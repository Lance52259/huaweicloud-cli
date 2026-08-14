// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package cli

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"strconv"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

// 命令中Auth参数只有cli-profile/默认profile,且当前配置项为AssumeRole模式时,根据其委托参数获取委托方的临时AKSK,将其设置到当前配置项中,并切换当前配置项的模式
func convertArProfileToAKSKProfile(ctx *model.Context) error {
	if ctx.Command.Profile.AuthMode != common.AssumeRole {
		return nil
	}
	if err := ctx.Command.Profile.IsValid(); err != nil {
		return err
	}
	sourceProfile, err := config.SourceProfileValid(ctx.Command.Conf, ctx.Options, ctx.Command.Profile.SourceProfile)
	if err != nil {
		return err
	}

	ctx.AuthParams[config.AgName] = &common.InputParam{Value: ctx.Command.Profile.AgencyName, IsCustom: false, IsEncrypt: false, HasParsed: true}

	if ctx.Command.Profile.AgencyDomainName != util.NullString {
		ctx.AuthParams[config.AgDomainName] = &common.InputParam{Value: ctx.Command.Profile.AgencyDomainName, IsCustom: false, IsEncrypt: false, HasParsed: true}
	}
	if ctx.Command.Profile.AgencyDomainId != util.NullString {
		ctx.AuthParams[config.AgDomainId] = &common.InputParam{Value: ctx.Command.Profile.AgencyDomainId, IsCustom: false, IsEncrypt: false, HasParsed: true}
	}

	if err = obtainAssumeRoleAKSK(ctx, sourceProfile); err != nil {
		util.DebugAndLog("Failed to get temporary access keys and security tokens of an agency. Cause: " + err.Error())
	}
	return err
}

// 根据入参，获取委托方的临时AKSK
func obtainAssumeRoleAKSK(ctx *model.Context, sourceProfile config.Profile) error {
	getAssumeRoleAKSKCtx := model.NewMiddleContext(ctx.Command.Conf, ctx.Command.Profile)
	if err := prepareObtainAssumeRoleAKSKParam(getAssumeRoleAKSKCtx, ctx.AuthParams); err != nil {
		return err
	}
	if sourceProfile.AuthMode == common.EcsAgency {
		if err := getEcsAgTempAKSK(&sourceProfile); err != nil {
			return err
		}
	}
	return obtainAssumeRoleAKSKFromRemote(getAssumeRoleAKSKCtx, sourceProfile, ctx.Command.Profile)
}

// 构造获取委托方AKSK所需的参数
func prepareObtainAssumeRoleAKSKParam(getAssumeRoleAKSKCtx *model.Context, certParam common.InputParams) error {
	paramMap := make(map[string]string)
	params := common.InputParams{identityMethods: &common.InputParam{Value: "assume_role", IsCustom: false, IsEncrypt: false, HasParsed: true}}
	paramMap[config.AgDomainId] = identityAgencyDomainId
	paramMap[config.AgDomainName] = identityAgencyDomainName
	paramMap[config.AgName] = identityAgencyName
	for paramKey, paramValue := range certParam {
		if targetKey, ok := paramMap[paramKey]; ok {
			params[targetKey] = paramValue
		}
	}

	getAssumeRoleAKSKCtx.BodyParams = params
	return buildIamCommand(getAssumeRoleAKSKCtx, getAssumeRoleAKSKApi)
}

// 构造获取AssumeRoleAKSK时的request并获取临时AKSK
func obtainAssumeRoleAKSKFromRemote(ctx *model.Context, sourceProfile config.Profile, profile *config.Profile) error {
	cliRequest, bodyStr, err := prepareForObtainToken(ctx)
	if err != nil {
		return err
	}
	var assumeRoleAKSKUrl string
	var request *http.Request
	for _, host := range cliRequest.HostList {
		assumeRoleAKSKUrl = model.ConstructUrl(cliRequest.Scheme, host, cliRequest.Path, cliRequest.Query)
		if request, err = http.NewRequest(cliRequest.Method, assumeRoleAKSKUrl, bytes.NewBuffer([]byte(bodyStr))); err != nil {
			util.CLIDebug(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
			err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
			continue
		}
		if err = model.GetCred(request, &sourceProfile, sourceProfile.AuthMode); err != nil {
			return err
		}
		util.CLIDebug("RequestUrl: " + assumeRoleAKSKUrl)
		if err = obtainAKSKFromReq(request, profile); err != nil {
			util.CLIDebug(err.Error())
			err = util.OpenApiTagError(err)
			continue
		}
	}
	return err
}

// 发送request请求并从Response中解析AKSK信息
func obtainAKSKFromReq(request *http.Request, profile *config.Profile) error {
	request.Header.Add(util.HeaderContentType, model.JsonContentType)
	var err error
	var rsp *http.Response
	rsp, err = model.SendRequest(request, 1, false)
	if err != nil {
		return util.OpenApiTagError(err)
	}
	if rsp == nil {
		return util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR)))
	}
	if util.IsSuccess(rsp.StatusCode) {
		var bodyMap map[string]interface{}
		bodyMap, err = model.GetResponseBodyMap(rsp)
		if err != nil {
			return util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
		}
		return getAssumeRoleAKFromResponse(bodyMap, profile)
	}
	util.CLIDebug(fmt.Sprintf("API response status code is %v.", rsp.StatusCode))
	util.RecordRequestId(rsp, true)
	if rsp.Body == nil {
		return util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "API response status code is "+strconv.Itoa(rsp.StatusCode)))
	}
	bodyByte, err := io.ReadAll(rsp.Body)
	if err != nil {
		return util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	defer rsp.Body.Close()
	defer util.ClearByteMemory(bodyByte)
	return util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, string(bodyByte)))
}

// 从response中获取AssumeRole模式时的临时AK/SK
func getAssumeRoleAKFromResponse(responseBody map[string]interface{}, profile *config.Profile) error {
	cred, hasCred := responseBody["credential"]
	if !hasCred {
		util.CLIDebug("Response body does not contain 'credential' field.")
		return util.OpenApiTagError(util.GetMessage(util.MSG_GET_ASSUME_ROLE_AGENCY_CREDENTIAL_FAILED_ERROR))
	}
	credMap, isMap := cred.(map[string]interface{})
	if !isMap {
		util.CLIDebug("The value of 'credential' in the response is not a map.")
		return util.OpenApiTagError(util.GetMessage(util.MSG_GET_ASSUME_ROLE_AGENCY_CREDENTIAL_FAILED_ERROR))
	}
	credBytes := make([][]byte, 3)
	defer func() {
		for i := range credBytes {
			util.ClearByteMemory(credBytes[i])
		}
	}()
	for index, param := range []string{"access", "secret", "securitytoken"} {
		value, hasValue := credMap[param]
		if !hasValue {
			util.CLIDebug("Response body does not contain '" + param + "' field.")
			return util.OpenApiTagError(util.GetMessage(util.MSG_GET_ASSUME_ROLE_AGENCY_CREDENTIAL_FAILED_ERROR))
		}
		paramStr, isStr := value.(string)
		if !isStr {
			util.CLIDebug("The value of '" + param + "' in the response is not a string.")
			return util.OpenApiTagError(util.GetMessage(util.MSG_GET_ASSUME_ROLE_AGENCY_CREDENTIAL_FAILED_ERROR))
		}
		credBytes[index] = []byte(paramStr)
	}

	err := profile.SetAkAndSk(config.AccessKeyParam, config.SecretKeyParam, credBytes[0], credBytes[1])
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	if err = profile.SetSecToken(config.SecurityTokenParam, credBytes[2]); err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	profile.AuthMode = common.AkSk
	util.CLIDebug("Temporary access keys and security tokens of an agency obtained.")
	return nil
}

// 当传入cli-agency-domain-id/cli-agency-domain-name, cli-agency-name, cli-source-profile时，构建mode为委托的profile
func buildProfileByAssumeRole(ctx *model.Context) error {
	if err := buildTempArProfile(ctx); err != nil {
		return err
	}
	// 根据buildTempArProfile设置的mode不同判断委托处理逻辑
	return getAgToken(ctx)
}

func buildTempArProfile(ctx *model.Context) error {
	var err error
	if config.AnyTargetParamExist(config.DelegatingAuthentication, ctx.AuthParams) {
		if err = config.AllParamForAgExist(ctx.AuthParams); err != nil {
			return err
		}
	}
	if err = checkModeByAuthParams(ctx.Options, common.AssumeRole); err != nil {
		return err
	}
	ctx.Command.Profile.AuthMode = common.AkSk
	return ctx.Command.Profile.SetKeyForTempConfig(getCtxAuthEncrypt(ctx))
}
