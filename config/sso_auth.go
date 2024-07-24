// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package config

import (
	"hwcloudcli/util"
	"strconv"
	"time"
)

type SsoAuth struct {
	ClientIdAndSecret *ClientIdAndSecret `json:"clientIdAndSecret,omitempty"`
	AccessTokenResult *AccessTokenResult `json:"accessTokenResult,omitempty"`
	AccountId         string             `json:"accountId,omitempty"`
	AgencyUrn         string             `json:"agencyUrn,omitempty"`
	StsToken          *StsToken          `json:"stsToken,omitempty"`
}

type StsToken struct {
	AccessKeyId     string `json:"accessKeyId,omitempty"`
	SecretAccessKey string `json:"secretAccessKey,omitempty"`
	SecurityToken   string `json:"securityToken,omitempty"`
	ExpiresAt       string `json:"expiresAt,omitempty"`
}

type ClientIdAndSecret struct {
	ClientId     string `json:"clientId,omitempty"`
	ClientSecret string `json:"clientSecret,omitempty"`
	ExpiresAt    string `json:"expiresAt,omitempty"`
}

type AccessTokenResult struct {
	AccessToken string `json:"accessToken,omitempty"`
	ExpiresAt   string `json:"expiresAt,omitempty"`
}

// SetAccessTokenResult 设置AccessTokenResult的值
func (p *Profile) SetAccessTokenResult(accessTokenResult *AccessTokenResult) error {
	if accessTokenResult == nil || (accessTokenResult.AccessToken == util.NullString && accessTokenResult.ExpiresAt == util.NullString) {
		return nil
	}
	var atStr string
	if accessTokenResult.AccessToken != util.NullString {
		if p.config.AuthEncrypt == util.FalseStr {
			atStr = accessTokenResult.AccessToken
		} else {
			cryptAt, err := util.GetDeaEncryptor(p.config.LocalDea).Encrypt([]byte(accessTokenResult.AccessToken), []byte(p.config.Crypter), []byte(p.config.Nonce))
			if err != nil {
				util.CliLogInfoAndDebug("Failed to encrypt accessToken. Cause: " + err.Error())
				return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, "AccessToken"))
			}
			atStr = base64Encode(cryptAt)
		}
	}
	if p.SsoAuth == nil {
		p.SsoAuth = &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: atStr, ExpiresAt: accessTokenResult.ExpiresAt}}
	} else {
		p.SsoAuth.AccessTokenResult = &AccessTokenResult{AccessToken: atStr, ExpiresAt: accessTokenResult.ExpiresAt}
	}
	return nil
}

// GetAccessToken 获取解密后的AccessToken
func (p *Profile) GetAccessToken() ([]byte, error) {
	if p.SsoAuth == nil || p.SsoAuth.AccessTokenResult == nil || p.SsoAuth.AccessTokenResult.AccessToken == util.NullString {
		return nil, nil
	}
	if p.config.AuthEncrypt == util.FalseStr {
		return []byte(p.SsoAuth.AccessTokenResult.AccessToken), nil
	}
	return p.decryptData(p.SsoAuth.AccessTokenResult.AccessToken)
}

// SetStsToken 加密并设置profile SsoAuth的临时StsToken
func (p *Profile) SetStsToken(akValue, skValue, stValue []byte, expiresAt string) error {
	var cryptAkStr, cryptSkStr, cryptStStr string
	var cryptAk, cryptSk, cryptSt []byte
	var err error
	if len(akValue) != 0 {
		if p.config.AuthEncrypt == util.FalseStr {
			cryptAkStr = string(akValue)
		} else {
			cryptAk, err = util.GetDeaEncryptor(p.config.LocalDea).Encrypt(akValue, []byte(p.config.Crypter), []byte(p.config.Nonce))
			if err != nil {
				util.CliLogInfoAndDebug("Failed to encrypt AK. Cause: " + err.Error())
				return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, "StsToken.AccessKeyId"))
			}
			cryptAkStr = base64Encode(cryptAk)
		}
	}
	if len(skValue) != 0 {
		if p.config.AuthEncrypt == util.FalseStr {
			cryptSkStr = string(skValue)
		} else {
			cryptSk, err = util.GetDeaEncryptor(p.config.LocalDea).Encrypt(skValue, []byte(p.config.Crypter), []byte(p.config.Nonce))
			if err != nil {
				util.CliLogInfoAndDebug("Failed to encrypt SK. Cause: " + err.Error())
				return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, "StsToken.SecretAccessKey"))
			}
			cryptSkStr = base64Encode(cryptSk)
		}
	}
	if len(stValue) != 0 {
		if p.config.AuthEncrypt == util.FalseStr {
			cryptStStr = string(stValue)
		} else {
			cryptSt, err = util.GetDeaEncryptor(p.config.LocalDea).Encrypt(stValue, []byte(p.config.Crypter), []byte(p.config.Nonce))
			if err != nil {
				util.CliLogInfoAndDebug("Failed to encrypt security token. Cause: " + err.Error())
				return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, "StsToken.SecurityToken"))
			}
			cryptStStr = base64Encode(cryptSt)
		}
	}
	if cryptAkStr != util.NullString || cryptSkStr != util.NullString || cryptStStr != util.NullString || expiresAt != util.NullString {
		if p.SsoAuth == nil {
			p.SsoAuth = &SsoAuth{StsToken: &StsToken{AccessKeyId: cryptAkStr, SecretAccessKey: cryptSkStr, SecurityToken: cryptStStr, ExpiresAt: expiresAt}}
		} else {
			p.SsoAuth.StsToken = &StsToken{AccessKeyId: cryptAkStr, SecretAccessKey: cryptSkStr, SecurityToken: cryptStStr, ExpiresAt: expiresAt}
		}
	}
	return nil
}

// GetStsToken 获取profile SsoAuth解密后的临时AKSK
func (p *Profile) GetStsToken() (ak, sk, st []byte, err error) {
	if p.SsoAuth == nil || p.SsoAuth.StsToken == nil {
		return
	}
	if p.SsoAuth.StsToken.AccessKeyId != util.NullString {
		if p.config.AuthEncrypt == util.FalseStr {
			ak = []byte(p.SsoAuth.StsToken.AccessKeyId)
		} else {
			ak, err = p.decryptData(p.SsoAuth.StsToken.AccessKeyId)
			if err != nil {
				err = util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, AccessKeyParam, err.Error()))
				return
			}
		}
	}

	if p.SsoAuth.StsToken.SecretAccessKey != util.NullString {
		if p.config.AuthEncrypt == util.FalseStr {
			sk = []byte(p.SsoAuth.StsToken.SecretAccessKey)
		} else {
			sk, err = p.decryptData(p.SsoAuth.StsToken.SecretAccessKey)
			if err != nil {
				err = util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecretKeyParam, err.Error()))
				return
			}
		}
	}
	if p.SsoAuth.StsToken.SecurityToken != util.NullString {
		if p.config.AuthEncrypt == util.FalseStr {
			st = []byte(p.SsoAuth.StsToken.SecurityToken)
		} else {
			st, err = p.decryptData(p.SsoAuth.StsToken.SecurityToken)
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
	if cas == nil || cas.ClientId == util.NullString || cas.ClientSecret == util.NullString {
		return false
	}
	expireAtTime, err := strconv.ParseInt(cas.ExpiresAt, 10, 64)
	// 避免SSO登录过程中ClientIdAndSecret过期，过期时间在300秒内的，调用接口更新ClientIdAndSecret
	return err == nil && expireAtTime > time.Now().Unix()+300
}
