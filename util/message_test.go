// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package util

import (
	"bytes"
	"github.com/stretchr/testify/assert"
	"testing"
)

var write = new(bytes.Buffer)

func TestGetMessageWithTwoParam(t *testing.T) {
	SetMessageDict(LangEn)
	msg := GetMessageWithTwoParam(MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, "default", "test")
	assert.Equal(t, "Profile default deleted. The default profile is test.", msg)
	SetMessageDict(LangCn)
	msg = GetMessageWithTwoParam(MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, "default", "test")
	assert.Equal(t, "删除配置项default成功,默认配置项为test", msg)
}

func TestErrorln(t *testing.T) {
	Errorln(CliErrorType{})
	Errorln("testErrorLn")
}

func TestNoteln(t *testing.T) {
	Noteln("testNoteLn")
}

func TestNoteWithOutLineWrap(t *testing.T) {
	NoteWithOutLineWrap(write, "testNoteLn")
	if !IsWindows() {
		assert.Equal(t, "testNoteLn", write.String())
	}
	write.Reset()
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
	WarnWrite(write, "testWarnWrite")
	if !IsWindows() {
		assert.Equal(t, "testWarnWrite\n", write.String())
	}
	write.Reset()
}

func TestNoteWrite(t *testing.T) {
	NoteWrite(write, "testNoteWrite")
	if !IsWindows() {
		assert.Equal(t, "testNoteWrite\n", write.String())
	}
	write.Reset()
}

func TestInfoWrite(t *testing.T) {
	InfoWrite(write, "testInfoWrite")
	if !IsWindows() {
		assert.Equal(t, "testInfoWrite\n", write.String())
	}
	write.Reset()
}
