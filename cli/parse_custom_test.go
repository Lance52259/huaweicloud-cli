// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"testing"
)

func TestValueForDryRun(t *testing.T) {
	tempDryRunMode := util.DryRunMode
	util.DryRunMode = true
	result := valueForDryRun(&meta.InputParamValue{Value: "xx", IsEncrypt: true})
	assert.Equal(t, util.AnonymousString, result)

	result = valueForDryRun(&meta.InputParamValue{Value: "xx", IsEncrypt: false})
	assert.Equal(t, "xx", result)

	util.DryRunMode = false
	result = valueForDryRun(&meta.InputParamValue{Value: "xx", IsEncrypt: true})
	assert.Equal(t, "xx", result)

	util.DryRunMode = tempDryRunMode
}

func TestExecutionWhenCustomInJsonInput(t *testing.T) {
	context := model.InitializeNewCLIContext()
	err := executionWhenCustomInJsonInput(context, "xx", false)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	err = executionWhenCustomInJsonInput(context, "custom1.xx", true)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	context.ConfirmCustomJsonInput = true
	err = executionWhenCustomInJsonInput(context, "custom.xx", false)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	context.ConfirmCustomJsonInput = false
	context.Command.JsonInputInfo = &model.JsonInputInfo{JsonKey: "test"}
	err = executionWhenCustomInJsonInput(context, "custom.xx", true)
	assert.NotNil(t, err)
}
