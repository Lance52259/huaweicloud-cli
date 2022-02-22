// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
    "bytes"
    "github.com/c-bata/go-prompt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "testing"
)

var write = new(bytes.Buffer)

var expect1 = `
HCloud CLI(Huawei Cloud CLI) Version ` + config.GetVersion() + ` Copyright(C) 2020-2022 www.huaweicloud.com

Service:
  HWCloudCliTest

Description:
  x-apiexplorer-auth=false 无需鉴权
Method:
  POST

Params:
  --cli-region
    required	string	当前可调用的区域.若命令中未输入,将使用当前配置项中的cli-region
  --account
    required	string	body	用户账号(华为云会议账号)。
  --clientType
    required	integer	body	登录客户端类型。
`

var expect2 = `
Description:
  测试全局token,以及需要projectId的全局服务接口
Method:
  PUT

Params:
  --cli-region
    required	string	当前可调用的区域.若命令中未输入,将使用当前配置项中的cli-region
  --project_id
    required	string	path	项目ID,获取方式请参见:[获取项目名称、项目ID](https://support.huaweicloud.com/api-iam/iam_17_0002.html)。若命令中未输入,将根据认证信息获取指定区域的父级项目ID,或使用当前配置项中的cli-project-id
`

func TestCommand(t *testing.T) {
    util.InnerFlag = true
    logConfig := util.NewDefaultLogger(meta.GetLogPath())
    util.NewCliLogger(logConfig)

    serviceCmd := []string{"hcloud", "HWCloudCliTest", "ApiexplorerAuthFalse", "--region=br-iaas-odin1", paramHelp}
    command, userParams, err := getAndConstructCommandForTest(serviceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    write.Reset()
    command.help(userParams, write)
    assert.Equal(t, expect1, write.String())

    serviceCmd = []string{"hcloud", "HWCloudCliTest", "KeystoneAssociateGroupWithProjectPermission/v1", "--region=br-iaas-odin1", paramHelp}
    command, userParams, err = buildInputParamMapAndCommand(serviceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    command.isMultiple = true
    region, regionIndex, err := getRegionForYaml(command, userParams)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = constructCommand(command, region, regionIndex)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    write.Reset()
    command.help(userParams, write)
    assert.Contains(t, write.String(), expect2)

    serviceCmd = []string{
        "hcloud",
        "HWCloudCliTest",
        "AddResource",
        "--access-key=TESTACCESSKEYIDNUM01",
        "--secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
        "--region=br-iaas-odin1",
        "--project_id=123456",
    }
    context, region, err := getContextForTest(serviceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    command.execute(context, region)
}

func getContextForTest(serviceCmd []string) (*Context, *meta.UserParamValue, error) {
    command, userParams, err := buildInputParamMapAndCommand(serviceCmd)
    if err != nil {
        return &Context{}, &meta.UserParamValue{}, err
    }
    region, regionIndex, err := getRegionForYaml(command, userParams)
    if err != nil {
        return &Context{}, &meta.UserParamValue{}, err
    }
    err = constructCommand(command, region, regionIndex)
    if err != nil {
        return &Context{}, region, err
    }
    context := initializeCLIContext(command, write, userParams)
    err = NewCLIContext(context, region)
    return context, region, err
}

func TestPrintServiceUsage(t *testing.T) {
    write.Reset()
    printServiceUsage("HWCloudCliTest", write)
    assert.Equal(t, "Usage:\n  hcloud HWCloudCliTest <operation> --param1=value1 --param2=value2 ...\n\n", write.String())
}

func TestPrintServiceInfo(t *testing.T) {
    write.Reset()
    printServiceInfo("HWCloudCliTest", write)
    assert.Equal(t, "Service:\n  HWCloudCliTest\n\n", write.String())
}

func TestPrintServiceOperations(t *testing.T) {
    util.InnerFlag = true
    write.Reset()
    testCommand := buildCommandForTest()
    testCommand.service = "HWCloudCliTest"
    err := printServiceOperations(testCommand, write)
    assert.Nil(t, err)
    if !util.IsWindows() {
        assert.Contains(t, write.String(), "ApiexplorerAuthFalse")
        assert.Contains(t, write.String(), "ShowKeystoneMetadataFile/v2")
    }
}

func TestGetParamMessage(t *testing.T) {
    operationList := &meta.OperationList{
        IsMultiple: true,
        ApiList: map[string]meta.OperationDefinition{
            "get":    {Name: "get", Versions: []string{"v1", "v2"}, RegionVersionMap: map[string][]string{"cn-xx-2": {"v1", "v2"}}},
            "delete": {Name: "delete", Versions: []string{"v2", "v1"}, RegionVersionMap: map[string][]string{"cn-xx-2": {"v2", "v1"}}},
            "post":   {Name: "post", Versions: []string{"v1"}, RegionVersionMap: map[string][]string{"cn-xx-2": {"v1"}}},
        },
    }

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

func TestGetParamSuggests(t *testing.T) {
    operationList := &meta.OperationList{
        IsMultiple: true,
        ApiList: map[string]meta.OperationDefinition{
            "get": {
                Name:             "get",
                Versions:         []string{"v1", "v2"},
                RegionVersionMap: map[string][]string{"cn-xx-2": {"v1", "v2"}},
            },
            "delete": {
                Name:             "delete",
                Versions:         []string{"v2", "v1"},
                Suggests:         map[string]string{"v2": "delete v2 function", "v1": "delete v1 function"},
                RegionVersionMap: map[string][]string{"cn-xx-2": {"v2", "v1"}},
            },
            "post": {
                Name:             "post",
                Versions:         []string{"v1"},
                Suggests:         map[string]string{"v1": "post v1 function"},
                RegionVersionMap: map[string][]string{"cn-xx-2": {"v1"}},
            },
        },
    }

    result := getParamSuggests(operationList)
    expected := []prompt.Suggest{
        {Text: "delete/v2", Description: "delete v2 function"},
        {Text: "delete/v1", Description: "delete v1 function"},
        {Text: "post", Description: "post v1 function"},
        {Text: "get/v1", Description: "get/v1"},
        {Text: "get/v2", Description: "get/v2"},
    }
    assert.ElementsMatch(t, expected, result)

    operationList.IsMultiple = false
    result = getParamSuggests(operationList)
    expected = []prompt.Suggest{
        {Text: "get", Description: "get"},
        {Text: "delete", Description: "delete v2 function"},
        {Text: "post", Description: "post v1 function"},
    }
    assert.ElementsMatch(t, expected, result)
}

func TestGetParamDescription(t *testing.T) {
    operationList := meta.OperationDefinition{Name: "delete"}
    result := getParamDescription(operationList)
    assert.Equal(t, "delete", result)
    operationList = meta.OperationDefinition{Name: "delete", Versions: []string{"v2", "v1"}}
    result = getParamDescription(operationList)
    assert.Equal(t, "delete", result)
    operationList = meta.OperationDefinition{
        Name:     "delete",
        Versions: []string{"v2", "v1"},
        Suggests: map[string]string{"v2": "delete v2 function", "v1": "delete v1 function"},
    }
    result = getParamDescription(operationList)
    assert.Equal(t, "delete v2 function", result)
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
    params := []meta.InnerParam{{ParamName: "limit", Position: paramPositionBody, ParamType: string(booleanType), Usage: "这是limit参数"},
        {ParamName: "availability_zone", Position: paramPositionQuery, ParamType: string(stringType), Usage: "这是availability_zone参数"}}
    printOperationParams("HWCloudCliTest", "Test", params, write)
    except := `  --cli-region
    required	string	当前可调用的区域.若命令中未输入,将使用当前配置项中的cli-region
  --availability_zone
    optional	string	query	这是availability_zone参数。
  --limit
    optional	boolean	body	这是limit参数。`
    assert.Contains(t, write.String(), except)
}

func TestAppendStrip(t *testing.T) {
    result := appendStrip("result", 3)
    assert.Equal(t, "  result ", result)
    result = appendStrip("result", 2)
    assert.Equal(t, "  result", result)
}

func TestGetSliceElemMaxLen(t *testing.T) {
    serviceCmd := []string{"hcloud", "HWCloudCliTest", "CreateDbUser", paramHelp}
    result := getSliceElemMaxLen(serviceCmd)
    assert.Equal(t, 14, result)
}

func TestRemoveDuplicateParams(t *testing.T) {
    serviceCmd := []meta.ServiceDefinition{
        {Service: prompt.Suggest{Text: "vpc", Description: "vpc v1"}},
        {Service: prompt.Suggest{Text: "vpc", Description: "vpc v2"}},
        {Service: prompt.Suggest{Text: "iam"}},
    }
    result := removeDupService(serviceCmd)
    expectedResult := []string{"vpc", "iam"}
    assert.Equal(t, expectedResult, result)
    serviceCmd = append(serviceCmd, meta.ServiceDefinition{Service: prompt.Suggest{Text: "vpc"}})
    result = removeDupService(serviceCmd)
    assert.Equal(t, expectedResult, result)
}

func TestRemoveDupServiceSuggest(t *testing.T) {
    serviceCmd := []meta.ServiceDefinition{
        {Service: prompt.Suggest{Text: "vpc", Description: "vpc v1"}},
        {Service: prompt.Suggest{Text: "vpc", Description: "vpc v2"}},
        {Service: prompt.Suggest{Text: "iam"}},
    }
    result := removeDupServiceSuggest(serviceCmd)
    expectedResult := []prompt.Suggest{
        {Text: "vpc", Description: "vpc v1"},
        {Text: "iam"},
    }
    assert.Equal(t, expectedResult, result)
    serviceCmd = append(serviceCmd, meta.ServiceDefinition{Service: prompt.Suggest{Text: "vpc"}})
    result = removeDupServiceSuggest(serviceCmd)
    assert.Equal(t, expectedResult, result)
}
