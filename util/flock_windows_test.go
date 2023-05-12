// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
//go:build windows
// +build windows

package util

import (
	"github.com/stretchr/testify/assert"
	"syscall"
	"testing"
)

func TestGetOsLang(t *testing.T) {
	dllKernel := syscall.NewLazyDLL("Kernel32.dll")
	proc := dllKernel.NewProc("GetUserDefaultUILanguage")
	langId, _, _ := proc.Call()
	if langId != 2052 {
		assert.Equal(t, LangEn, GetOsLang())
	} else {
		assert.Equal(t, LangCn, GetOsLang())
	}
}
