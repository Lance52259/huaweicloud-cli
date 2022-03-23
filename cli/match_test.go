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
    SetInnerFlag()
    command := &Command{service: "hwcloudclitest", isAutoComplete: false}
    standardService, category, result := isServiceValid(command)
    assert.Equal(t, "HWCloudCliTest", standardService)
    assert.Contains(t, category, "测试")
    assert.Nil(t, result)

    command.service = "HWCloUDCliTest"
    standardService, category, result = isServiceValid(command)
    assert.Equal(t, "HWCloudCliTest", standardService)
    assert.Contains(t, category, "测试")
    assert.Nil(t, result)

    command.service = "hwCloudCliTest"
    standardService, category, result = isServiceValid(command)
    assert.Equal(t, "HWCloudCliTest", standardService)
    assert.Contains(t, category, "测试")
    assert.Nil(t, result)

    command.service = "HWCloudCliTest"
    standardService, category, result = isServiceValid(command)
    assert.Equal(t, "HWCloudCliTest", standardService)
    assert.Contains(t, category, "测试")
    assert.Nil(t, result)

    command.service = "test"
    standardService, category, result = isServiceValid(command)
    assert.Equal(t, util.NullString, category)
    assert.Equal(t, "test", standardService)
    assert.NotNil(t, result)
}

func TestCheckServiceValid(t *testing.T) {
    serviceDefinition :=
        []meta.ServiceDefinition{
            {Service: prompt.Suggest{Text: "HWCloudCliTest"}, Category: "Test", IsGlobal: false},
            {Service: prompt.Suggest{Text: "VPC"}, Category: "网络", IsGlobal: false},
            {Service: prompt.Suggest{Text: "IAM"}, Category: "管理与部署", IsGlobal: true},
        }
    tempGlobal := config.IsGlobalService
    standardService, category, valid := checkServiceValid("hwcloudclitest", serviceDefinition)
    assert.Equal(t, "HWCloudCliTest", standardService)
    assert.Equal(t, "Test", category)
    assert.True(t, valid)
    assert.False(t, config.IsGlobalService)
    standardService, category, valid = checkServiceValid("hwcloud", serviceDefinition)
    assert.Equal(t, util.NullString, standardService)
    assert.Equal(t, util.NullString, category)
    assert.False(t, valid)
    assert.False(t, config.IsGlobalService)
    standardService, category, valid = checkServiceValid("IAM", serviceDefinition)
    assert.Equal(t, "IAM", standardService)
    assert.Equal(t, "管理与部署", category)
    assert.True(t, valid)
    assert.True(t, config.IsGlobalService)
    config.IsGlobalService = tempGlobal
}

func TestIsOperationValid(t *testing.T) {
    SetInnerFlag()
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance"}
    operationList, err := isOperationValid(command)
    assert.Nil(t, err)
    assert.Equal(t, "CreateDCSInstance", strings.Split(command.operation, "/")[0])
    assert.True(t, operationList.IsMultiple)

    command.operation = "CreatedCSInstance/v1"
    operationList, err = isOperationValid(command)
    assert.Nil(t, err)
    assert.Equal(t, "CreateDCSInstance", strings.Split(command.operation, "/")[0])
    assert.True(t, operationList.IsMultiple)

    command.operation = "crEAtedCSInstance/v1"
    operationList, err = isOperationValid(command)
    assert.Nil(t, err)
    assert.Equal(t, "CreateDCSInstance", strings.Split(command.operation, "/")[0])
    assert.True(t, operationList.IsMultiple)

    command.operation = "CREATEDCSINSTANCE/v1"
    operationList, err = isOperationValid(command)
    assert.Nil(t, err)
    assert.Equal(t, "CreateDCSInstance", strings.Split(command.operation, "/")[0])
    assert.True(t, operationList.IsMultiple)

    command.operation = "CreateDCSInstanceTEST/v1"
    operationList, err = isOperationValid(command)
    assert.NotNil(t, err)
    assert.True(t, operationList.IsMultiple)
}

func TestApiContainParamIgnoreCase(t *testing.T) {
    SetInnerFlag()
    testCommand := buildCommandForTest()
    testCommand.service = "HWCloudCliTest"
    operations, _, err := getServiceOperations(testCommand)

    assert.Nil(t, err)
    assert.NotNil(t, operations)
    if err != nil || operations == nil {
        return
    }
    var api string
    for operation := range operations.ApiList {
        api = operation
        break
    }
    standApi, definition, opeErr := apiContainParamIgnoreCase(api, operations)
    assert.Nil(t, opeErr)
    assert.Equal(t, api, strings.ToLower(standApi))
    assert.NotNil(t, definition)
    assert.NotNil(t, definition.RegionVersionMap)
    versionList, ok := definition.RegionVersionMap["br-iaas-odin1"]
    assert.True(t, ok)
    api += util.RefSeparator + versionList[len(versionList)-1]
    standApi, definition, opeErr = apiContainParamIgnoreCase(api, operations)
    assert.Nil(t, opeErr)
    if opeErr != nil {
        return
    }
    assert.Equal(t, api, strings.ToLower(standApi))
    assert.NotNil(t, definition)
    assert.NotNil(t, definition.RegionVersionMap)
}

func TestCheckServiceAndOperation(t *testing.T) {
    write.Reset()
    SetInnerFlag()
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
    assert.False(t, context.command.isMultiple)

    context.command.isHelp = true
    context.command.isMultiple = false
    flag = checkServiceAndOperation(context)
    assert.False(t, flag)
    assert.False(t, context.command.isMultiple)

    context.command.operation = "BindServerVirtualIp"
    context.command.isMultiple = false
    flag = checkServiceAndOperation(context)
    assert.False(t, flag)
    assert.False(t, context.command.isMultiple)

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
    assert.False(t, context.command.isMultiple)
}

func TestGetHostByRegion(t *testing.T) {
    endpointList := &meta.EndpointList{Service: "test"}
    _, err := getHostByRegion(defaultRegionValue, endpointList)
    assert.NotNil(t, err)

    assert.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
    endpointList.GroupList = []meta.EndpointDefinition{
        {Region: "cn-test-1", Endpoint: "xx.xxxxx.com", GroupId: "111xxxxxx111"},
        {Region: "cn-xxxx-2", Endpoint: "whatever.xxxxx.com", GroupId: "222xxxxxx222"}}
    _, err = getHostByRegion(defaultRegionValue, endpointList)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessage(util.MSG_UNABLE_GET_ENDPOINT_BY_REGION_ERROR)))

    host, err := getHostByRegion("cn-test-1", endpointList)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "xx.xxxxx.com", host)
}

func TestBuildCommandHost(t *testing.T) {
    SetInnerFlag()
    iamCommand := &Command{service: iamServer, operation: getAccountTokenApi, isAutoComplete: util.InteractiveMode,
        definition: &meta.ApiDefinition{Request: meta.CLIRequest{
            Scheme: tagHttps, XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8",
        }}}
    region := &meta.UserParamValue{Value: defaultRegionValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
    host, err := buildCommandHost(iamCommand, region)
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
    _, err = buildCommandHost(iamCommand, region)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
}
