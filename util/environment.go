// Package util
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package util

import (
	"fmt"
	"io"
	"os"
	"runtime"
)

const (
	betaEnv  = "beta"
	gammaEnv = "gamma"
)

const (
	OnLineYear       = 2026
	userAgentValue   = "HCloud-CLI/%s"
	packageNameValue = "huaweicloud"
	cliNameValue     = "huaweicloud-cli"
	cliShortNameVal  = "hcloud"
)

const (
	homeSupportUrl      = "/productdesc-hcli/hcli_01.html"
	downloadSupportUrl  = "/qs-hcli/hcli_02_003.html"
	jsonInputSupportUrl = "/usermanual-hcli/hcli_05_12.html"
	authSupportUrl      = "/usermanual-hcli/hcli_09.html"
)

// IsBetaEnvironment 判断是否为beta环境
func IsBetaEnvironment() bool {
	return Environment == betaEnv
}

// IsGammaEnvironment 判断是否为gamma环境
func IsGammaEnvironment() bool {
	return Environment == gammaEnv
}

// CheckCloudShell 检查是否为cloud shell环境
func CheckCloudShell() bool {
	return os.Getenv(specialEnvFlag) == cloudShellValue
}

// CheckHcloudToolkit 检查是否为hcloud toolkit环境
func CheckHcloudToolkit() bool {
	return os.Getenv(specialEnvFlag) == hcloudToolkitValue
}

// IsWindows 判断是否是windows系统
func IsWindows() bool {
	return runtime.GOOS == "windows"
}

// IsMacOS 判断是否是mac系统
func IsMacOS() bool {
	return runtime.GOOS == "darwin"
}

// GetPrivacyStatementMessage 定义同意隐私声明的文字描述
func GetPrivacyStatementMessage() string {
	return GetMessageWithThreeParam(MSG_FIRST_TIME_NETWORK_PROMPT_TIPS, CliName,
		GetMessage(MSG_PRIVACY_STATEMENT_FOR_HCLOUD_TIPS), PrivacyStatementUrl)
}

// GetUserAgentValue 返回UserAgent
func GetUserAgentValue() string {
	userAgent := fmt.Sprintf(userAgentValue, CliVersion)
	if CheckCloudShell() {
		return fmt.Sprintf("HCloud-CloudShell-CLI/%s", CliVersion)
	}
	return userAgent
}

// GetSupportUrl 返回support文档链接
func GetSupportUrl(usage supportDocUsage) string {
	var supportUrl string
	switch usage {
	case HomeSupport:
		supportUrl = homeSupportUrl
	case DownloadSupport:
		supportUrl = downloadSupportUrl
	case JsonInputSupport:
		supportUrl = jsonInputSupportUrl
	case AuthSupport:
		supportUrl = authSupportUrl
	default:
		return SupportBaseUrl
	}
	return SupportBaseUrl + supportUrl
}

// PrintCLILogo 打印CLI Logo
func PrintCLILogo(write io.Writer) {
	WritePrint(write, "%s\n", " _   _                          _  ____ _                 _  ____ _     ___ ")
	WritePrint(write, "%s\n", "| | | |_   _  __ ___      _____(_)/ ___| | ___  _   _  __| |/ ___| |   |_ _|")
	WritePrint(write, "%s\n", "| |_| | | | |/ _` \\ \\ /\\ / / _ \\ | |   | |/ _ \\| | | |/ _` | |   | |    | | ")
	WritePrint(write, "%s\n", "|  _  | |_| | (_| |\\ V  V /  __/ | |___| | (_) | |_| | (_| | |___| |___ | | ")
	WritePrint(write, "%s\n\n", "|_| |_|\\__,_|\\__,_| \\_/\\_/ \\___|_|\\____|_|\\___/ \\__,_|\\__,_|\\____|_____|___|")
	WritePrint(write, "%s\n\n", GetMessageWithOneParam(MSG_WELCOME_TIPS, CliFullName))
}
