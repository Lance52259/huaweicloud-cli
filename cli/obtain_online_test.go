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
	"regexp"
	"strings"
	"testing"
	"time"
)

func setOnlineModeForTest() {
	meta.SetMetadataPath(util.FalseStr)
}

func setOfflineModeForTest() {
	meta.SetMetadataPath(util.TrueStr)
}

func buildCommandForTest() (*model.Command, error) {
	ctx, err := prepareContextForTest(&config.Profile{AccessKeyId: "testak", SecretAccessKey: "testsk", Region: "cn-north-7"})
	if err != nil {
		return nil, err
	}
	return ctx.Command, nil
}

func TestGetAllService(t *testing.T) {
	for _, offline := range []string{util.TrueStr, util.FalseStr} {
		meta.SetMetadataPath(offline)
		services, err := getAllServices(offline)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.NotEmpty(t, services)
	}
}

func TestGetOnlineServices(t *testing.T) {
	setOnlineModeForTest()
	util.RemovePath(meta.GetMetadataPath())
	err := util.MakeDirIfNotExist(meta.MetadataPath)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	services, isLocalCache, err := getOnlineServices()
	assert.True(t, len(services) > 0)
	assert.False(t, isLocalCache)
	assert.Nil(t, err)

	services, isLocalCache, err = getOnlineServices()
	assert.True(t, len(services) > 0)
	assert.True(t, isLocalCache)
	assert.Nil(t, err)

	err = setCacheExpiredForTest(meta.GetServicesMetaPath(false))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	services, isLocalCache, err = getOnlineServices()
	assert.True(t, len(services) > 0)
	assert.False(t, isLocalCache)
	assert.Nil(t, err)

	servicesUrlBak := servicesUrl
	servicesUrl = "test"
	originRepoUrlBak := system.OriginRepoUrl
	system.OriginRepoUrl = "test"
	err = setCacheExpiredForTest(meta.GetServicesMetaPath(false))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	services, isLocalCache, err = getOnlineServices()
	assert.True(t, len(services) > 0)
	assert.True(t, isLocalCache)
	assert.Nil(t, err)
	util.RemovePath(meta.GetServicesMetaPath(false))

	servicesUrl = servicesUrlBak
	system.OriginRepoUrl = originRepoUrlBak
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
		operations, err := getServiceOperations(ctx.Command)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.NotNil(t, operations)
		assert.False(t, operations.IsMultiple)
	}
}

func TestGetOnlineOperations(t *testing.T) {
	setOnlineModeForTest()
	command := &model.Command{Service: "HWCloudCliTestTriple", Operation: "CreateComponent/v1", IsAutoComplete: false}
	fileName := meta.GetOperationsMetaPath(command.Service, false)
	util.RemovePath(fileName)
	operations, isLocalCache, err := getOnlineOperations(command)
	assert.Nil(t, err)
	assert.NotEmpty(t, operations)
	assert.False(t, isLocalCache)

	operations, isLocalCache, err = getOnlineOperations(command)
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
	operations, isLocalCache, err = getOnlineOperations(command)
	assert.Nil(t, err)
	assert.NotEmpty(t, operations)
	assert.True(t, isLocalCache)

	util.RemovePath(fileName)
	apiListUrl = apiListUrlBak
	system.OriginRepoUrl = originRepoUrlBak
}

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
		endpointList, err := getServiceEndpoints(ctx.Command)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.NotEmpty(t, endpointList.GroupList)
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

func TestGetOnlineEndpoints(t *testing.T) {
	command := &model.Command{Service: model.IamServer, IsAutoComplete: true}
	fileName := meta.GetFullFileName(command.Service, meta.EndpointsCnFile)
	util.RemovePath(fileName)
	endpointList, isLocalCache, err := getOnlineEndpoints(command)
	assert.Nil(t, err)
	assert.False(t, isLocalCache)
	assert.Len(t, endpointList.GroupList, 1)

	endpointList, isLocalCache, err = getOnlineEndpoints(command)
	assert.Nil(t, err)
	assert.True(t, isLocalCache)

	err = setExpiredCacheForTest(fileName)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	endpointList, isLocalCache, err = getOnlineEndpoints(command)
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
	endpointList, isLocalCache, err = getOnlineEndpoints(command)
	assert.Nil(t, err)
	assert.True(t, isLocalCache)
	assert.Len(t, endpointList.GroupList, 1)

	endPointsUrl = endPointsUrlBak
	system.OriginRepoUrl = originRepoUrlBak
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
		meta.SetMetadataPath(offline)
		ctx.Command.Conf.Configuration.Offline = offline
		apiDefinition, err := getApiDetails(ctx.Command)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.NotEmpty(t, apiDefinition.Params)
	}
}

func TestGetApiDetailsFromRemote(t *testing.T) {
	command := &model.Command{Service: "HWCloudCliTest", Operation: "ImportApiIntoApiGroup/v1", IsMultipleVersion: true}
	result, err := getApiDetailsFromRemote(command, strings.Split(command.Operation, util.RefSeparator))
	assert.Nil(t, err)
	assert.Len(t, result.Params, 11)
	assert.Equal(t, "测试自定义复杂body体参数组合", result.Description)
	assert.Equal(t, ":8443/HWCloudCliTest/v1/apigw/openapi", result.Request.Path)
	assert.Empty(t, result.Request.HostList)
}

func TestGetServicesFromRemote(t *testing.T) {
	services, err := getServicesFromRemote()
	assert.Nil(t, err)
	assert.True(t, len(services) > 0)
}

func TestGetServiceRegions(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = "HWCloudCliTest"
	regions, err := getServiceRegions(ctx.Command)
	assert.Nil(t, err)
	assert.NotNil(t, regions)
}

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

func TestGetVersionsAndOperationsFromRemote(t *testing.T) {
	command := &model.Command{Service: "HWCloudCliTestTriple", IsMultipleVersion: false}
	operations, err := getVersionsAndOperationsFromRemote(command)
	assert.Nil(t, err)
	assert.True(t, len(operations.ApiList) > 0)
	assert.False(t, operations.IsMultiple)
	command.Service = "HWCloudCliTest"
	operations, err = getVersionsAndOperationsFromRemote(command)
	assert.Nil(t, err)
	assert.True(t, len(operations.ApiList) > 0)
	assert.True(t, operations.IsMultiple)
}

func TestGetEndpointList(t *testing.T) {
	ctx, err := prepareContextForTest(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = model.IamServer
	endpointList, err := getServiceEndpoints(ctx.Command)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, endpointList.GroupList, 1)

	ctx.Command.Service = "xx"
	_, err = getServiceEndpoints(ctx.Command)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
}

func TestGetEndpointsFromRemote(t *testing.T) {
	iamCommand := &model.Command{Service: model.IamServer}
	endpointList, err := getEndpointsFromRemote(iamCommand)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, endpointList.GroupList, 1)

	iamCommand.Service = "xx"
	_, err = getEndpointsFromRemote(iamCommand)
	util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
}

func TestGetRegionsFromEndpoints(t *testing.T) {
	endpoints := &meta.EndpointList{}
	regions := getRegionsFromEndpoints(endpoints)
	assert.True(t, len(regions) == 0)
	endpoints.GroupList = []meta.EndpointDefinition{
		{Region: "test1", GroupId: "testGroupId1", Endpoints: []string{"test1.endpoint.xx"}},
		{Region: "test1", GroupId: "testGroupId2", Endpoints: []string{"test2.endpoint.xx"}},
		{Region: "test2", GroupId: "testGroupId2", Endpoints: []string{"test3.endpoint.xx"}},
	}
	regions = getRegionsFromEndpoints(endpoints)
	assert.Len(t, regions, 2)
}

func TestGetServicesFromAPIERemote(t *testing.T) {
	serviceDefinitions, err := getServicesFromAPIERemote()
	assert.Nil(t, err)
	assert.True(t, len(serviceDefinitions) > 0)
	servicesUrl = "testUrl"
	_, err = getServicesFromAPIERemote()
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR,
		util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString))))
	servicesUrl = apiExplorerDomain + "/v4/products?online_cli=true"
}

func TestGetVersionsFromAPIERemote(t *testing.T) {
	command := &model.Command{Service: "HWCloudCliTest"}
	versions, err := getVersionsFromAPIERemote(command)
	assert.Nil(t, err)
	assert.True(t, len(versions) > 0)
	assert.True(t, command.IsMultipleVersion)
	versionListUrl = "testUrl"
	_, err = getVersionsFromAPIERemote(command)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR,
		util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString))))
	versionListUrl = apiExplorerDomain + "/v2/versions"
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

func TestGetOperationsFromAPIE(t *testing.T) {
	command := &model.Command{Service: "HWCloudCliTest", IsMultipleVersion: false}
	_, err := getOperationsFromAPIE(command, apiListUrl+"?product_short=hwcloudclitest&offset=0&limit=100&info_version=v3")
	// apie接口暂不稳定
	if err != nil {
		util.EqualError(t, err, "[APIE_ERROR]获取API列表失败:API response body: {\"error_code\":\"APIEXPLORER.1041\",\"error_msg\":\"资源不存在\"}")
	}
	operations, err := getOperationsFromAPIE(command, apiListUrl+"?product_short=hwcloudclitest&offset=0&limit=100")
	assert.Nil(t, err)
	assert.True(t, len(operations) > 0)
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

func TestGetApiDetailFromAPIERemote(t *testing.T) {
	command := &model.Command{Service: "HWCloudCliTestTriple", Operation: "StartInstance/v1"}
	apiDetails, err := getApiDetailFromAPIERemote(command, strings.Split(command.Operation, util.RefSeparator))
	assert.Nil(t, err)
	assert.Empty(t, apiDetails.Request.HostList)
	assert.NotEmpty(t, apiDetails.Request.Path)
}

func setCacheExpiredForTest(fileName string) error {
	dataByte, err := util.ReadFileWithLock(fileName)
	if err != nil {
		return err
	}
	afterModify := regexp.MustCompile("\"updateTime\": \\d+").ReplaceAllString(string(dataByte), "\"updateTime\": "+fmt.Sprint(time.Now().AddDate(0, -1, 0).Unix()))
	return util.WriteFileWithLock(fileName, []byte(afterModify))
}

func TestIsOffline(t *testing.T) {
	cmd := &model.Command{}
	assert.False(t, isOffline(cmd))
	c, err := config.CreateConfiguration()
	assert.Nil(t, err)
	cmd.Conf=&config.Conf{Configuration:c}
	assert.False(t, isOffline(cmd))
	c.Offline=util.TrueStr
	assert.True(t, isOffline(cmd))
}
