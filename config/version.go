// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package config

import (
    "fmt"
    "hwcloudcli/util"
    "io"
)

var (
    version = "0.1"
)

// 获取版本号
func GetVersion() string {
    return version
}

// 获取版权信息
func GetCopyright() string {
    return fmt.Sprintf(trademark, version)
}

// 打印版权信息
func ShowCliInfo(write io.Writer) {
    util.WritePrint(write, "\n%s\n\n", GetCopyright())
}
