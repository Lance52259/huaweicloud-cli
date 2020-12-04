// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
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
    write := new(bytes.Buffer)
    command.help(serviceCmd, write)
    expect := "\nHCloud (Huawei Cloud CLI) Version " + config.GetVersion() + " Copyright(C) 2020 www.huaweicloud.com\n\nService:\n  HWCloudCliTest\n\n" +
        "Description:\n  body体本身为map数组\nMethod:\n  POST\n\nParams:\n  --region <cli-region>\n    required    string    当" +
        "前可调用的地域。若之前在配置里添加过region,调用时可以不输入,也可以输入特定的region;若未在配置中添加过,调用时必须输入\n  " +
        "--X-Access-Token\n    required    string    token鉴权\n  --[N].count\n    required    integer    资源数量\n  " +
        "--[N].expireDate\n    required    integer    到期时间,utc时间戳\n  --[N].type\n    required    string    资源类型,前台" +
        "通过查询接口返回该sp支持售卖的资源在界面上做相应屏蔽,当前为枚举类型.\n  --corp_id\n    required    string    企业id\n"
    assert.Equal(t, expect, write.String())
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
    write.Reset()
    command.help(serviceCmd, write)
    assert.Equal(t, expect, write.String())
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
    write := new(bytes.Buffer)
    printServiceUsage("HWCloudCliTest", write)
    assert.Equal(t, "Usage\n  hcloud HWCloudCliTest <operation> --param1=value1 --param2=value2 ...\n\n", write.String())
}

func TestPrintServiceInfo(t *testing.T) {
    write := new(bytes.Buffer)
    printServiceInfo("HWCloudCliTest", write)
    assert.Equal(t, "Service:\n  HWCloudCliTest\n\n", write.String())
}

func TestPrintServiceOperations(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    w := new(bytes.Buffer)
    err := printServiceOperations("HWCloudCliTest", w)
    assert.Nil(t, err)
    if !util.IsWindows() {
        assert.Contains(t, w.String(), "ApiexplorerAuthFalse")
        assert.Contains(t, w.String(), "ShowKeystoneMetadataFile/v2")
    }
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
    write := new(bytes.Buffer)
    describe := "用户自定义键值对\n 格式为 --key1=value1 --key2=value2 ..."
    printOperationDescription(describe, write)
    assert.Equal(t, "Description:\n  用户自定义键值对\n   格式为 --key1=value1 --key2=value2 ...\n", write.String())
}

func TestPrintOperationMethod(t *testing.T) {
    write := new(bytes.Buffer)
    printOperationMethod("GET", write)
    assert.Equal(t, "Method:\n  GET\n\n", write.String())
}

func TestPrintOperationParams(t *testing.T) {
    write := new(bytes.Buffer)
    params := []meta.InnerParam{{ParamName: "region"}, {ParamName: "availability_zone"}}
    printOperationParams("HWCloudCliTest", params, write)
    expect := "Params:\n  --region <cli-region>\n    required    string    当前可调用的地域。若之前在配置里添加过region,调用时可以不" +
        "输入,也可以输入特定的region;若未在配置中添加过,调用时必须输入\n  --availability_zone\n    optional        \n  --region\n    optional        \n"
    assert.Equal(t, expect, write.String())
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
