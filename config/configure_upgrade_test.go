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
	newConfigure := &Configuration{}
	err := changeNonce(newConfigure)
	assert.Nil(t, err)
	assert.Len(t, newConfigure.Nonce, util.WorkCrypterLen)

	newConfigure, err = CreateConfiguration()
	assert.Nil(t, err)
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: "test", HasParsed: true},
		Region:    &meta.InputParam{Value: "cn-north-7", HasParsed: true},
		AccessKey: &meta.InputParam{Value: "TestAK", HasParsed: true},
		SecretKey: &meta.InputParam{Value: "TestSK", HasParsed: true}}
	profile := Profile{config: newConfigure, AuthMode: meta.AkSk}
	err = setProfileValue(paramMap, &profile)
	assert.Nil(t, err)
	newConfigure.modifyProfile(profile)
	err = changeNonce(newConfigure)
	assert.Nil(t, err)
	resultProfile, flag := newConfigure.GetProfile("test")
	assert.True(t, flag)
	akTemp, err := resultProfile.GetEncryptAccessKeyId()
	assert.Nil(t, err)
	assert.Equal(t, "TestAK", string(akTemp))
	skTemp, err := resultProfile.GetEncryptSecretAccessKey()
	assert.Nil(t, err)
	assert.Equal(t, "TestSK", string(skTemp))
}

func TestGetDecryptProfileProjectId(t *testing.T) {
	configuration, err := CreateConfiguration()
	assert.Nil(t, err)
	err = getDecryptProfileProjectId(configuration)
	assert.Nil(t, err)

	profile := Profile{ProfileName: "test1", config: configuration}
	cryptData, _ := util.AesEncrypt([]byte("testProjectIdValueOfNormalLength"), []byte(profile.config.Crypter), []byte(profile.config.Nonce), util.GCM)
	profile.ProjectId = base64Encode(cryptData)
	configuration.Profiles = append(configuration.Profiles, profile)
	err = getDecryptProfileProjectId(configuration)
	assert.Nil(t, err)
	assert.Equal(t, "testProjectIdValueOfNormalLength", configuration.Profiles[0].ProjectId)

	configuration.Profiles[0].ProjectId = "test"
	err = getDecryptProfileProjectId(configuration)
	assert.NotNil(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName))
}

func TestUpgradeOldConf(t *testing.T) {
	util.RemovePath(meta.CipherFilePath, meta.RootFolderPath, meta.ConfigPath)
	err := upgradeOldConf(&Configuration{})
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
