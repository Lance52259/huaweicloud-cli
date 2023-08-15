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

	accessTokenResult := &AccessTokenResult{ExpireAt: "1"}
	err = p.SetEncryptAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	assert.Equal(t, "1", p.SsoAuth.AccessTokenResult.ExpireAt)

	p.SsoAuth.AccessTokenResult = nil
	accessTokenResult.ExpireAt = "2"
	err = p.SetEncryptAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	assert.Equal(t, "2", p.SsoAuth.AccessTokenResult.ExpireAt)

	accessTokenResult.ExpireAt = "3"
	err = p.SetEncryptAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	assert.Equal(t, "3", p.SsoAuth.AccessTokenResult.ExpireAt)

	accessTokenResult.AccessToken = "test"
	err = p.SetEncryptAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	at, err := p.GetEncryptAccessToken()
	assert.Nil(t, err)
	assert.Equal(t, "test", string(at))
}

func TestSetEncryptAccessToken(t *testing.T) {
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p := Profile{ProfileName: DefaultProfile, config: c}
	err = p.SetEncryptAccessToken(nil)
	assert.Nil(t, err)

	accessTokenResult := &AccessTokenResult{AccessToken: "test"}
	err = p.SetEncryptAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	at, err := p.GetEncryptAccessToken()
	assert.Nil(t, err)
	assert.Equal(t, "test", string(at))

	p.SsoAuth.AccessTokenResult = nil
	err = p.SetEncryptAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	at, err = p.GetEncryptAccessToken()
	assert.Nil(t, err)
	assert.Equal(t, "test", string(at))

	p.SsoAuth.AccessTokenResult.AccessToken = util.NullString
	err = p.SetEncryptAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	at, err = p.GetEncryptAccessToken()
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
	assert.Equal(t, util.NullString, string(at))
}
