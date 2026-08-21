// Copyright (c) Huawei Technologies Co., Ltd. 2023-2025. All rights reserved.
package config

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/util"
)

var tokenParamMap = common.InputParams{
	ProfileOldParam:    &common.InputParam{Value: "test", HasParsed: true},
	XAuthTokenOldParam: &common.InputParam{Value: "testToken", HasParsed: true},
	ModeOldParam:       &common.InputParam{Value: string(common.XAuthToken), HasParsed: true},
}

func createProfileForTest(authEncrypt string, paramMap common.InputParams) (Profile, error) {
	var p Profile
	var got bool
	c, err := createConfigurationForTest(authEncrypt, paramMap)
	if err != nil {
		return p, nil
	}
	profileName, ok := paramMap[ProfileParam]
	if !ok {
		profileName, _ = paramMap[ProfileOldParam]
	}
	p, got = c.GetProfile(profileName.Value)
	if !got {
		return p, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value))
	}
	return p, nil
}

func TestGetToken(t *testing.T) {
	p, err := createProfileForTest(util.TrueStr, tokenParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err := p.GetToken()
	assert.Nil(t, err)
	assert.Equal(t, "testToken", string(token))
}

func TestGetToken_Plaintext(t *testing.T) {
	p, err := createProfileForTest(util.FalseStr, tokenParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err := p.GetToken()
	assert.Nil(t, err)
	assert.Equal(t, "testToken", string(token))
	assert.Equal(t, SecureBytes("testToken"), p.XAuthToken)
}

func TestSetToken(t *testing.T) {
	p, err := createProfileForTest(util.TrueStr, tokenParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err := p.GetToken()
	assert.Nil(t, err)
	assert.Equal(t, "testToken", string(token))
	err = p.SetToken(XAuthTokenOldParam, []byte("tokenNew"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err = p.GetToken()
	assert.Nil(t, err)
	assert.Equal(t, "tokenNew", string(token))
}

func TestSetToken_Plaintext(t *testing.T) {
	p, err := createProfileForTest(util.FalseStr, tokenParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, SecureBytes("testToken"), p.XAuthToken)
	err = p.SetToken(XAuthTokenOldParam, []byte("tokenNew"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, SecureBytes("tokenNew"), p.XAuthToken)
}

func TestSetAkAndSk(t *testing.T) {
	p, err := createProfileForTest(util.TrueStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = p.SetAkAndSk(AccessKeyParam, SecretKeyParam, []byte("test_ak"), []byte("test_sk"))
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
	p, err := createProfileForTest(util.TrueStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK, err := p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(aK))
	err = p.setAK(AccessKeyOldParam, []byte("TESTACCESSKEYVALUE01"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK, err = p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYVALUE01", string(aK))
}

func TestSetAk_NullString(t *testing.T) {
	p, err := createProfileForTest(util.TrueStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK, err := p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(aK))
	err = p.setAK(AccessKeyOldParam, []byte(util.NullString))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK, err = p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(aK))
}

func TestSetAk_Plaintext(t *testing.T) {
	p, err := createProfileForTest(util.FalseStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, SecureBytes("TESTACCESSKEYIDVALUE"), p.AccessKeyId)
	err = p.setAK(AccessKeyParam, []byte("TESTACCESSKEYVALUE01"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, SecureBytes("TESTACCESSKEYVALUE01"), p.AccessKeyId)
}

func TestSetSk(t *testing.T) {
	p, err := createProfileForTest(util.TrueStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk, err := p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
	err = p.setSK(SecretKeyOldParam, []byte("testSecretAccessKeyIdValueOfNormalLen001"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk, err = p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLen001", string(sk))
}

func TestSetSk_NullString(t *testing.T) {
	p, err := createProfileForTest(util.TrueStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk, err := p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
	err = p.setSK(SecretKeyOldParam, []byte(util.NullString))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk, err = p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
}

func TestSetSk_Plaintext(t *testing.T) {
	p, err := createProfileForTest(util.FalseStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, SecureBytes("testSecretAccessKeyIdValueOfNormalLength"), p.SecretAccessKey)
	err = p.setSK(SecretKeyOldParam, []byte("testSecretAccessKeyIdValueOfNormalLen001"))
	assert.Nil(t, err)
	assert.Equal(t, SecureBytes("testSecretAccessKeyIdValueOfNormalLen001"), p.SecretAccessKey)
}

func TestSetSecToken(t *testing.T) {
	paramMap := buildConfigParamMap()
	paramMap[SecurityTokenOldParam] = &common.InputParam{Value: "testSecurityToken", HasParsed: true}
	p, err := createProfileForTest(util.TrueStr, paramMap)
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

func TestSetSecToken_NullString(t *testing.T) {
	paramMap := buildConfigParamMap()
	paramMap[SecurityTokenOldParam] = &common.InputParam{Value: "test", HasParsed: true}
	profile, err := createProfileForTest(util.TrueStr, paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st, err := profile.getSecToken()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test", string(st))
	err = profile.SetSecToken(SecurityTokenOldParam, []byte(util.NullString))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st, err = profile.getSecToken()
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, string(st))
}

func TestSetSecToken_Plaintext(t *testing.T) {
	paramMap := buildConfigParamMap()
	paramMap[SecurityTokenOldParam] = &common.InputParam{Value: "testSecurityToken", HasParsed: true}
	p, err := createProfileForTest(util.FalseStr, paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, SecureBytes("testSecurityToken"), p.SecurityToken)
	err = p.SetSecToken(SecurityTokenOldParam, []byte("testSecurityToken1"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, SecureBytes("testSecurityToken1"), p.SecurityToken)
}

func TestGetAKSKSecToken(t *testing.T) {
	inputParams := buildConfigParamMap()
	inputParams[SecurityTokenOldParam] = &common.InputParam{Value: "test", HasParsed: true}
	p, err := createProfileForTest(util.TrueStr, inputParams)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, sk, stk, err := p.GetAKSKSecToken()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(ak))
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
	assert.Equal(t, "test", string(stk))

	tempErr := util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName))
	p.SecurityToken = SecureBytes("test")
	_, _, _, err = p.GetAKSKSecToken()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecurityTokenParam, tempErr)))

	p.SecretAccessKey = SecureBytes("test")
	_, _, _, err = p.GetAKSKSecToken()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecretKeyParam, tempErr)))

	p.AccessKeyId = SecureBytes("test")
	_, _, _, err = p.GetAKSKSecToken()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, AccessKeyParam, tempErr)))
}

func TestGetAK(t *testing.T) {
	p, err := createProfileForTest(util.TrueStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, err := p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(ak))
}

func TestGetAK_Plaintext(t *testing.T) {
	p, err := createProfileForTest(util.FalseStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, err := p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(ak))
	assert.Equal(t, SecureBytes("TESTACCESSKEYIDVALUE"), p.AccessKeyId)
}

func TestGetAK_NullString(t *testing.T) {
	p, err := createProfileForTest(util.TrueStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.AccessKeyId = nil
	ak, err := p.getAK()
	assert.Nil(t, err)
	assert.Nil(t, ak)
}

func TestGetAK_Error(t *testing.T) {
	p, err := createProfileForTest(util.TrueStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.AccessKeyId = SecureBytes("Test")
	_, err = p.getAK()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
		util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName))))
}

func TestGetSK(t *testing.T) {
	p, err := createProfileForTest(util.TrueStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk, err := p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
}

func TestGetSK_Plaintext(t *testing.T) {
	p, err := createProfileForTest(util.FalseStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk, err := p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
	assert.Equal(t, SecureBytes("testSecretAccessKeyIdValueOfNormalLength"), p.SecretAccessKey)
}

func TestGetSK_NullString(t *testing.T) {
	p, err := createProfileForTest(util.TrueStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.SecretAccessKey = nil
	sk, err := p.getSK()
	assert.Nil(t, err)
	assert.Nil(t, sk)
}

func TestGetSK_Error(t *testing.T) {
	p, err := createProfileForTest(util.TrueStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.SecretAccessKey = SecureBytes("TestTheText")
	_, err = p.getSK()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
		util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName))))
}

func TestGetSecToken(t *testing.T) {
	paramMap := buildConfigParamMap()
	paramMap[SecurityTokenParam] = &common.InputParam{Value: "testSecurityToken", HasParsed: true}
	p, err := createProfileForTest(util.TrueStr, paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st, err := p.getSecToken()
	assert.Nil(t, err)
	assert.Equal(t, "testSecurityToken", string(st))
}

func TestGetSecToken_Plaintext(t *testing.T) {
	paramMap := buildConfigParamMap()
	paramMap[SecurityTokenParam] = &common.InputParam{Value: "testSecurityToken", HasParsed: true}
	p, err := createProfileForTest(util.FalseStr, paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st, err := p.getSecToken()
	assert.Nil(t, err)
	assert.Equal(t, "testSecurityToken", string(st))
	assert.Equal(t, SecureBytes("testSecurityToken"), p.SecurityToken)
}

func TestGetSecToken_NullString(t *testing.T) {
	p, err := createProfileForTest(util.FalseStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st, err := p.getSecToken()
	assert.Nil(t, err)
	assert.Nil(t, st)
}

func TestGetSecToken_Error(t *testing.T) {
	p, err := createProfileForTest(util.TrueStr, buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.SecurityToken = SecureBytes("TestTheText")
	_, err = p.getSecToken()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
		util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName))))
}

func TestCheckOldAkSk(t *testing.T) {
	c, err := createTestV2Configuration()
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
