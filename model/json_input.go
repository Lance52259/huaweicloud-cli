// Package model
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package model

import (
	"encoding/json"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"path/filepath"
	"strings"
)

func (ctx *Context) UnmarshalJsonInput() error {
	if ctx.Command == nil || ctx.Command.JsonInputInfo == nil || ctx.Command.JsonInputInfo.JsonKey == util.NullString {
		return nil
	}
	// cli-jsonInput仅支持json文件
	if !strings.EqualFold(filepath.Ext(ctx.Command.JsonInputInfo.JsonValue), common.JsonSuffix) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INCORRECT_FILE_TYPE_ERROR, ctx.Command.JsonInputInfo.JsonKey, common.JsonSuffix))
	}
	realPath, err := util.CheckInputFileSize(ctx.Command.JsonInputInfo.JsonValue, util.MaxMetadataFileSize)
	if err != nil {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, ctx.Command.JsonInputInfo.JsonKey, err.Error()))
	}
	jsonBytes, err := util.ReadFileWithLock(realPath)
	if err != nil {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, ctx.Command.JsonInputInfo.JsonKey, err.Error()))
	}

	err = json.Unmarshal(jsonBytes, &ctx.Command.JsonInputInfo.Content)
	if err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_JSONINPUT_FILE_PARSE_ERROR, ctx.Command.JsonInputInfo.JsonKey))
	}
	// 校验jsonInput文件的格式是否正确
	if isAllPropertiesEmpty(ctx.Command.JsonInputInfo.Content) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_JSONINPUT_FORMAT_ERROR, ctx.Command.JsonInputInfo.JsonKey, util.GetSupportUrl(util.JsonInputSupport)))
	}
	return nil
}
