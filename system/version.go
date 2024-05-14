// Package system
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2024. All rights reserved.
package system

import (
	"hwcloudcli/model"
	"hwcloudcli/util"
)

// ShowVersion 打印版本号
func ShowVersion(ctx *model.Context) {
	if ctx.Command == nil {
		return
	}
	if !versionCmdParamValid(ctx) {
		return
	}
	util.InfoWrite(ctx.Write, util.GetMessageWithTwoParam(util.MSG_THE_CURRENT_VERSION_TIPS, util.CliName, util.CliVersion))
}

// 校验version命令的参数是否合法
func versionCmdParamValid(ctx *model.Context) bool {
	if ctx.Command.GetHelp() {
		versionOperationHelp(ctx.Write)
		return false
	}
	if ctx.Command.Operation != util.NullString {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, ctx.Command.Operation)))
		versionOperationHelp(ctx.Write)
		return false
	}
	if len(ctx.InputParams) > 0 {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, model.BuildInvalidParamMess(ctx.InputParams))))
		versionOperationHelp(ctx.Write)
		return false
	}
	return true
}
