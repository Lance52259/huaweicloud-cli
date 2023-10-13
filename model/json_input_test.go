// Package model
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package model

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"os"
	"path/filepath"
	"testing"
)

func TestUnmarshalJsonInput(t *testing.T) {
	ctx := NewCLIContext()
	err := ctx.UnmarshalJsonInput()
	assert.Nil(t, err)

	ctx.Command.JsonInputInfo = &JsonInputInfo{JsonKey: config.JsonInputWithCli, JsonValue: "test.txt", Content: &Skeleton{}}
	err = ctx.UnmarshalJsonInput()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INCORRECT_FILE_TYPE_ERROR, ctx.Command.JsonInputInfo.JsonKey, common.JsonSuffix)))

	filePath := filepath.Join(common.RootPath, "test.json")
	ctx.Command.JsonInputInfo.JsonValue = filePath
	err = ctx.UnmarshalJsonInput()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, config.JsonInputWithCli, util.GetMessage(util.MSG_PARAM_FILE_CANNOT_FIND_ERROR))))

	err = os.MkdirAll(filePath, 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ctx.UnmarshalJsonInput()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, config.JsonInputWithCli, util.GetMessage(util.MSG_PARAM_FILE_CANNOT_FIND_ERROR))))
	util.RemovePath(filePath)

	err = os.WriteFile(filePath, []byte("test"), 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer util.RemovePath(filePath)
	err = ctx.UnmarshalJsonInput()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_JSONINPUT_FILE_PARSE_ERROR, ctx.Command.JsonInputInfo.JsonKey)))

	err = os.WriteFile(filePath, []byte(util.EmptyMap), 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ctx.UnmarshalJsonInput()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_JSONINPUT_FORMAT_ERROR, ctx.Command.JsonInputInfo.JsonKey, util.GetSupportUrl(util.JsonInputSupport))))

	content := `{"formData":{"image_file":"images(1).jpg","attributes":"0,1,2,3"}}`
	err = os.WriteFile(filePath, []byte(content), 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ctx.UnmarshalJsonInput()
	assert.Nil(t, err)
}
