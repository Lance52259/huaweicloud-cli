// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package config

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/util"
)

// TestSetAccessTokenResult 验证 SetAccessTokenResult 在 V2 加密配置下存储和更新 access token
func TestSetAccessTokenResult(t *testing.T) {
	c, err := createTestV2Configuration()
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

	accessTokenResult.AccessToken = SecureBytes("test")
	err = p.SetAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	at, err := p.GetAccessToken()
	assert.Nil(t, err)
	assert.Equal(t, "test", string(at))
}

// TestGetAccessToken 验证 GetAccessToken 在 V2 加密配置下正确解密返回 access token
func TestGetAccessToken(t *testing.T) {
	c, err := createTestV2Configuration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p := Profile{ProfileName: DefaultStr, config: c}
	accessTokenResult := &AccessTokenResult{AccessToken: SecureBytes("test")}
	err = p.SetAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	at, err := p.GetAccessToken()
	assert.Nil(t, err)
	assert.Equal(t, "test", string(at))

	p.SsoAuth.AccessTokenResult.AccessToken = nil
	at, err = p.GetAccessToken()
	assert.Nil(t, err)
	assert.Len(t, at, 0)
}

// TestGetAccessToken_Plaintext 验证 GetAccessToken 在明文模式（AuthEncrypt=false）下直接返回 token
func TestGetAccessToken_Plaintext(t *testing.T) {
	c, err := createTestV2Configuration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	c.AuthEncrypt = util.FalseStr
	p := Profile{ProfileName: DefaultStr, config: c}
	accessTokenResult := &AccessTokenResult{AccessToken: SecureBytes("test")}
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

// TestSetStsToken_NullString 验证 SetStsToken 在空值输入时不创建 SsoAuth
func TestSetStsToken_NullString(t *testing.T) {
	c, err := createTestV2Configuration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p := Profile{ProfileName: "DefaultStr", config: c}
	err = p.SetStsToken([]byte(util.NullString), []byte(util.NullString), []byte(util.NullString), util.NullString)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Nil(t, p.SsoAuth)
}

// TestSetStsToken 验证 SetStsToken 在 V2 加密配置下存储 STS token 并正确读取
func TestSetStsToken(t *testing.T) {
	c, err := createTestV2Configuration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p := Profile{ProfileName: "DefaultStr", config: c}
	err = p.SetStsToken([]byte("akMsg"), []byte("skMsg"), []byte("stMsg"), "300")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, sk, st, err := p.GetStsToken()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, p.SsoAuth.StsToken)
	if p.SsoAuth.StsToken != nil {
		assert.Equal(t, "300", p.SsoAuth.StsToken.ExpiresAt)
		assert.Equal(t, "akMsg", string(ak))
		assert.Equal(t, "skMsg", string(sk))
		assert.Equal(t, "stMsg", string(st))
	}
}

// TestSetStsToken_PlainText 验证 SetStsToken 在明文模式下直接存储明文 STS token
func TestSetStsToken_PlainText(t *testing.T) {
	c, err := createTestV2Configuration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	c.AuthEncrypt = util.FalseStr
	p := Profile{ProfileName: DefaultStr, config: c}
	err = p.SetStsToken([]byte("testAk"), []byte("testSk"), []byte("testSt"), "600")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, SecureBytes("testAk"), p.SsoAuth.StsToken.AccessKeyId)
	assert.Equal(t, SecureBytes("testSk"), p.SsoAuth.StsToken.SecretAccessKey)
	assert.Equal(t, SecureBytes("testSt"), p.SsoAuth.StsToken.SecurityToken)
	assert.Equal(t, "600", p.SsoAuth.StsToken.ExpiresAt)
}

// TestGetStsToken 验证 GetStsToken 在 V2 加密配置下正确解密返回 STS token
func TestGetStsToken(t *testing.T) {
	c, err := createTestV2Configuration()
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

// TestGetStsToken_PlainText 验证 GetStsToken 在明文模式下直接返回明文 STS token
func TestGetStsToken_PlainText(t *testing.T) {
	c, err := createTestV2Configuration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	c.AuthEncrypt = util.FalseStr
	p := Profile{ProfileName: DefaultStr, config: c}
	err = p.SetStsToken([]byte("akTest"), []byte("skTest"), []byte("stTest"), "600")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, sk, st, err := p.GetStsToken()
	assert.Nil(t, err)
	assert.Equal(t, []byte("akTest"), ak)
	assert.Equal(t, []byte("skTest"), sk)
	assert.Equal(t, []byte("stTest"), st)
	assert.Equal(t, "600", p.SsoAuth.StsToken.ExpiresAt)
}
