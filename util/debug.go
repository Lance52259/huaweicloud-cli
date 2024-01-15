// Package util
// Copyright (c) Huawei Technologies Co., Ltd. 2021-2024. All rights reserved.
package util

import (
	"os"
)

var DebugMode = false

// IsDebug 判断是否是debug模式
func IsDebug() bool {
	return DebugMode
}

// CLIDebug debug模式下输出debug信息
func CLIDebug(str string) {
	if !IsDebug() {
		return
	}
	if os.Getenv(CompLine) == NullString && os.Getenv(CompPoint) == NullString {
		debugLog.Println(str)
	}
}

func DebugAndLog(str string) {
	CLIDebug(str)
	CliLogError(str)
}
