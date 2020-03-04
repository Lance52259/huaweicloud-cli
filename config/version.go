package config

import (
	"fmt"
	"hwcloudcli/meta"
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

func printCliVersion() {
	fmt.Println("huaweicloud cli version", GetVersion())
}

func PrintVersion(singleCmd []string) {
	printCliVersion()
	meta.PrintMetaVersion()
}

