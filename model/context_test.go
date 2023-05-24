// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package model

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"testing"
)

func TestParamTypeIsItem(t *testing.T) {
	assert.False(t, ParamTypeIsItem(util.NullString))
	assert.False(t, ParamTypeIsItem("test"))
	assert.True(t, ParamTypeIsItem(string(ArrayType)))
	assert.True(t, ParamTypeIsItem(string(ArrayTempType)))
	assert.True(t, ParamTypeIsItem(string(arrayFloatType)))
	assert.True(t, ParamTypeIsItem(fmt.Sprintf(string(ArrayTempType), StringType)))
}

func TestGetSystemCommandCustomProfile(t *testing.T) {
	testParams := meta.InputParams{
		config.ProfileFieldWithCli: &meta.InputParam{Value: "GetSystemCommandCustomProfile"},
		config.ProfileField:        &meta.InputParam{Value: "testGetSystemCommandCustomProfile"},
	}
	cmd := &Command{Conf: &config.Conf{CustomProfile: &config.Profile{}}}
	err := cmd.GetSystemCommandCustomProfile(testParams)
	assert.Nil(t, err)
	cmd.Conf = &config.Conf{}
	cmd.Conf.GetErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	err = cmd.GetSystemCommandCustomProfile(testParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	assert.Len(t, testParams, 1)
}

func TestGetCliRequestFromCtx(t *testing.T) {
	ctx := InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{Region: "cn-north-7"})
	ctx.Command.Definition = &meta.ApiDefinition{Request: meta.CLIRequest{
		Scheme: TagHttps, HostList: []string{"host.test.xx"}, XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8"}}
	cliRequest := GetCliRequestFromCtx(ctx)
	assert.NotNil(t, cliRequest.Cookie)
}

func TestHaveParsedJsonInput(t *testing.T) {
	ctx := InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{Region: "cn-north-7"})
	has := ctx.HaveParsedJsonInput()
	assert.False(t, has)
	ctx.Command.JsonInputInfo = &JsonInputInfo{JsonKey: config.JsonInput, JsonValue: "testJsonValue", JsonContent: &JsonInputMap{
		Body: map[string]interface{}{"test1": "test", "test2": []interface{}{[]string{"Aa", "cc"}, []string{"ff", "kk"}}}}}
	has = ctx.HaveParsedJsonInput()
	assert.True(t, has)
}

func TestReplaceLastDigits(t *testing.T) {
	digits := ReplaceLastDigits("test.1")
	assert.Equal(t, "test."+util.ParamArray, digits)
}

func TestSetCustomProfile(t *testing.T) {
	command := &Command{Conf: &config.Conf{}}
	command.Conf.Configuration = &config.Configuration{Profiles: []config.Profile{}}
	testParams := meta.InputParams{}
	err := command.SetCustomProfile(testParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)))
	command.Conf.CustomProfile = &config.Profile{}
	err = command.SetCustomProfile(testParams)
	assert.Nil(t, err)
}
