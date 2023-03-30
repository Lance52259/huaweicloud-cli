// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
	"testing"
)

var (
	commonServiceCmd = append([]string{
		util.CliShortName,
		"HWCloudCliTest",
		"ImportApiIntoApiGroup/v1",
		util.ParamPrefix + model.UserProjectId + util.EqualSign + "testProjectIdValueOfNormalLength",
		util.ParamPrefix + config.AccessKey + util.EqualSign + "TESTACCESSKEYIDVALUE",
		util.ParamPrefix + config.SecretKey + util.EqualSign + "testSecretAccessKeyIdValueOfNormalLength",
		util.ParamPrefix + config.RegionWithCli + util.EqualSign + "br-iaas-odin1",
	}, paramsForTestBuildBody...)
)

func TestNewCLIContext(t *testing.T) {
	serviceCmd := append(commonServiceCmd, "--retry-count=a")
	ctx, _, err := getContextForTest(serviceCmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, config.RetryCount, "Min.: 0; max.: 5")))

	serviceCmd = append(commonServiceCmd, "--output-rows=")
	ctx, _, err = getContextForTest(serviceCmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.OutputRows)))

	serviceCmd = append(commonServiceCmd, "--output-rows= ")
	ctx, _, err = getContextForTest(serviceCmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, config.OutputRows)))

	serviceCmd = []string{"hcloud", "HWCloudCliTest", "ImportApiIntoApiGroup/v1", "--project-id=testProjectIdValueOfNormalLength", "--cli-region=br-iaas-odin1"}
	ctx, _, err = getContextForTest(serviceCmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName)))

	serviceCmd = append(commonServiceCmd, "--cli-retry-count=4")
	ctx, _, err = getContextForTest(serviceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.BodyParams, 32)
	assert.Equal(t, "rrr", ctx.BodyParams["paths.aaaPaths1.bbbPaths2.security.2.fffSecurity11.2"].Value)
	assert.Equal(t, "true", ctx.BodyParams["paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.ipv6_enable"].Value)
	assert.Equal(t, meta.InputParams{}, ctx.PathParams)
	assert.Equal(t, meta.InputParams{}, ctx.QueryParams)
	assert.Equal(t, meta.InputParams{}, ctx.HeaderParams)
	assert.Len(t, ctx.Options, 2)
	assert.Equal(t, "br-iaas-odin1", ctx.Options[config.RegionWithCli].Value)
	assert.Equal(t, "4", ctx.Options[config.RetryCountWithCli].Value)
	assert.Len(t, ctx.AuthParams, 3)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", ctx.AuthParams[config.AccessKey].Value)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", ctx.AuthParams[config.SecretKey].Value)
	assert.Equal(t, "testProjectIdValueOfNormalLength", ctx.AuthParams[model.UserProjectId].Value)
	assert.True(t, config.AnyTargetParamExist([]string{config.AccessKey, config.SecretKey}, ctx.AuthParams))
}

func TestAccountAnonymousProfile(t *testing.T) {
	ctx, _, err := getContextForTest(commonServiceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.AuthParams, 3)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", ctx.AuthParams[config.AccessKey].Value)
	assert.Equal(t, "testProjectIdValueOfNormalLength", ctx.AuthParams[model.UserProjectId].Value)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", ctx.AuthParams[config.SecretKey].Value)
	assert.True(t, config.AnyTargetParamExist([]string{config.AccessKey, config.SecretKey}, ctx.AuthParams))
}

func TestGetInputProjectId(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command = &model.Command{HasProjectIdParam: true}
	ctx.AuthParams = meta.InputParams{config.SystemProjectId: &meta.InputParam{Value: "testProjectId", HasParsed: true}}

	projectKey, projectValue, err := getInputProjectId(ctx)
	assert.Nil(t, err)
	assert.Equal(t, "testProjectId", projectValue)
	assert.Equal(t, "project-id", projectKey)

	ctx.AuthParams = meta.InputParams{config.DomainId: &meta.InputParam{Value: "testDomainId", HasParsed: true}}
	projectKey, projectValue, err = getInputProjectId(ctx)
	assert.Nil(t, err)
	assert.Empty(t, projectValue)
	assert.Empty(t, projectKey)

	ctx.AuthParams = meta.InputParams{
		config.SystemProjectIdWithCli: &meta.InputParam{Value: "test01", HasParsed: true},
		config.SystemProjectId:        &meta.InputParam{Value: "test02", HasParsed: true}}
	projectKey, projectValue, err = getInputProjectId(ctx)
	assert.Nil(t, err)
	assert.Equal(t, "test01", projectValue)
	assert.Equal(t, "cli-project-id", projectKey)

	ctx.AuthParams = meta.InputParams{
		model.UserProjectId:           &meta.InputParam{Value: "test01", HasParsed: true},
		config.SystemProjectIdWithCli: &meta.InputParam{Value: "test02", HasParsed: true}}
	projectKey, projectValue, err = getInputProjectId(ctx)
	assert.Nil(t, err)
	assert.Equal(t, "test01", projectValue)
	assert.Equal(t, "project_id", projectKey)

	ctx.AuthParams = meta.InputParams{
		model.UserProjectId:           &meta.InputParam{Value: "test01", HasParsed: true},
		config.SystemProjectIdWithCli: &meta.InputParam{Value: "test02", HasParsed: true},
		config.SystemProjectId:        &meta.InputParam{Value: "test03", HasParsed: true}}
	projectKey, projectValue, err = getInputProjectId(ctx)
	assert.Nil(t, err)
	assert.Equal(t, "test01", projectValue)
	assert.Equal(t, "project_id", projectKey)

	ctx.Command.JsonInputInfo = &model.JsonInputInfo{JsonKey: config.JsonInput, JsonValue: "xx", JsonContent: &model.JsonInputMap{Path: map[string]interface{}{config.SystemProjectId: "test04"}}}
	ctx.AuthParams = meta.InputParams{}
	projectKey, projectValue, err = getInputProjectId(ctx)
	assert.Nil(t, err)
	assert.Equal(t, "test04", projectValue)
	assert.Equal(t, "project-id", projectKey)

	ctx.Command.JsonInputInfo.JsonContent.Path[model.UserProjectId] = "test05"
	projectKey, projectValue, err = getInputProjectId(ctx)
	assert.Nil(t, err)
	assert.Equal(t, "test05", projectValue)
	assert.Equal(t, "project_id", projectKey)
}

func TestGetJsonInputProjectId(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	projectKey, projectValue := getJsonInputProjectId(ctx)
	assert.Empty(t, projectKey)
	assert.Empty(t, projectValue)

	ctx.Command = &model.Command{
		JsonInputInfo: &model.JsonInputInfo{
			JsonKey: config.JsonInput, JsonValue: "xx", JsonContent: &model.JsonInputMap{Path: map[string]interface{}{config.SystemProjectId: "test01"}}}}
	projectKey, projectValue = getJsonInputProjectId(ctx)
	assert.Equal(t, "project-id", projectKey)
	assert.Equal(t, "test01", projectValue)

	ctx.Command.JsonInputInfo.JsonContent.Path[model.UserProjectId] = "test02"
	projectKey, projectValue = getJsonInputProjectId(ctx)
	assert.Equal(t, "project_id", projectKey)
	assert.Equal(t, "test02", projectValue)
}

func TestBuildAuthMode(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{})
	cliRequest := &meta.CLIRequest{}
	ctx.Command.Profile.AuthMode = meta.XAuthToken
	ctx.Command.Service = model.IamServer
	cliRequest.HostList = []string{"test"}
	buildAuthMode(ctx, cliRequest)
	assert.Len(t, cliRequest.AuthMode, 1)
	if len(cliRequest.AuthMode) == 1 {
		assert.Equal(t, meta.XAuthToken, cliRequest.AuthMode[0])
	}

	ctx.Command.Service = "iotda"
	buildAuthMode(ctx, cliRequest)
	assert.Len(t, cliRequest.AuthMode, 1)
	if len(cliRequest.AuthMode) == 1 {
		assert.Equal(t, meta.XAuthToken, cliRequest.AuthMode[0])
	}

	ctx.Command.Profile.AuthMode = meta.AkSk
	buildAuthMode(ctx, cliRequest)
	assert.Len(t, cliRequest.AuthMode, 1)
	if len(cliRequest.AuthMode) == 1 {
		assert.Equal(t, meta.DerivedAkSk, cliRequest.AuthMode[0])
	}

	cliRequest.HostList = []string{"iotda.cn-north-7.myhuaweicloud" + util.DotCom}
	buildAuthMode(ctx, cliRequest)
	assert.Len(t, cliRequest.AuthMode, 1)
	if len(cliRequest.AuthMode) == 1 {
		assert.Equal(t, meta.AkSk, cliRequest.AuthMode[0])
	}
	cliRequest.HostList = append(cliRequest.HostList, "test")
	buildAuthMode(ctx, cliRequest)
	assert.Len(t, cliRequest.AuthMode, 2)
	assert.Equal(t, meta.AkSk, cliRequest.AuthMode[0])
	assert.Equal(t, meta.DerivedAkSk, cliRequest.AuthMode[1])
}

func TestAddDomainIdHeader(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn},
		ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{Region: "cn-north-7"})
	ctx.Command.Profile.DomainId = util.NullString
	ctx.DomainIdParam = &meta.InputParam{Value: "testDomainIdValueForNormalLength", HasParsed: true}
	cliRequest := &meta.CLIRequest{Headers: meta.InputParams{}, Cookie: meta.InputParams{}}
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
	ctx.DomainIdParam = &meta.InputParam{Value: util.NullString, HasParsed: true}
	err = addDomainIdHeader(ctx, cliRequest)
	assert.NotNil(t, err)
	assert.Len(t, cliRequest.Headers, 0)

	ctx.Command.Profile.DomainId = "testDomainIdValueForNormalLength"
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
	regionValue := &meta.InputParam{Value: "cn-north-7", HasParsed: true}
	cliRequest, _ := constructCLIRequest(ctx, regionValue)
	config.IsGlobalService = false
	ctx.Command.HasProjectIdParam = true
	err = ctx.Command.Profile.SetProjectId(config.SystemProjectId, "testProjectIdValueOfNormalLength")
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
	cmd := []string{util.ParamPrefix + config.ProfileField + util.EqualSign + "test", util.ParamPrefix + config.Mode + util.EqualSign + "token", util.ParamPrefix + config.XAuthToken + util.EqualSign + "testToken1"}
	command := &model.Command{Service: "configure", Operation: "set"}
	paramMap, err := buildInputParams(command, cmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testToken1", paramMap[config.XAuthToken].Value)
	assert.Equal(t, "token", paramMap[config.Mode].Value)
	assert.Equal(t, "test", paramMap[config.ProfileField].Value)

	cmd = []string{util.ParamPrefix + config.ModeWithCli + util.EqualSign + "token", util.ParamPrefix + config.XAuthTokenWithCli + util.EqualSign + "testToken2"}
	paramMap, err = buildInputParams(command, cmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testToken2", paramMap[config.XAuthTokenWithCli].Value)
	assert.Equal(t, "token", paramMap[config.ModeWithCli].Value)
}

func TestGetParamKeyAndValue(t *testing.T) {
	paramKey, paramValue := getParamKeyAndValue("aa")
	assert.Empty(t, paramKey)
	assert.Empty(t, paramValue)
	paramKey, paramValue = getParamKeyAndValue("--aa")
	assert.Empty(t, paramKey)
	assert.Empty(t, paramValue)
	paramKey, paramValue = getParamKeyAndValue("--=")
	assert.Empty(t, paramKey)
	assert.Empty(t, paramValue)
	paramKey, paramValue = getParamKeyAndValue("--aa=")
	assert.Equal(t, "aa", paramKey)
	assert.Empty(t, paramValue)
	paramKey, paramValue = getParamKeyAndValue("--aa=aa")
	assert.Equal(t, "aa", paramKey)
	assert.Equal(t, "aa", paramValue)
}

func TestSetSupportAndPrivacyStatement(t *testing.T) {
	SetSupportAndPrivacyStatement(util.LangCn)
	util.SupportBaseUrl = "intl/en-us"
	util.PrivacyStatementUrl = "intl/en-us"
	assert.Equal(t, "intl/en-us", util.SupportBaseUrl)
	assert.Equal(t, "intl/en-us", util.PrivacyStatementUrl)

	util.Station = "g42"
	SetSupportAndPrivacyStatement(util.LangCn)
	assert.Equal(t, "intl/zh-cn", util.SupportBaseUrl)
	assert.Equal(t, "intl/zh-cn", util.PrivacyStatementUrl)

	util.SupportBaseUrl = "intl/zh-cn"
	util.PrivacyStatementUrl = "intl/zh-cn"
	SetSupportAndPrivacyStatement(util.LangEn)
	assert.Equal(t, "intl/en-us", util.SupportBaseUrl)
	assert.Equal(t, "intl/en-us", util.PrivacyStatementUrl)
	util.Station = "cn"
}

func TestSetDependencyRequestUrl(t *testing.T) {
	util.Environment = "prod"
	apiExplorerDomainBak := apiExplorerDomain
	depositoryUrlBak := system.DepositoryUrl
	apiExplorerDomain = "http://test.huawei.com"
	err := SetDependencyRequestUrl()
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_HOST_ERROR, apiExplorerDomain)))
	apiExplorerDomain = "https://test.com"
	err = SetDependencyRequestUrl()
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_HOST_ERROR, apiExplorerDomain)))
	apiExplorerDomain = "https://test.huaweicloud.com"
	system.DepositoryUrl = "http://test.huawei.com"
	err = SetDependencyRequestUrl()
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_HOST_ERROR, system.DepositoryUrl)))
	system.DepositoryUrl = "https://test.com"
	err = SetDependencyRequestUrl()
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_HOST_ERROR, system.DepositoryUrl)))
	system.DepositoryUrl = "https://test.huawei.com"
	err = SetDependencyRequestUrl()
	assert.Nil(t, err)
	assert.Equal(t, "https://test.huaweicloud.com/v4/products?online_cli=true", servicesUrl)
	assert.Equal(t, "https://test.huaweicloud.com/v2/versions", versionListUrl)
	assert.Equal(t, "https://test.huaweicloud.com/v3/apis", apiListUrl)
	assert.Equal(t, "https://test.huaweicloud.com/v2/groups", endPointsUrl)
	assert.Equal(t, "https://test.huaweicloud.com/v4/apis/detail", apiUrl)
	assert.Equal(t, "https://test.huawei.com/cli/", system.CliToolUrl)
	assert.Equal(t, "https://test.huawei.com/openapi-metadata/", system.OriginRepoUrl)
	util.Environment = "beta"
	apiExplorerDomain = apiExplorerDomainBak
	system.DepositoryUrl = depositoryUrlBak
	err = SetDependencyRequestUrl()
	assert.Nil(t, err)
}

func TestIsAllowReqUrl(t *testing.T) {
	util.Station = "g42"
	reqUrl := "http://huawei.com"
	assert.True(t, isAllowReqUrl(reqUrl))
	util.Station = "cn"
	assert.False(t, isAllowReqUrl(reqUrl))
	reqUrl = "https://test.com"
	assert.False(t, isAllowReqUrl(reqUrl))
	reqUrl = "https://huaweicloud.com"
	assert.True(t, isAllowReqUrl(reqUrl))
	reqUrl = "https://huawei.com"
	assert.True(t, isAllowReqUrl(reqUrl))
}
