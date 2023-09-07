// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
//go:build !windows
// +build !windows

package util

import (
	"github.com/stretchr/testify/assert"
	"os"
	"testing"
)

func TestGetOsLang(t *testing.T) {
	envLanguage := os.Getenv("LANGUAGE")
	err := os.Setenv("LANGUAGE", "zh:de")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, LangCn, GetOsLang())
	err = os.Setenv("LANGUAGE", "en_AU.UTF-8:en_GB.UTF-8")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, LangEn, GetOsLang())
	err = os.Setenv("LANGUAGE", "sv:de")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, LangEn, GetOsLang())
	err = os.Setenv("LANGUAGE", envLanguage)
	assert.Nil(t, err)
	if err != nil {
		return
	}
}

func TestErrorln_NonWin(t *testing.T) {
	errorln("test")
}

func TestInfoln_NonWin(t *testing.T) {
	infoln("test")
}

func TestInfoWithOutLineWrap_NonWin(t *testing.T) {
	infoWithOutLineWrap("test")
}

func TestWarnln_NonWin(t *testing.T) {
	warnln("test")
}

func TestWarnPrintf_NonWin(t *testing.T) {
	warnPrintf("%s...\n", "test")
}

func TestWarnWithOutLineWrap_NonWin(t *testing.T) {
	warnWithOutLineWrap("test")
}

func TestQuestionWithOutLineWrap_NonWin(t *testing.T) {
	questionWithOutLineWrap("test")
}

func TestConfirmationWithOutLineWrap_NonWin(t *testing.T) {
	confirmationWithOutLineWrap("test")
}

func TestNoteln_NonWin(t *testing.T) {
	noteln("test")
}

func TestNoteWithOutLineWrap_NonWin(t *testing.T) {
	noteWithOutLineWrap(write, "test")
}

func TestNoteWrite_NonWin(t *testing.T) {
	noteWrite(write, "test")
}

func TestInfoWrite_NonWin(t *testing.T) {
	infoWrite(write, "test")
}
