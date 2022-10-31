// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"os"
	"strings"
	"testing"
)

func TestMain(m *testing.M) {
	_ = meta.SetDefaultPath()
	_ = m.Run()
}

// func TestSetParamValueType(t *testing.T) {
// 	paramValue := &meta.InputParamValue{}
// 	setParamValueType(paramValue, true, false)
// 	assert.Equal(t, meta.SystemTypeParam, paramValue.ParamType)
//
// 	setParamValueType(paramValue, false, true)
// 	assert.Equal(t, meta.SysAndApiTypeParam, paramValue.ParamType)
//
// 	setParamValueType(paramValue, false, false)
// 	assert.Equal(t, meta.ApiTypeParam, paramValue.ParamType)
// }

func TestValueForDebug(t *testing.T) {
	result := ValueForDebug(&meta.InputParamValue{Value: "xx", IsEncrypt: true})
	assert.Equal(t, util.AnonymousString, result)

	result = ValueForDebug(&meta.InputParamValue{Value: "xx", IsEncrypt: false})
	assert.Equal(t, "xx", result)
}

func TestGetParamDetail(t *testing.T) {
	paramKey, paramValue := GetParamDetail("--HELP")
	assert.Equal(t, "--HELP", paramKey)
	assert.Equal(t, util.NullString, paramValue)
	paramKey, paramValue = GetParamDetail("-y")
	assert.Equal(t, "-y", paramKey)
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

func TestIsContainReservedParam(t *testing.T) {
	standardParamKey := IsContainReservedParam(config.PasswordWithCli, CertifyReservedParams)
	assert.Equal(t, config.Password, standardParamKey)
	standardParamKey = IsContainReservedParam("aa", CertifyReservedParams)
	assert.Equal(t, util.NullString, standardParamKey)
}

func TestGetServiceName(t *testing.T) {
	serviceName := "HWCloudCliTest"
	result := GetServiceName(serviceName)
	assert.Equal(t, serviceName, result)

	serviceName = "X X"
	result = GetServiceName(serviceName)
	assert.Equal(t, "X"+util.SpaceUrlEncodeStr+"X", result)

	serviceName = "X X "
	result = GetServiceName(serviceName)
	assert.Equal(t, "X"+util.SpaceUrlEncodeStr+"X"+util.SpaceUrlEncodeStr, result)
}

func TestBuildInvalidParamMess(t *testing.T) {
	inputParams := meta.InputParams{}
	mess := BuildInvalidParamMess(inputParams)
	assert.Empty(t, mess)
	inputParams = meta.InputParams{
		"test1": &meta.InputParamValue{Value: "test1", HasParsed: true},
		"test2": &meta.InputParamValue{Value: "test2", HasParsed: true},
		"test3": &meta.InputParamValue{Value: "test3", HasParsed: true},
	}
	mess = BuildInvalidParamMess(inputParams)
	assert.Equal(t, 3, strings.Count(mess, "test"))
	assert.NotContains(t, mess, "...")
	inputParams["test4"] = &meta.InputParamValue{Value: "test4", HasParsed: true}
	mess = BuildInvalidParamMess(inputParams)
	assert.Equal(t, 3, strings.Count(mess, "test"))
	assert.Contains(t, mess, "...")
}

func TestSetLanguageAndMetaMode(t *testing.T) {
	util.RemovePath(meta.ConfigPath)
	command := InitCommand()
	SetLanguageAndMetaMode(command)
	assert.Equal(t, util.LangCn, command.Conf.Language)
	assert.Equal(t, util.FalseStr, command.Conf.Offline)
	util.RemovePath(meta.ConfigPath)
	util.Environment = "intl"
	err := os.Setenv("STACK", "cloudshell")
	assert.Nil(t, err)
	SetLanguageAndMetaMode(command)
	assert.Equal(t, util.LangCn, command.Conf.Language)
	assert.Equal(t, util.FalseStr, command.Conf.Offline)
	err = os.Setenv("STACK", "test")
	assert.Nil(t, err)
	SetLanguageAndMetaMode(command)
	assert.Equal(t, util.LangCn, command.Conf.Language)
	assert.Equal(t, util.TrueStr, command.Conf.Offline)
	util.RemovePath(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath)
	util.RemovePath(meta.ConfigPath, meta.RootKeyPath, meta.RootsFilePath)
	err = os.Unsetenv("STACK")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	util.Environment = "beta"
	paramMap := meta.InputParams{config.ProfileField: &meta.InputParamValue{Value: "SetLanguageAndMetaMode", HasParsed: true},
		config.AccessKey: &meta.InputParamValue{Value: "TESTACCESSKEYIDVALUE", HasParsed: true},
		config.SecretKey: &meta.InputParamValue{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true}}
	conf := &config.Conf{ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}
	_, err = config.Set(conf, paramMap)
	SetLanguageAndMetaMode(command)
	assert.Equal(t, util.LangCn, command.Conf.Language)
	assert.Equal(t, util.FalseStr, command.Conf.Offline)
	assert.Nil(t, err)
	util.RemovePath(meta.ConfigPath)
}

func TestSetDefaultPathLanguageMataMode(t *testing.T) {
	command := InitCommand()
	err := SetDefaultPathLanguageMataMode(command)
	assert.Nil(t, err)
	assert.Equal(t, util.LangCn, command.Conf.Language)
	assert.Equal(t, util.FalseStr, command.Conf.Offline)
	configuration, err := config.CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramMap := meta.InputParams{
		config.ProfileFieldWithCli: &meta.InputParamValue{Value: "SetDefaultPathLanguageMataMode", HasParsed: true},
		config.LangWithCli:         &meta.InputParamValue{Value: util.LangEn, HasParsed: true},
		config.Offline:             &meta.InputParamValue{Value: util.TrueStr, HasParsed: true},
		config.ModeWithCli:         &meta.InputParamValue{Value: "ecsAgency", HasParsed: true}}
	err = config.ModifyAndSaveConfiguration(configuration, "SetDefaultPathLanguageMataMode", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer util.RemovePath(meta.RootsFilePath, meta.RootKeyPath, meta.ConfigPath)
	err = SetDefaultPathLanguageMataMode(command)
	util.SetMessageDict(util.LangCn)
	assert.Nil(t, err)
	assert.Equal(t, util.LangEn, command.Conf.Language)
	assert.Equal(t, util.TrueStr, command.Conf.Offline)
}
