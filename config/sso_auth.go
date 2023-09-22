// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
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
	var err error
	if accessTokenResult == nil || (accessTokenResult.AccessToken == util.NullString && accessTokenResult.ExpiresAt == util.NullString) {
		return nil
	}
	var cryptAt []byte
	if accessTokenResult.AccessToken != util.NullString {
		cryptAt, err = util.GetDeaEncryptor(p.config.LocalDea).Encrypt([]byte(accessTokenResult.AccessToken), []byte(p.config.Crypter), []byte(p.config.Nonce))
		if err != nil {
			util.CliLogInfoAndDebug("Failed to encrypt accessToken. Cause: " + err.Error())
			return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, "AccessToken"))
		}
	}
	if p.SsoAuth == nil {
		p.SsoAuth = &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: base64Encode(cryptAt), ExpiresAt: accessTokenResult.ExpiresAt}}
	} else {
		p.SsoAuth.AccessTokenResult = &AccessTokenResult{AccessToken: base64Encode(cryptAt), ExpiresAt: accessTokenResult.ExpiresAt}
	}
	return nil
}

// GetAccessToken 获取解密后的AccessToken
func (p *Profile) GetAccessToken() ([]byte, error) {
	if p.SsoAuth == nil || p.SsoAuth.AccessTokenResult == nil || p.SsoAuth.AccessTokenResult.AccessToken == util.NullString {
		return nil, nil
	}
	return p.decryptData(p.SsoAuth.AccessTokenResult.AccessToken)
}

// SetStsToken 加密并设置profile SsoAuth的临时StsToken
func (p *Profile) SetStsToken(akValue, skValue, stValue []byte, expiresAt string) error {
	var cryptAk, cryptSk, cryptSt []byte
	var err error
	if len(akValue) != 0 {
		cryptAk, err = util.GetDeaEncryptor(p.config.LocalDea).Encrypt(akValue, []byte(p.config.Crypter), []byte(p.config.Nonce))
		if err != nil {
			util.CliLogInfoAndDebug("Failed to encrypt AK. Cause: " + err.Error())
			return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, "StsToken.AccessKeyId"))
		}
	}
	if len(skValue) != 0 {
		cryptSk, err = util.GetDeaEncryptor(p.config.LocalDea).Encrypt(skValue, []byte(p.config.Crypter), []byte(p.config.Nonce))
		if err != nil {
			util.CliLogInfoAndDebug("Failed to encrypt SK. Cause: " + err.Error())
			return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, "StsToken.SecretAccessKey"))
		}
	}
	if len(stValue) != 0 {
		cryptSt, err = util.GetDeaEncryptor(p.config.LocalDea).Encrypt(stValue, []byte(p.config.Crypter), []byte(p.config.Nonce))
		if err != nil {
			util.CliLogInfoAndDebug("Failed to encrypt security token. Cause: " + err.Error())
			return util.CliTagError(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, "StsToken.SecurityToken"))
		}
	}
	if len(cryptAk) != 0 || len(cryptSk) != 0 || len(cryptSt) != 0 || expiresAt != util.NullString {
		if p.SsoAuth == nil {
			p.SsoAuth = &SsoAuth{StsToken: &StsToken{AccessKeyId: base64Encode(cryptAk), SecretAccessKey: base64Encode(cryptSk), SecurityToken: base64Encode(cryptSt), ExpiresAt: expiresAt}}
		} else {
			p.SsoAuth.StsToken = &StsToken{AccessKeyId: base64Encode(cryptAk), SecretAccessKey: base64Encode(cryptSk), SecurityToken: base64Encode(cryptSt), ExpiresAt: expiresAt}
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
		ak, err = p.decryptData(p.SsoAuth.StsToken.AccessKeyId)
		if err != nil {
			err = util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, AccessKeyWithCli, err.Error()))
			return
		}
	}

	if p.SsoAuth.StsToken.SecretAccessKey != util.NullString {
		sk, err = p.decryptData(p.SsoAuth.StsToken.SecretAccessKey)
		if err != nil {
			err = util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecretKeyWithCli, err.Error()))
			return
		}
	}
	if p.SsoAuth.StsToken.SecurityToken != util.NullString {
		st, err = p.decryptData(p.SsoAuth.StsToken.SecurityToken)
		if err != nil {
			err = util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecurityTokenWithCli, err.Error()))
		}
	}
	return
}

func (p *Profile) ResetSsoAuth() {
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
}

// IsClientIdAndSecretValid 判断ClientIdAndSecret是否可用
func IsClientIdAndSecretValid(cas *ClientIdAndSecret) bool {
	if cas == nil || cas.ClientId == util.NullString || cas.ClientSecret == util.NullString {
		return false
	}
	expireAtTime, err := strconv.ParseInt(cas.ExpiresAt, 10, 64)
	return err == nil && expireAtTime > time.Now().Unix()+300
}
