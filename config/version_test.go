/*
Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
*/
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

    ShowCliInfo()
    assert.True(t, true)
}

func TestShowVersion(t *testing.T) {

    singleCmd := []string{"hcloud", "version", "--help"}
    ShowVersion(singleCmd)

    singleCmd = []string{"hcloud", "version", "--XXX"}
    ShowVersion(singleCmd)
    assert.True(t, true)
}
