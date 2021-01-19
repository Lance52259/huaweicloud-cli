// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "sort"
    "testing"
)

var write = new(bytes.Buffer)

func TestCommand(t *testing.T) {
    InnerRequestFlag = true
    logConfig := util.NewDefaultLogger(meta.GetLogPath())
    util.NewCliLogger(logConfig)
    meta.SetDefaultPath()
    serviceCmd := []string{"hcloud", "HWCloudCliTest", "ApiexplorerAuthFalse", "--region=br-iaas-odin1", "--help",}
    command := &Command{isMultiple: false, service: "HWCloudCliTest", operation: "ApiexplorerAuthFalse"}
    _, _, err := constructCommand(serviceCmd, command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    write.Reset()
    command.help(serviceCmd, write)
    expect := `
HCloud (Huawei Cloud CLI) Version ` + config.GetVersion() + ` Copyright(C) 2020 www.huaweicloud.com

Service:
  HWCloudCliTest

Description:
  x-apiexplorer-auth=false 无需鉴权
Method:
  POST

Params:
  --region <cli-region>
    required    string    当前可调用的地域.若之前在配置里添加过region,调用时可以不输入,也可以输入特定的region;若未在配置中添加过,调用时必须输入
  --account
    required    string    用户账号(华为云会议账号)
  --clientType
    required    integer    登录客户端类型
`
    assert.Equal(t, expect, write.String())
    serviceCmd = []string{"hcloud", "HWCloudCliTest", "KeystoneAssociateGroupWithProjectPermission/v1", "--region=br-iaas-odin1", "--help",}
    command = &Command{isMultiple: true, service: "HWCloudCliTest", operation: "KeystoneAssociateGroupWithProjectPermission/v1"}
    _, _, err = constructCommand(serviceCmd, command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    write.Reset()
    command.help(serviceCmd, write)
    expect = `
Description:
  测试全局token,以及需要projectId的全局服务接口
Method:
  PUT

Params:
  --region <cli-region>
    required    string    当前可调用的地域.若之前在配置里添加过region,调用时可以不输入,也可以输入特定的region;若未在配置中添加过,调用时必须输入
  --project_id
    required    string    项目ID,获取方式请参见:[获取项目名称、项目ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。若之前在配置里添加过project-id,调用时可以不输入,也可以输入特定的project-id;若未在配置中添加过,调用时必须输入
`
    assert.Contains(t, write.String(), expect)

    serviceCmd = []string{
        "hcloud",
        "HWCloudCliTest",
        "AddResource",
        "--access-key=TESTACCESSKEYIDNUM01",
        "--secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
        "--region=br-iaas-odin1",
        "--project_id=123456",
    }
    command = &Command{isMultiple: false, service: "HWCloudCliTest", operation: "AddResource"}
    region, _, err := constructCommand(serviceCmd, command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    ctx, err := NewCLIContext(command, serviceCmd[3:], region)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    command.execute(ctx)
}

func TestPrintServiceUsage(t *testing.T) {
    write.Reset()
    printServiceUsage("HWCloudCliTest", write)
    assert.Equal(t, "Usage\n  hcloud HWCloudCliTest <operation> --param1=value1 --param2=value2 ...\n\n", write.String())
}

func TestPrintServiceInfo(t *testing.T) {
    write.Reset()
    printServiceInfo("HWCloudCliTest", write)
    assert.Equal(t, "Service:\n  HWCloudCliTest\n\n", write.String())
}

func TestPrintServiceOperations(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    write.Reset()
    err := printServiceOperations("HWCloudCliTest", write)
    assert.Nil(t, err)
    if !util.IsWindows() {
        assert.Contains(t, write.String(), "ApiexplorerAuthFalse")
        assert.Contains(t, write.String(), "ShowKeystoneMetadataFile/v2")
    }
}

func TestGetParamMessage(t *testing.T) {
    operationList := &meta.OperationList{
        IsMultiple: true,
    }

    apis := map[string]map[string][]string{
        "get":    {"cn-xx-2": {"v1", "v2"}},
        "delete": {"cn-xx-2": {"v2", "v1"}},
        "post":   {"cn-xx-2": {"v1"}},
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
    write.Reset()
    describe := "用户自定义键值对\n 格式为 --key1=value1 --key2=value2 ..."
    printOperationDescription(describe, write)
    assert.Equal(t, "Description:\n  用户自定义键值对\n   格式为 --key1=value1 --key2=value2 ...\n", write.String())
}

func TestPrintOperationMethod(t *testing.T) {
    write.Reset()
    printOperationMethod("GET", write)
    assert.Equal(t, "Method:\n  GET\n\n", write.String())
}

func TestPrintOperationParams(t *testing.T) {
    write.Reset()
    params := []meta.InnerParam{{ParamName: "region"}, {ParamName: "availability_zone"}}
    printOperationParams("HWCloudCliTest", params, write)
    assert.Contains(t, write.String(), "--region <cli-region>\n    required    string    当前可调用的地域.若之前在配置里添加过region,调用时可以不输入,也可以输入特定的region;若未在配置中添加过,调用时必须输入")
    assert.Contains(t, write.String(), "--availability_zone\n    optional")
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

func TestGetApiVersionList(t *testing.T) {
    apiList := map[string][]string{"cn-xx-1": {"v1", ""}, "cn-xx-2": {"v2"}}
    apiVersionList := getApiVersionList(apiList, "testApi")
    sort.Strings(apiVersionList)
    assert.Equal(t, 3, len(apiVersionList))
    assert.Equal(t, "testApi/", apiVersionList[0])
}
