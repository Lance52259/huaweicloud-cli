// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package cli

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"testing"
)

func TestValueForDryRun(t *testing.T) {
	tempDryRunMode := util.DryRunMode
	util.DryRunMode = true
	result := valueForDryRun(&meta.InputParam{Value: "xx", IsEncrypt: true})
	assert.Equal(t, util.AnonymousString, result)

	result = valueForDryRun(&meta.InputParam{Value: "xx", IsEncrypt: false})
	assert.Equal(t, "xx", result)

	util.DryRunMode = false
	result = valueForDryRun(&meta.InputParam{Value: "xx", IsEncrypt: true})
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
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INVALID_PARAMETER)))
}
