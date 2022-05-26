// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package cli

import (
    "fmt"
    "github.com/c-bata/go-prompt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "path/filepath"
    "strings"
    "testing"
)

func TestIsServiceValid(t *testing.T) {
    command := &Command{isAutoComplete: false}
    var err error
    for _, service := range []string{"hwcloudclitest", "HWCloudCliTest"} {
        command.service = service
        err = isServiceValid(command)
        assert.Nil(t, err)
        if err != nil {
            return
        }
        assert.Equal(t, "HWCloudCliTest", command.service)
        assert.Contains(t, command.serviceCategory, "测试")
    }
    command.service = "test"
    err = isServiceValid(command)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, command.service)))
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
    apisName := filepath.Join(meta.RootPath, meta.OnlineMetaRepo, templateOperate, "hwcloudclitest", meta.ApiListCnFile)
    util.RemovePath(apisName)
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance"}
    _, err := isOperationValid(command)
    assert.Nil(t, err)
    assert.Equal(t, "CreateDCSInstance", strings.Split(command.operation, "/")[0])
    assert.True(t, command.isMultiple)
    command.operation = "CreatedCSInstance/v1"
    _, err = isOperationValid(command)
    assert.Nil(t, err)
    assert.Equal(t, "CreateDCSInstance", strings.Split(command.operation, "/")[0])
    assert.True(t, command.isMultiple)

    command.operation = "CreatedCS"
    _, err = isOperationValid(command)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, command.operation)))
    assert.True(t, command.isMultiple)

    util.RemovePath(apisName)
    command.operation = "CreatedCS"
    _, err = isOperationValid(command)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, command.operation)))
    assert.True(t, command.isMultiple)
}

func TestMatchOperation(t *testing.T) {
    testCommand := buildCommandForTest()
    for _, service := range []string{"HWCloudCliTest", "HWCloudCliTestTriple"} {
        testCommand.service = service
        operations, _, err := getServiceOperations(testCommand)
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

func TestBuildIAMServiceHost(t *testing.T) {
    iamCommand := &Command{service: iamServer, operation: getAccountTokenApi, isAutoComplete: util.InteractiveMode,
        definition: &meta.ApiDefinition{Request: meta.CLIRequest{
            Scheme: tagHttps, XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8",
        }}}
    region := &meta.UserParamValue{Value: defaultRegionValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
    host, err := buildIAMServiceHost(iamCommand, region)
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
    _, err = buildIAMServiceHost(iamCommand, region)
    assert.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
}
