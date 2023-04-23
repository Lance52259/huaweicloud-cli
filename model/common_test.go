// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package model

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"os"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	_ = meta.SetCliNameAndDefaultPath()
	_ = m.Run()
}

func TestValueForDebug(t *testing.T) {
	result := ValueForDebug(&meta.InputParam{Value: "xx", IsEncrypt: true})
	assert.Equal(t, util.AnonymousString, result)

	result = ValueForDebug(&meta.InputParam{Value: "xx", IsEncrypt: false})
	assert.Equal(t, "xx", result)
}

func TestGetParamDetail(t *testing.T) {
	paramKey, paramValue := GetParamDetail("--HELP")
	assert.Equal(t, "--HELP", paramKey)
	assert.Empty(t, paramValue)
	paramKey, paramValue = GetParamDetail("-y")
	assert.Equal(t, "-y", paramKey)
	assert.Empty(t, paramValue)
	paramKey, paramValue = GetParamDetail("--paramKey=")
	assert.Equal(t, paramValue, util.NullString)
	assert.Equal(t, "paramKey", paramKey)
	paramKey, paramValue = GetParamDetail("--=")
	assert.Equal(t, "--=", paramKey)
	assert.Empty(t, paramValue)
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
	assert.Empty(t, paramValue)
}

func TestIsParam(t *testing.T) {
	result := IsParam("--debug")
	assert.True(t, result)
	result = IsParam("---debug")
	assert.True(t, result)
	result = IsParam("-debug")
	assert.False(t, result)
}

func TestIsNoValueParam(t *testing.T) {
	result := IsNoValueParam("--HELP")
	assert.True(t, result)
	result = IsNoValueParam("-y")
	assert.True(t, result)
	result = IsNoValueParam("--Clear")
	assert.True(t, result)
	result = IsNoValueParam("--debug")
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
	standardParamKey := IsContainReservedParam(config.PasswordWithCli, CertifyReservedParams)
	assert.Equal(t, config.Password, standardParamKey)
	standardParamKey = IsContainReservedParam("aa", CertifyReservedParams)
	assert.Empty(t, standardParamKey)
}

func TestBuildInvalidParamMess(t *testing.T) {
	inputParams := meta.InputParams{}
	mess := BuildInvalidParamMess(inputParams)
	assert.Empty(t, mess)
	inputParams = meta.InputParams{
		"test1": &meta.InputParam{Value: "test1", HasParsed: true},
		"test2": &meta.InputParam{Value: "test2", HasParsed: true},
		"test3": &meta.InputParam{Value: "test3", HasParsed: true},
	}
	mess = BuildInvalidParamMess(inputParams)
	assert.Equal(t, 3, strings.Count(mess, "test"))
	assert.NotContains(t, mess, "...")
	inputParams["test4"] = &meta.InputParam{Value: "test4", HasParsed: true}
	mess = BuildInvalidParamMess(inputParams)
	assert.Equal(t, 3, strings.Count(mess, "test"))
	assert.Contains(t, mess, "...")
}

func TestSetGlobalModeFromConfiguration(t *testing.T) {
	util.RemovePath(meta.ConfigPath)
	command := &Command{Conf: &config.Conf{Configuration: &config.Configuration{Offline: config.GetOfflineByRegion(), Language: util.GetLangByZone()}}}
	inputs := []string{util.CliShortName, VersionOperate}
	err := SetGlobalModeFromConfiguration(command, IsConfigureCommand(inputs))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	util.Station = "intl"
	err = os.Setenv("STACK", "cloudshell")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = SetGlobalModeFromConfiguration(command, IsConfigureCommand(inputs))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.LangCn, util.MsgLang)
	assert.Contains(t, meta.MetadataPath, meta.OnlineMetaRepo)
	err = os.Unsetenv("STACK")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	util.Station = "cn"
	paramMap := meta.InputParams{config.AgreePrivacyStatement: &meta.InputParam{Value: "test", HasParsed: true}, config.ProfileField: &meta.InputParam{Value: "setCommandConfiguration", HasParsed: true},
		config.AccessKey: &meta.InputParam{Value: "TESTACCESSKEYIDVALUE", HasParsed: true}, config.SecretKey: &meta.InputParam{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true}}
	conf := &config.Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	err = config.SetProfileContent(conf, paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = SetGlobalModeFromConfiguration(command, IsConfigureCommand(inputs))
	assert.NotNil(t, err)
	if err != nil {
		util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CONFIG_PROPERTY_VALUE_UNSUPPORT_ERROR, "agreePrivacy", util.BracketSliceToString(config.BoolValueList), util.CliShortName, config.AgreePrivacyStatement)))
	}
	inputs = []string{util.CliShortName, ConfigureOperate}
	err = SetGlobalModeFromConfiguration(command, IsConfigureCommand(inputs))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.LangCn, command.Conf.Configuration.Language)
	assert.Equal(t, util.FalseStr, command.Conf.Configuration.Offline)
	util.RemovePath(meta.ConfigPath)
}

func TestSetDefaultPathAndGlobalMode(t *testing.T) {
	command := &Command{Conf: &config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}}
	inputs := []string{util.CliShortName, VersionOperate}
	err := SetDefaultPathAndGlobalMode(command, inputs)
	assert.Nil(t, err)
	assert.Equal(t, util.LangCn, util.MsgLang)
	assert.Contains(t, meta.MetadataPath, meta.OnlineMetaRepo)
	configuration, err := config.CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramMap := meta.InputParams{
		config.ProfileFieldWithCli: &meta.InputParam{Value: "testSetDefaultPathAndGlobalMode", HasParsed: true},
		config.LangWithCli:         &meta.InputParam{Value: util.LangEn, HasParsed: true},
		config.Offline:             &meta.InputParam{Value: util.TrueStr, HasParsed: true},
		config.WarningMsg:          &meta.InputParam{Value: util.FalseStr, HasParsed: true},
		config.ModeWithCli:         &meta.InputParam{Value: "ecsAgency", HasParsed: true}}
	err = config.ModifyAndSaveConfiguration(configuration, "testSetDefaultPathAndGlobalMode", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer util.RemovePath(meta.CipherFilePath, meta.RootFolderPath, meta.ConfigPath)
	err = SetDefaultPathAndGlobalMode(command, inputs)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.LangEn, command.Conf.Configuration.Language)
	assert.Equal(t, util.TrueStr, command.Conf.Configuration.Offline)
}

func TestSetWarnMode(t *testing.T) {
	setWarnMode("test")
	assert.False(t, util.WarnMode)
	setWarnMode(util.FalseStr)
	assert.False(t, util.WarnMode)
	setWarnMode(util.TrueStr)
	assert.True(t, util.WarnMode)
}

func TestSetDefaultGlobalVars(t *testing.T) {
	setDefaultGlobalVars()
	assert.Equal(t, util.LangCn, util.MsgLang)
	assert.Contains(t, util.RequestHeaderLang, util.RequestHeaderCn)
	assert.Contains(t, meta.MetadataPath, meta.OnlineMetaRepo)
	assert.True(t, util.WarnMode)
}
