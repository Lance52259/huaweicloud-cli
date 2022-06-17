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
    if !versionCmdParamValid(ctx) {
        return
    }
    util.InfoWrite(ctx.Write, util.GetMessageWithTwoParam(util.MSG_THE_CURRENT_VERSION_TIP, util.CliName, util.CliVersion))
}

// 校验version命令的参数是否合法
func versionCmdParamValid(ctx *Context) bool {
    if ctx.command.isHelp {
        versionOperationHelp(ctx)
        return false
    }
    if ctx.command.operation != util.NullString {
        util.Errorln(util.AddUseErrorTag(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, ctx.command.operation)))
        versionOperationHelp(ctx)
        return false
    }
    if len(ctx.inputParams) > 0 {
        util.Errorln(util.AddUseErrorTag(fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, buildInvalidParamMess(ctx.inputParams)))))
        versionOperationHelp(ctx)
        return false
    }
    return true
}

// 打印version命令的帮助信息
func versionOperationHelp(ctx *Context) {
    config.ShowCliInfo(ctx.Write)
    util.WritePrint(ctx.Write, "%s%s\n", config.Description, config.Colon)
    versionTip := util.GetMessage(util.MSG_VERSION_USAGE_TIP)
    fmt.Fprint(ctx.Write, config.FormatPrintWithOutParam(versionTip, fmt.Sprintf("%s version", util.CliShortName)))
}
