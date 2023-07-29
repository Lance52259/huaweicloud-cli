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
	for _, dea := range util.GetSupportDea() {
		inputParam := meta.InputParams{LocalDea: &meta.InputParam{Value: dea.String(), HasParsed: true}}
		c, err := createConfigureByParam(inputParam)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		err = c.changeNonce()
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Len(t, c.Nonce, util.GCMNonceLen)

		c, err = createConfigureByParam(inputParam)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true},
			Region:    &meta.InputParam{Value: "cn-north-7", HasParsed: true},
			AccessKey: &meta.InputParam{Value: "TestAK", HasParsed: true},
			SecretKey: &meta.InputParam{Value: "TestSK", HasParsed: true}}
		profile := Profile{config: c, AuthMode: meta.AkSk}
		err = setProfileValue(paramMap, &profile)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		c.modifyProfile(profile)
		err = c.changeNonce()
		assert.Nil(t, err)
		if err != nil {
			return
		}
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

func TestDecryptProfileProjectId(t *testing.T) {
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	err = c.decryptProfileProjectId()
	assert.Nil(t, err)

	profile := Profile{ProfileName: "test1", config: c}
	cryptData, _ := util.GetDeaEncryptor(c.LocalDea).Encrypt([]byte("testProjectIdValueOfNormalLength"), []byte(profile.config.Crypter), []byte(profile.config.Nonce))
	profile.ProjectId = base64Encode(cryptData)
	c.Profiles = append(c.Profiles, profile)
	err = c.decryptProfileProjectId()
	assert.Nil(t, err)
	assert.Equal(t, "testProjectIdValueOfNormalLength", c.Profiles[0].ProjectId)

	c.Profiles[0].ProjectId = "test"
	err = c.decryptProfileProjectId()
	assert.NotNil(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName))
}

func TestUpgradeOldConf(t *testing.T) {
	util.RemovePath(meta.CipherFilePath, meta.RootFolderPath, meta.ConfigPath)
	c, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = c.upgradeOldConf()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessageWithThreeParam(util.MSG_RENAME_FILE_ERROR, meta.ConfigPath, configFileBak, util.GetMessage(util.MSG_FILE_NOT_EXIST_ERROR)))))
	err = ModifyProfile(c, "test", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = saveConfiguration(c)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	oldCry := c.Crypter
	err = c.upgradeOldConf()
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName))))

	c.Profiles[0].ProjectId = util.NullString
	err = c.upgradeOldConf()
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessage(util.MSG_CONFIG_UPDATE_RETRY_ERROR))))

	c.CryptKey = oldCry
	err = c.upgradeOldConf()
	assert.Nil(t, err)
	assert.Empty(t, c.Profiles[0].ProjectId)
	util.RemovePath(meta.CipherFilePath, meta.RootFolderPath, meta.ConfigPath)
}
