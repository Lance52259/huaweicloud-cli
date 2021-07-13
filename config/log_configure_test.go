// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package config

import (
    "github.com/sirupsen/logrus"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "path/filepath"
    "testing"
)

func TestCheckLevel(t *testing.T) {
    result, err := checkLevel("level", "test")
    assert.NotNil(t, err)
    assert.Equal(t, -1, result)
    result, err = checkLevel("level", "info")
    assert.Nil(t, err)
    assert.Equal(t, 4, result)
}

func TestCheckIntTypeParam(t *testing.T) {
    result, err := checkIntTypeParam(maxFileSize, "test")
    assert.NotNil(t, err)
    assert.Equal(t, -1, result)
    result, err = checkIntTypeParam(maxFileSize, "-10")
    assert.NotNil(t, err)
    assert.Equal(t, -1, result)
    result, err = checkIntTypeParam(maxFileSize, "10")
    assert.Nil(t, err)
    assert.Equal(t, 10, result)
}

func TestSetLogConfig(t *testing.T) {
    paramMap := make(map[string]int)
    paramMap[maxFileSize] = 10
    paramMap[maxFileNum] = 3
    paramMap[level] = 4
    paramMap[retentionPeriod] = 30
    result := SetLogConfig(paramMap)
    assert.Nil(t, result)
}

func TestGetLogConfig(t *testing.T) {
    result, err := GetLogConfig()
    assert.Nil(t, err)
    assert.Equal(t, logrus.InfoLevel, result.LogLevel)
    assert.Equal(t, int64(10), result.MaxFileSize)
    assert.Equal(t, 3, result.MaxFileNum)
    assert.Equal(t, 30, result.LogRetentionPeriod)
}

func TestShowLogConfig(t *testing.T) {
    write.Reset()
    ShowLogConfig(write)
    expect := "{\n  \"maxFileSize\": 10,\n  \"maxFileNum\": 3,\n  \"logLevel\": \"info\",\n  \"logRetentionPeriod\": 30\n}\n"
    assert.Equal(t, expect, write.String())
    util.RemovePath(filepath.Join(meta.GetRootPath(), util.CliLogConfigName))
}

func TestLogOperationHelp(t *testing.T) {
    write.Reset()
    LogOperationHelp(write)
    expect := "\nHCloud CLI(Huawei Cloud CLI) Version " + GetVersion() + " Copyright(C) 2020-2021 www.huaweicloud.com\n\nDescription:\n  配置或查看日志相关参数\n\nUsage:\n" +
        "  hcloud log <operation>\n\nAvailable Operations:\n"
    if util.IsWindows() {
        assert.Equal(t, expect, write.String())
    } else {
        assert.Equal(t, expect+"  set\n  show\n", write.String())
    }

}

func TestLogDetailOperationHelp(t *testing.T) {
    write.Reset()
    LogDetailOperationHelp(SetOperation, write)
    expect := `
Params:
  --level
    optional    string    指定日志记录级别[info|warning|error]
  --max-file-size
    optional    int       指定单个日志文件大小(M)(0表示日志不切分)
  --max-file-num
    optional    int       指定日志文件保留个数(0表示保留所有日志文件)
  --retention-period
    optional    int       指定日志文件保留时间(天)(0表示永久保留)
`
    assert.Contains(t, write.String(), "Description:\n  配置日志相关参数")
    assert.Contains(t, write.String(), "Usage:\n  hcloud log set --level=info --param1=value1 ...")
    assert.Contains(t, write.String(), expect)

    write.Reset()
    LogDetailOperationHelp(ShowOperation, write)
    assert.Contains(t, write.String(), "Description:\n  列出所有日志相关参数")
    assert.Contains(t, write.String(), "Usage:\n  hcloud log show")
}
