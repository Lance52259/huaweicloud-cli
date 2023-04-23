// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package config

import (
	"errors"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"path/filepath"
)

// 切换nonce
func changeNonce(configuration *Configuration) error {
	nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
	if err != nil {
		util.CLIDebug("Failed to generate nonce when changing the nonce.")
		return errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessage(util.MSG_CONFIG_UPDATE_RETRY_ERROR)))
	}

	if configuration.Profiles == nil {
		configuration.Nonce = nonceStr
		return nil
	}
	newProfiles, err := changeProfiles(configuration)
	if err != nil {
		return err
	}
	configuration.Nonce = nonceStr
	configuration.Profiles = []Profile{}
	for _, profile := range newProfiles {
		profile.config = configuration
		if err := profile.SetEncryptAkAndSk(AccessKeyWithCli, SecretKeyWithCli, []byte(profile.AccessKeyId), []byte(profile.SecretAccessKey)); err != nil {
			return err
		}
		if err := profile.SetEncryptToken(XAuthTokenWithCli, []byte(profile.XAuthToken)); err != nil {
			return err
		}
		if err := profile.SetEncryptSecurityToken(SecurityTokenWithCli, []byte(profile.SecurityToken)); err != nil {
			return err
		}
		configuration.Profiles = append(configuration.Profiles, profile)
	}
	return nil
}

func changeProfiles(configuration *Configuration) (newProfiles []Profile, err error) {
	for _, profile := range configuration.Profiles {
		profile.config = configuration
		newProfile := Profile{
			config:         configuration,
			AuthMode:       profile.AuthMode,
			ProfileName:    profile.ProfileName,
			ExpiresAt:      profile.ExpiresAt,
			Region:         profile.Region,
			ProjectId:      profile.ProjectId,
			DomainId:       profile.DomainId,
			ReadTimeout:    profile.ReadTimeout,
			ConnectTimeout: profile.ConnectTimeout,
			RetryCount:     profile.RetryCount}
		ak, err := profile.GetEncryptAccessKeyId()
		if err != nil {
			util.CLIDebug("Failed to decrypt AK when changing nonce.")
			return nil, err
		}
		newProfile.AccessKeyId = string(ak)
		util.ClearByteMemory(ak)
		sk, err := profile.GetEncryptSecretAccessKey()
		if err != nil {
			util.CLIDebug("Failed to decrypt SK when changing nonce.")
			return nil, err
		}
		newProfile.SecretAccessKey = string(sk)
		util.ClearByteMemory(sk)
		xAuthToken, err := profile.GetEncryptToken()
		if err != nil {
			util.CLIDebug("Failed to decrypt token when changing nonce.")
			return nil, err
		}
		newProfile.XAuthToken = string(xAuthToken)
		util.ClearByteMemory(xAuthToken)
		st, err := profile.GetEncryptSecurityToken()
		if err != nil {
			util.CLIDebug("Failed to decrypt security token when changing nonce.")
			return nil, err
		}
		newProfile.SecurityToken = string(st)
		util.ClearByteMemory(st)
		newProfiles = append(newProfiles, newProfile)
	}
	return newProfiles, nil
}

func upgradeOldConf(configuration *Configuration) error {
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

func getDecryptProfileProjectId(conf *Configuration) error {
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
