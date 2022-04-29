// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package config

import (
    "github.com/stretchr/testify/assert"
    "testing"
)

func TestGetVersion(t *testing.T) {
    var version = GetVersion()
    assert.NotNil(t, version)
}

func TestGetCopyright(t *testing.T) {
    var copyright = GetCopyright()
    assert.NotNil(t, copyright)
}
func TestShowCliInfo(t *testing.T) {
    write.Reset()
    ShowCliInfo(write)
    expect := "\nKooCLI(Koo Command Line Interface) Version " + GetVersion() + " Copyright(C) 2020-2022 www.huaweicloud.com\n\n"
    assert.Equal(t, expect, write.String())
}
