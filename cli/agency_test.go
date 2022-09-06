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

func TestBuildEcsAgencyProfile(t *testing.T) {
	profile, err := buildEcsAgencyProfile()
	assert.NotNil(t, err)
	assert.Empty(t, profile.AccessKeyId)
	assert.Empty(t, profile.SecretAccessKey)
}

func TestGetEcsAgencyTempAKSK(t *testing.T) {
	profile := &config.Profile{}
	err := getEcsAgencyTempAKSK(profile)
	assert.NotNil(t, err)
	assert.Empty(t, profile.AccessKeyId)
	assert.Empty(t, profile.SecretAccessKey)
}

func TestGetAgencyCredentialFromResponse(t *testing.T) {
	agencyProfile := &config.Profile{}
	responseBodyMap := map[string]interface{}{}
	err := getAgencyCredentialFromResponse(responseBodyMap, agencyProfile)
	assert.NotNil(t, err)

	responseBodyMap = map[string]interface{}{"credential": "2021-10-08T10:48:22.542000Z"}
	err = getAgencyCredentialFromResponse(responseBodyMap, agencyProfile)
	assert.NotNil(t, err)

	responseBodyMap = map[string]interface{}{"credential": map[string]interface{}{"expires_at": "2021-10-08T10:48:22.542000Z"}}
	err = getAgencyCredentialFromResponse(responseBodyMap, agencyProfile)
	assert.NotNil(t, err)

	responseBodyMap = map[string]interface{}{"credential": map[string]interface{}{"access": 123}}
	err = getAgencyCredentialFromResponse(responseBodyMap, agencyProfile)
	assert.NotNil(t, err)

	err = config.SetConfigKeyAndNonce(agencyProfile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	responseBodyMap = map[string]interface{}{
		"credential": map[string]interface{}{
			"access":        "TestAK",
			"secret":        "TestSK",
			"securitytoken": "TestSecurityToken"}}
	err = getAgencyCredentialFromResponse(responseBodyMap, agencyProfile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	accessKeyID, err := agencyProfile.GetEncryptAccessKeyId()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	secretKeyID, err := agencyProfile.GetEncryptSecretAccessKey()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	securityToken, err := agencyProfile.GetEncryptSecurityToken()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "TestAK", string(accessKeyID))
	assert.Equal(t, "TestSK", string(secretKeyID))
	assert.Equal(t, "TestSecurityToken", string(securityToken))
}

func TestCreateAndSetProfileByAgency(t *testing.T) {
	cliContext := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	cliContext.Command.HasProjectIdParam = true
	cliContext.Options = meta.UserParams{config.ProfileFieldWithCli: &meta.UserParamValue{Value: "test", HasParsed: true}}
	cliContext.AuthParams = meta.UserParams{
		config.AgencyDomainName: &meta.UserParamValue{Value: "test", HasParsed: true},
	}
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	err := createAndSetProfileByAgency(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, config.AgencyDomainId+util.RefSeparator+config.AgencyDomainName+util.Comma+config.AgencyName)))

	cliContext.AuthParams[config.AgencyName] = &meta.UserParamValue{Value: "test", HasParsed: true}
	cliContext.Options[config.ModeWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err = createAndSetProfileByAgency(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_MODE_CANNOT_DIFFERENT_WITH_OTHERS_ERROR, string(meta.Agency), config.ModeWithCli, string(meta.Agency))))
}

func TestCreateAndSetProfileByAgency_UserProfile(t *testing.T) {
	cliContext := prepareContextForAgencyProfileTest()
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	cliContext.Options[config.ProfileFieldWithCli] = &meta.UserParamValue{Value: "testA", HasParsed: true}
	cliContext.AuthParams[config.SourceProfile] = &meta.UserParamValue{Value: "createAndSetProfileByAgency", HasParsed: true}
	cliContext.AuthParams[config.UserNameWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err := createAndSetProfileByAgency(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_SPECIFY_WITH_OTHERS_ERROR)))

	delete(cliContext.AuthParams, config.UserNameWithCli)
	err = createAndSetProfileByAgency(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "createAndSetProfileByAgency")))
}

func TestCreateAndSetProfileByAgency_AKSK(t *testing.T) {
	cliContext := prepareContextForAgencyProfileTest()
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	cliContext.AuthParams[config.AccessKeyWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err := createAndSetProfileByAgency(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, config.AccessKeyWithCli+util.Comma+config.SecretKeyWithCli)))

	cliContext.AuthParams[config.SecretKeyWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err = createAndSetProfileByAgency(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionWithCli)))

	cliContext.Command.Profile.Region = "cn-north-7"
	err = createAndSetProfileByAgency(cliContext, regionValue)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "error")
	}
}

func TestCreateAndSetProfileByAgency_Account(t *testing.T) {
	cliContext := prepareContextForAgencyProfileTest()
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	cliContext.AuthParams[config.UserNameWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err := createAndSetProfileByAgency(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, config.UserNameWithCli+util.Comma+config.PasswordWithCli+util.Comma+config.DomainWithCli)))

	cliContext.AuthParams[config.PasswordWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	cliContext.AuthParams[config.DomainWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err = createAndSetProfileByAgency(cliContext, regionValue)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Unauthorized")
	}
}

func TestCreateAndSetProfileByAgency_Token(t *testing.T) {
	cliContext := prepareContextForAgencyProfileTest()
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	cliContext.Command.Profile.Region = "cn-north-7"
	cliContext.AuthParams[config.XAuthTokenWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err := createAndSetProfileByAgency(cliContext, regionValue)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "error")
	}
}

func TestCreateAndSetProfileByAgency_Profile(t *testing.T) {
	cliContext := prepareContextForAgencyProfileTest()
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	cliContext.Command.Profile.Region = "cn-north-7"
	cliContext.Command.Conf.CustomProfile = &config.Profile{SourceProfile: "testBB"}
	err := createAndSetProfileByAgency(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testBB")))
}

func TestBuildTempAgencyProfile(t *testing.T) {
	cliContext := prepareContextForAgencyProfileTest()
	err := buildTempAgencyProfile(cliContext)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	cliContext.Options[config.Mode] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err = buildTempAgencyProfile(cliContext)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithThreeParam(util.MSG_MODE_CANNOT_DIFFERENT_WITH_OTHERS_ERROR, string(meta.Agency), config.Mode, string(meta.Agency))))
	delete(cliContext.AuthParams, config.AgencyName)
	err = buildTempAgencyProfile(cliContext)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, config.AgencyDomainId+util.RefSeparator+config.AgencyDomainName+util.Comma+config.AgencyName)))
}

func TestGetAgencyToken(t *testing.T) {
	test := meta.UserParamValue{Value: "test", HasParsed: true}
	context := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn, Configuration: &config.Configuration{}}, &config.Profile{})
	err := getAgencyToken(context, &test)
	assert.NotNil(t, err)

	context.AuthParams[config.XAuthToken] = &test
	err = getAgencyToken(context, &test)
	assert.NotNil(t, err)

	context.AuthParams[config.UserName] = &test
	context.AuthParams[config.Password] = &test
	context.AuthParams[config.Domain] = &test
	err = getAgencyToken(context, &test)
	assert.NotNil(t, err)

	context.AuthParams[config.AccessKey] = &test
	context.AuthParams[config.SecretKey] = &test
	err = getAgencyToken(context, &test)
	assert.NotNil(t, err)

	context.AuthParams[config.SourceProfile] = &test
	err = getAgencyToken(context, &test)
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

func TestGetAgencyTokenBySourceProfile(t *testing.T) {
	context := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr,
		Language: util.LangCn, Configuration: &config.Configuration{}}, &config.Profile{})
	test := meta.UserParamValue{Value: "test", HasParsed: true}
	context.AuthParams[config.AccessKey] = &test
	err := getAgencyTokenBySourceProfile(context, "test01", &test)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_SPECIFY_WITH_OTHERS_ERROR)))
	delete(context.AuthParams, config.AccessKey)
	err = getAgencyTokenBySourceProfile(context, "test", &test)
	assert.NotNil(t, err)

	paramMap := meta.UserParams{config.ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
		config.Mode:            &meta.UserParamValue{Value: string(meta.AkSk), HasParsed: true},
		config.AccessKey:       &meta.UserParamValue{Value: "testAk", HasParsed: true},
		config.SecretKey:       &meta.UserParamValue{Value: "testSk", HasParsed: true},
		config.Region:          &meta.UserParamValue{Value: "cn-north-1", HasParsed: true},
		config.SystemProjectId: &meta.UserParamValue{Value: "testProjectIdxxxxxxxxxxxxxxxxxxx", HasParsed: true}}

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
	err = getAgencyTokenBySourceProfile(context, "test", &test)
	assert.NotNil(t, err)

	context.Command.Conf.CustomProfile = &config.Profile{AgencyDomainName: "test"}
	err = getAgencyTokenBySourceProfile(context, "test", &test)
	assert.NotNil(t, err)

	context.Command.Conf.CustomProfile.AgencyName = "test"
	context.Command.Conf.CustomProfile.AgencyDomainId = "test"
	err = getAgencyTokenBySourceProfile(context, "test", &test)
	assert.NotNil(t, err)

	context.AuthParams[config.AgencyDomainName] = &test
	err = getAgencyTokenBySourceProfile(context, "test", &test)
	assert.NotNil(t, err)
}

func TestGetAgencyTokenByAkSk(t *testing.T) {
	context := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	test := meta.UserParamValue{Value: "test", HasParsed: true}
	err := getAgencyTokenByAkSk(context, &test)
	assert.NotNil(t, err)

	context.AuthParams[config.AccessKey] = &test
	context.AuthParams[config.SecretKey] = &test
	err = getAgencyTokenByAkSk(context, &test)
	assert.NotNil(t, err)
}

func TestGetAgencyTokenByAccount(t *testing.T) {
	context := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	test := meta.UserParamValue{Value: "test", HasParsed: true}
	err := getAgencyTokenByAccount(context, &test)
	assert.NotNil(t, err)

	context.AuthParams[config.UserName] = &test
	context.AuthParams[config.Password] = &test
	context.AuthParams[config.Domain] = &test
	err = getAgencyTokenByAccount(context, &test)
	assert.NotNil(t, err)
}

func TestGetAgencyTokenByToken(t *testing.T) {
	context := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	test := meta.UserParamValue{Value: "test", HasParsed: true}
	err := getAgencyTokenByToken(context, &test)
	assert.NotNil(t, err)

	context.AuthParams[config.XAuthToken] = &test
	context.Command.Profile.Region = "cn-north-7"
	err = getAgencyTokenByToken(context, &test)
	assert.NotNil(t, err)
}

func TestGetAgencyTokenByProfile(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr,
		Language: util.LangCn, Configuration: &config.Configuration{}}, &config.Profile{})
	test := meta.UserParamValue{Value: "test", HasParsed: true}
	err := getAgencyTokenByProfile(ctx, &test)
	assert.NotNil(t, err)

	paramMap := meta.UserParams{
		config.ProfileField:     &test,
		config.Mode:             &meta.UserParamValue{Value: string(meta.Agency), HasParsed: true},
		config.SourceProfile:    &meta.UserParamValue{Value: "test01", HasParsed: true},
		config.AgencyName:       &test,
		config.AgencyDomainName: &test,
	}
	configuration, err := createConfigureForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Conf.Configuration = configuration
	err = getAgencyTokenByProfile(ctx, &test)
	assert.NotNil(t, err)

	ctx.Options[config.ProfileField] = &test
	err = getAgencyTokenByProfile(ctx, &test)
	assert.NotNil(t, err)

	ctx.Command.Conf.CustomProfile = &config.Profile{}
	err = getAgencyTokenByProfile(ctx, &test)
	assert.NotNil(t, err)

	ctx.Command.Conf.CustomProfile.SourceProfile = "test01"
	err = getAgencyTokenByProfile(ctx, &test)
	assert.NotNil(t, err)
}

func TestChangeAgencyProfileToTokenProfile(t *testing.T) {
	cliContext := prepareContextForAgencyProfileTest()
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	cliContext.Command.Conf.CustomProfile = &config.Profile{ProfileName: "agency", Region: "cn-north-7",
		AgencyDomainId: "domainIdxxxxxxxxxxxxxxxxxxxxx001", AgencyName: "TEST", SourceProfile: "testBB"}
	cliContext.Command.Profile = cliContext.Command.Conf.CustomProfile
	err := changeAgencyProfileToTokenProfile(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_PROFILE_INVALID_ERROR, "agency", util.CliShortName, "agency")))

	cliContext.Command.Conf.CustomProfile.AuthMode = meta.Agency
	err = changeAgencyProfileToTokenProfile(cliContext, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testBB")))

	paramMap := meta.UserParams{
		config.ProfileField:    &meta.UserParamValue{Value: "testBB", HasParsed: true},
		config.Mode:            &meta.UserParamValue{Value: string(meta.XAuthToken), HasParsed: true},
		config.XAuthToken:      &meta.UserParamValue{Value: "test", HasParsed: true},
		config.SystemProjectId: &meta.UserParamValue{Value: "projectIdxxxxxxxxxxxxxxxxxxxx001", HasParsed: true},
	}
	configuration, err := config.CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = config.ModifyConfiguration(configuration, "testBB", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	cliContext.Command.Conf.Configuration = configuration
	cliContext.Command.Conf.CustomProfile.AgencyDomainName = "test"
	err = changeAgencyProfileToTokenProfile(cliContext, regionValue)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "认证失败")
}

func TestBuildGlobalScopeForAgencyToken(t *testing.T) {
	authParams := meta.UserParams{
		config.AgencyDomainId:   &meta.UserParamValue{Value: "testA", HasParsed: true},
		config.AgencyDomainName: &meta.UserParamValue{Value: "testB", HasParsed: true},
	}
	targetParams := meta.UserParams{}
	buildGlobalScopeForAgencyToken(authParams, targetParams)
	assert.Len(t, targetParams, 2)
}
