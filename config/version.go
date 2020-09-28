/*
Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
*/
package config

import (
    "fmt"
    "hwcloudcli/util"
)

var (
    version = "0.1"
)

func GetVersion() string {
    return version
}

func GetCopyright() string {
    return fmt.Sprintf(trademark, version)
}

func ShowCliInfo() {
    fmt.Println()
    fmt.Println(GetCopyright())
    fmt.Println()
}

func ShowVersion(singleCmd []string) {
    operation := singleCmd[1]
    description := util.GetMessage(util.MSG_VERSION_USAGE_TIP, Language)

    if util.IsHelp(singleCmd) {
        SingleCmdHelpWithoutParam(operation, description)
        return
    }

    if len(singleCmd) != 2 {
        util.Errorln(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, Language, singleCmd[2]))
        SingleCmdHelpWithoutParam(operation, description)
        return
    }

    util.Warnln(GetVersion())
}

func SingleCmdHelpWithoutParam(operation string, description string) {
    ShowCliInfo()
    fmt.Println(Operation + Colon)
    util.Noteln(SpaceStr + operation)
    fmt.Println()
    fmt.Println(Description + Colon)
    fmt.Println(SpaceStr + description)
}
