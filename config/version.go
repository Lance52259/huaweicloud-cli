// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package config

import (
    "fmt"
    "hwcloudcli/util"
    "io"
)

var (
    version = "0.1"
)

// 获取版本号
func GetVersion() string {
    return version
}

// 获取版权信息
func GetCopyright() string {
    return fmt.Sprintf(trademark, version)
}

// 打印版权信息
func ShowCliInfo(write io.Writer) {
    fmt.Fprintf(write, "\n%s\n\n", GetCopyright())
}

// 打印版本号
func ShowVersion(singleCmd []string, write io.Writer) {
    operation := singleCmd[1]
    description := util.GetMessage(util.MSG_VERSION_USAGE_TIP)
    if util.IsHelp(singleCmd) {
        SingleCmdHelpWithoutParam(operation, description, write)
        return
    }
    if len(singleCmd) != 2 {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, singleCmd[2]))
        SingleCmdHelpWithoutParam(operation, description, write)
        return
    }
    util.InfoWrite(write, util.GetMessageWithOneParam(util.MSG_THE_CURRENT_VERSION_TIP, GetVersion()))
}

func SingleCmdHelpWithoutParam(operation string, description string, write io.Writer) {
    ShowCliInfo(write)
    fmt.Fprintf(write, "%s%s\n", Operation, Colon)
    util.NoteWrite(write, util.SpaceStr+operation)
    fmt.Fprintf(write, "\n%s%s\n%s%s\n", Description, Colon, util.SpaceStr, description)
}
