// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package config

import (
	"strconv"
	"time"

	"hwcloudcli/util"
)

type SsoAuth struct {
	ClientIdAndSecret *ClientIdAndSecret `json:"clientIdAndSecret,omitempty"`
	AccessTokenResult *AccessTokenResult `json:"accessTokenResult,omitempty"`
	AccountId         string             `json:"accountId,omitempty"`
	AgencyUrn         string             `json:"agencyUrn,omitempty"`
	StsToken          *StsToken          `json:"stsToken,omitempty"`
}

type StsToken struct {
	AccessKeyId     SecureBytes `json:"accessKeyId,omitempty"`
	SecretAccessKey SecureBytes `json:"secretAccessKey,omitempty"`
	SecurityToken   SecureBytes `json:"securityToken,omitempty"`
	ExpiresAt       string      `json:"expiresAt,omitempty"`
}

type ClientIdAndSecret struct {
	ClientId     SecureBytes `json:"clientId,omitempty"`
	ClientSecret SecureBytes `json:"clientSecret,omitempty"`
	ExpiresAt    string      `json:"expiresAt,omitempty"`
}

type AccessTokenResult struct {
	AccessToken SecureBytes `json:"accessToken,omitempty"`
	ExpiresAt   string      `json:"expiresAt,omitempty"`
}

// SetAccessTokenResult 设置AccessTokenResult的值
func (p *Profile) SetAccessTokenResult(accessTokenResult *AccessTokenResult) error {
	if accessTokenResult == nil || (len(accessTokenResult.AccessToken) == 0 && accessTokenResult.ExpiresAt == util.NullString) {
		return nil
	}
	var atVal SecureBytes
	if len(accessTokenResult.AccessToken) > 0 {
		if p.config.AuthEncrypt == util.FalseStr {
			atVal = SecureBytes(copyBytes(accessTokenResult.AccessToken))
		} else {
			var err error
			encStr, err := p.encryptData(accessTokenResult.AccessToken)
			if err != nil {
				util.CliLogInfoAndDebug("Failed to encrypt accessToken. Cause: " + err.Error())
				return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, "AccessToken"))
			}
			atVal = SecureBytes(encStr)
		}
	}
	if p.SsoAuth == nil {
		p.SsoAuth = &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: atVal, ExpiresAt: accessTokenResult.ExpiresAt}}
	} else {
		p.SsoAuth.AccessTokenResult = &AccessTokenResult{AccessToken: atVal, ExpiresAt: accessTokenResult.ExpiresAt}
	}
	return nil
}

// GetAccessToken 获取解密后的AccessToken
func (p *Profile) GetAccessToken() ([]byte, error) {
	if p.SsoAuth == nil || p.SsoAuth.AccessTokenResult == nil || len(p.SsoAuth.AccessTokenResult.AccessToken) == 0 {
		return nil, nil
	}
	if p.config.AuthEncrypt == util.FalseStr {
		return copyBytes(p.SsoAuth.AccessTokenResult.AccessToken), nil
	}
	return p.decryptData(string(p.SsoAuth.AccessTokenResult.AccessToken))
}

// SetStsToken 加密并设置profile SsoAuth的临时StsToken
func (p *Profile) SetStsToken(akValue, skValue, stValue []byte, expiresAt string) error {
	var cryptAk, cryptSk, cryptSt SecureBytes
	if len(akValue) != 0 {
		if p.config.AuthEncrypt == util.FalseStr {
			cryptAk = SecureBytes(copyBytes(akValue))
		} else {
			encStr, err := p.encryptData(akValue)
			if err != nil {
				util.CliLogInfoAndDebug("Failed to encrypt AK. Cause: " + err.Error())
				return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, "StsToken.AccessKeyId"))
			}
			cryptAk = SecureBytes(encStr)
		}
	}
	if len(skValue) != 0 {
		if p.config.AuthEncrypt == util.FalseStr {
			cryptSk = SecureBytes(copyBytes(skValue))
		} else {
			encStr, err := p.encryptData(skValue)
			if err != nil {
				util.CliLogInfoAndDebug("Failed to encrypt SK. Cause: " + err.Error())
				return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, "StsToken.SecretAccessKey"))
			}
			cryptSk = SecureBytes(encStr)
		}
	}
	if len(stValue) != 0 {
		if p.config.AuthEncrypt == util.FalseStr {
			cryptSt = SecureBytes(copyBytes(stValue))
		} else {
			encStr, err := p.encryptData(stValue)
			if err != nil {
				util.CliLogInfoAndDebug("Failed to encrypt security token. Cause: " + err.Error())
				return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, "StsToken.SecurityToken"))
			}
			cryptSt = SecureBytes(encStr)
		}
	}
	if len(cryptAk) > 0 || len(cryptSk) > 0 || len(cryptSt) > 0 || expiresAt != util.NullString {
		if p.SsoAuth == nil {
			p.SsoAuth = &SsoAuth{StsToken: &StsToken{AccessKeyId: cryptAk, SecretAccessKey: cryptSk, SecurityToken: cryptSt, ExpiresAt: expiresAt}}
		} else {
			p.SsoAuth.StsToken = &StsToken{AccessKeyId: cryptAk, SecretAccessKey: cryptSk, SecurityToken: cryptSt, ExpiresAt: expiresAt}
		}
	}
	return nil
}

// GetStsToken 获取profile SsoAuth解密后的临时AKSK
func (p *Profile) GetStsToken() (ak, sk, st []byte, err error) {
	if p.SsoAuth == nil || p.SsoAuth.StsToken == nil {
		return
	}
	if len(p.SsoAuth.StsToken.AccessKeyId) > 0 {
		if p.config.AuthEncrypt == util.FalseStr {
			ak = copyBytes(p.SsoAuth.StsToken.AccessKeyId)
		} else {
			ak, err = p.decryptData(string(p.SsoAuth.StsToken.AccessKeyId))
			if err != nil {
				err = util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, AccessKeyParam, err.Error()))
				return
			}
		}
	}

	if len(p.SsoAuth.StsToken.SecretAccessKey) > 0 {
		if p.config.AuthEncrypt == util.FalseStr {
			sk = copyBytes(p.SsoAuth.StsToken.SecretAccessKey)
		} else {
			sk, err = p.decryptData(string(p.SsoAuth.StsToken.SecretAccessKey))
			if err != nil {
				err = util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecretKeyParam, err.Error()))
				return
			}
		}
	}
	if len(p.SsoAuth.StsToken.SecurityToken) > 0 {
		if p.config.AuthEncrypt == util.FalseStr {
			st = copyBytes(p.SsoAuth.StsToken.SecurityToken)
		} else {
			st, err = p.decryptData(string(p.SsoAuth.StsToken.SecurityToken))
			if err != nil {
				err = util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecurityTokenParam, err.Error()))
			}
		}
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
	if cas == nil || len(cas.ClientId) == 0 || len(cas.ClientSecret) == 0 {
		return false
	}
	expireAtTime, err := strconv.ParseInt(cas.ExpiresAt, 10, 64)
	// 避免SSO登录过程中ClientIdAndSecret过期，过期时间在300秒内的，调用接口更新ClientIdAndSecret
	return err == nil && expireAtTime > time.Now().Unix()+300
}
