// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package config

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"testing"
)

func TestIsKeyEmpty(t *testing.T) {
	paramMap := make(map[string]string)
	paramMap[ProfileField] = "test"
	paramMap[Mode] = "AKSK"
	result := IsKeyEmpty(paramMap, Mode)
	assert.False(t, result)
	result = IsKeyEmpty(paramMap, OutputRows)
	assert.True(t, result)

}

func TestGetReservedParamValueAndWarning(t *testing.T) {
	testParams := meta.UserParams{
		ProfileFieldWithCli: &meta.UserParamValue{Value: "custom.testCustom", HasParsed: true},
		ProfileField:        &meta.UserParamValue{Value: "testCustom", HasParsed: true},
	}
	paramKey, paramValue := GetReservedParamValueAndWarning(testParams, ProfileField, false)
	assert.Equal(t, ProfileFieldWithCli, paramKey)
	assert.Equal(t, "custom.testCustom", paramValue.Value)

	testParams = meta.UserParams{
		ProfileFieldWithCli: &meta.UserParamValue{Value: "custom.testCustom", HasParsed: true},
		Region:              &meta.UserParamValue{Value: "testCustom", HasParsed: true},
	}
	paramKey, paramValue = GetReservedParamValueAndWarning(testParams, Region, false)
	assert.Equal(t, Region, paramKey)
	assert.Equal(t, "testCustom", paramValue.Value)

	paramKey, paramValue = GetReservedParamValueAndWarning(testParams, SystemProjectId, false)
	assert.Equal(t, util.NullString, paramKey)
	assert.Equal(t, util.NullString, paramValue.Value)

	paramKey, paramValue = GetReservedParamValueAndWarning(testParams, ProfileField, false)
	assert.Equal(t, ProfileFieldWithCli, paramKey)
	assert.Equal(t, "custom.testCustom", paramValue.Value)
}

func TestGetReservedParamAndDeleteRedundant(t *testing.T) {
	testParams := meta.UserParams{
		ProfileFieldWithCli: &meta.UserParamValue{Value: "custom.testCustom", HasParsed: true},
		ProfileField:        &meta.UserParamValue{Value: "testCustom", HasParsed: true},
	}
	paramKey, paramValue := GetReservedParamAndDeleteRedundant(testParams, ProfileField)
	assert.Equal(t, ProfileFieldWithCli, paramKey)
	assert.Equal(t, "custom.testCustom", paramValue.Value)
	assert.Len(t, testParams, 1)
}

func TestConfigureInitHelp(t *testing.T) {
	write.Reset()
	configureInitHelp(write)
	expect := "  初始化并添加配置项'default'\n\nUsage:\n  " + util.CliShortName + " configure init\n"
	assert.Equal(t, expect, write.String())
}

func TestConfigureSetHelp(t *testing.T) {
	write.Reset()
	configureSetHelp(write)
	expect := `
Params:
  ` + util.ParamPrefix + ProfileFieldWithCli + `
    optional    string    指定配置项,缺省时使用默认配置项
  ` + util.ParamPrefix + ModeWithCli + `
    optional    string    认证模式[AKSK|token|agency|ecsAgency]
  ` + util.ParamPrefix + RegionWithCli + `
    optional    string    区域
  ` + util.ParamPrefix + AccessKeyWithCli + `
    optional    string    AK/SK模式时需要的参数Access Key Id,可使用` + "`" + util.CliShortName + " configure set`" + `命令配置在文件中
  ` + util.ParamPrefix + SecretKeyWithCli + `
    optional    string    AK/SK模式时需要的参数Secret Access Key,可使用` + "`" + util.CliShortName + " configure set`" + `命令配置在文件中
  ` + util.ParamPrefix + XAuthTokenWithCli + `
    optional    string    系统颁发给IAM用户的访问令牌,承载用户的身份、权限等信息
  ` + util.ParamPrefix + SecurityTokenWithCli + `
    optional    string    用户获取的临时token,必须和临时AK/SK同时使用
  ` + util.ParamPrefix + LangWithCli + `
    optional    string    语言[cn|en]
  ` + util.ParamPrefix + SystemProjectIdWithCli + `
    optional    string    项目ID
  ` + util.ParamPrefix + DomainIdWithCli + `
    optional    string    账号ID
  ` + util.ParamPrefix + CustomFlagWithCli + `
    optional    bool      是否操作custom参数
  ` + util.ParamPrefix + ReadTimeoutWithCli + `
    optional    int       I/O超时时间(秒),min=1,默认值10
  ` + util.ParamPrefix + ConnectTimeoutWithCli + `
    optional    int       请求连接超时时间(秒),min=1,默认值5
  ` + util.ParamPrefix + RetryCountWithCli + `
    optional    int       请求连接重试次数,min=0,max=5,默认值0
  ` + util.ParamPrefix + SkipSecureVerify + `
    optional    bool      ` + util.GetMessage(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIP) + `
`
	assert.Contains(t, write.String(), util.CliShortName+" configure set --cli-profile=profileName --param1=value1 ...")
	assert.Contains(t, write.String(), expect)
}

func TestConfigureListHelp(t *testing.T) {
	write.Reset()
	configureListHelp(write)
	expect := `
Params:
  --cli-custom
    optional    bool      是否操作custom参数
  --cli-output
    optional    string    响应数据的输出格式[json|table|tsv]
  --cli-query
    optional    string    筛选响应数据的JMESPath路径
  --cli-output-num
    optional    string    table输出时,是否打印行号
`
	assert.Contains(t, write.String(), util.CliShortName+" configure list [--cli-output=table --cli-query=profiles]")
	assert.Contains(t, write.String(), expect)
}

func TestConfigureShowHelp(t *testing.T) {
	write.Reset()
	configureShowHelp(write)
	assert.Contains(t, write.String(), util.CliShortName+" configure show [--cli-profile=profileName --cli-output=table --cli-query=[name,mode,accessKeyId,secretAccessKey]]")
	assert.Contains(t, write.String(), "--cli-profile")
	assert.Contains(t, write.String(), "--cli-output")
	assert.Contains(t, write.String(), "--cli-query")
	assert.Contains(t, write.String(), "--cli-output-num")
}

func TestConfigureDeleteHelp(t *testing.T) {
	write.Reset()
	configureDeleteHelp(write)
	assert.Contains(t, write.String(), util.CliShortName+" configure delete --cli-profile=profileName")
	assert.Contains(t, write.String(), "--cli-profile\n    required    string    配置项名称")
}

func TestConfigureTestHelp(t *testing.T) {
	write.Reset()
	configureTestHelp(write)
	expect := "  检查配置文件格式\n\nUsage:\n  " + util.CliShortName + " configure test\n"
	assert.Equal(t, expect, write.String())
}

func TestConfigureClearHelp(t *testing.T) {
	write.Reset()
	configureClearHelp(write)
	expect := "  删除所有配置项\n\nUsage:\n  " + util.CliShortName + " configure clear\n"
	assert.Equal(t, expect, write.String())
}

func TestConfigureOperationHelp(t *testing.T) {
	write.Reset()
	ConfigureOperationHelp(InitOperation, write)
	assert.Contains(t, write.String(), "初始化并添加配置项'default'")
	assert.Contains(t, write.String(), util.CliShortName+" configure init")

	write.Reset()
	ConfigureOperationHelp(SetOperation, write)
	assert.Contains(t, write.String(), "--cli-retry-count\n    optional    int       请求连接重试次数")
	assert.Contains(t, write.String(), "--cli-lang\n    optional    string    语言[cn|en]")

	write.Reset()
	ConfigureOperationHelp(ShowOperation, write)
	assert.Contains(t, write.String(), util.CliShortName+" configure show [--cli-profile=profileName --cli-output=table --cli-query=[name,mode,accessKeyId,secretAccessKey]]")
	assert.Contains(t, write.String(), "--cli-output\n    optional    string    响应数据的输出格式[json|table|tsv]")

	write.Reset()
	ConfigureOperationHelp(ListOperation, write)
	assert.Contains(t, write.String(), util.CliShortName+" configure list [--cli-output=table --cli-query=profiles]")
	assert.Contains(t, write.String(), "--cli-query\n    optional    string    筛选响应数据的JMESPath路径")

	write.Reset()
	ConfigureOperationHelp(DeleteOperation, write)
	assert.Contains(t, write.String(), util.CliShortName+" configure delete --cli-profile=profileName")
	assert.Contains(t, write.String(), "--cli-profile\n    required    string    配置项名称")
}

func TestConfigureHelp(t *testing.T) {
	write.Reset()
	ConfigureHelp(write)
	assert.Contains(t, write.String(), "Description:\n  配置管理,进行配置项添加、删除和修改等操作")
	assert.Contains(t, write.String(), "Usage:\n  "+util.CliShortName+" configure <operation> --param1=value1 ...")
	if !util.IsWindows() {
		assert.Contains(t, write.String(), "Available Operations:\n  init\n  set\n  list\n  show\n  delete\n  test\n")
	}
}

func TestShowCliInfo(t *testing.T) {
	write.Reset()
	ShowCliInfo(write)
	expect := "\nKooCLI(Koo Command Line Interface) Version " + util.CliVersion + util.OneSpaceStr + util.KooCLICopyright + "\n\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
	util.Environment = "g42"
	util.SetCliName()
	ShowCliInfo(write)
	expect = "\nG42Cloud CLI Version " + util.CliVersion + util.OneSpaceStr + util.G42CLICopyright + "\n\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
	util.Environment = "ecloud"
	util.SetCliName()
	ShowCliInfo(write)
	expect = "\nECLI Version " + util.CliVersion + util.OneSpaceStr + util.ECloudCLICopyright + "\n\n"
	assert.Equal(t, expect, write.String())
	util.Environment = "beta"
	util.SetCliName()
}
