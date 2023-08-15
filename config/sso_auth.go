// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package config

import (
	"errors"
	"hwcloudcli/util"
)

type SsoAuth struct {
	ClientIdAndSecret *ClientIdAndSecret `json:"clientIdAndSecret,omitempty"`
	AccessTokenResult *AccessTokenResult `json:"accessTokenResult,omitempty"`
	AccountId         string             `json:"accountId,omitempty"`
	AgencyUrn         string             `json:"agencyUrn,omitempty"`
}

type ClientIdAndSecret struct {
	ClientId     string `json:"clientId,omitempty"`
	ClientSecret string `json:"clientSecret,omitempty"`
}

type AccessTokenResult struct {
	AccessToken string `json:"accessToken,omitempty"`
	ExpireAt    string `json:"expireAt,omitempty"`
}

// 设置AccessTokenResult的值
func (p *Profile) SetEncryptAccessTokenResult(accessTokenResult *AccessTokenResult) error {
	var err error
	if accessTokenResult == nil {
		return nil
	}
	if accessTokenResult.AccessToken != util.NullString {
		err = p.SetEncryptAccessToken([]byte(accessTokenResult.AccessToken))
		if err != nil {
			util.CliLogError("Failed to encrypt accessToken. Cause: " + err.Error())
			return errors.New(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, "AccessToken"))
		}
	}
	if accessTokenResult.ExpireAt != util.NullString {
		if p.SsoAuth == nil {
			p.SsoAuth = &SsoAuth{AccessTokenResult: &AccessTokenResult{ExpireAt: accessTokenResult.ExpireAt}}
			return nil
		}
		if p.SsoAuth.AccessTokenResult == nil {
			p.SsoAuth.AccessTokenResult = &AccessTokenResult{ExpireAt: accessTokenResult.ExpireAt}
			return nil
		}
		p.SsoAuth.AccessTokenResult.ExpireAt = accessTokenResult.ExpireAt
	}
	return nil
}

// 加密存储AccessToken
func (p *Profile) SetEncryptAccessToken(accessToken []byte) error {
	var cryptAt []byte
	var err error
	if len(accessToken) != 0 {
		cryptAt, err = util.GetDeaEncryptor(p.config.LocalDea).Encrypt(accessToken, []byte(p.config.Crypter), []byte(p.config.Nonce))
		if err != nil {
			util.CliLogError("Failed to encrypt accessToken. Cause: " + err.Error())
			return errors.New(util.GetMessageWithOneParam(util.MSG_SET_CONFIGURE_CONTENT_PARAM_ERROR, "AccessToken"))
		}
		if p.SsoAuth == nil {
			p.SsoAuth = &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: base64Encode(cryptAt)}}
			return nil
		}
		if p.SsoAuth.AccessTokenResult == nil {
			p.SsoAuth.AccessTokenResult = &AccessTokenResult{AccessToken: base64Encode(cryptAt)}
			return nil
		}
		p.SsoAuth.AccessTokenResult.AccessToken = base64Encode(cryptAt)
	}
	return nil
}

// 获取解密后的AccessToken
func (p Profile) GetEncryptAccessToken() ([]byte, error) {
	if p.SsoAuth == nil || p.SsoAuth.AccessTokenResult == nil || p.SsoAuth.AccessTokenResult.AccessToken == util.NullString {
		return nil, nil
	}
	bytes, err := base64Decode(p.SsoAuth.AccessTokenResult.AccessToken)
	if err != nil {
		return nil, err
	}
	return util.GetDeaEncryptor(p.config.LocalDea).Decrypt(bytes, []byte(p.config.Crypter), []byte(p.config.Nonce))
}
