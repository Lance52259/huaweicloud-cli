// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"testing"
)

func TestGetToken(t *testing.T) {
	paramMap := common.InputParams{
		ProfileOldParam:    &common.InputParam{Value: "test", HasParsed: true},
		XAuthTokenOldParam: &common.InputParam{Value: "test_token", HasParsed: true},
		ModeOldParam:       &common.InputParam{Value: string(common.XAuthToken), HasParsed: true},
	}
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err := p.GetToken()
	assert.Nil(t, err)
	assert.Equal(t, "test_token", string(token))
}

func TestSetToken(t *testing.T) {
	paramMap := common.InputParams{
		ProfileOldParam:    &common.InputParam{Value: "test", HasParsed: true},
		ModeOldParam:       &common.InputParam{Value: string(common.XAuthToken), HasParsed: true},
		XAuthTokenOldParam: &common.InputParam{Value: "token", HasParsed: true},
	}
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	err = p.SetToken(XAuthTokenOldParam, []byte("tokenNew"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err := p.GetToken()
	assert.Nil(t, err)
	assert.Equal(t, "tokenNew", string(token))
}

func TestSetAkAndSk(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = p.SetAkAndSk(AccessKeyOldParam, SecretKeyOldParam, []byte("test_ak"), []byte("test_sk"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK, err := p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "test_ak", string(aK))
	sk, err := p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "test_sk", string(sk))
}

func TestSetAk(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = p.setAK(AccessKeyOldParam, []byte("TESTACCESSKEYVALUE01"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK, err := p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYVALUE01", string(aK))
}

func TestSetSk(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = p.setSK(SecretKeyOldParam, []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk, err := p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
}

func TestSetSecToken(t *testing.T) {
	paramMap := buildConfigParamMap()
	paramMap[SecurityTokenOldParam] = &common.InputParam{Value: "testSecurityToken", HasParsed: true}
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st, err := p.getSecToken()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testSecurityToken", string(st))
	err = p.SetSecToken(SecurityTokenOldParam, []byte("testSecurityToken1"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st, err = p.getSecToken()
	assert.Nil(t, err)
	assert.Equal(t, "testSecurityToken1", string(st))
}

func TestGetAKSKSecToken(t *testing.T) {
	inputParams := buildConfigParamMap()
	inputParams[SecurityTokenOldParam] = &common.InputParam{Value: "testtesttesttesttest", HasParsed: true}
	p, err := createProfileForTest(inputParams)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, sk, stk, err := p.GetAKSKSecToken()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(ak))
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
	assert.Equal(t, "testtesttesttesttest", string(stk))

	tempErr := util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName))
	p.SecurityToken = "test"
	_, _, _, err = p.GetAKSKSecToken()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecurityTokenParam, tempErr)))

	p.SecretAccessKey = "test"
	_, _, _, err = p.GetAKSKSecToken()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecretKeyParam, tempErr)))

	p.AccessKeyId = "test"
	_, _, _, err = p.GetAKSKSecToken()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, AccessKeyParam, tempErr)))
}

func TestGetAK(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, err := p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(ak))
	util.RemovePath(common.ConfigPath)
	p.AccessKeyId = util.NullString
	ak, err = p.getAK()
	assert.Nil(t, err)
	assert.Nil(t, ak)
}

func TestGetSK(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk, err := p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))

	p.SecretAccessKey = util.NullString
	sk, err = p.getSK()
	assert.Nil(t, err)
	assert.Nil(t, sk)

	p.SecretAccessKey = "TestTheText"
	_, err = p.getSK()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
		util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName))))
}

func TestGetSecToken(t *testing.T) {
	paramMap := common.InputParams{
		ProfileParam:       &common.InputParam{Value: "test", HasParsed: true},
		ModeParam:          &common.InputParam{Value: string(common.XAuthToken), HasParsed: true},
		SecurityTokenParam: &common.InputParam{Value: "testSecurityToken", HasParsed: true},
		XAuthTokenParam:    &common.InputParam{Value: "XAuthToken", HasParsed: true},
		RegionParam:        &common.InputParam{Value: "cn-north-1", HasParsed: true},
		ProjectIdParam:     &common.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true},
	}
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ModifyProfile(c, "test", paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		AccessKeyParam+util.Comma+SecretKeyParam+util.Comma+SecurityTokenParam)))

	paramMap[AccessKeyParam] = &common.InputParam{Value: "TESTACCESSKEYIDVALUE", HasParsed: true}
	paramMap[SecretKeyParam] = &common.InputParam{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true}
	err = ModifyProfile(c, "test", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &Conf{Configuration: c}
	err = conf.GetProfileByConf(paramMap[ProfileParam].Value)
	assert.Nil(t, err)
	st, err := conf.CustomProfile.getSecToken()
	assert.Nil(t, err)
	assert.Equal(t, paramMap[SecurityTokenParam].Value, string(st))
}

func TestCheckOldAkSk(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	profile := Profile{ProfileName: DefaultStr}
	profile.config = c
	err = profile.SetAkAndSk(AccessKeyOldParam, SecretKeyOldParam, []byte("TESTACCESSKEYIDNUM01"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	err = profile.checkOldAkSk([]byte("TESTACCESSKEYIDVALUE"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	err = profile.checkOldAkSk([]byte("TESTACCESSKEYIDVALUE"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	err = profile.checkOldAkSk([]byte("TEST"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
}
