// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"testing"
)

func TestSetCustomParam_ConfNotExist(t *testing.T) {
	testParams := meta.InputParams{ProfileFieldWithCli: &meta.InputParam{Value: "testCustom01", HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError("test")}
	setCustomParam(conf, testParams)
	assert.False(t, util.IsPathExist(meta.ConfigPath))
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	setCustomParam(conf, testParams)
	assert.False(t, util.IsPathExist(meta.ConfigPath))
}

func TestSetCustomParam_NoProfiles(t *testing.T) {
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	setCustomParam(&Conf{Configuration: c}, meta.InputParams{})
	assert.False(t, util.IsPathExist(meta.ConfigPath))
}

func TestSetCustomParam(t *testing.T) {
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: "testCustom", HasParsed: true},
		AccessKey: &meta.InputParam{Value: "TESTACCESSKEYIDVALUE", HasParsed: true},
		SecretKey: &meta.InputParam{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true}}
	c, err := createConfigurationForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = saveConfiguration(c)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer util.RemovePath(meta.RootFolderPath, meta.CipherFilePath, meta.ConfigPath)
	conf := &Conf{Configuration: c}
	testParams := meta.InputParams{ProfileFieldWithCli: &meta.InputParam{Value: "testCustom01", HasParsed: true}}
	setCustomParam(conf, testParams)
	err = conf.GetProfileByConf(testParams[ProfileFieldWithCli].Value)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, testParams[ProfileFieldWithCli].Value)))

	testParams[ProfileFieldWithCli].Value = "testCustom"
	setCustomParam(conf, testParams)
	conf.GetConfigurationByFile()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	profile, ok := conf.Configuration.GetProfile(testParams[ProfileFieldWithCli].Value)
	assert.True(t, ok)
	assert.Nil(t, profile.CustomParam)

	setCustomParam(conf, meta.InputParams{})
	conf.GetConfigurationByFile()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	profile, ok = conf.Configuration.GetProfile(conf.Configuration.CurrentProfile)
	assert.True(t, ok)
	assert.Nil(t, profile.CustomParam)

	util.RemovePath(meta.RootFolderPath)
	setCustomParam(conf, testParams)
	conf.GetConfigurationByFile()
	util.EqualError(t, conf.GetErr, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
		util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName))))
}

func createConfigurationAndAddCustomParamForTest() (*configuration, error) {
	paramMap := meta.InputParams{ProfileField: &meta.InputParam{Value: "testCustom", HasParsed: true},
		AccessKey: &meta.InputParam{Value: "TESTACCESSKEYIDVALUE", HasParsed: true},
		SecretKey: &meta.InputParam{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true}}
	c, err := createConfigurationForTest(paramMap)
	if err != nil {
		return nil, err
	}
	p, got := c.GetProfile("testCustom")
	if !got {
		return nil, err
	}
	if p.CustomParam == nil {
		p.CustomParam = Customs{}
	}
	paramValue, err := p.SetEncryptCustomValue("aa", []byte("testA"))
	if err != nil {
		return nil, err
	}
	p.CustomParam["aa"] = &CustomValue{Value: paramValue, IsEncrypted: true}
	p.CustomParam["bb"] = &CustomValue{Value: "testB", IsEncrypted: false}
	c.modifyProfile(p)
	return c, nil
}

func TestDeleteProfileCustomParam(t *testing.T) {
	c, err := createConfigurationAndAddCustomParamForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = saveConfiguration(c)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	deleteProfileCustomParam(c, "test", "aa")
	assert.Len(t, c.Profiles, 1)
	assert.Equal(t, "testCustom", c.CurrentProfile)
	assert.Len(t, c.Profiles[0].CustomParam, 2)

	deleteProfileCustomParam(c, "testCustom", "test")
	assert.Len(t, c.Profiles, 1)
	assert.Equal(t, "testCustom", c.CurrentProfile)
	assert.Len(t, c.Profiles[0].CustomParam, 2)

	deleteProfileCustomParam(c, "testCustom", "aa")
	assert.Len(t, c.Profiles, 1)
	assert.Equal(t, "testCustom", c.CurrentProfile)
	assert.Len(t, c.Profiles[0].CustomParam, 1)

	deleteProfileCustomParam(c, "testCustom", util.NullString)
	assert.Nil(t, c.Profiles[0].CustomParam)
	util.RemovePath(meta.CipherFilePath, meta.RootFolderPath, meta.ConfigPath)
}

func TestGetCustomParamValue(t *testing.T) {
	c, err := createConfigurationAndAddCustomParamForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	customValue := &meta.InputParam{Value: "custom.test"}
	err = GetCustomParamValue(Profile{CustomParam: nil, ProfileName: "test"}, "rr", customValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CUSTOM_PARAM_CAN_NOT_FIND_IN_PROFILE_ERROR, "test", "rr", util.CliShortName, "test")))

	p, got := c.GetProfile("testCustom")
	if !got {
		return
	}
	err = GetCustomParamValue(p, "rr", customValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CUSTOM_PARAM_CAN_NOT_FIND_IN_PROFILE_ERROR, "testCustom", "rr", util.CliShortName, "testCustom")))

	customValue = &meta.InputParam{Value: "custom.bb"}
	err = GetCustomParamValue(p, "rr", customValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testB", customValue.Value)

	customValue = &meta.InputParam{Value: "custom.aa"}
	err = GetCustomParamValue(p, "rr", customValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testA", customValue.Value)
	assert.True(t, customValue.IsEncrypt)
}

func TestProcessSensitiveCustomValue(t *testing.T) {
	c, err := createConfigurationAndAddCustomParamForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p, got := c.GetProfile("testCustom")
	if !got {
		return
	}
	err = p.purifyCustomValue()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.AnonymousString, p.CustomParam["aa"].Value)
	assert.Equal(t, "testB", p.CustomParam["bb"].Value)
}

func TestIsCustom(t *testing.T) {
	isCustom := IsCustom("test")
	assert.False(t, isCustom)

	isCustom = IsCustom("custom.test")
	assert.True(t, isCustom)

	isCustom = IsCustom("a.custom.test")
	assert.False(t, isCustom)

	isCustom = IsCustom("Custom.test")
	assert.False(t, isCustom)
}

func TestGetCustomProfileByProfileName(t *testing.T) {
	c, err := createConfigurationAndAddCustomParamForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &Conf{Configuration: c}
	profileName := &meta.InputParam{Value: "custom.testCustom"}
	err = GetCustomProfileByProfileName(conf, profileName, ProfileFieldWithCli)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value)))

	profileName = &meta.InputParam{Value: util.NullString}
	err = GetCustomProfileByProfileName(conf, profileName, ProfileFieldWithCli)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, ProfileFieldWithCli)))

	profileName = &meta.InputParam{Value: "testCustom"}
	err = GetCustomProfileByProfileName(conf, profileName, ProfileFieldWithCli)
	assert.Nil(t, err)

	profileName = &meta.InputParam{Value: "testCustom", IsCustom: true}
	err = GetCustomProfileByProfileName(conf, profileName, ProfileFieldWithCli)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_PROFILE_VALUE_CAN_NOT_BE_CUSTOM_PARAM_ERROR)))
}

func TestHandleEOFErr(t *testing.T) {
	HandleEOFErr("Interrupt")
	HandleEOFErr("interrupt")
	HandleEOFErr("error")
	assert.True(t, true)
}

func TestDecryptCustoms_ReEncryptCustoms(t *testing.T) {
	c, err := createConfigurationAndAddCustomParamForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p, got := c.GetProfile("testCustom")
	if !got {
		return
	}
	oldA := p.CustomParam["aa"].Value
	err = p.decryptCustoms()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testA", p.CustomParam["aa"].Value)
	assert.Equal(t, "testB", p.CustomParam["bb"].Value)
	c.Nonce, err = util.GenerateRandomData(util.GetDeaEncryptor(c.LocalDea).GetNonceLen())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.SetConfiguration(c)
	err = p.reEncryptCustoms()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	newA := p.CustomParam["aa"].Value
	assert.NotEqual(t, oldA, newA)
	assert.Equal(t, len(oldA), len(newA))
	assert.Equal(t, "testB", p.CustomParam["bb"].Value)
}
