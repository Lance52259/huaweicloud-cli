// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package main

import (
    "fmt"
    "hwcloudcli/cli"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "path/filepath"
    "runtime/debug"
)

func initCli() error {
    util.SetCLIWorkMode(os.Args)
    meta.SetCliName()
    // 设置可执行文件全路径  记录日志用全路径
    if err := util.SetCliAbsPath(); err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_FIND_HCLOUD_ERROR, util.CliShortName))
    }
    if err := meta.SetDefaultPath(); err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_GET_CURRENT_USER_HOME_ERROR, err.Error()))
    }
    util.RemovePath(filepath.Join(meta.RootPath, "history.log"), filepath.Join(meta.GetMetadataPath(), "custom")+string(os.PathSeparator))
    meta.SetMetaExpireTime()
    cli.SetCliIsMutual(os.Args)
    config.SetLanguage()
    cli.SetSupportAndPrivacyStatement()
    util.SetRequestHeaderLang()
    debug.SetTraceback("crash")
    cli.SetCliLogger()
    return nil
}

func main() {
    if err := initCli(); err != nil {
        util.Errorln(util.AddCliErrorTag(err))
        return
    }

    // 进行命令自动补全
    complete := cli.ParseAutoCompletionForBash()
    if complete != nil {
        completion := complete.AutoCompletion()
        if util.CheckHcloudTookit() {
            cli.PrintAutoCompleteForToolKit(completion, complete.CurrentArgs)
        } else {
            cli.PrintAutoComplete(completion, complete.CurrentArgs)
        }
        return
    }

    // 首次联网前确认
    if !cli.ConfirmAccessToNetwork() {
        return
    }

    // 如果文件cipher.json存在，检查是否需要更新
    config.UpdateCipher()

    cli.ProcessCommand(os.Args)
}
