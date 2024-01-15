// Package system
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2024. All rights reserved.
package system

import (
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"strings"
)

func DoLogCmd(ctx *model.Context) {
	if ctx.Command == nil {
		return
	}
	if !checkMultiCmdInput(ctx.Command, config.LogCmd) {
		config.LogOperationHelp(ctx.Write)
		return
	}
	ctx.Command.Operation = strings.ToLower(ctx.Command.Operation)
	if ctx.Command.GetHelp() {
		config.LogDetailOperationHelp(ctx.Command.Operation, ctx.Write)
		return
	}
	util.SetCliLoggerFormat(ctx.Command.Service, ctx.Command.Operation)
	if err := getParamMapAndCheck(ctx); err != nil {
		util.Errorln(err)
		util.Infoln(fmt.Sprintf("\n%s", util.GetMessageWithThreeParam(util.MSG_SYSTEM_HELP_TIPS, util.CliShortName, ctx.Command.Service, ctx.Command.Operation)))
		return
	}
	if ctx.Command.Operation == config.ShowOperation {
		config.ShowLogConfig(ctx.Write)
		return
	}
	if err := config.SetLogConfig(ctx.InputParams); err != nil {
		util.Errorln(err)
	}
}
