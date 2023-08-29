// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package config

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/util"
	"testing"
)

func TestSetEncryptAccessTokenResult(t *testing.T) {
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p := Profile{ProfileName: DefaultProfile, config: c}
	err = p.SetEncryptAccessTokenResult(nil)
	assert.Nil(t, err)

	accessTokenResult := &AccessTokenResult{ExpiresAt: "1"}
	err = p.SetEncryptAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	assert.Equal(t, "1", p.SsoAuth.AccessTokenResult.ExpiresAt)

	p.SsoAuth.AccessTokenResult = nil
	accessTokenResult.ExpiresAt = "2"
	err = p.SetEncryptAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	assert.Equal(t, "2", p.SsoAuth.AccessTokenResult.ExpiresAt)

	accessTokenResult.ExpiresAt = "3"
	err = p.SetEncryptAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	assert.Equal(t, "3", p.SsoAuth.AccessTokenResult.ExpiresAt)

	accessTokenResult.AccessToken = "test"
	err = p.SetEncryptAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	at, err := p.GetEncryptAccessToken()
	assert.Nil(t, err)
	assert.Equal(t, "test", string(at))
}

func TestGetEncryptAccessToken(t *testing.T) {
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p := Profile{ProfileName: DefaultProfile, config: c}
	accessTokenResult := &AccessTokenResult{AccessToken: "test"}
	err = p.SetEncryptAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	at, err := p.GetEncryptAccessToken()
	assert.Nil(t, err)
	assert.Equal(t, "test", string(at))

	p.SsoAuth.AccessTokenResult.AccessToken = util.NullString
	at, err = p.GetEncryptAccessToken()
	assert.Nil(t, err)
	assert.Len(t, at, 0)
}

func TestSetEncryptStsToken(t *testing.T) {
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p := Profile{ProfileName: DefaultProfile, config: c}
	err = p.SetEncryptStsToken([]byte(util.NullString), []byte(util.NullString), []byte(util.NullString), util.NullString)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Nil(t, p.SsoAuth)

	err = p.SetEncryptStsToken([]byte("ak"), []byte("sk"), []byte("st"), "600")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	if assert.NotNil(t, p.SsoAuth.StsToken) {
		assert.Equal(t, "600", p.SsoAuth.StsToken.ExpiresAt)
		assert.NotEqual(t, util.NullString, p.SsoAuth.StsToken.AccessKeyId)
	}

	p.SsoAuth.StsToken = nil
	err = p.SetEncryptStsToken([]byte("ak"), []byte("sk"), []byte("st"), "300")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	if assert.NotNil(t, p.SsoAuth.StsToken) {
		assert.Equal(t, "300", p.SsoAuth.StsToken.ExpiresAt)
		assert.NotEqual(t, util.NullString, p.SsoAuth.StsToken.AccessKeyId)
	}
}

func TestGetProfileEncryptStsToken(t *testing.T) {
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p := Profile{ProfileName: DefaultProfile, config: c}
	ak, sk, st, err := p.GetProfileEncryptStsToken()
	assert.Len(t, ak, 0)
	assert.Len(t, sk, 0)
	assert.Len(t, st, 0)

	err = p.SetEncryptStsToken([]byte("ak"), []byte("sk"), []byte("st"), "600")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, sk, st, err = p.GetProfileEncryptStsToken()
	assert.Nil(t, err)
	assert.Equal(t, []byte("ak"), ak)
	assert.Equal(t, []byte("sk"), sk)
	assert.Equal(t, []byte("st"), st)
	assert.Equal(t, "600", p.SsoAuth.StsToken.ExpiresAt)
}
