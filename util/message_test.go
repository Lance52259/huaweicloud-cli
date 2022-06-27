// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package util

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    "testing"
)

var write = new(bytes.Buffer)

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

func TestErrorln(t *testing.T) {
    Errorln(CliErrorType{})
    Errorln("testErrorLn")
}

func TestNoteln(t *testing.T) {
    Noteln("testNoteLn")
}

func TestInfoln(t *testing.T) {
    Infoln("testInfoLn")
}

func TestWarnln(t *testing.T) {
    WarnMode = false
    Warnln("testWarnLn")
    WarnMode = true
    Warnln("testWarnLn")
}

func TestWarnWithOutLineWrap(t *testing.T) {
    WarnMode = false
    WarnWithOutLineWrap("testWarnWithOutLineWrap")
    WarnMode = true
    WarnWithOutLineWrap("testWarnWithOutLineWrap")
}

func TestWarnPrintf(t *testing.T) {
    WarnMode = false
    WarnPrintf("testWarnPrintf")
    WarnMode = true
    WarnPrintf("testWarnPrintf")
}

func TestWarnWrite(t *testing.T) {
    write.Reset()
    WarnWrite(write, "testWarnWrite")
    if !IsWindows() {
        assert.Equal(t, "testWarnWrite\n", write.String())
    }
}

func TestNoteWrite(t *testing.T) {
    write.Reset()
    NoteWrite(write, "testNoteWrite")
    if !IsWindows() {
        assert.Equal(t, "testNoteWrite\n", write.String())
    }
}

func TestInfoWrite(t *testing.T) {
    write.Reset()
    InfoWrite(write, "testInfoWrite")
    if !IsWindows() {
        assert.Equal(t, "testInfoWrite\n", write.String())
    }
}
