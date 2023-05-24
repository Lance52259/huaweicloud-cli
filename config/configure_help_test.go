// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"strconv"
	"testing"
	"time"
)

func TestGetCliModeList(t *testing.T) {
	util.Station = "g42"
	result := GetCliModeList()
	assert.Equal(t, ModeListNoPkiToken, result)

	util.Station = "cae"
	result = GetCliModeList()
	assert.Equal(t, ModeList, result)

	util.Station = "cn"
	result = GetCliModeList()
	assert.Equal(t, ModeListNoPkiToken, result)
}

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
	testParams := meta.InputParams{
		ProfileFieldWithCli: &meta.InputParam{Value: "custom.testCustom", HasParsed: true},
		ProfileField:        &meta.InputParam{Value: "testCustom", HasParsed: true},
	}
	paramKey, paramValue := GetReservedParamValueAndWarning(testParams, ProfileField)
	assert.Equal(t, ProfileFieldWithCli, paramKey)
	assert.Equal(t, "custom.testCustom", paramValue.Value)

	testParams = meta.InputParams{
		ProfileFieldWithCli: &meta.InputParam{Value: "custom.testCustom", HasParsed: true},
		Region:              &meta.InputParam{Value: "testCustom", HasParsed: true},
	}
	paramKey, paramValue = GetReservedParamValueAndWarning(testParams, Region)
	assert.Equal(t, Region, paramKey)
	assert.Equal(t, "testCustom", paramValue.Value)

	paramKey, paramValue = GetReservedParamValueAndWarning(testParams, SystemProjectId)
	assert.Empty(t, paramKey)
	assert.Empty(t, paramValue.Value)

	paramKey, paramValue = GetReservedParamValueAndWarning(testParams, ProfileField)
	assert.Equal(t, ProfileFieldWithCli, paramKey)
	assert.Equal(t, "custom.testCustom", paramValue.Value)
}

func TestGetReservedParamAndDeleteRedundant(t *testing.T) {
	testParams := meta.InputParams{
		ProfileFieldWithCli: &meta.InputParam{Value: "custom.testCustom", HasParsed: true},
		ProfileField:        &meta.InputParam{Value: "testCustom", HasParsed: true},
	}
	paramKey, paramValue := GetReservedParamAndDeleteRedundant(testParams, ProfileField)
	assert.Equal(t, ProfileFieldWithCli, paramKey)
	assert.Equal(t, "custom.testCustom", paramValue.Value)
	assert.Len(t, testParams, 1)
}

func TestConfigureInitHelp(t *testing.T) {
	configureInitHelp(write)
	expect := util.SpaceStr + util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP) + "\n\nUsage:\n  " + util.CliShortName + " configure init\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
}

var sameParams = util.ParamPrefix + SecurityTokenWithCli + `
    optional    string    ` + util.GetMessage(util.MSG_SECURITY_TOKEN_USAGE_TIP) + `
  ` + util.ParamPrefix + LangWithCli + `
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_LANG_USAGE_TIP, util.BracketSliceToString(util.LangList)) + `
  ` + util.ParamPrefix + SystemProjectIdWithCli + `
    optional    string    ` + util.GetMessage(util.MSG_PROJECTID_USAGE_TIP) + `
  ` + util.ParamPrefix + DomainIdWithCli + `
    optional    string    ` + util.GetMessage(util.MSG_DOMAINID_USAGE_TIP) + `
  ` + util.ParamPrefix + CustomFlagWithCli + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIP, util.BracketSliceToString(BoolValueList)) + `
  ` + util.ParamPrefix + ReadTimeoutWithCli + `
    optional    int       ` + util.GetMessageWithTwoParam(util.MSG_READ_TIMEOUT_USAGE_TIP, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultReadTimeout)) + `
  ` + util.ParamPrefix + ConnectTimeoutWithCli + `
    optional    int       ` + util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_USAGE_TIP, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultConnectTimeout)) + `
  ` + util.ParamPrefix + RetryCountWithCli + `
    optional    int       ` + util.GetMessageWithThreeParam(util.MSG_RETRY_COUNT_USAGE_TIP, strconv.Itoa(minRetryCount), strconv.Itoa(maxRetryCount), strconv.Itoa(minRetryCount)) + `
  ` + util.ParamPrefix + SkipSecureVerify + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIP, util.BracketSliceToString(BoolValueList))

func TestConfigureSetHelp(t *testing.T) {
	configureSetHelp(write)
	expect := `
Params:
  ` + util.ParamPrefix + ProfileFieldWithCli + `
    optional    string    ` + util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIP) + `
  ` + util.ParamPrefix + ModeWithCli + `
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_MODE_USAGE_TIP, util.BracketSliceToString(ModeListNoPkiToken)) + `
  ` + util.ParamPrefix + RegionWithCli + `
    optional    string    ` + util.GetMessage(util.MSG_REGION_USAGE_TIP) + `
  ` + util.ParamPrefix + AccessKeyWithCli + `
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_ACCESSKEY_USAGE_TIP, util.CliShortName) + `
  ` + util.ParamPrefix + SecretKeyWithCli + `
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_SECRETKEY_USAGE_TIP, util.CliShortName) + `
  ` + sameParams + `
  ` + util.ParamPrefix + Offline + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_OFFLINE_USAGE_TIP, util.BracketSliceToString(BoolValueList)) + `
  ` + util.ParamPrefix + AgreePrivacyStatement + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_AGREE_PRIVACY_STATEMENT_USAGE_TIP, util.BracketSliceToString(BoolValueList)) + `
  ` + util.ParamPrefix + Warning + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_WARNING_USAGE_TIP, util.BracketSliceToString(BoolValueList)) + `
`
	assert.Contains(t, write.String(), util.CliShortName+" configure set --cli-profile=profileName --param1=value1 ...")
	assert.Contains(t, write.String(), expect)
	write.Reset()
}

func TestConfigureSetHelpForALLParam(t *testing.T) {
	util.Station = "cae"
	configureSetHelp(write)
	expect := `
Params:
  ` + util.ParamPrefix + ProfileFieldWithCli + `
    optional    string    ` + util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIP) + `
  ` + util.ParamPrefix + ModeWithCli + `
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_MODE_USAGE_TIP, util.BracketSliceToString(ModeList)) + `
  ` + util.ParamPrefix + RegionWithCli + `
    optional    string    ` + util.GetMessage(util.MSG_REGION_USAGE_TIP) + `
  ` + util.ParamPrefix + AccessKeyWithCli + `
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_ACCESSKEY_USAGE_TIP, util.CliShortName) + `
  ` + util.ParamPrefix + SecretKeyWithCli + `
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_SECRETKEY_USAGE_TIP, util.CliShortName) + `
  ` + util.ParamPrefix + XAuthTokenWithCli + `
    optional    string    ` + util.GetMessage(util.MSG_X_AUTH_TOKEN_USAGE_TIP) + `
  ` + sameParams + `
  ` + util.ParamPrefix + AgDomainName + `
    optional    string    ` + util.GetMessage(util.MSG_AGENCY_DOMAIN_NAME_USAGE_TIP) + `
  ` + util.ParamPrefix + AgDomainId + `
    optional    string    ` + util.GetMessage(util.MSG_AGENCY_DOMAIN_ID_USAGE_TIP) + `
  ` + util.ParamPrefix + AgName + `
    optional    string    ` + util.GetMessage(util.MSG_AGENCY_NAME_USAGE_TIP) + `
  ` + util.ParamPrefix + SourceProfile + `
    optional    string    ` + util.GetMessage(util.MSG_SOURCE_PROFILE_USAGE_TIP) + `
  ` + util.ParamPrefix + Offline + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_OFFLINE_USAGE_TIP, util.BracketSliceToString(BoolValueList)) + `
  ` + util.ParamPrefix + AgreePrivacyStatement + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_AGREE_PRIVACY_STATEMENT_USAGE_TIP, util.BracketSliceToString(BoolValueList)) + `
  ` + util.ParamPrefix + Warning + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_WARNING_USAGE_TIP, util.BracketSliceToString(BoolValueList)) + `
`
	assert.Contains(t, write.String(), util.CliShortName+" configure set --cli-profile=profileName --param1=value1 ...")
	assert.Contains(t, write.String(), expect)
	fmt.Println("-----------------------")
	fmt.Println(write.String())
	fmt.Println("-----------------------")
	fmt.Println(expect)
	util.Station = "cn"
	write.Reset()
}

func TestConfigureListHelp(t *testing.T) {
	configureListHelp(write)
	expect := `
Params:
  --cli-custom
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIP, util.BracketSliceToString(BoolValueList)) + `
  --cli-output
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIP, util.BracketSliceToString(OutputFormatList)) + `
  --cli-query
    optional    string    ` + util.GetMessage(util.MSG_QUERY_USAGE_TIP) + `
  --cli-output-num
    optional    string    ` + util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIP) + `
`
	assert.Contains(t, write.String(), util.CliShortName+" configure list [--cli-output=table --cli-query=profiles]")
	assert.Contains(t, write.String(), expect)
	write.Reset()
}

func TestConfigureShowHelp(t *testing.T) {
	configureShowHelp(write)
	assert.Contains(t, write.String(), util.CliShortName+
		" configure show [--cli-profile=profileName --cli-output=table --cli-query=[name,mode,accessKeyId,secretAccessKey]]")
	assert.Contains(t, write.String(), "--cli-profile")
	assert.Contains(t, write.String(), "--cli-output")
	assert.Contains(t, write.String(), "--cli-query")
	assert.Contains(t, write.String(), "--cli-output-num")
	write.Reset()
}

func TestConfigureDeleteHelp(t *testing.T) {
	configureDeleteHelp(write)
	assert.Contains(t, write.String(), util.CliShortName+" configure delete --cli-profile=profileName")
	assert.Contains(t, write.String(), "--cli-profile\n    required    string    "+util.GetMessage(util.MSG_PROFILE_USAGE_TIP))
	write.Reset()
}

func TestConfigureTestHelp(t *testing.T) {
	configureTestHelp(write)
	expect := util.SpaceStr + util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIP) + "\n\nUsage:\n  " + util.CliShortName + " configure test\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
}

func TestConfigureClearHelp(t *testing.T) {
	configureClearHelp(write)
	expect := util.SpaceStr + util.GetMessage(util.MSG_CONFIG_CLEAR_USAGE_TIP) + "\n\nUsage:\n  " + util.CliShortName + " configure clear\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
}

func TestConfigureOperationHelp(t *testing.T) {
	ConfigureOperationHelp(InitOperation, write)
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP))
	assert.Contains(t, write.String(), util.CliShortName+" configure init")
	write.Reset()

	ConfigureOperationHelp(SetOperation, write)
	assert.Contains(t, write.String(), "--cli-retry-count\n    optional    int       "+util.GetMessageWithThreeParam(util.MSG_RETRY_COUNT_USAGE_TIP, strconv.Itoa(minRetryCount), strconv.Itoa(maxRetryCount), strconv.Itoa(minRetryCount)))
	assert.Contains(t, write.String(), "--cli-lang\n    optional    string    "+util.GetMessageWithOneParam(util.MSG_LANG_USAGE_TIP, util.BracketSliceToString(util.LangList)))
	write.Reset()

	ConfigureOperationHelp(ShowOperation, write)
	assert.Contains(t, write.String(), util.CliShortName+" configure show [--cli-profile=profileName --cli-output=table --cli-query=[name,mode,accessKeyId,secretAccessKey]]")
	assert.Contains(t, write.String(), "--cli-output\n    optional    string    "+util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIP, util.BracketSliceToString(OutputFormatList)))
	write.Reset()

	ConfigureOperationHelp(ListOperation, write)
	assert.Contains(t, write.String(), util.CliShortName+" configure list [--cli-output=table --cli-query=profiles]")
	assert.Contains(t, write.String(), "--cli-query\n    optional    string    "+util.GetMessage(util.MSG_QUERY_USAGE_TIP))
	write.Reset()

	ConfigureOperationHelp(DeleteOperation, write)
	assert.Contains(t, write.String(), util.CliShortName+" configure delete --cli-profile=profileName")
	assert.Contains(t, write.String(), "--cli-profile\n    required    string    "+util.GetMessage(util.MSG_PROFILE_USAGE_TIP))
	write.Reset()
}

func TestConfigureHelp(t *testing.T) {
	ConfigureHelp(write)
	assert.Contains(t, write.String(), "Description:\n  "+util.GetMessage(util.MSG_CONFIG_HELP_TIP))
	assert.Contains(t, write.String(), "Usage:\n  "+util.CliShortName+" configure <operation> --param1=value1 ...")
	if !util.IsWindows() {
		assert.Contains(t, write.String(), "Available Operations:\n  init\n  set\n  list\n  show\n  delete\n  test\n")
	}
	write.Reset()
}

func TestShowCliInfo(t *testing.T) {
	year := strconv.Itoa(time.Now().Year())
	util.Station = "g42"
	util.SetCliName()
	ShowCliInfo(write)
	expect := "\nG42Cloud CLI Version 0.1 Copyright(C) 2022-" + year + " www.g42cloud.com\n\n"
	assert.Equal(t, expect, write.String())
	write.Reset()

	util.Station = "ecloud"
	util.SetCliName()
	ShowCliInfo(write)
	expect = "\nECLI Version 0.1 Copyright(C) 2022-" + year + " ecloud.10086.cn\n\n"
	assert.Equal(t, expect, write.String())
	write.Reset()

	util.Station = "cae"
	util.SetCliName()
	ShowCliInfo(write)
	expect = "\nCaeCLI Version 0.1 Copyright(C) 2022-" + year + " www.tmone.com.my\n\n"
	assert.Equal(t, expect, write.String())
	write.Reset()

	util.Station = "cn"
	util.SetCliName()
	ShowCliInfo(write)
	expect = "\nKooCLI Version 0.1 Copyright(C) 2020-" + year + " www.huaweicloud.com\n\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
}
