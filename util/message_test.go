// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package util

import (
	"bytes"
	"github.com/stretchr/testify/assert"
	"testing"
)

var write = new(bytes.Buffer)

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
	InteractWithOutLineWrap("testWarnWithOutLineWrap")
	WarnMode = true
	InteractWithOutLineWrap("testWarnWithOutLineWrap")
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
