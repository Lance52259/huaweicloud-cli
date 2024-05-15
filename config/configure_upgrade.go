// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2021-2024. All rights reserved.
package config

import (
	"hwcloudcli/common"
	"hwcloudcli/util"
	"path/filepath"
)

// 切换nonce
func (c *configuration) changeNonce() error {
	nonceStr, err := util.GenerateRandomData(util.GetDeaEncryptor(c.LocalDea).GetNonceLen())
	if err != nil {
		util.CLIDebug("Failed to generate nonce when changing the nonce.")
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessage(util.MSG_CONFIG_UPDATE_RETRY_ERROR)))
	}
	if err = c.decryptProfiles(); err != nil {
		return err
	}
	c.Nonce = nonceStr
	return c.reEncryptProfiles()
}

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
	// 处理sso相关认证参数
	if p.SsoAuth == nil {
		return nil
	}
	if err = p.SetAccessTokenResult(p.SsoAuth.AccessTokenResult); err != nil {
		return err
	}
	if p.SsoAuth.StsToken == nil {
		return nil
	}
	if err = p.SetStsToken([]byte(p.SsoAuth.StsToken.AccessKeyId), []byte(p.SsoAuth.StsToken.SecretAccessKey),
		[]byte(p.SsoAuth.StsToken.SecurityToken), p.SsoAuth.StsToken.ExpiresAt); err != nil {
		return err
	}
	return nil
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
	p.AccessKeyId = string(ak)
	p.SecretAccessKey = string(sk)
	p.SecurityToken = string(st)
	util.ClearByteMemory(ak, sk, st)
	xAuthToken, err := p.GetToken()
	if err != nil {
		util.CLIDebug("Failed to get token when decrypt.")
		return util.UseTagError(err)
	}
	p.XAuthToken = string(xAuthToken)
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
		p.SsoAuth.AccessTokenResult.AccessToken = string(at)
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
	if p.SsoAuth == nil || p.SsoAuth.StsToken == nil {
		return nil
	}
	p.SsoAuth.StsToken.AccessKeyId = string(ssoAk)
	p.SsoAuth.StsToken.SecretAccessKey = string(ssoSk)
	p.SsoAuth.StsToken.SecurityToken = string(ssoSt)
	util.ClearByteMemory(ssoAk, ssoSk, ssoSt)
	return nil
}

func (c *configuration) upgradeOldConf() error {
	// 将旧的config.json备份
	configPathBak := filepath.Join(common.RootPath, configFileBak)
	err := util.CopyFile(common.ConfigPath, configPathBak)
	if err != nil {
		util.CLIDebug("Failed to copy file. Cause: " + err.Error())
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessageWithThreeParam(util.MSG_RENAME_FILE_ERROR, common.ConfigPath, configPathBak, err.Error())))
	}
	defer util.RemovePath(configPathBak)

	c.Crypter = c.CryptKey
	c.CryptKey = util.NullString
	// 将projectId转换为明文存储
	err = c.decryptProfileProjectId()
	if err != nil {
		util.CLIDebug("Failed to obtain project ID. Cause: " + err.Error())
		return util.CliTagError(err)
	}
	if err = saveConfiguration(c); err != nil {
		util.RemovePath(common.CipherFilePath, common.RootFolderPath)
		_ = util.RenamePath(configPathBak, common.ConfigPath)
	}
	return err
}

// 将早期加密存储的项目id解密
func (c *configuration) decryptProfileProjectId() error {
	if len(c.Profiles) == 0 {
		return nil
	}
	var err error
	for i := range c.Profiles {
		c.Profiles[i].SetConfiguration(c)
		if c.Profiles[i].ProjectId, err = c.Profiles[i].GetProjectId(); err != nil {
			return err
		}
	}
	return nil
}
