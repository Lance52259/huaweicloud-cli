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
