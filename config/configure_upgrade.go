// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package config

import (
	"hwcloudcli/meta"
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
func (p *Profile) reEncryptAuths() error {
	var err error
	if err = p.SetEncryptAkAndSk(AccessKeyWithCli, SecretKeyWithCli, []byte(p.AccessKeyId), []byte(p.SecretAccessKey)); err != nil {
		return err
	}
	if err = p.SetEncryptToken(XAuthTokenWithCli, []byte(p.XAuthToken)); err != nil {
		return err
	}
	return p.SetEncryptSecurityToken(SecurityTokenWithCli, []byte(p.SecurityToken))
}

// 重新将configuration中各配置项的认证参数及custom参数加密
func (c *configuration) reEncryptProfiles() error {
	if len(c.Profiles) == 0 {
		return nil
	}
	var err error
	for i := range c.Profiles {
		c.Profiles[i].SetConfiguration(c)
		if err = c.Profiles[i].reEncryptAuths(); err != nil {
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
		if err = c.Profiles[i].decryptAuths(); err != nil {
			return util.UseTagError(err)
		}
		if err = c.Profiles[i].decryptCustoms(); err != nil {
			return util.UseTagError(err)
		}
	}
	return nil
}

// 解密profile中的认证参数
func (p *Profile) decryptAuths() error {
	ak, err := p.GetEncryptAccessKeyId()
	if err != nil {
		util.CLIDebug("Failed to decrypt AK when changing nonce.")
		return err
	}
	p.AccessKeyId = string(ak)
	util.ClearByteMemory(ak)
	sk, err := p.GetEncryptSecretAccessKey()
	if err != nil {
		util.CLIDebug("Failed to decrypt SK when changing nonce.")
		return err
	}
	p.SecretAccessKey = string(sk)
	util.ClearByteMemory(sk)
	xAuthToken, err := p.GetEncryptToken()
	if err != nil {
		util.CLIDebug("Failed to decrypt token when changing nonce.")
		return err
	}
	p.XAuthToken = string(xAuthToken)
	util.ClearByteMemory(xAuthToken)
	st, err := p.GetEncryptSecurityToken()
	if err != nil {
		util.CLIDebug("Failed to decrypt security token when changing nonce.")
		return err
	}
	p.SecurityToken = string(st)
	util.ClearByteMemory(st)
	return nil
}

func (c *configuration) upgradeOldConf() error {
	// 将旧的config.json备份
	configPathBak := filepath.Join(meta.RootPath, configFileBak)
	err := util.CopyFile(meta.ConfigPath, configPathBak)
	if err != nil {
		util.CLIDebug("Failed to copy file. Cause: " + err.Error())
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessageWithThreeParam(util.MSG_RENAME_FILE_ERROR, meta.ConfigPath, configPathBak, err.Error())))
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
		util.RemovePath(meta.CipherFilePath, meta.RootFolderPath)
		_ = util.RenamePath(configPathBak, meta.ConfigPath)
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
