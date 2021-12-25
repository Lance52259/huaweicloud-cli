// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package util

import (
    "github.com/stretchr/testify/assert"
    "log"
    "os"
    "testing"
)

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
    debugLog = log.New(os.Stdout, "[debug info] ", log.LstdFlags)
    CLIDebug("Print debug info.")
    DebugMode = false
    assert.True(t, true)
}
