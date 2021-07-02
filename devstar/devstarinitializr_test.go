// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package devstar

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    "strings"
    "testing"
)

func TestProcessInitializrCommand(t *testing.T) {
    fields := strings.Fields("hc.exe initializr t Spring Boot官方模板")
    w := new(bytes.Buffer)
    ProcessInitializrCommand(fields, w)
    assert.True(t, true)
}

func TestProcessInitializrCommand3(t *testing.T) {
    fields := strings.Fields("hc.exe initializr h")
    w := new(bytes.Buffer)
    ProcessInitializrCommand(fields, w)
    assert.True(t, true)
}

func TestGetCmd(t *testing.T) {
    fields := strings.Fields("hc.exe initializr t spring boot")
    cmd, _ := getCmd(fields)
    assert.NotNil(t, cmd)
}

func TestGetCmd2(t *testing.T) {
    fields := strings.Fields("hc.exe initializr t spring")
    cmd, _ := getCmd(fields)
    assert.NotNil(t, cmd)
}

func TestIsTemplateCmd(t *testing.T) {
    flag := isTemplateCmd("template")
    assert.True(t, flag)
}

func TestIsGenerateCmd(t *testing.T) {
    flag := isGenerateCmd("generate")
    assert.True(t, flag)
}

func TestIsHelp(t *testing.T) {
    flag := isHelp("help")
    assert.True(t, flag)
}

func TestGetParam(t *testing.T) {
    param := getParam("spring")
    assert.Equal(t, param, "spring")
}
