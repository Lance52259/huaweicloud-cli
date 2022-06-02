// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package config

import (
    "fmt"
    "github.com/sirupsen/logrus"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "path/filepath"
    "testing"
)

func TestCheckLevel(t *testing.T) {
    paramValue := &meta.UserParamValue{Value: "test", IsEncrypt: false, IsCustom: false, HasParsed: false}
    err := checkLevel(Level, paramValue)
    assert.NotNil(t, err)
    paramValue = &meta.UserParamValue{Value: "info", IsEncrypt: false, IsCustom: false, HasParsed: false}
    err = checkLevel(Level, paramValue)
    assert.Nil(t, err)
    assert.Equal(t, 4, paramValue.IntValue)
}

func TestCheckIntTypeParam(t *testing.T) {
    paramValue := &meta.UserParamValue{Value: "test", IsEncrypt: false, IsCustom: false, HasParsed: false}
    err := checkIntTypeParam(MaxFileSize, paramValue)
    assert.NotNil(t, err)
    paramValue = &meta.UserParamValue{Value: "-10", IsEncrypt: false, IsCustom: false, HasParsed: false}
    err = checkIntTypeParam(MaxFileSize, paramValue)
    assert.NotNil(t, err)
    paramValue = &meta.UserParamValue{Value: "10", IsEncrypt: false, IsCustom: false, HasParsed: false}
    err = checkIntTypeParam(MaxFileSize, paramValue)
    assert.Nil(t, err)
    assert.Equal(t, 10, paramValue.IntValue)
}

func TestSetLogConfig(t *testing.T) {
    paramMap := make(meta.UserParams)
    paramMap[MaxFileSize] = &meta.UserParamValue{Value: "10", IsCustom: false, IsEncrypt: false, HasParsed: false, IntValue: 10}
    paramMap[MaxFileNum] = &meta.UserParamValue{Value: "3", IsCustom: false, IsEncrypt: false, HasParsed: false, IntValue: 3}
    paramMap[Level] = &meta.UserParamValue{Value: "4", IsCustom: false, IsEncrypt: false, HasParsed: false, IntValue: 4}
    paramMap[RetentionPeriod] = &meta.UserParamValue{Value: "30", IsCustom: false, IsEncrypt: false, HasParsed: false, IntValue: 30}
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
    util.RemovePath(filepath.Join(meta.RootPath, util.CliLogConfigName))
}

func TestLogOperationHelp(t *testing.T) {
    write.Reset()
    LogOperationHelp(write)
    expect := "\nKooCLI(Koo Command Line Interface) Version " + util.CliVersion + " Copyright(C) 2020-2022 www.huaweicloud.com\n\nDescription:\n  " +
        "配置或查看日志相关参数\n\nUsage:\n  " + util.CliShortName + " log <operation>\n\nAvailable Operations:\n"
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
    optional    string    日志记录级别[info|warning|error]
  --max-file-size
    optional    int       单个日志文件大小(M)(0表示日志不切分)
  --max-file-num
    optional    int       日志文件保留个数(0表示保留所有日志文件)
  --retention-period
    optional    int       日志文件保留时间(天)(0表示永久保留)
`
    assert.Contains(t, write.String(), "Description:\n  配置日志相关参数")
    assert.Contains(t, write.String(), fmt.Sprintf("Usage:\n  %s log set --level=info --param1=value1 ...", util.CliShortName))
    assert.Contains(t, write.String(), expect)

    write.Reset()
    LogDetailOperationHelp(ShowOperation, write)
    assert.Contains(t, write.String(), "Description:\n  列出所有日志相关参数")
    assert.Contains(t, write.String(), fmt.Sprintf("Usage:\n  %s log show", util.CliShortName))
}
