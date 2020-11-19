// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package util

import (
    "github.com/stretchr/testify/assert"
    "os"
    "strings"
    "testing"
)

func TestSetCLIWorkMode(t *testing.T) {
    DebugMode = false
    SetCLIWorkMode([]string{"hcloud", "HWCloudCliTest", "AddResource", "--debug"})
    assert.True(t, DebugMode)
    DebugMode = false
}

func TestMakeDirIfNotExist(t *testing.T) {

    curDir := "TestMKDir"
    _, err := os.Stat(curDir);
    assert.True(t, os.IsNotExist(err))

    err = MakeDirIfNotExist(curDir)
    assert.Nil(t, err)
    _, err = os.Stat(curDir)
    assert.False(t, os.IsNotExist(err))
    _ = os.Remove(curDir)
}

func TestIsDebug(t *testing.T) {
    DebugMode = true
    result := IsDebug()
    assert.True(t, result)
    DebugMode = false
    result = IsDebug()
    assert.False(t, result)
}

func TestCLIDebug(t *testing.T) {
    DebugMode = true
    CLIDebug("Print debug info.")
    DebugMode = false
    assert.True(t, true)
}

func TestGetMetadataFilePath(t *testing.T) {
    path := GetMetadataFilePath()
    assert.True(t, strings.Contains(path,"hcloud"))
}
