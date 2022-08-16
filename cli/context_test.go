// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"testing"
)

var (
	commonServiceCmd = append([]string{
		util.CliShortName,
		"HWCloudCliTest",
		"ImportApiIntoApiGroup/v1",
		"--project_id=06057688bxxxxxxxxxxfc01fb35c740d",
		"--access-key=TESTACCESSKEYIDNUM01",
		"--secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
		"--cli-region=br-iaas-odin1",
	}, paramsForTestBuildBody...)
)

func TestNewCLIContext(t *testing.T) {
	serviceCmd := append(commonServiceCmd, "--retry-count=a")
	context, _, err := getContextForTest(serviceCmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, config.RetryCount, fmt.Sprintf("Min.: %d; max.: %d", config.MinRetryCount, config.MaxRetryCount))))

	serviceCmd = append(commonServiceCmd, "--output-rows=")
	context, _, err = getContextForTest(serviceCmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.OutputRows)))

	serviceCmd = append(commonServiceCmd, "--output-rows= ")
	context, _, err = getContextForTest(serviceCmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, config.OutputRows)))

	serviceCmd = []string{"hcloud", "HWCloudCliTest", "ImportApiIntoApiGroup/v1", "--project-id=06057688bxxxxxxxxxxfc01fb35c740da", "--cli-region=br-iaas-odin1"}
	context, _, err = getContextForTest(serviceCmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName)))

	serviceCmd = append(commonServiceCmd, "--cli-retry-count=4")
	context, _, err = getContextForTest(serviceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, context.BodyParams, 26)
	assert.Equal(t, "rrr", context.BodyParams["paths.aaaPaths1.bbbPaths2.security.1.fffSecurity11.2"].Value)
	assert.Equal(t, "true", context.BodyParams["paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.ipv6_enable"].Value)
	assert.Equal(t, meta.UserParams{}, context.PathParams)
	assert.Equal(t, meta.UserParams{}, context.QueryParams)
	assert.Equal(t, meta.UserParams{}, context.HeaderParams)
	assert.Len(t, context.Options, 2)
	assert.Equal(t, "br-iaas-odin1", context.Options[config.RegionWithCli].Value)
	assert.Equal(t, "4", context.Options[config.RetryCountWithCli].Value)
	assert.Len(t, context.AuthParams, 3)
	assert.Equal(t, "TESTACCESSKEYIDNUM01", context.AuthParams[config.AccessKey].Value)
	assert.Equal(t, "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", context.AuthParams[config.SecretKey].Value)
	assert.Equal(t, "06057688bxxxxxxxxxxfc01fb35c740d", context.AuthParams[model.UserProjectId].Value)
	assert.True(t, config.AnyTargetParamExist([]string{config.AccessKey, config.SecretKey}, context.AuthParams))
}

func TestAccountAnonymousProfile(t *testing.T) {
	ctx, _, err := getContextForTest(commonServiceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.AuthParams, 3)
	assert.Equal(t, "TESTACCESSKEYIDNUM01", ctx.AuthParams[config.AccessKey].Value)
	assert.Equal(t, "06057688bxxxxxxxxxxfc01fb35c740d", ctx.AuthParams[model.UserProjectId].Value)
	assert.Equal(t, "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", ctx.AuthParams[config.SecretKey].Value)
	assert.True(t, config.AnyTargetParamExist([]string{"access-key", "secret-key"}, ctx.AuthParams))
}

func TestGetInputProjectId(t *testing.T) {
	context := model.InitializeNewCLIContext()
	context.Command = &model.Command{HasProjectIdParam: true}
	context.AuthParams = meta.UserParams{config.SystemProjectId: &meta.UserParamValue{Value: "xxx", HasParsed: true}}

	key, value, err := getInputProjectId(context)
	assert.Nil(t, err)
	assert.Equal(t, "xxx", value)
	assert.Equal(t, "project-id", key)

	context.AuthParams = meta.UserParams{config.DomainId: &meta.UserParamValue{Value: "xxx", HasParsed: true}}
	key, value, err = getInputProjectId(context)
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, value)
	assert.Equal(t, util.NullString, key)

	context.AuthParams = meta.UserParams{
		config.SystemProjectIdWithCli: &meta.UserParamValue{Value: "test01", HasParsed: true},
		config.SystemProjectId:        &meta.UserParamValue{Value: "test02", HasParsed: true}}
	key, value, err = getInputProjectId(context)
	assert.Nil(t, err)
	assert.Equal(t, "test01", value)
	assert.Equal(t, "cli-project-id", key)

	context.AuthParams = meta.UserParams{
		model.UserProjectId:           &meta.UserParamValue{Value: "test01", HasParsed: true},
		config.SystemProjectIdWithCli: &meta.UserParamValue{Value: "test02", HasParsed: true}}
	key, value, err = getInputProjectId(context)
	assert.Nil(t, err)
	assert.Equal(t, "test01", value)
	assert.Equal(t, "project_id", key)

	context.AuthParams = meta.UserParams{
		model.UserProjectId:           &meta.UserParamValue{Value: "test01", HasParsed: true},
		config.SystemProjectIdWithCli: &meta.UserParamValue{Value: "test02", HasParsed: true},
		config.SystemProjectId:        &meta.UserParamValue{Value: "test03", HasParsed: true}}
	key, value, err = getInputProjectId(context)
	assert.Nil(t, err)
	assert.Equal(t, "test01", value)
	assert.Equal(t, "project_id", key)

	context.Command.JsonInputInfo = &model.JsonInputInfo{Key: config.JsonInput, Value: "xx", Content: &model.JsonInputMap{Path: map[string]interface{}{config.SystemProjectId: "test04"}}}
	context.AuthParams = meta.UserParams{}
	key, value, err = getInputProjectId(context)
	assert.Nil(t, err)
	assert.Equal(t, "test04", value)
	assert.Equal(t, "project-id", key)

	context.Command.JsonInputInfo.Content.Path[model.UserProjectId] = "test05"
	key, value, err = getInputProjectId(context)
	assert.Nil(t, err)
	assert.Equal(t, "test05", value)
	assert.Equal(t, "project_id", key)
}

func TestGetJsonInputProjectId(t *testing.T) {
	context := model.InitializeNewCLIContext()
	key, value := getJsonInputProjectId(context)
	assert.Equal(t, util.NullString, key)
	assert.Equal(t, util.NullString, value)

	context.Command = &model.Command{
		JsonInputInfo: &model.JsonInputInfo{
			Key: config.JsonInput, Value: "xx", Content: &model.JsonInputMap{Path: map[string]interface{}{config.SystemProjectId: "test01"}}}}
	key, value = getJsonInputProjectId(context)
	assert.Equal(t, "project-id", key)
	assert.Equal(t, "test01", value)

	context.Command.JsonInputInfo.Content.Path[model.UserProjectId] = "test02"
	key, value = getJsonInputProjectId(context)
	assert.Equal(t, "project_id", key)
	assert.Equal(t, "test02", value)
}

func TestBuildAuthMode(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	ctx.Command.Service = model.ObsServer
	cliRequest := &meta.CLIRequest{}
	buildAuthMode(ctx, cliRequest)
	assert.Equal(t, meta.ObsAkSk, cliRequest.AuthMode)
	ctx.Command.Profile.AuthMode = meta.XAuthToken
	ctx.Command.Service = "iam"
	buildAuthMode(ctx, cliRequest)
	assert.Equal(t, meta.XAuthToken, cliRequest.AuthMode)

	ctx.Command.Service = "iotda"
	buildAuthMode(ctx, cliRequest)
	assert.Equal(t, meta.XAuthToken, cliRequest.AuthMode)

	ctx.Command.Profile.AuthMode = meta.AkSk
	buildAuthMode(ctx, cliRequest)
	assert.Equal(t, meta.DerivedAkSk, cliRequest.AuthMode)

	cliRequest.Host = "iotda.cn-north-7.myhuaweicloud.com"
	buildAuthMode(ctx, cliRequest)
	assert.Equal(t, meta.AkSk, cliRequest.AuthMode)
}

func TestAddDomainIdHeader(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn,
		ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{Region: "cn-north-7"})
	ctx.Command.Profile.DomainId = util.NullString
	ctx.DomainIdParam = &meta.UserParamValue{Value: "TESTxxxxxxxxxxxxxxxxxxxxxxDOMAINID", HasParsed: true}
	cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
	err := addDomainIdHeader(ctx, cliRequest)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, cliRequest.Headers, 0)

	cliRequest.XApiExplorerAuth = true
	err = addDomainIdHeader(ctx, cliRequest)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, cliRequest.Headers, 1)

	delete(cliRequest.Headers, xDomainId)
	ctx.DomainIdParam = &meta.UserParamValue{Value: util.NullString, HasParsed: true}
	err = addDomainIdHeader(ctx, cliRequest)
	assert.NotNil(t, err)
	assert.Len(t, cliRequest.Headers, 0)

	ctx.Command.Profile.DomainId = "TESTxxxxxxxxxxxxxxxxxxxxxxDOMAINID"
	err = addDomainIdHeader(ctx, cliRequest)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, cliRequest.Headers, 1)
}

func TestAddProjectIdHeader(t *testing.T) {
	ctx, _, err := getContextForTest(commonServiceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	config.IsGlobalService = true
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	cliRequest, _ := constructCLIRequest(ctx, regionValue)
	config.IsGlobalService = false
	ctx.Command.HasProjectIdParam = true
	err = ctx.Command.Profile.SetProjectId(config.SystemProjectId, "38xxxxxxxxxxxxxxxxxxxxxxxxxxxx28")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	cliRequest.XApiExplorerAuth = false
	addProjectIdHeader(ctx, &cliRequest, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, cliRequest.Headers, 0)

	cliRequest.XApiExplorerAuth = true
	addProjectIdHeader(ctx, &cliRequest, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, cliRequest.Headers, 1)
}

func TestParseCliInputParam(t *testing.T) {
	cmd := []string{"--profile=test", "--mode=token", "--X-Auth-Token=1"}
	command := &model.Command{Service: "configure", Operation: "set"}
	paramMap, err := parseInputParamToUserParams(command, cmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "1", paramMap[config.XAuthToken].Value)
	assert.Equal(t, "token", paramMap[config.Mode].Value)
	assert.Equal(t, "test", paramMap[config.ProfileField].Value)

	cmd = []string{"--cli-mode=token", "--cli-x-auth-token=1"}
	paramMap, err = parseInputParamToUserParams(command, cmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "1", paramMap[config.XAuthTokenWithCli].Value)
	assert.Equal(t, "token", paramMap[config.ModeWithCli].Value)
}

func TestGetParamKeyAndValue(t *testing.T) {
	paramKey, paramValue := getParamKeyAndValue("aa")
	assert.Equal(t, util.NullString, paramKey)
	assert.Equal(t, util.NullString, paramValue)
	paramKey, paramValue = getParamKeyAndValue("--aa")
	assert.Equal(t, util.NullString, paramKey)
	assert.Equal(t, util.NullString, paramValue)
	paramKey, paramValue = getParamKeyAndValue("--=")
	assert.Equal(t, util.NullString, paramKey)
	assert.Equal(t, util.NullString, paramValue)
	paramKey, paramValue = getParamKeyAndValue("--aa=")
	assert.Equal(t, "aa", paramKey)
	assert.Equal(t, util.NullString, paramValue)
	paramKey, paramValue = getParamKeyAndValue("--aa=aa")
	assert.Equal(t, "aa", paramKey)
	assert.Equal(t, "aa", paramValue)
}

func TestSetSupportAndPrivacyStatement(t *testing.T) {
	SetSupportAndPrivacyStatement(util.LangCn)
	assert.Equal(t, "/productdesc-hcli/hcli_01.html", supportHomeUrl)
	assert.Equal(t, "/usermanual-hcli/hcli_05_12.html", model.SupportJsonInputUrl)
	assert.Equal(t, "/usermanual-hcli/hcli_09.html", config.SupportAuthUrl)

	meta.Environment = meta.G42GammaEnvironment
	config.SupportBaseUrl = "intl/en-us"
	privacyStatementUrl = "intl/en-us"
	SetSupportAndPrivacyStatement(util.LangCn)
	assert.Equal(t, "intl/zh-cn/hcli_01.html", supportHomeUrl)
	assert.Equal(t, "intl/zh-cn/hcli_05_12.html", model.SupportJsonInputUrl)
	assert.Equal(t, "intl/zh-cn/hcli_09.html", config.SupportAuthUrl)
	assert.Equal(t, "intl/zh-cn", privacyStatementUrl)

	config.SupportBaseUrl = "intl/zh-cn"
	privacyStatementUrl = "intl/zh-cn"
	SetSupportAndPrivacyStatement(util.LangEn)
	assert.Equal(t, "intl/en-us/hcli_01.html", supportHomeUrl)
	assert.Equal(t, "intl/en-us/hcli_05_12.html", model.SupportJsonInputUrl)
	assert.Equal(t, "intl/en-us/hcli_09.html", config.SupportAuthUrl)
	assert.Equal(t, "intl/en-us", privacyStatementUrl)
	meta.Environment = meta.BetaEnvironment
}
