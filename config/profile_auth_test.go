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
		ProfileField: &common.InputParam{Value: "test", HasParsed: true},
		XAuthToken:   &common.InputParam{Value: "test_token", HasParsed: true},
		Mode:         &common.InputParam{Value: string(common.XAuthToken), HasParsed: true},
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
		ProfileField: &common.InputParam{Value: "test", HasParsed: true},
		Mode:         &common.InputParam{Value: string(common.XAuthToken), HasParsed: true},
		XAuthToken:   &common.InputParam{Value: "token", HasParsed: true},
	}
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	err = p.SetToken(XAuthToken, []byte("tokenNew"))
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
	err = p.SetAkAndSk(AccessKey, SecretKey, []byte("test_ak"), []byte("test_sk"))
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
	err = p.setAK(AccessKey, []byte("TESTACCESSKEYVALUE01"))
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
	err = p.setSK(SecretKey, []byte("testSecretAccessKeyIdValueOfNormalLength"))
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
	paramMap[SecurityToken] = &common.InputParam{Value: "testSecurityToken", HasParsed: true}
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
	err = p.SetSecToken(SecurityToken, []byte("testSecurityToken1"))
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
	inputParams[SecurityToken] = &common.InputParam{Value: "testtesttesttesttest", HasParsed: true}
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
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecurityTokenWithCli, tempErr)))

	p.SecretAccessKey = "test"
	_, _, _, err = p.GetAKSKSecToken()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecretKeyWithCli, tempErr)))

	p.AccessKeyId = "test"
	_, _, _, err = p.GetAKSKSecToken()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, AccessKeyWithCli, tempErr)))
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
		ProfileFieldWithCli:    &common.InputParam{Value: "test", HasParsed: true},
		ModeWithCli:            &common.InputParam{Value: string(common.XAuthToken), HasParsed: true},
		SecurityTokenWithCli:   &common.InputParam{Value: "testSecurityToken", HasParsed: true},
		XAuthTokenWithCli:      &common.InputParam{Value: "XAuthToken", HasParsed: true},
		RegionWithCli:          &common.InputParam{Value: "cn-north-1", HasParsed: true},
		SystemProjectIdWithCli: &common.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true},
	}
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ModifyProfile(c, "test", paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		AccessKeyWithCli+util.Comma+SecretKeyWithCli+util.Comma+SecurityTokenWithCli)))

	paramMap[AccessKeyWithCli] = &common.InputParam{Value: "TESTACCESSKEYIDVALUE", HasParsed: true}
	paramMap[SecretKeyWithCli] = &common.InputParam{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true}
	err = ModifyProfile(c, "test", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &Conf{Configuration: c}
	err = conf.GetProfileByConf(paramMap[ProfileFieldWithCli].Value)
	assert.Nil(t, err)
	st, err := conf.CustomProfile.getSecToken()
	assert.Nil(t, err)
	assert.Equal(t, paramMap[SecurityTokenWithCli].Value, string(st))
}

func TestCheckOldAkSk(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	profile := Profile{ProfileName: DefaultStr}
	profile.config = c
	err = profile.SetAkAndSk(AccessKey, SecretKey, []byte("TESTACCESSKEYIDNUM01"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	err = profile.checkOldAkSk([]byte("TESTACCESSKEYIDVALUE"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	err = profile.checkOldAkSk([]byte("TESTACCESSKEYIDVALUE"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	err = profile.checkOldAkSk([]byte("TEST"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
}
