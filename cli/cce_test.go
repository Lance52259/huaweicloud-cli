// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"fmt"

	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/cce"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

func TestHandleCceCommand(t *testing.T) {
	inputCmd := []string{util.CliName, model.CceOperate, "list-cluster"}
	inputParams := common.InputParams{"profile": &common.InputParam{Value: "test", HasParsed: true}}
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	handleCceCommand(ctx, inputParams, inputCmd)
	assert.Nil(t, ctx.Command.Conf.CustomProfile)

	ctx.Command.Conf.CreateConfiguration()
	newProfile := config.Profile{ProfileName: "test", XAuthToken: config.SecureBytes("1"), AuthMode: common.XAuthToken}
	ctx.Command.Conf.Configuration.Profiles = []config.Profile{newProfile}
	handleCceCommand(ctx, inputParams, inputCmd)
	assert.NotNil(t, ctx.Command.Conf.CustomProfile)
	assert.Equal(t, util.NullString, ctx.Command.Conf.CustomProfile.Region)

	inputParams[config.RegionOldParam] = &common.InputParam{Value: "testRegion", HasParsed: true}
	handleCceCommand(ctx, inputParams, inputCmd)
	assert.Equal(t, "testRegion", ctx.Command.Conf.CustomProfile.Region)
}

func TestIsCceSupportCommand(t *testing.T) {
	inputCmd := []string{util.CliName, "CCE", "list-cluster"}
	flag := isCceSupportCommand(inputCmd)
	assert.False(t, flag)

	inputCmd = []string{util.CliName, model.CceOperate}
	flag = isCceSupportCommand(inputCmd)
	assert.False(t, flag)

	inputCmd = append(inputCmd, "test")
	flag = isCceSupportCommand(inputCmd)
	assert.False(t, flag)

	inputCmd[2] = "list-cluster"
	flag = isCceSupportCommand(inputCmd)
	assert.True(t, flag)

	util.Station = "g42"
	flag = isCceSupportCommand(inputCmd)
	assert.False(t, flag)
	util.Station = "cn"
}

func TestGetCceOperate(t *testing.T) {
	operate := getCceOperate()
	assert.Len(t, operate, 3)
	assert.Contains(t, operate, "list-cluster")
	assert.Contains(t, operate, "token")
	assert.Contains(t, operate, "update-kubeconfig")
}

func TestRemoveCliParam(t *testing.T) {
	inputCmd := []string{util.CliName, model.CceOperate, "list-cluster", "--ak=ss"}
	param := removeCliParam(inputCmd)
	assert.Len(t, param, 4)

	inputCmd = append(inputCmd, "--cli-profile=test", "--debug", "--profile=ss")
	param = removeCliParam(inputCmd)
	assert.Len(t, param, 4)

	inputCmd = append(inputCmd, "--cli-region=test")
	param = removeCliParam(inputCmd)
	assert.Len(t, param, 4)

	inputCmd = append(inputCmd, "--cli-project-id=test")
	param = removeCliParam(inputCmd)
	assert.Len(t, param, 5)
}

func TestGetRegionValue(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	inputParams := common.InputParams{"profile": &common.InputParam{Value: "test", HasParsed: true}}
	newProfile := config.Profile{ProfileName: "test", XAuthToken: config.SecureBytes("1"), AuthMode: common.XAuthToken, Region: "testRegion"}
	ctx.Command.Conf.CustomProfile = &newProfile
	regionValue := getRegionValue(ctx, inputParams)
	assert.Equal(t, "testRegion", regionValue)

	inputParams[config.RegionParam] = &common.InputParam{Value: "customValueNew", HasParsed: true}
	regionValue = getRegionValue(ctx, inputParams)
	assert.Equal(t, "customValueNew", regionValue)

	inputParams[config.RegionOldParam] = &common.InputParam{Value: "customValue", HasParsed: true}
	regionValue = getRegionValue(ctx, inputParams)
	assert.Equal(t, "customValue", regionValue)
}

func TestGetHandleProjectId(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	inputParams := common.InputParams{"profile": &common.InputParam{Value: "test", HasParsed: true}}
	assert.False(t, ctx.Command.HasProjectIdParam)
	handleProjectId(ctx, inputParams)
	assert.True(t, ctx.Command.HasProjectIdParam)
	assert.Len(t, ctx.AuthParams, 0)

	inputParams[config.ProjectIdOldParam] = &common.InputParam{Value: "customValue", HasParsed: true}
	handleProjectId(ctx, inputParams)
	assert.Len(t, ctx.AuthParams, 1)
}

func TestCommandHasAuthOrHelp(t *testing.T) {
	inputParams := common.InputParams{"profile": &common.InputParam{Value: "test", HasParsed: true}}
	auth := commandHasAuthOrHelp(inputParams)
	assert.False(t, auth)

	inputParams = common.InputParams{"ak": &common.InputParam{Value: "test", HasParsed: true}}
	auth = commandHasAuthOrHelp(inputParams)
	assert.True(t, auth)

	inputParams = common.InputParams{"sk": &common.InputParam{Value: "test", HasParsed: true}}
	auth = commandHasAuthOrHelp(inputParams)
	assert.True(t, auth)

	inputParams = common.InputParams{"security-token": &common.InputParam{Value: "test", HasParsed: true}}
	auth = commandHasAuthOrHelp(inputParams)
	assert.True(t, auth)

	inputParams = common.InputParams{"--help": &common.InputParam{Value: "", HasParsed: true}}
	auth = commandHasAuthOrHelp(inputParams)
	assert.True(t, auth)

	inputParams = common.InputParams{"AK": &common.InputParam{Value: "test", HasParsed: true}}
	auth = commandHasAuthOrHelp(inputParams)
	assert.False(t, auth)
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
		if cliErr, ok := err.(util.CliErrorType); ok {
			assert.Contains(t, cliErr.GetErrorMessage(), util.OpenApiError)
		} else {
			assert.Fail(t, fmt.Sprintf("expected CliErrorType, got %T", err))
		}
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

func TestGetAkSkFromProfileBytes(t *testing.T) {
	newProfile := &config.Profile{ProfileName: "test", AccessKeyId: config.SecureBytes("1"), SecretAccessKey: config.SecureBytes("2"), SecurityToken: config.SecureBytes("3"),
		AuthMode: common.AkSk, Region: "testRegion"}
	conf := config.Conf{}
	conf.CreateConfiguration()
	conf.Configuration.AuthEncrypt = "false"
	newProfile.SetConfiguration(conf.Configuration)
	ak, sk, st, err := getAkSkFromProfileBytes(newProfile)
	assert.Nil(t, err)
	assert.Equal(t, []byte("1"), ak)
	assert.Equal(t, []byte("2"), sk)
	assert.Equal(t, []byte("3"), st)

	newProfile.AuthMode = common.AssumeRole
	newProfile.AgencyName = "testAgencyName"
	newProfile.AgencyDomainName = "testAgencyDomainName"
	newProfile.SourceProfile = "testSourceProfile"
	ak, sk, st, err = getAkSkFromProfileBytes(newProfile)
	assert.Nil(t, err)
	assert.Equal(t, []byte("1"), ak)
	assert.Equal(t, []byte("2"), sk)
	assert.Equal(t, []byte("3"), st)

	newProfile.AuthMode = common.Sso
	newProfile.SsoParam = &config.SsoParam{StartUrl: "testUrl", SsoRegion: "testRegion"}
	err = newProfile.SetStsToken([]byte("ak"), []byte("sk"), []byte("st"), "600")
	ak, sk, st, err = getAkSkFromProfileBytes(newProfile)
	assert.Nil(t, err)
	assert.Equal(t, []byte("ak"), ak)
	assert.Equal(t, []byte("sk"), sk)
	assert.Equal(t, []byte("st"), st)

	newProfile = &config.Profile{ProfileName: "test", XAuthToken: config.SecureBytes("1"), AuthMode: common.XAuthToken, Region: "testRegion"}
	ak, sk, st, err = getAkSkFromProfileBytes(newProfile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		string(common.XAuthToken), util.BracketJoined(config.GetShowModeList()))))

	newProfile = &config.Profile{ProfileName: "test", AuthMode: common.XAuthToken, Region: "testRegion"}
	ak, sk, st, err = getAkSkFromProfileBytes(newProfile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		"test", string(common.XAuthToken), config.XAuthTokenParam)))

}

func TestExtractCredToEnv(t *testing.T) {
	cmd := []string{"hcloud", "cce", "token", "--ak=testAK", "--sk=testSK", "--security-token=testST", "--cluster-id=xxx"}
	result, envs := extractCredToEnv(cmd)

	assert.Equal(t, []byte("testAK"), envs[cce.EnvAccessKey])
	assert.Equal(t, []byte("testSK"), envs[cce.EnvSecretKey])
	assert.Equal(t, []byte("testST"), envs[cce.EnvSecurityToken])
	assert.Equal(t, []string{"hcloud", "cce", "token", "--cluster-id=xxx"}, result)
}

func TestExtractCredToEnv_no_credential_args(t *testing.T) {
	cmd := []string{"hcloud", "cce", "token", "--cluster-id=xxx", "--region=cn-north-4"}
	result, envs := extractCredToEnv(cmd)

	assert.Empty(t, envs)
	assert.Equal(t, []string{"hcloud", "cce", "token", "--cluster-id=xxx", "--region=cn-north-4"}, result)
}

func TestExtractCredToEnv_removes_credential_args(t *testing.T) {
	input := []string{"hcloud", "cce", "token", "--ak=secretAK", "--sk=secretSK", "--security-token=secretST", "--cluster-id=xxx"}
	result, envs := extractCredToEnv(input)

	for _, arg := range result {
		assert.NotContains(t, arg, "--ak=")
		assert.NotContains(t, arg, "--sk=")
		assert.NotContains(t, arg, "--security-token=")
	}
	assert.Equal(t, []byte("secretAK"), envs[cce.EnvAccessKey])
	assert.Equal(t, []byte("secretSK"), envs[cce.EnvSecretKey])
	assert.Equal(t, []byte("secretST"), envs[cce.EnvSecurityToken])
}

func TestExtractCredToEnv_partial_credential_args(t *testing.T) {
	cmd := []string{"hcloud", "cce", "token", "--ak=onlyAK", "--cluster-id=xxx"}
	result, envs := extractCredToEnv(cmd)

	assert.Equal(t, []byte("onlyAK"), envs[cce.EnvAccessKey])
	assert.NotContains(t, envs, cce.EnvSecretKey)
	assert.NotContains(t, envs, cce.EnvSecurityToken)
	assert.Equal(t, []string{"hcloud", "cce", "token", "--cluster-id=xxx"}, result)
}

func TestExtractCredToEnv_credential_in_middle(t *testing.T) {
	cmd := []string{"hcloud", "cce", "token", "--region=cn-north-4", "--ak=midAK", "--cluster-id=xxx"}
	result, envs := extractCredToEnv(cmd)

	assert.Equal(t, []byte("midAK"), envs[cce.EnvAccessKey])
	assert.Equal(t, []string{"hcloud", "cce", "token", "--region=cn-north-4", "--cluster-id=xxx"}, result)
}

func TestRemoveCliParam_no_credential_in_result(t *testing.T) {
	inputCmd := []string{util.CliName, model.CceOperate, "token", "--region=cn-north-4", "--project-id=xxx"}
	result := removeCliParam(inputCmd)
	for _, arg := range result {
		assert.NotContains(t, arg, "--ak=")
		assert.NotContains(t, arg, "--sk=")
		assert.NotContains(t, arg, "--security-token=")
	}
}

func TestExtractCredToEnv_full_flow_no_credential_in_cmdline(t *testing.T) {
	inputCmd := []string{"hcloud", "cce", "token", "--ak=exposedAK", "--sk=exposedSK", "--security-token=exposedST", "--cluster-id=xxx", "--region=cn-north-4"}
	cceCmd := removeCliParam(inputCmd)
	cceCmd, envs := extractCredToEnv(cceCmd)

	for _, arg := range cceCmd {
		assert.NotContains(t, arg, "--ak=")
		assert.NotContains(t, arg, "--sk=")
		assert.NotContains(t, arg, "--security-token=")
	}
	assert.Equal(t, []byte("exposedAK"), envs[cce.EnvAccessKey])
	assert.Equal(t, []byte("exposedSK"), envs[cce.EnvSecretKey])
	assert.Equal(t, []byte("exposedST"), envs[cce.EnvSecurityToken])
}

func TestHandleCceCommand_profile_path_no_credential_in_cmdline(t *testing.T) {
	inputCmd := []string{util.CliName, model.CceOperate, "token", "--region=cn-north-4", "--project-id=xxx"}
	cceCmd := removeCliParam(inputCmd)

	for _, arg := range cceCmd {
		assert.NotContains(t, arg, "--ak=")
		assert.NotContains(t, arg, "--sk=")
		assert.NotContains(t, arg, "--security-token=")
	}
}

func TestExtractCredToEnv_space_separated(t *testing.T) {
	cmd := []string{"hcloud", "cce", "token", "--ak", "spaceAK", "--sk", "spaceSK", "--cluster-id=xxx"}
	result, envs := extractCredToEnv(cmd)

	assert.Equal(t, []byte("spaceAK"), envs[cce.EnvAccessKey])
	assert.Equal(t, []byte("spaceSK"), envs[cce.EnvSecretKey])
	assert.Equal(t, []string{"hcloud", "cce", "token", "--cluster-id=xxx"}, result)
}

func TestExtractCredToEnv_space_separated_security_token(t *testing.T) {
	cmd := []string{"hcloud", "cce", "token", "--security-token", "stValue", "--cluster-id=xxx"}
	result, envs := extractCredToEnv(cmd)

	assert.Equal(t, []byte("stValue"), envs[cce.EnvSecurityToken])
	assert.Equal(t, []string{"hcloud", "cce", "token", "--cluster-id=xxx"}, result)
}

func TestExtractCredToEnv_mixed_format(t *testing.T) {
	cmd := []string{"hcloud", "cce", "token", "--ak=eqAK", "--sk", "spaceSK", "--cluster-id=xxx"}
	result, envs := extractCredToEnv(cmd)

	assert.Equal(t, []byte("eqAK"), envs[cce.EnvAccessKey])
	assert.Equal(t, []byte("spaceSK"), envs[cce.EnvSecretKey])
	assert.Equal(t, []string{"hcloud", "cce", "token", "--cluster-id=xxx"}, result)
}

func TestExtractCredToEnv_space_separated_no_credential_in_cmdline(t *testing.T) {
	cmd := []string{"hcloud", "cce", "token", "--ak", "leakedAK", "--sk", "leakedSK", "--cluster-id=xxx"}
	result, _ := extractCredToEnv(cmd)

	for _, arg := range result {
		assert.NotContains(t, arg, "leakedAK")
		assert.NotContains(t, arg, "leakedSK")
	}
}
