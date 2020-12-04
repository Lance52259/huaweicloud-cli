// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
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

func TestOptionHelp(t *testing.T) {
    write := new(bytes.Buffer)
    optionHelp(write)
    expect := "参数选项:\n  --help\n    打印帮助信息\n  --debug\n    开启调试模式,打印调试信息\n  --dryrun\n    " +
        "执行校验后打印请求包体,跳过实际运行\n  --region <cli-region>\n    指定区域\n  --access-key <cli-access-key>" +
        "\n    AKSK模式时需要的参数Access Key Id,可使用 `hcloud configure set` 命令配置在文件中\n  --secret-key " +
        "<cli-secret-key>\n    AKSK模式时需要的参数Secret Access Key,可使用 `hcloud configure set` 命令配置在文件中\n" +
        "  --username <cli-username>\n    用户名\n  --password <cli-password>\n    用户密码\n  --domain <cli-domain>\n" +
        "    账号名称\n  --domain-id <cli-domain-id>\n    账号ID\n  --project-id <cli-project-id>\n    指定项目ID\n  " +
        "--profile <cli-profile>\n    指定profile\n  --mode <cli-mode>\n    指定鉴权模式,AKSK或者token\n  --jsonInput" +
        " <cli-jsonInput>\n    指定JSON文件的方式设置参数\n  --output-cols <cli-output-cols>\n    表格化输出时,指定需要" +
        "打印的字段\n  --output-rows <cli-output-rows>\n    表格化输出时,指定需要打印的层级\n  --output-num " +
        "<cli-output-num>\n    表格化输出时,是否打印行号\n  --connect-timeout <cli-connect-timeout>\n    指定请求连接超" +
        "时时间(秒)\n  --read-timeout <cli-read-timeout>\n    指定I/O超时时间(秒)\n  --retry-count <cli-retry-count>\n" +
        "    指定请求连接重试次数\n"
    assert.Equal(t, expect, write.String())
}

func TestServiceSupport(t *testing.T) {
    InnerRequestFlag = true
    write := new(bytes.Buffer)
    serviceSupport(write)
    assert.Contains(t, write.String(), "IoTDA")
    assert.Contains(t, write.String(), "ELB")
}

func TestSystemHelp(t *testing.T) {
    write := new(bytes.Buffer)
    SystemHelp(false, write)
    result1 := "\nHCloud (Huawei Cloud CLI) Version " + config.GetVersion() + " Copyright(C) 2020 www.huaweicloud.com\n\n用" +
        "法:\n  hcloud [options] <service> <operation>  [--param1=paramValue1 --param2=paramValue2  ...]\n\n示例:\n  " +
        "hcloud DCS ListAvailableZones --region=xxx\n\n"
    assert.Contains(t, write.String(), result1)
    if !util.IsWindows() {
        result2 := "\n  configure\n  update\n  meta\n  version\n  auto-complete\n  log\n\n请使用 `hcloud --help` 获取更多信息\n\n访问 " +
            "https://support.huaweicloud.com/devg-hcli/hcli_01.html 获取更多信息"
        assert.Contains(t, write.String(), result2)
    }

    write.Reset()
    SystemHelp(true, write)
    assert.Contains(t, write.String(), "APIExplorer")
    assert.Contains(t, write.String(), "APIG")
    assert.Contains(t, write.String(), "ProjectMan")
}

func TestGetUsage(t *testing.T) {
    param := meta.InnerParam{
        Usage:     "校验query中枚举适配的参数",
        ParamName: "mountain",
        ParamType: "string",
    }
    result := getUsage(&param)
    assert.Equal(t, "校验query中枚举适配的参数", result)

    param = meta.InnerParam{
        Usage:     "项目ID",
        ParamName: "project_id",
        ParamType: "string",
    }
    result = getUsage(&param)
    assert.Equal(t, "项目ID。若之前在配置里添加过project-id,调用时可以不输入,也可以输入特定的project-id;若未在配置中添加过,调用时必须输入", result)

    param = meta.InnerParam{
        Usage:     "仅适用于SQL Server引擎,当有此参数时表示支持局部恢复和重命名恢复,恢复数据以局部恢复为主",
        ParamName: "restore_point.database_name.{*}",
        ParamType: "object",
    }
    result = getUsage(&param)
    assert.Equal(t, param.Usage+"。格式为--key1=value1 --key2=value2 ...", result)

    param = meta.InnerParam{
        Usage:     "计费模式。\n\n取值范围:\n\n- prePaid:预付费,即包年/包月。\n- postPaid:后付费,即按需付费",
        ParamName: "charge_info.charge_mode",
        ParamType: "string",
        EnumValue: []interface{}{"prePaid", "postPaid"},
    }
    result = getUsage(&param)
    expect := "计费模式。\n    \n    取值范围:\n    \n    - prePaid:预付费,即包年/包月。\n    - postPaid:后付费,即按需付费"
    assert.Equal(t, expect, result)
}

func TestGetRequired(t *testing.T) {
    param := meta.InnerParam{
        Required: false,
    }
    result := getRequired(&param)
    assert.Equal(t, "optional", result)

    param.Required = true
    result = getRequired(&param)
    assert.Equal(t, "required", result)
}

func TestIsHiddenParam(t *testing.T) {
    result := isHiddenParam("test")
    assert.False(t, result)
    result = isHiddenParam("X-Auth-Token")
    assert.True(t, result)
    result = isHiddenParam("authorization")
    assert.True(t, result)
}

func TestAssociationService(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    write := new(bytes.Buffer)
    AssociationService(write, "HWCloudCliTest", "Add")
    if !util.IsWindows() {
        assert.Contains(t, write.String(), "AddCorpPattern")
        assert.Contains(t, write.String(), "AddFacesByBase64")
    }

    AssociationService(write, "HWCloudCliTest", "ShowKeystone")
    if !util.IsWindows() {
        assert.Contains(t, write.String(), "ShowKeystoneMetadataFile/v1")
        assert.Contains(t, write.String(), "ShowKeystoneMetadataFile/v2")
    }
}

func TestGetMinValue(t *testing.T) {
    result := getMinValue(1, 2)
    assert.Equal(t, 1, result)

    result = getMinValue(2, 1)
    assert.Equal(t, 1, result)

    result = getMinValue(2, 2)
    assert.Equal(t, 2, result)
}

func TestMetaCmdHelp(t *testing.T) {
    write := new(bytes.Buffer)
    MetaCmdHelp(write)
    expect := "Description:\n  清除本地缓存\n\nUsage:\n  hcloud meta --clear\n\nParams:\n  --clear\n"
    assert.Contains(t, write.String(), expect)
    if !util.IsWindows() {
        result2 := "\nHCloud (Huawei Cloud CLI) Version " + config.GetVersion() + " Copyright(C) 2020 www.huaweicloud.com\n\nOperation:\n  meta\n\nDescription:\n  清除本地缓存\n\nUsage:\n  hcloud meta --clear\n\nParams:\n  --clear\n"
        assert.Equal(t, result2, write.String())
    }
}

func TestWriteLocalCache(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    fileName := meta.GetMetadataPath() + meta.ServiceListFile
    servicesFromRemote, globalService, err := getServicesFromRemote(config.ServicesUrl)
    assert.Nil(t, err)
    writeLocalCache(fileName, servicesFromRemote, globalService)

}

func TestGetServiceOperations(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    service := "HWCloudCliTest"
    result, _, err := getServiceOperations(service)
    assert.NotNil(t, result)
    assert.Nil(t, err)
}

func TestGetApiDetailFromRemote(t *testing.T) {
    url := "https://self.wlcb1api.inhuawei.com/APIExplorerServer/v3/apis/detail"
    result, err := getApiDetailFromRemote("HWCloudCliTest", url, []string{"ApiexplorerAuthFalse", "v1"}, "", true)
    assert.Nil(t, err)
    assert.Equal(t, 4, len(result.Params))
    assert.Equal(t, "x-apiexplorer-auth=false 无需鉴权", result.Description)
    assert.Equal(t, ":8443/HWCloudCliTest/v1/usg/acs/auth/account", result.Request.Path)
    assert.Equal(t, "hwcloudclitest.br-iaas-odin1.huaweicloud.com", result.Request.Host)
}

func TestGetOperationsFromRemote(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    operations, err := getOperationsFromRemote("HWCloudCliTest", config.ApiListUrl)
    assert.Nil(t, err)
    assert.True(t, len(operations.ApiList) > 0)
}

func TestGetAllService(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    services, _, _, err := getAllService()
    assert.NotNil(t, services)
    assert.Nil(t, err)
}

func TestGetProductTemplate(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    operations, _, err := getServiceOperations("HWCloudCliTest")
    assert.Nil(t, err)
    regionList, _, err := GetApiRegionList("HWCloudCliTest", "CreateDCSInstance/v1", operations.IsMultiple)
    assert.Nil(t, err)
    region := regionList.RegionList[0]

    contain, err := getProductTemplate("HWCloudCliTest", "CreateDCSInstance/v1", region, operations.IsMultiple)
    assert.Nil(t, err)
    assert.NotNil(t, contain)
}

func TestSetFormatLang(t *testing.T) {
    result := setFormatLang("cn")
    assert.Equal(t, "zh-cn", result)
    result = setFormatLang("en")
    assert.Equal(t, "en-us", result)
}

func TestUserParamSliceLess(t *testing.T) {
    paramCmd := []string{
        "--mapping.rules.1.local.1.user.name=LocalUser",
        "--mapping.rules.1.local.2.user.name=LocalUser",
        "--mapping.rules.1.remote.1.type=orgPersonType",
        "--test.rules.1.local.3.user.name=LocalUser",
        "--21.rules.1.local.5.user.name=LocalUser",
        "--22.rules.1.local1.4.user.name=LocalUser",
        "--mapping1.rules.1.local.7.user.name=LocalUser",
        "--mapping.rules.1.remote.8.user.name=LocalUser",
        "--mapping.rules.2.local.6.user.name=LocalUser",
        "--mapping.rules.1.local.14.user.name=LocalUser",
        "--mapping.rules.3.local.12.user.1=LocalUser",
        "--mapping.rules.3.local.12.user.1.1=LocalUser",
        "--mapping.rules.3.local.12.user.22=LocalUser",
    }

    expected := []string{
        "--21.rules.1.local.5.user.name=LocalUser",
        "--22.rules.1.local1.4.user.name=LocalUser",
        "--mapping.rules.1.local.1.user.name=LocalUser",
        "--mapping.rules.1.local.2.user.name=LocalUser",
        "--mapping.rules.1.local.14.user.name=LocalUser",
        "--mapping.rules.1.remote.1.type=orgPersonType",
        "--mapping.rules.1.remote.8.user.name=LocalUser",
        "--mapping.rules.2.local.6.user.name=LocalUser",
        "--mapping.rules.3.local.12.user.1=LocalUser",
        "--mapping.rules.3.local.12.user.1.1=LocalUser",
        "--mapping.rules.3.local.12.user.22=LocalUser",
        "--mapping1.rules.1.local.7.user.name=LocalUser",
        "--test.rules.1.local.3.user.name=LocalUser"}

    UserParamCmd := UserParamSlice(paramCmd)

    result := UserParamCmd.Len()
    assert.Equal(t, 13, result)

    flag := UserParamCmd.Less(2, 3)
    assert.True(t, flag)

    sort.Sort(UserParamCmd)

    assert.Equal(t, expected, paramCmd)
}
