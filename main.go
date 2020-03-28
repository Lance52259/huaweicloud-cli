package main

import (
	"fmt"
	"hwcloudcli/cli"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"os"
)

func init() {
	meta.SetDefaultPath()
	meta.SetMetaExpireTime()
	util.SetCLIWorkMode(os.Args)
}

func main() {

	//Catch all exceptions, and provide friendly information
	defer func() {
		if r := recover(); r != nil {
			fmt.Println("ERROR: ", r)
		}
	}()

	if util.IsLogFull() {
		_ = util.RecordCommand(os.Args, "failed")
		fmt.Println("[WARNING] log file is full, cli can not do any command.")
		return
	}

	if !cli.PreCheckInput(os.Args) {
		cli.SystemHelp()
		return
	}

	cli.ProcessCommand(os.Args)
}
