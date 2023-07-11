// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package config

import (
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"testing"
)

func TestSetCustomParam(t *testing.T) {
	testParams := meta.InputParams{ProfileFieldWithCli: &meta.InputParam{Value: "testCustom01", HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError("test")}
	setCustomParam(conf, testParams)
	assert.False(t, util.IsPathExist(meta.ConfigPath))
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	setCustomParam(conf, testParams)
	assert.False(t, util.IsPathExist(meta.ConfigPath))

	err := setCustomProfileForTest(conf)
	assert.Nil(t, err)
	err = saveConfiguration(conf.Configuration)
	assert.Nil(t, err)
	defer util.RemovePath(meta.RootFolderPath, meta.CipherFilePath, meta.ConfigPath)
	setCustomParam(conf, testParams)
	err = GetProfile(conf, testParams[ProfileFieldWithCli].Value)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, testParams[ProfileFieldWithCli].Value)))

	testParams[ProfileFieldWithCli].Value = "testCustom"
	setCustomParam(conf, testParams)
	localConf, err := GetConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	profile, ok := localConf.GetProfile(testParams[ProfileFieldWithCli].Value)
	assert.True(t, ok)
	assert.Nil(t, profile.CustomParam)

	setCustomParam(conf, meta.InputParams{})
	localConf, err = GetConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	profile, ok = localConf.GetProfile(localConf.CurrentProfile)
	assert.True(t, ok)
	assert.Nil(t, profile.CustomParam)

	util.RemovePath(meta.RootFolderPath)
	setCustomParam(conf, testParams)
	localConf, err = GetConfiguration()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName))))
}

func setCustomProfileForTest(conf *Conf) error {
	configuration, err := CreateConfiguration()
	if err != nil {
		return err
	}
	paramMap := meta.InputParams{
		ProfileField: &meta.InputParam{Value: "testCustom", HasParsed: true},
		AccessKey:    &meta.InputParam{Value: "TESTACCESSKEYIDVALUE", HasParsed: true},
		SecretKey:    &meta.InputParam{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true},
	}
	err = ModifyProfile(configuration, "testCustom", paramMap)
	conf.Configuration = configuration
	conf.GetErr = err
	return err
}

func deleteCustomProfileForTest(conf *Conf) {
	testParams := meta.InputParams{ProfileFieldWithCli: &meta.InputParam{Value: "testCustom", HasParsed: true}}
	DeleteConfigure(conf, testParams)
}

func addCustomParamForTest(conf *Conf) (*configuration, error) {
	err := GetProfile(conf, "testCustom")
	if err != nil {
		return conf.Configuration, err
	}
	if conf.CustomProfile.CustomParam == nil {
		conf.CustomProfile.CustomParam = Customs{}
	}
	paramValue, err := conf.CustomProfile.SetEncryptCustomValue("aa", []byte("test"))
	if err != nil {
		return conf.Configuration, err
	}
	conf.CustomProfile.CustomParam["aa"] = &CustomValue{Value: paramValue, IsEncrypted: true}
	conf.CustomProfile.CustomParam["bb"] = &CustomValue{Value: "test", IsEncrypted: false}
	conf.Configuration.modifyProfile(*conf.CustomProfile)
	return conf.Configuration, nil
}

func setCustomProfileAndAddCustomParamForTest(conf *Conf) (*configuration, error) {
	err := setCustomProfileForTest(conf)
	if err != nil {
		return &configuration{}, err
	}
	return addCustomParamForTest(conf)
}

func TestDeleteProfileCustomParam(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	configuration, err := setCustomProfileAndAddCustomParamForTest(conf)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf.Configuration = configuration
	err = saveConfiguration(configuration)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	deleteProfileCustomParam(configuration, "test", "aa")
	assert.Len(t, configuration.Profiles, 1)
	assert.Equal(t, "testCustom", configuration.CurrentProfile)
	assert.Len(t, configuration.Profiles[0].CustomParam, 2)

	deleteProfileCustomParam(configuration, "testCustom", "test")
	assert.Len(t, configuration.Profiles, 1)
	assert.Equal(t, "testCustom", configuration.CurrentProfile)
	assert.Len(t, configuration.Profiles[0].CustomParam, 2)

	deleteProfileCustomParam(configuration, "testCustom", "aa")
	assert.Len(t, configuration.Profiles, 1)
	assert.Equal(t, "testCustom", configuration.CurrentProfile)
	assert.Len(t, configuration.Profiles[0].CustomParam, 1)

	deleteProfileCustomParam(configuration, "testCustom", util.NullString)
	assert.Nil(t, configuration.Profiles[0].CustomParam)
	util.RemovePath(meta.CipherFilePath, meta.RootFolderPath, meta.ConfigPath)
}

func TestGetCustomParamValue(t *testing.T) {
	conf := &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	_, err := setCustomProfileAndAddCustomParamForTest(conf)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	customValue := &meta.InputParam{Value: "custom.test"}
	err = GetCustomParamValue(Profile{CustomParam: nil, ProfileName: "test"}, "rr", customValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CUSTOM_PARAM_CAN_NOT_FIND_IN_PROFILE_ERROR, "test", "rr", util.CliShortName, "test")))

	err = GetProfile(conf, "testCustom")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = GetCustomParamValue(*conf.CustomProfile, "rr", customValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CUSTOM_PARAM_CAN_NOT_FIND_IN_PROFILE_ERROR, "testCustom", "rr", util.CliShortName, "testCustom")))

	customValue = &meta.InputParam{Value: "custom.bb"}
	err = GetCustomParamValue(*conf.CustomProfile, "rr", customValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test", customValue.Value)

	customValue = &meta.InputParam{Value: "custom.aa"}
	err = GetCustomParamValue(*conf.CustomProfile, "rr", customValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test", customValue.Value)
	assert.True(t, customValue.IsEncrypt)
	deleteCustomProfileForTest(conf)
}

func TestProcessSensitiveCustomValue(t *testing.T) {
	conf := &Conf{}
	_, err := setCustomProfileAndAddCustomParamForTest(conf)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = GetProfile(conf, "testCustom")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = processSensitiveCustomValue(conf.CustomProfile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.AnonymousString, conf.CustomProfile.CustomParam["aa"].Value)
	assert.Equal(t, "test", conf.CustomProfile.CustomParam["bb"].Value)
	deleteCustomProfileForTest(conf)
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
	conf := &Conf{}
	_, err := setCustomProfileAndAddCustomParamForTest(conf)
	assert.Nil(t, err)
	if err != nil {
		return
	}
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
	deleteCustomProfileForTest(conf)
}

func TestHandleEOFErr(t *testing.T) {
	HandleEOFErr(errors.New("Interrupt"))
	HandleEOFErr(errors.New("error"))
	assert.True(t, true)
}
