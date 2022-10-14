// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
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
	assert.NotNil(t, err)
	assert.Empty(t, profile.AccessKeyId)
	assert.Empty(t, profile.SecretAccessKey)
}

func TestGetEcsAgTempAKSK(t *testing.T) {
	profile := &config.Profile{}
	err := getEcsAgTempAKSK(profile)
	assert.NotNil(t, err)
	assert.Empty(t, profile.AccessKeyId)
	assert.Empty(t, profile.SecretAccessKey)
}

func TestGetAgCredentialFromResponse(t *testing.T) {
	agProfile := &config.Profile{}
	responseBodyMap := map[string]interface{}{}
	err := getAgCredFromResponse(responseBodyMap, agProfile)
	assert.NotNil(t, err)

	responseBodyMap = map[string]interface{}{"credential": "2021-10-08T10:48:22.542000Z"}
	err = getAgCredFromResponse(responseBodyMap, agProfile)
	assert.NotNil(t, err)

	responseBodyMap = map[string]interface{}{"credential": map[string]interface{}{"expires_at": "2021-10-08T10:48:22.542000Z"}}
	err = getAgCredFromResponse(responseBodyMap, agProfile)
	assert.NotNil(t, err)

	responseBodyMap = map[string]interface{}{"credential": map[string]interface{}{ecsAgRspAKName: 123}}
	err = getAgCredFromResponse(responseBodyMap, agProfile)
	assert.NotNil(t, err)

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

func TestCreateAndSetProfileByAg(t *testing.T) {
	cliContext := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	cliContext.Command.HasProjectIdParam = true
	cliContext.Options = meta.UserParams{config.ProfileFieldWithCli: &meta.UserParamValue{Value: "test", HasParsed: true}}
	cliContext.AuthParams = meta.UserParams{
		config.AgDomainName: &meta.UserParamValue{Value: "test", HasParsed: true},
	}
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	err := createAndSetProfileByAg(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, config.AgDomainId+util.RefSeparator+config.AgDomainName+util.Comma+config.AgName)))

	cliContext.AuthParams[config.AgName] = &meta.UserParamValue{Value: "test", HasParsed: true}
	cliContext.Options[config.ModeWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err = createAndSetProfileByAg(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_MODE_CANNOT_DIFFERENT_WITH_OTHERS_ERROR, string(meta.Agency), config.ModeWithCli, string(meta.Agency))))
}

func TestCreateAndSetProfileByAg_UserProfile(t *testing.T) {
	cliContext := prepareContextForAgProfileTest()
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	cliContext.Options[config.ProfileFieldWithCli] = &meta.UserParamValue{Value: "testA", HasParsed: true}
	cliContext.AuthParams[config.SourceProfile] = &meta.UserParamValue{Value: "testCreateAndSetProfileByAg", HasParsed: true}
	cliContext.AuthParams[config.UserNameWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err := createAndSetProfileByAg(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_SPECIFY_WITH_OTHERS_ERROR)))

	delete(cliContext.AuthParams, config.UserNameWithCli)
	err = createAndSetProfileByAg(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testCreateAndSetProfileByAg")))
}

func TestCreateAndSetProfileByAg_AKSK(t *testing.T) {
	cliContext := prepareContextForAgProfileTest()
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	cliContext.AuthParams[config.AccessKeyWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err := createAndSetProfileByAg(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, config.AccessKeyWithCli+util.Comma+config.SecretKeyWithCli)))

	cliContext.AuthParams[config.SecretKeyWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err = createAndSetProfileByAg(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli)))

	cliContext.Command.Profile.Region = "cn-north-7"
	err = createAndSetProfileByAg(cliContext, regionValue)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "error")
	}
}

func TestCreateAndSetProfileByAgcy_Account(t *testing.T) {
	cliContext := prepareContextForAgProfileTest()
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	cliContext.AuthParams[config.UserNameWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err := createAndSetProfileByAg(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, config.UserNameWithCli+util.Comma+config.PasswordWithCli+util.Comma+config.DomainWithCli)))

	cliContext.AuthParams[config.PasswordWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	cliContext.AuthParams[config.DomainWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err = createAndSetProfileByAg(cliContext, regionValue)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Unauthorized")
	}
}

func TestCreateAndSetProfileByAg_Token(t *testing.T) {
	cliContext := prepareContextForAgProfileTest()
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	cliContext.Command.Profile.Region = "cn-north-7"
	cliContext.AuthParams[config.XAuthTokenWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err := createAndSetProfileByAg(cliContext, regionValue)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "error")
	}
}

func TestCreateAndSetProfileByAg_Profile(t *testing.T) {
	cliContext := prepareContextForAgProfileTest()
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	cliContext.Command.Profile.Region = "cn-north-7"
	cliContext.Command.Conf.CustomProfile = &config.Profile{SourceProfile: "testBB"}
	err := createAndSetProfileByAg(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testBB")))
}

func TestBuildTempAgProfile(t *testing.T) {
	cliContext := prepareContextForAgProfileTest()
	err := buildTempAgcyProfile(cliContext)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	cliContext.Options[config.Mode] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err = buildTempAgcyProfile(cliContext)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithThreeParam(util.MSG_MODE_CANNOT_DIFFERENT_WITH_OTHERS_ERROR, string(meta.Agency), config.Mode, string(meta.Agency))))
	delete(cliContext.AuthParams, config.AgName)
	err = buildTempAgcyProfile(cliContext)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, config.AgDomainId+util.RefSeparator+config.AgDomainName+util.Comma+config.AgName)))
}

func TestGetAgToken(t *testing.T) {
	test := meta.UserParamValue{Value: "test", HasParsed: true}
	context := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn, Configuration: &config.Configuration{}}, &config.Profile{})
	err := getAgToken(context, &test)
	assert.NotNil(t, err)

	context.AuthParams[config.XAuthToken] = &test
	err = getAgToken(context, &test)
	assert.NotNil(t, err)

	context.AuthParams[config.UserName] = &test
	context.AuthParams[config.Password] = &test
	context.AuthParams[config.Domain] = &test
	err = getAgToken(context, &test)
	assert.NotNil(t, err)

	context.AuthParams[config.AccessKey] = &test
	context.AuthParams[config.SecretKey] = &test
	err = getAgToken(context, &test)
	assert.NotNil(t, err)

	context.AuthParams[config.SourceProfile] = &test
	err = getAgToken(context, &test)
	assert.NotNil(t, err)
}

func createConfigureForTest(paramMap meta.UserParams) (*config.Configuration, error) {
	configuration, err := config.CreateConfiguration()
	if err != nil {
		return configuration, err
	}
	profileName, ok := paramMap[config.ProfileFieldWithCli]
	if !ok {
		profileName, _ = paramMap[config.ProfileField]
	}
	err = config.ModifyConfiguration(configuration, profileName.Value, paramMap)
	return configuration, err
}

func TestGetAgTokenBySourceProfile(t *testing.T) {
	context := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr,
		Language: util.LangCn, Configuration: &config.Configuration{}}, &config.Profile{})
	test := meta.UserParamValue{Value: "test", HasParsed: true}
	context.AuthParams[config.AccessKey] = &test
	err := getAgTokenBySourceProfile(context, "test01", &test)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_SPECIFY_WITH_OTHERS_ERROR)))
	delete(context.AuthParams, config.AccessKey)
	err = getAgTokenBySourceProfile(context, "test", &test)
	assert.NotNil(t, err)

	paramMap := meta.UserParams{config.ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
		config.Mode:            &meta.UserParamValue{Value: string(meta.AkSk), HasParsed: true},
		config.AccessKey:       &meta.UserParamValue{Value: "testAk", HasParsed: true},
		config.SecretKey:       &meta.UserParamValue{Value: "testSk", HasParsed: true},
		config.Region:          &meta.UserParamValue{Value: "cn-north-1", HasParsed: true},
		config.SystemProjectId: &meta.UserParamValue{Value: "testProjectIdValueOfNormalLength", HasParsed: true}}

	configuration, err := createConfigureForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramMap[config.ProfileField].Value = "test01"
	err = config.ModifyConfiguration(configuration, "test01", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	context.Command.Conf.Configuration = configuration
	err = getAgTokenBySourceProfile(context, "test", &test)
	assert.NotNil(t, err)

	context.Command.Conf.CustomProfile = &config.Profile{AgencyDomainName: "test"}
	err = getAgTokenBySourceProfile(context, "test", &test)
	assert.NotNil(t, err)

	context.Command.Conf.CustomProfile.AgencyName = "test"
	context.Command.Conf.CustomProfile.AgencyDomainId = "test"
	err = getAgTokenBySourceProfile(context, "test", &test)
	assert.NotNil(t, err)

	context.AuthParams[config.AgDomainName] = &test
	err = getAgTokenBySourceProfile(context, "test", &test)
	assert.NotNil(t, err)
}

func TestGetAgTokenByAkSk(t *testing.T) {
	context := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	test := meta.UserParamValue{Value: "test", HasParsed: true}
	err := getAgTokenByAkSk(context, &test)
	assert.NotNil(t, err)

	context.AuthParams[config.AccessKey] = &test
	context.AuthParams[config.SecretKey] = &test
	err = getAgTokenByAkSk(context, &test)
	assert.NotNil(t, err)
}

func TestGetAgTokenByAccount(t *testing.T) {
	context := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	test := meta.UserParamValue{Value: "test", HasParsed: true}
	err := getAgTokenByAccount(context, &test)
	assert.NotNil(t, err)

	context.AuthParams[config.UserName] = &test
	context.AuthParams[config.Password] = &test
	context.AuthParams[config.Domain] = &test
	err = getAgTokenByAccount(context, &test)
	assert.NotNil(t, err)
}

func TestGetAgTokenByToken(t *testing.T) {
	context := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	test := meta.UserParamValue{Value: "test", HasParsed: true}
	err := getAgTokenByToken(context, &test)
	assert.NotNil(t, err)

	context.AuthParams[config.XAuthToken] = &test
	context.Command.Profile.Region = "cn-north-7"
	err = getAgTokenByToken(context, &test)
	assert.NotNil(t, err)
}

func TestGetAgTokenByProfile(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr,
		Language: util.LangCn, Configuration: &config.Configuration{}}, &config.Profile{})
	test := meta.UserParamValue{Value: "test", HasParsed: true}
	err := getAgTokenByProfile(ctx, &test)
	assert.NotNil(t, err)

	paramMap := meta.UserParams{
		config.ProfileField:  &test,
		config.Mode:          &meta.UserParamValue{Value: string(meta.Agency), HasParsed: true},
		config.SourceProfile: &meta.UserParamValue{Value: "test01", HasParsed: true},
		config.AgName:        &test,
		config.AgDomainName:  &test,
	}
	configuration, err := createConfigureForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Conf.Configuration = configuration
	err = getAgTokenByProfile(ctx, &test)
	assert.NotNil(t, err)

	ctx.Options[config.ProfileField] = &test
	err = getAgTokenByProfile(ctx, &test)
	assert.NotNil(t, err)

	ctx.Command.Conf.CustomProfile = &config.Profile{}
	err = getAgTokenByProfile(ctx, &test)
	assert.NotNil(t, err)

	ctx.Command.Conf.CustomProfile.SourceProfile = "test01"
	err = getAgTokenByProfile(ctx, &test)
	assert.NotNil(t, err)
}

func TestChangeAgProfileToTokenProfile(t *testing.T) {
	cliContext := prepareContextForAgProfileTest()
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	cliContext.Command.Conf.CustomProfile = &config.Profile{ProfileName: "testAg", Region: "cn-north-7",
		AgencyDomainId: "testDomainIdValueForNormalLength", AgencyName: "TEST", SourceProfile: "testTK"}
	cliContext.Command.Profile = cliContext.Command.Conf.CustomProfile
	err := changeAgProfileToTokenProfile(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_PROFILE_INVALID_ERROR, "testAg", util.CliShortName, "testAg")))

	cliContext.Command.Conf.CustomProfile.AuthMode = meta.Agency
	err = changeAgProfileToTokenProfile(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testTK")))

	paramMap := meta.UserParams{
		config.ProfileField:    &meta.UserParamValue{Value: "testTK", HasParsed: true},
		config.Mode:            &meta.UserParamValue{Value: string(meta.XAuthToken), HasParsed: true},
		config.XAuthToken:      &meta.UserParamValue{Value: "test", HasParsed: true},
		config.SystemProjectId: &meta.UserParamValue{Value: "testProjectIdValueOfNormalLength", HasParsed: true},
	}
	configuration, err := config.CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = config.ModifyConfiguration(configuration, "testTK", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	cliContext.Command.Conf.Configuration = configuration
	cliContext.Command.Conf.CustomProfile.AgencyDomainName = "test"
	err = changeAgProfileToTokenProfile(cliContext, regionValue)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, util.NullString))
}

func TestBuildGlobalScopeForAgToken(t *testing.T) {
	params := meta.UserParams{
		config.AgDomainId:   &meta.UserParamValue{Value: "testA", HasParsed: true},
		config.AgDomainName: &meta.UserParamValue{Value: "testB", HasParsed: true},
	}
	targetParams := meta.UserParams{}
	buildGlobalScopeForAgToken(params, targetParams)
	assert.Len(t, targetParams, 2)
}
