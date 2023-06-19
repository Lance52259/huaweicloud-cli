// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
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
	result := CheckHcloudToolkit()
	assert.True(t, result)

	err = os.Unsetenv(specialEnvFlag)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	result = CheckHcloudToolkit()
	assert.False(t, result)
}

func TestIsMacOS(t *testing.T) {
	assert.False(t, IsMacOS())
}

func TestGetPrivacyStatementMessage(t *testing.T) {
	Station = g42Station
	SetMessageByLang(LangCn)
	SetCliName()
	result := GetPrivacyStatementMessage()
	expected := "G42Cloud CLI即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.网关及服务会记录用户访问日志等信息.该数据的收集、存储及销毁等操作遵循《隐私声明》(地址：).\n同意并继续使用(y)/不同意并退出(N): "
	assert.Equal(t, expected, result)

	Station = eCloudStation
	SetCliName()
	expected = "ECLI即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.网关及服务会记录用户访问日志等信息.该数据的收集、存储及销毁等操作遵循《移动云隐私权政策》(地址：).\n同意并继续使用(y)/不同意并退出(N): "
	result = GetPrivacyStatementMessage()
	assert.Equal(t, expected, result)

	Station = caeStation
	SetCliName()
	result = GetPrivacyStatementMessage()
	expected = "CaeCLI即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.网关及服务会记录用户访问日志等信息.该数据的收集、存储及销毁等操作遵循《隐私声明》(地址：).\n同意并继续使用(y)/不同意并退出(N): "
	assert.Equal(t, expected, result)

	Station = intlStation
	SetCliName()
	result = GetPrivacyStatementMessage()
	expected = "KooCLI即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.网关及服务会记录用户访问日志等信息.该数据的收集、存储及销毁等操作遵循《华为云隐私政策声明》(地址：).\n同意并继续使用(y)/不同意并退出(N): "
	assert.Equal(t, expected, result)

	Station = feStation
	SetCliName()
	result = GetPrivacyStatementMessage()
	expected = "FE CLI即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.网关及服务会记录用户访问日志等信息.该数据的收集、存储及销毁等操作遵循隐私声明(地址：).\n同意并继续使用(y)/不同意并退出(N): "
	assert.Equal(t, expected, result)

	Station = feStation
	SetCliName()
	result = GetPrivacyStatementMessage()
	expected = "FE CLI即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.网关及服务会记录用户访问日志等信息.该数据的收集、存储及销毁等操作遵循隐私声明(地址：).\n同意并继续使用(y)/不同意并退出(N): "
	assert.Equal(t, expected, result)

	Station = cloudStation
	SetCliName()
	result = GetPrivacyStatementMessage()
	expected = "Cloud CLI即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.网关及服务会记录用户访问日志等信息.该数据的收集、存储及销毁等操作遵循隐私声明(地址：).\n同意并继续使用(y)/不同意并退出(N): "
	assert.Equal(t, expected, result)

	Station = europeStation
	SetCliName()
	result = GetPrivacyStatementMessage()
	expected = "KooCLI即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.网关及服务会记录用户访问日志等信息.该数据的收集、存储及销毁等操作遵循隐私声明(地址：).\n同意并继续使用(y)/不同意并退出(N): "
	assert.Equal(t, expected, result)

	Station = "test"
	SetCliName()
	result = GetPrivacyStatementMessage()
	assert.Equal(t, expected, result)

	Station = cnStation
	SetCliName()
	expected = "KooCLI即将通过https协议连接互联网,以便调用相关云服务,实现云资源管理功能.华为云网关及服务会记录用户访问日志等信息.同时在您通过本工具调用接口时API Explorer服务会记录您的访问时间,仅用于统计用户访问量.以上数据的收集、存储及销毁等操作遵循《华为云隐私政策声明》(地址：).\n同意并继续使用(y)/不同意并退出(N): "
	result = GetPrivacyStatementMessage()
	assert.Equal(t, expected, result)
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
