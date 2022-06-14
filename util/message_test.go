// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package util

import (
    "github.com/stretchr/testify/assert"
    "testing"
)

func TestGetMessageWithTwoParam(t *testing.T) {
    paramMap := make(map[string]string)
    paramMap["profile"] = "default"
    mesg := GetMessageWithTwoParam(MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, paramMap["profile"], "test")
    assert.Equal(t, "删除配置项default成功,默认配置项为test", mesg)
    Language = LangEn
    mesg = GetMessageWithTwoParam(MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, paramMap["profile"], "test")
    assert.Equal(t, "Profile default deleted. The default profile is test.", mesg)
    Language = LangCn
}

func TestWarnWithOutLineWrap(t *testing.T) {
    WarnMode = false
    WarnWithOutLineWrap("test")
    WarnMode = true
    WarnWithOutLineWrap("test")
    assert.True(t, true)
}

func TestWarnln(t *testing.T) {
    WarnMode = false
    Warnln("test")
    WarnMode = true
    Warnln("test")
    assert.True(t, true)
}

func TestWarnPrintf(t *testing.T) {
    WarnMode = false
    WarnPrintf("test")
    WarnMode = true
    WarnPrintf("test")
    assert.True(t, true)
}
