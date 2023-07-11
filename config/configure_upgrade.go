// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package config

import (
	"errors"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"path/filepath"
)

// 切换nonce
func changeNonce(c *configuration) error {
	nonceStr, err := util.GenerateRandomData(util.GetDeaEncryptor(c.LocalDea).GetNonceLen())
	if err != nil {
		util.CLIDebug("Failed to generate nonce when changing the nonce.")
		return errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessage(util.MSG_CONFIG_UPDATE_RETRY_ERROR)))
	}
	newProfiles, err := decryptProfiles(c)
	if err != nil {
		return err
	}
	c.Nonce = nonceStr
	return reEncryptProfiles(c, newProfiles)
}

// 重新加密profile中的敏感信息
func setProfileEncryptContent(p *Profile) error {
	var err error
	if err = p.SetEncryptAkAndSk(AccessKeyWithCli, SecretKeyWithCli, []byte(p.AccessKeyId), []byte(p.SecretAccessKey)); err != nil {
		return err
	}
	if err = p.SetEncryptToken(XAuthTokenWithCli, []byte(p.XAuthToken)); err != nil {
		return err
	}
	return p.SetEncryptSecurityToken(SecurityTokenWithCli, []byte(p.SecurityToken))
}

// 重新加密profile中的敏感信息
func reEncryptProfiles(c *configuration, originProfiles []Profile) error {
	if len(originProfiles) == 0 {
		return nil
	}
	c.Profiles = []Profile{}
	var err error
	for _, profile := range originProfiles {
		profile.config = c
		if err = setProfileEncryptContent(&profile); err != nil {
			return err
		}
		c.Profiles = append(c.Profiles, profile)
	}
	originProfiles = nil
	return nil
}

// 将profile中的敏感信息解密，以便重新加密
func decryptProfiles(c *configuration) ([]Profile, error) {
	var newProfiles []Profile
	for _, profile := range c.Profiles {
		profile.config = c
		ak, err := profile.GetEncryptAccessKeyId()
		if err != nil {
			util.CLIDebug("Failed to decrypt AK when changing nonce.")
			return newProfiles, err
		}
		profile.AccessKeyId = string(ak)
		util.ClearByteMemory(ak)
		sk, err := profile.GetEncryptSecretAccessKey()
		if err != nil {
			util.CLIDebug("Failed to decrypt SK when changing nonce.")
			return newProfiles, err
		}
		profile.SecretAccessKey = string(sk)
		util.ClearByteMemory(sk)
		xAuthToken, err := profile.GetEncryptToken()
		if err != nil {
			util.CLIDebug("Failed to decrypt token when changing nonce.")
			return newProfiles, err
		}
		profile.XAuthToken = string(xAuthToken)
		util.ClearByteMemory(xAuthToken)
		st, err := profile.GetEncryptSecurityToken()
		if err != nil {
			util.CLIDebug("Failed to decrypt security token when changing nonce.")
			return newProfiles, err
		}
		profile.SecurityToken = string(st)
		util.ClearByteMemory(st)
		newProfiles = append(newProfiles, profile)
	}
	return newProfiles, nil
}

func upgradeOldConf(configuration *configuration) error {
	// 将旧的config.json备份
	configPathBak := filepath.Join(meta.RootPath, configFileBak)
	err := util.CopyFile(meta.ConfigPath, configPathBak)
	if err != nil {
		util.CLIDebug("Failed to copy file. Cause: " + err.Error())
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessageWithThreeParam(util.MSG_RENAME_FILE_ERROR, meta.ConfigPath, configPathBak, err.Error())))
	}
	defer util.RemovePath(configPathBak)

	configuration.Crypter = configuration.CryptKey
	configuration.CryptKey = util.NullString
	// 将projectId转换为明文存储
	err = getDecryptProfileProjectId(configuration)
	if err != nil {
		util.CLIDebug("Failed to obtain project ID. Cause: " + err.Error())
		return util.CliTagError(err)
	}
	if err = saveConfiguration(configuration); err != nil {
		util.RemovePath(meta.CipherFilePath, meta.RootFolderPath)
		util.RenamePath(configPathBak, meta.ConfigPath)
	}
	return err
}

func getDecryptProfileProjectId(conf *configuration) error {
	if len(conf.Profiles) > 0 {
		var profilesNew []Profile
		for _, profile := range conf.Profiles {
			profile.config = conf
			projectId, err := profile.GetProjectId()
			if err != nil {
				return err
			}
			profile.ProjectId = projectId
			profilesNew = append(profilesNew, profile)
		}
		conf.Profiles = profilesNew
	}
	return nil
}
