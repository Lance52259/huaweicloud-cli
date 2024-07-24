// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package sso

import (
	"errors"
	"fmt"
	"github.com/AlecAivazis/survey/v2"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"testing"
	"time"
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

func TestGetSsoAuth_Config_Not_Exist_Error(t *testing.T) {
	conf := &config.Conf{GetErr: errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	GetSsoAuth(conf, nil)
	assert.NotNil(t, conf.Configuration)
	assert.Equal(t, util.TrueStr, conf.Configuration.Warning)
	assert.Equal(t, util.FalseStr, conf.Configuration.Offline)
	assert.Equal(t, util.FalseStr, conf.Configuration.AgreePrivacy)
	assert.Len(t, conf.Configuration.Crypter, 32)
	assert.Len(t, conf.Configuration.Nonce, 32)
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
	cryptStr, nonceStr, err := util.CreateKeyAndNonceByDea(util.GMDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf.Configuration.Nonce = nonceStr
	conf.Configuration.Crypter = cryptStr
	conf.Configuration.LocalDea = util.GMDea
	GetSsoAuth(conf, nil)
	assert.Len(t, conf.Configuration.Crypter, 16)
	assert.Len(t, conf.Configuration.Nonce, 32)
	assert.Equal(t, util.NullString, conf.Configuration.CryptKey)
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
		StsToken:          &config.StsToken{AccessKeyId: "ak", SecretAccessKey: "sk", SecurityToken: "st", ExpiresAt: fmt.Sprint(now + 600)},
		AccessTokenResult: &config.AccessTokenResult{AccessToken: "st", ExpiresAt: "test"}}
	err = GetStsTokenBySso(conf, &p)
	assert.Nil(t, err)

	p.SsoAuth.StsToken.ExpiresAt = fmt.Sprint(now - 600)
	err = GetStsTokenBySso(conf, &p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_NO_SSO_LOGIN_ERROR, p.ProfileName, util.CliShortName, p.ProfileName)))

	p.SsoAuth = &config.SsoAuth{AccessTokenResult: &config.AccessTokenResult{AccessToken: "test_access_token", ExpiresAt: fmt.Sprint(now - 600)}}
	err = GetStsTokenBySso(conf, &p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_SSO_LOGIN_EXPIRED_ERROR, util.CliShortName, p.ProfileName)))

	err = p.SetAccessTokenResult(&config.AccessTokenResult{AccessToken: "test_access_token", ExpiresAt: fmt.Sprint(now + 600)})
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
