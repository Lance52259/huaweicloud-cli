// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "testing"
)

func TestCommand(t *testing.T) {
    InnerRequestFlag = true
    logConfig := util.NewDefaultLogger(meta.GetLogPath())
    util.NewCliLogger(logConfig)
    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "HWCloudCliTest",
        "AddResource",
        "--region=br-iaas-odin1",
        "--help",
    }

    command, _, _, err := constructCommand(serviceCmd, false)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    command.help(serviceCmd)

    serviceCmd = []string{
        "hcloud",
        "HWCloudCliTest",
        "AddResource",
        "--region=br-iaas-odin1",
        "--help",
    }

    command, _, _, err = constructCommand(serviceCmd, false)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    command.help(serviceCmd)

    serviceCmd = []string{
        "hcloud",
        "HWCloudCliTest",
        "AddResource",
        "--access-key=TESTACCESSKEYIDNUM01",
        "--secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
        "--region=br-iaas-odin1",
        "--project_id=123456",
    }

    command, region, _, err := constructCommand(serviceCmd, false)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    inputParams := getCommandParams(serviceCmd)
    ctx, err := NewCLIContext(&command, inputParams, region)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    command.execute(ctx)
}

func TestPrintServiceUsage(t *testing.T) {
    printServiceUsage("HWCloudCliTest")
    assert.True(t, true)
}

func TestPrintServiceInfo(t *testing.T) {
    printServiceInfo("HWCloudCliTest")
    assert.True(t, true)
}

func TestPrintServiceOperations(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    err := printServiceOperations("HWCloudCliTest")
    assert.Nil(t, err)
}

func TestGetParamMessage(t *testing.T) {
    operationList := &meta.OperationList{
        IsMultiple: true,
    }

    apis := map[string][]string{
        "get":    {"v1", "v2"},
        "delete": {"v2", "v1"},
        "post":   {"v1"},
    }
    operationList.ApiList = apis

    result := getParamMessage(operationList)

    expected := []string{
        "delete/v1",
        "delete/v2",
        "get/v1",
        "get/v2",
        "post",
    }
    assert.Equal(t, expected, result)

    operationList.IsMultiple = false
    result = getParamMessage(operationList)
    expected = []string{
        "delete",
        "get",
        "post",
    }
    assert.Equal(t, expected, result)

}

func TestPrintOperationDescription(t *testing.T) {
    describe := "用户自定义键值对\n 格式为 --key1=value1 --key2=value2 ..."
    printOperationDescription(describe)
    assert.True(t, true)
}

func TestPrintOperationMethod(t *testing.T) {
    printOperationMethod("GET")
    assert.True(t, true)
}

func TestPrintOperationParams(t *testing.T) {
    params := []meta.InnerParam{{ParamName: "region", Alias: "region"}, {ParamName: "availability_zone", Alias: "availability_zone"}}
    printOperationParams("HWCloudCliTest", params)
    assert.True(t, true)
}

func TestAppendStrip(t *testing.T) {
    result := appendStrip("result", 3)
    assert.Equal(t, "  result ", result)
    result = appendStrip("result", 2)
    assert.Equal(t, "  result", result)
}

func TestGetSliceElemMaxLen(t *testing.T) {
    serviceCmd := []string{"hcloud", "HWCloudCliTest", "CreateDbUser", "--help"}
    result := getSliceElemMaxLen(serviceCmd)
    assert.Equal(t, 14, result)
}

func TestRemoveDuplicateParams(t *testing.T) {
    serviceCmd := []string{"hcloud", "CreateDbUser", "HWCloudCliTest", "CreateDbUser", "--help"}
    result := removeDuplicateParams(serviceCmd)
    expected := []string{"hcloud", "CreateDbUser", "HWCloudCliTest", "--help"}
    assert.Equal(t, expected, result)
    serviceCmd = append(serviceCmd, "CreateDbUser")
    result = removeDuplicateParams(serviceCmd)
    assert.Equal(t, expected, result)
}
