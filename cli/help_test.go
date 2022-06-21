// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "sort"
    "testing"
)

var cliHelp = `参数选项:
  --help
    打印帮助信息
  --debug
    打印调试信息
  --dryrun
    执行校验后打印请求报文,跳过实际运行
  --interactive
    进入交互式模式
  --cli-region
    区域
  --cli-access-key
    AK/SK模式时需要的参数Access Key Id,可使用` + "`" + util.CliShortName + " configure set`" + `命令配置在文件中
  --cli-secret-key
    AK/SK模式时需要的参数Secret Access Key,可使用` + "`" + util.CliShortName + " configure set`" + `命令配置在文件中
  --cli-x-auth-token
    系统颁发给IAM用户的访问令牌,承载用户的身份、权限等信息
  --cli-security-token
    用户获取的临时token,必须和临时AK/SK同时使用
  --cli-username
    用户名
  --cli-password
    用户密码
  --cli-domain
    账号名称
  --cli-domain-id
    账号ID
  --cli-project-id
    项目ID
  --cli-profile
    指定配置项,缺省时使用默认配置项
  --cli-mode
    认证模式[AKSK|token|agency|ecsAgency]
  --cli-jsonInput
    通过JSON文件方式传入参数
  --cli-connect-timeout
    请求连接超时时间(秒),min=1,默认值5
  --cli-read-timeout
    I/O超时时间(秒),min=1,默认值10
  --cli-retry-count
    请求连接重试次数,min=0,max=5,默认值0
  --cli-output
    响应数据的输出格式[json|table|tsv]
  --cli-query
    筛选响应数据的JMESPath路径
  --cli-output-num
    table输出时,是否打印行号
  --cli-skip-secure-verify
    跳过https请求证书验证(不建议)
  --cli-agency-domain-id
    委托方的账号ID,必须和cli-agency-name同时使用
  --cli-agency-domain-name
    委托方的账号名称,必须和cli-agency-name同时使用
  --cli-agency-name
    委托名称,必须和cli-agency-domain-id或cli-agency-domain-name同时使用
  --cli-source-profile
    保存被委托方认证信息的配置项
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
  --debug	    打印调试信息
  --interactive	    进入交互式模式
`
    assert.Equal(t, expect, write.String())
}

func TestServiceSupport(t *testing.T) {
    write.Reset()
    params := meta.UserParams{
        config.ReadTimeoutWithCli:    &meta.UserParamValue{Value: "5", HasParsed: true},
        config.ConnectTimeoutWithCli: &meta.UserParamValue{Value: "2", HasParsed: true},
    }
    context := initializeCLIContext(&Command{}, write, params)
    serviceSupport(context)
    assert.Contains(t, write.String(), "IoTDA")
    assert.Contains(t, write.String(), "ELB")

    write.Reset()
    params[config.ReadTimeoutWithCli] = &meta.UserParamValue{Value: "str", HasParsed: true}
    context = initializeCLIContext(&Command{}, write, params)
    serviceSupport(context)
    assert.NotContains(t, write.String(), "IoTDA")
}

func TestSystemHelp(t *testing.T) {
    write.Reset()
    params := meta.UserParams{
        config.ReadTimeoutWithCli:    &meta.UserParamValue{Value: "5", HasParsed: true},
        config.ConnectTimeoutWithCli: &meta.UserParamValue{Value: "2", HasParsed: true},
    }
    context := initializeCLIContext(&Command{isHelp: false}, write, params)
    for _, env := range []string{meta.G42GammaEnvironment, meta.BetaEnvironment} {
        write.Reset()
        meta.Environment = env
        meta.SetCliName()
        SystemHelp(context)
        assert.Contains(t, write.String(), util.CliShortName+" [options] <service> <operation> [--param1=paramValue1 --param2=paramValue2  ...]")
        assert.Contains(t, write.String(), util.CliShortName+" ECS NovaListServers --cli-region=xxx")
        assert.Contains(t, write.String(), "IAM")
        if !util.IsWindows() {
            if meta.Environment == meta.BetaEnvironment {
                assert.Contains(t, write.String(), "template")
            } else {
                assert.NotContains(t, write.String(), "template")
            }
            assert.Contains(t, write.String(), "configure | update | meta | version | auto-complete | log")
            assert.Contains(t, write.String(), `运行`+"`"+util.CliShortName+" --help`获取更多的关于"+util.CliName+"的使用帮助")
            assert.Contains(t, write.String(), `访问'`+supportHomeUrl+`'获取更多信息`)
        }
    }

    write.Reset()
    context.command.isHelp = true
    SystemHelp(context)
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
    symbol := "。"
    result := getUsage(&param, "Test", symbol)
    assert.Equal(t, "校验query中枚举适配的参数。", result)

    param = meta.InnerParam{
        Usage:     "项目ID",
        ParamName: "project_id",
        ParamType: "string",
    }
    result = getUsage(&param, "Test", symbol)
    assert.Equal(t, "项目ID。", result)

    param = meta.InnerParam{
        Usage:     "项目ID",
        ParamName: "project_id",
        ParamType: "string",
        Position:  string(path),
    }
    result = getUsage(&param, "Test", symbol)
    assert.Equal(t, "项目ID。若命令中未输入,将根据认证信息获取指定区域的父级项目ID,或使用当前配置项中的cli-project-id", result)

    param = meta.InnerParam{
        Usage:     "项目ID",
        ParamName: "project_id",
        ParamType: "string",
    }
    result = getUsage(&param, "DevCloud", symbol)
    assert.Equal(t, "项目ID。", result)

    param = meta.InnerParam{
        Usage:     "仅适用于SQL Server引擎,当有此参数时表示支持局部恢复和重命名恢复,恢复数据以局部恢复为主",
        ParamName: "restore_point.database_name.{*}",
        ParamType: "object",
    }
    result = getUsage(&param, "Test", symbol)
    assert.Equal(t, param.Usage+"。格式为:--restore_point.database_name.key1=value1 ...", result)

    param = meta.InnerParam{
        Usage:     "计费模式。\n\n取值范围:\n\n- prePaid:预付费,即包年/包月。\n- postPaid:后付费,即按需付费",
        ParamName: "charge_info.charge_mode",
        ParamType: "string",
        EnumValue: []interface{}{"prePaid", "postPaid"},
    }
    result = getUsage(&param, "Test", symbol)
    expect := "计费模式。[prePaid|postPaid]\n    取值范围:\n    - prePaid:预付费,即包年/包月。\n    - postPaid:后付费,即按需付费"
    assert.Equal(t, expect, result)

    param = meta.InnerParam{
        Usage:     "项目Id。\n\n32位\n\n必填参数。\n-",
        ParamName: config.SystemProjectId,
        ParamType: "string",
    }
    result = getUsage(&param, "Test", symbol)
    expect = "项目Id。\n    32位\n    必填参数。\n    -。若命令中未输入,将根据认证信息获取指定区域的父级项目ID,或使用当前配置项中的cli-project-id"
    assert.Equal(t, expect, result)
}

func TestAdditionalInfoForUsage(t *testing.T) {
    param := &meta.InnerParam{
        Usage:     "计费模式。\n\n取值范围:\n\n- prePaid:预付费,即包年/包月。\n- postPaid:后付费,即按需付费",
        ParamName: "charge_info.charge_mode.[N]",
        ParamType: "string",
        EnumValue: []interface{}{"prePaid", "postPaid"},
    }
    result := additionalInfoForUsage(param)
    assert.Equal(t, "[prePaid|postPaid] 格式为:--charge_info.charge_mode.1=value1 ...", result)

    param.EnumValue = []interface{}{'t'}
    result = additionalInfoForUsage(param)
    assert.Equal(t, "[] 格式为:--charge_info.charge_mode.1=value1 ...", result)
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
    write.Reset()
    operationList := &meta.OperationList{
        ApiList: map[string]meta.OperationDefinition{
            "addcorppattern":   {Name: "AddCorpPattern", Versions: []string{"v1"}},
            "addfacesbybase64": {Name: "AddFacesByBase64", Versions: []string{"v2"}}}}
    command := &Command{service: "HWCloudCliTest", operation: "Add", isMultiple: true}
    AssociationService(write, command, operationList)
    if !util.IsWindows() {
        assert.Contains(t, write.String(), "AddCorpPattern")
        assert.Contains(t, write.String(), "AddFacesByBase64")
    }

    operationList.ApiList = map[string]meta.OperationDefinition{
        "showkeystonemetadatafile": {Name: "ShowKeystoneMetadataFile", Versions: []string{"v2", "v1"}}}
    command.operation = "ShowKeystone"
    AssociationService(write, command, operationList)
    if !util.IsWindows() {
        assert.Contains(t, write.String(), "ShowKeystoneMetadataFile/v1")
        assert.Contains(t, write.String(), "ShowKeystoneMetadataFile/v2")
    }

    command = &Command{service: "HWCloudCliTest", operation: "Add", isMultiple: false}
    AssociationService(write, command, operationList)
    if !util.IsWindows() {
        assert.Contains(t, write.String(), "AddCorpPattern")
        assert.Contains(t, write.String(), "AddFacesByBase64")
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
    metaCmdHelp(write)
    expect := "Description:\n  缓存文件管理,下载、清除元数据缓存文件\n\nUsage:\n  " + util.CliShortName + " meta <operation>\n\nAvailable Operations:\n"
    assert.Contains(t, write.String(), expect)
    if util.IsWindows() {
        assert.NotContains(t, write.String(), config.DownloadOperation)
        assert.NotContains(t, write.String(), config.ClearOperation)
    } else {
        assert.Contains(t, write.String(), config.DownloadOperation)
        assert.Contains(t, write.String(), config.ClearOperation)
    }
}

func TestMetaOperationHelp(t *testing.T) {
    write.Reset()
    metaOperationHelp(config.ClearOperation, write)
    expect := "Description:\n  清除本地元数据缓存\n\nUsage:\n  " + util.CliShortName + " meta clear\n"
    assert.Contains(t, write.String(), expect)
    write.Reset()
    metaOperationHelp(config.DownloadOperation, write)
    expect = "Description:\n  下载离线元数据包\n\nUsage:\n  " + util.CliShortName + " meta download [--cli-profile=profileName --cli-skip-secure-verify=false]\n"
    assert.Contains(t, write.String(), expect)
}

func TestMetaClearHelp(t *testing.T) {
    write.Reset()
    metaClearHelp(write)
    expect := "  清除本地元数据缓存\n\nUsage:\n  " + util.CliShortName + " meta clear\n"
    assert.Equal(t, expect, write.String())
}

func TestMetaDownloadHelp(t *testing.T) {
    write.Reset()
    metaDownloadHelp(write)
    expect := "  下载离线元数据包\n\nUsage:\n  " + util.CliShortName + " meta download [--cli-profile=profileName --cli-skip-secure-verify=false]\n\nParams:\n  --cli-skip-secure-verify\n    optional    bool      跳过https请求证书验证(不建议)\n  --cli-profile\n    optional    string    指定配置项,缺省时使用默认配置项\n  --cli-read-timeout\n    optional    int       I/O超时时间(秒),min=1,默认值10\n  --cli-connect-timeout\n    optional    int       请求连接超时时间(秒),min=1,默认值5\n"
    assert.Contains(t, write.String(), expect)
}

func TestUserParamSliceLess(t *testing.T) {
    userParamCmd := UserParamSlice{
        "--mapping.rules.1.local.1.user.name=LocalUser",
        "--mapping.rules.1.local.2.user.name=LocalUser",
        "--mapping.rules.1.remote.1.type=orgPersonType",
        "--test.rules.1.local.3.user.name=LocalUser",
        "--21.rules.1.local.5.user.name=LocalUser",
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
    assert.Equal(t, 14, result)

    flag := userParamCmd.Less(2, 3)
    assert.True(t, flag)

    sort.Sort(userParamCmd)

    assert.Equal(t, expected, userParamCmd)
}

func TestApiDefinitionValid(t *testing.T) {
    file := &meta.FileCache{}
    assert.False(t, apiDefinitionValid(file))
}

func TestGetLangFormHeaderLang(t *testing.T) {
    tempRequestHeaderLang := util.RequestHeaderLang
    util.RequestHeaderLang = util.RequestHeaderEn
    result := getLangFormHeaderLang()
    assert.Equal(t, util.LangEn, result)
    util.RequestHeaderLang = util.RequestHeaderCn
    result = getLangFormHeaderLang()
    assert.Equal(t, util.LangCn, result)
    util.RequestHeaderLang = tempRequestHeaderLang
}

func TestCommandPrintHelpInfo(t *testing.T) {
    write.Reset()
    command := Command{}
    command.printHelpInfo(write)
    assert.Contains(t, write.String(), "Copyright(C) 2020-2022 www.huaweicloud.com")

    write.Reset()
    command.service = "test"
    command.printHelpInfo(write)
    assert.Equal(t, "\nKooCLI(Koo Command Line Interface) Version 0.1 Copyright(C) 2020-2022 www.huaweicloud.com\n\nUsage:\n  hcloud test <operation> --param1=value1 --param2=value2 ...\n\nService:\n  test\n\n", write.String())
}

func TestPrintCLILogo(t *testing.T) {
    write.Reset()
    printCLILogo(write)
    assert.Contains(t, write.String(), "Welcome to KooCLI!")
}

func TestPrintG42Logo(t *testing.T) {
    write.Reset()
    printG42Logo(write)
    assert.Contains(t, write.String(), "Welcome to G42Cloud CLI!")
}

func TestGetYamlName(t *testing.T) {
    operationSlice := []string{"test", "v1"}
    name, err := getYamlName(operationSlice, true, false)
    assert.Nil(t, err)
    assert.Equal(t, "test_v1_cn.yaml", name)
    name, err = getYamlName(operationSlice, true, true)
    assert.Nil(t, err)
    assert.Equal(t, "test_v1_origin_cn.yaml", name)
    name, err = getYamlName(operationSlice, false, false)
    assert.Nil(t, err)
    assert.Equal(t, "test_cn.yaml", name)
    name, err = getYamlName(operationSlice, false, true)
    assert.Nil(t, err)
    assert.Equal(t, "test_origin_cn.yaml", name)
    name, err = getYamlName(operationSlice, false, false)
    assert.Nil(t, err)
    assert.Equal(t, "test_cn.yaml", name)
    name, err = getYamlName(operationSlice, false, true)
    assert.Nil(t, err)
    assert.Equal(t, "test_origin_cn.yaml", name)
    _, err = getYamlName([]string{"test"}, true, false)
    assert.NotNil(t, err)
    _, err = getYamlName([]string{"test"}, true, true)
    assert.NotNil(t, err)
}
