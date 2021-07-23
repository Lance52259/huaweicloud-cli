// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "path/filepath"
    "sort"
    "testing"
)

var cliHelp = `参数选项:
  --help
    打印帮助信息
  --debug
    开启调试模式,打印调试信息
  --dryrun
    执行校验后打印请求包体,跳过实际运行
  --interactive
    开启交互式模式
  --region <cli-region>
    指定区域
  --access-key <cli-access-key>
    AKSK模式时需要的参数Access Key Id,可使用` + "`hcloud configure set`" + `命令配置在文件中
  --secret-key <cli-secret-key>
    AKSK模式时需要的参数Secret Access Key,可使用` + "`hcloud configure set`" + `命令配置在文件中
  --X-Auth-Token <cli-x-auth-token>
    系统颁发给IAM用户的访问令牌,承载用户的身份、权限等信息
  --security-token <cli-security-token>
    用户获取的临时token,必须和临时AK/SK同时使用
  --username <cli-username>
    用户名
  --password <cli-password>
    用户密码
  --domain <cli-domain>
    账号名称
  --domain-id <cli-domain-id>
    账号ID
  --project-id <cli-project-id>
    指定项目ID
  --profile <cli-profile>
    指定profile
  --mode <cli-mode>
    指定认证模式,AKSK或者token
  --jsonInput <cli-jsonInput>
    指定JSON文件的方式设置参数
  --output-cols <cli-output-cols>
    表格化输出时,指定需要打印的字段
  --output-rows <cli-output-rows>
    表格化输出时,指定需要打印的层级
  --output-num <cli-output-num>
    表格化输出时,是否打印行号
  --connect-timeout <cli-connect-timeout>
    指定请求连接超时时间(秒)
  --read-timeout <cli-read-timeout>
    指定I/O超时时间(秒)
  --retry-count <cli-retry-count>
    指定请求连接重试次数
`

func TestOptionHelpWithTrueParam(t *testing.T) {
    write.Reset()
    optionHelp(write, true)
    assert.Equal(t, cliHelp, write.String())
}

func TestOptionHelpWithFalseParam(t *testing.T) {
    write.Reset()
    optionHelp(write, false)
    expect := `常用参数选项:
  --help	    打印帮助信息
  --debug	    开启调试模式,打印调试信息
  --interactive	    开启交互式模式
`
    assert.Equal(t, expect, write.String())
}

func TestServiceSupport(t *testing.T) {
    InnerRequestFlag = true
    write.Reset()
    serviceSupport(write)
    assert.Contains(t, write.String(), "IoTDA")
    assert.Contains(t, write.String(), "ELB")
}

func TestSystemHelp(t *testing.T) {
    write.Reset()
    SystemHelp(false, write)
    assert.Contains(t, write.String(), "hcloud [options] <service> <operation> [--param1=paramValue1 --param2=paramValue2  ...]")
    assert.Contains(t, write.String(), "hcloud Anti-DDoS ListDDosStatus --region=xxx")
    assert.Contains(t, write.String(), "IAM")
    if !util.IsWindows() {
        assert.Contains(t, write.String(), "configure | update | meta | version | auto-complete | log")
        assert.Contains(t, write.String(), `运行`+"`hcloud --help`"+`获取更多的关于HCloud CLI的使用帮助`)
        assert.Contains(t, write.String(), `访问'`+supportHomeUrl+`'获取更多信息`)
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
    result := getUsage(&param, "Test")
    assert.Equal(t, "校验query中枚举适配的参数", result)

    param = meta.InnerParam{
        Usage:     "项目ID",
        ParamName: "project_id",
        ParamType: "string",
    }
    result = getUsage(&param, "Test")
    assert.Equal(t, "项目ID", result)

    param = meta.InnerParam{
        Usage:     "项目ID",
        ParamName: "project_id",
        ParamType: "string",
        Position:  string(path),
    }
    result = getUsage(&param, "Test")
    assert.Equal(t, "项目ID。若之前在配置里添加过project-id,调用时可以不输入,也可以输入特定的project-id;若未在配置中添加过,调用时必须输入", result)

    param = meta.InnerParam{
        Usage:     "项目ID",
        ParamName: "project_id",
        ParamType: "string",
    }
    result = getUsage(&param, "DevCloud")
    assert.Equal(t, "项目ID", result)

    param = meta.InnerParam{
        Usage:     "仅适用于SQL Server引擎,当有此参数时表示支持局部恢复和重命名恢复,恢复数据以局部恢复为主",
        ParamName: "restore_point.database_name.{*}",
        ParamType: "object",
    }
    result = getUsage(&param, "Test")
    assert.Equal(t, param.Usage+"。格式为--key1=value1 --key2=value2 ...", result)

    param = meta.InnerParam{
        Usage:     "计费模式。\n\n取值范围:\n\n- prePaid:预付费,即包年/包月。\n- postPaid:后付费,即按需付费",
        ParamName: "charge_info.charge_mode",
        ParamType: "string",
        EnumValue: []interface{}{"prePaid", "postPaid"},
    }
    result = getUsage(&param, "Test")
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
    _ = meta.SetDefaultPath()
    write.Reset()
    operationList := &meta.OperationList{
        ApiList: map[string]meta.OperationDefinition{
            "addcorppattern": {
                Name:             "AddCorpPattern",
                Versions:         []string{"v1"},
                RegionVersionMap: map[string][]string{"cn-xx-2": {"v1"}},
            },
            "addfacesbybase64": {
                Name:             "AddFacesByBase64",
                Versions:         []string{"v2"},
                RegionVersionMap: map[string][]string{"cn-xx-2": {"v2"}},
            },
        },
        IsMultiple: true,
    }

    AssociationService(write, operationList, "HWCloudCliTest", "Add")
    if !util.IsWindows() {
        assert.Contains(t, write.String(), "AddCorpPattern")
        assert.Contains(t, write.String(), "AddFacesByBase64")
    }
    operationList.ApiList = map[string]meta.OperationDefinition{
        "showkeystonemetadatafile": {
            Name:             "ShowKeystoneMetadataFile",
            Versions:         []string{"v2", "v1"},
            RegionVersionMap: map[string][]string{"cn-xx-2": {"v1", "v2"}},
        },
    }
    operationList.IsMultiple = true
    AssociationService(write, operationList, "HWCloudCliTest", "ShowKeystone")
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
    write.Reset()
    MetaCmdHelp(write)
    expect := "Description:\n  清除本地缓存\n\nUsage:\n  hcloud meta --clear\n\nParams:\n  --clear\n"
    assert.Contains(t, write.String(), expect)
    if !util.IsWindows() {
        assert.Contains(t, write.String(), "Operation:\n  meta")
    }
}

func TestWriteLocalCache(t *testing.T) {
    InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    fileName := filepath.Join(meta.GetMetadataPath(), meta.ServiceListFile)
    servicesFromRemote, err := getServicesFromRemote(config.ServicesUrl)
    assert.Nil(t, err)
    writeLocalCache(fileName, servicesFromRemote)

}

func TestGetServiceOperations(t *testing.T) {
    InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    result, _, err := getServiceOperations("HWCloudCliTest", false)
    assert.NotNil(t, result)
    assert.Nil(t, err)
}

func TestGetApiDetailFromRemote(t *testing.T) {
    url := "https://apiexplorer.cn-north-7.myhuaweicloud.com/v3/apis/detail"
    command := &Command{service: "HWCloudCliTest", operation: "ApiexplorerAuthFalse/v1", isMultiple: true}
    result, err := getApiDetailFromRemote(command, url, []string{"ApiexplorerAuthFalse", "v1"}, util.NullString)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, result.Params, 4)
    assert.Equal(t, "x-apiexplorer-auth=false 无需鉴权", result.Description)
    assert.Equal(t, ":8443/HWCloudCliTest/v1/usg/acs/auth/account", result.Request.Path)
    assert.Equal(t, "hwcloudclitest.br-iaas-odin1.huaweicloud.com", result.Request.Host)
}

func TestGetOperationsFromRemote(t *testing.T) {
    InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    operations, err := getOperationsFromRemote("HWCloudCliTest", config.ApiListUrl)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.True(t, len(operations.ApiList) > 0)
}

func TestGetAllService(t *testing.T) {
    InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    services, _, err := getAllService(false)
    assert.NotNil(t, services)
    assert.Nil(t, err)
}

func TestGetProductTemplate(t *testing.T) {
    InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance/v1", isAutoComplete: false}
    operations, _, err := getServiceOperations(command.service, false)
    assert.Nil(t, err)
    regionList, _, err := GetApiRegionList(command)
    assert.Nil(t, err)
    region := regionList.RegionList[0]
    command.isMultiple = operations.IsMultiple
    command.definition, err = getProductTemplate(command, region)
    assert.Nil(t, err)
    assert.NotNil(t, command.definition)
}

func TestGetApiRegionList(t *testing.T) {
    InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    command := &Command{service: "HWCloudCliTest", operation: "importapiintoapigroup/v1", isAutoComplete: false}
    operations, _, err := getServiceOperations(command.service, false)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    standardOperation, _, opeErr := apiContainParamIgnoreCase(command.operation, operations)
    assert.Nil(t, opeErr)
    if opeErr != nil {
        return
    }
    assert.True(t, standardOperation != util.NullString)
    if standardOperation == util.NullString {
        return
    }
    command.operation = standardOperation
    contain, _, err := GetApiRegionList(command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.NotNil(t, contain)
}

func TestGetApiRegionListFromRemote(t *testing.T) {
    InnerRequestFlag = true
    requestUrl := "https://apiexplorer.cn-north-7.myhuaweicloud.com/v4/regions"
    operation := []string{"ApiexplorerAuthFalse", "v1"}
    regionList, err := getApiRegionListFromRemote("HWCloudCliTest", requestUrl, operation)
    assert.Nil(t, err)
    assert.Contains(t, regionList.RegionList, "br-iaas-odin1")
}

func TestSetFormatLang(t *testing.T) {
    tempLang := util.Language
    util.Language = util.LangEn
    SetRequestHeaderLang()
    assert.Equal(t, requestHeaderEn, requestHeaderLang)
    util.Language = util.LangCn
    SetRequestHeaderLang()
    assert.Equal(t, requestHeaderCn, requestHeaderLang)
    util.Language = tempLang
}

func TestUserParamSliceLess(t *testing.T) {
    userParamCmd := UserParamSlice{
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

    expected := UserParamSlice{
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

    result := userParamCmd.Len()
    assert.Equal(t, 13, result)

    flag := userParamCmd.Less(2, 3)
    assert.True(t, flag)

    sort.Sort(userParamCmd)

    assert.Equal(t, expected, userParamCmd)
}

func TestPrintCLILogo(t *testing.T) {
    write.Reset()
    printCLILogo(write)
    assert.Contains(t, write.String(), "Welcome to HCloud CLI!")
}
