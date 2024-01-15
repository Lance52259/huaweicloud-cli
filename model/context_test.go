// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package model

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"testing"
)

func TestIsArrayParamType(t *testing.T) {
	assert.False(t, IsArrayParamType(util.NullString))
	assert.False(t, IsArrayParamType("test"))
	assert.True(t, IsArrayParamType(string(ArrayType)))
	assert.True(t, IsArrayParamType(string(ArrayTempType)))
	assert.True(t, IsArrayParamType(string("array<float>")))
	assert.True(t, IsArrayParamType(fmt.Sprintf(string(ArrayTempType), StringType)))
}

func TestGetSystemCommandCustomProfile(t *testing.T) {
	testParams := common.InputParams{
		config.ProfileParam:    &common.InputParam{Value: "notExistWithCli"},
		config.ProfileOldParam: &common.InputParam{Value: "notExist"},
	}
	cmd := NewMiddleCommand(&config.Conf{CustomProfile: &config.Profile{}}, nil)
	err := cmd.GetSystemCommandCustomProfile(testParams)
	assert.Nil(t, err)
	cmd.Conf = &config.Conf{}
	cmd.Conf.GetErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	err = cmd.GetSystemCommandCustomProfile(testParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	assert.Len(t, testParams, 1)
}

func TestNewRecord(t *testing.T) {
	record := NewRecord()
	assert.NotNil(t, record)
	assert.NotEqual(t, 0, record.TimeConsuming)
	util.Station = "g42"
	record = NewRecord()
	assert.Nil(t, record)
	util.Station = "cn"
}

func TestGetCliRequestFromCtx(t *testing.T) {
	ctx, err := prepareContextTest(&config.Profile{Region: "cn-north-7"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Request = CLIRequest{
		Scheme: HttpsScheme, HostList: []string{"host.test.xx"}, XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8"}
	cliRequest := GetCliRequestFromCtx(ctx)
	assert.NotNil(t, cliRequest.Cookie)
}

func prepareContextTest(profile *config.Profile) (*Context, error) {
	cmd, err := prepareCommandTest(nil, profile)
	if err != nil {
		return nil, err
	}
	return NewMiddleContext(cmd.Conf, cmd.Profile), nil
}

func TestHaveParsedJsonInput(t *testing.T) {
	ctx, err := prepareContextTest(&config.Profile{Region: "cn-north-7"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	has := ctx.HaveParsedJsonInput()
	assert.False(t, has)
	ctx.Command.JsonInputInfo = &JsonInputInfo{JsonKey: config.JsonInputOldParam, JsonFile: "testJsonValue", Content: &Skeleton{
		Body: map[string]interface{}{"test1": "test", "test2": []interface{}{[]string{"Aa", "cc"}, []string{"ff", "kk"}}}}}
	has = ctx.HaveParsedJsonInput()
	assert.True(t, has)
}

func TestReplaceLastDigits(t *testing.T) {
	digits := ReplaceLastDigits("test.1")
	assert.Equal(t, "test."+util.ParamArray, digits)
}

func TestSetCustomProfile(t *testing.T) {
	ctx, err := prepareContextTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	testParams := common.InputParams{}
	err = ctx.Command.SetCustomProfile(testParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)))
	ctx.Command.Conf.CustomProfile = &config.Profile{}
	err = ctx.Command.SetCustomProfile(testParams)
	assert.Nil(t, err)
}
