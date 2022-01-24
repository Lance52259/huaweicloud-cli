// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/util"
)

// 打印版本号
func showVersion(ctx *Context) {
    if ctx.command == nil {
        return
    }
    description := util.GetMessage(util.MSG_VERSION_USAGE_TIP)

    if checkSingleCmdParam(ctx, description) {
        return
    }
    util.InfoWrite(ctx.Write, util.GetMessageWithOneParam(util.MSG_THE_CURRENT_VERSION_TIP, config.GetVersion()))
}

func checkSingleCmdParam(ctx *Context, description string) bool {
    if ctx.command.isHelp {
        singleCmdHelpWithoutParam(ctx, description)
        return true
    }
    if ctx.command.operation != util.NullString {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, ctx.command.operation))
        singleCmdHelpWithoutParam(ctx, description)
        return true
    }
    if len(ctx.inputParams) > 0 {
        util.UseError.Errorln(fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, buildInvalidParamMess(ctx.inputParams))))
        singleCmdHelpWithoutParam(ctx, description)
        return true
    }
    return false
}

func singleCmdHelpWithoutParam(ctx *Context, description string) {
    config.ShowCliInfo(ctx.Write)
    util.WritePrint(ctx.Write, "%s%s\n", config.Operation, config.Colon)
    util.NoteWrite(ctx.Write, util.SpaceStr+ctx.command.service)
    util.WritePrint(ctx.Write, "\n%s%s\n%s%s\n", config.Description, config.Colon, util.SpaceStr, description)
}
