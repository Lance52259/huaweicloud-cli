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
                return fmt.Errorf("[ERROR] Log file is full, cli can not do any command.")
        }

        return nil
}

func main() {

        err := initCli()
        if nil != err {
                fmt.Println(err)
                return
        }
        util.CLIDebug(fmt.Sprintf("DepositoryUrl=%v", config.DepositoryUrl))
        util.CLIDebug(fmt.Sprintf("ApiExplorerDomain=%v", config.ApiExplorerDomain))
        util.CLIDebug(fmt.Sprintf("envType=%v\n", meta.EnvType))
        util.CLIDebug(fmt.Sprintf("cliHome=%v", util.CliHome))
        util.CLIDebug(fmt.Sprintf("cliFilePath=%v", util.CliFileAbsPath))
        cli.ProcessCommand(os.Args)
}
