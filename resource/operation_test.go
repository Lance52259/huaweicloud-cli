// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package resource

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
	"strings"
	"testing"
)

func prepareContextForTest(profile *config.Profile) (*model.Context, error) {
	conf := &config.Conf{}
	conf.CreateConfiguration()
	if conf.GetErr != nil {
		return nil, conf.GetErr
	}
	conf.Configuration.Language = util.LangCn
	conf.Configuration.Offline = util.FalseStr
	return model.InitializeMiddleContext(conf, profile), nil
}

func TestGetServiceOperations(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTestTriple"
	for _, offline := range []string{util.TrueStr, util.FalseStr} {
		meta.SetMetadataPath(offline)
		ctx.Command.Conf.Configuration.Offline = offline
		operations, err := GetServiceOperations(ctx.Command)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.NotNil(t, operations)
		assert.False(t, operations.IsMultiple)
	}
}

func TestGetOfflineOperations(t *testing.T) {
	setOfflineModeForTest()
	command := &model.Command{Conf: &config.Conf{}}
	command.Service = "HWCloudCliTestTriple"
	util.RemovePath(meta.GetOperationsMetaPath(command.Service, false))
	operations, err := GetOfflineOperations(command)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotEmpty(t, operations)
	assert.False(t, operations.IsMultiple)
	command.Service = "HWCloudCliTest"
	operations, err = GetOfflineOperations(command)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotEmpty(t, operations)
	assert.True(t, operations.IsMultiple)
	setOnlineModeForTest()
}

func TestLoadNonMultipleOperationsFromOriginOffline(t *testing.T) {
	setOfflineModeForTest()
	command := &model.Command{Service: "HWCloudCliTestTriple"}
	versions, err := loadNonMultiOperationsFromOriginOffline(command)
	assert.Nil(t, err)
	assert.NotEmpty(t, versions.ApiList)
	command.Service = "HWCloudCliTest"
	versions, err = loadNonMultiOperationsFromOriginOffline(command)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_OFFLINE_META_ORIGIN_FILE_ERROR, meta.GetOperationsMetaPath(command.Service, true), util.GetMessageWithOneParam(util.MSG_OFFLINE_META_ORIGIN_FILE_DESTROYED_ERROR, util.CliShortName)))))
	assert.Empty(t, versions.ApiList)
	setOnlineModeForTest()
}

func TestLoadMultiOperationsFromOriginOffline(t *testing.T) {
	setOfflineModeForTest()
	command := &model.Command{Conf: &config.Conf{}}
	command.Service = "HWCloudCliTest"
	command.IsMultipleVersion = true
	operations, err := loadMultiOperationsFromOriginOffline(command, []string{util.NullString, "v1", "v2"})
	assert.Nil(t, err)
	assert.NotEmpty(t, operations.ApiList)
	assert.True(t, operations.IsMultiple)
	command.Service = "HWCloudCliTestTriple"
	operations, err = loadMultiOperationsFromOriginOffline(command, []string{util.NullString, "v1", "v2"})
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_OFFLINE_META_ORIGIN_FILE_ERROR, meta.GetFullFileName(command.Service, "apis__origin_cn.json"), util.GetMessageWithOneParam(util.MSG_OFFLINE_META_ORIGIN_FILE_DESTROYED_ERROR, util.CliShortName)))))
	assert.Empty(t, operations.ApiList)
	setOnlineModeForTest()
}

func TestParseOriginOperations(t *testing.T) {
	operationList := &meta.OperationList{ApiList: map[string]meta.OperationDefinition{}}
	err := parseOriginOperations([]byte("\"id\":12"), operationList)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, "invalid character ':' after top-level value")))

	err = parseOriginOperations([]byte("{\"id\":12}"), operationList)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR)))

	operationsUrl := fmt.Sprintf("%slatest/%s/template/%s/%s", system.OriginRepoUrl, meta.OfflineMetaRepo,
		util.EscapeQueryParam(strings.ToLower("HWCloudCliTest")), "apis_v2_origin_cn.json")
	responseBodyBytes, err := system.GetOriginFileAndCheckSha(operationsUrl)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = parseOriginOperations(responseBodyBytes, operationList)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, len(operationList.ApiList) > 0)
}

func TestParseOperations(t *testing.T) {
	operationList := &meta.OperationList{ApiList: map[string]meta.OperationDefinition{}}
	apiArr := []interface{}{
		"test",
		map[string]interface{}{
			"summary": "test",
		},
		map[string]interface{}{
			"name": "test01",
		},
		map[string]interface{}{
			"name":    "test02",
			"summary": "summary02",
		},
		map[string]interface{}{
			"name":         "test03",
			"summary":      "summary03",
			"info_version": "v1",
		},
		map[string]interface{}{
			"name":         "test03",
			"summary":      "summary03",
			"info_version": "v2",
		},
	}
	parseOperations(apiArr, operationList)
	assert.Len(t, operationList.ApiList, 3)
	assert.ElementsMatch(t, []string{"v1", "v2"}, operationList.ApiList["test03"].Versions)
}

func TestCompOperationDefinition(t *testing.T) {
	opeDef := &meta.OperationDefinition{
		Name: "Test", Versions: []string{"v1"},
		Suggests: map[string]string{"v1": "v1-version"},
	}
	compOperationDefinition(opeDef, "v2", "v2-version")
	assert.Len(t, opeDef.Versions, 2)
	assert.Equal(t, "v2", opeDef.Versions[0])
	assert.Equal(t, "v2-version", opeDef.Suggests["v2"])

	compOperationDefinition(opeDef, "v3", "v3-version")
	assert.Equal(t, "v3", opeDef.Versions[0])
	assert.Equal(t, "v3-version", opeDef.Suggests["v3"])
}

func TestAddApiVersion(t *testing.T) {
	operationList := &meta.OperationList{
		ApiList: map[string]meta.OperationDefinition{
			"testapi": {
				Name:     "testApi",
				Versions: []string{},
			}}}
	versionList := operationList.ApiList["testapi"].Versions
	versionList = addApiVersion(versionList, "v1")
	assert.Len(t, versionList, 1)
	assert.Equal(t, "v1", versionList[0])
	versionList = addApiVersion(versionList, "v1")
	versionList = addApiVersion(versionList, "v2")
	assert.Equal(t, "v2", versionList[0])
	assert.Len(t, versionList, 2)
}

func TestGetOnlineOperations(t *testing.T) {
	setOnlineModeForTest()
	command := &model.Command{Service: "HWCloudCliTestTriple", Operation: "CreateComponent/v1", IsAutoComplete: false}
	fileName := meta.GetOperationsMetaPath(command.Service, false)
	util.RemovePath(fileName)
	operations, isLocalCache, err := GetOnlineOperations(command)
	assert.Nil(t, err)
	assert.NotEmpty(t, operations)
	assert.False(t, isLocalCache)

	operations, isLocalCache, err = GetOnlineOperations(command)
	assert.Nil(t, err)
	assert.NotEmpty(t, operations)
	assert.True(t, isLocalCache)

	err = setCacheExpiredForTest(fileName)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	apiListUrlBak := apiListUrl
	apiListUrl = "test"
	originRepoUrlBak := system.OriginRepoUrl
	system.OriginRepoUrl = "test"
	operations, isLocalCache, err = GetOnlineOperations(command)
	assert.Nil(t, err)
	assert.NotEmpty(t, operations)
	assert.True(t, isLocalCache)

	util.RemovePath(fileName)
	apiListUrl = apiListUrlBak
	system.OriginRepoUrl = originRepoUrlBak
}

func TestGetVersionsAndOperationsFromRemote(t *testing.T) {
	command := &model.Command{Service: "HWCloudCliTestTriple", IsMultipleVersion: false}
	operations, err := GetVersionsAndOperationsFromRemote(command)
	assert.Nil(t, err)
	assert.True(t, len(operations.ApiList) > 0)
	assert.False(t, operations.IsMultiple)
	command.Service = "HWCloudCliTest"
	operations, err = GetVersionsAndOperationsFromRemote(command)
	assert.Nil(t, err)
	assert.True(t, len(operations.ApiList) > 0)
	assert.True(t, operations.IsMultiple)
}

func TestGetOperationsFromRemote(t *testing.T) {
	command := &model.Command{Service: "HWCloudCliTest", IsMultipleVersion: false}
	var versions []string
	operations, err := getOperationsFromRemote(command, versions)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotEmpty(t, operations.ApiList)

	command.IsMultipleVersion = true
	versions = []string{"v3"}
	operations, err = getOperationsFromRemote(command, versions)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR)))
	assert.Empty(t, operations.ApiList)

	command.Service = "HWCloudCliTest"
	versions = []string{"v2", util.NullString}
	operations, err = getOperationsFromRemote(command, versions)
	assert.Nil(t, err)
	assert.NotEmpty(t, operations.ApiList)
}

func TestGetNonMultipleOperationsFromOriginRemote(t *testing.T) {
	command := &model.Command{Service: model.IamServer, IsMultipleVersion: false}
	operations, err := getNonMultipleOperationsFromOriginRemote(command)
	assert.Nil(t, err)
	assert.True(t, len(operations.ApiList) > 0)
}

func TestGetMultipleOperationsFromOriginRemote(t *testing.T) {
	command := &model.Command{Service: "HWCloudCliTest", IsMultipleVersion: false}
	versions, err := getVersionsFromRemote(command)
	assert.Nil(t, err)
	assert.True(t, len(versions) > 0)
	assert.True(t, command.IsMultipleVersion)
	operations, err := getMultipleOperationsFromOriginRemote(command, versions)
	assert.Nil(t, err)
	assert.True(t, len(operations.ApiList) > 0)
}

func TestGetNonMultipleOperationsFromAPIERemote(t *testing.T) {
	testCommand, err := buildCommandForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	testCommand.Service = "HWCloudCliTestTriple"
	operations, err := getNonMultipleOperationsFromAPIERemote(testCommand)
	assert.Nil(t, err)
	assert.True(t, len(operations.ApiList) > 0)
}

func TestGetMultipleOperationsFromAPIERemote(t *testing.T) {
	cmd, err := buildCommandForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	cmd.Service = "HWCloudCliTest"
	operations, err := getMultipleOperationsFromAPIERemote(cmd, []string{"v1", "v2"})
	assert.Nil(t, err)
	assert.True(t, len(operations.ApiList) > 0)
}

func TestParseAPIEOperations(t *testing.T) {
	operationList := &meta.OperationList{ApiList: map[string]meta.OperationDefinition{}}
	_, err := parseAPIEOperations([]byte("\"id\":12"), operationList)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, "invalid character ':' after top-level value")))

	_, err = parseAPIEOperations([]byte("{\"id\":12}"), operationList)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR)))

	_, err = parseAPIEOperations([]byte("{\"count\":12,\"api_basic_infos\":12}"), operationList)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR)))

	response, err := prepareResponseForTest(apiListUrl + "?product_short=" +
		util.EscapeQueryParam("HWCloudCliTest") + "&offset=0&limit=100")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	bodyByte, err := util.GetResponseBody(response, true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	apiCount, err := parseAPIEOperations(bodyByte, operationList)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, apiCount > 0)
	assert.True(t, len(operationList.ApiList) > 0)
}
