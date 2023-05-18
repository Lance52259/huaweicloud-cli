// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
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

func TestBuildEcsAgProfile(t *testing.T) {
	profile, err := buildEcsAgProfile()
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR,
		util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString))))
	assert.Empty(t, profile.AccessKeyId)
	assert.Empty(t, profile.SecretAccessKey)
}

func TestGetEcsAgTempAKSK(t *testing.T) {
	profile := &config.Profile{}
	err := getEcsAgTempAKSK(profile)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR,
		util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString))))
	assert.Empty(t, profile.AccessKeyId)
	assert.Empty(t, profile.SecretAccessKey)
}

func TestGetAgCredentialFromResponse(t *testing.T) {
	agProfile := &config.Profile{}
	responseBodyMap := map[string]interface{}{}
	err := getAgCredFromResponse(responseBodyMap, agProfile)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR)))

	responseBodyMap = map[string]interface{}{"credential": "2021-10-08T10:48:22.542000Z"}
	err = getAgCredFromResponse(responseBodyMap, agProfile)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR)))

	responseBodyMap = map[string]interface{}{"credential": map[string]interface{}{"expires_at": "2021-10-08T10:48:22.542000Z"}}
	err = getAgCredFromResponse(responseBodyMap, agProfile)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR)))

	responseBodyMap = map[string]interface{}{"credential": map[string]interface{}{ecsAgRspAKName: 123}}
	err = getAgCredFromResponse(responseBodyMap, agProfile)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR)))

	err = config.SetConfigKeyAndNonce(agProfile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	responseBodyMap = map[string]interface{}{
		"credential": map[string]interface{}{
			ecsAgRspAKName: "TestAK",
			ecsAgRspSKName: "TestSK",
			ecsAgRspSTName: "TestSecurityToken"}}
	err = getAgCredFromResponse(responseBodyMap, agProfile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK, err := agProfile.GetEncryptAccessKeyId()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sK, err := agProfile.GetEncryptSecretAccessKey()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sT, err := agProfile.GetEncryptSecurityToken()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "TestAK", string(aK))
	assert.Equal(t, "TestSK", string(sK))
	assert.Equal(t, "TestSecurityToken", string(sT))
}

func TestBuildProfileByAg(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{Region: "cn-north-7"})
	ctx.Command.HasProjectIdParam = true
	ctx.Options = meta.InputParams{config.ProfileFieldWithCli: &meta.InputParam{Value: "test", HasParsed: true}}
	ctx.AuthParams = meta.InputParams{
		config.AgDomainName: &meta.InputParam{Value: "test", HasParsed: true},
	}
	err := buildProfileByAg(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, config.AgDomainId+util.RefSeparator+config.AgDomainName+util.Comma+config.AgName)))

	ctx.AuthParams[config.AgName] = &meta.InputParam{Value: "test", HasParsed: true}
	ctx.Options[config.ModeWithCli] = &meta.InputParam{Value: "test", HasParsed: true}
	err = buildProfileByAg(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_MODE_NOT_MATCH_OTHER_AUTH_PARAMS_ERROR, string(meta.Agency), config.ModeWithCli, string(meta.Agency))))
}

func TestBuildProfileByAg_SourceProfile(t *testing.T) {
	ctx := prepareContextForAgProfileTest()
	ctx.Options[config.ProfileFieldWithCli] = &meta.InputParam{Value: "testA", HasParsed: true}
	ctx.AuthParams[config.SourceProfile] = &meta.InputParam{Value: "testCreateAndSetProfileByAg", HasParsed: true}
	ctx.AuthParams[config.UserNameWithCli] = &meta.InputParam{Value: "test", HasParsed: true}
	err := buildProfileByAg(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_SPECIFY_WITH_OTHERS_ERROR)))

	delete(ctx.AuthParams, config.UserNameWithCli)
	err = buildProfileByAg(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testCreateAndSetProfileByAg")))
}

func TestBuildProfileByAg_AKSK(t *testing.T) {
	ctx := prepareContextForAgProfileTest()
	ctx.AuthParams[config.AccessKeyWithCli] = &meta.InputParam{Value: "test", HasParsed: true}
	err := buildProfileByAg(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, config.AccessKeyWithCli+util.Comma+config.SecretKeyWithCli)))

	ctx.AuthParams[config.SecretKeyWithCli] = &meta.InputParam{Value: "test", HasParsed: true}
	err = buildProfileByAg(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli)))

	ctx.Command.Profile.Region = "cn-north-7"
	err = buildProfileByAg(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Incorrect IAM authentication information")
	}
}

func TestBuildProfileByAg_Account(t *testing.T) {
	ctx := prepareContextForAgProfileTest()
	ctx.AuthParams[config.UserNameWithCli] = &meta.InputParam{Value: "test", HasParsed: true}
	err := buildProfileByAg(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, config.UserNameWithCli+util.Comma+config.PasswordWithCli+util.Comma+config.DomainWithCli)))

	ctx.AuthParams[config.PasswordWithCli] = &meta.InputParam{Value: "test", HasParsed: true}
	ctx.AuthParams[config.DomainWithCli] = &meta.InputParam{Value: "test", HasParsed: true}
	err = buildProfileByAg(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Unauthorized")
	}
}

func TestCreateAndSetProfileByAg_Token(t *testing.T) {
	ctx := prepareContextForAgProfileTest()
	ctx.Command.Profile.Region = "cn-north-7"
	ctx.AuthParams[config.XAuthTokenWithCli] = &meta.InputParam{Value: "test", HasParsed: true}
	err := buildProfileByAg(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Incorrect IAM authentication information")
	}
}

func TestBuildProfileByAg_Profile(t *testing.T) {
	ctx := prepareContextForAgProfileTest()
	ctx.Command.Profile.Region = "cn-north-7"
	ctx.Command.Conf.CustomProfile = &config.Profile{SourceProfile: "testBB"}
	err := buildProfileByAg(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testBB")))
}

func TestBuildTempAgProfile(t *testing.T) {
	ctx := prepareContextForAgProfileTest()
	err := buildTempAgProfile(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	ctx.Options[config.Mode] = &meta.InputParam{Value: "test", HasParsed: true}
	err = buildTempAgProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithThreeParam(util.MSG_MODE_NOT_MATCH_OTHER_AUTH_PARAMS_ERROR, string(meta.Agency), config.Mode, string(meta.Agency))))
	delete(ctx.AuthParams, config.AgName)
	err = buildTempAgProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, config.AgDomainId+util.RefSeparator+config.AgDomainName+util.Comma+config.AgName)))
}

func TestGetAgToken(t *testing.T) {
	test := meta.InputParam{Value: "test", HasParsed: true}
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{Region: "test"})
	err := getAgToken(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)))

	ctx.AuthParams[config.XAuthToken] = &test
	err = getAgToken(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Incorrect IAM authentication information")
	}

	ctx.AuthParams[config.UserName] = &test
	ctx.AuthParams[config.Password] = &test
	ctx.AuthParams[config.Domain] = &test
	err = getAgToken(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Unauthorized")
	}

	ctx.AuthParams[config.AccessKey] = &test
	ctx.AuthParams[config.SecretKey] = &test
	err = getAgToken(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Incorrect IAM authentication information")
	}

	ctx.AuthParams[config.SourceProfile] = &test
	err = getAgToken(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_SPECIFY_WITH_OTHERS_ERROR)))
}

func createConfigureForTest(paramMap meta.InputParams) (*config.Configuration, error) {
	configuration, err := config.CreateConfiguration()
	if err != nil {
		return configuration, err
	}
	profileName, ok := paramMap[config.ProfileFieldWithCli]
	if !ok {
		profileName, _ = paramMap[config.ProfileField]
	}
	err = config.ModifyProfile(configuration, profileName.Value, paramMap)
	return configuration, err
}

func TestGetAgTokenBySourceProfile(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{Region: "test"})
	test := meta.InputParam{Value: "test", HasParsed: true}
	ctx.AuthParams[config.AccessKey] = &test
	err := getAgTokenBySourceProfile(ctx, "test01")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_SPECIFY_WITH_OTHERS_ERROR)))
	delete(ctx.AuthParams, config.AccessKey)
	err = getAgTokenBySourceProfile(ctx, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test")))

	paramMap := meta.InputParams{config.ProfileField: &meta.InputParam{Value: "test", HasParsed: true},
		config.Mode:            &meta.InputParam{Value: string(meta.AkSk), HasParsed: true},
		config.AccessKey:       &meta.InputParam{Value: "testAk", HasParsed: true},
		config.SecretKey:       &meta.InputParam{Value: "testSk", HasParsed: true},
		config.Region:          &meta.InputParam{Value: "cn-north-1", HasParsed: true},
		config.SystemProjectId: &meta.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true}}

	configuration, err := createConfigureForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramMap[config.ProfileField].Value = "test01"
	err = config.ModifyProfile(configuration, "test01", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Conf.Configuration = configuration
	err = getAgTokenBySourceProfile(ctx, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(meta.Agency), "test01", "cli-agency-domain-id/cli-agency-domain-name")))

	ctx.Command.Conf.CustomProfile = &config.Profile{AgencyDomainName: "test", ProfileName: "test01"}
	err = getAgTokenBySourceProfile(ctx, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(meta.Agency), "test01", config.AgName)))

	ctx.Command.Conf.CustomProfile.AgencyName = "test"
	ctx.Command.Conf.CustomProfile.AgencyDomainId = "test"
	err = getAgTokenBySourceProfile(ctx, "test")
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Incorrect IAM authentication information")
	}

	ctx.AuthParams[config.AgDomainName] = &test
	err = getAgTokenBySourceProfile(ctx, "test")
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Incorrect IAM authentication information")
	}
}

func TestGetAgTokenByAkSk(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{Region: "test"})
	test := meta.InputParam{Value: "test", HasParsed: true}
	err := getAgTokenByAkSk(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, "cli-access-key,cli-secret-key")))

	ctx.AuthParams[config.AccessKey] = &test
	ctx.AuthParams[config.SecretKey] = &test
	err = getAgTokenByAkSk(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Incorrect IAM authentication information")
	}
}

func TestGetAgTokenByAccount(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{Region: "test"})
	test := meta.InputParam{Value: "test", HasParsed: true}
	err := getAgTokenByAccount(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, "cli-username,cli-password,cli-domain")))

	ctx.AuthParams[config.UserName] = &test
	ctx.AuthParams[config.Password] = &test
	ctx.AuthParams[config.Domain] = &test
	err = getAgTokenByAccount(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, util.NullString))
	}
}

func TestGetAgTokenByToken(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{Region: "test"})
	test := meta.InputParam{Value: "test", HasParsed: true}
	err := getAgTokenByToken(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.XAuthToken), config.XAuthTokenWithCli)))

	ctx.AuthParams[config.XAuthToken] = &test
	ctx.Command.Profile.Region = "cn-north-7"
	err = getAgTokenByToken(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, util.NullString))
	}
}

func TestGetAgTokenByProfile(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{Region: "test"})
	test := meta.InputParam{Value: "test", HasParsed: true}
	err := getAgTokenByProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)))

	paramMap := meta.InputParams{
		config.ProfileField:  &test,
		config.Mode:          &meta.InputParam{Value: string(meta.Agency), HasParsed: true},
		config.SourceProfile: &meta.InputParam{Value: "test01", HasParsed: true},
		config.AgName:        &test,
		config.AgDomainName:  &test,
	}
	configuration, err := createConfigureForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Conf.Configuration = configuration
	err = getAgTokenByProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test01")))

	ctx.Options[config.ProfileField] = &test
	err = getAgTokenByProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test01")))

	ctx.Command.Conf.CustomProfile = &config.Profile{ProfileName: "test01"}
	err = getAgTokenByProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(meta.Agency), "test01", config.SourceProfile)))

	err = getAgTokenByProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(meta.Agency), "test01", config.SourceProfile)))
}

func TestObtainAgencyTokenFromRemote(t *testing.T) {
	ctx := prepareContextForAgProfileTest()
	profile := config.Profile{ProfileName: "testAg", Region: "cn-north-7",
		AgencyDomainId: "testDomainIdValueForNormalLength", AgencyName: "TEST", SourceProfile: "testTK"}
	token, err := obtainAgencyTokenFromRemote(ctx, profile)
	assert.Empty(t, token)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "failed to obtain API details")))

	ctx.Command.Definition = &meta.ApiDefinition{Request: meta.CLIRequest{Body: []string{"testBody"}, HostList: []string{"testHost"}}}
	token, err = obtainAgencyTokenFromRemote(ctx, profile)
	assert.Empty(t, token)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "parse \"://testHost\": missing protocol scheme")))
}

func TestConvertAgProfileToTokenProfile(t *testing.T) {
	ctx := prepareContextForAgProfileTest()
	ctx.Command.Profile.Region = "test"
	ctx.Command.Conf.CustomProfile = &config.Profile{ProfileName: "testAg", Region: "cn-north-7",
		AgencyDomainId: "testDomainIdValueForNormalLength", AgencyName: "TEST", SourceProfile: "testTK"}
	tempProfile := *(ctx.Command.Conf.CustomProfile)
	ctx.Command.Profile = &tempProfile
	ctx.Command.Profile.AuthMode = meta.Agency
	err := convertAgProfileToTokenProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_PROFILE_INVALID_ERROR, "testAg", util.CliShortName, "testAg")))

	ctx.Command.Conf.CustomProfile.AuthMode = meta.Agency
	err = convertAgProfileToTokenProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testTK")))

	paramMap := meta.InputParams{
		config.ProfileField:    &meta.InputParam{Value: "testTK", HasParsed: true},
		config.Mode:            &meta.InputParam{Value: string(meta.XAuthToken), HasParsed: true},
		config.XAuthToken:      &meta.InputParam{Value: "test", HasParsed: true},
		config.SystemProjectId: &meta.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true},
	}
	configuration, err := config.CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = config.ModifyProfile(configuration, "testTK", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Conf.Configuration = configuration
	ctx.Command.Conf.CustomProfile.AgencyDomainName = "test"
	err = convertAgProfileToTokenProfile(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, util.NullString))
	}
}

func TestBuildGlobalScopeForAgToken(t *testing.T) {
	params := meta.InputParams{
		config.AgDomainId:   &meta.InputParam{Value: "testA", HasParsed: true},
		config.AgDomainName: &meta.InputParam{Value: "testB", HasParsed: true},
	}
	targetParams := meta.InputParams{}
	buildGlobalScopeForAgToken(params, targetParams)
	assert.Len(t, targetParams, 2)
}
