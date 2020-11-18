// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package main

import (
    "fmt"
    "hwcloudcli/cli"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "runtime/debug"
)

func initCli() error {
    meta.SetDefaultPath()
    util.RemovePath(meta.GetRootPath() + "history.log")
    meta.SetMetaExpireTime()
    cli.SetInnerRequestFlag()
    util.SetCLIWorkMode(os.Args)
    cli.SetCliIsMutual(os.Args)
    config.SetLanguage()
    debug.SetTraceback("crash")
    logConfig, err := config.GetLogConfig()
    if err != nil {
        // debug 打印错误信息
        logConfig = util.NewDefaultLogger(meta.GetLogPath())
    } else {
        logConfig.Path = meta.GetLogPath()
    }

    util.NewCliLogger(logConfig)
    // 设置可执行文件全路径  记录日志用全路径
    return util.SetCliAbsPath()
}

func main() {
    if err := initCli(); err != nil {
        util.Errorln(fmt.Errorf(util.GetMessage(util.MSG_FIND_HCLOUD_ERROR, config.Language)))
        return
    }

    // 进行命令自动补全
    complete := cli.ParseAutoCompletionForBash()
    if complete != nil {
        cli.AutoCompletion(complete)
        return
    }

    // 如果文件cipher.json存在，检查是否需要更新
    config.UpdateCipher()

    cli.ProcessCommand(os.Args)
}
