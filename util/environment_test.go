// Copyright (c) Huawei Technologies Co., Ltd. 2023-2025. All rights reserved.
package util

import (
	"github.com/stretchr/testify/assert"
	"os"
	"testing"
)

func TestIsCnStation(t *testing.T) {
	Station = intlStation
	assert.False(t, IsCnStation())
	Station = cnStation
	assert.True(t, IsCnStation())
}

func TestIsCloudStation(t *testing.T) {
	Station = cloudStation
	flag := IsCloudStation()
	assert.True(t, flag)
	Station = cnStation
	flag = IsCloudStation()
	assert.False(t, flag)
}

func TestIsPCloudStation(t *testing.T) {
	Station = pCloudStation
	flag := IsPCloudStation()
	assert.True(t, flag)
	Station = cnStation
	flag = IsCloudStation()
	assert.False(t, flag)
}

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
	Station = g42Station
	SetMessageByLang(LangCn)
	SetCliName()
	expected := "G42Cloud CLI即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.网关及服务会记录用户访问日志等信息.该数据的收集、存储及销毁等操作遵循《隐私声明》(地址：).\n同意并继续使用(y)/不同意并退出(N): "
	assert.Equal(t, expected, GetPrivacyStatementMessage())

	Station = eCloudStation
	SetCliName()
	expected = "ECLI即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.网关及服务会记录用户访问日志等信息.该数据的收集、存储及销毁等操作遵循《移动云隐私权政策》(地址：).\n同意并继续使用(y)/不同意并退出(N): "
	assert.Equal(t, expected, GetPrivacyStatementMessage())

	Station = caeStation
	SetCliName()
	expected = "CaeCLI即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.网关及服务会记录用户访问日志等信息.该数据的收集、存储及销毁等操作遵循《隐私声明》(地址：).\n同意并继续使用(y)/不同意并退出(N): "
	assert.Equal(t, expected, GetPrivacyStatementMessage())

	Station = intlStation
	SetCliName()
	expected = "KooCLI即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.网关及服务会记录用户访问日志等信息.该数据的收集、存储及销毁等操作遵循《隐私政策声明》(地址：).\n同意并继续使用(y)/不同意并退出(N): "
	assert.Equal(t, expected, GetPrivacyStatementMessage())

	Station = feStation
	SetCliName()
	expected = "FE CLI即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.网关及服务会记录用户访问日志等信息.该数据的收集、存储及销毁等操作遵循《隐私政策和Cookie》(地址：).\n同意并继续使用(y)/不同意并退出(N): "
	assert.Equal(t, expected, GetPrivacyStatementMessage())

	Station = cloudStation
	SetCliName()
	expected = "Cloud CLI即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.网关及服务会记录用户访问日志等信息.该数据的收集、存储及销毁等操作遵循隐私声明(地址：).\n同意并继续使用(y)/不同意并退出(N): "
	assert.Equal(t, expected, GetPrivacyStatementMessage())

	Station = europeStation
	SetCliName()
	expected = "KooCLI即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.网关及服务会记录用户访问日志等信息.该数据的收集、存储及销毁等操作遵循隐私声明(地址：).\n同意并继续使用(y)/不同意并退出(N): "
	assert.Equal(t, expected, GetPrivacyStatementMessage())

	Station = pCloudStation
	SetCliName()
	assert.Equal(t, NullString, GetPrivacyStatementMessage())

	Station = "test"
	SetCliName()
	assert.Equal(t, expected, GetPrivacyStatementMessage())

	Station = cnStation
	SetCliName()
	expected = "KooCLI即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.网关及服务会记录用户访问日志等信息.该数据的收集、存储及销毁等操作遵循《隐私政策声明》(地址：).\n同意并继续使用(y)/不同意并退出(N): "
	assert.Equal(t, expected, GetPrivacyStatementMessage())
}

func TestPrintCLILogo(t *testing.T) {
	printCLILogo(write)
	assert.Contains(t, write.String(), "Welcome to KooCLI!")
	write.Reset()
}

func TestPrintG42Logo(t *testing.T) {
	printG42Logo(write)
	assert.Contains(t, write.String(), "Welcome to G42Cloud CLI!")
	write.Reset()
}

func TestPrintECloudLogo(t *testing.T) {
	printECloudLogo(write)
	assert.Contains(t, write.String(), "Welcome to ECLI!")
	write.Reset()
}

func TestPrintCaeLogo(t *testing.T) {
	printCaeLogo(write)
	assert.Contains(t, write.String(), "Welcome to CaeCLI!")
	write.Reset()
}

func TestPrintFeLogo(t *testing.T) {
	printFeLogo(write)
	assert.Contains(t, write.String(), "Welcome to FE CLI!")
	write.Reset()
}

func TestPrintCloudLogo(t *testing.T) {
	printCloudLogo(write)
	assert.Contains(t, write.String(), "Welcome to Cloud CLI!")
	write.Reset()
}

func TestPrintPCloudLogo(t *testing.T) {
	printPCloudLogo(write)
	assert.Contains(t, write.String(), "Welcome to CLI!")
	write.Reset()
}
