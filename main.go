package main

import (
        "fmt"
        "hwcloudcli/cli"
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

        if util.IsLogFull() {
                _ = util.RecordCommand(os.Args, "failed")
                return fmt.Errorf("[ERROR] Log file is full, cli can not do any command.")
        }

        return nil
}

func main() {

        //Catch all exceptions, and provide friendly information
        defer func() {
                if r := recover(); r != nil {
                        fmt.Println("ERROR: ", r)
                        debug.PrintStack()
                }
        }()
        //设置命令行安装目录
        _, cli.CliHome = util.GetCliNameAndHome(os.Args[0])
        err := initCli()
        if nil != err {
                fmt.Println(err)
                return
        }

        cli.ProcessCommand(os.Args)
}
