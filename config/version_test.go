// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package config

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/util"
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
    expect := "\nHCloud CLI(Huawei Cloud CLI) Version " + GetVersion() + " Copyright(C) 2020-2021 www.huaweicloud.com\n\n"
    assert.Equal(t, expect, write.String())
}

func TestShowVersion(t *testing.T) {
    expect := "\nHCloud CLI(Huawei Cloud CLI) Version " + GetVersion() + " Copyright(C) 2020-2021 www.huaweicloud.com\n\nOperation:\n\nDescription:\n  打印HCloud CLI版本\n"
    result := "\nHCloud CLI(Huawei Cloud CLI) Version " + GetVersion() + " Copyright(C) 2020-2021 www.huaweicloud.com\n\nOperation:\n  version\n\nDescription:\n  打印HCloud CLI版本\n"
    params := map[string][]string{
        "help": {"hcloud", "version", "--help"},
        "xxx":  {"hcloud", "version", "--XXX"},
    }
    for _, value := range params {
        write.Reset()
        ShowVersion(value, write)
        if util.IsWindows() {
            assert.Equal(t, expect, write.String())
        } else {
            assert.Equal(t, result, write.String())
        }
    }

    singleCmd := []string{"hcloud", "version"}
    write.Reset()
    ShowVersion(singleCmd, write)
    if !util.IsWindows() {
        assert.Equal(t, util.GetMessageWithOneParam(util.MSG_THE_CURRENT_VERSION_TIP, GetVersion())+"\n", write.String())
    }
}

func TestSingleCmdHelpWithoutParam(t *testing.T) {
    description := "打印CLI版本"
    write.Reset()
    SingleCmdHelpWithoutParam("version", description, write)
    var expect string
    if util.IsWindows() {
        expect = "\nHCloud CLI(Huawei Cloud CLI) Version " + GetVersion() + " Copyright(C) 2020-2021 www.huaweicloud.com\n\nOperation:\n\nDescription:\n  打印CLI版本\n"
    } else {
        expect = "\nHCloud CLI(Huawei Cloud CLI) Version " + GetVersion() + " Copyright(C) 2020-2021 www.huaweicloud.com\n\nOperation:\n  version\n\nDescription:\n  打印CLI版本\n"
    }
    assert.Equal(t, expect, write.String())
}
