// Package util
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package util

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SetCliName 设置CLI的名称、短名
func SetCliName() {
	var ok bool
	CliShortName, ok = CLiShortNameMap[Station]
	if !ok {
		CliShortName = "hcloud"
	}

	CliName, ok = CLiNameMap[Station]
	if !ok {
		CliName = "KooCLI"
	}
}

// SetCliAbsPath 获取当前执行cli工具的绝对路径
func SetCliAbsPath() error {
	bin, err := os.Executable()
	if err != nil {
		return CliTagError(GetMessageWithOneParam(MSG_FIND_NO_CLI_ERROR, CliShortName))
	}
	binPath, err := filepath.Abs(bin)
	if err != nil {
		return CliTagError(GetMessageWithOneParam(MSG_FIND_NO_CLI_ERROR, CliShortName))
	}
	CliFileAbsPath = binPath
	CliHome = filepath.Dir(CliFileAbsPath)
	cliName := filepath.Base(CliFileAbsPath)
	_, err = os.Stat(CliFileAbsPath)
	if err == nil || !os.IsNotExist(err) {
		RemovePath(filepath.Join(CliHome, fmt.Sprintf(CliOld, cliName)))
		return nil
	}
	return CliTagError(GetMessageWithOneParam(MSG_FIND_NO_CLI_ERROR, CliShortName))
}

// SetLanguageVars 设置语言相关的全局变量
func SetLanguageVars(lang string) {
	setSupportAndPrivacyStatementByLang(lang)
	setRequestHeaderByLang(lang)
}

// 赋值support正确的文档链接以及隐私声明的文档链接
func setSupportAndPrivacyStatementByLang(lang string) {
	// 判断站点是否支持双语，需要按需切换语言
	if IsElemInSlice(Station, ChangeSupportUrlStation) {
		if lang == LangCn && strings.Contains(SupportBaseUrl, RequestHeaderEn) {
			SupportBaseUrl = strings.ReplaceAll(SupportBaseUrl, RequestHeaderEn, RequestHeaderCn)
			PrivacyStatementUrl = strings.ReplaceAll(PrivacyStatementUrl, RequestHeaderEn, RequestHeaderCn)
		} else if lang == LangEn && strings.Contains(SupportBaseUrl, RequestHeaderCn) {
			SupportBaseUrl = strings.ReplaceAll(SupportBaseUrl, RequestHeaderCn, RequestHeaderEn)
			PrivacyStatementUrl = strings.ReplaceAll(PrivacyStatementUrl, RequestHeaderCn, RequestHeaderEn)
		}
	}
}

// 设置Request请求头的语言
func setRequestHeaderByLang(lang string) {
	RequestHeaderLang = RequestHeaderCn
	if lang == LangEn {
		RequestHeaderLang = RequestHeaderEn
	}
}

// SetWarnMode 设置warn模式
func SetWarnMode(configWarnMode string) {
	WarnMode = strings.EqualFold(configWarnMode, TrueStr)
}

// SetMessageByLang 设置提示信息的语言类型
func SetMessageByLang(lang string) {
	MsgLang = lang
}
