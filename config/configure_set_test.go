// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"testing"
)

func TestSetLanguage(t *testing.T) {
	conf := configuration{}
	conf.setLanguage(util.LangEn)
	assert.Equal(t, util.LangEn, conf.Language)
}

func TestSetOffline(t *testing.T) {
	conf := configuration{}
	conf.setOffline(util.TrueStr)
	assert.Equal(t, util.TrueStr, conf.Offline)
}

func TestSetCurrentProfile(t *testing.T) {
	conf := configuration{}
	conf.setCurrentProfile(DefaultStr)
	assert.Equal(t, DefaultStr, conf.CurrentProfile)
}

func TestSetAgreePrivacy_configure(t *testing.T) {
	conf := configuration{AgreePrivacy: util.TrueStr}
	conf.setAgreePrivacy(util.FalseStr)
	assert.Equal(t, util.FalseStr, conf.AgreePrivacy)
	conf.setAgreePrivacy(util.TrueStr)
	assert.Equal(t, util.TrueStr, conf.AgreePrivacy)
}

func TestSetWarning(t *testing.T) {
	conf := configuration{Warning: util.TrueStr}
	conf.setWarning(util.FalseStr)
	assert.Equal(t, util.FalseStr, conf.Warning)
	conf.setWarning(util.TrueStr)
	assert.Equal(t, util.TrueStr, conf.Warning)
}

func TestAutoSetMode(t *testing.T) {
	paramMap := common.InputParams{}
	autoSetMode(paramMap, common.Agency)
	assert.Len(t, paramMap, 1)
	assert.Equal(t, string(common.Agency), paramMap[ModeParam].Value)

	autoSetMode(paramMap, common.AkSk)
	assert.Len(t, paramMap, 1)
	assert.Equal(t, string(common.Agency), paramMap[ModeParam].Value)
}

func TestSetAuthParam(t *testing.T) {
	var testParams common.InputParams
	for _, dea := range util.GetSupportDea() {
		testParams = common.InputParams{
			AgDomainId:      &common.InputParam{Value: "test", HasParsed: true},
			AgDomainName:    &common.InputParam{Value: "test", HasParsed: true},
			AgName:          &common.InputParam{Value: "test", HasParsed: true},
			SourceProfile:   &common.InputParam{Value: "test", HasParsed: true},
			XAuthTokenParam: &common.InputParam{Value: "test", HasParsed: true},
		}
		testProfile := &Profile{}
		err := testProfile.SetKeyAndNonceByDea(dea)
		if err != nil {
			return
		}
		err = setAuthParam(testParams, testProfile)
		assert.Nil(t, err)

		testParams = common.InputParams{
			AccessKeyOldParam: &common.InputParam{Value: "test", HasParsed: true},
			SecretKeyOldParam: &common.InputParam{Value: "test", HasParsed: true},
			ProfileOldParam:   &common.InputParam{Value: "test", HasParsed: true},
		}
		err = setAuthParam(testParams, testProfile)
		assert.Nil(t, err)
	}
}

func TestSetSsoAuthParam(t *testing.T) {
	testParam := common.InputParams{
		SsoStartUrl: &common.InputParam{Value: "test_sso_start_url", HasParsed: true},
		SsoRegion:   &common.InputParam{Value: "test_sso_region", HasParsed: true},
	}
	ssoProfile := &Profile{
		SsoAuth:  &SsoAuth{AgencyUrn: "test_agency_urn"},
		SsoParam: &SsoParam{StartUrl: "test_sso_start_url", SsoRegion: "test_sso_region"},
	}

	setSsoAuthParam(testParam, ssoProfile)
	assert.Equal(t, "test_sso_start_url", ssoProfile.SsoParam.StartUrl)
	assert.Equal(t, "test_sso_region", ssoProfile.SsoParam.SsoRegion)
	assert.NotNil(t, ssoProfile.SsoAuth)

	ssoProfile.SsoParam = nil
	setSsoAuthParam(testParam, ssoProfile)
	assert.Equal(t, "test_sso_start_url", ssoProfile.SsoParam.StartUrl)
	assert.Equal(t, "test_sso_region", ssoProfile.SsoParam.SsoRegion)
	assert.Empty(t, ssoProfile.SsoAuth)
}

func TestIsSsoParamChange(t *testing.T) {
	ssoProfile := &Profile{}
	testParam := common.InputParams{}
	assert.False(t, isSsoParamChange(ssoProfile, testParam))

	testParam = common.InputParams{
		SsoStartUrl: &common.InputParam{Value: "test_sso_start_url", HasParsed: true},
		SsoRegion:   &common.InputParam{Value: "test_sso_region", HasParsed: true},
	}
	assert.True(t, isSsoParamChange(ssoProfile, testParam))

	ssoProfile.SsoParam = &SsoParam{StartUrl: "test_sso_start_url"}
	assert.True(t, isSsoParamChange(ssoProfile, testParam))

	ssoProfile.SsoParam = &SsoParam{SsoRegion: "test_sso_region"}
	assert.True(t, isSsoParamChange(ssoProfile, testParam))

	ssoProfile.SsoParam = &SsoParam{StartUrl: "test_sso_start_url", SsoRegion: "test_sso_region"}
	assert.False(t, isSsoParamChange(ssoProfile, testParam))
}

func TestSetAgAuthParam(t *testing.T) {
	testParam := common.InputParams{
		AgDomainId:    &common.InputParam{Value: "test", HasParsed: true},
		AgDomainName:  &common.InputParam{Value: "test", HasParsed: true},
		AgName:        &common.InputParam{Value: "test", HasParsed: true},
		SourceProfile: &common.InputParam{Value: "test", HasParsed: true},
	}
	agProfile := &Profile{}
	setAgAuthParam(testParam, agProfile)
	for _, value := range []string{agProfile.AgencyDomainId, agProfile.AgencyDomainName, agProfile.AgencyName, agProfile.SourceProfile} {
		assert.Equal(t, "test", value)
	}
}

func TestSetAKSKAuthParam(t *testing.T) {
	var testParam common.InputParams
	for _, dea := range util.GetSupportDea() {
		testParam = common.InputParams{
			AccessKeyParam:     &common.InputParam{Value: "test", HasParsed: true},
			SecretKeyParam:     &common.InputParam{Value: "test", HasParsed: true},
			SecurityTokenParam: &common.InputParam{Value: "test", HasParsed: true},
		}
		akSkProfile := &Profile{}
		err := akSkProfile.SetKeyAndNonceByDea(dea)
		if err != nil {
			return
		}
		err = SetAKSKAuthParam(testParam, akSkProfile)
		assert.Nil(t, err)
		aK, err := akSkProfile.getAK()
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Equal(t, "test", string(aK))
		delete(testParam, AccessKeyParam)
		delete(testParam, SecretKeyParam)
		testParam[SecurityTokenParam] = &common.InputParam{Value: "test1", HasParsed: true}
		err = SetAKSKAuthParam(testParam, akSkProfile)
		assert.Nil(t, err)
		sT, err := akSkProfile.getSecToken()
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Equal(t, "test", string(sT))
	}
}

func TestCheckNewSet_Sso(t *testing.T) {
	paramMap := common.InputParams{SsoStartUrl: &common.InputParam{Value: "test", HasParsed: true}}
	err := checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, SsoStartUrl+util.Comma+SsoRegion)))

	paramMap[SsoRegion] = &common.InputParam{Value: "test", HasParsed: true}
	err = checkNewSet(paramMap)
	assert.Nil(t, err)

	paramMap = common.InputParams{
		AgDomainId:   &common.InputParam{Value: "test_ag_domain_id", HasParsed: true},
		AgName:       &common.InputParam{Value: "test_ag_name", HasParsed: true},
		ModeOldParam: &common.InputParam{Value: string(common.Sso), HasParsed: true}}
	err = checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(common.Sso), SsoStartUrl+util.Comma+SsoRegion)))
}

func TestCheckNewSet(t *testing.T) {
	paramMap := common.InputParams{}
	util.EqualError(t, checkNewSet(paramMap), fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_OR_TOKEN_MUST_ERROR,
		util.BracketJoined([]string{string(common.AkSk)}))))

	paramMap[AgDomainId] = &common.InputParam{Value: "testDomainIdValueForNormalLength", HasParsed: true}
	util.EqualError(t, checkNewSet(paramMap), fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName)))

	paramMap[AgName] = &common.InputParam{Value: "test", HasParsed: true}
	paramMap[SourceProfile] = &common.InputParam{Value: "test", HasParsed: true}
	assert.Nil(t, checkNewSet(paramMap))
	assert.Equal(t, string(common.Agency), paramMap[ModeParam].Value)

	delete(paramMap, ModeParam)
	delete(paramMap, AgDomainId)
	delete(paramMap, AgName)
	delete(paramMap, SourceProfile)
	paramMap[ModeOldParam] = &common.InputParam{Value: string(common.Agency), HasParsed: true}
	util.EqualError(t, checkNewSet(paramMap), fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		string(common.Agency), AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile)))

	delete(paramMap, ModeOldParam)
	paramMap[AccessKeyParam] = &common.InputParam{Value: "TestAK", HasParsed: true}
	util.EqualError(t, checkNewSet(paramMap), fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		AccessKeyParam+util.Comma+SecretKeyParam)))

	paramMap[SecretKeyParam] = &common.InputParam{Value: "TestSK", HasParsed: true}
	assert.Nil(t, checkNewSet(paramMap))
	assert.Equal(t, string(common.AkSk), paramMap[ModeParam].Value)

	delete(paramMap, ModeParam)
	delete(paramMap, AccessKeyParam)
	delete(paramMap, SecretKeyParam)
	paramMap[ModeOldParam] = &common.InputParam{Value: string(common.AkSk), HasParsed: true}
	util.EqualError(t, checkNewSet(paramMap), fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		string(common.AkSk), AccessKeyParam+util.Comma+SecretKeyParam)))

	delete(paramMap, ModeOldParam)
	paramMap[XAuthTokenParam] = &common.InputParam{Value: "TestToken", HasParsed: true}
	assert.Nil(t, checkNewSet(paramMap))
	assert.Equal(t, string(common.XAuthToken), paramMap[ModeParam].Value)

	delete(paramMap, XAuthTokenParam)
	util.EqualError(t, checkNewSet(paramMap), fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		string(common.XAuthToken), XAuthTokenParam)))

	paramMap = common.InputParams{ModeParam: &common.InputParam{Value: string(common.EcsAgency), HasParsed: true}}
	assert.Nil(t, checkNewSet(paramMap))
	assert.Equal(t, string(common.EcsAgency), paramMap[ModeParam].Value)
}

func TestModifyAndSaveConfiguration(t *testing.T) {
	conf, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	conf.CurrentProfile = "test"
	inputParams := buildConfigParamMap()
	inputParams[LangOldParam] = &common.InputParam{Value: util.LangEn}
	err = ModifyAndSaveConfiguration(conf, util.NullString, inputParams)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer util.RemovePath(common.ConfigPath, common.RootFolderPath, common.CipherFilePath)

	inputParams[LangOldParam] = &common.InputParam{Value: util.LangCn}
	inputParams[ModeOldParam] = &common.InputParam{Value: "test"}
	err = ModifyAndSaveConfiguration(conf, DefaultStr, inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, ModeOldParam, util.BracketJoined(GetShowModeList()))))

	inputParams[AgName] = &common.InputParam{Value: "test"}
	err = ModifyProfile(conf, DefaultStr, inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName)))
	delete(inputParams, LangOldParam)
	delete(inputParams, AgName)
	inputParams[ModeOldParam] = &common.InputParam{Value: string(common.AkSk), HasParsed: true}
}

func TestSetLangByInputParam(t *testing.T) {
	c := &configuration{}
	paramMap := common.InputParams{LangParam: &common.InputParam{Value: util.LangCn, HasParsed: true}}
	c.setLangByInputParam(paramMap)
	assert.Equal(t, util.LangCn, c.Language)
	assert.Len(t, paramMap, 0)
	c = &configuration{}
	c.setLangByInputParam(paramMap)
	assert.Equal(t, util.NullString, c.Language)
}

func TestSetOfflineByInputParam(t *testing.T) {
	c := &configuration{}
	paramMap := common.InputParams{OfflineParam: &common.InputParam{Value: util.FalseStr}}
	c.setOfflineByInputParam(paramMap)
	assert.Equal(t, util.FalseStr, c.Offline)
	assert.Len(t, paramMap, 0)

	c = &configuration{}
	c.setOfflineByInputParam(paramMap)
	assert.Equal(t, util.NullString, c.Offline)
}

func TestSetAgreeByInputParam(t *testing.T) {
	c := &configuration{}
	paramMap := common.InputParams{AgreePrivacyStatement: &common.InputParam{Value: util.FalseStr}}
	c.setAgreeByInputParam(paramMap)
	assert.Equal(t, util.FalseStr, c.AgreePrivacy)
	assert.Len(t, paramMap, 0)

	c = &configuration{}
	c.setAgreeByInputParam(paramMap)
	assert.Equal(t, util.NullString, c.AgreePrivacy)
}

func TestSetWarningByInputParam(t *testing.T) {
	c := &configuration{}
	paramMap := common.InputParams{WarningParam: &common.InputParam{Value: util.FalseStr}}
	c.setWarningByInputParam(paramMap)
	assert.Equal(t, util.FalseStr, c.Warning)
	assert.Len(t, paramMap, 0)

	c = &configuration{}
	c.setWarningByInputParam(paramMap)
	assert.Equal(t, util.NullString, c.Warning)
}

func TestSetProfileValue(t *testing.T) {
	config, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	profile := Profile{config: config, AccessKeyId: "ak"}
	err = setProfileValue(common.InputParams{ModeOldParam: &common.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, ModeOldParam,
		util.BracketJoined(GetShowModeList()))))

	err = setProfileValue(common.InputParams{AccessKeyOldParam: &common.InputParam{Value: "test"}, SecretKeyOldParam: &common.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR,
		AccessKeyParam, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName)))))

	err = setProfileValue(common.InputParams{RetryCountOldParam: &common.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR,
		RetryCountOldParam, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))

	err = setProfileValue(common.InputParams{SkipSecureVerify: &common.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		SkipSecureVerify, util.BracketJoined(BoolValueList))))

	err = setProfileValue(common.InputParams{ReadTimeoutOldParam: &common.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, ReadTimeoutOldParam)))

	err = setProfileValue(common.InputParams{ConnectTimeoutOldParam: &common.InputParam{Value: "test"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, ConnectTimeoutOldParam)))

	err = setProfileValue(common.InputParams{ProjectIdOldParam: &common.InputParam{Value: "forTestTooLongProjectIdOrDomainId"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR,
		ProjectIdOldParam, util.GetSupportUrl(util.AuthSupport))))

	err = setProfileValue(common.InputParams{DomainIdOldParam: &common.InputParam{Value: "forTestTooLongProjectIdOrDomainId"}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_NOT_AKSK_DOMAINID_ERROR,
		DomainIdOldParam, string(profile.AuthMode))))

	err = setProfileValue(common.InputParams{DomainIdOldParam: &common.InputParam{Value: "forTestTooLongProjectIdOrDomainId"},
		ModeOldParam: &common.InputParam{Value: string(common.AkSk)}}, &profile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR,
		DomainIdOldParam, util.GetSupportUrl(util.AuthSupport))))

	profile.AccessKeyId = util.NullString
	err = setProfileValue(buildConfigParamMap(), &profile)
	assert.Nil(t, err)

	profile.AccessKeyId = util.NullString
	err = setProfileValue(common.InputParams{SsoStartUrl: &common.InputParam{Value: "test_start_url"},
		SsoRegion: &common.InputParam{Value: "test_sso_region"}}, &profile)
	assert.Nil(t, err)
}

func TestCreateConfigureByParam(t *testing.T) {
	tempStation := util.Station
	util.Station = "cn"
	c, err := createConfigureByParam(common.InputParams{})
	assert.Nil(t, err)
	assert.NotNil(t, c)

	inputParam := common.InputParams{LocalDea: &common.InputParam{Value: util.UnknownDea.String(), HasParsed: true}}
	c, err = createConfigureByParam(inputParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, LocalDea, util.BracketJoined(util.GetDeaList()))))

	inputParam = common.InputParams{LocalDea: &common.InputParam{Value: util.IntlDea.String(), HasParsed: true}}
	c, err = createConfigureByParam(inputParam)
	assert.Nil(t, err)
	assert.Equal(t, util.IntlDea, c.LocalDea)

	inputParam = common.InputParams{LocalDea: &common.InputParam{Value: util.GMDea.String(), HasParsed: true}}
	c, err = createConfigureByParam(inputParam)
	assert.Nil(t, err)
	assert.Equal(t, util.GMDea, c.LocalDea)

	util.Station = "g42"
	c, err = createConfigureByParam(inputParam)
	assert.Nil(t, err)
	assert.Equal(t, util.IntlDea, c.LocalDea)
	util.Station = tempStation
}

func TestSetDeaByInputParam(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramMap := common.InputParams{LocalDea: &common.InputParam{Value: util.GMDea.String(), HasParsed: true}}
	tempStation := util.Station
	util.Station = "g42"
	err = c.setDeaByInputParam(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, LocalDea))))

	util.Station = "cn"
	err = c.setDeaByInputParam(paramMap)
	assert.Nil(t, err)
	assert.Equal(t, util.GMDea, c.LocalDea)
	assert.Len(t, paramMap, 0)

	err = c.setDeaByInputParam(paramMap)
	assert.Nil(t, err)
	assert.Equal(t, util.GMDea, c.LocalDea)
	util.Station = tempStation
}
