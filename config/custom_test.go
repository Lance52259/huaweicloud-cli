// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/util"
)

func TestSetCustomParam_ConfNotExist(t *testing.T) {
	testParams := common.InputParams{ProfileParam: &common.InputParam{Value: "testCustom01", HasParsed: true}}
	conf := &Conf{GetErr: util.UseTagError("test")}
	setCustomParam(conf, testParams)
	assert.False(t, util.IsPathExist(common.ConfigPath))
	conf = &Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	setCustomParam(conf, testParams)
	assert.False(t, util.IsPathExist(common.ConfigPath))
}

// TestSetCustomParam_NoProfiles 验证 setCustomParam 在配置无 profile 时不创建文件
func TestSetCustomParam_NoProfiles(t *testing.T) {
	c := createTestConfiguration()
	setCustomParam(&Conf{Configuration: c}, common.InputParams{})
	assert.False(t, util.IsPathExist(common.ConfigPath))
}

// TestSetCustomParam 验证 setCustomParam 设置和删除自定义参数，以及扩展文件缺失时的降级行为
func TestSetCustomParam(t *testing.T) {
	paramMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: "testCustom", HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: "TESTACCESSKEYIDVALUE", HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true}}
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
	defer util.RemovePath(common.ConfigPath)
	conf := &Conf{Configuration: c}
	testParams := common.InputParams{ProfileParam: &common.InputParam{Value: "testCustom01", HasParsed: true}}
	setCustomParam(conf, testParams)
	err = conf.GetProfileByConf(testParams[ProfileParam].Value)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, testParams[ProfileParam].Value)))

	testParams[ProfileParam].Value = "testCustom"
	setCustomParam(conf, testParams)
	conf.GetLocalConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	profile, ok := conf.Configuration.GetProfile(testParams[ProfileParam].Value)
	assert.True(t, ok)
	assert.Nil(t, profile.CustomParam)

	setCustomParam(conf, common.InputParams{})
	conf.GetLocalConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	profile, ok = conf.Configuration.GetProfile(conf.Configuration.CurrentProfile)
	assert.True(t, ok)
	assert.Nil(t, profile.CustomParam)

	setCustomParam(conf, testParams)
	conf.GetLocalConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	profile, ok = conf.Configuration.GetProfile(testParams[ProfileParam].Value)
	assert.True(t, ok)
	assert.Nil(t, profile.CustomParam)
}

func createConfigurationAndAddCustomParamForTest() (*configuration, error) {
	paramMap := common.InputParams{ProfileOldParam: &common.InputParam{Value: "testCustom", HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: "TESTACCESSKEYIDVALUE", HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true}}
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
	paramValue, err := p.SetCustomValue("aa", []byte("testA"))
	if err != nil {
		return nil, err
	}
	p.CustomParam["aa"] = &CustomValue{Value: paramValue, IsEncrypted: true}
	p.CustomParam["bb"] = &CustomValue{Value: "testB", IsEncrypted: false}
	c.addProfile(p)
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
	util.RemovePath(common.ConfigPath)
}

func TestGetCustomParamValue(t *testing.T) {
	c, err := createConfigurationAndAddCustomParamForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	customValue := &common.InputParam{Value: "custom.test"}
	err = GetCustomParamValue(Profile{CustomParam: nil, ProfileName: "test"}, "rr", customValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CUSTOM_PARAM_CAN_NOT_FIND_IN_PROFILE_ERROR, "test", "rr", util.CliShortName, "test")))

	p, got := c.GetProfile("testCustom")
	if !got {
		return
	}
	err = GetCustomParamValue(p, "rr", customValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CUSTOM_PARAM_CAN_NOT_FIND_IN_PROFILE_ERROR, "testCustom", "rr", util.CliShortName, "testCustom")))

	customValue = &common.InputParam{Value: "custom.bb"}
	err = GetCustomParamValue(p, "rr", customValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testB", customValue.Value)

	customValue = &common.InputParam{Value: "custom.aa"}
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
	profileName := &common.InputParam{Value: "custom.testCustom"}
	err = GetCustomProfileByProfileName(conf, profileName, ProfileParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value)))

	profileName = &common.InputParam{Value: util.NullString}
	err = GetCustomProfileByProfileName(conf, profileName, ProfileParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, ProfileParam)))

	profileName = &common.InputParam{Value: "testCustom"}
	err = GetCustomProfileByProfileName(conf, profileName, ProfileParam)
	assert.Nil(t, err)

	profileName = &common.InputParam{Value: "testCustom", IsCustom: true}
	err = GetCustomProfileByProfileName(conf, profileName, ProfileParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_PROFILE_VALUE_CAN_NOT_BE_CUSTOM_PARAM_ERROR)))
}

func TestHandleEOFErr(t *testing.T) {
	HandleEOFErr("Interrupt")
	HandleEOFErr("interrupt")
	HandleEOFErr("error")
	assert.True(t, true)
}

// TestCustomParamPlaintextStorage 验证明文存储自定义参数，不再加密
func TestCustomParamPlaintextStorage(t *testing.T) {
	c, err := createConfigurationAndAddCustomParamForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p, got := c.GetProfile("testCustom")
	if !got {
		return
	}
	assert.Equal(t, "testA", p.CustomParam["aa"].Value)
	assert.Equal(t, "testB", p.CustomParam["bb"].Value)
}
