// Copyright (c) Huawei Technologies Co., Ltd. 2023-2025. All rights reserved.
package util

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestSetCliName(t *testing.T) {
	Station = g42Station
	SetCliName()
	assert.Equal(t, "g42", CliShortName)
	assert.Equal(t, "G42Cloud CLI", CliName)
	Station = eCloudStation
	SetCliName()
	assert.Equal(t, "ecloud", CliShortName)
	assert.Equal(t, "ECLI", CliName)
	Station = caeStation
	SetCliName()
	assert.Equal(t, "cae", CliShortName)
	assert.Equal(t, "CaeCLI", CliName)
	Station = europeStation
	SetCliName()
	assert.Equal(t, "hcloud", CliShortName)
	assert.Equal(t, "KooCLI", CliName)
	Station = intlStation
	SetCliName()
	assert.Equal(t, "hcloud", CliShortName)
	assert.Equal(t, "KooCLI", CliName)
	Station = pCloudStation
	SetCliName()
	assert.Equal(t, "pcloud", CliShortName)
	assert.Equal(t, "CLI", CliName)
	Station = "test"
	SetCliName()
	assert.Equal(t, "hcloud", CliShortName)
	assert.Equal(t, "KooCLI", CliName)
	Station = cnStation
	SetCliName()
	assert.Equal(t, "hcloud", CliShortName)
	assert.Equal(t, "KooCLI", CliName)
}

func TestSetCliAbsPath(t *testing.T) {
	err := SetCliAbsPath()
	assert.Nil(t, err)
	assert.NotEmpty(t, CliFileAbsPath)
	assert.NotEmpty(t, CliHome)
}

func TestSetLanguageVars(t *testing.T) {
	Station = "g42"
	SetLanguageVars(LangCn)
	assert.Contains(t, RequestHeaderLang, RequestHeaderCn)
	Station = "cn"
}

func TestSetSupportAndPrivacyStatementByLang(t *testing.T) {
	tempPrivacyStatementUrl := PrivacyStatementUrl
	tempSupportBaseUrl := SupportBaseUrl
	setSupportAndPrivacyStatementByLang(LangCn)
	SupportBaseUrl = "intl/en-us"
	PrivacyStatementUrl = "intl/en-us"
	assert.Equal(t, "intl/en-us", SupportBaseUrl)
	assert.Equal(t, "intl/en-us", PrivacyStatementUrl)

	Station = "g42"
	setSupportAndPrivacyStatementByLang(LangCn)
	assert.Equal(t, "intl/zh-cn", SupportBaseUrl)
	assert.Equal(t, "intl/zh-cn", PrivacyStatementUrl)

	SupportBaseUrl = "intl/zh-cn"
	PrivacyStatementUrl = "intl/zh-cn"
	setSupportAndPrivacyStatementByLang(LangEn)
	assert.Equal(t, "intl/en-us", SupportBaseUrl)
	assert.Equal(t, "intl/en-us", PrivacyStatementUrl)
	Station = "cn"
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
