// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package config

import (
    "fmt"
    "hwcloudcli/util"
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
func ShowCliInfo() {
    fmt.Printf("\n%s\n\n", GetCopyright())
}

// 打印版本号
func ShowVersion(singleCmd []string) {
    operation := singleCmd[1]
    description := util.GetMessage(util.MSG_VERSION_USAGE_TIP, Language)
    if util.IsHelp(singleCmd) {
        SingleCmdHelpWithoutParam(operation, description)
        return
    }
    if len(singleCmd) != 2 {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, Language, singleCmd[2]))
        SingleCmdHelpWithoutParam(operation, description)
        return
    }
    util.Warnln(GetVersion())
}

func SingleCmdHelpWithoutParam(operation string, description string) {
    ShowCliInfo()
    fmt.Println(Operation + Colon)
    util.Noteln(util.SpaceStr + operation)
    fmt.Printf("\n%s\n%s\n", Description+Colon, util.SpaceStr+description)
}
