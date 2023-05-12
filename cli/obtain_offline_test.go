// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package cli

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

func TestGetOfflineServices(t *testing.T) {
	setOfflineModeForTest()
	util.RemovePath(meta.GetServicesMetaPath(false))
	services, err := getOfflineServices()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotEmpty(t, services)

	services, err = getOfflineServices()
	assert.Nil(t, err)
	assert.NotEmpty(t, services)
	setOnlineModeForTest()
}

func TestLoadServicesFromOriginOffline(t *testing.T) {
	setOfflineModeForTest()
	fileName := meta.GetServicesMetaPath(false)
	serviceDefinition, err := loadServicesFromOriginOffline(fileName)
	assert.Nil(t, err)
	assert.NotEmpty(t, serviceDefinition)
	setOnlineModeForTest()
}

func TestGetOfflineOperations(t *testing.T) {
	setOfflineModeForTest()
	command := &model.Command{Conf: &config.Conf{}}
	command.Service = "HWCloudCliTestTriple"
	util.RemovePath(meta.GetOperationsMetaPath(command.Service, false))
	operations, err := getOfflineOperations(command)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotEmpty(t, operations)
	assert.False(t, operations.IsMultiple)
	command.Service = "HWCloudCliTest"
	operations, err = getOfflineOperations(command)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotEmpty(t, operations)
	assert.True(t, operations.IsMultiple)
	setOnlineModeForTest()
}

func TestLoadVersionsFromOriginOffline(t *testing.T) {
	setOfflineModeForTest()
	command := &model.Command{Service: "HWCloudCliTest"}
	versions, err := loadVersionsFromOriginOffline(command)
	assert.Nil(t, err)
	assert.NotEmpty(t, versions)
	command.Service = "test"
	originVersionsName := meta.VersionsOriginCnFile
	if util.RequestHeaderLang == util.RequestHeaderEn {
		originVersionsName = meta.VersionsOriginEnFile
	}
	name := meta.GetFullFileName(command.Service, originVersionsName)
	versions, err = loadVersionsFromOriginOffline(command)
	assert.NotNil(t, err)
	if err != nil {
		util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_OFFLINE_META_ORIGIN_FILE_ERROR, name, util.GetMessageWithOneParam(util.MSG_OFFLINE_META_ORIGIN_FILE_DESTROYED_ERROR, util.CliShortName)))))
	}
	assert.Empty(t, versions)
	setOnlineModeForTest()
}

func TestGetOfflineApiDetails(t *testing.T) {
	setOfflineModeForTest()
	command := &model.Command{Service: "HWCloudCliTest", Operation: "CreateAppsV1NamespacedDeployment/v1", IsMultipleVersion: true}
	operation := strings.Split(command.Operation, util.RefSeparator)

	util.RemovePath(meta.GetFullFileName(command.Service, fmt.Sprintf("%s_%s_%s.yaml", operation[0], strings.ReplaceAll(operation[1], util.Colon, util.AtSign), getLangFormHeaderLang())))
	apiDefinition, err := getOfflineApiDetails(command)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotEmpty(t, apiDefinition.Params)
	apiDefinition, err = getOfflineApiDetails(command)
	assert.Nil(t, err)
	assert.NotEmpty(t, apiDefinition.Params)
	setOnlineModeForTest()
}

func TestGetOnlineApiDetails(t *testing.T) {
	setOnlineModeForTest()
	command := &model.Command{Service: "HWCloudCliTest", Operation: "ImportApiIntoApiGroup/v2", IsMultipleVersion: true}
	operation := strings.Split(command.Operation, util.RefSeparator)
	util.RemovePath(meta.GetFullFileName(command.Service, fmt.Sprintf("%s_%s_%s.yaml", operation[0], strings.ReplaceAll(operation[1], util.Colon, util.AtSign), getLangFormHeaderLang())))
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

func TestLoadNonMultipleOperationsFromOriginOffline(t *testing.T) {
	setOfflineModeForTest()
	command := &model.Command{Service: "HWCloudCliTestTriple"}
	versions, err := loadNonMultiOperationsFromOriginOffline(command)
	assert.Nil(t, err)
	assert.NotEmpty(t, versions.ApiList)
	command.Service = "HWCloudCliTest"
	versions, err = loadNonMultiOperationsFromOriginOffline(command)
	assert.NotNil(t, err)
	if err != nil {
		util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_OFFLINE_META_ORIGIN_FILE_ERROR, meta.GetOperationsMetaPath(command.Service, true), util.GetMessageWithOneParam(util.MSG_OFFLINE_META_ORIGIN_FILE_DESTROYED_ERROR, util.CliShortName)))))
	}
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
	assert.NotNil(t, err)
	if err != nil {
		util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_OFFLINE_META_ORIGIN_FILE_ERROR, meta.GetFullFileName(command.Service, "apis__origin_cn.json"), util.GetMessageWithOneParam(util.MSG_OFFLINE_META_ORIGIN_FILE_DESTROYED_ERROR, util.CliShortName)))))
	}
	assert.Empty(t, operations.ApiList)
	setOnlineModeForTest()
}

func TestGetOfflineEndpoints(t *testing.T) {
	setOfflineModeForTest()
	command := &model.Command{Service: "HWCloudCliTest"}
	util.RemovePath(meta.GetEndpointsMetaPath(command.Service, false))
	endpointList, err := getOfflineEndpoints(command)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotEmpty(t, endpointList.GroupList)
	endpointList, err = getOfflineEndpoints(command)
	assert.Nil(t, err)
	assert.NotEmpty(t, endpointList.GroupList)
	setOnlineModeForTest()
}

func TestLoadEndpointsFromOriginOffline(t *testing.T) {
	setOfflineModeForTest()
	command := &model.Command{Service: "HWCloudCliTest"}
	endpointList, err := loadEndpointsFromOriginOffline(command)
	assert.Nil(t, err)
	assert.NotEmpty(t, endpointList.GroupList)
	setOnlineModeForTest()
}

func TestLoadApiDetailsFromOriginOffline(t *testing.T) {
	setOfflineModeForTest()
	command := &model.Command{Service: "HWCloudCliTest", Operation: "CreateAppsV1NamespacedDeployment/v1", IsMultipleVersion: true}
	operation := strings.Split(command.Operation, util.RefSeparator)
	apiDefinition, err := loadApiDetailsFromOriginOffline(command, operation)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotEmpty(t, apiDefinition.Params)
	command.Service = "HWCloudCliTestTriple"
	yamlName, err := getYamlName(operation, command.IsMultipleVersion, true)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	apiDefinition, err = loadApiDetailsFromOriginOffline(command, operation)
	assert.NotNil(t, err)
	if err != nil {
		util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_OFFLINE_META_ORIGIN_FILE_ERROR, meta.GetFullFileName(command.Service, yamlName), util.GetMessageWithOneParam(util.MSG_OFFLINE_META_ORIGIN_FILE_DESTROYED_ERROR, util.CliShortName)))))
	}
	assert.Nil(t, apiDefinition)
	setOnlineModeForTest()
}

func TestGetServicesFromOriginRemote(t *testing.T) {
	serviceDefinitions, err := getServicesFromOriginRemote()
	assert.Nil(t, err)
	assert.NotNil(t, serviceDefinitions)
}

func TestGetVersionsFromOriginRemote(t *testing.T) {
	command := &model.Command{Service: "HWCloudCliTest"}
	versions, err := getVersionsFromOriginRemote(command)
	assert.Nil(t, err)
	assert.True(t, command.IsMultipleVersion)
	assert.True(t, len(versions) > 0)
	command.Service = "test"
	versions, err = getVersionsFromOriginRemote(command)
	assert.NotNil(t, err)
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

func TestGetEndpointsFromOriginRemote(t *testing.T) {
	command := &model.Command{Service: "HWCloudCliTest"}
	endpoints, err := getEndpointsFromOriginRemote(command)
	assert.Nil(t, err)
	assert.True(t, len(endpoints.GroupList) > 0)
	command.Service = "test"
	endpoints, err = getEndpointsFromOriginRemote(command)
	assert.NotNil(t, err)
	assert.True(t, len(endpoints.GroupList) == 0)
}

func TestGetApiDetailsFromOriginRemote(t *testing.T) {
	command := &model.Command{Service: "HWCloudCliTest", Operation: "CreateAppsV1NamespacedDeployment", IsMultipleVersion: true}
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
		assert.Contains(t, err.Error(), util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, "Get"))
	}
	system.OriginRepoUrl = tempOriginRepoUrl
}
