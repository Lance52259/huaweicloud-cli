// Copyright (c) Huawei Technologies Co., Ltd. 2020-2026. All rights reserved.
package cli

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"testing"
)

var (
	commonServiceCmd = append([]string{
		util.CliShortName,
		"HWCloudCliTest",
		"ImportApiIntoApiGroup/v1",
		util.ParamPrefix + model.ApiParamProjectId + util.EqualSign + "testProjectIdValueOfNormalLength",
		util.ParamPrefix + config.AccessKeyOldParam + util.EqualSign + "TESTACCESSKEYIDVALUE",
		util.ParamPrefix + config.SecretKeyOldParam + util.EqualSign + "testSecretAccessKeyIdValueOfNormalLength",
		util.ParamPrefix + config.RegionParam + util.EqualSign + "br-iaas-odin1",
	}, paramsForTestBuildBody...)
)

func TestNewContext(t *testing.T) {
	serviceCmd := append(commonServiceCmd, "--retry-count=a")
	ctx, _, err := getContextForTest(serviceCmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR,
		config.RetryCountOldParam, "Min.: 0; max.: 5")))

	serviceCmd = append(commonServiceCmd, "--output-rows=")
	ctx, _, err = getContextForTest(serviceCmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.OutputRowsOldParam)))

	serviceCmd = append(commonServiceCmd, "--output-rows= ")
	ctx, _, err = getContextForTest(serviceCmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, config.OutputRowsOldParam)))

	serviceCmd = []string{"hcloud", "HWCloudCliTest", "ImportApiIntoApiGroup/v1",
		"--project-id=testProjectIdValueOfNormalLength", "--cli-region=br-iaas-odin1"}
	ctx, _, err = getContextForTest(serviceCmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))

	serviceCmd = append(commonServiceCmd, "--cli-retry-count=4")
	ctx, _, err = getContextForTest(serviceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.BodyParams, 32)
	assert.Equal(t, "rrr", ctx.BodyParams["paths.aaaPaths1.bbbPaths2.security.2.fffSecurity11.2"].Value)
	assert.Equal(t, util.TrueStr, ctx.BodyParams["paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.ipv6_enable"].Value)
	assert.Equal(t, common.InputParams{}, ctx.PathParams)
	assert.Equal(t, common.InputParams{}, ctx.QueryParams)
	assert.Equal(t, common.InputParams{}, ctx.HeaderParams)
	assert.Len(t, ctx.Options, 2)
	assert.Equal(t, "br-iaas-odin1", ctx.Options[config.RegionParam].Value)
	assert.Equal(t, "4", ctx.Options[config.RetryCountParam].Value)
	assert.Len(t, ctx.AuthParams, 3)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", ctx.AuthParams[config.AccessKeyOldParam].Value)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", ctx.AuthParams[config.SecretKeyOldParam].Value)
	assert.Equal(t, "testProjectIdValueOfNormalLength", ctx.AuthParams[model.ApiParamProjectId].Value)
	assert.True(t, config.AnyTargetParamExist([]string{config.AccessKeyOldParam, config.SecretKeyOldParam}, ctx.AuthParams))
}

func TestAccountAnonymousProfile(t *testing.T) {
	ctx, _, err := getContextForTest(commonServiceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.AuthParams, 3)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", ctx.AuthParams[config.AccessKeyOldParam].Value)
	assert.Equal(t, "testProjectIdValueOfNormalLength", ctx.AuthParams[model.ApiParamProjectId].Value)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", ctx.AuthParams[config.SecretKeyOldParam].Value)
	assert.True(t, config.AnyTargetParamExist([]string{config.AccessKeyOldParam, config.SecretKeyOldParam}, ctx.AuthParams))
}

func TestGetInputProjectId_Empty(t *testing.T) {
	ctx := model.NewContext()
	ctx.AuthParams = common.InputParams{config.DomainIdOldParam: &common.InputParam{Value: "testDomainId", HasParsed: true}}
	projectKey, projectValue, err := getInputProjectId(ctx)
	assert.Nil(t, err)
	assert.Empty(t, projectValue)
	assert.Empty(t, projectKey)
}

func TestGetInputProjectId_Only_Old_ProjectId(t *testing.T) {
	ctx := model.NewContext()
	ctx.AuthParams = common.InputParams{config.ProjectIdOldParam: &common.InputParam{Value: "testProjectId", HasParsed: true}}
	projectKey, projectValue, err := getInputProjectId(ctx)
	assert.Nil(t, err)
	assert.Equal(t, "testProjectId", projectValue)
	assert.Equal(t, "project-id", projectKey)
}

func TestGetInputProjectId_Old_And_New_ProjectId(t *testing.T) {
	ctx := model.NewContext()
	ctx.AuthParams = common.InputParams{
		config.ProjectIdParam:    &common.InputParam{Value: "test01", HasParsed: true},
		config.ProjectIdOldParam: &common.InputParam{Value: "test02", HasParsed: true}}
	projectKey, projectValue, err := getInputProjectId(ctx)
	assert.Nil(t, err)
	assert.Equal(t, "test01", projectValue)
	assert.Equal(t, "cli-project-id", projectKey)
}

func TestGetInputProjectId_Api_And_Sys_ProjectId(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.HasProjectIdParam = true
	ctx.AuthParams = common.InputParams{
		model.ApiParamProjectId: &common.InputParam{Value: "test01", HasParsed: true},
		config.ProjectIdParam:   &common.InputParam{Value: "test02", HasParsed: true}}
	projectKey, projectValue, err := getInputProjectId(ctx)
	assert.Nil(t, err)
	assert.Equal(t, "test01", projectValue)
	assert.Equal(t, model.ApiParamProjectId, projectKey)
}

func TestGetInputProjectId_Api_And_Two_Sys_ProjectId(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.HasProjectIdParam = true
	ctx.AuthParams = common.InputParams{
		model.ApiParamProjectId:  &common.InputParam{Value: "test01", HasParsed: true},
		config.ProjectIdParam:    &common.InputParam{Value: "test02", HasParsed: true},
		config.ProjectIdOldParam: &common.InputParam{Value: "test03", HasParsed: true}}
	projectKey, projectValue, err := getInputProjectId(ctx)
	assert.Nil(t, err)
	assert.Equal(t, "test01", projectValue)
	assert.Equal(t, model.ApiParamProjectId, projectKey)
}

func TestGetInputProjectId_JsonInput(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{JsonKey: config.JsonInputOldParam, JsonFile: "xx",
		Content: &model.Skeleton{Path: map[string]interface{}{config.ProjectIdOldParam: "test04"}}}
	ctx.AuthParams = common.InputParams{}
	projectKey, projectValue, err := getInputProjectId(ctx)
	assert.Nil(t, err)
	assert.Equal(t, "test04", projectValue)
	assert.Equal(t, "project-id", projectKey)
}

func TestGetInputProjectId_JsonInput_Path(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{JsonKey: config.JsonInputOldParam, JsonFile: "xx",
		Content: &model.Skeleton{Path: map[string]interface{}{model.ApiParamProjectId: "test05"}}}
	projectKey, projectValue, err := getInputProjectId(ctx)
	assert.Nil(t, err)
	assert.Equal(t, "test05", projectValue)
	assert.Equal(t, model.ApiParamProjectId, projectKey)
}

func TestGetJsonInputProjectId(t *testing.T) {
	ctx := model.NewContext()
	projectKey, projectValue := getJsonInputProjectId(ctx)
	assert.Empty(t, projectKey)
	assert.Empty(t, projectValue)

	ctx.Command.JsonInputInfo = &model.JsonInputInfo{
		JsonKey: config.JsonInputOldParam, JsonFile: "xx",
		Content: &model.Skeleton{Path: map[string]interface{}{config.ProjectIdOldParam: "test01"}}}
	projectKey, projectValue = getJsonInputProjectId(ctx)
	assert.Equal(t, "project-id", projectKey)
	assert.Equal(t, "test01", projectValue)

	ctx.Command.JsonInputInfo.Content.Path[model.ApiParamProjectId] = "test02"
	projectKey, projectValue = getJsonInputProjectId(ctx)
	assert.Equal(t, model.ApiParamProjectId, projectKey)
	assert.Equal(t, "test02", projectValue)
}

func TestBuildAuthMode_non_iotda(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	cliRequest := &model.CLIRequest{}
	ctx.Command.Profile.AuthMode = common.AkSk
	ctx.Command.Service = model.IamServer
	cliRequest.HostList = []string{"test"}
	err = buildAuthMode(ctx, cliRequest)
	assert.Nil(t, err)
	if assert.Len(t, cliRequest.AuthMode, 1) {
		assert.Equal(t, common.AkSk, cliRequest.AuthMode[0])
	}
}

func TestBuildAuthMode_XAuthToken(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	cliRequest := &model.CLIRequest{}
	cliRequest.HostList = []string{"test"}
	ctx.Command.Profile.AuthMode = common.XAuthToken
	ctx.Command.Service = "iotda"
	err = buildAuthMode(ctx, cliRequest)
	assert.Nil(t, err)
	assert.Len(t, cliRequest.AuthMode, 1)
	if len(cliRequest.AuthMode) == 1 {
		assert.Equal(t, common.XAuthToken, cliRequest.AuthMode[0])
	}
}

func TestBuildAuthMode_iotda_aksk_no_auth_type_param(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	cliRequest := &model.CLIRequest{}
	ctx.Command.Service = "iotda"
	ctx.Command.Profile.AuthMode = common.AkSk
	cliRequest.HostList = []string{"test"}
	err = buildAuthMode(ctx, cliRequest)
	assert.Nil(t, err)
	assert.Len(t, cliRequest.AuthMode, 1)
	if len(cliRequest.AuthMode) == 1 {
		assert.Equal(t, common.AkSk, cliRequest.AuthMode[0])
	}
}

func TestBuildAuthMode_iotda_aksk_wrong_auth_type_param(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Options = common.InputParams{config.AuthTypeParam: &common.InputParam{Value: "123", HasParsed: true}}
	cliRequest := &model.CLIRequest{}
	ctx.Command.Service = "iotda"
	ctx.Command.Profile.AuthMode = common.AkSk
	cliRequest.HostList = []string{"test"}
	err = buildAuthMode(ctx, cliRequest)
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, config.AuthTypeParam, model.DerivedSignAuthType))
}

func TestBuildAuthMode_iotda_aksk_auth_type_param(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Options = common.InputParams{config.AuthTypeParam: &common.InputParam{Value: model.DerivedSignAuthType, HasParsed: true}}
	cliRequest := &model.CLIRequest{}
	ctx.Command.Service = "iotda"
	ctx.Command.Profile.AuthMode = common.AkSk
	cliRequest.HostList = []string{"test1", "test2"}
	err = buildAuthMode(ctx, cliRequest)
	assert.Nil(t, err)
	assert.Len(t, cliRequest.AuthMode, 2)
	if len(cliRequest.AuthMode) == 2 {
		assert.Equal(t, common.DerivedAkSk, cliRequest.AuthMode[0])
		assert.Equal(t, common.DerivedAkSk, cliRequest.AuthMode[1])
	}
}

func TestAddDomainIdHeader(t *testing.T) {
	ctx := model.NewMiddleContext(&config.Conf{
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))},
		&config.Profile{Region: "cn-north-7"})
	ctx.Command.Profile.DomainId = util.NullString
	ctx.DomainIdParam = &common.InputParam{Value: "testDomainIdValueForNormalLength", HasParsed: true}
	cliRequest := &model.CLIRequest{Headers: common.InputParams{}, Cookie: common.InputParams{}}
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

	delete(cliRequest.Headers, HeaderXDomainId)
	ctx.DomainIdParam = &common.InputParam{Value: util.NullString, HasParsed: true}
	err = addDomainIdHeader(ctx, cliRequest)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_GLOBAL_MUST_ERROR, util.CliShortName)))
	assert.Len(t, cliRequest.Headers, 0)

	ctx.Command.Profile.DomainId = "testDomainIdValueForNormalLength"
	err = addDomainIdHeader(ctx, cliRequest)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, cliRequest.Headers, 1)
}

func TestAddProjectIdHeader_NoAuth(t *testing.T) {
	ctx, _, err := getContextForTest(commonServiceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	regionValue := &common.InputParam{Value: "cn-north-7", HasParsed: true}
	cliRequest, _ := constructCLIRequest(ctx, regionValue)
	cliRequest.XApiExplorerAuth = false
	addProjectIdHeader(ctx, &cliRequest, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, cliRequest.Headers, 0)
}

func TestAddProjectIdHeader_HasUserParam(t *testing.T) {
	ctx, _, err := getContextForTest(commonServiceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	regionValue := &common.InputParam{Value: "cn-north-7", HasParsed: true}
	cliRequest, _ := constructCLIRequest(ctx, regionValue)
	ctx.Options = common.InputParams{config.XProjectIdParam: &common.InputParam{Value: "test", HasParsed: true}}
	cliRequest.XApiExplorerAuth = false
	addProjectIdHeader(ctx, &cliRequest, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, cliRequest.Headers, 0)

	cliRequest.XApiExplorerAuth = true
	err = ctx.Command.Profile.SetProjectId(config.ProjectIdOldParam, "testProjectIdValueOfNormalLength")
	assert.Nil(t, err)
	if err != nil {
		return
	}

	addProjectIdHeader(ctx, &cliRequest, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, cliRequest.Headers, 1)
	assert.Equal(t, "test", cliRequest.Headers[HeaderXProjectId].Value)
}

func TestAddProjectIdHeader(t *testing.T) {
	ctx, _, err := getContextForTest(commonServiceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	regionValue := &common.InputParam{Value: "cn-north-7", HasParsed: true}
	cliRequest, _ := constructCLIRequest(ctx, regionValue)
	cliRequest.XApiExplorerAuth = true
	ctx.Command.HasProjectIdParam = true
	err = ctx.Command.Profile.SetProjectId(config.ProjectIdOldParam, "testProjectIdValueOfNormalLength")
	assert.Nil(t, err)
	if err != nil {
		return
	}

	addProjectIdHeader(ctx, &cliRequest, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, cliRequest.Headers, 1)
	assert.Equal(t, "testProjectIdValueOfNormalLength", cliRequest.Headers[HeaderXProjectId].Value)
}

func TestParseCliInputParam(t *testing.T) {
	params := []string{util.ParamPrefix + config.ProfileOldParam + util.EqualSign + "test", util.ParamPrefix + config.ModeOldParam +
		util.EqualSign + "token", util.ParamPrefix + config.XAuthTokenOldParam + util.EqualSign + "testToken1"}
	command := model.NewCommand()
	command.Service = model.ConfigureOperate
	command.Operation = config.SetOperation
	paramMap, err := buildInputParams(command, params)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testToken1", paramMap[config.XAuthTokenOldParam].Value)
	assert.Equal(t, "token", paramMap[config.ModeOldParam].Value)
	assert.Equal(t, "test", paramMap[config.ProfileOldParam].Value)

	params = []string{util.ParamPrefix + config.ModeParam + util.EqualSign + "token", util.ParamPrefix +
		config.XAuthTokenParam + util.EqualSign + "testToken2"}
	paramMap, err = buildInputParams(command, params)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testToken2", paramMap[config.XAuthTokenParam].Value)
	assert.Equal(t, "token", paramMap[config.ModeParam].Value)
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
