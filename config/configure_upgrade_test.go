// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package config

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "testing"
)

func TestChangeNonce(t *testing.T) {
    newConfigure := Configuration{}
    var err error
    err = changeNonce(&newConfigure)
    assert.Nil(t, err)
    assert.Len(t, newConfigure.Nonce, util.WorkCrypterLen)

    newConfigure, err = CreateConfiguration()
    assert.Nil(t, err)
    paramMap := meta.UserParams{ProfileField: &meta.UserParamValue{Value: "test", HasParsed: true},
        Region:    &meta.UserParamValue{Value: "cn-north-7", HasParsed: true},
        AccessKey: &meta.UserParamValue{Value: "TestAK", HasParsed: true},
        SecretKey: &meta.UserParamValue{Value: "TestSK", HasParsed: true}}
    profile := Profile{config: &newConfigure, AuthMode: meta.AkSk}
    err = setProfileValue(paramMap, &profile)
    assert.Nil(t, err)
    newConfigure.modifyProfile(profile)
    err = changeNonce(&newConfigure)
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

func TestDecryptProfileProjectId(t *testing.T) {
    configuration, err := CreateConfiguration()
    assert.Nil(t, err)
    err = decryptProfileProjectId(&configuration)
    assert.Nil(t, err)

    profile1 := Profile{ProfileName: "test1", config: &configuration}
    cryptData, _ := util.AesEncrypt([]byte("projectIdxxxxxxxxxxxxxxxxxxxx001"), []byte(profile1.config.Crypter), []byte(profile1.config.Nonce), util.GCM)
    profile1.ProjectId = util.Base64Encode(cryptData)
    configuration.Profiles = append(configuration.Profiles, profile1)
    err = decryptProfileProjectId(&configuration)
    assert.Nil(t, err)
    assert.Equal(t, "projectIdxxxxxxxxxxxxxxxxxxxx001", configuration.Profiles[0].ProjectId)

    configuration.Profiles[0].ProjectId = "test"
    err = decryptProfileProjectId(&configuration)
    assert.NotNil(t, err, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR, util.CliShortName))
}

func TestUpgradeOldConf(t *testing.T) {
    _, err := upgradeOldConf(Configuration{})
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_CONTENT_PARSE_FAILED_ERROR, util.CliShortName)).Error())

    _, err = Set(paramMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    defer util.RemovePath(meta.ConfigPath, meta.RootsFilePath, meta.RootKeyPath)
    configuration, err := GetConfiguration()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    _, err = upgradeOldConf(configuration)
    assert.EqualError(t, err, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR, util.CliShortName)).Error())

    configuration.Profiles[0].ProjectId = util.NullString
    _, err = upgradeOldConf(configuration)
    assert.EqualError(t, err, util.CliError.FormatError(util.GetMessage(util.MSG_SAVE_CONFIG_CONFIGURATION_CONTENT_UPDATE_ERROR)).Error())

    configuration.CryptKey = configuration.Crypter
    conf, err := upgradeOldConf(configuration)
    assert.Nil(t, err)
    assert.Equal(t, util.NullString, conf.Profiles[0].ProjectId)
}
