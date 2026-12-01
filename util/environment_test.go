// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package util

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIsBetaEnvironment(t *testing.T) {
	flag := IsBetaEnvironment()
	assert.True(t, flag)
	Environment = gammaEnv
	flag = IsBetaEnvironment()
	assert.False(t, flag)
	Environment = betaEnv
}

func TestIsGammaEnvironment(t *testing.T) {
	Environment = gammaEnv
	flag := IsGammaEnvironment()
	assert.True(t, flag)
	Environment = betaEnv
	flag = IsGammaEnvironment()
	assert.False(t, flag)
}

func TestCheckCloudShell(t *testing.T) {
	err := os.Setenv(specialEnvFlag, cloudShellValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	isCloudShell := CheckCloudShell()
	assert.True(t, isCloudShell)

	err = os.Unsetenv(specialEnvFlag)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	isCloudShell = CheckCloudShell()
	assert.False(t, isCloudShell)
}

func TestCheckHcloudToolkit(t *testing.T) {
	err := os.Setenv(specialEnvFlag, hcloudToolkitValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, CheckHcloudToolkit())

	err = os.Unsetenv(specialEnvFlag)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.False(t, CheckHcloudToolkit())
}

func TestIsMacOS(t *testing.T) {
	assert.False(t, IsMacOS())
}

func TestGetPrivacyStatementMessage(t *testing.T) {
	SetMessageByLang(LangCn)
	SetCliName()
	expected := "huaweicloud-cli即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.网关及服务会记录用户访问日志等信息.该数据的收集、存储及销毁等操作遵循《隐私政策声明》(地址：https://www.huaweicloud.com/declaration/sa_prp.html).\n同意并继续使用(y)/不同意并退出(N): "
	assert.Equal(t, expected, GetPrivacyStatementMessage())
}

func TestPrintCLILogo(t *testing.T) {
	PrintCLILogo(write)
	// 验证包含 "Huawei Cloud CLI" 的关键特征字符
	assert.Contains(t, write.String(), " _   _                          _  ____ _                 _  ____ _     ___ ")
	assert.Contains(t, write.String(), "| | | |_   _  __ ___      _____(_)/ ___| | ___  _   _  __| |/ ___| |   |_ _|")
	assert.Contains(t, write.String(), "| |_| | | | |/ _` \\ \\ /\\ / / _ \\ | |   | |/ _ \\| | | |/ _` | |   | |    | | ")
	assert.Contains(t, write.String(), "|  _  | |_| | (_| |\\ V  V /  __/ | |___| | (_) | |_| | (_| | |___| |___ | | ")
	assert.Contains(t, write.String(), "|_| |_|\\__,_|\\__,_| \\_/\\_/ \\___|_|\\____|_|\\___/ \\__,_|\\__,_|\\____|_____|___|")
	assert.Contains(t, write.String(), GetMessageWithOneParam(MSG_WELCOME_TIPS, CliFullName))
	write.Reset()
}

// TestGetUserAgentValue 验证 GetUserAgentValue 在普通环境和 CloudShell 环境下返回不同的 UserAgent
func TestGetUserAgentValue(t *testing.T) {
	// 普通环境:返回 "HCloud-CLI/<version>"
	err := os.Unsetenv(specialEnvFlag)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, fmt.Sprintf("HCloud-CLI/%s", CliVersion), GetUserAgentValue())

	// CloudShell 环境:返回 "HCloud-CloudShell-CLI/<version>"
	err = os.Setenv(specialEnvFlag, cloudShellValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, fmt.Sprintf("HCloud-CloudShell-CLI/%s", CliVersion), GetUserAgentValue())
	err = os.Unsetenv(specialEnvFlag)
	assert.Nil(t, err)
	if err != nil {
		return
	}
}
