// Copyright (c) Huawei Technologies Co., Ltd. 2021-2026. All rights reserved.
package config

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"strconv"
	"testing"
	"time"
)

func TestGetShowModeList_Cn(t *testing.T) {
	modeList := GetShowModeList()
	assert.Len(t, modeList, 4)
	assert.Contains(t, modeList, "AssumeRole")
	assert.Contains(t, modeList, "SSO")
	assert.Contains(t, modeList, "AKSK")
	assert.Contains(t, modeList, "ecsAgency")
}

func TestGetShowModeList_G42(t *testing.T) {
	util.Station = "g42"
	modeList := GetShowModeList()
	assert.Len(t, modeList, 3)
	assert.Contains(t, modeList, "SSO")
	assert.Contains(t, modeList, "AKSK")
	assert.Contains(t, modeList, "ecsAgency")
	util.Station = "cn"
}

func TestGetShowModeList_Tm(t *testing.T) {
	util.Station = "tm"
	modeList := GetShowModeList()
	assert.Len(t, modeList, 4)
	assert.Contains(t, modeList, "agency")
	assert.Contains(t, modeList, "AKSK")
	assert.Contains(t, modeList, "ecsAgency")
	assert.Contains(t, modeList, "token")
	util.Station = "cn"
}

func TestGetCheckModeList_Cn(t *testing.T) {
	modeList := GetCheckModeList()
	assert.Len(t, modeList, 6)
	assert.Contains(t, modeList, "AssumeRole")
	assert.Contains(t, modeList, "SSO")
	assert.Contains(t, modeList, "AKSK")
	assert.Contains(t, modeList, "ecsAgency")
	assert.Contains(t, modeList, "token")
	assert.Contains(t, modeList, "agency")
}

func TestGetCheckModeList_G42(t *testing.T) {
	util.Station = "g42"
	modeList := GetCheckModeList()
	assert.Len(t, modeList, 5)
	assert.Contains(t, modeList, "SSO")
	assert.Contains(t, modeList, "AKSK")
	assert.Contains(t, modeList, "ecsAgency")
	assert.Contains(t, modeList, "token")
	assert.Contains(t, modeList, "agency")
	util.Station = "cn"
}

func TestGetCheckModeList_Tm(t *testing.T) {
	util.Station = "tm"
	modeList := GetCheckModeList()
	assert.Len(t, modeList, 4)
	assert.Contains(t, modeList, "agency")
	assert.Contains(t, modeList, "AKSK")
	assert.Contains(t, modeList, "ecsAgency")
	assert.Contains(t, modeList, "token")
	util.Station = "cn"
}

func TestIsKeyEmpty(t *testing.T) {
	paramMap := make(map[string]string)
	paramMap[ProfileOldParam] = "test"
	paramMap[ModeOldParam] = string(common.AkSk)
	result := IsKeyEmpty(paramMap, ModeOldParam)
	assert.False(t, result)
	result = IsKeyEmpty(paramMap, OutputRowsOldParam)
	assert.True(t, result)
}

func TestGetReservedParamValueAndWarning(t *testing.T) {
	testParams := common.InputParams{
		ProfileParam:    &common.InputParam{Value: "custom.testCustom", HasParsed: true},
		ProfileOldParam: &common.InputParam{Value: "testCustom", HasParsed: true},
	}
	paramKey, paramValue := GetReservedParamValueAndWarning(testParams, ProfileOldParam)
	assert.Equal(t, ProfileParam, paramKey)
	assert.Equal(t, "custom.testCustom", paramValue.Value)

	testParams = common.InputParams{
		ProfileParam:   &common.InputParam{Value: "custom.testCustom", HasParsed: true},
		RegionOldParam: &common.InputParam{Value: "testCustom", HasParsed: true},
	}
	paramKey, paramValue = GetReservedParamValueAndWarning(testParams, RegionOldParam)
	assert.Equal(t, RegionOldParam, paramKey)
	assert.Equal(t, "testCustom", paramValue.Value)

	paramKey, paramValue = GetReservedParamValueAndWarning(testParams, ProjectIdOldParam)
	assert.Equal(t, util.NullString, paramKey)
	assert.Equal(t, util.NullString, paramValue.Value)

	paramKey, paramValue = GetReservedParamValueAndWarning(testParams, ProfileOldParam)
	assert.Equal(t, ProfileParam, paramKey)
	assert.Equal(t, "custom.testCustom", paramValue.Value)
}

func TestGetReservedParamAndDeleteRedundant(t *testing.T) {
	testParams := common.InputParams{
		ProfileParam:    &common.InputParam{Value: "custom.testCustom", HasParsed: true},
		ProfileOldParam: &common.InputParam{Value: "testCustom", HasParsed: true},
	}
	paramKey, paramValue := GetReservedParamAndDeleteRedundant(testParams, ProfileOldParam)
	assert.Equal(t, ProfileParam, paramKey)
	assert.Equal(t, "custom.testCustom", paramValue.Value)
	assert.Len(t, testParams, 1)
}

func TestFormatPrintOperationHelp(t *testing.T) {
	FormatPrintOperationHelp(write, util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIPS), "test", []string{})
	expect := "\nKooCLI Version 0.1 Copyright(C) 2020-2026 testEndpoint\n\n" + Description + util.Colon + util.NewlineSeparator + util.SpaceStr +
		util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIPS) + "\n\nUsage:\n  test\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
}

func TestConfigureInitHelp(t *testing.T) {
	configureInitHelp(write)
	expect := "\nKooCLI Version 0.1 Copyright(C) 2020-2026 testEndpoint\n\n" + Description + util.Colon + util.NewlineSeparator + util.SpaceStr +
		util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIPS) + "\n\nUsage:\n  " + util.CliShortName + " configure init\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
}

var setCmdPartialParams = util.ParamPrefix + SecurityTokenParam + `
    optional    string    ` + util.GetMessage(util.MSG_SECURITY_TOKEN_USAGE_TIPS) + `
  ` + util.ParamPrefix + LangParam + `
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_LANG_USAGE_TIPS, util.BracketJoined(GetLangList())) + `
  ` + util.ParamPrefix + ProjectIdParam + `
    optional    string    ` + util.GetMessage(util.MSG_PROJECTID_USAGE_TIPS) + `
  ` + util.ParamPrefix + DomainIdParam + `
    optional    string    ` + util.GetMessage(util.MSG_DOMAINID_USAGE_TIPS) + `
  ` + util.ParamPrefix + CustomParam + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIPS, util.BracketJoined(BoolValueList)) + `
  ` + util.ParamPrefix + ReadTimeoutParam + `
    optional    int       ` + util.GetMessageWithTwoParam(util.MSG_READ_TIMEOUT_USAGE_TIPS, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultReadTimeout)) + `
  ` + util.ParamPrefix + ConnectTimeoutParam + `
    optional    int       ` + util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_USAGE_TIPS, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultConnectTimeout)) + `
  ` + util.ParamPrefix + RetryCountParam + `
    optional    int       ` + util.GetMessageWithThreeParam(util.MSG_RETRY_COUNT_USAGE_TIPS, strconv.Itoa(minRetryCount), strconv.Itoa(maxRetryCount), strconv.Itoa(minRetryCount)) + `
  ` + util.ParamPrefix + SkipSecureVerify + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIPS, util.BracketJoined(BoolValueList))

var akSkParams = `
  ` + util.ParamPrefix + RegionParam + `
    optional    string    ` + util.GetMessage(util.MSG_REGION_USAGE_TIPS) + `
  ` + util.ParamPrefix + AccessKeyParam + `
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_ACCESSKEY_USAGE_TIPS, util.CliShortName) + `
  ` + util.ParamPrefix + SecretKeyParam + `
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_SECRETKEY_USAGE_TIPS, util.CliShortName) + `
  `

func TestConfigureSetHelp(t *testing.T) {
	configureSetHelp(write)
	setHelpMessage := `
Params:
  ` + util.ParamPrefix + ProfileParam + `
    optional    string    ` + util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIPS) + `
  ` + util.ParamPrefix + ModeParam + `
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_MODE_USAGE_TIPS, util.BracketJoined(GetShowModeList())) + akSkParams + setCmdPartialParams + `
  ` + util.ParamPrefix + AgDomainName + `
    optional    string    ` + util.GetMessage(util.MSG_AGENCY_DOMAIN_NAME_USAGE_TIPS) + `
  ` + util.ParamPrefix + AgDomainId + `
    optional    string    ` + util.GetMessage(util.MSG_AGENCY_DOMAIN_ID_USAGE_TIPS) + `
  ` + util.ParamPrefix + AgName + `
    optional    string    ` + util.GetMessage(util.MSG_AGENCY_NAME_USAGE_TIPS) + `
  ` + util.ParamPrefix + SourceProfile + `
    optional    string    ` + util.GetMessage(util.MSG_SOURCE_PROFILE_USAGE_TIPS) + `
  ` + util.ParamPrefix + OfflineParam + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_OFFLINE_USAGE_TIPS, util.BracketJoined(BoolValueList)) + `
  ` + util.ParamPrefix + WarningParam + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_WARNING_USAGE_TIPS, util.BracketJoined(BoolValueList)) + `
  ` + util.ParamPrefix + AuthEncrypt + `
    optional    bool      ` + util.GetMessageWithTwoParam(util.MSG_AUTH_ENCRYPT_USAGE_TIPS, util.BracketJoined(BoolValueList), util.TrueStr) + `
  ` + util.ParamPrefix + AgreePrivacyStatement + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_AGREE_PRIVACY_STATEMENT_USAGE_TIPS, util.BracketJoined(BoolValueList)) + `
`
	assert.Contains(t, write.String(), util.CliShortName+" configure set --cli-profile=profileName --param1=value1 ...")
	assert.Contains(t, write.String(), setHelpMessage)
	write.Reset()
}

func TestConfigureSetHelp_CaeStation(t *testing.T) {
	util.Station = "cae"
	expect := `
Params:
  ` + util.ParamPrefix + ProfileParam + `
    optional    string    ` + util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIPS) + `
  ` + util.ParamPrefix + ModeParam + `
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_MODE_USAGE_TIPS,
		util.BracketJoined(GetShowModeList())) + akSkParams + util.ParamPrefix + XAuthTokenParam + `
    optional    string    ` + util.GetMessage(util.MSG_X_AUTH_TOKEN_USAGE_TIPS) + `
  ` + setCmdPartialParams + `
  ` + util.ParamPrefix + AgDomainName + `
    optional    string    ` + util.GetMessage(util.MSG_AGENCY_DOMAIN_NAME_USAGE_TIPS) + `
  ` + util.ParamPrefix + AgDomainId + `
    optional    string    ` + util.GetMessage(util.MSG_AGENCY_DOMAIN_ID_USAGE_TIPS) + `
  ` + util.ParamPrefix + AgName + `
    optional    string    ` + util.GetMessage(util.MSG_AGENCY_NAME_USAGE_TIPS) + `
  ` + util.ParamPrefix + SourceProfile + `
    optional    string    ` + util.GetMessage(util.MSG_SOURCE_PROFILE_USAGE_TIPS) + `
  ` + util.ParamPrefix + OfflineParam + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_OFFLINE_USAGE_TIPS, util.BracketJoined(BoolValueList)) + `
  ` + util.ParamPrefix + WarningParam + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_WARNING_USAGE_TIPS, util.BracketJoined(BoolValueList)) + `
  ` + util.ParamPrefix + AuthEncrypt + `
    optional    bool      ` + util.GetMessageWithTwoParam(util.MSG_AUTH_ENCRYPT_USAGE_TIPS, util.BracketJoined(BoolValueList), util.TrueStr) + `
  ` + util.ParamPrefix + AgreePrivacyStatement + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_AGREE_PRIVACY_STATEMENT_USAGE_TIPS, util.BracketJoined(BoolValueList)) + `
`
	configureSetHelp(write)
	assert.Contains(t, write.String(), util.CliShortName+" configure set --cli-profile=profileName --param1=value1 ...")
	assert.Contains(t, write.String(), expect)
	util.Station = "cn"
	write.Reset()
}

func TestConfigureSetHelp_PCloudStation(t *testing.T) {
	util.Station = "pcloud"
	expect := util.ParamPrefix + AgreePrivacyStatement + `
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_AGREE_PRIVACY_STATEMENT_USAGE_TIPS, util.BracketJoined(BoolValueList)) + `
`
	configureSetHelp(write)
	assert.NotContains(t, write.String(), expect)
	util.Station = "cn"
	write.Reset()
}

func TestAddPrivacyParamByStation(t *testing.T) {
	util.Station = "pcloud"
	var configParam []string
	pcloudConfigParam := addPrivacyParamByStation(configParam)
	assert.NotContains(t, pcloudConfigParam, AgreePrivacyStatement)
	util.Station = "cn"
	hcloudConfigParam := addPrivacyParamByStation(configParam)
	assert.Contains(t, hcloudConfigParam, AgreePrivacyStatement)
}

func TestAddDeaParamByStation(t *testing.T) {
	util.Station = "pcloud"
	var configParam []string
	pcloudConfigParam := AddDeaParamByStation(configParam)
	assert.NotContains(t, pcloudConfigParam, LocalDea)
	util.Station = "cn"
	hcloudConfigParam := AddDeaParamByStation(configParam)
	assert.Contains(t, hcloudConfigParam, LocalDea)
}

func TestAddSsoParamByStation(t *testing.T) {
	util.Station = "pcloud"
	var configParam []string
	pcloudConfigParam := AddSsoParamByStation(configParam)
	assert.NotContains(t, pcloudConfigParam, SsoStartUrl)
	util.Station = "cn"
	hcloudConfigParam := AddSsoParamByStation(configParam)
	assert.Contains(t, hcloudConfigParam, SsoStartUrl)
}

func TestConfigureListHelp(t *testing.T) {
	configureListHelp(write)
	expect := `
Params:
  --cli-custom
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIPS, util.BracketJoined(BoolValueList)) + `
  --cli-output
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIPS, util.BracketJoined(GetOutputFormatList())) + `
  --cli-query
    optional    string    ` + util.GetMessage(util.MSG_QUERY_USAGE_TIPS) + `
  --cli-output-num
    optional    string    ` + util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIPS) + `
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
	assert.Contains(t, write.String(), "--cli-profile\n    required    string    "+util.GetMessage(util.MSG_PROFILE_USAGE_TIPS))
	write.Reset()
}

func TestConfigureTestHelp(t *testing.T) {
	configureTestHelp(write)
	expect := "\nKooCLI Version 0.1 Copyright(C) 2020-2026 testEndpoint\n\n" + Description + util.Colon + util.NewlineSeparator + util.SpaceStr +
		util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIPS) + "\n\nUsage:\n  " + util.CliShortName + " configure test\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
}

func TestConfigureClearHelp(t *testing.T) {
	configureClearHelp(write)
	expect := "\nKooCLI Version 0.1 Copyright(C) 2020-2026 testEndpoint\n\n" + Description + util.Colon + util.NewlineSeparator + util.SpaceStr +
		util.GetMessage(util.MSG_CONFIG_CLEAR_USAGE_TIPS) + "\n\nUsage:\n  " + util.CliShortName + " configure clear\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
}

func TestConfigureSsoHelp(t *testing.T) {
	configureSsoHelp(write)
	expect := "\nKooCLI Version 0.1 Copyright(C) 2020-2026 testEndpoint\n\n" + Description + util.Colon + util.NewlineSeparator + util.SpaceStr +
		util.GetMessage(util.MSG_CONFIG_SSO_USAGE_TIPS) + "\n\nUsage:\n  " + util.CliShortName + " configure sso\n"
	expectParam := `
Params:
  --cli-operate
    optional    string    ` + util.GetMessageWithTwoParam(util.MSG_OPERATE_USAGE_TIPS, util.BracketJoined(OperateValueList), Login) + `
  --cli-skip-secure-verify
    optional    bool      ` + util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIPS, util.BracketJoined(BoolValueList)) + `
  --cli-profile
    optional    string    ` + util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIPS) + `
  ` + util.ParamPrefix + ReadTimeoutParam + `
    optional    int       ` + util.GetMessageWithTwoParam(util.MSG_READ_TIMEOUT_USAGE_TIPS, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultReadTimeout)) + `
  ` + util.ParamPrefix + ConnectTimeoutParam + `
    optional    int       ` + util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_USAGE_TIPS, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultConnectTimeout)) + `
`
	assert.Equal(t, expect+expectParam, write.String())
	write.Reset()
}

func TestConfigureOperationHelp(t *testing.T) {
	ConfigureOperationHelp(InitOperation, write)
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIPS))
	assert.Contains(t, write.String(), util.CliShortName+" configure init")
	write.Reset()

	ConfigureOperationHelp(SetOperation, write)
	assert.Contains(t, write.String(), "--cli-retry-count\n    optional    int       "+util.GetMessageWithThreeParam(util.MSG_RETRY_COUNT_USAGE_TIPS,
		strconv.Itoa(minRetryCount), strconv.Itoa(maxRetryCount), strconv.Itoa(minRetryCount)))
	assert.Contains(t, write.String(), "--cli-lang\n    optional    string    "+
		util.GetMessageWithOneParam(util.MSG_LANG_USAGE_TIPS, util.BracketJoined(GetLangList())))
	write.Reset()

	ConfigureOperationHelp(ShowOperation, write)
	assert.Contains(t, write.String(), util.CliShortName+" configure show [--cli-profile=profileName --cli-output=table "+
		"--cli-query=[name,mode,accessKeyId,secretAccessKey]]")
	assert.Contains(t, write.String(), "--cli-output\n    optional    string    "+
		util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIPS, util.BracketJoined(GetOutputFormatList())))
	write.Reset()

	ConfigureOperationHelp(ListOperation, write)
	assert.Contains(t, write.String(), util.CliShortName+" configure list [--cli-output=table --cli-query=profiles]")
	assert.Contains(t, write.String(), "--cli-query\n    optional    string    "+util.GetMessage(util.MSG_QUERY_USAGE_TIPS))
	write.Reset()

	ConfigureOperationHelp(DeleteOperation, write)
	assert.Contains(t, write.String(), util.CliShortName+" configure delete --cli-profile=profileName")
	assert.Contains(t, write.String(), "--cli-profile\n    required    string    "+util.GetMessage(util.MSG_PROFILE_USAGE_TIPS))
	write.Reset()
}

func TestConfigureHelp(t *testing.T) {
	ConfigureHelp(write)
	assert.Contains(t, write.String(), "Description:\n  "+util.GetMessage(util.MSG_CONFIG_HELP_TIPS))
	assert.Contains(t, write.String(), "Usage:\n  "+util.CliShortName+" configure <operation> --param1=value1 ...")
	if !util.IsWindows() {
		assert.Contains(t, write.String(), "Available Operations:\n  init\n  set\n  list\n  show\n  delete\n  test\n")
	}
	write.Reset()
}

func TestShowCliInfo_G42(t *testing.T) {
	util.Station = "g42"
	util.SetCliName()
	ShowCliInfo(write)
	expect := "\nG42Cloud CLI Version 0.1 Copyright(C) 2022-" + strconv.Itoa(time.Now().Year()) + " testEndpoint\n\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
	util.Station = "cn"
}

func TestShowCliInfo_Ecloud(t *testing.T) {
	util.Station = "ecloud"
	util.SetCliName()
	ShowCliInfo(write)
	expect := "\nECLI Version 0.1 Copyright(C) 2022-" + strconv.Itoa(time.Now().Year()) + " testEndpoint\n\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
	util.Station = "cn"
}

func TestShowCliInfo_Cae(t *testing.T) {
	util.Station = "cae"
	util.SetCliName()
	ShowCliInfo(write)
	expect := "\nCaeCLI Version 0.1 Copyright(C) 2022-" + strconv.Itoa(time.Now().Year()) + " testEndpoint\n\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
	util.Station = "cn"
}

func TestShowCliInfo_Cn(t *testing.T) {
	util.SetCliName()
	ShowCliInfo(write)
	expect := "\nKooCLI Version 0.1 Copyright(C) 2020-" + strconv.Itoa(time.Now().Year()) + " testEndpoint\n\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
}

func TestShowCliInfo_Cloud(t *testing.T) {
	util.Station = "cloud"
	util.SetCliName()
	ShowCliInfo(write)
	expect := "\nCloud CLI Version 0.1 \n\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
	util.Station = "cn"
}

func TestShowCliInfo_PCloud(t *testing.T) {
	util.Station = "pcloud"
	util.SetCliName()
	ShowCliInfo(write)
	expect := "\nCLI Version 0.1 \n\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
	util.Station = "cn"
}

func TestShowCliInfo_Europe(t *testing.T) {
	util.Station = "europe"
	util.SetCliName()
	ShowCliInfo(write)
	expect := "\nKooCLI Version 0.1 Copyright(C) 2023-" + strconv.Itoa(time.Now().Year()) + " testEndpoint\n\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
	util.Station = "cn"
}

func TestShowCliInfo_Error_station(t *testing.T) {
	util.Station = "test"
	util.SetCliName()
	ShowCliInfo(write)
	year := strconv.Itoa(time.Now().Year())
	expect := "\nKooCLI Version 0.1 Copyright(C) " + year + "-" + year + " testEndpoint\n\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
	util.Station = "cn"
}

func TestGetCopyright_no_need_station(t *testing.T) {
	util.Station = "pcloud"
	util.SetCliName()
	copyrightStr := getCopyright()
	assert.Equal(t, util.NullString, copyrightStr)
	util.Station = "cn"
}

func TestGetCopyright_need_station(t *testing.T) {
	util.SetCliName()
	copyrightStr := getCopyright()
	year := strconv.Itoa(time.Now().Year())
	expect := "Copyright(C) 2020-" + year + " testEndpoint"
	assert.Equal(t, expect, copyrightStr)
}
