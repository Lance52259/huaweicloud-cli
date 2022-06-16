// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "testing"
)

func TestShowVersion(t *testing.T) {
    expect := "\nKooCLI(Koo Command Line Interface) Version " + util.CliVersion + " Copyright(C) 2020-2022 www.huaweicloud.com\n\nDescription:\n  打印当前版本号\n\nUsage:\n  " + util.CliShortName + " version\n"
    params := [][]string{{util.CliShortName, "version", paramHelp}, {util.CliShortName, "version", "XXX"}, {util.CliShortName, "version", "--XXX=XX"}}
    write.Reset()
    context := initializeNewCLIContext()
    context.Write = write
    for _, value := range params {
        context.Write.(*bytes.Buffer).Reset()
        command, userParams, err := buildInputParamMapAndCommand(value)
        assert.Nil(t, err)
        if err != nil {
            return
        }
        context.command = command
        context.inputParams = userParams
        showVersion(context)
        assert.Equal(t, expect, context.Write.(*bytes.Buffer).String())
    }

    context.Write.(*bytes.Buffer).Reset()
    context.inputParams = meta.UserParams{}
    showVersion(context)
    if !util.IsWindows() {
        assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_THE_CURRENT_VERSION_TIP, util.CliName, util.CliVersion)+"\n", context.Write.(*bytes.Buffer).String())
    }

    context.Write.(*bytes.Buffer).Reset()
    context.command = nil
    showVersion(context)
    assert.Empty(t, context.Write.(*bytes.Buffer).String())
}

func TestVersionCmdParamValid(t *testing.T) {
    write.Reset()
    command := &Command{service: "version", operation: "test"}
    userParams := meta.UserParams{}
    context := initializeCLIContext(command, write, userParams)
    isRight := versionCmdParamValid(context)
    assert.False(t, isRight)

    command.operation = util.NullString
    isRight = versionCmdParamValid(context)
    assert.True(t, isRight)

    context.inputParams = meta.UserParams{"a": &meta.UserParamValue{Value: "test", HasParsed: true}}
    isRight = versionCmdParamValid(context)
    assert.False(t, isRight)
}

func TestVersionOperationHelp(t *testing.T) {
    write.Reset()
    context := initializeNewCLIContext()
    context.command.service = versionOperate
    context.Write = write
    versionOperationHelp(context)
    expect := "\nKooCLI(Koo Command Line Interface) Version " + util.CliVersion + " Copyright(C) 2020-2022 www.huaweicloud.com\n\nDescription:\n  打印当前版本号\n\nUsage:\n  " + util.CliShortName + " version\n"
    assert.Equal(t, expect, context.Write.(*bytes.Buffer).String())
}
