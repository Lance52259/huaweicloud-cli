// Copyright (c) Huawei Technologies Co., Ltd. 2021-2024. All rights reserved.
package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"strconv"
	"testing"
	"time"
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
		err := testProfile.SetKeyAndNonceByDea(dea, util.TrueStr)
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

func TestSetSsoAuthParam_SsoAuth_Is_Null(t *testing.T) {
	testParam := common.InputParams{
		SsoStartUrl: &common.InputParam{Value: "test_sso_start_url", HasParsed: true},
		SsoRegion:   &common.InputParam{Value: "test_sso_region", HasParsed: true},
	}
	ssoProfile := &Profile{
		SsoAuth:  &SsoAuth{},
		SsoParam: &SsoParam{},
	}

	setSsoAuthParam(testParam, ssoProfile)
	assert.Equal(t, "test_sso_start_url", ssoProfile.SsoParam.StartUrl)
	assert.Equal(t, "test_sso_region", ssoProfile.SsoParam.SsoRegion)
	assert.Nil(t, ssoProfile.SsoAuth)
}

func TestSetSsoAuthParam_SsoAuth_Is_Not_Null_And_Param_Not_Same(t *testing.T) {
	testParam := common.InputParams{
		SsoStartUrl: &common.InputParam{Value: "test_sso_start_url", HasParsed: true},
		SsoRegion:   &common.InputParam{Value: "test_sso_region", HasParsed: true},
	}
	ssoProfile := &Profile{
		SsoAuth: &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: "test"},
			ClientIdAndSecret: &ClientIdAndSecret{
				ClientId:     "test",
				ClientSecret: "test",
				ExpiresAt:    strconv.Itoa(int(time.Now().Unix() + 600))},
			AccountId: "test", AgencyUrn: "test"},
		SsoParam: &SsoParam{StartUrl: "test_old_sso_start_url", SsoRegion: "test_old_sso_region"},
	}

	setSsoAuthParam(testParam, ssoProfile)
	assert.Equal(t, "test_sso_start_url", ssoProfile.SsoParam.StartUrl)
	assert.Equal(t, "test_sso_region", ssoProfile.SsoParam.SsoRegion)
	assert.Nil(t, ssoProfile.SsoAuth.AccessTokenResult)
	assert.NotNil(t, ssoProfile.SsoAuth.ClientIdAndSecret)
	assert.Equal(t, util.NullString, ssoProfile.SsoAuth.AccountId)
	assert.Equal(t, util.NullString, ssoProfile.SsoAuth.AgencyUrn)
}

func TestSetSsoAuthParam_SsoAuth_Is_Not_Null_And_Param_Same(t *testing.T) {
	testParam := common.InputParams{
		SsoStartUrl: &common.InputParam{Value: "test_sso_start_url", HasParsed: true},
		SsoRegion:   &common.InputParam{Value: "test_sso_region", HasParsed: true},
	}
	ssoProfile := &Profile{
		SsoAuth: &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: "test"},
			ClientIdAndSecret: &ClientIdAndSecret{
				ClientId:     "testClientId",
				ClientSecret: "testClientSecret",
				ExpiresAt:    strconv.Itoa(int(time.Now().Unix() + 600))},
			AccountId: "testAccountId", AgencyUrn: "testAgencyUrn"},
		SsoParam: &SsoParam{StartUrl: "test_sso_start_url", SsoRegion: "test_sso_region"},
	}

	setSsoAuthParam(testParam, ssoProfile)
	assert.Equal(t, "test_sso_start_url", ssoProfile.SsoParam.StartUrl)
	assert.Equal(t, "test_sso_region", ssoProfile.SsoParam.SsoRegion)
	assert.NotNil(t, ssoProfile.SsoAuth.AccessTokenResult)
	assert.NotNil(t, ssoProfile.SsoAuth.ClientIdAndSecret)
	assert.Equal(t, "testAccountId", ssoProfile.SsoAuth.AccountId)
	assert.Equal(t, "testAgencyUrn", ssoProfile.SsoAuth.AgencyUrn)
}

func TestSetSsoAuthParam_Account_Name_Param_Not_Same(t *testing.T) {
	testParam := common.InputParams{
		SsoAccountName: &common.InputParam{Value: "test_account_name", HasParsed: true},
	}
	ssoProfile := &Profile{
		SsoAuth: &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: "test"},
			AccountId: "testAccountId", AgencyUrn: "testAgencyUrn"},
		SsoParam: &SsoParam{StartUrl: "test_sso_start_url", SsoRegion: "test_sso_region"},
	}

	setSsoAuthParam(testParam, ssoProfile)
	assert.Equal(t, "test_account_name", ssoProfile.SsoParam.AccountName)
	assert.NotNil(t, ssoProfile.SsoAuth.AccessTokenResult)
	assert.Equal(t, util.NullString, ssoProfile.SsoAuth.AccountId)
	assert.Equal(t, util.NullString, ssoProfile.SsoAuth.AgencyUrn)
}

func TestSetSsoAuthParam_Permission_Set_Name_Param_Not_Same(t *testing.T) {
	testParam := common.InputParams{
		SsoAccountName:       &common.InputParam{Value: "test_account_name", HasParsed: true},
		SsoPermissionSetName: &common.InputParam{Value: "test_permission_set_name", HasParsed: true},
	}
	ssoProfile := &Profile{
		SsoAuth: &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: "test"},
			AccountId: "testAccountId", AgencyUrn: "testAgencyUrn"},
		SsoParam: &SsoParam{StartUrl: "test_sso_start_url", SsoRegion: "test_sso_region",
			AccountName: "test_account_name"},
	}

	setSsoAuthParam(testParam, ssoProfile)
	assert.Equal(t, "test_account_name", ssoProfile.SsoParam.AccountName)
	assert.NotNil(t, ssoProfile.SsoAuth.AccessTokenResult)
	assert.Equal(t, "testAccountId", ssoProfile.SsoAuth.AccountId)
	assert.Equal(t, util.NullString, ssoProfile.SsoAuth.AgencyUrn)
}

func TestIsSsoParamChange_No_Param_Change_And_Sso_Profile_Nil(t *testing.T) {
	ssoProfile := &Profile{}
	testParam := common.InputParams{}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.False(t, loginParam)
	assert.False(t, accountName)
	assert.False(t, permissionSetName)
}

func TestIsSsoParamChange_Login_Param_Change_And_Sso_Profile_Nil(t *testing.T) {
	ssoProfile := &Profile{}
	testParam := common.InputParams{
		SsoStartUrl: &common.InputParam{Value: "test_sso_start_url", HasParsed: true},
		SsoRegion:   &common.InputParam{Value: "test_sso_region", HasParsed: true},
	}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.True(t, loginParam)
	assert.False(t, accountName)
	assert.False(t, permissionSetName)
}

func TestIsSsoParamChange_All_Param_Change_And_Sso_Profile_Nil(t *testing.T) {
	ssoProfile := &Profile{}
	testParam := common.InputParams{
		SsoStartUrl:          &common.InputParam{Value: "test_sso_start_url", HasParsed: true},
		SsoRegion:            &common.InputParam{Value: "test_sso_region", HasParsed: true},
		SsoAccountName:       &common.InputParam{Value: "test_sso_account_name", HasParsed: true},
		SsoPermissionSetName: &common.InputParam{Value: "test_sso_permission_set_name", HasParsed: true},
	}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.True(t, loginParam)
	assert.True(t, accountName)
	assert.True(t, permissionSetName)
}

func TestIsSsoParamChange_Start_Url_Change_And_Has_Sso_Profile(t *testing.T) {
	ssoProfile := &Profile{SsoParam: &SsoParam{StartUrl: "test_old_sso_start_url"}}
	testParam := common.InputParams{
		SsoStartUrl: &common.InputParam{Value: "test_sso_start_url", HasParsed: true},
	}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.True(t, loginParam)
	assert.False(t, accountName)
	assert.False(t, permissionSetName)
}

func TestIsSsoParamChange_Sso_Regin_Change_And_Has_Sso_Profile(t *testing.T) {
	ssoProfile := &Profile{SsoParam: &SsoParam{SsoRegion: "test_old_sso_region"}}
	testParam := common.InputParams{
		SsoRegion: &common.InputParam{Value: "test_sso_region", HasParsed: true},
	}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.True(t, loginParam)
	assert.False(t, accountName)
	assert.False(t, permissionSetName)
}

func TestIsSsoParamChange_Account_Name_Param_Change_And_Has_Sso_Profile(t *testing.T) {
	ssoProfile := &Profile{SsoParam: &SsoParam{StartUrl: "test_sso_start_url", SsoRegion: "test_sso_region"}}
	testParam := common.InputParams{
		SsoStartUrl:    &common.InputParam{Value: "test_sso_start_url", HasParsed: true},
		SsoRegion:      &common.InputParam{Value: "test_sso_region", HasParsed: true},
		SsoAccountName: &common.InputParam{Value: "test_sso_account_name", HasParsed: true},
	}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.False(t, loginParam)
	assert.True(t, accountName)
	assert.False(t, permissionSetName)
}

func TestIsSsoParamChange_Permission_Set_Name_Param_Change_And_Has_Sso_Profile(t *testing.T) {
	ssoProfile := &Profile{SsoParam: &SsoParam{
		StartUrl: "test_sso_start_url", SsoRegion: "test_sso_region", AccountName: "test_sso_account_name"}}
	testParam := common.InputParams{
		SsoAccountName:       &common.InputParam{Value: "test_sso_account_name", HasParsed: true},
		SsoPermissionSetName: &common.InputParam{Value: "test_sso_permission_set_name", HasParsed: true},
	}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.False(t, loginParam)
	assert.False(t, accountName)
	assert.True(t, permissionSetName)
}

func TestIsSsoParamChange_Only_Permission_Set_Name_Param_No_Change_And_Has_Sso_Profile(t *testing.T) {
	ssoProfile := &Profile{SsoParam: &SsoParam{PermissionSetName: "test_old_sso_permission_set_name"}}
	testParam := common.InputParams{
		SsoPermissionSetName: &common.InputParam{Value: "test_sso_permission_set_name", HasParsed: true},
	}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.False(t, loginParam)
	assert.False(t, accountName)
	assert.True(t, permissionSetName)
}

func TestIsSsoParamChange_Permission_Set_Name_Param_No_Change_And_Has_Sso_Profile(t *testing.T) {
	ssoProfile := &Profile{SsoParam: &SsoParam{
		PermissionSetName: "test_sso_permission_set_name", AccountName: "test_sso_account_name"}}
	testParam := common.InputParams{
		SsoPermissionSetName: &common.InputParam{Value: "test_sso_permission_set_name", HasParsed: true},
	}
	loginParam, accountName, permissionSetName := isSsoParamChange(ssoProfile, testParam)
	assert.False(t, loginParam)
	assert.False(t, accountName)
	assert.False(t, permissionSetName)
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
		err := akSkProfile.SetKeyAndNonceByDea(dea, util.TrueStr)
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

func TestSetAuthEncryptByInputParam(t *testing.T) {
	c := &configuration{}
	assert.Equal(t, util.NullString, c.AuthEncrypt)
	paramMap := common.InputParams{AuthEncrypt: &common.InputParam{Value: util.TrueStr}}
	err := c.setAuthEncryptByInputParam(paramMap)
	assert.Nil(t, err)
	assert.Equal(t, util.TrueStr, c.AuthEncrypt)
	assert.Len(t, paramMap, 0)
}

func TestSetAuthEncryptByInputParam_NoParam(t *testing.T) {
	c := &configuration{}
	err := c.setAuthEncryptByInputParam(common.InputParams{})
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, c.AuthEncrypt)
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
