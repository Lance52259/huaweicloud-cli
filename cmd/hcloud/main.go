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
    meta.SetMetaExpireTime()
    cli.SetInnerRequestFlag()
    util.SetCLIWorkMode(os.Args)
    cli.SetCliIsMutual(os.Args)
    debug.SetTraceback("crash")
    // 设置可执行文件全路径  记录日志用全路径
    err := util.SetCliAbsPath()
    if err != nil {
        return err
    }
    return nil
}

func main() {
    _ = util.RecordCommand([]string{"test"}, "test")
    err := initCli()
    if err != nil {
        util.Errorln(fmt.Errorf(util.GetMessage(util.MSG_FIND_HCLOUD_ERROR, config.Language)))
        return
    }

    // 进行命令自动补全
    complete := cli.ParseAutoCompletionForBash()
    if complete != nil {
        cli.AutoCompletion(complete)
        return
    }

    config.SetLanguage()

    meta.Language = config.Language
    util.Language = config.Language

    // 如果文件cipher.json存在，检查是否需要更新
    config.UpdateCipher()
    cli.ProcessCommand(os.Args)
}
