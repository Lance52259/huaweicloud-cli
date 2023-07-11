// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"testing"
)

func TestChangeNonce(t *testing.T) {
	for _, dea := range util.SupportedDea {
		c, err := CreateConfigurationByDea(dea)
		assert.Nil(t, err)
		err = changeNonce(c)
		assert.Nil(t, err)
		assert.Len(t, c.Nonce, util.GCMNonceLen)

		c, err = CreateConfigurationByDea(dea)
		assert.Nil(t, err)
		paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true},
			Region:    &meta.InputParam{Value: "cn-north-7", HasParsed: true},
			AccessKey: &meta.InputParam{Value: "TestAK", HasParsed: true},
			SecretKey: &meta.InputParam{Value: "TestSK", HasParsed: true}}
		profile := Profile{config: c, AuthMode: meta.AkSk}
		err = setProfileValue(paramMap, &profile)
		assert.Nil(t, err)
		c.modifyProfile(profile)
		err = changeNonce(c)
		assert.Nil(t, err)
		resultProfile, flag := c.GetProfile("test")
		assert.True(t, flag)
		akTemp, err := resultProfile.GetEncryptAccessKeyId()
		assert.Nil(t, err)
		assert.Equal(t, "TestAK", string(akTemp))
		skTemp, err := resultProfile.GetEncryptSecretAccessKey()
		assert.Nil(t, err)
		assert.Equal(t, "TestSK", string(skTemp))
	}
}

func TestGetDecryptProfileProjectId(t *testing.T) {
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	err = getDecryptProfileProjectId(c)
	assert.Nil(t, err)

	profile := Profile{ProfileName: "test1", config: c}
	cryptData, _ := util.GetDeaEncryptor(c.LocalDea).Encrypt([]byte("testProjectIdValueOfNormalLength"), []byte(profile.config.Crypter), []byte(profile.config.Nonce))
	profile.ProjectId = base64Encode(cryptData)
	c.Profiles = append(c.Profiles, profile)
	err = getDecryptProfileProjectId(c)
	assert.Nil(t, err)
	assert.Equal(t, "testProjectIdValueOfNormalLength", c.Profiles[0].ProjectId)

	c.Profiles[0].ProjectId = "test"
	err = getDecryptProfileProjectId(c)
	assert.NotNil(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName))
}

func TestUpgradeOldConf(t *testing.T) {
	util.RemovePath(meta.CipherFilePath, meta.RootFolderPath, meta.ConfigPath)
	err := upgradeOldConf(&configuration{})
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessageWithThreeParam(util.MSG_RENAME_FILE_ERROR, meta.ConfigPath, configFileBak, util.GetMessage(util.MSG_FILE_NOT_EXIST_ERROR)))))
	configuration, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ModifyProfile(configuration, "test", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = saveConfiguration(configuration)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	oldCry := configuration.Crypter
	err = upgradeOldConf(configuration)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName))))

	configuration.Profiles[0].ProjectId = util.NullString
	err = upgradeOldConf(configuration)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessage(util.MSG_CONFIG_UPDATE_RETRY_ERROR))))

	configuration.CryptKey = oldCry
	err = upgradeOldConf(configuration)
	assert.Nil(t, err)
	assert.Empty(t, configuration.Profiles[0].ProjectId)
	util.RemovePath(meta.CipherFilePath, meta.RootFolderPath, meta.ConfigPath)
}
