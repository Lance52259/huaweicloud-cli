// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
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
	result := checkMultiCmdInput(command, config.ConfigureCmd)
	assert.False(t, result)

	command.IsHelp = true
	result = checkMultiCmdInput(command, config.ConfigureCmd)
	assert.False(t, result)

	command.Operation = "aa"
	command.IsHelp = false
	result = checkMultiCmdInput(command, config.ConfigureCmd)
	assert.False(t, result)

	command.Operation = "set"
	result = checkMultiCmdInput(command, config.ConfigureCmd)
	assert.True(t, result)

	command.IsHelp = true
	result = checkMultiCmdInput(command, config.ConfigureCmd)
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
		config.ProfileFieldWithCli: &meta.InputParamValue{Value: "test", HasParsed: true},
		config.ModeWithCli:         &meta.InputParamValue{Value: "token", HasParsed: true},
		config.XAuthTokenWithCli:   &meta.InputParamValue{Value: "1", HasParsed: true}}
	err = getParamMapAndCheck(context)
	assert.Nil(t, err)
	assert.Len(t, context.InputParams, 3)

	context.InputParams = meta.InputParams{
		config.ProfileField: &meta.InputParamValue{Value: "test", HasParsed: true},
		config.Mode:         &meta.InputParamValue{Value: "token", HasParsed: true},
		config.XAuthToken:   &meta.InputParamValue{Value: "1", HasParsed: true}}
	err = getParamMapAndCheck(context)
	assert.Nil(t, err)
	assert.Len(t, context.InputParams, 3)

	context.InputParams = meta.InputParams{}
	_ = getParamMapAndCheck(context)
	assert.Len(t, context.InputParams, 0)
}

func TestCheckSystemParamKey(t *testing.T) {
	paramMap := make(meta.InputParams)
	operation := "init"
	err := checkSystemParamKey(paramMap, config.ConfigureCmdParams[operation])
	assert.Nil(t, err)

	operation = "set"
	paramMap[config.Region] = &meta.InputParamValue{Value: "testRegion", HasParsed: true}
	err = checkSystemParamKey(paramMap, config.ConfigureCmdParams[operation])
	assert.Nil(t, err)
	delete(paramMap, config.Region)

	operation = "show"
	paramMap[config.ProfileField] = &meta.InputParamValue{Value: "testProfile", HasParsed: true}
	err = checkSystemParamKey(paramMap, config.ConfigureCmdParams[operation])
	assert.Nil(t, err)

	operation = "delete"
	err = checkSystemParamKey(paramMap, config.ConfigureCmdParams[operation])
	assert.Nil(t, err)

	operation = "list"
	paramMap[config.OutputRows] = &meta.InputParamValue{Value: "profiles", HasParsed: true}
	delete(paramMap, config.ProfileField)
	err = checkSystemParamKey(paramMap, config.ConfigureCmdParams[operation])
	assert.Nil(t, err)
}
