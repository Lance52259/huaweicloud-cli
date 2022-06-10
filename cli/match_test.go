// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package cli

import (
    "fmt"
    "github.com/c-bata/go-prompt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "strings"
    "testing"
)

func TestIsServiceValid(t *testing.T) {
    command := &Command{isAutoComplete: false, service: "hwcloudclitest"}
    var err error
    for _, offline := range []string{util.TrueStr, util.FalseStr} {
        util.Offline = offline
        meta.SetMetadataPath()
        err = isServiceValid(command)
        assert.Nil(t, err)
        if err != nil {
            return
        }
        assert.Equal(t, "HWCloudCliTest", command.service)
        assert.Contains(t, command.serviceCategory, "测试")
    }
}

func TestIsServiceValidForOffline(t *testing.T) {
    command := &Command{isAutoComplete: false, service: "hwcloudclitest"}
    setOfflineModeForTest()
    err := isServiceValidForOffline(command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "HWCloudCliTest", command.service)
    assert.Contains(t, command.serviceCategory, "测试")
    command.service = "test"
    err = isServiceValidForOffline(command)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, command.service)))
    setOnlineModeForTest()
}

func TestIsServiceValidForOnline(t *testing.T) {
    setOnlineModeForTest()
    util.RemovePath(meta.GetServicesMetaPath(false))
    command := &Command{isAutoComplete: false}
    var err error
    for _, service := range []string{"hwcloudclitest", "HWCloudCliTest"} {
        command.service = service
        err = isServiceValidForOnline(command)
        assert.Nil(t, err)
        if err != nil {
            return
        }
        assert.Equal(t, "HWCloudCliTest", command.service)
        assert.Contains(t, command.serviceCategory, "测试")
    }
    command.service = "test"
    err = isServiceValidForOnline(command)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, command.service)))
}

func TestMatchService(t *testing.T) {
    serviceDefinition :=
        []meta.ServiceDefinition{
            {Service: prompt.Suggest{Text: "HWCloudCliTest"}, Category: "Test", IsGlobal: false},
            {Service: prompt.Suggest{Text: "VPC"}, Category: "网络", IsGlobal: false},
            {Service: prompt.Suggest{Text: "IAM"}, Category: "管理与部署", IsGlobal: true},
        }
    tempGlobal := config.IsGlobalService
    command := &Command{service: "hwcloudclitest"}
    err := matchService(command, serviceDefinition)
    assert.Equal(t, "HWCloudCliTest", command.service)
    assert.Equal(t, "Test", command.serviceCategory)
    assert.Nil(t, err)
    assert.False(t, config.IsGlobalService)
    command = &Command{service: "hwcloud"}
    err = matchService(command, serviceDefinition)
    assert.Equal(t, "hwcloud", command.service)
    assert.Equal(t, util.NullString, command.serviceCategory)
    assert.NotNil(t, err)
    assert.False(t, config.IsGlobalService)
    command = &Command{service: "IAM"}
    err = matchService(command, serviceDefinition)
    assert.Equal(t, "IAM", command.service)
    assert.Equal(t, "管理与部署", command.serviceCategory)
    assert.Nil(t, err)
    assert.True(t, config.IsGlobalService)
    config.IsGlobalService = tempGlobal
}

func TestIsOperationValid(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance"}
    var err error
    for _, offline := range []string{util.TrueStr, util.FalseStr} {
        util.Offline = offline
        meta.SetMetadataPath()
        _, err = isOperationValid(command)
        assert.Nil(t, err)
        if err != nil {
            return
        }
        assert.Equal(t, "CreateDCSInstance", strings.Split(command.operation, util.RefSeparator)[0])
        assert.True(t, command.isMultiple)
    }
}

func TestIsOperationValidForOffline(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance"}
    setOfflineModeForTest()
    _, err := isOperationValidForOffline(command)
    assert.Nil(t, err)
    command.operation = "CreatedCS"
    _, err = isOperationValidForOnline(command)
    assert.NotNil(t, err)
    setOnlineModeForTest()
}

func TestIsOperationValidForOnline(t *testing.T) {
    apisName := meta.GetOperationsMetaPath("hwcloudclitest", false)
    util.RemovePath(apisName)
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance"}
    _, err := isOperationValidForOnline(command)
    assert.Nil(t, err)
    assert.Equal(t, "CreateDCSInstance", strings.Split(command.operation, util.RefSeparator)[0])
    assert.True(t, command.isMultiple)
    command.operation = "CreatedCSInstance/v1"
    _, err = isOperationValidForOnline(command)
    assert.Nil(t, err)
    assert.Equal(t, "CreateDCSInstance", strings.Split(command.operation, util.RefSeparator)[0])
    assert.True(t, command.isMultiple)

    command.operation = "CreatedCS"
    _, err = isOperationValidForOnline(command)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, command.operation)))
    assert.True(t, command.isMultiple)

    util.RemovePath(apisName)
    command.operation = "CreatedCS"
    _, err = isOperationValidForOnline(command)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, command.operation)))
    assert.True(t, command.isMultiple)
}

func TestMatchOperation(t *testing.T) {
    testCommand := buildCommandForTest()
    for _, service := range []string{"HWCloudCliTest", "HWCloudCliTestTriple"} {
        testCommand.service = service
        operations, err := getServiceOperations(testCommand)
        assert.Nil(t, err)
        assert.NotNil(t, operations)
        if err != nil || len(operations.ApiList) == 0 {
            return
        }
        var api string
        var version string
        for operation, definition := range operations.ApiList {
            api = operation
            version = definition.Versions[0]
            break
        }
        testCommand.operation = api
        err = matchOperation(testCommand, operations)
        assert.Nil(t, err)
        if testCommand.isMultiple {
            assert.Equal(t, api+util.RefSeparator+version, strings.ToLower(testCommand.operation))
        } else {
            assert.Equal(t, api, strings.ToLower(testCommand.operation))
        }
        testCommand.operation = api + util.RefSeparator + version
        err = matchOperation(testCommand, operations)
        assert.Nil(t, err)
        if err != nil {
            return
        }
        assert.Equal(t, api+util.RefSeparator+version, strings.ToLower(testCommand.operation))
    }
}

func TestCheckServiceAndOperation(t *testing.T) {
    write.Reset()
    context := initializeNewCLIContext()
    context.Write = write
    flag := checkServiceAndOperation(context)
    assert.False(t, flag)
    assert.False(t, context.command.isMultiple)

    context.command.service = "asdf"
    context.command.isMultiple = false
    flag = checkServiceAndOperation(context)
    assert.False(t, flag)
    assert.False(t, context.command.isMultiple)

    context.command.service = "HWCloudCliTest"
    context.command.isMultiple = false
    flag = checkServiceAndOperation(context)
    assert.False(t, flag)
    assert.True(t, context.command.isMultiple)

    context.inputParams = meta.UserParams{"limit": &meta.UserParamValue{Value: "10"}}
    flag = checkServiceAndOperation(context)
    assert.False(t, flag)

    context.command.isHelp = true
    context.command.isMultiple = false
    flag = checkServiceAndOperation(context)
    assert.False(t, flag)
    assert.True(t, context.command.isMultiple)

    context.command.operation = "BindServerVirtualIp"
    context.command.isMultiple = false
    flag = checkServiceAndOperation(context)
    assert.False(t, flag)
    assert.True(t, context.command.isMultiple)

    context.command.operation = "AddResource/v1"
    context.command.isMultiple = false
    flag = checkServiceAndOperation(context)
    assert.True(t, flag)
    assert.True(t, context.command.isMultiple)

    context.command.operation = util.NullString
    context.inputParams = meta.UserParams{"output": &meta.UserParamValue{Value: "json", IsCustom: false, IsEncrypt: false, HasParsed: true}}
    context.command.isMultiple = false
    flag = checkServiceAndOperation(context)
    assert.False(t, flag)
    assert.True(t, context.command.isMultiple)
}

func TestIsRegionValid(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance"}
    err := isRegionValid(command, "br-iaas-odin1", util.NullString)
    assert.Nil(t, err)
    err = isRegionValid(command, "test", util.NullString)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED,
        util.NewlineSeparator+"br-iaas-odin1")))
    command.isHelp = true
    err = isRegionValid(command, util.NullString, util.NullString)
    assert.Nil(t, err)
    command.isHelp = false
    err = isRegionValid(command, util.NullString, util.NullString)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INPUT_VALID_REGION_TIP)))
    command.service = "HWCloudCliTest123"
    err = isRegionValid(command, "br-iaas-odin1", config.RegionWithCli)
    assert.NotNil(t, err)
    setOfflineModeForTest()
    err = isRegionValid(command, "br-iaas-odin1", config.RegionWithCli)
    assert.NotNil(t, err)
    setOnlineModeForTest()
}

func TestIsRegionValidForOffline(t *testing.T) {
    setOfflineModeForTest()
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance"}
    err := isRegionValidForOffline(command, "br-iaas-odin1", util.NullString)
    assert.Nil(t, err)
    err = isRegionValidForOffline(command, "test", util.NullString)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED,
        util.NewlineSeparator+"br-iaas-odin1")))
    command.service = "HWCloudCliTest123"
    err = isRegionValidForOffline(command, "br-iaas-odin1", config.RegionWithCli)
    assert.NotNil(t, err)
    setOnlineModeForTest()
}

func TestIsRegionValidForOnline(t *testing.T) {
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance"}
    err := isRegionValidForOnline(command, "br-iaas-odin1", util.NullString)
    assert.Nil(t, err)
    err = isRegionValidForOnline(command, "test", util.NullString)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED,
        util.NewlineSeparator+"br-iaas-odin1")))
    command.service = "HWCloudCliTest123"
    err = isRegionValidForOnline(command, "br-iaas-odin1", config.RegionWithCli)
    assert.NotNil(t, err)
}

func TestAssignHostIfRegionValid(t *testing.T) {
    command := &Command{}
    endpoints := &meta.EndpointList{GroupList: []meta.EndpointDefinition{
        {Region: defaultRegionValue, Endpoint: "test.aa.com", GroupId: "xx"}, {Region: "bb", Endpoint: "test.bb.com", GroupId: "xxx"}}}
    err := checkRegionAndAssignHost(command, endpoints, defaultRegionValue, config.RegionWithCli)
    assert.Nil(t, err)
    err = checkRegionAndAssignHost(command, endpoints, "ww", config.RegionWithCli)
    assert.NotNil(t, err)
    command.service = iamServer
    err = checkRegionAndAssignHost(command, endpoints, "bb", config.RegionWithCli)
    assert.Nil(t, err)
    assert.Equal(t, "test.aa.com", command.host)
    err = checkRegionAndAssignHost(command, endpoints, "ww", config.RegionWithCli)
    assert.NotNil(t, err)
}

func TestRegionErrorMessage(t *testing.T) {
    endpoints := &meta.EndpointList{GroupList: []meta.EndpointDefinition{
        {Region: "aaa", GroupId: "xx", Endpoint: "test.aaa.com"}, {Region: "bbb", GroupId: "xxx", Endpoint: "test.bbb.com"}}}
    err := regionErrorMessage(endpoints, config.Region)
    assert.NotNil(t, err)
    regionStr := "\naaa\nbbb"
    assert.Equal(t, util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.Region, regionStr)), err)

    err = regionErrorMessage(endpoints, config.RegionWithCli)
    assert.NotNil(t, err)
    assert.Equal(t, util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.RegionWithCli, regionStr)), err)

    err = regionErrorMessage(endpoints, util.NullString)
    assert.NotNil(t, err)
    assert.Equal(t, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED, regionStr)), err)
}

func TestGetHostByRegion(t *testing.T) {
    endpointList := &meta.EndpointList{Service: "test"}
    _, err := getHostByRegion(defaultRegionValue, endpointList)
    assert.NotNil(t, err)

    assert.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
    endpointList.GroupList = []meta.EndpointDefinition{
        {Region: "cn-test-1", Endpoint: "xx.xxxxx.com", GroupId: "111xxxxxx111"},
        {Region: "cn-xxxx-2", Endpoint: "whatever.xxxxx.com", GroupId: "222xxxxxx222"}}
    _, err = getHostByRegion(defaultRegionValue, endpointList)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_UNABLE_GET_ENDPOINT_BY_REGION_ERROR)))

    host, err := getHostByRegion("cn-test-1", endpointList)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "xx.xxxxx.com", host)
}

func TestBuildIAMServiceHost(t *testing.T) {
    setOnlineModeForTest()
    iamCommand := &Command{service: iamServer, operation: getAccountTokenApi, isAutoComplete: util.InteractiveMode,
        definition: &meta.ApiDefinition{Request: meta.CLIRequest{
            Scheme: tagHttps, XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8",
        }}}
    host, err := buildIAMServiceHost(iamCommand, defaultRegionValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    split := strings.Split(host, util.Separator)
    assert.Len(t, split, 4)
    assert.Equal(t, iamServer, split[0])
    assert.Equal(t, defaultRegionValue, split[1])
    assert.Equal(t, "myhuaweicloud", split[2])
    iamCommand.service = "test"
    _, err = buildIAMServiceHost(iamCommand, defaultRegionValue)
    assert.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
}
