// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package cli

import (
	"fmt"
	"github.com/c-bata/go-prompt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
	"strings"
	"testing"
)

func TestParseServices(t *testing.T) {
	result := parseServices(map[string]interface{}{"products": "test"})
	assert.Nil(t, result)

	resultMap := map[string]interface{}{
		"products": []interface{}{
			map[string]interface{}{tagName: "test01", "productshort": "service01", "is_global": false, "has_data": true, "api_count": float64(1)},
			map[string]interface{}{tagName: "test02", "productshort": "service02", "is_global": true, "has_data": true, "api_count": float64(1)},
		},
	}
	expect := []meta.ServiceDefinition{
		{Service: prompt.Suggest{Text: "service01", Description: "test01"}, Category: util.NullString, IsGlobal: false},
		{Service: prompt.Suggest{Text: "service02", Description: "test02"}, Category: util.NullString, IsGlobal: true},
	}
	result = parseServices(resultMap)
	assert.ElementsMatch(t, expect, result)

	resultMap = map[string]interface{}{
		"products": []interface{}{
			map[string]interface{}{tagName: "test03",},
			map[string]interface{}{tagName: "test04", "productshort": "service03", "has_data": false},
			map[string]interface{}{"productshort": "service04", "has_data": true, "api_count": float64(1)},
			map[string]interface{}{"productshort": "service04", "has_data": true, "api_count": float64(0)},
		},
		"name": "test",
	}
	expect = []meta.ServiceDefinition{
		{Service: prompt.Suggest{Text: "service04", Description: "service04"}, Category: "test", IsGlobal: false},
	}
	result = parseServices(resultMap)
	assert.ElementsMatch(t, expect, result)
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
	except := []meta.ServiceDefinition{
		{Service: prompt.Suggest{Text: "ECS", Description: "Elastic Cloud Server"}, Category: "Compute", IsGlobal: false},
		{Service: prompt.Suggest{Text: "GACS", Description: "GPU-accelerated Cloud Server "}, Category: "Compute", IsGlobal: false},
		{Service: prompt.Suggest{Text: "IAM", Description: "Object Storage Service"}, Category: "Storage", IsGlobal: true},
		{Service: prompt.Suggest{Text: "ECS", Description: "Elastic Volume Service"}, Category: "Storage", IsGlobal: false}}
	assert.Equal(t, except, serviceDefinitions)
}

func TestParseAPIEVersions(t *testing.T) {
	versions := &meta.VersionDefinition{}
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
	_, err = parseAPIEVersions([]byte(data), &meta.VersionDefinition{})
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR,
		"The value of 'is_multiple_version' in the response body is not bool type.")))

	data = `{"count":2, "is_multiple_version":false}`
	_, err = parseAPIEVersions([]byte(data), &meta.VersionDefinition{})
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR,
		"Response body does not contain 'versions' field.")))

	data = `{"count":2, "is_multiple_version":false,"versions":123}`
	_, err = parseAPIEVersions([]byte(data), &meta.VersionDefinition{})
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR,
		"The value of 'versions' in the response body is not an array.")))

	versions = &meta.VersionDefinition{}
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

func TestParseOriginVersions(t *testing.T) {
	command := &model.Command{}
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

func TestParseAPIEEndpoints(t *testing.T) {
	endpointList := &meta.EndpointList{}
	_, err := parseAPIEEndpoints([]byte("\"id\":\"123\""), endpointList)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, "invalid character ':' after top-level value")))

	_, err = parseAPIEEndpoints([]byte("{\"id\":\"123\"}"), endpointList)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))

	_, err = parseAPIEEndpoints([]byte("{\"count\":120}"), endpointList)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))

	groupInfoStr := `{"groups": [{"region_id": "cn-test-1", "group_id": "test", "domain_urls": ["cli.cn-test-1.test.xx"]},
        {"region_id": "cn-test-2", "group_id": "test", "domain_urls": ["cli.cn-test-2.test.xx","cli.cn-test-3.test.xx"]}],"count": 120}`
	groupLen, err := parseAPIEEndpoints([]byte(groupInfoStr), endpointList)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, uint16(0x78), groupLen)
	assert.Len(t, endpointList.GroupList, 2)
	if len(endpointList.GroupList) == 2 {
		assert.Len(t, endpointList.GroupList[0].Endpoints, 1)
		if len(endpointList.GroupList[1].Endpoints) == 1 {
			assert.Equal(t, "cli.cn-test-1.test.xx", endpointList.GroupList[0].Endpoints[0])
		}
		assert.Len(t, endpointList.GroupList[1].Endpoints, 2)
		if len(endpointList.GroupList[1].Endpoints) == 2 {
			assert.Equal(t, "cli.cn-test-2.test.xx", endpointList.GroupList[1].Endpoints[0])
			assert.Equal(t, "cli.cn-test-3.test.xx", endpointList.GroupList[1].Endpoints[1])
		}
	}
}

func TestParseOriginEndpoints(t *testing.T) {
	endpointList := &meta.EndpointList{}
	err := parseOriginEndpoints([]byte("\"id\":\"123\""), endpointList)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, "invalid character ':' after top-level value")))

	_, err = parseAPIEEndpoints([]byte("{\"groups\":120}"), endpointList)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))

	groupInfoStr := `{"groups": [{"region_id": "cn-test-1", "group_id": "test", "domain_urls": ["cli.cn-test-1.test.xx"]},
        {"region_id": "cn-test-2", "group_id": "test", "domain_urls": ["cli.cn-test-2.test.xx"]}],"count": 120}`
	err = parseOriginEndpoints([]byte(groupInfoStr), endpointList)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, endpointList.GroupList, 2)
	if len(endpointList.GroupList) == 2 {
		assert.Len(t, endpointList.GroupList[0].Endpoints, 1)
		if len(endpointList.GroupList[0].Endpoints) == 1 {
			assert.Equal(t, "cli.cn-test-1.test.xx", endpointList.GroupList[0].Endpoints[0])
		}
		assert.Len(t, endpointList.GroupList[1].Endpoints, 1)
		if len(endpointList.GroupList[1].Endpoints) == 1 {
			assert.Equal(t, "cli.cn-test-2.test.xx", endpointList.GroupList[1].Endpoints[0])
		}
	}
}

func TestParseEndpoints(t *testing.T) {
	endpointGroupSlice := []interface{}{
		map[string]interface{}{
			"region_id":  "cn-test-1",
			"group_id":   "test",
			"domain_url": "cli.cn-test-1.test.xx",
		},
		map[string]interface{}{
			"region_id":   "cn-test-2",
			"group_id":    12,
			"domain_urls": []interface{}{"cli.cn-test-2.test.xx"},
		},
	}
	endpointList := &meta.EndpointList{}
	parseEndpoints(endpointGroupSlice, endpointList)
	assert.Len(t, endpointList.GroupList, 2)
	if len(endpointList.GroupList) == 2 {
		assert.Equal(t, "test", endpointList.GroupList[0].GroupId)
		assert.Equal(t, util.NullString, endpointList.GroupList[1].GroupId)
	}
	endpointGroupSlice = []interface{}{
		map[string]interface{}{
			"group_id":    "test",
			"domain_urls": []interface{}{"cli.cn-test-1.test.xx"},
		},
		map[string]interface{}{
			"region_id": "cn-test-2",
			"group_id":  "test",
		},
	}
	endpointList = &meta.EndpointList{}
	parseEndpoints(endpointGroupSlice, endpointList)
	assert.Len(t, endpointList.GroupList, 0)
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

func TestParseApiDetailsData(t *testing.T) {
	definition, err := parseApiDetailsData([]byte{'r'})
	assert.Nil(t, definition)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError,
		util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, "invalid character 'r' looking for beginning of value")))
}
