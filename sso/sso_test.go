// Copyright (c) Huawei Technologies Co., Ltd. 2023-2025. All rights reserved.
package sso

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/AlecAivazis/survey/v2"
	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
)

func TestBuildSsoEndpointWithRegion(t *testing.T) {
	identityCenterUrl = "oidc.%s.myhuaweicloud.com"
	buildSsoEndpointWithRegion("test_region")
	assert.Equal(t, "oidc.test_region.myhuaweicloud.com", identityCenterRegionUrl)
	identityCenterUrl = util.NullString
	identityCenterRegionUrl = util.NullString
}

func TestGetSsoAuth_Other_GetErr(t *testing.T) {
	conf := &config.Conf{GetErr: errors.New("error test")}
	GetSsoAuth(conf, nil)
	assert.Nil(t, conf.Configuration)
	assert.Nil(t, conf.CustomProfile)
}

func TestGetSsoAuth_Config_Not_Exist_Error_pcloud(t *testing.T) {
	util.Station = "pcloud"
	conf := &config.Conf{GetErr: errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	GetSsoAuth(conf, nil)
	assert.NotNil(t, conf.Configuration)
	assert.Equal(t, util.TrueStr, conf.Configuration.Warning)
	assert.Equal(t, util.FalseStr, conf.Configuration.Offline)
	assert.Equal(t, util.NullString, conf.Configuration.AgreePrivacy)
	assert.Nil(t, conf.CustomProfile)
	util.Station = "cn"
}

func TestGetSsoAuth_Config_Not_Exist_Error(t *testing.T) {
	conf := &config.Conf{GetErr: errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	GetSsoAuth(conf, nil)
	assert.NotNil(t, conf.Configuration)
	assert.Equal(t, util.TrueStr, conf.Configuration.Warning)
	assert.Equal(t, util.FalseStr, conf.Configuration.Offline)
	assert.Equal(t, util.FalseStr, conf.Configuration.AgreePrivacy)
	assert.Nil(t, conf.CustomProfile)
}

func TestGetSsoAuth_GetErr_And_Configuration_Is_Nil(t *testing.T) {
	conf := &config.Conf{GetErr: nil, Configuration: nil}
	GetSsoAuth(conf, nil)
	assert.Nil(t, conf.Configuration.Profiles)
	assert.Nil(t, conf.CustomProfile)
}

func TestGetSsoAuth_GetErr_Is_Nil_And_Configuration_Not_Nil(t *testing.T) {
	conf := &config.Conf{GetErr: nil, Configuration: nil}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	GetSsoAuth(conf, nil)
	assert.Nil(t, conf.Configuration.Profiles)
	assert.Nil(t, conf.CustomProfile)
}

func TestBuildAccountIdQue(t *testing.T) {
	accountIds := map[string]string{"accountId1": "user1"}
	accountIdQue := buildAccountIdQue(accountIds)
	expected := &survey.Select{
		Message: "Choose account name:",
		Options: []string{"accountId1"},
	}
	if assert.Len(t, accountIdQue, 1) {
		assert.Equal(t, "accountName", accountIdQue[0].Name)
		assert.Equal(t, expected, accountIdQue[0].Prompt)
	}
}

func TestBuildPermissionSetNameQue(t *testing.T) {
	permissionSetNames := map[string]string{"agencyUrn1": "permissionSetName1"}
	permissionSetQue := buildPermissionSetNameQue(permissionSetNames)
	expected := &survey.Select{
		Message: "Choose permission set name:",
		Options: []string{"agencyUrn1"},
	}
	if assert.Len(t, permissionSetQue, 1) {
		assert.Equal(t, "permissionSetName", permissionSetQue[0].Name)
		assert.Equal(t, expected, permissionSetQue[0].Prompt)
	}
}

func TestGetSsoToken(t *testing.T) {
	p := &config.Profile{
		ProfileName: "test",
		SsoAuth: &config.SsoAuth{
			ClientIdAndSecret: &config.ClientIdAndSecret{},
			AccessTokenResult: &config.AccessTokenResult{}},
	}
	err := getSsoToken(p)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	}
}

func TestGetStsTokenBySso(t *testing.T) {
	now := time.Now().Unix()
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}

	p, _ := conf.Configuration.GetProfile("test")
	p.AuthMode = common.AkSk
	err := GetStsTokenBySso(conf, &p)
	assert.Nil(t, err)

	p.AuthMode = common.Sso
	err = GetStsTokenBySso(conf, &p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_NO_SSO_LOGIN_ERROR, p.ProfileName, util.CliShortName, p.ProfileName)))

	p.SsoAuth = &config.SsoAuth{
		StsToken:          &config.StsToken{AccessKeyId: config.SecureBytes("ak"), SecretAccessKey: config.SecureBytes("sk"), SecurityToken: config.SecureBytes("st"), ExpiresAt: fmt.Sprint(now + 600)},
		AccessTokenResult: &config.AccessTokenResult{AccessToken: config.SecureBytes("st"), ExpiresAt: "test"}}
	err = GetStsTokenBySso(conf, &p)
	assert.Nil(t, err)

	p.SsoAuth.StsToken.ExpiresAt = fmt.Sprint(now - 600)
	err = GetStsTokenBySso(conf, &p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_NO_SSO_LOGIN_ERROR, p.ProfileName, util.CliShortName, p.ProfileName)))

	p.SsoAuth = &config.SsoAuth{AccessTokenResult: &config.AccessTokenResult{AccessToken: config.SecureBytes("test_access_token"), ExpiresAt: fmt.Sprint(now - 600)}}
	err = GetStsTokenBySso(conf, &p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_SSO_LOGIN_EXPIRED_ERROR, util.CliShortName, p.ProfileName)))

	err = p.SetAccessTokenResult(&config.AccessTokenResult{AccessToken: config.SecureBytes("test_access_token"), ExpiresAt: fmt.Sprint(now + 600)})
	p.SsoAuth.AccountId = "test_account_id"
	p.SsoAuth.AgencyUrn = "test_agency_urn"
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = GetStsTokenBySso(conf, &p)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	}

	p.ExpiresAt = fmt.Sprint(now - 600)
	err = GetStsTokenBySso(conf, &p)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	}
}

func TestGetStsTokenBySso_No_Account_Id_And_No_Account_Name(t *testing.T) {
	nowTime := time.Now().Unix()
	testConf := &config.Conf{}
	testConf.CreateConfiguration()
	assert.Nil(t, testConf.GetErr)
	if testConf.GetErr != nil {
		return
	}
	p, _ := testConf.Configuration.GetProfile("test")
	p.AuthMode = common.Sso
	err := p.SetAccessTokenResult(&config.AccessTokenResult{AccessToken: config.SecureBytes("test_access_token"), ExpiresAt: fmt.Sprint(nowTime + 600)})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = GetStsTokenBySso(testConf, &p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_NO_SSO_LOGIN_ERROR,
		p.ProfileName, util.CliShortName, p.ProfileName)))
}

func TestGetStsTokenBySso_No_Account_Id_Has_Account_Name(t *testing.T) {
	testConf := &config.Conf{}
	testConf.CreateConfiguration()
	assert.Nil(t, testConf.GetErr)
	if testConf.GetErr != nil {
		return
	}
	testProfile, _ := testConf.Configuration.GetProfile("test")
	testProfile.AuthMode = common.Sso
	err := testProfile.SetAccessTokenResult(&config.AccessTokenResult{
		AccessToken: config.SecureBytes("test_access_token"), ExpiresAt: fmt.Sprint(time.Now().Unix() + 600)})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	testProfile.SsoParam = &config.SsoParam{AccountName: "test_account_name"}
	err = GetStsTokenBySso(testConf, &testProfile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_SSO_PARAM_WRONG_ERROR,
		testProfile.ProfileName, "AccountName", testProfile.SsoParam.AccountName)))
}

func TestGetStsTokenBySso_No_Agency_Urn_And_No_Permission_Set_Name(t *testing.T) {
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	p, _ := conf.Configuration.GetProfile("test")
	p.AuthMode = common.Sso
	err := p.SetAccessTokenResult(&config.AccessTokenResult{
		AccessToken: config.SecureBytes("test_access_token"), ExpiresAt: fmt.Sprint(time.Now().Unix() + 600)})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.SsoAuth.AccountId = "test_account_id"
	err = GetStsTokenBySso(conf, &p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_NO_SSO_LOGIN_ERROR,
		p.ProfileName, util.CliShortName, p.ProfileName)))
}

func TestGetStsTokenBySso_No_Agency_Urn_Has_Permission_Set_Name(t *testing.T) {
	now := time.Now().Unix()
	testConf := &config.Conf{}
	testConf.CreateConfiguration()
	assert.Nil(t, testConf.GetErr)
	if testConf.GetErr != nil {
		return
	}
	p, _ := testConf.Configuration.GetProfile("test")
	p.AuthMode = common.Sso
	err := p.SetAccessTokenResult(&config.AccessTokenResult{AccessToken: config.SecureBytes("test_access_token"), ExpiresAt: fmt.Sprint(now + 600)})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.SsoAuth.AccountId = "test_account_id"
	p.SsoParam = &config.SsoParam{PermissionSetName: "test_permission_name"}
	err = GetStsTokenBySso(testConf, &p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_SSO_PARAM_WRONG_ERROR,
		p.ProfileName, "PermissionSetName", p.SsoParam.PermissionSetName)))
}

func TestValidateBrowserURL(t *testing.T) {
	assert.Nil(t, validateBrowserURL("https://myhuaweicloud.com/login.html#"))
	assert.Nil(t, validateBrowserURL("https://oidc.cn-north-7.myhuaweicloud.com/login.html?locale=zh#"))

	assert.NotNil(t, validateBrowserURL("http://myhuaweicloud.com"))
	assert.NotNil(t, validateBrowserURL("javascript:alert(1)"))
	assert.NotNil(t, validateBrowserURL(""))
	assert.NotNil(t, validateBrowserURL("https://"))
	assert.NotNil(t, validateBrowserURL("not-a-url"))
	assert.NotNil(t, validateBrowserURL("ftp://myhuaweicloud.com/file"))

	// url.Parse treats "x&calc.exe" as a valid host, so validation passes.
	// The primary defense against shell injection is rundll32 (not cmd /c start).
	assert.Nil(t, validateBrowserURL("https://x&calc.exe"))
}
