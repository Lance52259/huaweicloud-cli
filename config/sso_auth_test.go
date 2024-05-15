// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package config

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/util"
	"testing"
)

func TestSetAccessTokenResult(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p := Profile{ProfileName: DefaultStr, config: c}
	err = p.SetAccessTokenResult(nil)
	assert.Nil(t, err)

	accessTokenResult := &AccessTokenResult{ExpiresAt: "1"}
	err = p.SetAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	assert.Equal(t, "1", p.SsoAuth.AccessTokenResult.ExpiresAt)

	p.SsoAuth.AccessTokenResult = nil
	accessTokenResult.ExpiresAt = "2"
	err = p.SetAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	assert.Equal(t, "2", p.SsoAuth.AccessTokenResult.ExpiresAt)

	accessTokenResult.ExpiresAt = "3"
	err = p.SetAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	assert.Equal(t, "3", p.SsoAuth.AccessTokenResult.ExpiresAt)

	accessTokenResult.AccessToken = "test"
	err = p.SetAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	at, err := p.GetAccessToken()
	assert.Nil(t, err)
	assert.Equal(t, "test", string(at))
}

func TestGetAccessToken(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p := Profile{ProfileName: DefaultStr, config: c}
	accessTokenResult := &AccessTokenResult{AccessToken: "test"}
	err = p.SetAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	at, err := p.GetAccessToken()
	assert.Nil(t, err)
	assert.Equal(t, "test", string(at))

	p.SsoAuth.AccessTokenResult.AccessToken = util.NullString
	at, err = p.GetAccessToken()
	assert.Nil(t, err)
	assert.Len(t, at, 0)
}

func TestGetAccessToken_Plaintext(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	c.AuthEncrypt = util.FalseStr
	p := Profile{ProfileName: DefaultStr, config: c}
	accessTokenResult := &AccessTokenResult{AccessToken: "test"}
	err = p.SetAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	at, err := p.GetAccessToken()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test", string(at))
}

func TestSetStsToken(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p := Profile{ProfileName: DefaultStr, config: c}
	err = p.SetStsToken([]byte(util.NullString), []byte(util.NullString), []byte(util.NullString), util.NullString)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Nil(t, p.SsoAuth)

	err = p.SetStsToken([]byte("ak"), []byte("sk"), []byte("st"), "600")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	if assert.NotNil(t, p.SsoAuth.StsToken) {
		assert.Equal(t, "600", p.SsoAuth.StsToken.ExpiresAt)
		assert.NotEqual(t, util.NullString, p.SsoAuth.StsToken.AccessKeyId)
	}

	p.SsoAuth.StsToken = nil
	err = p.SetStsToken([]byte("ak"), []byte("sk"), []byte("st"), "300")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	if assert.NotNil(t, p.SsoAuth.StsToken) {
		assert.Equal(t, "300", p.SsoAuth.StsToken.ExpiresAt)
		assert.NotEqual(t, util.NullString, p.SsoAuth.StsToken.AccessKeyId)
	}
}

func TestSetStsToken_PlainText(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	c.AuthEncrypt = util.FalseStr
	p := Profile{ProfileName: DefaultStr, config: c}
	err = p.SetStsToken([]byte(util.NullString), []byte(util.NullString), []byte(util.NullString), util.NullString)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Nil(t, p.SsoAuth)

	err = p.SetStsToken([]byte("ak"), []byte("sk"), []byte("st"), "600")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "ak", p.SsoAuth.StsToken.AccessKeyId)
	assert.Equal(t, "sk", p.SsoAuth.StsToken.SecretAccessKey)
	assert.Equal(t, "st", p.SsoAuth.StsToken.SecurityToken)
	assert.Equal(t, "600", p.SsoAuth.StsToken.ExpiresAt)
}

func TestGetStsToken(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p := Profile{ProfileName: DefaultStr, config: c}
	ak, sk, st, err := p.GetStsToken()
	assert.Len(t, ak, 0)
	assert.Len(t, sk, 0)
	assert.Len(t, st, 0)

	err = p.SetStsToken([]byte("ak"), []byte("sk"), []byte("st"), "600")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, sk, st, err = p.GetStsToken()
	assert.Nil(t, err)
	assert.Equal(t, []byte("ak"), ak)
	assert.Equal(t, []byte("sk"), sk)
	assert.Equal(t, []byte("st"), st)
	assert.Equal(t, "600", p.SsoAuth.StsToken.ExpiresAt)
}

func TestGetStsToken_PlainText(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	c.AuthEncrypt = util.FalseStr
	p := Profile{ProfileName: DefaultStr, config: c}
	err = p.SetStsToken([]byte("ak"), []byte("sk"), []byte("st"), "600")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, sk, st, err := p.GetStsToken()
	assert.Nil(t, err)
	assert.Equal(t, []byte("ak"), ak)
	assert.Equal(t, []byte("sk"), sk)
	assert.Equal(t, []byte("st"), st)
	assert.Equal(t, "600", p.SsoAuth.StsToken.ExpiresAt)
}
