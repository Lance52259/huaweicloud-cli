// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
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
	expectParamMap := map[string]string{
		config.UserName:        "auth.identity.password.user.name",
		config.Password:        "auth.identity.password.user.password",
		config.Domain:          "auth.identity.password.user.domain.name",
		config.SystemProjectId: "auth.scope.project.id",
		config.Region:          "auth.scope.project.name",
	}
	targetParamMap := make(map[string]string)
	buildAccountTokenMap(targetParamMap)
	assert.Equal(t, expectParamMap, targetParamMap)
}

func TestBuildExchangeTokenMap(t *testing.T) {
	expectParamMap := map[string]string{
		config.XAuthToken:      "auth.identity.token.id",
		config.Region:          "auth.scope.project.name",
		config.SystemProjectId: "auth.scope.project.id",
	}
	targetParamMap := make(map[string]string)
	buildExchangeTokenMap(targetParamMap)
	assert.Equal(t, expectParamMap, targetParamMap)
}

func TestBuildAuthScopeParam(t *testing.T) {
	paramMap := make(map[string]string)
	buildExchangeTokenMap(paramMap)
	profile := &config.Profile{}
	params := meta.UserParams{}
	err := buildAuthScopeParam(params, true, paramMap, profile)
	assert.NotNil(t, err)
	assert.Len(t, params, 0)

	profile.ProjectId = "xxx"
	err = buildAuthScopeParam(params, true, paramMap, profile)
	assert.Nil(t, err)
	assert.Len(t, params, 1)
	assert.Equal(t, "xxx", params[paramMap[config.SystemProjectId]].Value)

	profile.ProjectId = util.NullString
	params = meta.UserParams{}
	err = buildAuthScopeParam(params, false, paramMap, profile)
	assert.NotNil(t, err)

	profile.Region = "xxx"
	params = meta.UserParams{}
	err = buildAuthScopeParam(params, false, paramMap, profile)
	assert.Nil(t, err)
	assert.Equal(t, "xxx", params[paramMap[config.Region]].Value)
}

func parseInputUserParamToMapForTest(input []string) meta.UserParams {
	authParam := meta.UserParams{}
	for _, v := range input {
		paramKey, paramValue := model.GetParamDetail(v)
		authParam[paramKey] = &meta.UserParamValue{Value: paramValue, HasParsed: true}
	}
	return authParam
}

func TestReplaceObtainTokenParam(t *testing.T) {
	anonymousProfile := &config.Profile{}
	config.IsGlobalService = true
	authParam := parseInputUserParamToMapForTest([]string{"--cli-username=xxx", "--cli-password=xxx", "--cli-domain=xxx"})
	paramSlice, err := replaceObtainTokenParam(authParam, false, anonymousProfile)
	assert.Nil(t, err)
	expect := meta.UserParams{"auth.identity.methods": &meta.UserParamValue{Value: "password", HasParsed: true},
		"auth.identity.password.user.name":        &meta.UserParamValue{Value: "xxx", HasParsed: true},
		"auth.identity.password.user.password":    &meta.UserParamValue{Value: "xxx", HasParsed: true},
		"auth.identity.password.user.domain.name": &meta.UserParamValue{Value: "xxx", HasParsed: true}}
	assert.Equal(t, expect, paramSlice)

	paramSlice, err = replaceObtainTokenParam(authParam, true, anonymousProfile)
	assert.Nil(t, err)
	assert.Equal(t, expect, paramSlice)

	config.IsGlobalService = false
	paramSlice, err = replaceObtainTokenParam(authParam, false, anonymousProfile)
	assert.NotNil(t, err)
	delete(expect, domainNameScope)
	assert.Equal(t, expect, paramSlice)

	anonymousProfile.Region = "xxx"
	paramSlice, err = replaceObtainTokenParam(authParam, false, anonymousProfile)
	assert.Nil(t, err)
	expect["auth.scope.project.name"] = &meta.UserParamValue{Value: "xxx", HasParsed: true}
	assert.Equal(t, expect, paramSlice)

	anonymousProfile.Region = util.NullString
	paramSlice, err = replaceObtainTokenParam(authParam, true, anonymousProfile)
	assert.NotNil(t, err)
	delete(expect, "auth.scope.project.name")
	assert.Equal(t, expect, paramSlice)

	anonymousProfile.ProjectId = "xxx"
	paramSlice, err = replaceObtainTokenParam(authParam, true, anonymousProfile)
	assert.Nil(t, err)
	expect["auth.scope.project.id"] = &meta.UserParamValue{Value: "xxx", HasParsed: true}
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
	paramSlice, err := replaceExchangeTokenParam(false, false, anonymousProfile)
	assert.NotNil(t, err)
	assert.Len(t, paramSlice, 1)
	err = anonymousProfile.SetEncryptToken(config.XAuthToken, []byte("abcd"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramSlice, err = replaceExchangeTokenParam(false, false, anonymousProfile)
	assert.Nil(t, err)
	assert.Len(t, paramSlice, 2)

	paramSlice, err = replaceExchangeTokenParam(true, false, anonymousProfile)
	assert.Nil(t, err)
	assert.Len(t, paramSlice, 2)

	config.IsGlobalService = false
	paramSlice, err = replaceExchangeTokenParam(true, false, anonymousProfile)
	assert.NotNil(t, err)
	assert.Len(t, paramSlice, 2)

	paramSlice, err = replaceExchangeTokenParam(false, false, anonymousProfile)
	assert.NotNil(t, err)
	assert.Len(t, paramSlice, 2)

	err = anonymousProfile.SetProjectId(model.UserProjectId, "projectIdxxxxxxxxxxxxxxxxxxxx001")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramSlice, err = replaceExchangeTokenParam(true, false, anonymousProfile)
	assert.Nil(t, err)
	assert.Len(t, paramSlice, 3)

	paramSlice, err = replaceExchangeTokenParam(false, false, anonymousProfile)
	assert.NotNil(t, err)
	assert.Len(t, paramSlice, 2)

	anonymousProfile.Region = "cn-north-7"
	paramSlice, err = replaceExchangeTokenParam(true, false, anonymousProfile)
	assert.Nil(t, err)
	assert.Len(t, paramSlice, 3)
}

func TestGetAccountAuthParam(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	input := []string{"--offset=1", "--cli-username=xxx", "--cli-password=xxx", "--cli-domain=xxx", "--cli-region=xxx"}
	authParams := parseInputUserParamToMapForTest(input)
	err := getAccountAuthParam(ctx, authParams, true)
	assert.NotNil(t, err)
	ctx.Command.Profile.ProjectId = "xxx"
	err = getAccountAuthParam(ctx, authParams, true)
	assert.Nil(t, err)
	ctx.Command.Profile.ProjectId = util.NullString
	err = getAccountAuthParam(ctx, authParams, false)
	assert.NotNil(t, err)
	ctx.Command.Profile.Region = "xxx"
	err = getAccountAuthParam(ctx, authParams, false)
	assert.Nil(t, err)
}

func prepareTokenProfileForTest(anonymousProfile *config.Profile) error {
	err := config.SetConfigKeyAndNonce(anonymousProfile)
	if err != nil {
		return err
	}
	return anonymousProfile.SetEncryptToken(config.XAuthToken, []byte("abcd"))
}

func TestBuildExchangeTokenCtx(t *testing.T) {
	regionParam1 := config.IsGlobalService
	anonymousProfile := config.Profile{
		AuthMode:  meta.XAuthToken,
		ProjectId: "projectIdxxxxxxxxxxxxxxxxxxxx001",
		Region:    "cn-north-7",
	}
	err := prepareTokenProfileForTest(&anonymousProfile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	config.IsGlobalService = false
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &anonymousProfile)
	err = buildExchangeTokenCtx(ctx, true, false)
	assert.Nil(t, err)
	config.IsGlobalService = regionParam1
}

func TestGetToken(t *testing.T) {
	_, err := getToken(nil)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "response is null.")))

	resp := &http.Response{StatusCode: 200, Header: http.Header{xSubjectToken: []string{util.NullString}}}
	_, err = getToken(resp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "there is no token in the response header.")))

	resp.Header[xSubjectToken][0] = "test"
	token, err := getToken(resp)
	assert.Nil(t, err)
	assert.Equal(t, "test", resp.Header[xSubjectToken][0])

	resp.StatusCode = 401
	token, err = getToken(resp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "API response status code is "+strconv.Itoa(resp.StatusCode))))
	assert.Equal(t, util.NullString, token)

	temp := "\"error_msg\": \"Orchestration error: Invalid query parameter: offset, number required\""
	resp.Body = ioutil.NopCloser(bytes.NewBuffer([]byte(temp)))
	token, err = getToken(resp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, temp)))
	assert.Equal(t, util.NullString, token)
}

func TestProcessAccountAuth(t *testing.T) {
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	context := model.InitializeNewCLIContext()
	_, err := processAccountAuth(context, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "failed to obtain API details"))))

	context.Command = &model.Command{Service: "HWCloudCliTest", Operation: "AddResource"}
	context.InputParams = meta.UserParams{"offset": &meta.UserParamValue{Value: "1", HasParsed: true},
		config.UserNameWithCli: &meta.UserParamValue{Value: "xxx", HasParsed: true},
		config.PasswordWithCli: &meta.UserParamValue{Value: "xxx", HasParsed: true},
		config.DomainWithCli:   &meta.UserParamValue{Value: "xxx", HasParsed: true},
		config.RegionWithCli:   &meta.UserParamValue{Value: "xxx", HasParsed: true}}
	context.Command.Definition = &meta.ApiDefinition{}
	result, err := processAccountAuth(context, regionValue)
	assert.NotNil(t, err)
	assert.Equal(t, util.NullString, result)
}

func TestExchangeCurrentToken(t *testing.T) {
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	regionParam1 := config.IsGlobalService
	anonymousProfile := config.Profile{AuthMode: meta.XAuthToken}
	err := prepareTokenProfileForTest(&anonymousProfile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	config.IsGlobalService = false
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &anonymousProfile)
	ctx.Command.HasProjectIdParam = true
	err = exchangeCurrentToken(ctx, false, ctx.Command.Profile, regionValue)
	assert.NotNil(t, err)
	encryptToken1, err := anonymousProfile.GetEncryptToken()
	assert.Nil(t, err)
	assert.Equal(t, "abcd", string(encryptToken1))
	config.IsGlobalService = regionParam1
}

func TestCreateAndSetProfileByAKSK(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	ctx.Command.HasProjectIdParam = true
	ctx.Options = meta.UserParams{config.ProfileFieldWithCli: &meta.UserParamValue{Value: "test", HasParsed: true}}
	ctx.AuthParams = meta.UserParams{
		config.AccessKeyWithCli: &meta.UserParamValue{Value: "TESTACCESSKEYIDNUM01", HasParsed: true},
		config.SecretKeyWithCli: &meta.UserParamValue{Value: "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", HasParsed: true},
	}
	err := createAndSetProfileByAKSK(ctx)
	assert.Nil(t, err)
	assert.Equal(t, meta.AkSk, ctx.Command.Profile.AuthMode)

	expectProfile := &config.Profile{
		AuthMode:        meta.AkSk,
		AccessKeyId:     "x",
		SecretAccessKey: "xxx",
	}

	ctx.Options = meta.UserParams{}
	ctx.Command.Profile = &config.Profile{}
	err = createAndSetProfileByAKSK(ctx)
	assert.Nil(t, err)
	assert.Equal(t, expectProfile.AuthMode, ctx.Command.Profile.AuthMode)
}

func TestCreateAndSetProfileByAccount(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{Region: "x", ProjectId: "xxx"})
	ctx.Command.Service = "HWCloudCliTest"
	ctx.InputParams = meta.UserParams{
		"cli-username": &meta.UserParamValue{Value: "xxx", HasParsed: true},
		"cli-domain":   &meta.UserParamValue{Value: "xxx", HasParsed: true},
		"project_id":   &meta.UserParamValue{Value: "xxx", HasParsed: true},
		"cli-region":   &meta.UserParamValue{Value: "xxx", HasParsed: true}}
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	err := createAndSetProfileByAccount(ctx, regionValue)
	assert.NotNil(t, err)
	ctx.InputParams["cli-password"] = &meta.UserParamValue{Value: util.NullString, HasParsed: true}
	err = createAndSetProfileByAccount(ctx, regionValue)
	assert.NotNil(t, err)
}

func TestCreateAndSetProfileByToken(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{Region: "cn-north-7", ProjectId: "123456"})
	ctx.Command.HasProjectIdParam = true
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	ctx.Options = meta.UserParams{config.Mode: &meta.UserParamValue{Value: string(meta.AkSk), HasParsed: true}}
	err := createAndSetProfileByToken(ctx, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_MODE_CANNOT_DIFFERENT_WITH_OTHERS_ERROR, string(meta.XAuthToken), config.Mode, string(meta.XAuthToken))))
	delete(ctx.Options, config.Mode)

	ctx.AuthParams = meta.UserParams{config.XAuthToken: &meta.UserParamValue{Value: "token1", HasParsed: true}}
	assert.Nil(t, createAndSetProfileByToken(ctx, regionValue))
	assert.True(t, len(ctx.Command.Profile.XAuthToken) > 0)
	assert.Equal(t, "cn-north-7", ctx.Command.Profile.Region)
	assert.Equal(t, "123456", ctx.Command.Profile.ProjectId)

	ctx.Command.Profile = &config.Profile{}
	ctx.Command.HasProjectIdParam = false
	ctx.AuthParams = meta.UserParams{config.XAuthTokenWithCli: &meta.UserParamValue{Value: "token2", HasParsed: true}}
	assert.Nil(t, createAndSetProfileByToken(ctx, regionValue))
	assert.True(t, len(ctx.Command.Profile.XAuthToken) > 0)
	assert.Equal(t, meta.XAuthToken, ctx.Command.Profile.AuthMode)

	ctx.Options = meta.UserParams{
		config.ProfileFieldWithCli: &meta.UserParamValue{Value: config.DefaultProfile, HasParsed: true},
		config.ProfileField:        &meta.UserParamValue{Value: "aoding", HasParsed: true},
	}
	assert.Nil(t, createAndSetProfileByToken(ctx, regionValue))
	assert.True(t, len(ctx.Command.Profile.XAuthToken) > 0)
	assert.Equal(t, meta.XAuthToken, ctx.Command.Profile.AuthMode)
}

func TestBuildTempInputTokenProfile(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.AuthParams = meta.UserParams{config.XAuthToken: &meta.UserParamValue{Value: "token", HasParsed: true}}
	ctx.Command.HasProjectIdParam = true
	profile := &config.Profile{}
	err := buildTempInputTokenProfile(ctx, profile)
	assert.Nil(t, err)
	assert.True(t, len(profile.XAuthToken) > 0)
	assert.Equal(t, meta.XAuthToken, profile.AuthMode)

	ctx.AuthParams = meta.UserParams{
		config.XAuthToken:        &meta.UserParamValue{Value: util.NullString, HasParsed: true},
		config.XAuthTokenWithCli: &meta.UserParamValue{Value: "token", HasParsed: true},
	}
	err = buildTempInputTokenProfile(ctx, profile)
	assert.Nil(t, err)
	assert.True(t, len(profile.XAuthToken) > 0)
	assert.Equal(t, meta.XAuthToken, profile.AuthMode)

	ctx.AuthParams = meta.UserParams{config.XAuthToken: &meta.UserParamValue{Value: "token", HasParsed: true}}
	ctx.Options = meta.UserParams{config.ProfileField: &meta.UserParamValue{Value: "ss", HasParsed: true}}
	err = buildTempInputTokenProfile(ctx, profile)
	assert.Nil(t, err)
	assert.True(t, len(profile.XAuthToken) > 0)
	assert.Equal(t, meta.XAuthToken, profile.AuthMode)
}

func TestBuildTempAKSKProfile(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.AuthParams = meta.UserParams{
		config.SecurityTokenWithCli: &meta.UserParamValue{Value: "Eugxxos", HasParsed: true},
	}
	ctx.Command.HasProjectIdParam = true
	profile := &config.Profile{}
	err := buildTempAKSKProfile(ctx, profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, config.AccessKeyWithCli+util.Comma+config.SecretKeyWithCli+util.Comma+config.SecurityTokenWithCli)))

	ctx.AuthParams[config.AccessKeyWithCli] = &meta.UserParamValue{Value: "ggpj", HasParsed: true}
	ctx.AuthParams[config.SecretKeyWithCli] = &meta.UserParamValue{Value: "ggpj", HasParsed: true}
	err = buildTempAKSKProfile(ctx, profile)
	assert.Nil(t, err)
	assert.Equal(t, meta.AkSk, profile.AuthMode)
	assert.True(t, len(profile.AccessKeyId) > 0)
	assert.True(t, len(profile.SecretAccessKey) > 0)
	assert.True(t, len(profile.SecurityToken) > 0)
}

func TestGetIamToken(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn},
		&config.Profile{ProfileName: "test", Region: "cn-north-7", ProjectId: "rrr"})
	ctx.AuthParams = meta.UserParams{
		config.UserName: &meta.UserParamValue{Value: "xxx", HasParsed: true},
		config.Password: &meta.UserParamValue{Value: "yyy", HasParsed: true},
		config.Domain:   &meta.UserParamValue{Value: "zzz", HasParsed: true},
	}
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	err := getIamToken(ctx, ctx.Command.Profile, regionValue)
	assert.NotNil(t, err)
}

func TestBuildIamApiCommand(t *testing.T) {
	iamCommand := &model.Command{Service: model.IamServer, Operation: getAccountTokenApi, IsAutoComplete: util.InteractiveMode,
		Definition: &meta.ApiDefinition{Request: meta.CLIRequest{
			Scheme: model.TagHttps, Host: "xxx.xxxxx.com", XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8",
		}}}
	err := buildIamApiCommand(iamCommand, getAccountTokenApi)
	assert.Nil(t, err)
	assert.Equal(t, "/v3/auth/tokens", iamCommand.Definition.Request.Path)
	assert.Equal(t, util.PostMethod, iamCommand.Definition.Request.Method)
	iamCommand.Operation = getDomainIdApi
	err = buildIamApiCommand(iamCommand, getDomainIdApi)
	assert.Nil(t, err)
	assert.Equal(t, "/v3/auth/domains", iamCommand.Definition.Request.Path)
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
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{Region: "cn-north-7"})
	completeIamCommand(ctx.Command, getAccountTokenApi)
	ctx.Command.Definition.Request.Host = "xxx.xxxxx.com"
	err := buildIamCommand(ctx, getAccountTokenApi)
	assert.Nil(t, err)
	assert.Equal(t, "/v3/auth/tokens", ctx.Command.Definition.Request.Path)
	assert.Equal(t, util.PostMethod, ctx.Command.Definition.Request.Method)
	assert.Equal(t, defaultIamHost, ctx.Command.Definition.Request.Host)
	ctx.Command.Operation = getDomainIdApi
	err = buildIamCommand(ctx, getDomainIdApi)
	assert.Nil(t, err)
	assert.Equal(t, "/v3/auth/domains", ctx.Command.Definition.Request.Path)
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
	authParams := meta.UserParams{"cli-username": &meta.UserParamValue{Value: util.NullString, HasParsed: true}}
	err := allParamForAccountExist(authParams)
	assert.NotNil(t, err)
	authParams["cli-password"] = &meta.UserParamValue{Value: util.NullString, HasParsed: true}
	authParams["cli-domain"] = &meta.UserParamValue{Value: util.NullString, HasParsed: true}
	err = allParamForAccountExist(authParams)
	assert.Nil(t, err)
}

func TestSetProfileFromConfig(t *testing.T) {
	configuration, err := config.CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	inputParams := meta.UserParams{
		config.ProfileFieldWithCli:   &meta.UserParamValue{Value: "testTime01", HasParsed: true},
		config.AccessKeyWithCli:      &meta.UserParamValue{Value: "TESTACCESSKEY", HasParsed: true},
		config.SecretKeyWithCli:      &meta.UserParamValue{Value: "TESTSECRETKEY", HasParsed: true},
		config.ReadTimeoutWithCli:    &meta.UserParamValue{Value: "5", HasParsed: true},
		config.ConnectTimeoutWithCli: &meta.UserParamValue{Value: "6", HasParsed: true}}
	err = config.ModifyAndSaveConfiguration(configuration, "testTime01", inputParams)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	inputParams[config.ProfileFieldWithCli].Value = "testTime02"
	inputParams[config.ReadTimeoutWithCli].Value = "7"
	inputParams[config.ConnectTimeoutWithCli].Value = "8"
	err = config.ModifyConfiguration(configuration, "testTime02", inputParams)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: configuration, Offline: util.FalseStr, Language: util.LangCn},
		&config.Profile{Region: "cn-north-7", ProjectId: "xxx"})
	ctx.Options[config.ProfileFieldWithCli] = &meta.UserParamValue{Value: "testTime01", HasParsed: true}
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	err = setProfileFromConfig(ctx, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "xxx", ctx.Command.Profile.ProjectId)
	assert.Equal(t, "testTime01", ctx.Command.Profile.ProfileName)

	inputParams = meta.UserParams{config.ProfileFieldWithCli: &meta.UserParamValue{Value: "testTime01", HasParsed: true}}
	config.Delete(ctx.Command.Conf, inputParams)
	inputParams[config.ProfileFieldWithCli].Value = "testTime02"
	config.Delete(ctx.Command.Conf, inputParams)
}

func prepareContextForAgencyProfileTest() *model.Context {
	cliContext := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn, Configuration: &config.Configuration{}},
		&config.Profile{})
	cliContext.Command.HasProjectIdParam = true
	cliContext.Options = meta.UserParams{config.ProfileFieldWithCli: &meta.UserParamValue{Value: "test", HasParsed: true}}
	cliContext.AuthParams = meta.UserParams{
		config.AgencyDomainName: &meta.UserParamValue{Value: "test", HasParsed: true},
		config.AgencyName:       &meta.UserParamValue{Value: "test", HasParsed: true},
	}
	return cliContext
}

func TestSetProfile(t *testing.T) {
	context := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn,
		ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}, nil)
	context.Command.HasProjectIdParam = true
	context.AuthParams = meta.UserParams{config.AccessKey: &meta.UserParamValue{Value: "test", HasParsed: true}}
	region := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	err := setProfile(context, region)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, config.AccessKey+util.Comma+config.SecretKeyWithCli)))

	context.AuthParams[config.SecretKey] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err = setProfile(context, region)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	context.AuthParams = meta.UserParams{config.UserName: &meta.UserParamValue{Value: "test", HasParsed: true},
		config.Password: &meta.UserParamValue{Value: "test", HasParsed: true},
		config.Domain:   &meta.UserParamValue{Value: "test", HasParsed: true}}
	err = setProfile(context, region)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "认证失败")
	}

	context.AuthParams = meta.UserParams{config.XAuthToken: &meta.UserParamValue{Value: "test", HasParsed: true},
		config.DomainId: &meta.UserParamValue{Value: "domainIdxxxxxxxxxxxxxxxxxxxxx001", HasParsed: true}}
	context.Command.HasDomainIdParam = true
	err = setProfile(context, region)
	assert.Nil(t, err)

	context.AuthParams[config.DomainId].Value = "test"
	err = setProfile(context, region)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, config.DomainId, config.SupportAuthUrl)))

	context.AuthParams = meta.UserParams{config.SystemProjectId: &meta.UserParamValue{Value: "test", HasParsed: true}}
	err = setProfile(context, region)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, config.SystemProjectId, config.SupportAuthUrl)))

	context.Command.JsonInputInfo = &model.JsonInputInfo{Content: &model.JsonInputMap{Path: map[string]interface{}{config.SystemProjectId: util.NullString}}}
	err = setProfile(context, region)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.SystemProjectId)))
}

func TestGetIamHostByRegion(t *testing.T) {
	endpointList := &meta.EndpointList{Service: "test"}
	host := getIamHostByRegion("wrong-region", endpointList)
	assert.Equal(t, defaultIamHost, host)
	endpointList.GroupList = []meta.EndpointDefinition{
		{Region: "cn-test-1", Endpoint: "xx.xxxxx.com", GroupId: "111xxxxxx111"},
		{Region: "cn-xxxx-2", Endpoint: "whatever.xxxxx.com", GroupId: "222xxxxxx222"}}
	host = getIamHostByRegion("cn-test-1", endpointList)
	assert.Equal(t, "xx.xxxxx.com", host)
}

func TestBuildIamServiceHost(t *testing.T) {
	iamCommand := &model.Command{Service: model.IamServer, Operation: getAccountTokenApi, IsAutoComplete: util.InteractiveMode,
		Definition: &meta.ApiDefinition{Request: meta.CLIRequest{
			Scheme: model.TagHttps, XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8",
		}}}
	meta.Environment = meta.G42GammaEnvironment
	host := buildIamServiceHost(iamCommand, "wrong-region")
	assert.Equal(t, defaultIamHost, host)
	meta.Environment = meta.InternationalEnvironment
	host = buildIamServiceHost(iamCommand, "cn-north-7")
	assert.Equal(t, defaultIamHost, host)
	meta.Environment = meta.BetaEnvironment
	host = buildIamServiceHost(iamCommand, "wrong-region")
	assert.Equal(t, defaultIamHost, host)
	iamCommand.Service = "test"
	host = buildIamServiceHost(iamCommand, "wrong-region")
	assert.Equal(t, defaultIamHost, host)
}
