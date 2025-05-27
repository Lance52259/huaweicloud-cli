// Copyright (c) Huawei Technologies Co., Ltd. 2022-2025. All rights reserved.
package model

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"os"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	_ = common.SetCliNameAndDefaultPath()
	_ = m.Run()
}

func TestValueForDebug(t *testing.T) {
	result := ValueForDebug(&common.InputParam{Value: "xx", IsEncrypt: true})
	assert.Equal(t, util.AnonymousString, result)

	result = ValueForDebug(&common.InputParam{Value: "xx", IsEncrypt: false})
	assert.Equal(t, "xx", result)
}

func TestGetParamDetail(t *testing.T) {
	paramKey, paramValue := GetParamDetail("--HELP")
	assert.Equal(t, "--HELP", paramKey)
	assert.Equal(t, util.NullString, paramValue)
	paramKey, paramValue = GetParamDetail(util.ParamYes)
	assert.Equal(t, util.ParamYes, paramKey)
	assert.Equal(t, util.NullString, paramValue)
	paramKey, paramValue = GetParamDetail("--paramKey=")
	assert.Equal(t, paramValue, util.NullString)
	assert.Equal(t, "paramKey", paramKey)
	paramKey, paramValue = GetParamDetail("--=")
	assert.Equal(t, "--=", paramKey)
	assert.Equal(t, util.NullString, paramValue)
	paramKey, paramValue = GetParamDetail("--paramKey=\"\"")
	assert.Equal(t, "paramKey", paramKey)
	assert.Equal(t, "\"\"", paramValue)
	paramKey, paramValue = GetParamDetail("--paramKey=value")
	assert.Equal(t, "paramKey", paramKey)
	assert.Equal(t, "value", paramValue)
	paramKey, paramValue = GetParamDetail("--paramKey= value")
	assert.Equal(t, "paramKey", paramKey)
	assert.Equal(t, " value", paramValue)
	paramKey, paramValue = GetParamDetail("--paramKey")
	assert.Equal(t, "paramKey", paramKey)
	assert.Equal(t, util.NullString, paramValue)
}

func TestIsParam(t *testing.T) {
	result := IsParam(util.ParamPrefix + util.Debug)
	assert.True(t, result)
	result = IsParam("---debug")
	assert.True(t, result)
	result = IsParam("-debug")
	assert.False(t, result)
}

func TestIsNoValueParam(t *testing.T) {
	result := IsNoValueParam("--HELP")
	assert.True(t, result)
	result = IsNoValueParam(util.ParamYes)
	assert.True(t, result)
	result = IsNoValueParam("--Clear")
	assert.True(t, result)
	result = IsNoValueParam(util.ParamPrefix + util.Debug)
	assert.True(t, result)
	result = IsNoValueParam("--test")
	assert.False(t, result)
}

func TestIsConfigureCommand(t *testing.T) {
	args := []string{util.CliShortName}
	result := IsConfigureCommand(args)
	assert.False(t, result)
	args = append(args, UpdateOperate)
	result = IsConfigureCommand(args)
	assert.False(t, result)
	args[1] = ConfigureOperate
	result = IsConfigureCommand(args)
	assert.True(t, result)
	args[1] = "ConFiguRE"
	result = IsConfigureCommand(args)
	assert.True(t, result)
}

func TestIsContainReservedParam(t *testing.T) {
	standardParamKey := IsContainReservedParam(config.PasswordParam, GetCertifySysParams())
	assert.Equal(t, config.PasswordOldParam, standardParamKey)
	standardParamKey = IsContainReservedParam("aa", GetCertifySysParams())
	assert.Equal(t, util.NullString, standardParamKey)
}

func TestBuildInvalidParamMess(t *testing.T) {
	inputParams := common.InputParams{}
	mess := BuildInvalidParamMess(inputParams)
	assert.Equal(t, util.NullString, mess)
	inputParams = common.InputParams{
		"test1": &common.InputParam{Value: "test1", HasParsed: true},
		"test2": &common.InputParam{Value: "test2", HasParsed: true},
		"test3": &common.InputParam{Value: "test3", HasParsed: true},
	}
	mess = BuildInvalidParamMess(inputParams)
	assert.Equal(t, 3, strings.Count(mess, "test"))
	assert.NotContains(t, mess, config.Ellipsis)
	inputParams["test4"] = &common.InputParam{Value: "test4", HasParsed: true}
	mess = BuildInvalidParamMess(inputParams)
	assert.Equal(t, 3, strings.Count(mess, "test"))
	assert.Contains(t, mess, config.Ellipsis)
}

func TestSetGlobalModeFromConfiguration(t *testing.T) {
	util.RemovePath(common.ConfigPath)
	cmd := NewCommand()
	err := SetGlobalModeByConfiguration(cmd, false)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.FalseStr, cmd.Conf.Configuration.AgreePrivacy)
	util.Station = "intl"
	err = os.Setenv("STACK", "cloudshell")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = SetGlobalModeByConfiguration(cmd, false)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.GetOsLang(), util.MsgLang)
	assert.Contains(t, common.MetadataPath, common.OnlineMetaRepo)
	err = os.Unsetenv("STACK")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	util.Station = "cn"
	cmd.Conf.CreateConfiguration()
	assert.Nil(t, cmd.Conf.GetErr)
	if cmd.Conf.GetErr != nil {
		return
	}
	paramMap := common.InputParams{config.AgreePrivacyStatement: &common.InputParam{Value: util.FalseStr, HasParsed: true},
		config.WarningParam: &common.InputParam{Value: util.FalseStr, HasParsed: true}}
	err = config.ModifyAndSaveConfiguration(cmd.Conf.Configuration, util.NullString, paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = SetGlobalModeByConfiguration(cmd, true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.FalseStr, cmd.Conf.Configuration.Warning)
	assert.Equal(t, util.FalseStr, cmd.Conf.Configuration.AgreePrivacy)
	assert.Nil(t, err)
	util.RemovePath(common.ConfigPath)
	util.SetLanguageVars(util.LangCn)
}

func TestSetGlobalModeFromConfiguration_configErr(t *testing.T) {
	util.RemovePath(common.ConfigPath)
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	c := conf.Configuration
	paramMap := common.InputParams{config.LangParam: &common.InputParam{Value: "test", HasParsed: true}}
	err := config.ModifyAndSaveConfiguration(c, "testSetGlobalModeFromConfiguration", paramMap)
	assert.Nil(t, err)
	cmd := NewCommand()
	err = SetGlobalModeByConfiguration(cmd, false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"language", util.BracketJoined(config.GetLangList()), util.CliShortName, config.LangParam)))
	c.Language = util.LangCn
	paramMap = common.InputParams{config.OfflineParam: &common.InputParam{Value: "test", HasParsed: true}}
	err = config.ModifyAndSaveConfiguration(c, "testSetGlobalModeFromConfiguration", paramMap)
	assert.Nil(t, err)
	err = SetGlobalModeByConfiguration(cmd, false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"offline", util.BracketJoined(config.BoolValueList), util.CliShortName, config.OfflineParam)))
	c.Offline = util.TrueStr
	paramMap = common.InputParams{config.WarningParam: &common.InputParam{Value: "test", HasParsed: true}}
	err = config.ModifyAndSaveConfiguration(c, "testSetGlobalModeFromConfiguration", paramMap)
	assert.Nil(t, err)
	err = SetGlobalModeByConfiguration(cmd, false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"warning", util.BracketJoined(config.BoolValueList), util.CliShortName, config.WarningParam)))
	c.Warning = util.TrueStr
	paramMap = common.InputParams{config.AgreePrivacyStatement: &common.InputParam{Value: "test", HasParsed: true}}
	err = config.ModifyAndSaveConfiguration(c, "testSetGlobalModeFromConfiguration", paramMap)
	assert.Nil(t, err)
	err = SetGlobalModeByConfiguration(cmd, false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"agreePrivacy", util.BracketJoined(config.BoolValueList), util.CliShortName, config.AgreePrivacyStatement)))
	paramMap = common.InputParams{config.AgreePrivacyStatement: &common.InputParam{Value: "test", HasParsed: true},
		config.LangParam:    &common.InputParam{Value: "test", HasParsed: true},
		config.WarningParam: &common.InputParam{Value: "test", HasParsed: true},
		config.OfflineParam: &common.InputParam{Value: "test", HasParsed: true}}
	err = config.ModifyAndSaveConfiguration(c, "testSetGlobalModeFromConfiguration", paramMap)
	assert.Nil(t, err)
	err = SetGlobalModeByConfiguration(cmd, false)

	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR,
		"language", util.BracketJoined(config.GetLangList()), util.CliShortName, config.LangParam)))
	err = SetGlobalModeByConfiguration(cmd, true)
	assert.Nil(t, err)
	util.RemovePath(common.ConfigPath)
	util.SetLanguageVars(util.LangCn)
}

func TestSetDefaultPathAndGlobalMode(t *testing.T) {
	command := NewCommand()
	inputs := []string{util.CliShortName, VersionOperate}
	err := SetDefaultPathAndGlobalMode(command, inputs)
	assert.Nil(t, err)
	assert.Contains(t, []string{util.LangCn, util.LangEn}, util.MsgLang)
	assert.Contains(t, common.MetadataPath, common.OnlineMetaRepo)
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	c := conf.Configuration
	c.Language = util.LangCn
	paramMap := common.InputParams{
		config.ProfileParam: &common.InputParam{Value: "testSetDefaultPathAndGlobalMode", HasParsed: true},
		config.LangParam:    &common.InputParam{Value: util.LangEn, HasParsed: true},
		config.OfflineParam: &common.InputParam{Value: util.TrueStr, HasParsed: true},
		config.WarningParam: &common.InputParam{Value: util.FalseStr, HasParsed: true},
		config.ModeParam:    &common.InputParam{Value: "ecsAgency", HasParsed: true}}
	err = config.ModifyAndSaveConfiguration(c, "testSetDefaultPathAndGlobalMode", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer util.RemovePath(common.CipherFilePath, common.RootFolderPath, common.ConfigPath)
	err = SetDefaultPathAndGlobalMode(command, inputs)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.LangEn, command.Conf.Configuration.Language)
	assert.Equal(t, util.TrueStr, command.Conf.Configuration.Offline)
	util.SetLanguageVars(util.LangCn)
}

func TestSetDefaultGlobalVars(t *testing.T) {
	setDefaultGlobalVars()
	if util.MsgLang == util.LangCn {
		assert.Contains(t, util.RequestHeaderLang, util.RequestHeaderCn)
	} else {
		assert.Contains(t, util.RequestHeaderLang, util.RequestHeaderEn)
	}
	assert.True(t, util.WarnMode)
	util.SetLanguageVars(util.LangCn)
}

func TestGetSysCommand(t *testing.T) {
	util.Station = "ecloud"
	result := GetSysCommand()
	assert.Len(t, result, 6)
	assert.NotContains(t, result, ObsOperate)
	assert.NotContains(t, result, TemplateOperate)

	util.Station = "g42"
	result = GetSysCommand()
	assert.Len(t, result, 7)
	assert.Contains(t, result, ObsOperate)
	assert.NotContains(t, result, TemplateOperate)

	util.Station = "cn"
	result = GetSysCommand()
	assert.Len(t, result, 8)
	assert.Contains(t, result, ObsOperate)
	assert.Contains(t, result, TemplateOperate)
}

func TestGetSystemParamMap(t *testing.T) {
	result := GetSystemParamMap()
	assert.Len(t, result, 5)
	configureParamMap, ok := result[ConfigureOperate]
	assert.True(t, ok)
	assert.Len(t, configureParamMap, 8)
	assert.Contains(t, configureParamMap, config.SsoOperation)
}

func TestGetSystemParamMap_G42(t *testing.T) {
	util.Station = "g42"
	result := GetSystemParamMap()
	assert.Len(t, result, 5)
	configureParamMap, ok := result[ConfigureOperate]
	assert.True(t, ok)
	assert.Len(t, configureParamMap, 8)
	assert.Contains(t, configureParamMap, config.SsoOperation)
	util.Station = "cn"
}

func TestGetSystemParamMap_NoSso(t *testing.T) {
	util.Station = "europe"
	result := GetSystemParamMap()
	assert.Len(t, result, 5)
	configureParamMap, ok := result[ConfigureOperate]
	assert.True(t, ok)
	assert.Len(t, configureParamMap, 7)
	assert.NotContains(t, configureParamMap, config.SsoOperation)
	util.Station = "cn"
}
