// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "bytes"
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net/http"
    "testing"
)

func buildCommandForTest() *Command {
    profile := &config.Profile{AccessKeyId: "testak", SecretAccessKey: "testsk", Region: "cn-north-7"}
    return &Command{customProfile: profile}
}
func TestGetAllService(t *testing.T) {
    services, _, err := getAllService(false)
    assert.NotNil(t, services)
    assert.Nil(t, err)
}

func TestGetServiceOperations(t *testing.T) {
    testCommand := buildCommandForTest()
    testCommand.service = "HWCloudCliTest"
    result, _, err := getServiceOperations(testCommand)
    assert.NotNil(t, result)
    assert.Nil(t, err)
}

func TestGetApiDetailsFromRemote(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", operation: "ImportApiIntoApiGroup/v1", isMultiple: true}
    result, err := getApiDetailsFromRemote(command, []string{"ImportApiIntoApiGroup", "v1"})
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, result.Params, 11)
    assert.Equal(t, "测试自定义复杂body体参数组合", result.Description)
    assert.Equal(t, ":8443/HWCloudCliTest/v1/apigw/openapi", result.Request.Path)
    assert.Equal(t, util.NullString, result.Request.Host)
}

func TestGetProductTemplate(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance/v1", isAutoComplete: false}
    definition, err := getProductTemplate(command)
    assert.Nil(t, err)
    assert.NotNil(t, definition)
}

func TestGetNonMultipleOperationsFromAPIERemote(t *testing.T) {
    testCommand := buildCommandForTest()
    testCommand.service = "HWCloudCliTestTriple"
    operations, err := getNonMultipleOperationsFromAPIERemote(testCommand)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.True(t, len(operations.ApiList) > 0)
}

func TestGetMultipleOperationsFromAPIERemote(t *testing.T) {
    command := buildCommandForTest()
    command.service = "HWCloudCliTest"
    versionList, _, err := getServiceVersions(command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    command.serviceVersions = versionList
    command.isMultiple = versionList.IsMultiple
    operations, err := getMultipleOperationsFromAPIERemote(command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.True(t, len(operations.ApiList) > 0)
}

func TestGetServiceVersions(t *testing.T) {
    command := buildCommandForTest()
    command.service = "HWCloudCliTest"
    versionList, _, err := getServiceVersions(command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.True(t, versionList.IsMultiple)
    assert.True(t, len(versionList.VersionList) > 0)
    command.service = "HWCloudCliTestTriple"
    versionList, _, err = getServiceVersions(command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.False(t, versionList.IsMultiple)
    assert.True(t, len(versionList.VersionList) == 0)
}

func TestGetServicesFromRemote(t *testing.T) {
    services, err := getServicesFromRemote()
    assert.Nil(t, err)
    assert.True(t, len(services) > 0)
}

func TestGetServiceRegions(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", isAutoComplete: false}
    regions, err := getServiceRegions(command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.NotNil(t, regions)
}

func TestGetVersionsFromRemote(t *testing.T) {
    testCommand := buildCommandForTest()
    testCommand.service = "HWCloudCliTest"
    versionList, err := getVersionsFromRemote(testCommand)
    assert.Nil(t, err)
    assert.True(t, len(versionList.VersionList) > 0)
}

func TestCheckOriginFileShaValue(t *testing.T) {
    versionsUrl := fmt.Sprintf("%slatest/metaOrigin/template/%s/%s", originRepoUrl, getServiceName(iamServer), meta.VersionsOriginCnFile)
    err := checkOriginFileShaValue([]byte("123"), versionsUrl+ShaSuffix)
    assert.NotNil(t, err)
    request, err := http.NewRequest(util.GetMethod, versionsUrl, bytes.NewBuffer([]byte(util.NullString)))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    request.Header.Add(util.XLanguage, util.RequestHeaderCn)
    responseBodyBytes, err := sendRequestAndParse(request, meta.VersionCacheType)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = checkOriginFileShaValue(responseBodyBytes, versionsUrl+ShaSuffix)
    assert.Nil(t, err)
}

func TestGetServicesFromAPIERemote(t *testing.T) {
    serviceDefinitions, err := getServicesFromAPIERemote(config.ServicesUrl)
    assert.Nil(t, err)
    assert.True(t, len(serviceDefinitions) > 0)
    _, err = getServicesFromAPIERemote(config.VersionListUrl)
    assert.NotNil(t, err)
}

func TestGetVersionsFromAPIERemote(t *testing.T) {
    command := &Command{service: "HWCloudCliTest"}
    versions, err := getVersionsFromAPIERemote(command, config.VersionListUrl)
    assert.Nil(t, err)
    assert.True(t, len(versions.VersionList) > 0)
    assert.True(t, versions.IsMultiple)
    _, err = getVersionsFromAPIERemote(command, config.ServicesUrl)
    assert.NotNil(t, err)
}

func TestGetVersionsFromOriginRemote(t *testing.T) {
    command := &Command{service: "HWCloudCliTest"}
    versions, err := getVersionsFromOriginRemote(command)
    assert.Nil(t, err)
    assert.True(t, versions.IsMultiple)
    assert.True(t, len(versions.VersionList) > 0)
    command.service = "test"
    versions, err = getVersionsFromOriginRemote(command)
    assert.NotNil(t, err)
}

func TestGetOperationsFromRemote(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", isMultiple: false}
    nonMultipleOperations, err := getOperationsFromRemote(command)
    assert.Nil(t, err)
    assert.True(t, len(nonMultipleOperations.ApiList) > 0)
    versions, _, err := getServiceVersions(command)
    assert.Nil(t, err)
    assert.True(t, len(versions.VersionList) > 0)
    assert.True(t, versions.IsMultiple)
    command.isMultiple = versions.IsMultiple
    command.serviceVersions = versions
    multipleOperations, err := getOperationsFromRemote(command)
    assert.Nil(t, err)
    assert.True(t, len(multipleOperations.ApiList) > 0)
}

func TestGetOperationsFromAPIE(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", isMultiple: false}
    operations, err := getOperationsFromAPIE(command, config.ApiListUrl, "productshort=hwcloudclitest&offset=0&limit=100&info_version=v3")
    assert.Nil(t, err)
    assert.True(t, len(operations) > 0)
    operations, err = getOperationsFromAPIE(command, config.ApiListUrl, "productshort=hwcloudclitest&offset=0&limit=100")
    assert.Nil(t, err)
    assert.True(t, len(operations) > 0)
}

func TestGetNonMultipleOperationsFromOriginRemote(t *testing.T) {
    command := &Command{service: iamServer, isMultiple: false}
    operations, err := getNonMultipleOperationsFromOriginRemote(command)
    assert.Nil(t, err)
    assert.True(t, len(operations.ApiList) > 0)
}

func TestGetMultipleOperationsFromOriginRemote(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", isMultiple: false}
    versions, _, err := getServiceVersions(command)
    assert.Nil(t, err)
    assert.True(t, len(versions.VersionList) > 0)
    assert.True(t, versions.IsMultiple)
    command.isMultiple = versions.IsMultiple
    command.serviceVersions = versions
    operations, err := getMultipleOperationsFromOriginRemote(command)
    assert.Nil(t, err)
    assert.True(t, len(operations.ApiList) > 0)
}

func TestGetOperationsFromOrigin(t *testing.T) {
    operations, err := getOperationsFromOrigin(iamServer, meta.ApiListOriginCnFile)
    assert.Nil(t, err)
    assert.True(t, len(operations) > 0)
    operations, err = getOperationsFromOrigin(iamServer, "apis_v00_origin_cn.json")
    assert.NotNil(t, err)
    assert.Nil(t, operations)
}

func TestGetApiDetailFromAPIERemote(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance"}
    apiDetails, err := getApiDetailFromAPIERemote(command, []string{"CreateDCSInstance", "v1"})
    assert.Nil(t, err)
    assert.Equal(t, util.NullString, apiDetails.Request.Host)
}

func TestGetApiDetailsFromOriginRemote(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance", isMultiple: true}
    apiDetails, err := getApiDetailsFromOriginRemote(command, []string{"CreateDCSInstance", "v1"})
    assert.Nil(t, err)
    assert.Equal(t, util.NullString, apiDetails.Request.Host)
    _, err = getApiDetailsFromOriginRemote(command, []string{"CreateDCSInstance"})
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NO_API_VERSION_ERROR)))
}

func TestGetEndpointsFromAPIERemote(t *testing.T) {
    command := &Command{service: "HWCloudCliTest"}
    endpoints, err := getEndpointsFromAPIERemote(command)
    assert.Nil(t, err)
    assert.True(t, len(endpoints.GroupList) > 0)
    command.service = "test"
    endpoints, err = getEndpointsFromAPIERemote(command)
    assert.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
    assert.True(t, len(endpoints.GroupList) == 0)
}

func TestGetEndpointsFromOriginRemote(t *testing.T) {
    command := &Command{service: "HWCloudCliTest"}
    endpoints, err := getEndpointsFromOriginRemote(command)
    assert.Nil(t, err)
    assert.True(t, len(endpoints.GroupList) > 0)
    command.service = "test"
    endpoints, err = getEndpointsFromOriginRemote(command)
    assert.NotNil(t, err)
    assert.True(t, len(endpoints.GroupList) == 0)
}

func TestGetEndpointList(t *testing.T) {
    iamCommand := &Command{service: iamServer}
    endpointList, _, err := getServiceEndpoints(iamCommand)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, endpointList.GroupList, 2)

    iamCommand.service = "xx"
    _, _, err = getServiceEndpoints(iamCommand)
    assert.NotNil(t, err)
}

func TestGetEndpointsFromRemote(t *testing.T) {
    iamCommand := &Command{service: iamServer}
    endpointList, err := getEndpointsFromRemote(iamCommand)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, endpointList.GroupList, 2)
    assert.Len(t, endpointList.GroupList, 2)
    assert.Len(t, endpointList.GroupList, 2)

    iamCommand.service = "xx"
    _, err = getEndpointsFromRemote(iamCommand)
    assert.NotNil(t, err)
}

func TestGetServicesFromOriginRemote(t *testing.T) {
    serviceDefinitions, err := getServicesFromOriginRemote()
    assert.Nil(t, err)
    assert.NotNil(t, serviceDefinitions)
}

func TestGetRegionsFromEndpoints(t *testing.T) {
    endpoints := &meta.EndpointList{}
    regions := getRegionsFromEndpoints(endpoints)
    assert.True(t, len(regions) == 0)
    endpoints.GroupList = []meta.EndpointDefinition{
        {Region: "aa", GroupId: "xx", Endpoint: "aa.xx.com"},
        {Region: "aa", GroupId: "xxx", Endpoint: "aaa.xx.com"},
        {Region: "bb", GroupId: "xxx", Endpoint: "bb.xx.com"},
    }
    regions = getRegionsFromEndpoints(endpoints)
    assert.Len(t, regions, 2)
}
