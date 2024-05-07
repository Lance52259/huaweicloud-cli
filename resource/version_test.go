// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package resource

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"testing"
)

func TestGetVersionsFromRemote(t *testing.T) {
	testCommand, err := buildCommandForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	testCommand.Service = "HWCloudCliTest"
	versions, err := getVersionsFromRemote(testCommand)
	assert.Nil(t, err)
	assert.True(t, len(versions) > 0)
	assert.True(t, testCommand.IsMultipleVersion)
	testCommand.Service = "HWCloudCliTestTest"
	versions, err = getVersionsFromRemote(testCommand)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR,
		"API response body: {\"error_code\":\"APIEXPLORER.1020\",\"error_msg\":\"产品不存在\"}")))
	assert.Empty(t, versions)
}

func TestGetVersionsFromOriginRemote(t *testing.T) {
	command := model.NewCommand()
	command.Service = "HWCloudCliTest"
	versions, err := getVersionsFromOriginRemote(command)
	assert.Nil(t, err)
	assert.True(t, command.IsMultipleVersion)
	assert.True(t, len(versions) > 0)
	command.Service = "testNotExistService"
	versions, err = getVersionsFromOriginRemote(command)
	assert.NotNil(t, err)
}

func TestGetVersionsFromAPIERemote(t *testing.T) {
	command := model.NewCommand()
	command.Service = "HWCloudCliTest"
	versions, err := getVersionsFromAPIERemote(command)
	assert.Nil(t, err)
	assert.True(t, len(versions) > 0)
	assert.True(t, command.IsMultipleVersion)
	versionListUrl = "testUrl"
	_, err = getVersionsFromAPIERemote(command)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR,
		util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString))))
	versionListUrl = ApiExplorerDomain + "/v2/versions"
}

func TestParseAPIEVersions(t *testing.T) {
	versions := &VersionDefinition{}
	_, err := parseAPIEVersions([]byte("test"), versions)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR,
		"invalid character 'e' in literal true (expecting 'r')")))

	data := `{"testKey":"testValue"}`
	_, err = parseAPIEVersions([]byte(data), versions)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR,
		"Response body does not contain 'count' field.")))

	data = `{"count":false}`
	_, err = parseAPIEVersions([]byte(data), versions)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR,
		"The value of 'count' in the response body is not float64 type.")))

	data = `{"count":2}`
	_, err = parseAPIEVersions([]byte(data), versions)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR,
		"Response body does not contain 'is_multiple_version' field.")))

	data = `{"count":2, "is_multiple_version":123}`
	_, err = parseAPIEVersions([]byte(data), &VersionDefinition{})
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR,
		"The value of 'is_multiple_version' in the response body is not bool type.")))

	data = `{"count":2, "is_multiple_version":false}`
	_, err = parseAPIEVersions([]byte(data), &VersionDefinition{})
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR,
		"Response body does not contain 'versions' field.")))

	data = `{"count":2, "is_multiple_version":false,"versions":123}`
	_, err = parseAPIEVersions([]byte(data), &VersionDefinition{})
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR,
		"The value of 'versions' in the response body is not an array.")))

	versions = &VersionDefinition{}
	data = `{"count": 0,"versions": [],"is_multiple_version": false}`
	count, err := parseAPIEVersions([]byte(data), versions)
	assert.Nil(t, err)
	assert.Equal(t, uint16(0), count)
	assert.False(t, versions.IsMultipleVersion)

	data = `{"count": 2,"versions": [ { "name": "v2","description": "共享型"},{"name": "v3","description": "独享型"}],"is_multiple_version": true}`
	count, err = parseAPIEVersions([]byte(data), versions)
	assert.Nil(t, err)
	assert.Equal(t, uint16(2), versions.Count)
	assert.True(t, versions.IsMultipleVersion)
	assert.Len(t, versions.Versions, 2)
}

func TestLoadVersionsFromOriginOffline(t *testing.T) {
	setOfflineModeForTest()
	command := model.NewCommand()
	command.Service = "HWCloudCliTest"
	versions, err := loadVersionsFromOriginOffline(command)
	assert.Nil(t, err)
	assert.NotEmpty(t, versions)
	command.Service = "testNotExistService"
	originVersionsName := common.VersionsOriginCnFile
	if util.RequestHeaderLang == util.RequestHeaderEn {
		originVersionsName = common.VersionsOriginEnFile
	}
	name := common.GetFullFileName(command.Service, originVersionsName)
	versions, err = loadVersionsFromOriginOffline(command)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_OFFLINE_META_ORIGIN_FILE_ERROR, name, util.GetMessageWithOneParam(util.MSG_OFFLINE_META_ORIGIN_FILE_DESTROYED_ERROR, util.CliShortName)))))
	assert.Empty(t, versions)
	setOnlineModeForTest()
}

func TestParseOriginVersions(t *testing.T) {
	command := model.NewCommand()
	versions := `{"count":0,"versions":[],"is_multiple_version":false}`
	versionList, err := parseOriginVersions(command, []byte(versions))
	assert.Nil(t, err)
	assert.False(t, command.IsMultipleVersion)
	assert.Len(t, versionList, 0)

	versions = `{"count": 2,"versions": [{"name": "v2","description": null},{"name": "v3","description": null}],"is_multiple_version": true}`
	versionList, err = parseOriginVersions(command, []byte(versions))
	assert.Nil(t, err)
	assert.True(t, command.IsMultipleVersion)
	assert.Len(t, versionList, 2)
}

func TestParseVersions(t *testing.T) {
	versions := []interface{}{
		"test",
		map[string]interface{}{"name": "1.0"},
		map[string]interface{}{"name": 1.0},
		map[string]interface{}{"test": 1.0},
		map[string]interface{}{"name": "2.0"},
	}
	result := parseVersions(versions)
	assert.Len(t, result, 2)
	if len(result) == 2 {
		assert.Equal(t, "2.0", result[0])
		assert.Equal(t, "1.0", result[1])
	}
}
