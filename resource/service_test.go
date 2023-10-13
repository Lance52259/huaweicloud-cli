// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package resource

import (
	"fmt"
	"github.com/c-bata/go-prompt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/system"
	"hwcloudcli/util"
	"testing"
)

func TestGetAllService(t *testing.T) {
	for _, offline := range []string{util.TrueStr, util.FalseStr} {
		common.SetMetadataPath(offline)
		services, err := GetAllServices(offline)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.NotEmpty(t, services)
	}
}

func TestGetOfflineServices(t *testing.T) {
	setOfflineModeForTest()
	util.RemovePath(common.GetServicesMetaPath(false))
	services, err := GetOfflineServices()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotEmpty(t, services)

	services, err = GetOfflineServices()
	assert.Nil(t, err)
	assert.NotEmpty(t, services)
	setOnlineModeForTest()
}

func TestLoadServicesFromOriginOffline(t *testing.T) {
	setOfflineModeForTest()
	fileName := common.GetServicesMetaPath(false)
	serviceDefinition, err := loadServicesFromOriginOffline(fileName)
	assert.Nil(t, err)
	assert.NotEmpty(t, serviceDefinition)
	setOnlineModeForTest()
}

func TestGetOnlineServices(t *testing.T) {
	setOnlineModeForTest()
	util.RemovePath(common.GetMetadataPath())
	err := util.MakeDirIfNotExist(common.MetadataPath)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	services, isLocalCache, err := GetOnlineServices()
	assert.True(t, len(services) > 0)
	assert.False(t, isLocalCache)
	assert.Nil(t, err)

	services, isLocalCache, err = GetOnlineServices()
	assert.True(t, len(services) > 0)
	assert.True(t, isLocalCache)
	assert.Nil(t, err)

	err = setCacheExpiredForTest(common.GetServicesMetaPath(false))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	services, isLocalCache, err = GetOnlineServices()
	assert.True(t, len(services) > 0)
	assert.False(t, isLocalCache)
	assert.Nil(t, err)

	tempOriginRepoUrl := system.OriginRepoUrl
	servicesUrl = "test"
	system.OriginRepoUrl = "test"
	err = setCacheExpiredForTest(common.GetServicesMetaPath(false))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	services, isLocalCache, err = GetOnlineServices()
	assert.True(t, len(services) > 0)
	assert.True(t, isLocalCache)
	assert.Nil(t, err)
	util.RemovePath(common.GetServicesMetaPath(false))

	servicesUrl = ApiExplorerDomain + "/v4/products?online_cli=true"
	system.OriginRepoUrl = tempOriginRepoUrl
}

func TestGetServicesFromRemote(t *testing.T) {
	services, err := GetServicesFromRemote()
	assert.Nil(t, err)
	assert.True(t, len(services) > 0)
}

func TestGetServicesFromOriginRemote(t *testing.T) {
	serviceDefinitions, err := getServicesFromOriginRemote()
	assert.Nil(t, err)
	assert.NotNil(t, serviceDefinitions)
}

func TestGetServicesFromAPIERemote(t *testing.T) {
	serviceDefinitions, err := getServicesFromAPIERemote()
	assert.Nil(t, err)
	assert.True(t, len(serviceDefinitions) > 0)
	servicesUrl = "testUrl"
	_, err = getServicesFromAPIERemote()
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR,
		util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString))))
	servicesUrl = ApiExplorerDomain + "/v4/products?online_cli=true"
}

func TestParseServicesDate(t *testing.T) {
	_, err := parseServicesDate([]byte("\"id\":\"123\""))
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, "invalid character ':' after top-level value")))

	_, err = parseServicesDate([]byte("{\"id\":\"123\"}"))
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_HAS_NO_SERVICE_ERROR)))

	responseBody := `{"groups":[
{"id":"123","name":"Compute","products":[
{"name":"Elastic Cloud Server","productshort":"ECS","has_data":true,"api_count":1,"is_global":false},
{"name":"test product","productshort":"TP","has_data":false,"api_count":0,"is_global":true},
{"name":"GPU-accelerated Cloud Server ","productshort":"GACS","has_data":true,"api_count":1,"is_global":false}]},
{"id":"abc","name":"Storage","products":[
{"name":"Object Storage Service","productshort":"IAM","has_data":true,"api_count":1,"is_global":true},
{"name":"Elastic Volume Service","productshort":"ECS","has_data":true,"api_count":1,"is_global":false}]}]}`
	serviceDefinitions, err := parseServicesDate([]byte(responseBody))
	assert.Nil(t, err)
	except := []ServiceDefinition{
		{Service: prompt.Suggest{Text: "ECS", Description: "Elastic Cloud Server"}, Category: "Compute", IsGlobal: false},
		{Service: prompt.Suggest{Text: "GACS", Description: "GPU-accelerated Cloud Server "}, Category: "Compute", IsGlobal: false},
		{Service: prompt.Suggest{Text: "IAM", Description: "Object Storage Service"}, Category: "Storage", IsGlobal: true},
		{Service: prompt.Suggest{Text: "ECS", Description: "Elastic Volume Service"}, Category: "Storage", IsGlobal: false}}
	assert.Equal(t, except, serviceDefinitions)
}

func TestParseServices(t *testing.T) {
	result := parseServices(map[string]interface{}{"products": "test"})
	assert.Nil(t, result)
	resultMap := map[string]interface{}{
		"products": []interface{}{
			map[string]interface{}{tagName: "test01", "productshort": "service01", "is_global": false, "has_data": true, "api_count": float64(1)},
			map[string]interface{}{tagName: "test02", "productshort": "service02", "is_global": true, "has_data": true, "api_count": float64(1)},
		},
	}
	expect := []ServiceDefinition{
		{Service: prompt.Suggest{Text: "service01", Description: "test01"}, Category: util.NullString, IsGlobal: false},
		{Service: prompt.Suggest{Text: "service02", Description: "test02"}, Category: util.NullString, IsGlobal: true},
	}
	result = parseServices(resultMap)
	assert.ElementsMatch(t, expect, result)

	resultMap = map[string]interface{}{
		"products": []interface{}{
			map[string]interface{}{tagName: "test03"},
			map[string]interface{}{tagName: "test04", "productshort": "service03", "has_data": false},
			map[string]interface{}{"productshort": "service04", "has_data": true, "api_count": float64(1)},
			map[string]interface{}{"productshort": "service04", "has_data": true, "api_count": float64(0)},
		},
		"name": "test",
	}
	expect = []ServiceDefinition{
		{Service: prompt.Suggest{Text: "service04", Description: "service04"}, Category: "test", IsGlobal: false},
	}
	result = parseServices(resultMap)
	assert.ElementsMatch(t, expect, result)
}
