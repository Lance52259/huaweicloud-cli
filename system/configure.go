// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package system

import (
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"strings"
)

func DoConfigureCmd(ctx *model.Context) {
	if ctx.Command == nil {
		return
	}
	if !checkMultiCmdInput(ctx.Command, config.ConfigureCmd) {
		config.ConfigureHelp(ctx.Write)
		return
	}
	ctx.Command.Operation = strings.ToLower(ctx.Command.Operation)
	if ctx.Command.IsHelp {
		config.ConfigureOperationHelp(ctx.Command.Operation, ctx.Write)
		return
	}

	util.SetCliLoggerFormat(ctx.Command.Service, ctx.Command.Operation)
	if err := getParamMapAndCheck(ctx); err != nil {
		util.Errorln(err)
		util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithThreeParam(util.MSG_SYSTEM_HELP_TIP, util.CliShortName, ctx.Command.Service, ctx.Command.Operation)))
		return
	}
	doConfigCmd(ctx, ctx.Command.Operation)
}

func doConfigCmd(ctx *model.Context, configOpt string) {
	switch configOpt {
	case config.InitOperation:
		config.InitConfigure()
	case config.SetOperation:
		config.SetConfigure(ctx.Command.Conf, ctx.InputParams)
	case config.ShowOperation:
		config.ShowConfigure(ctx.Command.Conf, ctx.InputParams, ctx.Write)
	case config.ListOperation:
		config.ListConfigure(ctx.Command.Conf, ctx.InputParams, ctx.Write)
	case config.DeleteOperation:
		config.DeleteConfigure(ctx.Command.Conf, ctx.InputParams)
	case config.TestOperation:
		config.CheckConfigureFormat(ctx.Command.Conf)
	case config.ClearOperation:
		config.ClearAllConfigure()
	default:
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_ERROR, ctx.Command.Operation)))
		config.ConfigureHelp(ctx.Write)
	}
}
