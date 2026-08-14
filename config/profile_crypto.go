// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package config

import (
	"hwcloudcli/util"
)

// 重新加密profile中的认证参数
func (p *Profile) reEncryptAuthParams() error {
	var err error
	if err = p.SetAkAndSk(AccessKeyParam, SecretKeyParam, []byte(p.AccessKeyId), []byte(p.SecretAccessKey)); err != nil {
		return err
	}
	if err = p.SetToken(XAuthTokenParam, []byte(p.XAuthToken)); err != nil {
		return err
	}
	if err = p.SetSecToken(SecurityTokenParam, []byte(p.SecurityToken)); err != nil {
		return err
	}
	if p.SsoAuth == nil {
		return nil
	}
	if err = p.SetAccessTokenResult(p.SsoAuth.AccessTokenResult); err != nil {
		return err
	}
	if p.SsoAuth.StsToken == nil {
		return nil
	}
	return p.SetStsToken([]byte(p.SsoAuth.StsToken.AccessKeyId), []byte(p.SsoAuth.StsToken.SecretAccessKey),
		[]byte(p.SsoAuth.StsToken.SecurityToken), p.SsoAuth.StsToken.ExpiresAt)
}

// 重新将configuration中各配置项的认证参数及custom参数加密
func (c *configuration) reEncryptProfiles() error {
	if len(c.Profiles) == 0 {
		return nil
	}
	var err error
	for i := range c.Profiles {
		c.Profiles[i].SetConfiguration(c)
		if err = c.Profiles[i].reEncryptAuthParams(); err != nil {
			return util.CliTagError(err)
		}
		if err = c.Profiles[i].reEncryptCustoms(); err != nil {
			return util.CliTagError(err)
		}
	}
	return nil
}

// 将configuration中各配置项的认证参数及custom参数解密，以便重新加密
func (c *configuration) decryptProfiles() error {
	if len(c.Profiles) == 0 {
		return nil
	}
	var err error
	for i := range c.Profiles {
		c.Profiles[i].SetConfiguration(c)
		if err = c.Profiles[i].decryptAuthParams(); err != nil {
			return err
		}
		if err = c.Profiles[i].decryptCustoms(); err != nil {
			return err
		}
	}
	return nil
}

// 解密profile中的认证参数
func (p *Profile) decryptAuthParams() error {
	ak, sk, st, err := p.GetAKSKSecToken()
	if err != nil {
		util.CLIDebug("Failed to get AK/SK when decrypt.")
		return err
	}
	p.AccessKeyId = SecureBytes(copyBytes(ak))
	p.SecretAccessKey = SecureBytes(copyBytes(sk))
	p.SecurityToken = SecureBytes(copyBytes(st))
	util.ClearByteMemory(ak, sk, st)
	xAuthToken, err := p.GetToken()
	if err != nil {
		util.CLIDebug("Failed to get token when decrypt.")
		return util.UseTagError(err)
	}
	p.XAuthToken = SecureBytes(copyBytes(xAuthToken))
	util.ClearByteMemory(xAuthToken)
	if p.SsoAuth == nil {
		return nil
	}
	if p.SsoAuth.AccessTokenResult != nil {
		at, err := p.GetAccessToken()
		if err != nil {
			util.CLIDebug("Failed to get accessToken when decrypt.")
			return err
		}
		p.SsoAuth.AccessTokenResult.AccessToken = SecureBytes(copyBytes(at))
		util.ClearByteMemory(at)
	}
	if p.SsoAuth.StsToken == nil {
		return nil
	}
	ssoAk, ssoSk, ssoSt, err := p.GetStsToken()
	if err != nil {
		util.CLIDebug("Failed to get stsToken when decrypt.")
		return err
	}
	p.SsoAuth.StsToken.AccessKeyId = SecureBytes(copyBytes(ssoAk))
	p.SsoAuth.StsToken.SecretAccessKey = SecureBytes(copyBytes(ssoSk))
	p.SsoAuth.StsToken.SecurityToken = SecureBytes(copyBytes(ssoSt))
	util.ClearByteMemory(ssoAk, ssoSk, ssoSt)
	return nil
}
