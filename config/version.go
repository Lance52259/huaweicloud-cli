package config

import (
	"fmt"
	"hwcloudcli/util"
)

var (
	version = "0.1"
)

func GetVersion() string {
	return version
}

func GetCopyright() string {
	return "HCloud (Huawei Cloud CLI) " + "Version " + version + " Copyright(C) 2020" + " www.huaweicloud.com"
}

func ShowCliInfo() {
	fmt.Println()
	fmt.Println(GetCopyright())
	fmt.Println()
}

func ShowVersion(singleCmd []string) {
	operation := singleCmd[1]
	description := "Print cli version."

	if util.IsHelp(singleCmd) {
		SingleCmdHelpWithoutParam(operation, description)
		return
	}

	if 2 != len(singleCmd) {
		fmt.Println("invalid param ", singleCmd[2])
		SingleCmdHelpWithoutParam(operation, description)
		return
	}

	fmt.Println(GetVersion())
}

func SingleCmdHelpWithoutParam(operation string, description string) {
	ShowCliInfo()
	fmt.Println(OPERATION + ":")
	fmt.Println(SpaceStr + operation)
	fmt.Println()
	fmt.Println(DESCRIPTION + ":")
	fmt.Println(SpaceStr + description)
}
