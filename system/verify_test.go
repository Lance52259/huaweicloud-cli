// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package system

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"testing"
)

func TestCheckMultiCmdInput(t *testing.T) {
	cmd := model.NewCommand()
	cmd.Service = model.ConfigureOperate
	result := checkMultiCmdInput(cmd, config.GetConfigureCmd())
	assert.False(t, result)

	cmd.SetHelp(true)
	result = checkMultiCmdInput(cmd, config.GetConfigureCmd())
	assert.False(t, result)

	cmd.Operation = "aa"
	cmd.SetHelp(false)
	result = checkMultiCmdInput(cmd, config.GetConfigureCmd())
	assert.False(t, result)

	cmd.Operation = "set"
	result = checkMultiCmdInput(cmd, config.GetConfigureCmd())
	assert.True(t, result)

	cmd.SetHelp(true)
	result = checkMultiCmdInput(cmd, config.GetConfigureCmd())
	assert.True(t, result)
}

func TestGetParamMapAndCheck(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.Service = "test"
	err := getParamMapAndCheck(ctx)
	assert.Nil(t, err)

	ctx.Command.Service = model.ConfigureOperate
	ctx.Command.Operation = config.TestOperation
	err = getParamMapAndCheck(ctx)
	assert.Nil(t, err)

	ctx.Command.Operation = "test01"
	err = getParamMapAndCheck(ctx)
	assert.Nil(t, err)

	ctx.Command.Operation = config.SetOperation
	ctx.InputParams = common.InputParams{
		config.ProfileParam:    &common.InputParam{Value: "test", HasParsed: true},
		config.ModeParam:       &common.InputParam{Value: "token", HasParsed: true},
		config.XAuthTokenParam: &common.InputParam{Value: "1", HasParsed: true}}
	err = getParamMapAndCheck(ctx)
	assert.Nil(t, err)
	assert.Len(t, ctx.InputParams, 3)

	ctx.InputParams = common.InputParams{
		config.ProfileOldParam:    &common.InputParam{Value: "test", HasParsed: true},
		config.ModeOldParam:       &common.InputParam{Value: "token", HasParsed: true},
		config.XAuthTokenOldParam: &common.InputParam{Value: "1", HasParsed: true}}
	err = getParamMapAndCheck(ctx)
	assert.Nil(t, err)
	assert.Len(t, ctx.InputParams, 3)

	ctx.InputParams = common.InputParams{}
	_ = getParamMapAndCheck(ctx)
	assert.Len(t, ctx.InputParams, 0)
}

func TestCheckSystemParamKey(t *testing.T) {
	systemParamMap := model.GetSystemParamMap()
	configureParamMap, ok := systemParamMap[model.ConfigureOperate]
	assert.True(t, ok)
	if !ok {
		return
	}
	paramMap := make(common.InputParams)
	configureCmdParamsFunc, ok := configureParamMap["init"]
	if assert.True(t, ok) {
		assert.Nil(t, checkSystemParamKey(paramMap, configureCmdParamsFunc()))
	}

	paramMap[config.RegionOldParam] = &common.InputParam{Value: "testRegion", HasParsed: true}
	configureCmdParamsFunc, ok = configureParamMap["set"]
	assert.Nil(t, checkSystemParamKey(paramMap, configureCmdParamsFunc()))
	delete(paramMap, config.RegionOldParam)

	paramMap[config.ProfileOldParam] = &common.InputParam{Value: "testProfile", HasParsed: true}
	configureCmdParamsFunc, ok = configureParamMap["show"]
	assert.Nil(t, checkSystemParamKey(paramMap, configureCmdParamsFunc()))

	configureCmdParamsFunc, ok = configureParamMap["delete"]
	assert.Nil(t, checkSystemParamKey(paramMap, configureCmdParamsFunc()))

	paramMap[config.OutputRowsOldParam] = &common.InputParam{Value: "profiles", HasParsed: true}
	delete(paramMap, config.ProfileOldParam)
	configureCmdParamsFunc, ok = configureParamMap["list"]
	assert.Nil(t, checkSystemParamKey(paramMap, configureCmdParamsFunc()))
}
