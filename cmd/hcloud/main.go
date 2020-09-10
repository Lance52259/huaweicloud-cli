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
        return fmt.Errorf(util.GetMessage(util.MSG_FIND_HCLOUD_ERROR, config.Language))
    }
    if util.IsLogFull() {
        _ = util.RecordCommand(os.Args, config.Failed)
        // EDQUOT  122 Quota exceeded  超出磁盘配额
        os.Exit(122)
    }
    return nil
}

func main() {
    err := initCli()
    if err != nil {
        util.Errorln(err)
        return
    }

    // 进行命令自动补全
    complete := cli.ParseAutoCompletionForBash()
    if complete != nil {
        cli.AutoCompletion(complete)
        return
    }

    err = config.SetLanguage()
    if err != nil {
        util.Errorln(err)
        return
    }
    meta.Language = config.Language
    util.Language = config.Language

    // 如果文件cipher.json存在，检查是否需要更新
    config.UpdateCipher()
    cli.ProcessCommand(os.Args)
}
