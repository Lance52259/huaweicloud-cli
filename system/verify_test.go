// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package system

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"testing"
)

func TestCheckMultiCmdInput(t *testing.T) {
	command := &model.Command{Service: model.ConfigureOperate}
	result := checkMultiCmdInput(command, config.GetConfigureCmd())
	assert.False(t, result)

	command.IsHelp = true
	result = checkMultiCmdInput(command, config.GetConfigureCmd())
	assert.False(t, result)

	command.Operation = "aa"
	command.IsHelp = false
	result = checkMultiCmdInput(command, config.GetConfigureCmd())
	assert.False(t, result)

	command.Operation = "set"
	result = checkMultiCmdInput(command, config.GetConfigureCmd())
	assert.True(t, result)

	command.IsHelp = true
	result = checkMultiCmdInput(command, config.GetConfigureCmd())
	assert.True(t, result)
}

func TestGetParamMapAndCheck(t *testing.T) {
	err := getParamMapAndCheck(&model.Context{Command: &model.Command{Service: "test"}})
	assert.Nil(t, err)

	err = getParamMapAndCheck(&model.Context{Command: &model.Command{Service: model.ConfigureOperate, Operation: config.TestOperation}})
	assert.Nil(t, err)

	err = getParamMapAndCheck(&model.Context{Command: &model.Command{Service: model.ConfigureOperate, Operation: "test01"}})
	assert.Nil(t, err)

	context := model.InitializeNewCLIContext()
	context.Command = &model.Command{Service: model.ConfigureOperate, Operation: config.SetOperation}
	context.InputParams = meta.InputParams{
		config.ProfileFieldWithCli: &meta.InputParam{Value: "test", HasParsed: true},
		config.ModeWithCli:         &meta.InputParam{Value: "token", HasParsed: true},
		config.XAuthTokenWithCli:   &meta.InputParam{Value: "1", HasParsed: true}}
	err = getParamMapAndCheck(context)
	assert.Nil(t, err)
	assert.Len(t, context.InputParams, 3)

	context.InputParams = meta.InputParams{
		config.ProfileField: &meta.InputParam{Value: "test", HasParsed: true},
		config.Mode:         &meta.InputParam{Value: "token", HasParsed: true},
		config.XAuthToken:   &meta.InputParam{Value: "1", HasParsed: true}}
	err = getParamMapAndCheck(context)
	assert.Nil(t, err)
	assert.Len(t, context.InputParams, 3)

	context.InputParams = meta.InputParams{}
	_ = getParamMapAndCheck(context)
	assert.Len(t, context.InputParams, 0)
}

func TestCheckSystemParamKey(t *testing.T) {
	systemParamMap := model.GetSystemParamMap()
	configureParamMap, ok := systemParamMap[model.ConfigureOperate]
	assert.True(t, ok)
	if !ok {
		return
	}
	paramMap := make(meta.InputParams)
	configureCmdParamsFunc, ok := configureParamMap["init"]
	if assert.True(t, ok) {
		assert.Nil(t, checkSystemParamKey(paramMap, configureCmdParamsFunc()))
	}

	paramMap[config.Region] = &meta.InputParam{Value: "testRegion", HasParsed: true}
	configureCmdParamsFunc, ok = configureParamMap["set"]
	assert.Nil(t, checkSystemParamKey(paramMap, configureCmdParamsFunc()))
	delete(paramMap, config.Region)

	paramMap[config.ProfileField] = &meta.InputParam{Value: "testProfile", HasParsed: true}
	configureCmdParamsFunc, ok = configureParamMap["show"]
	assert.Nil(t, checkSystemParamKey(paramMap, configureCmdParamsFunc()))

	configureCmdParamsFunc, ok = configureParamMap["delete"]
	assert.Nil(t, checkSystemParamKey(paramMap, configureCmdParamsFunc()))

	paramMap[config.OutputRows] = &meta.InputParam{Value: "profiles", HasParsed: true}
	delete(paramMap, config.ProfileField)
	configureCmdParamsFunc, ok = configureParamMap["list"]
	assert.Nil(t, checkSystemParamKey(paramMap, configureCmdParamsFunc()))
}
