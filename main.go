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
        debug.SetTraceback("crash")
        //设置可执行文件全路径  记录日志用全路径
        util.SetCliAbsPath()
        if util.IsLogFull() {
                _ = util.RecordCommand(os.Args, "failed")
                //EDQUOT	122	Quota exceeded	超出磁盘配额
                os.Exit(122)
        }

        return nil
}

func main() {
        err := initCli()
        if nil != err {
                fmt.Println(err)
                return
        }
        err = config.SetLanguage()
        if nil != err {
                fmt.Println(err)
                return
        }
        meta.Language=config.Language

        // 如果文件cipher.json存在，检查是否需要更新
        config.UpdateCipher()

        cli.ProcessCommand(os.Args)
}



