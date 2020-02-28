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
	err := util.OpenCliLogFile()
	if nil != err {
		panic(err)
	}
}

func exit() {
	util.CloseCliLogFile()
}

func main() {

	//Catch all exceptions, and provide friendly information
	defer func() {
		exit()
		if r := recover(); r != nil {
			fmt.Println("ERROR: ", r)
		}
	}()

	if !cli.PreCheckInput(os.Args) {
		cli.SystemHelp()
		return
	}

	cli.ProcessCommand(os.Args)
}
