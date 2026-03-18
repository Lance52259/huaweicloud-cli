// Copyright (c) Huawei Technologies Co., Ltd. 2020-2026. All rights reserved.
package util

import (
	"bytes"
	"github.com/stretchr/testify/assert"
	"testing"
)

var write = new(bytes.Buffer)

func TestInitMsg(t *testing.T) {
	dictCN = make(map[string]string)
	dictEN = make(map[string]string)
	assert.Len(t, dictCN, 0)
	assert.Len(t, dictEN, 0)
	initMsg()
	assert.Len(t, dictCN, 465)
	assert.Len(t, dictEN, 465)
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

func TestInteractWithOutLineWrap(t *testing.T) {
	WarnMode = false
	ConfirmationWithOutLineWrap("testWarnWithOutLineWrap")
	WarnMode = true
	ConfirmationWithOutLineWrap("testWarnWithOutLineWrap")
}

func TestWritePrint(t *testing.T) {
	WritePrint(nil, NullString, "testNoteWrite")
	WritePrint(write, "%sNoteWrite", "test")
	assert.Equal(t, "testNoteWrite", write.String())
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

func TestGetMessageWithTwoParam(t *testing.T) {
	SetMessageByLang(LangEn)
	msg := GetMessageWithTwoParam(MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, "default", "test")
	assert.Equal(t, "Profile default deleted. The default profile is test.", msg)
	SetMessageByLang(LangCn)
	msg = GetMessageWithTwoParam(MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, "default", "test")
	assert.Equal(t, "删除配置项default成功,默认配置项为test", msg)
}
