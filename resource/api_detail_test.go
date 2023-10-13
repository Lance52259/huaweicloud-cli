// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package resource

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
	"strings"
	"testing"
)

func TestGetApiDetails(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Operation = "ImportApiIntoApiGroup/v2"
	ctx.Command.IsMultipleVersion = true
	for _, offline := range []string{util.TrueStr, util.FalseStr} {
		common.SetMetadataPath(offline)
		ctx.Command.Conf.Configuration.Offline = offline
		err := GetApiDetails(ctx.Command)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.NotEmpty(t, ctx.Command.Params)
	}
}

func TestGetOfflineApiDetails(t *testing.T) {
	setOfflineModeForTest()
	cmd := model.NewCommand()
	cmd.Service = "HWCloudCliTest"
	cmd.Operation = "CreateAppsV1NamespacedDeployment/v1"
	cmd.IsMultipleVersion = true
	operation := strings.Split(cmd.Operation, util.RefSeparator)

	util.RemovePath(common.GetFullFileName(cmd.Service, fmt.Sprintf("%s_%s_%s.yaml", operation[0], strings.ReplaceAll(operation[1], util.Colon, util.AtSign), getLangFormHeaderLang())))
	apiDefinition, err := getOfflineApiDetails(cmd)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotEmpty(t, apiDefinition.Params)
	apiDefinition, err = getOfflineApiDetails(cmd)
	assert.Nil(t, err)
	assert.NotEmpty(t, apiDefinition.Params)
	setOnlineModeForTest()
}

func TestLoadApiDetailsFromOriginOffline(t *testing.T) {
	setOfflineModeForTest()
	cmd := model.NewCommand()
	cmd.Service = "HWCloudCliTest"
	cmd.Operation = "CreateAppsV1NamespacedDeployment/v1"
	cmd.IsMultipleVersion = true
	operation := strings.Split(cmd.Operation, util.RefSeparator)
	apiDefinition, err := loadApiDetailsFromOriginOffline(cmd, operation)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotEmpty(t, apiDefinition.Params)
	cmd.Service = "HWCloudCliTestTriple"
	yamlName, err := getYamlName(operation, cmd.IsMultipleVersion, true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	apiDefinition, err = loadApiDetailsFromOriginOffline(cmd, operation)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR,
		util.GetMessageWithTwoParam(util.MSG_READ_OFFLINE_META_ORIGIN_FILE_ERROR, common.GetFullFileName(cmd.Service, yamlName),
			util.GetMessageWithOneParam(util.MSG_OFFLINE_META_ORIGIN_FILE_DESTROYED_ERROR, util.CliShortName)))))
	assert.Nil(t, apiDefinition)
	setOnlineModeForTest()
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

func TestGetOnlineApiDetails(t *testing.T) {
	setOnlineModeForTest()
	command := model.NewCommand()
	command.Service = "HWCloudCliTest"
	command.Operation = "ImportApiIntoApiGroup/v2"
	command.IsMultipleVersion = true
	operation := strings.Split(command.Operation, util.RefSeparator)
	util.RemovePath(common.GetFullFileName(command.Service, fmt.Sprintf("%s_%s_%s.yaml", operation[0], strings.ReplaceAll(operation[1], util.Colon, util.AtSign), getLangFormHeaderLang())))
	apiDefinition, err := getOnlineApiDetails(command)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotEmpty(t, apiDefinition.Params)
	apiDefinition, err = getOnlineApiDetails(command)
	assert.Nil(t, err)
	assert.NotEmpty(t, apiDefinition.Params)
}

func TestApiDefinitionValid(t *testing.T) {
	assert.False(t, apiDefinitionValid(&FileCache{}))
}

func TestGetApiDetailsFromRemote(t *testing.T) {
	command := model.NewCommand()
	command.Service = "HWCloudCliTest"
	command.Operation = "ImportApiIntoApiGroup/v1"
	command.IsMultipleVersion = true
	result, err := getApiDetailsFromRemote(command, strings.Split(command.Operation, util.RefSeparator))
	assert.Nil(t, err)
	assert.Len(t, result.Params, 11)
	assert.Equal(t, "测试自定义复杂body体参数组合", result.Description)
	assert.Equal(t, ":8443/HWCloudCliTest/v1/apigw/openapi", result.Request.Path)
	assert.Empty(t, result.Request.HostList)
}

func TestGetApiDetailsFromOriginRemote(t *testing.T) {
	command := model.NewCommand()
	command.Service = "HWCloudCliTest"
	command.Operation = "CreateAppsV1NamespacedDeployment"
	command.IsMultipleVersion = true
	apiDetails, err := getApiDetailsFromOriginRemote(command, []string{"CreateAppsV1NamespacedDeployment", "v1"})
	assert.Nil(t, err)
	assert.Empty(t, apiDetails.Request.HostList)
	_, err = getApiDetailsFromOriginRemote(command, []string{"CreateAppsV1NamespacedDeployment"})
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NO_API_VERSION_ERROR)))
	tempOriginRepoUrl := system.OriginRepoUrl
	system.OriginRepoUrl = "test"
	_, err = getApiDetailsFromOriginRemote(command, []string{"CreateAppsV1NamespacedDeployment", "v1"})
	assert.NotNil(t, err)
	if err != nil {
		util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, "http: no Host in request URL")))
	}
	system.OriginRepoUrl = tempOriginRepoUrl
}

func TestGetApiDetailFromAPIERemote(t *testing.T) {
	command := model.NewCommand()
	command.Service = "HWCloudCliTestTriple"
	command.Operation = "StartInstance/v1"
	apiDetails, err := getApiDetailFromAPIERemote(command, strings.Split(command.Operation, util.RefSeparator))
	assert.Nil(t, err)
	assert.Empty(t, apiDetails.Request.HostList)
	assert.NotEmpty(t, apiDetails.Request.Path)
}

func TestParseApiDetailsData(t *testing.T) {
	definition, err := parseApiDetailsData([]byte{'r'})
	assert.Nil(t, definition)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError,
		util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, "invalid character 'r' looking for beginning of value")))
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
