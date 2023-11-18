// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
	"io"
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
		config.XAuthTokenOldParam: identityTokenId,
		config.RegionOldParam:     projectNameScope,
		config.ProjectIdOldParam:  projectIdScope,
	}
	targetParamMap := make(map[string]string)
	buildExchangeTokenMap(targetParamMap)
	assert.Equal(t, expectParamMap, targetParamMap)
}

func TestBuildAuthScopeParam(t *testing.T) {
	paramMap := make(map[string]string)
	buildExchangeTokenMap(paramMap)
	profile := &config.Profile{}
	params := common.InputParams{}
	err := buildAuthScopeParam(params, true, paramMap, profile)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionParam))
	assert.Len(t, params, 0)

	profile.ProjectId = "test"
	err = buildAuthScopeParam(params, true, paramMap, profile)
	assert.Nil(t, err)
	assert.Len(t, params, 1)
	assert.Equal(t, "test", params[paramMap[config.ProjectIdOldParam]].Value)

	profile.ProjectId = util.NullString
	params = common.InputParams{}
	err = buildAuthScopeParam(params, false, paramMap, profile)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionParam))
	profile.Region = "test"
	params = common.InputParams{}
	err = buildAuthScopeParam(params, false, paramMap, profile)
	assert.Nil(t, err)
	assert.Equal(t, "test", params[paramMap[config.RegionOldParam]].Value)
}

func parseInputUserParamToMapForTest(input []string) common.InputParams {
	params := common.InputParams{}
	for _, v := range input {
		paramKey, paramValue := model.GetParamDetail(v)
		params[paramKey] = &common.InputParam{Value: paramValue, HasParsed: true}
	}
	return params
}

func TestReplaceObtainTokenParam(t *testing.T) {
	anonymousProfile := &config.Profile{}
	config.IsGlobalService = true
	params := parseInputUserParamToMapForTest([]string{util.ParamPrefix + config.UserNameParam + util.EqualSign + "testUserName",
		util.ParamPrefix + config.PasswordParam + util.EqualSign + "testPassword", util.ParamPrefix + config.DomainParam + util.EqualSign + "testDomainId"})
	paramSlice, err := replaceObtainTokenParam(params, anonymousProfile, false, false)
	assert.Nil(t, err)
	expect := common.InputParams{identityMethods: &common.InputParam{Value: passwordMethod, HasParsed: true},
		identityUserName:   &common.InputParam{Value: "testUserName", HasParsed: true},
		identityPassword:   &common.InputParam{Value: "testPassword", HasParsed: true},
		identityDomainName: &common.InputParam{Value: "testDomainId", HasParsed: true}}
	assert.Equal(t, expect, paramSlice)

	paramSlice, err = replaceObtainTokenParam(params, anonymousProfile, true, false)
	assert.Nil(t, err)
	assert.Equal(t, expect, paramSlice)

	config.IsGlobalService = false
	paramSlice, err = replaceObtainTokenParam(params, anonymousProfile, false, false)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionParam))
	delete(expect, domainNameScope)
	assert.Equal(t, expect, paramSlice)

	anonymousProfile.Region = "testRegion"
	paramSlice, err = replaceObtainTokenParam(params, anonymousProfile, false, false)
	assert.Nil(t, err)
	expect[projectNameScope] = &common.InputParam{Value: "testRegion", HasParsed: true}
	assert.Equal(t, expect, paramSlice)

	anonymousProfile.Region = util.NullString
	paramSlice, err = replaceObtainTokenParam(params, anonymousProfile, true, false)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionParam))
	delete(expect, projectNameScope)
	assert.Equal(t, expect, paramSlice)

	anonymousProfile.ProjectId = "testProjectId"
	paramSlice, err = replaceObtainTokenParam(params, anonymousProfile, true, false)
	assert.Nil(t, err)
	expect[projectIdScope] = &common.InputParam{Value: "testProjectId", HasParsed: true}
	assert.Equal(t, expect, paramSlice)
}

func TestReplaceExchangeTokenParam(t *testing.T) {
	anonymousProfile := &config.Profile{}
	err := anonymousProfile.SetKeyAndNonceByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	config.IsGlobalService = true
	paramSlice, err := replaceExchangeTokenParam(anonymousProfile, false)
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		string(common.XAuthToken), config.XAuthTokenParam))
	assert.Len(t, paramSlice, 1)
	err = anonymousProfile.SetToken(config.XAuthTokenOldParam, []byte("abcd"))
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
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionParam))
	assert.Len(t, paramSlice, 2)

	paramSlice, err = replaceExchangeTokenParam(anonymousProfile, false)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionParam))
	assert.Len(t, paramSlice, 2)

	err = anonymousProfile.SetProjectId(model.ApiParamProjectId, "testProjectIdValueOfNormalLength")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramSlice, err = replaceExchangeTokenParam(anonymousProfile, true)
	assert.Nil(t, err)
	assert.Len(t, paramSlice, 3)

	paramSlice, err = replaceExchangeTokenParam(anonymousProfile, false)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionParam))
	assert.Len(t, paramSlice, 2)

	anonymousProfile.Region = "cn-north-7"
	paramSlice, err = replaceExchangeTokenParam(anonymousProfile, true)
	assert.Nil(t, err)
	assert.Len(t, paramSlice, 3)
}

func TestPrepareObtainAccountTokenParam(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	input := []string{"--offset=1", util.ParamPrefix + config.UserNameParam + util.EqualSign + "testUsername",
		util.ParamPrefix + config.PasswordParam + util.EqualSign + "testPassword",
		util.ParamPrefix + config.DomainParam + util.EqualSign + "testDomain",
		util.ParamPrefix + config.RegionParam + util.EqualSign + "test"}
	params := parseInputUserParamToMapForTest(input)
	err = prepareObtainAccountTokenParam(ctx, params, true, false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionParam)))
	ctx.Command.Profile.ProjectId = "testProjectId"
	err = prepareObtainAccountTokenParam(ctx, params, true, false)
	assert.Nil(t, err)
	ctx.Command.Profile.ProjectId = util.NullString
	err = prepareObtainAccountTokenParam(ctx, params, false, false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionParam)))
	ctx.Command.Profile.Region = "test"
	err = prepareObtainAccountTokenParam(ctx, params, false, false)
	assert.Nil(t, err)
}

func prepareTokenProfileForTest(anonymousProfile *config.Profile) error {
	err := anonymousProfile.SetKeyAndNonceByDea(util.IntlDea)
	if err != nil {
		return err
	}
	return anonymousProfile.SetToken(config.XAuthTokenOldParam, []byte("test"))
}

func TestBuildExchangeTokenCtx(t *testing.T) {
	anonymousProfile := &config.Profile{
		AuthMode:  common.XAuthToken,
		ProjectId: "testProjectIdValueOfNormalLength",
		Region:    "cn-north-7",
	}
	err := prepareTokenProfileForTest(anonymousProfile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx, err := prepareContextForTest(anonymousProfile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = buildExchangeTokenCtx(ctx, true)
	assert.Nil(t, err)
}

func TestObtainTokenFromReq(t *testing.T) {
	request, err := http.NewRequest("GET", "requestUrl", nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err := obtainTokenFromReq(request)
	assert.Equal(t, model.JsonContentType, request.Header.Get(util.HeaderContentType))
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString)))
	assert.Len(t, token, 0)
}

func TestObtainTokenFromRsp(t *testing.T) {
	_, err := obtainTokenFromRsp(nil)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR,
		util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR))))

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
	assert.Len(t, token, 0)

	temp := `"error_msg": "Orchestration error: Invalid query parameter: offset, number required"`
	resp.Body = io.NopCloser(bytes.NewBuffer([]byte(temp)))
	token, err = obtainTokenFromRsp(resp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, temp)))
	assert.Len(t, token, 0)
}

func TestObtainTokenFromRemote(t *testing.T) {
	ctx := model.NewContext()
	result, err := obtainAccountTokenFromRemote(ctx)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR,
		"build request host failed"))))
	assert.Len(t, result, 0)

	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Operation = "AddResource"
	ctx.Command.Request = model.CLIRequest{Body: []string{"testBody"}, HostList: []string{"testHost"}}
	result, err = obtainAccountTokenFromRemote(ctx)
	assert.Len(t, result, 0)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR,
		`parse "://testHost": missing protocol scheme`)))

	ctx.AuthParams = common.InputParams{"offset": &common.InputParam{Value: "1", HasParsed: true},
		config.UserNameParam: &common.InputParam{Value: "testUserName", HasParsed: true},
		config.PasswordParam: &common.InputParam{Value: "testPassword", HasParsed: true},
		config.DomainParam:   &common.InputParam{Value: "testDomain", HasParsed: true},
		config.RegionParam:   &common.InputParam{Value: "testRegion", HasParsed: true},
	}
	ctx.Command.Profile = &config.Profile{Region: "cn-north-7"}
	if err = prepareObtainAccountTokenParam(ctx, ctx.AuthParams, ctx.Command.HasProjectIdParam, false); err != nil {
		return
	}
	result, err = obtainAccountTokenFromRemote(ctx)
	assert.Len(t, result, 0)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
		assert.Contains(t, err.Error(), util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, util.NullString))
	}
}

func TestExchangeCurrentToken(t *testing.T) {
	tokenProfile := &config.Profile{AuthMode: common.XAuthToken}
	err := prepareTokenProfileForTest(tokenProfile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx, err := prepareContextForTest(tokenProfile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.HasProjectIdParam = true
	err = exchangeCurrentToken(ctx, ctx.Command.Profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionParam)))

	tk, err := tokenProfile.GetToken()
	assert.Nil(t, err)
	assert.Equal(t, "test", string(tk))
}

func TestCreateAndSetProfileByAKSK(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.HasProjectIdParam = true
	ctx.Options = common.InputParams{config.ProfileParam: &common.InputParam{Value: "test", HasParsed: true}}
	ctx.AuthParams = common.InputParams{
		config.AccessKeyParam: &common.InputParam{Value: "TESTACCESSKEYIDVALUE", HasParsed: true},
		config.SecretKeyParam: &common.InputParam{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true},
	}
	err = buildProfileByAKSK(ctx)
	assert.Nil(t, err)
	assert.Equal(t, common.AkSk, ctx.Command.Profile.AuthMode)

	expectProfile := &config.Profile{
		AuthMode:        common.AkSk,
		AccessKeyId:     "testAK",
		SecretAccessKey: "testSK",
	}

	ctx.Options = common.InputParams{}
	ctx.Command.Profile = &config.Profile{}
	err = buildProfileByAKSK(ctx)
	assert.Nil(t, err)
	assert.Equal(t, expectProfile.AuthMode, ctx.Command.Profile.AuthMode)
}

func TestCreateAndSetProfileByAccount(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{Region: "testRegion", ProjectId: "testProjectId"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	ctx.InputParams = common.InputParams{
		config.UserNameParam:    &common.InputParam{Value: "testUserName", HasParsed: true},
		config.DomainParam:      &common.InputParam{Value: "testDomain", HasParsed: true},
		model.ApiParamProjectId: &common.InputParam{Value: "testProjectId", HasParsed: true},
		config.RegionParam:      &common.InputParam{Value: "testRegion", HasParsed: true}}
	err = buildProfileByAccount(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
			config.UserNameParam+util.Comma+config.PasswordParam+util.Comma+config.DomainParam)))
	ctx.InputParams[config.PasswordParam] = &common.InputParam{Value: util.NullString, HasParsed: true}
	err = buildProfileByAccount(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
			config.UserNameParam+util.Comma+config.PasswordParam+util.Comma+config.DomainParam)))
}

func TestBuildProfileByToken(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{Region: "cn-north-7", ProjectId: "testProjectId"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.HasProjectIdParam = true
	ctx.Options = common.InputParams{config.ModeOldParam: &common.InputParam{Value: string(common.AkSk), HasParsed: true}}
	err = buildProfileByToken(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_MODE_NOT_MATCH_OTHER_AUTH_PARAMS_ERROR,
		string(common.XAuthToken), config.ModeOldParam, string(common.XAuthToken))))
	delete(ctx.Options, config.ModeOldParam)

	ctx.AuthParams = common.InputParams{config.XAuthTokenOldParam: &common.InputParam{Value: "testToken1", HasParsed: true}}
	assert.Nil(t, buildProfileByToken(ctx))
	assert.True(t, len(ctx.Command.Profile.XAuthToken) > 0)
	assert.Equal(t, "cn-north-7", ctx.Command.Profile.Region)
	assert.Equal(t, "testProjectId", ctx.Command.Profile.ProjectId)

	ctx.Command.Profile = &config.Profile{}
	ctx.Command.HasProjectIdParam = false
	ctx.AuthParams = common.InputParams{config.XAuthTokenParam: &common.InputParam{Value: "testToken2", HasParsed: true}}
	assert.Nil(t, buildProfileByToken(ctx))
	assert.True(t, len(ctx.Command.Profile.XAuthToken) > 0)
	assert.Equal(t, common.XAuthToken, ctx.Command.Profile.AuthMode)

	ctx.Options = common.InputParams{
		config.ProfileParam:    &common.InputParam{Value: config.DefaultStr, HasParsed: true},
		config.ProfileOldParam: &common.InputParam{Value: "aoding", HasParsed: true},
	}
	assert.Nil(t, buildProfileByToken(ctx))
	assert.True(t, len(ctx.Command.Profile.XAuthToken) > 0)
	assert.Equal(t, common.XAuthToken, ctx.Command.Profile.AuthMode)
}

func TestBuildTempInputTokenProfile(t *testing.T) {
	ctx := model.NewContext()
	ctx.AuthParams = common.InputParams{config.XAuthTokenOldParam: &common.InputParam{Value: "token", HasParsed: true}}
	ctx.Command.HasProjectIdParam = true
	profile := &config.Profile{}
	err := buildTempInputTokenProfile(ctx, profile)
	assert.Nil(t, err)
	assert.True(t, len(profile.XAuthToken) > 0)
	assert.Equal(t, common.XAuthToken, profile.AuthMode)

	ctx.AuthParams = common.InputParams{
		config.XAuthTokenOldParam: &common.InputParam{Value: util.NullString, HasParsed: true},
		config.XAuthTokenParam:    &common.InputParam{Value: "token", HasParsed: true},
	}
	err = buildTempInputTokenProfile(ctx, profile)
	assert.Nil(t, err)
	assert.True(t, len(profile.XAuthToken) > 0)
	assert.Equal(t, common.XAuthToken, profile.AuthMode)

	ctx.AuthParams = common.InputParams{config.XAuthTokenOldParam: &common.InputParam{Value: "token", HasParsed: true}}
	ctx.Options = common.InputParams{config.ProfileOldParam: &common.InputParam{Value: "ss", HasParsed: true}}
	err = buildTempInputTokenProfile(ctx, profile)
	assert.Nil(t, err)
	assert.True(t, len(profile.XAuthToken) > 0)
	assert.Equal(t, common.XAuthToken, profile.AuthMode)
}

func TestBuildTempAKSKProfile(t *testing.T) {
	ctx := model.NewContext()
	ctx.AuthParams = common.InputParams{
		config.SecurityTokenParam: &common.InputParam{Value: "Eugxxos", HasParsed: true},
	}
	ctx.Command.HasProjectIdParam = true
	profile := &config.Profile{}
	err := buildTempAKSKProfile(ctx, profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		config.AccessKeyParam+util.Comma+config.SecretKeyParam+util.Comma+config.SecurityTokenParam)))

	ctx.AuthParams[config.AccessKeyParam] = &common.InputParam{Value: "ggpj", HasParsed: true}
	ctx.AuthParams[config.SecretKeyParam] = &common.InputParam{Value: "ggpj", HasParsed: true}
	err = buildTempAKSKProfile(ctx, profile)
	assert.Nil(t, err)
	assert.Equal(t, common.AkSk, profile.AuthMode)
	assert.True(t, len(profile.AccessKeyId) > 0)
	assert.True(t, len(profile.SecretAccessKey) > 0)
	assert.True(t, len(profile.SecurityToken) > 0)
}

func TestObtainAccountToken(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{ProfileName: "test", Region: "cn-north-7", ProjectId: "testProjectId"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.AuthParams = common.InputParams{
		config.UserNameOldParam: &common.InputParam{Value: "testUserName", HasParsed: true},
		config.PasswordOldParam: &common.InputParam{Value: "testPassword", HasParsed: true},
		config.DomainOldParam:   &common.InputParam{Value: "testDomain", HasParsed: true},
	}
	err = obtainAccountToken(ctx, ctx.Command.Profile, false)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, util.NullString))
	}
}

func TestBuildIamApiCommand(t *testing.T) {
	iamCmd := model.NewCommand()
	iamCmd.Service = model.IamServer
	iamCmd.Operation = getAccountTokenApi
	iamCmd.Request = model.CLIRequest{
		Scheme: model.HttpsScheme, HostList: []string{"host.test.xx"}, XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8"}
	iamCmd.SetAutoComplete(util.InteractiveMode)
	assert.Nil(t, buildIamApiCommand(iamCmd, getAccountTokenApi))
	assert.Contains(t, iamCmd.Request.Path, "/tokens")
	assert.Equal(t, util.PostMethod, iamCmd.Request.Method)
	iamCmd.Operation = getDomainIdApi
	assert.Nil(t, buildIamApiCommand(iamCmd, getDomainIdApi))
	assert.Contains(t, iamCmd.Request.Path, "/domains")
	assert.Equal(t, util.GetMethod, iamCmd.Request.Method)
	iamCmd.Operation = getProjectIdApi
	assert.Nil(t, buildIamApiCommand(iamCmd, getProjectIdApi))
	assert.Equal(t, "/v3/projects", iamCmd.Request.Path)
	assert.Equal(t, util.GetMethod, iamCmd.Request.Method)
	iamCmd.Operation = createProjectIdApi
	assert.Nil(t, buildIamApiCommand(iamCmd, createProjectIdApi))
	assert.Equal(t, "/v3/projects", iamCmd.Request.Path)
	assert.Equal(t, util.PostMethod, iamCmd.Request.Method)
	iamCmd.Operation = listRegionsApi
	assert.Nil(t, buildIamApiCommand(iamCmd, listRegionsApi))
	assert.Equal(t, "/v3/regions", iamCmd.Request.Path)
	assert.Equal(t, util.GetMethod, iamCmd.Request.Method)
	iamCmd.Operation = "cn-north-7"
	util.EqualError(t, buildIamApiCommand(iamCmd, "cn-north-7"), fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, "cn-north-7")))
}

func TestBuildIamCommand(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{ProfileName: "test", Region: "cn-north-7"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	completeIamCommand(ctx.Command, getAccountTokenApi)
	ctx.Command.Request.HostList = []string{"host.test.xx"}
	err = buildIamCommand(ctx, getAccountTokenApi)
	assert.Nil(t, err)
	assert.Contains(t, ctx.Command.Request.Path, "/tokens")
	assert.Equal(t, util.PostMethod, ctx.Command.Request.Method)
	assert.Len(t, ctx.Command.Request.HostList, 1)
	assert.Equal(t, defaultIamHost, ctx.Command.Request.HostList[0])
	ctx.Command.Operation = getDomainIdApi
	err = buildIamCommand(ctx, getDomainIdApi)
	assert.Nil(t, err)
	assert.Contains(t, ctx.Command.Request.Path, "/domains")
	assert.Equal(t, util.GetMethod, ctx.Command.Request.Method)
	ctx.Command.Operation = getProjectIdApi
	err = buildIamCommand(ctx, getProjectIdApi)
	assert.Nil(t, err)
	assert.Equal(t, "/v3/projects", ctx.Command.Request.Path)
	assert.Equal(t, util.GetMethod, ctx.Command.Request.Method)
	ctx.Command.Operation = createProjectIdApi
	err = buildIamCommand(ctx, createProjectIdApi)
	assert.Nil(t, err)
	assert.Equal(t, "/v3/projects", ctx.Command.Request.Path)
	assert.Equal(t, util.PostMethod, ctx.Command.Request.Method)
	ctx.Command.Operation = listRegionsApi
	err = buildIamCommand(ctx, listRegionsApi)
	assert.Nil(t, err)
	assert.Equal(t, "/v3/regions", ctx.Command.Request.Path)
	assert.Equal(t, util.GetMethod, ctx.Command.Request.Method)
	ctx.Command.Operation = "cn-north-7"
	err = buildIamCommand(ctx, "cn-north-7")
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, "cn-north-7")))
}

func TestAllParamForAccountExist(t *testing.T) {
	params := common.InputParams{config.UserNameParam: &common.InputParam{Value: util.NullString, HasParsed: true}}
	err := allParamForAccountExist(params)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
			config.UserNameParam+util.Comma+config.PasswordParam+util.Comma+config.DomainParam)))
	params[config.PasswordParam] = &common.InputParam{Value: util.NullString, HasParsed: true}
	params[config.DomainParam] = &common.InputParam{Value: util.NullString, HasParsed: true}
	err = allParamForAccountExist(params)
	assert.Nil(t, err)
}

func TestSetProfileFromConfig(t *testing.T) {
	inputParams := common.InputParams{
		config.ProfileParam:        &common.InputParam{Value: "testTime01", HasParsed: true},
		config.AccessKeyParam:      &common.InputParam{Value: "TESTACCESSKEY", HasParsed: true},
		config.SecretKeyParam:      &common.InputParam{Value: "TESTSECRETKEY", HasParsed: true},
		config.ReadTimeoutParam:    &common.InputParam{Value: "5", HasParsed: true},
		config.ConnectTimeoutParam: &common.InputParam{Value: "6", HasParsed: true}}
	ctx, err := prepareConfigureWithProfileForTest(inputParams, &config.Profile{Region: "cn-north-7", ProjectId: "testProjectId"}, "testTime01")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	inputParams[config.ProfileParam].Value = "testTime02"
	inputParams[config.ReadTimeoutParam].Value = "7"
	inputParams[config.ConnectTimeoutParam].Value = "8"
	err = config.ModifyProfile(ctx.Command.Conf.Configuration, "testTime02", inputParams)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Options[config.ProfileParam] = &common.InputParam{Value: "testTime01", HasParsed: true}
	err = setProfileFromConfig(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testProjectId", ctx.Command.Profile.ProjectId)
	assert.Equal(t, "testTime01", ctx.Command.Profile.ProfileName)
}

func TestSetProfileFromConfig_ecsAgency(t *testing.T) {
	inputParams := common.InputParams{config.ModeParam: &common.InputParam{Value: string(common.EcsAgency), HasParsed: true}}
	ctx, err := prepareConfigureWithProfileForTest(inputParams, &config.Profile{Region: "cn-north-7", ProjectId: "testProjectId"}, "testEcsAgency")
	if err != nil {
		return
	}
	err = setProfileFromConfig(ctx)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString))))
}

func prepareContextForAgProfileForTest() (*model.Context, error) {
	ctx, err := prepareContextForTest(&config.Profile{})
	if err != nil {
		return ctx, err
	}
	ctx.Command.HasProjectIdParam = true
	ctx.Options = common.InputParams{config.ProfileParam: &common.InputParam{Value: "test", HasParsed: true}}
	ctx.AuthParams = common.InputParams{
		config.AgDomainName: &common.InputParam{Value: "test", HasParsed: true},
		config.AgName:       &common.InputParam{Value: "test", HasParsed: true}}
	return ctx, nil
}

func TestSetProfile(t *testing.T) {
	ctx := model.NewMiddleContext(&config.Conf{
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, nil)
	ctx.Command.HasProjectIdParam = true
	ctx.AuthParams = common.InputParams{config.AccessKeyOldParam: &common.InputParam{Value: "test", HasParsed: true}}
	region := &common.InputParam{Value: "cn-north-7", HasParsed: true}
	err := setProfile(ctx, region)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, config.AccessKeyOldParam+util.Comma+config.SecretKeyParam)))

	ctx.AuthParams[config.SecretKeyOldParam] = &common.InputParam{Value: "test", HasParsed: true}
	err = setProfile(ctx, region)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	ctx.AuthParams = common.InputParams{config.UserNameOldParam: &common.InputParam{Value: "test", HasParsed: true},
		config.PasswordOldParam: &common.InputParam{Value: "test", HasParsed: true},
		config.DomainOldParam:   &common.InputParam{Value: "test", HasParsed: true}}
	err = setProfile(ctx, region)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, util.NullString))
		assert.Contains(t, err.Error(), util.GetMessageWithTwoParam(util.MSG_USER_PASSWORD_ACCESS_FAILED_ERROR, util.NullString, util.GetSupportUrl(util.AuthSupport)))
	}

	ctx.AuthParams = common.InputParams{config.XAuthTokenOldParam: &common.InputParam{Value: "test", HasParsed: true},
		config.DomainIdOldParam: &common.InputParam{Value: "testDomainIdValueForNormalLength", HasParsed: true}}
	ctx.Command.HasDomainIdParam = true
	err = setProfile(ctx, region)
	assert.Nil(t, err)

	ctx.AuthParams[config.DomainIdOldParam].Value = "test"
	err = setProfile(ctx, region)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, config.DomainIdOldParam, util.GetSupportUrl(util.AuthSupport))))

	ctx.AuthParams = common.InputParams{config.ProjectIdOldParam: &common.InputParam{Value: "test", HasParsed: true}}
	err = setProfile(ctx, region)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, config.ProjectIdOldParam, util.GetSupportUrl(util.AuthSupport))))

	ctx.Command.JsonInputInfo = &model.JsonInputInfo{Content: &model.Skeleton{Path: map[string]interface{}{config.ProjectIdOldParam: util.NullString}}}
	err = setProfile(ctx, region)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.ProjectIdOldParam)))
}

func TestGetIamHostByRegion(t *testing.T) {
	endpointList := &resource.EndpointList{Service: "test"}
	host := getIamHostByRegion("wrong-region", endpointList)
	assert.Len(t, host, 1)
	if len(host) == 1 {
		assert.Equal(t, defaultIamHost, host[0])
	}
	endpointList.GroupList = []resource.EndpointDefinition{
		{Region: "cn-test-1", Endpoints: []string{"cn.test1.xx"}, GroupId: "testGroupId1"},
		{Region: "cn-test-2", Endpoints: []string{"cn.test2.xx"}, GroupId: "testGroupId2"}}
	host = getIamHostByRegion("cn-test-1", endpointList)
	assert.Len(t, host, 1)
	if len(host) == 1 {
		assert.Equal(t, "cn.test1.xx", host[0])
	}
}

func TestBuildIamServiceHost(t *testing.T) {
	iamCmd := model.NewCommand()
	iamCmd.Service = model.IamServer
	iamCmd.Operation = getAccountTokenApi
	iamCmd.Request = model.CLIRequest{
		Scheme: model.HttpsScheme, XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8"}
	iamCmd.SetAutoComplete(util.InteractiveMode)
	util.Station = "g42"
	host := buildIamServiceHost(iamCmd, "wrong-region")
	assert.Len(t, host, 1)
	if len(host) == 1 {
		assert.Equal(t, defaultIamHost, host[0])
	}
	util.Station = "intl"
	host = buildIamServiceHost(iamCmd, "cn-north-7")
	assert.Len(t, host, 1)
	if len(host) == 1 {
		assert.Equal(t, defaultIamHost, host[0])
	}
	util.Station = "cn"
	host = buildIamServiceHost(iamCmd, "wrong-region")
	assert.Len(t, host, 1)
	if len(host) == 1 {
		assert.Equal(t, defaultIamHost, host[0])
	}
	iamCmd.Service = "testNotExistService"
	host = buildIamServiceHost(iamCmd, "wrong-region")
	assert.Len(t, host, 1)
	if len(host) == 1 {
		assert.Equal(t, defaultIamHost, host[0])
	}
}

func TestIsEcsAgencyMode(t *testing.T) {
	inputParams := common.InputParams{
		config.ReadTimeoutParam:    &common.InputParam{Value: "5", HasParsed: true},
		config.ConnectTimeoutParam: &common.InputParam{Value: "6", HasParsed: true}}
	isEAMode := isEcsAgencyMode(inputParams)
	assert.False(t, isEAMode)
	inputParams = common.InputParams{
		config.ModeParam: &common.InputParam{Value: string(common.EcsAgency), HasParsed: true}}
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
	err := buildProfileByEcsAgency(tempProfile, util.IntlDea)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString))))
}

func TestBuildTempProfileByParams(t *testing.T) {
	ctx := model.NewMiddleContext(&config.Conf{
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, nil)
	ctx.Command.Profile = &config.Profile{Region: "cn-north-7"}
	ctx.AuthParams = common.InputParams{config.AgName: &common.InputParam{Value: "test", HasParsed: true}}
	err := buildTempProfileByParams(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		config.AgDomainId+util.RefSeparator+config.AgDomainName+util.Comma+config.AgName)))
	ctx.AuthParams = common.InputParams{config.UserNameParam: &common.InputParam{Value: "test", HasParsed: true}}
	err = buildTempProfileByParams(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		config.UserNameParam+util.Comma+config.PasswordParam+util.Comma+config.DomainParam)))

	ctx.AuthParams = common.InputParams{config.AccessKeyParam: &common.InputParam{Value: "test", HasParsed: true}}
	err = buildTempProfileByParams(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		config.AccessKeyParam+util.Comma+config.SecretKeyParam)))

	ctx.AuthParams = common.InputParams{config.XAuthTokenParam: &common.InputParam{Value: "test", HasParsed: true}}
	err = buildTempProfileByParams(ctx)
	assert.Nil(t, err)
	ctx.AuthParams = common.InputParams{}
	err = buildTempProfileByParams(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))

	ctx.Options = common.InputParams{config.ModeParam: &common.InputParam{Value: string(common.EcsAgency), HasParsed: true}}
	err = buildTempProfileByParams(ctx)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR,
		util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString))))
}
