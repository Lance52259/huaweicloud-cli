// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package config

import (
    "bytes"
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
    w := new(bytes.Buffer)
    ShowCliInfo(w)
    expect := "\nHCloud (Huawei Cloud CLI) Version " + GetVersion() + " Copyright(C) 2020 www.huaweicloud.com\n\n"
    assert.Equal(t, expect, w.String())
}

func TestShowVersion(t *testing.T) {
    w := new(bytes.Buffer)
    expect := "\nHCloud (Huawei Cloud CLI) Version " + GetVersion() + " Copyright(C) 2020 www.huaweicloud.com\n\nOperation:\n\nDescription:\n  打印CLI版本\n"
    result := "\nHCloud (Huawei Cloud CLI) Version " + GetVersion() + " Copyright(C) 2020 www.huaweicloud.com\n\nOperation:\n  version\n\nDescription:\n  打印CLI版本\n"
    params := map[string][]string{
        "help": []string{"hcloud", "version", "--help"},
        "xxx":  []string{"hcloud", "version", "--XXX"},
    }
    for _, value := range params {
        w.Reset()
        ShowVersion(value, w)
        if util.IsWindows() {
            assert.Equal(t, expect, w.String())
        } else {
            assert.Equal(t, result, w.String())
        }
    }

    singleCmd := []string{"hcloud", "version"}
    w.Reset()
    ShowVersion(singleCmd, w)
    if !util.IsWindows() {
        assert.Equal(t, GetVersion()+"\n", w.String())
    }
}

func TestSingleCmdHelpWithoutParam(t *testing.T) {
    description := "打印CLI版本"
    w := new(bytes.Buffer)
    SingleCmdHelpWithoutParam("version", description, w)
    var expect string
    if util.IsWindows() {
        expect = "\nHCloud (Huawei Cloud CLI) Version " + GetVersion() + " Copyright(C) 2020 www.huaweicloud.com\n\nOperation:\n\nDescription:\n  打印CLI版本\n"
    } else {
        expect = "\nHCloud (Huawei Cloud CLI) Version " + GetVersion() + " Copyright(C) 2020 www.huaweicloud.com\n\nOperation:\n  version\n\nDescription:\n  打印CLI版本\n"
    }
    assert.Equal(t, expect, w.String())
}
