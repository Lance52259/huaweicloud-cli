// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package util

import (
    "os"
    "strings"
)

var DebugMode = false

// 判断是否是debug模式
func IsDebug() bool {
    return DebugMode
}

// debug模式下输出debug信息
func CLIDebug(str string) {
    if !IsDebug() {
        return
    }
    for _, tag := range []ErrTag{OpenApiError, UseError, CliError} {
        tagStr := string(tag)
        if strings.Contains(str, tagStr) {
            str = tagStr + strings.ReplaceAll(str, tagStr, NullString)
            break
        }
    }
    if os.Getenv(CompLine) == NullString && os.Getenv(CompPoint) == NullString {
        debugLog.Println(str)
    }
}

func DebugAndLog(str string) {
    CLIDebug(str)
    CliLogError(str)
}
