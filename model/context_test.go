// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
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

func TestCheckIsParamObject(t *testing.T) {
	paramMach, containsParamObject := CheckIsParamObject("aa", "bb")
	assert.False(t, paramMach)
	assert.False(t, containsParamObject)
	paramMach, containsParamObject = CheckIsParamObject(util.ParamObject, "bb")
	assert.True(t, paramMach)
	assert.True(t, containsParamObject)
	paramMach, containsParamObject = CheckIsParamObject("aa."+util.ParamArray+util.Separator+util.ParamObject+".bb", "aa."+util.ParamArray+".aa.bb")
	assert.True(t, paramMach)
	assert.True(t, containsParamObject)
	paramMach, containsParamObject = CheckIsParamObject("aa."+util.ParamArray+".aa.bb", "aa."+util.ParamArray+".cc.bb")
	assert.False(t, paramMach)
	assert.False(t, containsParamObject)
}

func TestReplaceDigits(t *testing.T) {
	srcParam := "server.nics.2.subnet_id"
	dstParam := replaceDigits(srcParam)
	assert.Equal(t, "server.nics."+util.ParamArray+".subnet_id", dstParam)

	srcParam = "servers.nics.1.grouip.2.id"
	dstParam = replaceDigits(srcParam)
	assert.Equal(t, "servers.nics."+util.ParamArray+".grouip."+util.ParamArray+".id", dstParam)

	srcParam = "server.volume.extendparam.resourceSpecCode"
	dstParam = replaceDigits(srcParam)
	assert.Equal(t, "server.volume.extendparam.resourceSpecCode", dstParam)
}

func TestGetSystemCommandCustomProfile(t *testing.T) {
	testParams := meta.UserParams{
		config.ProfileFieldWithCli: &meta.UserParamValue{Value: "GetSystemCommandCustomProfile"},
		config.ProfileField:        &meta.UserParamValue{Value: "testGetSystemCommandCustomProfile"},
	}
	command := InitCommand()
	command.Conf.ConfigureErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
	err := command.GetSystemCommandCustomProfile(testParams)
	assert.NotNil(t, err)
	assert.Len(t, testParams, 1)
}

func TestGetCliRequestFromCtx(t *testing.T) {
	ctx := InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{Region: "cn-north-7"})
	ctx.Command.Definition = &meta.ApiDefinition{Request: meta.CLIRequest{
		Scheme: TagHttps, Host: "host.test.xx", XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8"}}
	cliRequest := GetCliRequestFromCtx(ctx)
	assert.NotNil(t, cliRequest.Cookie)
}

func TestHaveParsedJsonInput(t *testing.T) {
	ctx := InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{Region: "cn-north-7"})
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
	command := InitCommand()
	command.Conf.Configuration = &config.Configuration{Profiles: []config.Profile{}}
	testParams := meta.UserParams{}
	err := command.SetCustomProfile(testParams)
	assert.NotNil(t, err)
	command.Conf.CustomProfile = &config.Profile{}
	err = command.SetCustomProfile(testParams)
	assert.Nil(t, err)
}
