// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io/ioutil"
	"net/http"
	"strconv"
	"testing"
)

func TestBuildAccountTokenMap(t *testing.T) {
	targetParamMap := make(map[string]string)
	buildAccountTokenMap(targetParamMap)
	assert.Len(t, targetParamMap, 5)
}

func TestBuildExchangeTokenMap(t *testing.T) {
	expectParamMap := map[string]string{
		config.XAuthToken:      identityTokenId,
		config.Region:          projectNameScope,
		config.SystemProjectId: projectIdScope,
	}
	targetParamMap := make(map[string]string)
	buildExchangeTokenMap(targetParamMap)
	assert.Equal(t, expectParamMap, targetParamMap)
}

func TestBuildAuthScopeParam(t *testing.T) {
	paramMap := make(map[string]string)
	buildExchangeTokenMap(paramMap)
	profile := &config.Profile{}
	params := meta.InputParams{}
	err := buildAuthScopeParam(params, true, paramMap, profile)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli))
	assert.Len(t, params, 0)

	profile.ProjectId = "test"
	err = buildAuthScopeParam(params, true, paramMap, profile)
	assert.Nil(t, err)
	assert.Len(t, params, 1)
	assert.Equal(t, "test", params[paramMap[config.SystemProjectId]].Value)

	profile.ProjectId = util.NullString
	params = meta.InputParams{}
	err = buildAuthScopeParam(params, false, paramMap, profile)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli))
	profile.Region = "test"
	params = meta.InputParams{}
	err = buildAuthScopeParam(params, false, paramMap, profile)
	assert.Nil(t, err)
	assert.Equal(t, "test", params[paramMap[config.Region]].Value)
}

func parseInputUserParamToMapForTest(input []string) meta.InputParams {
	params := meta.InputParams{}
	for _, v := range input {
		paramKey, paramValue := model.GetParamDetail(v)
		params[paramKey] = &meta.InputParam{Value: paramValue, HasParsed: true}
	}
	return params
}

func TestReplaceObtainTokenParam(t *testing.T) {
	anonymousProfile := &config.Profile{}
	config.IsGlobalService = true
	params := parseInputUserParamToMapForTest([]string{util.ParamPrefix + config.UserNameWithCli + util.EqualSign + "testUserName", util.ParamPrefix + config.PasswordWithCli + util.EqualSign + "testPassword", util.ParamPrefix + config.DomainWithCli + util.EqualSign + "testDomainId"})
	paramSlice, err := replaceObtainTokenParam(params, anonymousProfile, false, false)
	assert.Nil(t, err)
	expect := meta.InputParams{identityMethods: &meta.InputParam{Value: passwordMethod, HasParsed: true},
		identityUserName:   &meta.InputParam{Value: "testUserName", HasParsed: true},
		identityPassword:   &meta.InputParam{Value: "testPassword", HasParsed: true},
		identityDomainName: &meta.InputParam{Value: "testDomainId", HasParsed: true}}
	assert.Equal(t, expect, paramSlice)

	paramSlice, err = replaceObtainTokenParam(params, anonymousProfile, true, false)
	assert.Nil(t, err)
	assert.Equal(t, expect, paramSlice)

	config.IsGlobalService = false
	paramSlice, err = replaceObtainTokenParam(params, anonymousProfile, false, false)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli))
	delete(expect, domainNameScope)
	assert.Equal(t, expect, paramSlice)

	anonymousProfile.Region = "testRegion"
	paramSlice, err = replaceObtainTokenParam(params, anonymousProfile, false, false)
	assert.Nil(t, err)
	expect[projectNameScope] = &meta.InputParam{Value: "testRegion", HasParsed: true}
	assert.Equal(t, expect, paramSlice)

	anonymousProfile.Region = util.NullString
	paramSlice, err = replaceObtainTokenParam(params, anonymousProfile, true, false)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli))
	delete(expect, projectNameScope)
	assert.Equal(t, expect, paramSlice)

	anonymousProfile.ProjectId = "testProjectId"
	paramSlice, err = replaceObtainTokenParam(params, anonymousProfile, true, false)
	assert.Nil(t, err)
	expect[projectIdScope] = &meta.InputParam{Value: "testProjectId", HasParsed: true}
	assert.Equal(t, expect, paramSlice)
}

func TestReplaceExchangeTokenParam(t *testing.T) {
	anonymousProfile := &config.Profile{}
	err := config.SetConfigKeyAndNonce(anonymousProfile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	config.IsGlobalService = true
	paramSlice, err := replaceExchangeTokenParam(anonymousProfile, false)
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.XAuthToken), config.XAuthTokenWithCli))
	assert.Len(t, paramSlice, 1)
	err = anonymousProfile.SetEncryptToken(config.XAuthToken, []byte("abcd"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramSlice, err = replaceExchangeTokenParam(anonymousProfile, false)
	assert.Nil(t, err)
	assert.Len(t, paramSlice, 2)

	paramSlice, err = replaceExchangeTokenParam(anonymousProfile, true)
	assert.Nil(t, err)
	assert.Len(t, paramSlice, 2)

	config.IsGlobalService = false
	paramSlice, err = replaceExchangeTokenParam(anonymousProfile, true)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli))
	assert.Len(t, paramSlice, 2)

	paramSlice, err = replaceExchangeTokenParam(anonymousProfile, false)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli))
	assert.Len(t, paramSlice, 2)

	err = anonymousProfile.SetProjectId(model.UserProjectId, "testProjectIdValueOfNormalLength")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramSlice, err = replaceExchangeTokenParam(anonymousProfile, true)
	assert.Nil(t, err)
	assert.Len(t, paramSlice, 3)

	paramSlice, err = replaceExchangeTokenParam(anonymousProfile, false)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli))
	assert.Len(t, paramSlice, 2)

	anonymousProfile.Region = "cn-north-7"
	paramSlice, err = replaceExchangeTokenParam(anonymousProfile, true)
	assert.Nil(t, err)
	assert.Len(t, paramSlice, 3)
}

func TestPrepareObtainAccountTokenParam(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{})
	input := []string{"--offset=1", util.ParamPrefix + config.UserNameWithCli + util.EqualSign + "testUsername", util.ParamPrefix + config.PasswordWithCli + util.EqualSign + "testPassword", util.ParamPrefix + config.DomainWithCli + util.EqualSign + "testDomain", util.ParamPrefix + config.RegionWithCli + util.EqualSign + "test"}
	params := parseInputUserParamToMapForTest(input)
	err := prepareObtainAccountTokenParam(ctx, params, true, false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli)))
	ctx.Command.Profile.ProjectId = "testProjectId"
	err = prepareObtainAccountTokenParam(ctx, params, true, false)
	assert.Nil(t, err)
	ctx.Command.Profile.ProjectId = util.NullString
	err = prepareObtainAccountTokenParam(ctx, params, false, false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli)))
	ctx.Command.Profile.Region = "test"
	err = prepareObtainAccountTokenParam(ctx, params, false, false)
	assert.Nil(t, err)
}

func prepareTokenProfileForTest(anonymousProfile *config.Profile) error {
	err := config.SetConfigKeyAndNonce(anonymousProfile)
	if err != nil {
		return err
	}
	return anonymousProfile.SetEncryptToken(config.XAuthToken, []byte("test"))
}

func TestBuildExchangeTokenCtx(t *testing.T) {
	regionParam1 := config.IsGlobalService
	anonymousProfile := config.Profile{
		AuthMode:  meta.XAuthToken,
		ProjectId: "testProjectIdValueOfNormalLength",
		Region:    "cn-north-7",
	}
	err := prepareTokenProfileForTest(&anonymousProfile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	config.IsGlobalService = false
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &anonymousProfile)
	err = buildExchangeTokenCtx(ctx, true)
	assert.Nil(t, err)
	config.IsGlobalService = regionParam1
}

func TestObtainTokenFromReq(t *testing.T) {
	request, err := http.NewRequest("GET", "requestUrl", nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err := obtainTokenFromReq(request)
	assert.Equal(t, model.TagApplicationJson, request.Header.Get(util.HeaderContentType))
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString)))
	assert.Empty(t, token)
}

func TestObtainTokenFromRsp(t *testing.T) {
	_, err := obtainTokenFromRsp(nil)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "response is null.")))

	resp := &http.Response{StatusCode: 200, Header: http.Header{xSubjectToken: []string{util.NullString}}}
	_, err = obtainTokenFromRsp(resp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "there is no token in the response header.")))

	resp.Header[xSubjectToken][0] = "test"
	token, err := obtainTokenFromRsp(resp)
	assert.Nil(t, err)
	assert.Equal(t, "test", resp.Header[xSubjectToken][0])

	resp.StatusCode = 401
	token, err = obtainTokenFromRsp(resp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "API response status code is "+strconv.Itoa(resp.StatusCode))))
	assert.Empty(t, token)

	temp := "\"error_msg\": \"Orchestration error: Invalid query parameter: offset, number required\""
	resp.Body = ioutil.NopCloser(bytes.NewBuffer([]byte(temp)))
	token, err = obtainTokenFromRsp(resp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, temp)))
	assert.Empty(t, token)
}

func TestObtainTokenFromRemote(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	result, err := obtainAccountTokenFromRemote(ctx)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "failed to obtain API details"))))
	assert.Empty(t, result)

	ctx.Command = &model.Command{Service: "HWCloudCliTest", Operation: "AddResource"}
	ctx.InputParams = meta.InputParams{"offset": &meta.InputParam{Value: "1", HasParsed: true},
		config.UserNameWithCli: &meta.InputParam{Value: "testUserName", HasParsed: true},
		config.PasswordWithCli: &meta.InputParam{Value: "testPassword", HasParsed: true},
		config.DomainWithCli:   &meta.InputParam{Value: "testDomain", HasParsed: true},
		config.RegionWithCli:   &meta.InputParam{Value: "testRegion", HasParsed: true}}
	ctx.Command.Definition = &meta.ApiDefinition{Request: meta.CLIRequest{Body: []string{"testBody"}, HostList: []string{"testHost"}}}
	result, err = obtainAccountTokenFromRemote(ctx)
	assert.Empty(t, result)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "parse \"://testHost\": missing protocol scheme")))
}

func TestExchangeCurrentToken(t *testing.T) {
	regionParam := config.IsGlobalService
	anonymousProfile := config.Profile{AuthMode: meta.XAuthToken}
	err := prepareTokenProfileForTest(&anonymousProfile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	config.IsGlobalService = false
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &anonymousProfile)
	ctx.Command.HasProjectIdParam = true
	err = exchangeCurrentToken(ctx, ctx.Command.Profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli)))

	tk, err := anonymousProfile.GetEncryptToken()
	assert.Nil(t, err)
	assert.Equal(t, "test", string(tk))
	config.IsGlobalService = regionParam
}

func TestCreateAndSetProfileByAKSK(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{})
	ctx.Command.HasProjectIdParam = true
	ctx.Options = meta.InputParams{config.ProfileFieldWithCli: &meta.InputParam{Value: "test", HasParsed: true}}
	ctx.AuthParams = meta.InputParams{
		config.AccessKeyWithCli: &meta.InputParam{Value: "TESTACCESSKEYIDVALUE", HasParsed: true},
		config.SecretKeyWithCli: &meta.InputParam{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true},
	}
	err := buildProfileByAKSK(ctx)
	assert.Nil(t, err)
	assert.Equal(t, meta.AkSk, ctx.Command.Profile.AuthMode)

	expectProfile := &config.Profile{
		AuthMode:        meta.AkSk,
		AccessKeyId:     "testAK",
		SecretAccessKey: "testSK",
	}

	ctx.Options = meta.InputParams{}
	ctx.Command.Profile = &config.Profile{}
	err = buildProfileByAKSK(ctx)
	assert.Nil(t, err)
	assert.Equal(t, expectProfile.AuthMode, ctx.Command.Profile.AuthMode)
}

func TestCreateAndSetProfileByAccount(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{Region: "testRegion", ProjectId: "testProjectId"})
	ctx.Command.Service = "HWCloudCliTest"
	ctx.InputParams = meta.InputParams{
		config.UserNameWithCli: &meta.InputParam{Value: "testUserName", HasParsed: true},
		config.DomainWithCli:   &meta.InputParam{Value: "testDomain", HasParsed: true},
		model.UserProjectId:    &meta.InputParam{Value: "testProjectId", HasParsed: true},
		config.RegionWithCli:   &meta.InputParam{Value: "testRegion", HasParsed: true}}
	err := buildProfileByAccount(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, config.UserNameWithCli+util.Comma+config.PasswordWithCli+util.Comma+config.DomainWithCli)))
	ctx.InputParams[config.PasswordWithCli] = &meta.InputParam{Value: util.NullString, HasParsed: true}
	err = buildProfileByAccount(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, config.UserNameWithCli+util.Comma+config.PasswordWithCli+util.Comma+config.DomainWithCli)))
}

func TestBuildProfileByToken(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{Region: "cn-north-7", ProjectId: "testProjectId"})
	ctx.Command.HasProjectIdParam = true
	ctx.Options = meta.InputParams{config.Mode: &meta.InputParam{Value: string(meta.AkSk), HasParsed: true}}
	err := buildProfileByToken(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_MODE_NOT_MATCH_OTHER_AUTH_PARAMS_ERROR, string(meta.XAuthToken), config.Mode, string(meta.XAuthToken))))
	delete(ctx.Options, config.Mode)

	ctx.AuthParams = meta.InputParams{config.XAuthToken: &meta.InputParam{Value: "testToken1", HasParsed: true}}
	assert.Nil(t, buildProfileByToken(ctx))
	assert.True(t, len(ctx.Command.Profile.XAuthToken) > 0)
	assert.Equal(t, "cn-north-7", ctx.Command.Profile.Region)
	assert.Equal(t, "testProjectId", ctx.Command.Profile.ProjectId)

	ctx.Command.Profile = &config.Profile{}
	ctx.Command.HasProjectIdParam = false
	ctx.AuthParams = meta.InputParams{config.XAuthTokenWithCli: &meta.InputParam{Value: "testToken2", HasParsed: true}}
	assert.Nil(t, buildProfileByToken(ctx))
	assert.True(t, len(ctx.Command.Profile.XAuthToken) > 0)
	assert.Equal(t, meta.XAuthToken, ctx.Command.Profile.AuthMode)

	ctx.Options = meta.InputParams{
		config.ProfileFieldWithCli: &meta.InputParam{Value: config.DefaultProfile, HasParsed: true},
		config.ProfileField:        &meta.InputParam{Value: "aoding", HasParsed: true},
	}
	assert.Nil(t, buildProfileByToken(ctx))
	assert.True(t, len(ctx.Command.Profile.XAuthToken) > 0)
	assert.Equal(t, meta.XAuthToken, ctx.Command.Profile.AuthMode)
}

func TestBuildTempInputTokenProfile(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.AuthParams = meta.InputParams{config.XAuthToken: &meta.InputParam{Value: "token", HasParsed: true}}
	ctx.Command.HasProjectIdParam = true
	profile := &config.Profile{}
	err := buildTempInputTokenProfile(ctx, profile)
	assert.Nil(t, err)
	assert.True(t, len(profile.XAuthToken) > 0)
	assert.Equal(t, meta.XAuthToken, profile.AuthMode)

	ctx.AuthParams = meta.InputParams{
		config.XAuthToken:        &meta.InputParam{Value: util.NullString, HasParsed: true},
		config.XAuthTokenWithCli: &meta.InputParam{Value: "token", HasParsed: true},
	}
	err = buildTempInputTokenProfile(ctx, profile)
	assert.Nil(t, err)
	assert.True(t, len(profile.XAuthToken) > 0)
	assert.Equal(t, meta.XAuthToken, profile.AuthMode)

	ctx.AuthParams = meta.InputParams{config.XAuthToken: &meta.InputParam{Value: "token", HasParsed: true}}
	ctx.Options = meta.InputParams{config.ProfileField: &meta.InputParam{Value: "ss", HasParsed: true}}
	err = buildTempInputTokenProfile(ctx, profile)
	assert.Nil(t, err)
	assert.True(t, len(profile.XAuthToken) > 0)
	assert.Equal(t, meta.XAuthToken, profile.AuthMode)
}

func TestBuildTempAKSKProfile(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.AuthParams = meta.InputParams{
		config.SecurityTokenWithCli: &meta.InputParam{Value: "Eugxxos", HasParsed: true},
	}
	ctx.Command.HasProjectIdParam = true
	profile := &config.Profile{}
	err := buildTempAKSKProfile(ctx, profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, config.AccessKeyWithCli+util.Comma+config.SecretKeyWithCli+util.Comma+config.SecurityTokenWithCli)))

	ctx.AuthParams[config.AccessKeyWithCli] = &meta.InputParam{Value: "ggpj", HasParsed: true}
	ctx.AuthParams[config.SecretKeyWithCli] = &meta.InputParam{Value: "ggpj", HasParsed: true}
	err = buildTempAKSKProfile(ctx, profile)
	assert.Nil(t, err)
	assert.Equal(t, meta.AkSk, profile.AuthMode)
	assert.True(t, len(profile.AccessKeyId) > 0)
	assert.True(t, len(profile.SecretAccessKey) > 0)
	assert.True(t, len(profile.SecurityToken) > 0)
}

func TestObtainAccountToken(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}},
		&config.Profile{ProfileName: "test", Region: "cn-north-7", ProjectId: "testProjectId"})
	ctx.AuthParams = meta.InputParams{
		config.UserName: &meta.InputParam{Value: "testUserName", HasParsed: true},
		config.Password: &meta.InputParam{Value: "testPassword", HasParsed: true},
		config.Domain:   &meta.InputParam{Value: "testDomain", HasParsed: true},
	}
	err := obtainAccountToken(ctx, ctx.Command.Profile, false)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, util.NullString))
	}
}

func TestBuildIamApiCommand(t *testing.T) {
	iamCommand := &model.Command{Service: model.IamServer, Operation: getAccountTokenApi, IsAutoComplete: util.InteractiveMode,
		Definition: &meta.ApiDefinition{Request: meta.CLIRequest{
			Scheme: model.TagHttps, HostList: []string{"host.test.xx"}, XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8",
		}}}
	err := buildIamApiCommand(iamCommand, getAccountTokenApi)
	assert.Nil(t, err)
	assert.Contains(t, iamCommand.Definition.Request.Path, "/tokens")
	assert.Equal(t, util.PostMethod, iamCommand.Definition.Request.Method)
	iamCommand.Operation = getDomainIdApi
	err = buildIamApiCommand(iamCommand, getDomainIdApi)
	assert.Nil(t, err)
	assert.Contains(t, iamCommand.Definition.Request.Path, "/domains")
	assert.Equal(t, util.GetMethod, iamCommand.Definition.Request.Method)
	iamCommand.Operation = getProjectIdApi
	err = buildIamApiCommand(iamCommand, getProjectIdApi)
	assert.Nil(t, err)
	assert.Equal(t, "/v3/projects", iamCommand.Definition.Request.Path)
	assert.Equal(t, util.GetMethod, iamCommand.Definition.Request.Method)
	iamCommand.Operation = createProjectIdApi
	err = buildIamApiCommand(iamCommand, createProjectIdApi)
	assert.Nil(t, err)
	assert.Equal(t, "/v3/projects", iamCommand.Definition.Request.Path)
	assert.Equal(t, util.PostMethod, iamCommand.Definition.Request.Method)
	iamCommand.Operation = listRegionsApi
	err = buildIamApiCommand(iamCommand, listRegionsApi)
	assert.Nil(t, err)
	assert.Equal(t, "/v3/regions", iamCommand.Definition.Request.Path)
	assert.Equal(t, util.GetMethod, iamCommand.Definition.Request.Method)
	iamCommand.Operation = "cn-north-7"
	err = buildIamApiCommand(iamCommand, "cn-north-7")
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, "cn-north-7")))
}

func TestBuildIamCommand(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{Region: "cn-north-7"})
	completeIamCommand(ctx.Command, getAccountTokenApi)
	ctx.Command.Definition.Request.HostList = []string{"host.test.xx"}
	err := buildIamCommand(ctx, getAccountTokenApi)
	assert.Nil(t, err)
	assert.Contains(t, ctx.Command.Definition.Request.Path, "/tokens")
	assert.Equal(t, util.PostMethod, ctx.Command.Definition.Request.Method)
	assert.Len(t, ctx.Command.Definition.Request.HostList, 1)
	assert.Equal(t, defaultIamHost, ctx.Command.Definition.Request.HostList[0])
	ctx.Command.Operation = getDomainIdApi
	err = buildIamCommand(ctx, getDomainIdApi)
	assert.Nil(t, err)
	assert.Contains(t, ctx.Command.Definition.Request.Path, "/domains")
	assert.Equal(t, util.GetMethod, ctx.Command.Definition.Request.Method)
	ctx.Command.Operation = getProjectIdApi
	err = buildIamCommand(ctx, getProjectIdApi)
	assert.Nil(t, err)
	assert.Equal(t, "/v3/projects", ctx.Command.Definition.Request.Path)
	assert.Equal(t, util.GetMethod, ctx.Command.Definition.Request.Method)
	ctx.Command.Operation = createProjectIdApi
	err = buildIamCommand(ctx, createProjectIdApi)
	assert.Nil(t, err)
	assert.Equal(t, "/v3/projects", ctx.Command.Definition.Request.Path)
	assert.Equal(t, util.PostMethod, ctx.Command.Definition.Request.Method)
	ctx.Command.Operation = listRegionsApi
	err = buildIamCommand(ctx, listRegionsApi)
	assert.Nil(t, err)
	assert.Equal(t, "/v3/regions", ctx.Command.Definition.Request.Path)
	assert.Equal(t, util.GetMethod, ctx.Command.Definition.Request.Method)
	ctx.Command.Operation = "cn-north-7"
	err = buildIamCommand(ctx, "cn-north-7")
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, "cn-north-7")))
}

func TestAllParamForAccountExist(t *testing.T) {
	params := meta.InputParams{config.UserNameWithCli: &meta.InputParam{Value: util.NullString, HasParsed: true}}
	err := allParamForAccountExist(params)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, config.UserNameWithCli+util.Comma+config.PasswordWithCli+util.Comma+config.DomainWithCli)))
	params[config.PasswordWithCli] = &meta.InputParam{Value: util.NullString, HasParsed: true}
	params[config.DomainWithCli] = &meta.InputParam{Value: util.NullString, HasParsed: true}
	err = allParamForAccountExist(params)
	assert.Nil(t, err)
}

func TestSetProfileFromConfig(t *testing.T) {
	configuration, err := config.CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	inputParams := meta.InputParams{
		config.ProfileFieldWithCli:   &meta.InputParam{Value: "testTime01", HasParsed: true},
		config.AccessKeyWithCli:      &meta.InputParam{Value: "TESTACCESSKEY", HasParsed: true},
		config.SecretKeyWithCli:      &meta.InputParam{Value: "TESTSECRETKEY", HasParsed: true},
		config.ReadTimeoutWithCli:    &meta.InputParam{Value: "5", HasParsed: true},
		config.ConnectTimeoutWithCli: &meta.InputParam{Value: "6", HasParsed: true}}
	err = config.ModifyAndSaveConfiguration(configuration, "testTime01", inputParams)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	inputParams[config.ProfileFieldWithCli].Value = "testTime02"
	inputParams[config.ReadTimeoutWithCli].Value = "7"
	inputParams[config.ConnectTimeoutWithCli].Value = "8"
	err = config.ModifyProfile(configuration, "testTime02", inputParams)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: configuration},
		&config.Profile{Region: "cn-north-7", ProjectId: "testProjectId"})
	ctx.Options[config.ProfileFieldWithCli] = &meta.InputParam{Value: "testTime01", HasParsed: true}
	err = setProfileFromConfig(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testProjectId", ctx.Command.Profile.ProjectId)
	assert.Equal(t, "testTime01", ctx.Command.Profile.ProfileName)

	inputParams = meta.InputParams{config.ProfileFieldWithCli: &meta.InputParam{Value: "testTime01", HasParsed: true}}
	config.DeleteConfigure(ctx.Command.Conf, inputParams)
	inputParams[config.ProfileFieldWithCli].Value = "testTime02"
	config.DeleteConfigure(ctx.Command.Conf, inputParams)
}

func TestSetProfileFromConfig_ecsAgency(t *testing.T) {
	configuration, err := config.CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	inputParams := meta.InputParams{config.ModeWithCli: &meta.InputParam{Value: string(meta.EcsAgency), HasParsed: true}}
	err = config.ModifyAndSaveConfiguration(configuration, "testEcsAgency", inputParams)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: configuration}, &config.Profile{Region: "cn-north-7", ProjectId: "testProjectId"})
	err = setProfileFromConfig(ctx)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString))))
	inputParams = meta.InputParams{config.ProfileFieldWithCli: &meta.InputParam{Value: "testEcsAgency", HasParsed: true}}
	config.DeleteConfigure(ctx.Command.Conf, inputParams)
}

func prepareContextForAgProfileTest() *model.Context {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{}},
		&config.Profile{})
	ctx.Command.HasProjectIdParam = true
	ctx.Options = meta.InputParams{config.ProfileFieldWithCli: &meta.InputParam{Value: "test", HasParsed: true}}
	ctx.AuthParams = meta.InputParams{
		config.AgDomainName: &meta.InputParam{Value: "test", HasParsed: true},
		config.AgName:       &meta.InputParam{Value: "test", HasParsed: true},
	}
	return ctx
}

func TestSetProfile(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn},
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, nil)
	ctx.Command.HasProjectIdParam = true
	ctx.AuthParams = meta.InputParams{config.AccessKey: &meta.InputParam{Value: "test", HasParsed: true}}
	region := &meta.InputParam{Value: "cn-north-7", HasParsed: true}
	err := setProfile(ctx, region)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, config.AccessKey+util.Comma+config.SecretKeyWithCli)))

	ctx.AuthParams[config.SecretKey] = &meta.InputParam{Value: "test", HasParsed: true}
	err = setProfile(ctx, region)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	ctx.AuthParams = meta.InputParams{config.UserName: &meta.InputParam{Value: "test", HasParsed: true},
		config.Password: &meta.InputParam{Value: "test", HasParsed: true},
		config.Domain:   &meta.InputParam{Value: "test", HasParsed: true}}
	err = setProfile(ctx, region)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, util.NullString))
		assert.Contains(t, err.Error(), util.GetMessageWithTwoParam(util.MSG_USER_PASSWORD_ACCESS_FAILED_ERROR, util.NullString, util.GetSupportUrl(util.AuthSupport)))
	}

	ctx.AuthParams = meta.InputParams{config.XAuthToken: &meta.InputParam{Value: "test", HasParsed: true},
		config.DomainId: &meta.InputParam{Value: "testDomainIdValueForNormalLength", HasParsed: true}}
	ctx.Command.HasDomainIdParam = true
	err = setProfile(ctx, region)
	assert.Nil(t, err)

	ctx.AuthParams[config.DomainId].Value = "test"
	err = setProfile(ctx, region)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, config.DomainId, util.GetSupportUrl(util.AuthSupport))))

	ctx.AuthParams = meta.InputParams{config.SystemProjectId: &meta.InputParam{Value: "test", HasParsed: true}}
	err = setProfile(ctx, region)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, config.SystemProjectId, util.GetSupportUrl(util.AuthSupport))))

	ctx.Command.JsonInputInfo = &model.JsonInputInfo{JsonContent: &model.JsonInputMap{Path: map[string]interface{}{config.SystemProjectId: util.NullString}}}
	err = setProfile(ctx, region)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.SystemProjectId)))
}

func TestGetIamHostByRegion(t *testing.T) {
	endpointList := &meta.EndpointList{Service: "test"}
	host := getIamHostByRegion("wrong-region", endpointList)
	assert.Len(t, host, 1)
	if len(host) == 1 {
		assert.Equal(t, defaultIamHost, host[0])
	}
	endpointList.GroupList = []meta.EndpointDefinition{
		{Region: "cn-test-1", Endpoints: []string{"cn.test1.xx"}, GroupId: "testGroupId1"},
		{Region: "cn-test-2", Endpoints: []string{"cn.test2.xx"}, GroupId: "testGroupId2"}}
	host = getIamHostByRegion("cn-test-1", endpointList)
	assert.Len(t, host, 1)
	if len(host) == 1 {
		assert.Equal(t, "cn.test1.xx", host[0])
	}
}

func TestBuildIamServiceHost(t *testing.T) {
	iamCommand := &model.Command{Service: model.IamServer, Operation: getAccountTokenApi, IsAutoComplete: util.InteractiveMode,
		Definition: &meta.ApiDefinition{Request: meta.CLIRequest{
			Scheme: model.TagHttps, XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8",
		}}}
	util.Station = "g42"
	host := buildIamServiceHost(iamCommand, "wrong-region")
	assert.Len(t, host, 1)
	if len(host) == 1 {
		assert.Equal(t, defaultIamHost, host[0])
	}
	util.Station = "intl"
	host = buildIamServiceHost(iamCommand, "cn-north-7")
	assert.Len(t, host, 1)
	if len(host) == 1 {
		assert.Equal(t, defaultIamHost, host[0])
	}
	util.Station = "cn"
	host = buildIamServiceHost(iamCommand, "wrong-region")
	assert.Len(t, host, 1)
	if len(host) == 1 {
		assert.Equal(t, defaultIamHost, host[0])
	}
	iamCommand.Service = "test"
	host = buildIamServiceHost(iamCommand, "wrong-region")
	assert.Len(t, host, 1)
	if len(host) == 1 {
		assert.Equal(t, defaultIamHost, host[0])
	}
}

func TestIsEcsAgencyMode(t *testing.T) {
	inputParams := meta.InputParams{
		config.ReadTimeoutWithCli:    &meta.InputParam{Value: "5", HasParsed: true},
		config.ConnectTimeoutWithCli: &meta.InputParam{Value: "6", HasParsed: true}}
	isEAMode := isEcsAgencyMode(inputParams)
	assert.False(t, isEAMode)
	inputParams = meta.InputParams{
		config.ModeWithCli: &meta.InputParam{Value: string(meta.EcsAgency), HasParsed: true}}
	isEAMode = isEcsAgencyMode(inputParams)
	assert.True(t, isEAMode)
}

func TestProfileNotExistError(t *testing.T) {
	isExistErr := profileNotExistError(util.NullString)
	assert.False(t, isExistErr)
	isExistErr = profileNotExistError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName))
	assert.True(t, isExistErr)
}

func TestBuildProfileByEcsAgency(t *testing.T) {
	tempProfile := &config.Profile{Region: "cn-north-7"}
	err := buildProfileByEcsAgency(tempProfile)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString))))
}

func TestBuildTempProfileByParams(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn},
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, nil)
	ctx.Command.Profile = &config.Profile{Region: "cn-north-7"}
	ctx.AuthParams = meta.InputParams{config.AgName: &meta.InputParam{Value: "test", HasParsed: true}}
	err := buildTempProfileByParams(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, config.AgDomainId+util.RefSeparator+config.AgDomainName+util.Comma+config.AgName)))
	ctx.AuthParams = meta.InputParams{config.UserNameWithCli: &meta.InputParam{Value: "test", HasParsed: true}}
	err = buildTempProfileByParams(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, config.UserNameWithCli+util.Comma+config.PasswordWithCli+util.Comma+config.DomainWithCli)))

	ctx.AuthParams = meta.InputParams{config.AccessKeyWithCli: &meta.InputParam{Value: "test", HasParsed: true}}
	err = buildTempProfileByParams(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, config.AccessKeyWithCli+util.Comma+config.SecretKeyWithCli)))

	ctx.AuthParams = meta.InputParams{config.XAuthTokenWithCli: &meta.InputParam{Value: "test", HasParsed: true}}
	err = buildTempProfileByParams(ctx)
	assert.Nil(t, err)
	ctx.AuthParams = meta.InputParams{}
	err = buildTempProfileByParams(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))

	ctx.Options = meta.InputParams{config.ModeWithCli: &meta.InputParam{Value: string(meta.EcsAgency), HasParsed: true}}
	err = buildTempProfileByParams(ctx)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString))))
}
