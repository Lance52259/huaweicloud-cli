// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package util

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
)

var write = new(bytes.Buffer)

func TestInitMsg(t *testing.T) {
	dictCN = make(map[string]string)
	dictEN = make(map[string]string)
	assert.Len(t, dictCN, 0)
	assert.Len(t, dictEN, 0)
	initMsg()
	assert.NotEmpty(t, dictCN)
	assert.Len(t, dictCN, len(dictEN))
	for key := range dictCN {
		_, ok := dictEN[key]
		assert.True(t, ok, "missing EN message for key: %s", key)
	}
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
	WritePrint(nil, "%s", "testNoteWrite")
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
