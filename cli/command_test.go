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
  测试自定义复杂body体参数组合
Method:
  PUT

Params:
  --cli-region
    required	string	当前可调用的区域.若命令中未输入,将使用当前配置项中的cli-region
  --paths.{*}.{*}.parameters.[N].ip_address
    optional	string	body	待创建云服务器网卡的IP地址,IPv4格式。格式为:--paths.key1.key2.parameters.1.ip_address=value1 ...
    约束:- 不填或空字符串,默认在子网(subnet)中自动分配一个未使用的IP作网卡的IP地址。
    - 若指定IP地址,该IP地址必须在子网(subnet)对应的网段内,且未被使用。
  --paths.{*}.{*}.parameters.[N].ipv6_bandwidth
    optional	string	body	绑定的共享带宽ID。格式为:--paths.key1.key2.parameters.1.ipv6_bandwidth=value1 ...
  --paths.{*}.{*}.parameters.[N].ipv6_enable
    optional	boolean	body	是否支持ipv6。格式为:--paths.key1.key2.parameters.1.ipv6_enable=value1 ...
    取值为true时,标识此网卡支持ipv6。
  --paths.{*}.{*}.parameters.[N].subnet_id
    optional	string	body	待创建云服务器的网卡信息。格式为:--paths.key1.key2.parameters.1.subnet_id=value1 ...
    需要指定vpcid对应VPC下已创建的网络(network)的ID,UUID格式。
  --paths.{*}.{*}.responses.{*}.ip_address
    optional	string	body	待创建云服务器网卡的IP地址,IPv4格式。格式为:--paths.key1.key2.responses.key3.ip_address=value1 ...
    约束:- 不填或空字符串,默认在子网(subnet)中自动分配一个未使用的IP作网卡的IP地址。
    - 若指定IP地址,该IP地址必须在子网(subnet)对应的网段内,且未被使用。
  --paths.{*}.{*}.responses.{*}.ipv6_bandwidth
    optional	string	body	绑定的共享带宽ID。格式为:--paths.key1.key2.responses.key3.ipv6_bandwidth=value1 ...
  --paths.{*}.{*}.responses.{*}.ipv6_enable
    optional	boolean	body	是否支持ipv6。格式为:--paths.key1.key2.responses.key3.ipv6_enable=value1 ...
    取值为true时,标识此网卡支持ipv6。
  --paths.{*}.{*}.responses.{*}.subnet_id
    optional	string	body	待创建云服务器的网卡信息。格式为:--paths.key1.key2.responses.key3.subnet_id=value1 ...
    需要指定vpcid对应VPC下已创建的网络(network)的ID,UUID格式。
  --paths.{*}.{*}.schemes.[N]
    optional	array<string>	body	API的请求协议对象数组定义,支持http、https。格式为:--paths.key1.key2.schemes.1=value1 ...
  --paths.{*}.{*}.security.[N].{*}.[N]
    optional	array<string>	body	API的认证类型对象数组定义。格式为:--paths.key1.key2.security.1.key3.1=value1 ...
  --paths.{*}.{*}.x_apigateway_access_control.[N]
    optional	array<string>	body	API绑定的访问控制对象数组定义。格式为:--paths.key1.key2.x_apigateway_access_control.1=value1 ...
`

func TestCommand(t *testing.T) {
    util.InnerFlag = true
    logConfig := util.NewDefaultLogger(meta.GetLogPath())
    util.NewCliLogger(logConfig)

    serviceCmd := []string{"hcloud", "HWCloudCliTest", "ImportApiIntoApiGroup", "--region=br-iaas-odin1", paramHelp}
    command, userParams, err := getAndConstructCommandForTest(serviceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    write.Reset()
    command.help(userParams, write)
    assert.Equal(t, expect1, write.String())

    serviceCmd = []string{"hcloud", "HWCloudCliTest", "ImportApiIntoApiGroup/v1", "--region=br-iaas-odin1", paramHelp}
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
    assert.Contains(t, write.String(), expect1)

    serviceCmd = []string{
        "hcloud",
        "HWCloudCliTest",
        "ImportApiIntoApiGroup",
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
