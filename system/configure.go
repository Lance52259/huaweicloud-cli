// Package system
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2024. All rights reserved.
package system

import (
	"fmt"
	"strings"

	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/sso"
	"hwcloudcli/util"
)

func DoConfigureCmd(ctx *model.Context) {
	if ctx.Command == nil {
		return
	}
	if !checkMultiCmdInput(ctx.Command, config.GetConfigureCmd()) {
		config.ConfigureHelp(ctx.Write)
		return
	}
	ctx.Command.Operation = strings.ToLower(ctx.Command.Operation)
	if ctx.Command.GetHelp() {
		config.ConfigureOperationHelp(ctx.Command.Operation, ctx.Write)
		return
	}

	util.SetCliLoggerFormat(ctx.Command.Service, ctx.Command.Operation)
	if err := getParamMapAndCheck(ctx); err != nil {
		util.Errorln(err)
		util.Infoln(fmt.Sprintf("\n%s", util.GetMessageWithThreeParam(util.MSG_SYSTEM_HELP_TIPS,
			util.CliShortName, ctx.Command.Service, ctx.Command.Operation)))
		return
	}
	doConfigCmd(ctx, ctx.Command.Operation)
}

func doConfigCmd(ctx *model.Context, configOpt string) {
	switch configOpt {
	case config.InitOperation:
		config.InitConfigure()
	case config.SetOperation:
		ctx.Command.Conf.SetConfigure(ctx.InputParams)
	case config.ShowOperation:
		ctx.Command.Conf.ShowConfigure(ctx.InputParams, ctx.Write)
	case config.ListOperation:
		ctx.Command.Conf.ListConfigure(ctx.InputParams, ctx.Write)
	case config.DeleteOperation:
		ctx.Command.Conf.DeleteConfigure(ctx.InputParams)
	case config.TestOperation:
		ctx.Command.Conf.CheckConfigureFormat()
	case config.ClearOperation:
		config.ClearAllConfigure()
	case config.SsoOperation:
		sso.GetSsoAuth(ctx.Command.Conf, ctx.InputParams)
	case config.RotateKeyOperation:
		config.RotateKey(ctx.Command.Conf)
	default:
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_ERROR, ctx.Command.Operation)))
		config.ConfigureHelp(ctx.Write)
	}
}
