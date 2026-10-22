// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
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

func createProfileForTest(paramMap common.InputParams) (Profile, error) {
	var p Profile
	var got bool
	c, err := createConfigurationForTest(paramMap)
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
	p, err := createProfileForTest(tokenParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err := p.GetToken()
	assert.Nil(t, err)
	assert.Equal(t, "testToken", string(token))
}

func TestGetToken_Plaintext(t *testing.T) {
	p, err := createProfileForTest(tokenParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err := p.GetToken()
	assert.Nil(t, err)
	assert.Equal(t, "testToken", string(token))
	assert.Equal(t, "testToken", p.XAuthToken)
}

func TestSetToken(t *testing.T) {
	p, err := createProfileForTest(tokenParamMap)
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
	p, err := createProfileForTest(tokenParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testToken", p.XAuthToken)
	err = p.SetToken(XAuthTokenOldParam, []byte("tokenNew"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "tokenNew", p.XAuthToken)
}

func TestSetAkAndSk(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = p.SetAkAndSk(AccessKeyParam, SecretKeyParam, []byte("test_ak"), []byte("test_sk"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK := p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "test_ak", string(aK))
	sk := p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "test_sk", string(sk))
}

func TestSetAk(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK := p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(aK))
	err = p.setAK(AccessKeyOldParam, []byte("TESTACCESSKEYVALUE01"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK = p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYVALUE01", string(aK))
}

func TestSetAk_NullString(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK := p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(aK))
	err = p.setAK(AccessKeyOldParam, []byte(util.NullString))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK = p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(aK))
}

func TestSetAk_Plaintext(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "TESTACCESSKEYIDVALUE", p.AccessKeyId)
	err = p.setAK(AccessKeyParam, []byte("TESTACCESSKEYVALUE01"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "TESTACCESSKEYVALUE01", p.AccessKeyId)
}

func TestSetSk(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk := p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
	err = p.setSK(SecretKeyOldParam, []byte("testSecretAccessKeyIdValueOfNormalLen001"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk = p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLen001", string(sk))
}

func TestSetSk_NullString(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk := p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
	err = p.setSK(SecretKeyOldParam, []byte(util.NullString))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk = p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
}

func TestSetSk_Plaintext(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", p.SecretAccessKey)
	err = p.setSK(SecretKeyOldParam, []byte("testSecretAccessKeyIdValueOfNormalLen001"))
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLen001", p.SecretAccessKey)
}

func TestSetSecToken(t *testing.T) {
	paramMap := buildConfigParamMap()
	paramMap[SecurityTokenOldParam] = &common.InputParam{Value: "testSecurityToken", HasParsed: true}
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st := p.getSecToken()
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
	st = p.getSecToken()
	assert.Nil(t, err)
	assert.Equal(t, "testSecurityToken1", string(st))
}

func TestSetSecToken_NullString(t *testing.T) {
	paramMap := buildConfigParamMap()
	paramMap[SecurityTokenOldParam] = &common.InputParam{Value: "test", HasParsed: true}
	profile, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st := profile.getSecToken()
	assert.Equal(t, "test", string(st))
	err = profile.SetSecToken(SecurityTokenOldParam, []byte(util.NullString))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st = profile.getSecToken()
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, string(st))
}

func TestSetSecToken_Plaintext(t *testing.T) {
	paramMap := buildConfigParamMap()
	paramMap[SecurityTokenOldParam] = &common.InputParam{Value: "testSecurityToken", HasParsed: true}
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testSecurityToken", p.SecurityToken)
	err = p.SetSecToken(SecurityTokenOldParam, []byte("testSecurityToken1"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testSecurityToken1", p.SecurityToken)
}

func TestGetAKSKSecToken(t *testing.T) {
	inputParams := buildConfigParamMap()
	inputParams[SecurityTokenOldParam] = &common.InputParam{Value: "test", HasParsed: true}
	p, err := createProfileForTest(inputParams)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, sk, stk, err := p.GetAKSKSecToken()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(ak))
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
	assert.Equal(t, "test", string(stk))
}

func TestGetAK(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak := p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(ak))
}

func TestGetAK_Plaintext(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak := p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(ak))
	assert.Equal(t, "TESTACCESSKEYIDVALUE", p.AccessKeyId)
}

func TestGetAK_NullString(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.AccessKeyId = ""
	ak := p.getAK()
	assert.Nil(t, err)
	assert.Nil(t, ak)
}

func TestGetAK_Error(t *testing.T) {
	t.Skip("Plaintext AK/SK does not validate input format; covered by TestGetAK")
}

func TestGetSK(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk := p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
}

func TestGetSK_Plaintext(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk := p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", p.SecretAccessKey)
}

func TestGetSK_NullString(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.SecretAccessKey = ""
	sk := p.getSK()
	assert.Nil(t, err)
	assert.Nil(t, sk)
}

func TestGetSK_Error(t *testing.T) {
	t.Skip("Plaintext AK/SK does not validate input format; covered by TestGetSK")
}

func TestGetSecToken(t *testing.T) {
	paramMap := buildConfigParamMap()
	paramMap[SecurityTokenParam] = &common.InputParam{Value: "testSecurityToken", HasParsed: true}
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st := p.getSecToken()
	assert.Nil(t, err)
	assert.Equal(t, "testSecurityToken", string(st))
}

func TestGetSecToken_Plaintext(t *testing.T) {
	paramMap := buildConfigParamMap()
	paramMap[SecurityTokenParam] = &common.InputParam{Value: "testSecurityToken", HasParsed: true}
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st := p.getSecToken()
	assert.Nil(t, err)
	assert.Equal(t, "testSecurityToken", string(st))
	assert.Equal(t, "testSecurityToken", p.SecurityToken)
}

func TestGetSecToken_NullString(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st := p.getSecToken()
	assert.Nil(t, err)
	assert.Nil(t, st)
}

func TestGetSecToken_Error(t *testing.T) {
	t.Skip("Plaintext SecurityToken does not validate input format; covered by TestGetSecToken")
}

func TestCheckOldAkSk(t *testing.T) {
	c := createTestConfiguration()
	profile := Profile{ProfileName: DefaultStr}
	profile.config = c
	err := profile.SetAkAndSk(AccessKeyOldParam, SecretKeyOldParam, []byte("TESTACCESSKEYIDNUM01"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	err = profile.checkOldAkSk([]byte("TESTACCESSKEYIDVALUE"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	err = profile.checkOldAkSk([]byte("TESTACCESSKEYIDVALUE"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	err = profile.checkOldAkSk([]byte("TEST"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
}
