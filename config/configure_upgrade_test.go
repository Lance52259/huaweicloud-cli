// Copyright (c) Huawei Technologies Co., Ltd. 2021-2024. All rights reserved.
package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"testing"
)

func TestChangeNonce(t *testing.T) {
	for _, dea := range util.GetSupportDea() {
		inputParam := common.InputParams{LocalDea: &common.InputParam{Value: dea.String(), HasParsed: true}}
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
		profile := Profile{config: c, AuthMode: common.AkSk}
		err = setProfileValue(defaultParamMap, &profile)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		c.addProfile(profile)
		err = c.changeNonce()
		assert.Nil(t, err)
		if err != nil {
			return
		}
		resultProfile, flag := c.GetProfile("test")
		assert.True(t, flag)
		akTemp, err := resultProfile.getAK()
		assert.Nil(t, err)
		assert.Equal(t, "TestAK", string(akTemp))
		skTemp, err := resultProfile.getSK()
		assert.Nil(t, err)
		assert.Equal(t, "TestSK", string(skTemp))
	}
}

func TestDecryptProfileProjectId(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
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

func TestDecryptAuthParams(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	profile := Profile{
		ProfileName:     "test1",
		AccessKeyId:     "testAk",
		SecretAccessKey: "testSk",
		SecurityToken:   "testSt",
		XAuthToken:      "testToken",
		SsoAuth: &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: "testAt", ExpiresAt: "1"},
			StsToken: &StsToken{
				AccessKeyId:     "testSsoAk",
				SecretAccessKey: "testSsoSk",
				SecurityToken:   "testSsoSt",
				ExpiresAt:       "2"}}, config: c}
	err = profile.reEncryptAuthParams()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = profile.decryptAuthParams()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testAk", profile.AccessKeyId)
	assert.Equal(t, "testSk", profile.SecretAccessKey)
	assert.Equal(t, "testSt", profile.SecurityToken)
	assert.Equal(t, "testToken", profile.XAuthToken)
	assert.Equal(t, "testSsoAk", profile.SsoAuth.StsToken.AccessKeyId)
	assert.Equal(t, "testSsoSk", profile.SsoAuth.StsToken.SecretAccessKey)
	assert.Equal(t, "testSsoSt", profile.SsoAuth.StsToken.SecurityToken)
	assert.Equal(t, "2", profile.SsoAuth.StsToken.ExpiresAt)
	assert.Equal(t, "testAt", profile.SsoAuth.AccessTokenResult.AccessToken)
	assert.Equal(t, "1", profile.SsoAuth.AccessTokenResult.ExpiresAt)
}

func TestUpgradeOldConf(t *testing.T) {
	util.RemovePath(common.CipherFilePath, common.RootFolderPath, common.ConfigPath)
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = c.upgradeOldConf()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessageWithThreeParam(util.MSG_RENAME_FILE_ERROR, common.ConfigPath, configFileBak, util.GetMessage(util.MSG_FILE_NOT_EXIST_ERROR)))))
	err = ModifyProfile(c, "test", buildConfigParamMap())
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
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName))))

	c.Profiles[0].ProjectId = util.NullString
	err = c.upgradeOldConf()
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_CONFIG_SAVE_FILE_ERROR, util.GetMessage(util.MSG_CONFIG_UPDATE_RETRY_ERROR))))

	c.CryptKey = oldCry
	err = c.upgradeOldConf()
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, c.Profiles[0].ProjectId)
	util.RemovePath(common.CipherFilePath, common.RootFolderPath, common.ConfigPath)
}
