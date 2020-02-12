package main

import (
	"./cli"
	"./config"
	"./util"
	"fmt"
	"os"
)


func init() {
	config.SetDefaultPath()
	cli.SetCliLogFormat()
	err := util.OpenCliLogFile()
	if nil != err {
		panic(err)
	}
	cli.RemoveOldFile(os.Args)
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
