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
		config.ConfigureOperationHelp(strings.ToLower(ctx.Command.Operation), ctx.Write)
		return
	}

	util.SetCliLoggerFormat(ctx.Command.Service, ctx.Command.Operation)
	if err := getParamMapAndCheck(ctx); err != nil {
		util.Errorln(err)
		util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithThreeParam(util.MSG_SYSTEM_HELP_TIP, util.CliShortName, ctx.Command.Service, ctx.Command.Operation)))
		return
	}
	if operationFunc, ok := config.ConfigureOperations[ctx.Command.Operation]; ok {
		operationFunc(ctx.Command.Conf, ctx.InputParams)
		return
	}
	util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_ERROR, ctx.Command.Operation)))
	config.ConfigureHelp(ctx.Write)
}
