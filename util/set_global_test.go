// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetCliName(t *testing.T) {
	SetCliName()
	assert.Equal(t, "hcloud", CliShortName)
	assert.Equal(t, "huaweicloud-cli", CliName)
}

func TestSetCliAbsPath(t *testing.T) {
	err := SetCliAbsPath()
	assert.Nil(t, err)
	assert.NotEmpty(t, CliFileAbsPath)
	assert.NotEmpty(t, CliHome)
}

func TestSetLanguageVars(t *testing.T) {
	SetLanguageVars(LangCn)
	assert.Contains(t, RequestHeaderLang, RequestHeaderCn)
}

func TestSetSupportAndPrivacyStatementByLang(t *testing.T) {
	tempPrivacyStatementUrl := PrivacyStatementUrl
	tempSupportBaseUrl := SupportBaseUrl

	SupportBaseUrl = "intl/en-us"
	PrivacyStatementUrl = "intl/en-us"
	setSupportAndPrivacyStatementByLang(LangCn)
	assert.Equal(t, "intl/zh-cn", SupportBaseUrl)
	assert.Equal(t, "intl/zh-cn", PrivacyStatementUrl)

	SupportBaseUrl = "intl/zh-cn"
	PrivacyStatementUrl = "intl/zh-cn"
	setSupportAndPrivacyStatementByLang(LangEn)
	assert.Equal(t, "intl/en-us", SupportBaseUrl)
	assert.Equal(t, "intl/en-us", PrivacyStatementUrl)

	PrivacyStatementUrl = tempPrivacyStatementUrl
	SupportBaseUrl = tempSupportBaseUrl
}

func TestSetFormatLang(t *testing.T) {
	setRequestHeaderByLang(LangEn)
	assert.Equal(t, RequestHeaderEn, RequestHeaderLang)
	setRequestHeaderByLang(LangCn)
	assert.Equal(t, RequestHeaderCn, RequestHeaderLang)
}

func TestSetWarnMode(t *testing.T) {
	SetWarnMode("test")
	assert.False(t, WarnMode)
	SetWarnMode(FalseStr)
	assert.False(t, WarnMode)
	SetWarnMode(TrueStr)
	assert.True(t, WarnMode)
}

func TestSetMessageByLang(t *testing.T) {
	SetMessageByLang(LangCn)
	assert.Equal(t, LangCn, MsgLang)
}
