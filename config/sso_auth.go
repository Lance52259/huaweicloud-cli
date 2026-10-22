// Package config
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"strconv"
	"time"

	"hwcloudcli/util"
)

// SetAccessTokenResult 设置 AccessTokenResult 的值（明文存储）
func (p *Profile) SetAccessTokenResult(accessTokenResult *AccessTokenResult) error {
	if accessTokenResult == nil || (accessTokenResult.AccessToken == "" && accessTokenResult.ExpiresAt == util.NullString) {
		return nil
	}
	atVal := accessTokenResult.AccessToken
	if p.SsoAuth == nil {
		p.SsoAuth = &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: atVal, ExpiresAt: accessTokenResult.ExpiresAt}}
	} else {
		p.SsoAuth.AccessTokenResult = &AccessTokenResult{AccessToken: atVal, ExpiresAt: accessTokenResult.ExpiresAt}
	}
	return nil
}

// GetAccessToken 获取明文 AccessToken
func (p *Profile) GetAccessToken() ([]byte, error) {
	if p.SsoAuth == nil || p.SsoAuth.AccessTokenResult == nil || p.SsoAuth.AccessTokenResult.AccessToken == "" {
		return nil, nil
	}
	return []byte(p.SsoAuth.AccessTokenResult.AccessToken), nil
}

// SetStsToken 设置 profile SsoAuth 的临时 StsToken（明文存储）
func (p *Profile) SetStsToken(akValue, skValue, stValue []byte, expiresAt string) error {
	var cryptAk, cryptSk, cryptSt string
	if len(akValue) != 0 {
		cryptAk = string(akValue)
	}
	if len(skValue) != 0 {
		cryptSk = string(skValue)
	}
	if len(stValue) != 0 {
		cryptSt = string(stValue)
	}
	if cryptAk != "" || cryptSk != "" || cryptSt != "" || expiresAt != util.NullString {
		if p.SsoAuth == nil {
			p.SsoAuth = &SsoAuth{StsToken: &StsToken{AccessKeyId: cryptAk, SecretAccessKey: cryptSk, SecurityToken: cryptSt, ExpiresAt: expiresAt}}
		} else {
			p.SsoAuth.StsToken = &StsToken{AccessKeyId: cryptAk, SecretAccessKey: cryptSk, SecurityToken: cryptSt, ExpiresAt: expiresAt}
		}
	}
	return nil
}

// GetStsToken 获取 profile SsoAuth 明文的临时 AKSK
func (p *Profile) GetStsToken() (ak, sk, st []byte, err error) {
	if p.SsoAuth == nil || p.SsoAuth.StsToken == nil {
		return
	}
	if p.SsoAuth.StsToken.AccessKeyId != "" {
		ak = []byte(p.SsoAuth.StsToken.AccessKeyId)
	}
	if p.SsoAuth.StsToken.SecretAccessKey != "" {
		sk = []byte(p.SsoAuth.StsToken.SecretAccessKey)
	}
	if p.SsoAuth.StsToken.SecurityToken != "" {
		st = []byte(p.SsoAuth.StsToken.SecurityToken)
	}
	return
}

func (p *Profile) ResetSsoAllAuth() {
	if p.SsoAuth == nil {
		return
	}
	if !IsClientIdAndSecretValid(p.SsoAuth.ClientIdAndSecret) {
		p.SsoAuth = nil
		return
	}
	p.SsoAuth.AccessTokenResult = nil
	p.SsoAuth.AccountId = util.NullString
	p.SsoAuth.AgencyUrn = util.NullString
	p.SsoAuth.StsToken = nil
}

func (p *Profile) resetSsoAccountAndAgency() {
	p.SsoAuth.AccountId = util.NullString
	p.SsoAuth.AgencyUrn = util.NullString
	p.SsoAuth.StsToken = nil
}

// IsClientIdAndSecretValid 判断ClientIdAndSecret是否可用
func IsClientIdAndSecretValid(cas *ClientIdAndSecret) bool {
	if cas == nil || cas.ClientId == "" || cas.ClientSecret == "" {
		return false
	}
	expireAtTime, err := strconv.ParseInt(cas.ExpiresAt, 10, 64)
	// 避免SSO登录过程中ClientIdAndSecret过期，过期时间在300秒内的，调用接口更新ClientIdAndSecret
	return err == nil && expireAtTime > time.Now().Unix()+300
}
