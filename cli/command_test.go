// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"bytes"
	"github.com/c-bata/go-prompt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"testing"
)

var write = new(bytes.Buffer)

func TestCommand(t *testing.T) {
	logConfig := util.NewDefaultLogger(meta.GetLogPath())
	util.NewCliLogger(logConfig)
	serviceCmd := []string{util.CliShortName, "HWCloudCliTest", "ImportApiIntoApiGroup", "--region=br-iaas-odin1", model.ParamHelp}
	command, _, err := getAndConstructCommandForTest(serviceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	printHelpInfo(command, write)
	assert.Contains(t, write.String(), "--paths."+util.ParamObject+util.Separator+util.ParamObject+".security."+util.ParamArray+util.Separator+util.ParamObject+util.Separator+util.ParamArray)
	write.Reset()

	serviceCmd = []string{util.CliShortName, "HWCloudCliTest", "ImportApiIntoApiGroup/v1", "--region=br-iaas-odin1", model.ParamHelp}
	command, _, err = getAndConstructCommandForTest(serviceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	printHelpInfo(command, write)
	assert.Contains(t, write.String(), "--paths."+util.ParamObject+util.Separator+util.ParamObject+".security."+util.ParamArray+util.Separator+util.ParamObject+util.Separator+util.ParamArray)
	write.Reset()

	serviceCmd = []string{util.CliShortName, "HWCloudCliTest", "ImportApiIntoApiGroup",
		util.ParamPrefix + config.AccessKey + util.EqualSign + "TESTACCESSKEYIDVALUE",
		util.ParamPrefix + config.SecretKey + util.EqualSign + "testSecretAccessKeyIdValueOfNormalLength",
		util.ParamPrefix + config.RegionWithCli + util.EqualSign + "br-iaas-odin1",
		util.ParamPrefix + model.UserProjectId + util.EqualSign + "test"}
	context, region, err := getContextForTest(serviceCmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.NullString, context.DebugRequest.Path)
	execute(context, region)
	assert.Equal(t, ":8443/HWCloudCliTest/v1/apigw/openapi", context.DebugRequest.Path)
}

func getContextForTest(serviceCmd []string) (*model.Context, *meta.InputParam, error) {
	ctx := model.InitializeMiddleContext(&config.Conf{
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, nil)
	testParams, err := buildInputParamMapAndCommand(ctx.Command, serviceCmd)
	if err != nil {
		return ctx, &meta.InputParam{}, err
	}
	ctx.InputParams = testParams
	region, regionKey, err := getRegionForYaml(ctx)
	if err != nil {
		return ctx, &meta.InputParam{}, err
	}
	err = constructCommand(ctx.Command, region, regionKey)
	if err != nil {
		return ctx, region, err
	}
	ctx.Write = write
	err = BuildCLIContext(ctx, region)
	return ctx, region, err
}

func TestPrintServiceUsage(t *testing.T) {
	printServiceUsage("HWCloudCliTest", write)
	assert.Equal(t, "Usage:\n  "+util.CliShortName+" HWCloudCliTest <operation> --param1=value1 --param2=value2 ...\n\n", write.String())
	write.Reset()
}

func TestPrintServiceInfo(t *testing.T) {
	printServiceInfo("HWCloudCliTest", write)
	assert.Equal(t, "Service:\n  HWCloudCliTest\n\n", write.String())
	write.Reset()
}

func TestPrintServiceOperations(t *testing.T) {
	testCommand, err := buildCommandForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	testCommand.Service = "hwcloudclitesttriple"
	printServiceOperations(testCommand, write)
	if !util.IsWindows() {
		assert.Contains(t, write.String(), "ListPools")
		assert.Contains(t, write.String(), "ReclaimItem")
	}
	write.Reset()
}

func TestGetParamMessage(t *testing.T) {
	operationList := &meta.OperationList{
		IsMultiple: true,
		ApiList: map[string]meta.OperationDefinition{
			"get":    {Name: "get", Versions: []string{"v1", "v2"}},
			"delete": {Name: "delete", Versions: []string{"v2", "v1"}},
			"post":   {Name: "post", Versions: []string{"v1"}}}}

	result := getParamMessage(operationList)
	expected := []string{
		"delete/v1",
		"delete/v2",
		"get/v1",
		"get/v2",
		"post",
	}
	assert.Equal(t, expected, result)

	operationList.IsMultiple = false
	result = getParamMessage(operationList)
	expected = []string{"delete", "get", "post"}
	assert.Equal(t, expected, result)
}

func TestGetParamSuggests(t *testing.T) {
	operationList := &meta.OperationList{
		IsMultiple: true,
		ApiList: map[string]meta.OperationDefinition{
			"get": {
				Name:     "get",
				Versions: []string{"v1", "v2"},
			},
			"delete": {
				Name:     "delete",
				Versions: []string{"v2", "v1"},
				Suggests: map[string]string{"v2": "delete v2 function", "v1": "delete v1 function"},
			},
			"post": {
				Name:     "post",
				Versions: []string{"v1"},
				Suggests: map[string]string{"v1": "post v1 function"},
			},
		},
	}

	result := getParamSuggests(operationList)
	expected := []prompt.Suggest{
		{Text: "delete/v2", Description: "delete v2 function"},
		{Text: "delete/v1", Description: "delete v1 function"},
		{Text: "post", Description: "post v1 function"},
		{Text: "get/v1", Description: "get/v1"},
		{Text: "get/v2", Description: "get/v2"},
	}
	assert.ElementsMatch(t, expected, result)

	operationList.IsMultiple = false
	result = getParamSuggests(operationList)
	expected = []prompt.Suggest{
		{Text: "get", Description: "get"},
		{Text: "delete", Description: "delete v2 function"},
		{Text: "post", Description: "post v1 function"},
	}
	assert.ElementsMatch(t, expected, result)
}

func TestGetParamDescription(t *testing.T) {
	operationList := meta.OperationDefinition{Name: "delete"}
	result := getParamDescription(operationList)
	assert.Equal(t, "delete", result)
	operationList = meta.OperationDefinition{Name: "delete", Versions: []string{"v2", "v1"}}
	result = getParamDescription(operationList)
	assert.Equal(t, "delete", result)
	operationList = meta.OperationDefinition{
		Name:     "delete",
		Versions: []string{"v2", "v1"},
		Suggests: map[string]string{"v2": "delete v2 function", "v1": "delete v1 function"},
	}
	result = getParamDescription(operationList)
	assert.Equal(t, "delete v2 function", result)
}

func TestPrintOperationDescription(t *testing.T) {
	describe := "用户自定义键值对\n 格式为 --param1=value1 --param2=value2 ..."
	printOperationDescription(describe, write)
	assert.Equal(t, "Description:\n  用户自定义键值对\n   格式为 --param1=value1 --param2=value2 ...\n", write.String())
	write.Reset()
}

func TestPrintOperationMethod(t *testing.T) {
	printOperationMethod("GET", write)
	assert.Equal(t, "Method:\n  GET\n\n", write.String())
	write.Reset()
}

func TestPrintOperationParams(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.ServiceCategory = "Test"
	ctx.Command.Definition = &meta.ApiDefinition{Params: []meta.InnerParam{
		{ParamName: "limit", Position: model.ParamPositionBody, ParamType: string(model.BooleanType), Usage: "这是limit参数"},
		{ParamName: "availability_zone", Position: model.ParamPositionQuery, ParamType: string(model.StringType), Usage: "这是availability_zone参数"}}}

	printOperationParams(ctx.Command, write)
	except := `Params:
  --cli-region
    required	string	` + util.GetMessage(util.MSG_REGION_ID_TIPS) + `
  --availability_zone
    optional	string	query	这是availability_zone参数。
  --limit
    optional	boolean	body	这是limit参数。
`
	assert.Equal(t, except, write.String())
	write.Reset()
}

func TestAppendStrip(t *testing.T) {
	result := appendStrip("result", 3)
	assert.Equal(t, "  result ", result)
	result = appendStrip("result", 2)
	assert.Equal(t, "  result", result)
}

func TestGetSliceElemMaxLen(t *testing.T) {
	serviceCmd := []string{util.CliShortName, "HWCloudCliTest", "CreateDbUser", model.ParamHelp}
	result := getSliceElemMaxLen(serviceCmd)
	assert.Equal(t, 14, result)
}

func TestRemoveDuplicateParams(t *testing.T) {
	serviceCmd := []meta.ServiceDefinition{
		{Service: prompt.Suggest{Text: "vpc", Description: "vpc v1"}},
		{Service: prompt.Suggest{Text: "vpc", Description: "vpc v2"}},
		{Service: prompt.Suggest{Text: "iam"}},
	}
	result := removeDupService(serviceCmd)
	expectedResult := []string{"vpc", "iam"}
	assert.Equal(t, expectedResult, result)
	serviceCmd = append(serviceCmd, meta.ServiceDefinition{Service: prompt.Suggest{Text: "vpc"}})
	result = removeDupService(serviceCmd)
	assert.Equal(t, expectedResult, result)
}

func TestRemoveDupServiceSuggest(t *testing.T) {
	serviceCmd := []meta.ServiceDefinition{
		{Service: prompt.Suggest{Text: "vpc", Description: "vpc v1"}},
		{Service: prompt.Suggest{Text: "vpc", Description: "vpc v2"}},
		{Service: prompt.Suggest{Text: "iam"}},
	}
	result := removeDupServiceSuggest(serviceCmd)
	expectedResult := []prompt.Suggest{
		{Text: "vpc", Description: "vpc v1"},
		{Text: "iam"},
	}
	assert.Equal(t, expectedResult, result)
	serviceCmd = append(serviceCmd, meta.ServiceDefinition{Service: prompt.Suggest{Text: "vpc"}})
	result = removeDupServiceSuggest(serviceCmd)
	assert.Equal(t, expectedResult, result)
}
