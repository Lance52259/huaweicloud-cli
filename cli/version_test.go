// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "testing"
)

func TestShowVersion(t *testing.T) {
    expect := "\nHCloud CLI(Huawei Cloud CLI) Version " + config.GetVersion() + " Copyright(C) 2020-2022 www.huaweicloud.com\n\nOperation:\n\nDescription:\n  打印当前版本号\n"
    result := "\nHCloud CLI(Huawei Cloud CLI) Version " + config.GetVersion() + " Copyright(C) 2020-2022 www.huaweicloud.com\n\nOperation:\n  version\n\nDescription:\n  打印当前版本号\n"
    params := [][]string{{"hcloud", "version", paramHelp}, {"hcloud", "version", "--XXX"}}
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
        if util.IsWindows() {
            assert.Equal(t, expect, context.Write.(*bytes.Buffer).String())
        } else {
            assert.Equal(t, result, context.Write.(*bytes.Buffer).String())
        }
    }

    context.Write.(*bytes.Buffer).Reset()
    context.inputParams = meta.UserParams{}
    showVersion(context)
    if !util.IsWindows() {
        assert.Equal(t, util.GetMessageWithOneParam(util.MSG_THE_CURRENT_VERSION_TIP, config.GetVersion())+"\n", context.Write.(*bytes.Buffer).String())
    }
}

func TestSingleCmdHelpWithoutParam(t *testing.T) {
    description := "打印CLI版本"
    write.Reset()
    context := initializeNewCLIContext()
    context.command.service = versionOperate
    context.Write = write
    singleCmdHelpWithoutParam(context, description)
    var expect string
    if util.IsWindows() {
        expect = "\nHCloud CLI(Huawei Cloud CLI) Version " + config.GetVersion() + " Copyright(C) 2020-2022 www.huaweicloud.com\n\nOperation:\n\nDescription:\n  打印CLI版本\n"
    } else {
        expect = "\nHCloud CLI(Huawei Cloud CLI) Version " + config.GetVersion() + " Copyright(C) 2020-2022 www.huaweicloud.com\n\nOperation:\n  version\n\nDescription:\n  打印CLI版本\n"
    }
    assert.Equal(t, expect, context.Write.(*bytes.Buffer).String())
}
