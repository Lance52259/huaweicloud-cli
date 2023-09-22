// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package resource

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
	"regexp"
	"testing"
	"time"
)

func TestGetServiceEndpoints(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	for _, offline := range []string{util.TrueStr, util.FalseStr} {
		meta.SetMetadataPath(offline)
		ctx.Command.Conf.Configuration.Offline = offline
		endpointList, err := GetServiceEndpoints(ctx.Command)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.NotEmpty(t, endpointList.GroupList)
	}

	ctx.Command.Service = model.IamServer
	endpointList, err := GetServiceEndpoints(ctx.Command)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, endpointList.GroupList, 1)

	ctx.Command.Service = "xx"
	_, err = GetServiceEndpoints(ctx.Command)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
}

func TestGetOfflineEndpoints(t *testing.T) {
	setOfflineModeForTest()
	command := &model.Command{Service: "HWCloudCliTest"}
	util.RemovePath(meta.GetEndpointsMetaPath(command.Service, false))
	endpointList, err := GetOfflineEndpoints(command)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotEmpty(t, endpointList.GroupList)
	endpointList, err = GetOfflineEndpoints(command)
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

func TestIsEndpointListCorrect(t *testing.T) {
	fCache := meta.NewFileCache(meta.EndpointCacheType, "test", &meta.EndpointList{}, false)
	endpoints, flag := isEndpointListCorrect(fCache)
	assert.False(t, flag)

	fCache.Data = &meta.EndpointList{GroupList: []meta.EndpointDefinition{{Endpoints: []string{}}}}
	endpoints, flag = isEndpointListCorrect(fCache)
	assert.False(t, flag)

	fCache.Data = &meta.EndpointList{GroupList: []meta.EndpointDefinition{{Endpoint: "testEndpoint"}}}
	endpoints, flag = isEndpointListCorrect(fCache)
	assert.False(t, flag)

	fCache.Data = &meta.EndpointList{GroupList: []meta.EndpointDefinition{{Endpoints: []string{"testEndpoint"}}}}
	endpoints, flag = isEndpointListCorrect(fCache)
	assert.True(t, flag)
	assert.Len(t, endpoints.GroupList, 1)
	if len(endpoints.GroupList) == 1 {
		assert.Equal(t, meta.EndpointDefinition{Endpoints: []string{"testEndpoint"}}, endpoints.GroupList[0])
	}
}

func setExpiredCacheForTest(fileName string) error {
	dataByte, err := util.ReadFileWithLock(fileName)
	if err != nil {
		return err
	}
	afterModify := regexp.MustCompile("\"updateTime\": \\d+").ReplaceAllString(string(dataByte), "\"updateTime\": "+fmt.Sprint(time.Now().AddDate(0, -1, 0).Unix()))
	return util.WriteFileWithLock(fileName, []byte(afterModify))
}

func TestGetOnlineEndpoints(t *testing.T) {
	command := &model.Command{Service: model.IamServer, IsAutoComplete: true}
	fileName := meta.GetFullFileName(command.Service, meta.EndpointsCnFile)
	util.RemovePath(fileName)
	endpointList, isLocalCache, err := GetOnlineEndpoints(command)
	assert.Nil(t, err)
	assert.False(t, isLocalCache)
	assert.Len(t, endpointList.GroupList, 1)

	endpointList, isLocalCache, err = GetOnlineEndpoints(command)
	assert.Nil(t, err)
	assert.True(t, isLocalCache)

	err = setExpiredCacheForTest(fileName)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	endpointList, isLocalCache, err = GetOnlineEndpoints(command)
	assert.Nil(t, err)
	assert.False(t, isLocalCache)
	assert.Len(t, endpointList.GroupList, 1)

	endPointsUrlBak := endPointsUrl
	endPointsUrl = "test"
	originRepoUrlBak := system.OriginRepoUrl
	system.OriginRepoUrl = "test"
	err = setExpiredCacheForTest(fileName)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	endpointList, isLocalCache, err = GetOnlineEndpoints(command)
	assert.Nil(t, err)
	assert.True(t, isLocalCache)
	assert.Len(t, endpointList.GroupList, 1)

	endPointsUrl = endPointsUrlBak
	system.OriginRepoUrl = originRepoUrlBak
}

func TestGetEndpointsFromRemote(t *testing.T) {
	iamCommand := &model.Command{Service: model.IamServer}
	endpointList, err := GetEndpointsFromRemote(iamCommand)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, endpointList.GroupList, 1)

	iamCommand.Service = "xx"
	_, err = GetEndpointsFromRemote(iamCommand)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
}

func TestGetEndpointsFromOriginRemote(t *testing.T) {
	command := &model.Command{Service: "HWCloudCliTest"}
	endpoints, err := getEndpointsFromOriginRemote(command)
	assert.Nil(t, err)
	assert.True(t, len(endpoints.GroupList) > 0)
	command.Service = "testNotExistService"
	endpoints, err = getEndpointsFromOriginRemote(command)
	assert.NotNil(t, err)
	assert.True(t, len(endpoints.GroupList) == 0)
}

func TestGetEndpointsFromAPIERemote(t *testing.T) {
	command := &model.Command{Service: "HWCloudCliTest"}
	endpoints, err := getEndpointsFromAPIERemote(command)
	assert.Nil(t, err)
	assert.True(t, len(endpoints.GroupList) > 0)
	command.Service = "testNotExistService"
	endpoints, err = getEndpointsFromAPIERemote(command)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
	assert.True(t, len(endpoints.GroupList) == 0)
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
