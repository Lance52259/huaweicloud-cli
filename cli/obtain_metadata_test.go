// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "bytes"
    "errors"
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net/http"
    "os"
    "regexp"
    "strings"
    "testing"
    "time"
)

var getApiDetail = map[string]func(*Command) (*meta.ApiDefinition, error){
    "online":  getOnlineApiDetails,
    "offline": getOfflineApiDetails,
}

func setOnlineModeForTest() {
    util.Offline = util.FalseStr
    meta.SetMetadataPath()
}

func setOfflineModeForTest() {
    util.Offline = util.TrueStr
    meta.SetMetadataPath()
}

func buildCommandForTest() *Command {
    profile := &config.Profile{AccessKeyId: "testak", SecretAccessKey: "testsk", Region: "cn-north-7"}
    return &Command{customProfile: profile}
}

func TestGetAllService(t *testing.T) {
    for _, offline := range []string{util.TrueStr, util.FalseStr} {
        util.Offline = offline
        meta.SetMetadataPath()
        services, err := getAllServices()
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

    servicesUrl := config.ServicesUrl
    config.ServicesUrl = "test"
    servicesUrlBak := config.ServicesUrlBackup
    config.ServicesUrlBackup = "testbak"
    repoUrl := originRepoUrl
    originRepoUrl = "test"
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
    _, _, err = getOnlineServices()
    util.EqualError(t, err, "[OPENAPI_ERROR]Get \"testbak\": unsupported protocol scheme \"\"")

    config.ServicesUrl = servicesUrl
    config.ServicesUrlBackup = servicesUrlBak
    originRepoUrl = repoUrl
}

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

func TestGetServiceOperations(t *testing.T) {
    testCommand := buildCommandForTest()
    testCommand.service = "HWCloudCliTest"
    for _, offline := range []string{util.TrueStr, util.FalseStr} {
        util.Offline = offline
        meta.SetMetadataPath()
        operations, err := getServiceOperations(testCommand)
        assert.Nil(t, err)
        if err != nil {
            return
        }
        assert.NotNil(t, operations)
    }
}

func TestGetOnlineOperations(t *testing.T) {
    setOnlineModeForTest()
    util.RemovePath(meta.GetOperationsMetaPath("HWCloudCliTest", false))
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance/v1", isAutoComplete: false}
    fileName := meta.GetOperationsMetaPath(command.service, false)
    operations, isLocalCache, err := getOnlineOperations(command)
    assert.Nil(t, err)
    assert.NotEmpty(t, operations)
    assert.False(t, isLocalCache)
    defer util.RemovePath(meta.GetTemplateMetaPath())

    operations, isLocalCache, err = getOnlineOperations(command)
    assert.Nil(t, err)
    assert.NotEmpty(t, operations)
    assert.True(t, isLocalCache)

    err = setCacheExpiredForTest(fileName)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    apiListUrl := config.ApiListUrl
    config.ApiListUrl = "test"
    apiListUrlBak := config.ApiListUrlBackup
    config.ApiListUrlBackup = "testbak"
    repoUrl := originRepoUrl
    originRepoUrl = "test"
    operations, isLocalCache, err = getOnlineOperations(command)
    assert.Nil(t, err)
    assert.NotEmpty(t, operations)
    assert.True(t, isLocalCache)

    util.RemovePath(fileName)
    _, _, err = getOnlineOperations(command)
    assert.Contains(t, err.Error(), "unsupported protocol scheme ")

    config.ApiListUrl = apiListUrl
    config.ApiListUrlBackup = apiListUrlBak
    originRepoUrl = repoUrl
}

func TestGetOperationsFromRemote(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", isMultiple: false}
    var versions []string
    operations, err := getOperationsFromRemote(command, versions)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.NotEmpty(t, operations.ApiList)

    command.isMultiple = true
    versions = []string{"v3"}
    operations, err = getOperationsFromRemote(command, versions)
    assert.NotNil(t, err)
    assert.Empty(t, operations.ApiList)

    command.service = "HWCloudCliTest"
    versions = []string{"v2", ""}
    operations, err = getOperationsFromRemote(command, versions)
    assert.Nil(t, err)
    assert.NotEmpty(t, operations.ApiList)
}

func TestGetOfflineOperations(t *testing.T) {
    setOfflineModeForTest()
    command := &Command{service: "HWCloudCliTestTriple"}
    util.RemovePath(meta.GetOperationsMetaPath(command.service, false))
    operations, err := getOfflineOperations(command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.NotEmpty(t, operations)

    command.service = "HWCloudCliTest"
    operations, err = getOfflineOperations(command)
    assert.Nil(t, err)
    assert.NotEmpty(t, operations)
    setOnlineModeForTest()
}

func TestLoadVersionsFromOriginOffline(t *testing.T) {
    setOfflineModeForTest()
    command := &Command{service: "HWCloudCliTest"}
    versions, err := loadVersionsFromOriginOffline(command)
    assert.Nil(t, err)
    assert.NotEmpty(t, versions)
    setOnlineModeForTest()
}

func TestLoadNonMultipleOperationsFromOriginOffline(t *testing.T) {
    setOfflineModeForTest()
    command := &Command{service: "HWCloudCliTestTriple"}
    versions, err := loadNonMultiOperationsFromOriginOffline(command)
    assert.Nil(t, err)
    assert.NotEmpty(t, versions)
    setOnlineModeForTest()
}

func TestLoadMultiOperationsFromOriginOffline(t *testing.T) {
    setOfflineModeForTest()
    command := &Command{service: "HWCloudCliTest"}
    operations, err := loadMultiOperationsFromOriginOffline(command, []string{"", "v1", "v2"})
    assert.Nil(t, err)
    assert.NotEmpty(t, operations.ApiList)
    setOnlineModeForTest()
}

func TestGetServiceEndpoints(t *testing.T) {
    command := &Command{service: "HWCloudCliTest"}
    for _, offline := range []string{util.TrueStr, util.FalseStr} {
        util.Offline = offline
        meta.SetMetadataPath()
        endpointList, err := getServiceEndpoints(command)
        assert.Nil(t, err)
        if err != nil {
            return
        }
        assert.NotEmpty(t, endpointList.GroupList)
    }
}

func TestGetOnlineEndpoints(t *testing.T) {
    util.RemovePath(meta.TemplatePath)
    command := &Command{service: iamServer, isAutoComplete: true}
    endpointList, isLocalCache, err := getOnlineEndpoints(command)
    assert.Nil(t, err)
    assert.False(t, isLocalCache)
    assert.Len(t, endpointList.GroupList, 2)
    defer util.RemovePath(meta.GetTemplateMetaPath())

    endpointList, isLocalCache, err = getOnlineEndpoints(command)
    assert.Nil(t, err)
    assert.True(t, isLocalCache)

    fileName := meta.GetFullFileName(command.service, meta.EndpointsCnFile)
    err = setCacheExpiredForTest(meta.GetFullFileName(command.service, meta.EndpointsCnFile))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    endpointList, isLocalCache, err = getOnlineEndpoints(command)
    assert.Nil(t, err)
    assert.False(t, isLocalCache)
    assert.Len(t, endpointList.GroupList, 2)

    endPointsUrl := config.EndPointsUrl
    config.EndPointsUrl = "test"
    endPointsUrlBak := config.EndPointsUrlBackup
    config.EndPointsUrlBackup = "testbak"
    repoUrl := originRepoUrl
    originRepoUrl = "test"
    err = setCacheExpiredForTest(fileName)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    endpointList, isLocalCache, err = getOnlineEndpoints(command)
    assert.Nil(t, err)
    assert.True(t, isLocalCache)
    assert.Len(t, endpointList.GroupList, 2)

    command.service = "xxx"
    _, _, err = getOnlineEndpoints(command)
    assert.Contains(t, err.Error(), "unsupported protocol scheme")

    config.EndPointsUrl = endPointsUrl
    config.EndPointsUrlBackup = endPointsUrlBak
    originRepoUrl = repoUrl
}

func TestGetOfflineEndpoints(t *testing.T) {
    setOfflineModeForTest()
    command := &Command{service: "HWCloudCliTest"}
    util.RemovePath(meta.GetEndpointsMetaPath(command.service, false))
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
    command := &Command{service: "HWCloudCliTest"}
    endpointList, err := loadEndpointsFromOriginOffline(command)
    assert.Nil(t, err)
    assert.NotEmpty(t, endpointList.GroupList)
    setOnlineModeForTest()
}

func TestGetApiDetails(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance/v2", isMultiple: true}
    for _, offline := range []string{util.TrueStr, util.FalseStr} {
        util.Offline = offline
        meta.SetMetadataPath()
        apiDefinition, err := getApiDetails(command)
        assert.Nil(t, err)
        if err != nil {
            return
        }
        assert.NotEmpty(t, apiDefinition.Params)
    }
}

func TestGetOfflineOrOnlineApiDetails(t *testing.T) {
    for _, v := range []string{"offline", "online"} {
        if strings.EqualFold(v, "offline") {
            setOfflineModeForTest()
        } else {
            setOnlineModeForTest()
        }
        if oper, ok := getApiDetail[v]; ok {
            command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance/v2", isMultiple: true}
            operation := strings.Split(command.operation, util.RefSeparator)
            util.RemovePath(meta.GetFullFileName(command.service, fmt.Sprintf("%s_%s_%s.yaml", operation[0], strings.ReplaceAll(operation[1], config.Colon, atSign), getLangFormHeaderLang())))

            apiDefinition, err := oper(command)
            assert.Nil(t, err)
            if err != nil {
                return
            }
            assert.NotEmpty(t, apiDefinition.Params)
            apiDefinition, err = oper(command)
            assert.Nil(t, err)
            assert.NotEmpty(t, apiDefinition.Params)
        }
    }
}

func TestLoadApiDetailsFromOriginOffline(t *testing.T) {
    setOfflineModeForTest()
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance/v2", isMultiple: true}
    operation := strings.Split(command.operation, util.RefSeparator)
    apiDefinition, err := loadApiDetailsFromOriginOffline(command, operation)
    assert.Nil(t, err)
    assert.NotEmpty(t, apiDefinition.Params)
}

func TestGetApiDetailsFromRemote(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", operation: "ImportApiIntoApiGroup/v1", isMultiple: true}
    result, err := getApiDetailsFromRemote(command, strings.Split(command.operation, util.RefSeparator))
    assert.Nil(t, err)
    assert.Len(t, result.Params, 11)
    assert.Equal(t, "测试自定义复杂body体参数组合", result.Description)
    assert.Equal(t, ":8443/HWCloudCliTest/v1/apigw/openapi", result.Request.Path)
    assert.Equal(t, util.NullString, result.Request.Host)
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
    assert.NotNil(t, regions)
}

func TestGetVersionsFromRemote(t *testing.T) {
    testCommand := buildCommandForTest()
    testCommand.service = "HWCloudCliTest"
    versions, err := getVersionsFromRemote(testCommand)
    assert.Nil(t, err)
    assert.True(t, len(versions) > 0)
    assert.True(t, testCommand.isMultiple)
}

func TestGetVersionsAndOperationsFromRemote(t *testing.T) {
    command := &Command{service: "HWCloudCliTestTriple", isMultiple: false}
    operations, err := getVersionsAndOperationsFromRemote(command)
    assert.Nil(t, err)
    assert.True(t, len(operations.ApiList) > 0)
    assert.False(t, operations.IsMultiple)
    command.service = "HWCloudCliTest"
    operations, err = getVersionsAndOperationsFromRemote(command)
    assert.Nil(t, err)
    assert.True(t, len(operations.ApiList) > 0)
    assert.True(t, operations.IsMultiple)
}

func TestGetEndpointList(t *testing.T) {
    iamCommand := &Command{service: iamServer}
    endpointList, err := getServiceEndpoints(iamCommand)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, endpointList.GroupList, 2)

    iamCommand.service = "xx"
    _, err = getServiceEndpoints(iamCommand)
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
    assert.True(t, len(versions) > 0)
    assert.True(t, command.isMultiple)
    _, err = getVersionsFromAPIERemote(command, config.ServicesUrl)
    assert.NotNil(t, err)
}

func TestGetNonMultipleOperationsFromAPIERemote(t *testing.T) {
    testCommand := buildCommandForTest()
    testCommand.service = "HWCloudCliTestTriple"
    operations, err := getNonMultipleOperationsFromAPIERemote(testCommand)
    assert.Nil(t, err)
    assert.True(t, len(operations.ApiList) > 0)
}

func TestGetMultipleOperationsFromAPIERemote(t *testing.T) {
    command := buildCommandForTest()
    command.service = "HWCloudCliTest"
    operations, err := getMultipleOperationsFromAPIERemote(command, []string{"v1", "v2"})
    assert.Nil(t, err)
    assert.True(t, len(operations.ApiList) > 0)
}

func TestGetOperationsFromAPIE(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", isMultiple: false}
    _, err := getOperationsFromAPIE(command, config.ApiListUrl, "product_short=hwcloudclitest&offset=0&limit=100&info_version=v3")
    // apie接口暂不稳定
    if err != nil {
        util.EqualError(t, err, "[APIE_ERROR]获取API列表失败:{\"error_code\":\"APIEXPLORER.1041\",\"error_msg\":\"资源不存在\"}")
    }
    operations, err := getOperationsFromAPIE(command, config.ApiListUrl, "product_short=hwcloudclitest&offset=0&limit=100")
    assert.Nil(t, err)
    assert.True(t, len(operations) > 0)
}

func TestGetEndpointsFromAPIERemote(t *testing.T) {
    command := &Command{service: "HWCloudCliTest"}
    endpoints, err := getEndpointsFromAPIERemote(command)
    assert.Nil(t, err)
    assert.True(t, len(endpoints.GroupList) > 0)
    command.service = "test"
    endpoints, err = getEndpointsFromAPIERemote(command)
    util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
    assert.True(t, len(endpoints.GroupList) == 0)
}

func TestGetApiDetailFromAPIERemote(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", operation: "ImportApiIntoApiGroup/v1"}
    apiDetails, err := getApiDetailFromAPIERemote(command, strings.Split(command.operation, util.RefSeparator))
    assert.Nil(t, err)
    assert.Equal(t, util.NullString, apiDetails.Request.Host)
    assert.NotEmpty(t, apiDetails.Request.Path)
}

func TestGetServicesFromOriginRemote(t *testing.T) {
    serviceDefinitions, err := getServicesFromOriginRemote()
    assert.Nil(t, err)
    assert.NotNil(t, serviceDefinitions)
}

func TestGetVersionsFromOriginRemote(t *testing.T) {
    command := &Command{service: "HWCloudCliTest"}
    versions, err := getVersionsFromOriginRemote(command)
    assert.Nil(t, err)
    assert.True(t, command.isMultiple)
    assert.True(t, len(versions) > 0)
    command.service = "test"
    versions, err = getVersionsFromOriginRemote(command)
    assert.NotNil(t, err)
}

func TestGetNonMultipleOperationsFromOriginRemote(t *testing.T) {
    command := &Command{service: iamServer, isMultiple: false}
    operations, err := getNonMultipleOperationsFromOriginRemote(command)
    assert.Nil(t, err)
    assert.True(t, len(operations.ApiList) > 0)
}

func TestGetMultipleOperationsFromOriginRemote(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", isMultiple: false}
    versions, err := getVersionsFromRemote(command)
    assert.Nil(t, err)
    assert.True(t, len(versions) > 0)
    assert.True(t, command.isMultiple)
    operations, err := getMultipleOperationsFromOriginRemote(command, versions)
    assert.Nil(t, err)
    assert.True(t, len(operations.ApiList) > 0)
}

func TestGetOriginFileAndCheckSha(t *testing.T) {
    operationsUrl := fmt.Sprintf("%slatest/%s/template/%s/%s", originRepoUrl, meta.OfflineMetaRepo, getServiceName(strings.ToLower(iamServer)), meta.ApiListOriginCnFile)
    operations, err := getOriginFileAndCheckSha(operationsUrl, meta.OperationCacheType)
    assert.Nil(t, err)
    assert.True(t, len(operations) > 0)
    operationsUrl = fmt.Sprintf("%slatest/%s/template/%s/%s", originRepoUrl, meta.OfflineMetaRepo, getServiceName(strings.ToLower(iamServer)), "apis_v00_origin_cn.json")
    operations, err = getOriginFileAndCheckSha(operationsUrl, meta.OperationCacheType)
    assert.NotNil(t, err)
    assert.Nil(t, operations)
}

func TestGetApiDetailsFromOriginRemote(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance", isMultiple: true}
    apiDetails, err := getApiDetailsFromOriginRemote(command, []string{"CreateDCSInstance", "v1"})
    assert.Nil(t, err)
    assert.Equal(t, util.NullString, apiDetails.Request.Host)
    _, err = getApiDetailsFromOriginRemote(command, []string{"CreateDCSInstance"})
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NO_API_VERSION_ERROR)))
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

func TestCheckOriginFileShaValue(t *testing.T) {
    endpointsUrl := fmt.Sprintf("%slatest/metaOrigin/template/%s/%s", originRepoUrl, getServiceName(iamServer), meta.EndpointsOriginCnFile)
    err := checkOriginFileShaValue([]byte("123"), endpointsUrl+ShaSuffix, meta.EndpointCacheType)
    assert.NotNil(t, err)
    request, err := http.NewRequest(util.GetMethod, endpointsUrl, bytes.NewBuffer([]byte(util.NullString)))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    request.Header.Add(util.XLanguage, util.RequestHeaderCn)
    responseBodyBytes, err := sendRequestAndParseForMetaData(request, meta.EndpointCacheType)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = checkOriginFileShaValue(responseBodyBytes, endpointsUrl+ShaSuffix, meta.EndpointCacheType)
    assert.Nil(t, err)
}

func TestGetOriginOfflineFile(t *testing.T) {
    setOfflineModeForTest()
    util.RemovePath(meta.GetMetadataPath())
    offlineFile, err := getOriginOfflineFile(meta.GetServicesMetaPath(true), meta.ServiceCacheType, true)
    assert.NotNil(t, err)
    assert.Nil(t, offlineFile)
    offlineFile, err = getOriginOfflineFile(meta.GetServicesMetaPath(true), meta.ServiceCacheType, false)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.NotNil(t, offlineFile)
    offlineFile, err = getOriginOfflineFile(meta.GetServicesMetaPath(true), meta.ServiceCacheType, true)
    assert.Nil(t, err)
    assert.NotNil(t, offlineFile)
    setOnlineModeForTest()
}

func TestHandleOsStatErrForGetOfflineFile(t *testing.T) {
    _, err := handleOsStatErrForGetOfflineFile("test", "test", true, os.ErrPermission)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_READ_META_ORIGIN_DIR_PERMISSION_ERROR, "test")))
    _, err = handleOsStatErrForGetOfflineFile("test", meta.ServiceCacheType, true, os.ErrPermission)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, util.GetMessageWithOneParam(util.MSG_READ_META_ORIGIN_DIR_PERMISSION_ERROR, "test"))))
    _, err = handleOsStatErrForGetOfflineFile("test", "test", true, os.ErrNotExist)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_META_ORIGIN_FILE_NOT_EXIST_ERROR, util.CliShortName)))
    _, err = handleOsStatErrForGetOfflineFile("test", meta.ServiceCacheType, false, os.ErrNotExist)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, util.GetMessageWithOneParam(util.MSG_META_ORIGIN_FILE_DESTROYED_ERROR, util.CliShortName))))
    _, err = handleOsStatErrForGetOfflineFile("test", "test", true, errors.New("error"))
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_READ_META_ORIGIN_FILE_ERROR, "error", "test")))
    _, err = handleOsStatErrForGetOfflineFile("test", meta.ServiceCacheType, true, errors.New("error"))
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, util.GetMessageWithTwoParam(util.MSG_READ_META_ORIGIN_FILE_ERROR, "error", "test"))))
}

func TestAskIfDownloadOfflinePackage(t *testing.T) {
    config.IsMutual = true
    assert.True(t, askIfDownloadOfflinePackage())
}

func TestCheckOfflinePackageShaValue(t *testing.T) {
    _, fileType, contentType := getDownloadParam()
    downloadUrl := originRepoUrl + "latest/" + meta.OfflineMetaRepo + util.Separator + fileType
    checkUrl := downloadUrl + ".sha256"
    err := checkOfflinePackageShaValue([]byte("test"), checkUrl)
    util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessage(util.MSG_OFFLINE_META_PACKAGE_CHECK_SHA256_VALUE_ERROR)))

    body, err := sendUpdateRequest(downloadUrl, contentType, downloadOfflinePackage)
    if err != nil {
        return
    }
    err = checkOfflinePackageShaValue(body, checkUrl)
    assert.Nil(t, err)
}

func setCacheExpiredForTest(fileName string) error {
    dataByte, err := util.ReadFileWithLock(fileName)
    if err != nil {
        return err
    }
    afterModify := regexp.MustCompile("\"updateTime\": \\d+").ReplaceAllString(string(dataByte), "\"updateTime\": "+fmt.Sprint(time.Now().AddDate(0, -1, 0).Unix()))
    return util.WriteFileWithLock(fileName, []byte(afterModify))
}
