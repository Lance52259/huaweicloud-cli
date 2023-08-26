// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package auth

import (
	"errors"
	"fmt"
	"github.com/AlecAivazis/survey/v2"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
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

func TestGetSsoAuth(t *testing.T) {
	c := &config.Conf{GetErr: errors.New("error test")}
	GetSsoAuth(c, nil)
	assert.Nil(t, c.Configuration)
	assert.Nil(t, c.CustomProfile)

	c.GetErr = errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	GetSsoAuth(c, nil)
	assert.NotNil(t, c.Configuration)
	assert.Equal(t, util.TrueStr, c.Configuration.Warning)
	assert.Equal(t, util.FalseStr, c.Configuration.Offline)
	assert.Equal(t, util.FalseStr, c.Configuration.AgreePrivacy)
	assert.Len(t, c.Configuration.Crypter, 32)
	assert.Len(t, c.Configuration.Nonce, 32)
	assert.Nil(t, c.CustomProfile)

	c.GetErr = nil
	c.Configuration = nil
	GetSsoAuth(c, nil)
	assert.Nil(t, c.Configuration.Profiles)
	assert.Nil(t, c.CustomProfile)

	gmConfiguration, err := config.CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	cryptStr, nonceStr, err := util.CreateKeyAndNonceByDea(util.GMDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	gmConfiguration.Nonce = nonceStr
	gmConfiguration.Crypter = cryptStr
	gmConfiguration.LocalDea = util.GMDea
	c.Configuration = gmConfiguration
	GetSsoAuth(c, nil)
	assert.Len(t, c.Configuration.Crypter, 16)
	assert.Len(t, c.Configuration.Nonce, 32)
	assert.Equal(t, util.NullString, c.Configuration.CryptKey)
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

func TestBuildAgencyNameQue(t *testing.T) {
	agencyNames := map[string]string{"agencyUrn1": "agencyName1"}
	agencyNameQue := buildAgencyNameQue(agencyNames)
	expected := &survey.Select{
		Message: "Choose agency name:",
		Options: []string{"agencyUrn1"},
	}
	if assert.Len(t, agencyNameQue, 1) {
		assert.Equal(t, "agencyName", agencyNameQue[0].Name)
		assert.Equal(t, expected, agencyNameQue[0].Prompt)
	}
}

func TestGetStsToken(t *testing.T) {
	p := &config.Profile{ProfileName: "test"}
	err := getStsToken(p, "test_access_token")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	}
}

func TestRefreshStsToken(t *testing.T) {
	now := time.Now().Unix()
	c, err := config.CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &config.Conf{Configuration: c}

	p, _ := c.GetProfile("test")
	p.ExpiresAt = fmt.Sprint(now + 600)
	p.AuthMode = meta.AkSk
	err = RefreshStsToken(conf, &p)
	assert.Nil(t, err)

	p.AuthMode = meta.Sso
	err = RefreshStsToken(conf, &p)
	assert.Nil(t, err)

	p.ExpiresAt = fmt.Sprint(now - 600)
	err = RefreshStsToken(conf, &p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_NO_SSO_LOGIN_ERROR, util.CliShortName, p.ProfileName)))

	p.SsoAuth = &config.SsoAuth{AccessTokenResult: &config.AccessTokenResult{AccessToken: "test_access_token", ExpireAt: fmt.Sprint(now - 600)}}
	err = RefreshStsToken(conf, &p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_SSO_LOGIN_EXPIRED_ERROR, util.CliShortName, p.ProfileName)))

	err = p.SetEncryptAccessTokenResult(&config.AccessTokenResult{AccessToken: "test_access_token", ExpireAt: fmt.Sprint(now + 600)})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = RefreshStsToken(conf, &p)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	}

	p.ExpiresAt = fmt.Sprint(now - 600)
	err = RefreshStsToken(conf, &p)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	}
}
