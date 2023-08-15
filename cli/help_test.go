// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"strconv"
	"testing"
	"time"
)

func TestOptionHelpWithTrueParam(t *testing.T) {
	util.Station = "ecloud"
	optionHelp(write, true)
	if !util.IsWindows() {
		assert.NotContains(t, write.String(), config.Warning)
		assert.NotContains(t, write.String(), config.UserNameWithCli)
		assert.Contains(t, write.String(), config.XAuthTokenWithCli)
		assert.Contains(t, write.String(), config.AgName)
	}
	assert.NotContains(t, write.String(), util.GetMessageWithOneParam(util.MSG_WARNING_USAGE_TIPS, util.BracketJoined(config.BoolValueList)))
	assert.NotContains(t, write.String(), util.GetMessage(util.MSG_USERNAME_USAGE_TIPS))
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_X_AUTH_TOKEN_USAGE_TIPS))
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_AGENCY_NAME_USAGE_TIPS))
	write.Reset()

	util.Station = "g42"
	optionHelp(write, true)
	if !util.IsWindows() {
		assert.NotContains(t, write.String(), config.Warning)
		assert.NotContains(t, write.String(), config.UserNameWithCli)
		assert.NotContains(t, write.String(), config.XAuthTokenWithCli)
		assert.NotContains(t, write.String(), config.AgName)
	}
	assert.NotContains(t, write.String(), util.GetMessageWithOneParam(util.MSG_WARNING_USAGE_TIPS, util.BracketJoined(config.BoolValueList)))
	assert.NotContains(t, write.String(), util.GetMessage(util.MSG_USERNAME_USAGE_TIPS))
	assert.NotContains(t, write.String(), util.GetMessage(util.MSG_X_AUTH_TOKEN_USAGE_TIPS))
	assert.NotContains(t, write.String(), util.GetMessage(util.MSG_AGENCY_NAME_USAGE_TIPS))
	write.Reset()

	util.Station = "cn"
	optionHelp(write, true)
	if !util.IsWindows() {
		assert.Contains(t, write.String(), config.Help)
		assert.NotContains(t, write.String(), config.Warning)
		assert.NotContains(t, write.String(), config.UserNameWithCli)
		assert.NotContains(t, write.String(), config.XAuthTokenWithCli)
		assert.NotContains(t, write.String(), config.AgName)
	}
	assert.Contains(t, write.String(), util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIPS, util.BracketJoined(config.BoolValueList)))
	assert.NotContains(t, write.String(), util.GetMessageWithOneParam(util.MSG_WARNING_USAGE_TIPS, util.BracketJoined(config.BoolValueList)))
	assert.NotContains(t, write.String(), util.GetMessage(util.MSG_USERNAME_USAGE_TIPS))
	assert.NotContains(t, write.String(), util.GetMessage(util.MSG_X_AUTH_TOKEN_USAGE_TIPS))
	assert.NotContains(t, write.String(), util.GetMessage(util.MSG_AGENCY_NAME_USAGE_TIPS))
	write.Reset()
}

func TestOptionHelpWithFalseParam(t *testing.T) {
	optionHelp(write, false)
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_COMMON_OPTIONS_TIPS))
	if !util.IsWindows() {
		assert.Contains(t, write.String(), config.Help)
		assert.Contains(t, write.String(), config.Debug)
		assert.Contains(t, write.String(), config.Interactive)
		assert.NotContains(t, write.String(), util.GetMessage(util.MSG_ACCESSKEY_USAGE_TIPS))
	}
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_HELP_USAGE_TIPS))
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_DEBUG_USAGE_TIPS))
	assert.Contains(t, write.String(), util.GetMessage(util.MSG_INTERACTIVE_USAGE_TIPS))
	assert.NotContains(t, write.String(), util.GetMessage(util.MSG_ACCESSKEY_USAGE_TIPS))
	write.Reset()
}

func TestDisplayAvailableServices(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.InputParams = meta.InputParams{
		config.ReadTimeoutWithCli:    &meta.InputParam{Value: "5", HasParsed: true},
		config.ConnectTimeoutWithCli: &meta.InputParam{Value: "2", HasParsed: true},
	}
	ctx.Write = write
	displayAvailableServices(ctx)
	assert.Contains(t, write.String(), "IoTDA")
	assert.Contains(t, write.String(), "ELB")
	ctx.Write.(*bytes.Buffer).Reset()
}

func TestSystemHelp(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.InputParams = meta.InputParams{
		config.ReadTimeoutWithCli:    &meta.InputParam{Value: "5", HasParsed: true},
		config.ConnectTimeoutWithCli: &meta.InputParam{Value: "2", HasParsed: true},
	}
	ctx.Command.IsHelp = false
	ctx.Write = write
	for _, env := range []string{"g42", "ecloud", "cn"} {
		util.Station = env
		util.SetCliName()
		SystemHelp(ctx)
		assert.Contains(t, write.String(), util.CliShortName+" [options] <service> <operation> [--param1=paramValue1 --param2=paramValue2  ...]")
		assert.Contains(t, write.String(), util.CliShortName+" ECS NovaListServers --cli-region=xxx")
		assert.Contains(t, write.String(), "IAM")
		if !util.IsWindows() {
			if env == "cn" {
				assert.Contains(t, write.String(), "configure | update | meta | version | auto-complete | log | template | obs")
			} else if env == "ecloud" {
				assert.NotContains(t, write.String(), "template")
				assert.NotContains(t, write.String(), "obs")
			} else {
				assert.Contains(t, write.String(), "configure | update | meta | version | auto-complete | log | obs")
			}
			assert.Contains(t, write.String(), util.GetMessageWithThreeParam(util.MSG_CLI_HELP_TIPS, util.CliShortName, util.CliName, util.CliShortName))
			assert.Contains(t, write.String(), util.GetMessageWithOneParam(util.MSG_GET_MORE_INFORMATION_TIPS, util.GetSupportUrl(util.HomeSupport)))
		}
		ctx.Write.(*bytes.Buffer).Reset()
	}

	ctx.Command.IsHelp = true
	SystemHelp(ctx)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "IAM")
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "APIG")
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), "ProjectMan")
	ctx.Write.(*bytes.Buffer).Reset()
}

func TestPrintLogo(t *testing.T) {
	util.Station = "g42"
	printLogo(write)
	assert.Contains(t, write.String(), "Welcome to G42Cloud CLI!")
	write.Reset()

	util.Station = "ecloud"
	printLogo(write)
	assert.Contains(t, write.String(), "Welcome to ECLI!")
	write.Reset()

	util.Station = "cae"
	printLogo(write)
	assert.Contains(t, write.String(), "Welcome to CaeCLI!")
	write.Reset()

	util.Station = "intl"
	printLogo(write)
	assert.Contains(t, write.String(), "Welcome to KooCLI!")
	write.Reset()

	util.Station = "europe"
	printLogo(write)
	assert.Contains(t, write.String(), "Welcome to KooCLI!")
	write.Reset()

	util.Station = "cn"
	printLogo(write)
	assert.Contains(t, write.String(), "Welcome to KooCLI!")
	write.Reset()
}

func TestGetSysCommandByEnv(t *testing.T) {
	util.Station = "ecloud"
	result := getSysCommandByEnv()
	assert.Len(t, result, 6)
	assert.NotContains(t, result, model.ObsOperate)
	assert.NotContains(t, result, model.TemplateOperate)

	util.Station = "g42"
	result = getSysCommandByEnv()
	assert.Len(t, result, 7)
	assert.Contains(t, result, model.ObsOperate)
	assert.NotContains(t, result, model.TemplateOperate)

	util.Station = "cn"
	result = getSysCommandByEnv()
	assert.Len(t, result, 8)
	assert.Contains(t, result, model.ObsOperate)
	assert.Contains(t, result, model.TemplateOperate)
}

func TestGetUsage(t *testing.T) {
	param := meta.InnerParam{Usage: "校验query中枚举适配的参数", ParamName: "mountain", ParamType: "string"}
	symbol := "。"
	result := getUsage(param, "Test", symbol)
	assert.Equal(t, "校验query中枚举适配的参数。", result)

	param = meta.InnerParam{Usage: "项目ID", ParamName: "project_id", ParamType: "string"}
	result = getUsage(param, "Test", symbol)
	assert.Equal(t, "项目ID。", result)

	param.Position = string(model.Path)
	result = getUsage(param, "Test", symbol)
	assert.Equal(t, "项目ID。"+util.GetMessage(util.MSG_PROJECT_ID_TIPS), result)

	param = meta.InnerParam{Usage: "项目ID", ParamName: "project_id", ParamType: "string"}
	result = getUsage(param, "CodeArts", symbol)
	assert.Equal(t, "项目ID。", result)

	param = meta.InnerParam{Usage: "仅适用于SQL Server引擎,当有此参数时表示支持局部恢复和重命名恢复,恢复数据以局部恢复为主",
		ParamName: "restore_point.database_name." + util.ParamObject, ParamType: "object"}
	result = getUsage(param, "Test", symbol)
	assert.Equal(t, param.Usage+"。"+util.GetMessageWithOneParam(util.MSG_PARAM_OBJECT_FORMAT_TIPS, "restore_point.database_name."+objectParamPlaceholder+"1"), result)

	param = meta.InnerParam{Usage: "计费模式。\n\n取值范围:\n\n- prePaid:预付费,即包年/包月。\n- postPaid:后付费,即按需付费",
		ParamName: "charge_info.charge_mode", ParamType: "string", EnumValue: []interface{}{"prePaid", "postPaid"}}
	result = getUsage(param, "Test", symbol)
	expect := "计费模式。[prePaid|postPaid]\n    取值范围:\n    - prePaid:预付费,即包年/包月。\n    - postPaid:后付费,即按需付费"
	assert.Equal(t, expect, result)

	param = meta.InnerParam{Usage: "项目Id。\n\n32位\n\n必填参数。\n-", ParamName: config.SystemProjectId, ParamType: "string"}
	result = getUsage(param, "Test", symbol)
	expect = "项目Id。\n    32位\n    必填参数。\n    -。" + util.GetMessage(util.MSG_PROJECT_ID_TIPS)
	assert.Equal(t, expect, result)
}

func TestAdditionalInfoForUsage(t *testing.T) {
	param := meta.InnerParam{
		Usage:     "计费模式。\n\n取值范围:\n\n- prePaid:预付费,即包年/包月。\n- postPaid:后付费,即按需付费",
		ParamName: "charge_info.charge_mode." + util.ParamArray,
		ParamType: "string",
		EnumValue: []interface{}{"prePaid", "postPaid"},
	}
	result := additionalInfoForUsage(param)
	assert.Equal(t, "[prePaid|postPaid] "+util.GetMessageWithOneParam(util.MSG_PARAM_OBJECT_FORMAT_TIPS, "charge_info.charge_mode.1"), result)

	param.EnumValue = []interface{}{'t'}
	result = additionalInfoForUsage(param)
	assert.Equal(t, "[] "+util.GetMessageWithOneParam(util.MSG_PARAM_OBJECT_FORMAT_TIPS, "charge_info.charge_mode.1"), result)
}

func TestGetRequired(t *testing.T) {
	param := meta.InnerParam{
		Required: false,
	}
	result := getRequired(&param)
	assert.Equal(t, "optional", result)

	param.Required = true
	result = getRequired(&param)
	assert.Equal(t, "required", result)
}

func TestGetRegionOrProjectUsage(t *testing.T) {
	result := getRegionOrProjectUsage(config.SystemProjectIdWithCli)
	assert.Equal(t, util.GetMessage(util.MSG_PROJECT_ID_TIPS), result)

	result = getRegionOrProjectUsage(config.RegionWithCli)
	assert.Equal(t, util.GetMessage(util.MSG_REGION_ID_TIPS), result)
}

func TestAssociationService(t *testing.T) {
	operationList := &meta.OperationList{
		ApiList: map[string]meta.OperationDefinition{
			"addcorppattern":   {Name: "AddCorpPattern", Versions: []string{"v1"}},
			"addfacesbybase64": {Name: "AddFacesByBase64", Versions: []string{"v2"}}}}
	command := &model.Command{Service: "HWCloudCliTest", Operation: "Add", IsMultipleVersion: true}
	AssociationService(write, command, operationList)
	if !util.IsWindows() {
		assert.Contains(t, write.String(), "AddCorpPattern")
		assert.Contains(t, write.String(), "AddFacesByBase64")
	}
	write.Reset()

	command = &model.Command{Service: "HWCloudCliTest", Operation: "Add", IsMultipleVersion: false}
	AssociationService(write, command, operationList)
	if !util.IsWindows() {
		assert.Contains(t, write.String(), "AddCorpPattern")
		assert.Contains(t, write.String(), "AddFacesByBase64")
	}
	write.Reset()

	operationList.ApiList = map[string]meta.OperationDefinition{
		"showstonemetadatafile": {Name: "ShowStoneMetadataFile", Versions: []string{"v2", "v1"}}}
	command.Operation = "ShowStone"
	command.IsMultipleVersion = true
	AssociationService(write, command, operationList)
	if !util.IsWindows() {
		assert.Contains(t, write.String(), "ShowStoneMetadataFile/v1")
		assert.Contains(t, write.String(), "ShowStoneMetadataFile/v2")
	}
	write.Reset()
}

func TestApiDefinitionValid(t *testing.T) {
	assert.False(t, apiDefinitionValid(&meta.FileCache{}))
}

func TestGetYamlName(t *testing.T) {
	suffixLang := getLangFormHeaderLang()
	operationSlice := []string{"test", "v1"}
	name, err := getYamlName(operationSlice, true, false)
	assert.Nil(t, err)
	assert.Equal(t, "test_v1_"+suffixLang+".yaml", name)
	name, err = getYamlName(operationSlice, true, true)
	assert.Nil(t, err)
	assert.Equal(t, "test_v1_origin_"+suffixLang+".yaml", name)
	name, err = getYamlName(operationSlice, false, false)
	assert.Nil(t, err)
	assert.Equal(t, "test_"+suffixLang+".yaml", name)
	name, err = getYamlName(operationSlice, false, true)
	assert.Nil(t, err)
	assert.Equal(t, "test_origin_"+suffixLang+".yaml", name)
	name, err = getYamlName(operationSlice, false, false)
	assert.Nil(t, err)
	assert.Equal(t, "test_"+suffixLang+".yaml", name)
	name, err = getYamlName(operationSlice, false, true)
	assert.Nil(t, err)
	assert.Equal(t, "test_origin_"+suffixLang+".yaml", name)
	_, err = getYamlName([]string{"test"}, true, false)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NO_API_VERSION_ERROR)))
	_, err = getYamlName([]string{"test"}, true, true)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NO_API_VERSION_ERROR)))
}

func TestGetLangFormHeaderLang(t *testing.T) {
	util.RequestHeaderLang = util.RequestHeaderEn
	result := getLangFormHeaderLang()
	assert.Equal(t, util.LangEn, result)
	util.RequestHeaderLang = util.RequestHeaderCn
	result = getLangFormHeaderLang()
	assert.Equal(t, util.LangCn, result)
}

func TestIsOpenApiV3(t *testing.T) {
	resultMap := make(map[string]interface{})
	result := isOpenApiV3(resultMap)
	assert.False(t, result)
	resultMap[model.VersionOperate] = true
	result = isOpenApiV3(resultMap)
	assert.False(t, result)
	resultMap[model.VersionOperate] = openApiV3
	result = isOpenApiV3(resultMap)
	assert.True(t, result)
}

func TestCommandPrintHelpInfo(t *testing.T) {
	year := strconv.Itoa(time.Now().Year())
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	printHelpInfo(ctx.Command, write)
	assert.Contains(t, write.String(), "Copyright(C) 2020-"+year+" www.huaweicloud.com")
	write.Reset()

	ctx.Command.Service = "testNotExistService"
	printHelpInfo(ctx.Command, write)
	assert.Equal(t, "\nKooCLI Version 0.1 Copyright(C) 2020-"+year+" www.huaweicloud.com\n\nUsage:\n  hcloud testNotExistService <operation> --param1=value1 --param2=value2 ...\n\nService:\n  testNotExistService\n\n", write.String())
	write.Reset()
}
