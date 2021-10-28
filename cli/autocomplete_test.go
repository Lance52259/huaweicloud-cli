// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "fmt"
    "github.com/c-bata/go-prompt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "path/filepath"
    "strconv"
    "testing"
    "time"
)

func TestParseCompletion(t *testing.T) {
    complete := ParseCompletion("hcloud --help css ShowPolicy ", "29")
    completion := &Complete{
        Args: []string{"css",
            "ShowPolicy",
        },
        CurrentArgs: "",
        Parameter:   []string{"--help"},
    }
    assert.Equal(t, completion, complete)
}

func TestAutoCompletion(t *testing.T) {
    util.InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    SetCliLogger()
    commandLind := "hcloud --help "
    complete := ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
    suggests := complete.AutoCompletion()
    assert.True(t, len(suggests) >= 7)

    commandLind = "hcloud --"
    complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
    suggests = complete.AutoCompletion()
    assert.Contains(t, suggests, prompt.Suggest{Text: paramHelp, Description: util.GetMessage(util.MSG_HELP_USAGE_TIP)})

    commandLind = "hcloud --help css ShowPolicy "
    complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
    suggests = complete.AutoCompletion()
    assert.Len(t, suggests, 1)
    assert.Contains(t, suggests[0].Text, paramRegionWithCli+util.EqualSign)

    commandLind = "hcloud HWCloudCliTest Add"
    complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
    suggests = complete.AutoCompletion()
    assert.Contains(t, suggests, prompt.Suggest{Text: "AddCorpPattern", Description: "AddCorpPattern"})

    commandLind = "hcloud --cli-lang="
    complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
    suggests = complete.AutoCompletion()
    assert.Len(t, suggests, 0)

    commandLind = "hcloud -- "
    complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
    suggests = complete.AutoCompletion()
    assert.Len(t, suggests, 0)

    commandLind = "hcloud --cli-mode="
    complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
    suggests = complete.AutoCompletion()
    assert.Len(t, suggests, 2)
    config.TimeoutMap[config.ReadTimeout] = config.DefaultReadTimeout * time.Second
    config.TimeoutMap[config.ConnectTimeout] = config.DefaultConnectTimeout * time.Second
}

func TestSortPromptSuggest(t *testing.T) {
    suggestList := []prompt.Suggest{
        {Text: config.InitOperation, Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP)},
        {Text: config.SetOperation, Description: util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIP)},
        {Text: config.ListOperation, Description: util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIP)},
        {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP)},
    }
    sortPromptSuggest(suggestList)
    expectedResult := []prompt.Suggest{
        {Text: config.InitOperation, Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP)},
        {Text: config.ListOperation, Description: util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIP)},
        {Text: config.SetOperation, Description: util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIP)},
        {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP)},
    }
    assert.Equal(t, expectedResult, suggestList)

    suggestList = []prompt.Suggest{
        {Text: util.ParamPrefix + userProjectId, Description: userProjectId},
        {Text: util.ParamPrefix + config.RegionWithCli, Description: config.RegionWithCli},
    }
    sortPromptSuggest(suggestList)
    assert.Equal(t, util.ParamPrefix+config.RegionWithCli, suggestList[0].Text)
}

func TestGetPromptSuggest(t *testing.T) {
    paramList := []string{paramProfileWithCli, util.ParamInteractive}
    complete := &Complete{}
    result := complete.getPromptSuggest(paramList, false)
    expectedResult := []prompt.Suggest{
        {Text: paramProfileWithCli, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIP)},
        {Text: util.ParamInteractive, Description: util.GetMessage(util.MSG_INTERACTIVE_USAGE_TIP)},
    }
    assert.Equal(t, expectedResult, result)

    complete.Parameter = []string{"--deBug", "--cli-region=xx"}
    result = complete.getPromptSuggest(paramCommandForComplete, false)
    assert.Len(t, result, 23)
    assert.NotContains(t, result, prompt.Suggest{Text: util.ParamDebug, Description: util.GetMessage(util.MSG_DEBUG_USAGE_TIP)})
    assert.NotContains(t, result, prompt.Suggest{Text: paramRegionWithCli, Description: util.GetMessage(util.MSG_REGION_USAGE_TIP)})
    assert.Contains(t, result, prompt.Suggest{Text: paramProfileWithCli, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIP)})

    complete.Parameter = []string{"--help", "--cli-region=xx"}
    result = complete.getPromptSuggest(paramCommandForComplete, false)
    assert.Len(t, result, 0)

    complete.Parameter = []string{"--Debug", "--level=ss", "--cli-profile=xx"}
    result = complete.getPromptSuggest(paramCommandForComplete, false)
    assert.Len(t, result, 23)
    assert.Contains(t, result, prompt.Suggest{Text: paramUserNameWithCli, Description: util.GetMessage(util.MSG_OUTPUT_USERNAME_USAGE_TIP)})

    complete.Parameter = []string{"--cli-mode=AKSK", "--cli-profile=xx"}
    result = complete.getPromptSuggest(configureSetParamForComplete, true)
    assert.Len(t, result, 12)
    assert.NotContains(t, result, prompt.Suggest{Text: paramCustomFlagWithCli, Description: util.GetMessage(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIP)})
}

func TestParseLineForAutoCompletion(t *testing.T) {
    line := "hcloud css ShowPolicy "
    point := 22
    result := parseLineForAutoCompletion(line, point)
    expectResult := []string{
        "hcloud",
        "css",
        "ShowPolicy",
        "",
    }
    assert.Equal(t, expectResult, result)

    line = "hcloud    configure set "
    point = 24
    result = parseLineForAutoCompletion(line, point)
    expectResult = []string{
        "hcloud",
        "configure",
        "set",
        "",
    }
    assert.Equal(t, expectResult, result)

    line = `hcloud vpc "listvpcs" --project_name="\" ="\"" " --project_id="\" ="\"" `
    point = 72
    result = parseLineForAutoCompletion(line, point)
    expectResult = []string{
        "hcloud",
        "vpc",
        "\"listvpcs\"",
        "--project_name=\"\\\" =\"\\\"\" \"",
        "--project_id=\"\\\" =\"\\\"\" ",
    }
    assert.Equal(t, expectResult, result)

    line = `hcloud SMN PublishMessage --message_structure="{ \"hps\": { \"msg\": { \"type\": 1, \"body\": { \"key\": \"value\" } } } }" --mess_struct="{ "hps": { "msg": { "type": 1, "body": { "key": "value" } } } }" `
    point = 204
    result = parseLineForAutoCompletion(line, point)
    expectResult = []string{
        "hcloud",
        "SMN",
        "PublishMessage",
        "--message_structure=\"{ \\\"hps\\\": { \\\"msg\\\": { \\\"type\\\": 1, \\\"body\\\": { \\\"key\\\": \\\"value\\\" } } } }\"",
        "--mess_struct=\"{ \"hps\": { \"msg\": { \"type\": 1, \"body\": { \"key\": \"value\" } } } }\"",
        "",
    }
    assert.Equal(t, expectResult, result)

}

func TestGetServiceParam(t *testing.T) {
    util.InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    tempLang := util.Language
    util.Language = util.LangCn
    complete := &Complete{Parameter: []string{"--region=br-iaas-odin1"}}
    autoCommand := &Command{service: "HWCloudCliTest", operation: "AddResource/v1"}
    result := complete.getServiceParam(autoCommand)
    expectedResult := []prompt.Suggest{
        {Text: "--X-Access-Token", Description: "(required) [string] token鉴权"},
        {Text: "--corp_id", Description: "(required) [string] 企业id"},
        {Text: "--1.count", Description: "(required) [integer] 资源数量"},
        {Text: "--1.expireDate", Description: "(required) [integer] 到期时间,utc时间戳"},
        {Text: "--1.type", Description: "(required) [string] 资源类型,前台通过查询接口返回该sp支持售卖的资源在界面上做相应屏蔽,当前为枚举类型."},
    }
    assert.Equal(t, expectedResult, result)
    util.Language = tempLang
}

func TestIsNeedChangeDescription(t *testing.T) {
    param := &meta.InnerParam{ParamName: config.SystemProjectId}
    result := isNeedChangeDescription(param, "测试")
    assert.True(t, result)
    param = &meta.InnerParam{ParamName: userProjectId}
    result = isNeedChangeDescription(param, "测试")
    assert.False(t, result)
    param = &meta.InnerParam{ParamName: userProjectId, Position: string(path)}
    result = isNeedChangeDescription(param, "测试")
    assert.True(t, result)
    param = &meta.InnerParam{ParamName: userProjectId, Position: string(path)}
    result = isNeedChangeDescription(param, "DevCloud")
    assert.False(t, result)
}

var (
    configSetResult        []prompt.Suggest
    configListResult       []prompt.Suggest
    configShowResult       []prompt.Suggest
    configDeleteResult     []prompt.Suggest
    logSetResult           []prompt.Suggest
    templateListResult     []prompt.Suggest
    templateDownloadResult []prompt.Suggest
)

func forGetConfigOrLogParamTest() map[string][]prompt.Suggest {
    configSetResult = []prompt.Suggest{
        {Text: paramProfileWithCli, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIP)},
        {Text: paramModeWithCli, Description: util.GetMessage(util.MSG_MODE_USAGE_TIP)},
        {Text: paramRegionWithCli, Description: util.GetMessage(util.MSG_REGION_USAGE_TIP)},
        {Text: paramAccessKeyWithCli, Description: util.GetMessage(util.MSG_OUTPUT_ACCESSKEY_USAGE_TIP)},
        {Text: paramSecretKeyWithCli, Description: util.GetMessage(util.MSG_OUTPUT_SECRETKEY_USAGE_TIP)},
        {Text: paramXAuthTokenWithCli, Description: util.GetMessage(util.MSG_X_AUTH_TOKEN_USAGE_TIP)},
        {Text: paramSecurityTokenWithCli, Description: util.GetMessage(util.MSG_SECURITY_TOKEN_USAGE_TIP)},
        {Text: paramLangWithCli, Description: util.GetMessage(util.MSG_LANG_USAGE_TIP)},
        {Text: paramProjectIdWithCli, Description: util.GetMessage(util.MSG_PROJECTID_USAGE_TIP)},
        {Text: paramDomainIdWithCli, Description: util.GetMessage(util.MSG_OUTPUT_DOMAINID_USAGE_TIP)},
        {Text: paramCustomFlagWithCli, Description: util.GetMessage(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIP)},
        {Text: paramConnectTimeOutWithCli, Description: util.GetMessage(util.MSG_CONNECT_TIMEOUT_USAGE_TIP)},
        {Text: paramReadTimeOutWithCli, Description: util.GetMessage(util.MSG_READ_TIMEOUT_USAGE_TIP)},
        {Text: paramRetryCountWithCli, Description: util.GetMessage(util.MSG_RETRY_COUNT_USAGE_TIP)},
        {Text: paramSkipSecureVerify, Description: util.GetMessage(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIP)},
    }
    configListResult = []prompt.Suggest{
        {Text: paramOutputRowsWithCli, Description: util.GetMessage(util.MSG_OUTPUT_ROWS_USAGE_TIP)},
        {Text: paramOutputColsWithCli, Description: util.GetMessage(util.MSG_OUTPUT_COLS_USAGE_TIP)},
        {Text: paramOutputNumWithCli, Description: util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIP)},
        {Text: paramJsonFilterWithCli, Description: util.GetMessage(util.MSG_JSON_FILTER_USAGE_TIP)},
        {Text: paramCustomFlagWithCli, Description: util.GetMessage(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIP)},
    }
    configShowResult = []prompt.Suggest{
        {Text: paramProfileWithCli, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIP)},
        {Text: paramOutputRowsWithCli, Description: util.GetMessage(util.MSG_OUTPUT_ROWS_USAGE_TIP)},
        {Text: paramOutputColsWithCli, Description: util.GetMessage(util.MSG_OUTPUT_COLS_USAGE_TIP)},
        {Text: paramOutputNumWithCli, Description: util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIP)},
        {Text: paramJsonFilterWithCli, Description: util.GetMessage(util.MSG_JSON_FILTER_USAGE_TIP)},
        {Text: paramCustomFlagWithCli, Description: util.GetMessage(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIP)},
    }
    configDeleteResult = []prompt.Suggest{
        {Text: paramProfileWithCli, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIP)},
        {Text: paramCustomFlagWithCli, Description: util.GetMessage(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIP)},
        {Text: paramCustomKeyWithCli, Description: util.GetMessage(util.MSG_CUSTOM_PARAM_KEY_USAGE_TIP)},
    }
    logSetResult = []prompt.Suggest{
        {Text: paramLevel, Description: util.GetMessage(util.MSG_LOG_LEVEL_USAGE_TIP)},
        {Text: paramMaxFileNum, Description: util.GetMessage(util.MSG_LOG_MAX_FILE_NUM_USAGE_TIP)},
        {Text: paramMaxFileSize, Description: util.GetMessage(util.MSG_LOG_MAX_FILE_SIZE_USAGE_TIP)},
        {Text: paramRetentionPeriod, Description: util.GetMessage(util.MSG_LOG_RETENTION_PERIOD_USAGE_TIP)},
    }

    return map[string][]prompt.Suggest{
        config.SetOperation:    configSetResult,
        config.ListOperation:   configListResult,
        config.ShowOperation:   configShowResult,
        config.DeleteOperation: configDeleteResult,
    }
}

func forGetTemplateParamTest() map[string][]prompt.Suggest {
    templateListResult = []prompt.Suggest{
        {Text: paramOutputRowsWithCli, Description: util.GetMessage(util.MSG_OUTPUT_ROWS_USAGE_TIP)},
        {Text: paramOutputColsWithCli, Description: util.GetMessage(util.MSG_OUTPUT_COLS_USAGE_TIP)},
        {Text: paramOutputNumWithCli, Description: util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIP)},
        {Text: paramJsonFilterWithCli, Description: util.GetMessage(util.MSG_JSON_FILTER_USAGE_TIP)},
        {Text: paramProfileWithCli, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIP)},
        {Text: paramSkipSecureVerify, Description: util.GetMessage(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIP)},
    }
    templateDownloadResult = []prompt.Suggest{
        {Text: paramTemplateId, Description: util.GetMessage(util.MSG_TEMPLATE_ID_USAGE_TIP)},
        {Text: paramDownloadPath, Description: util.GetMessage(util.MSG_TEMPLATE_DOWNLOADPATH_USAGE_TIP)},
        {Text: paramProfileWithCli, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIP)},
        {Text: paramSkipSecureVerify, Description: util.GetMessage(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIP)},
    }
    return map[string][]prompt.Suggest{
        config.ListOperation:     templateListResult,
        config.DownloadOperation: templateDownloadResult,
    }
}

func TestGetSystemCommandParam(t *testing.T) {
    tempLang := util.Language
    complete := &Complete{}
    var result []prompt.Suggest
    for _, v := range []string{util.LangCn, util.LangEn} {
        util.Language = v
        configParamPrompt := forGetConfigOrLogParamTest()
        templateParamPrompt := forGetTemplateParamTest()
        for _, val := range []string{config.SetOperation, config.ListOperation, config.ShowOperation, config.DeleteOperation} {
            result = complete.getSystemCommandParam(configureOperate, val)
            assert.Equal(t, configParamPrompt[val], result)
        }
        for _, val := range []string{config.InitOperation, config.TestOperation, config.DefaultProfile} {
            result = complete.getSystemCommandParam(configureOperate, val)
            assert.Nil(t, result)
        }
        result = complete.getSystemCommandParam(logOperate, config.SetOperation)
        assert.Equal(t, logSetResult, result)

        result = complete.getSystemCommandParam(logOperate, config.ShowOperation)
        assert.Nil(t, result)

        for _, val := range []string{config.ListOperation, config.DownloadOperation} {
            result = complete.getSystemCommandParam(templateOperate, val)
            assert.Equal(t, templateParamPrompt[val], result)
        }
    }
    util.Language = tempLang
}

func TestGetSystemParam(t *testing.T) {
    complete := Complete{Args: []string{configureOperate}, CurrentArgs: util.NullString}
    param := complete.getSystemParam()
    expectResult := []prompt.Suggest{
        {Text: config.InitOperation, Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP)},
        {Text: config.SetOperation, Description: util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIP)},
        {Text: config.ListOperation, Description: util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIP)},
        {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP)},
        {Text: config.DeleteOperation, Description: util.GetMessage(util.MSG_CONFIG_DELETE_USAGE_TIP)},
        {Text: config.TestOperation, Description: util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIP)},
    }
    assert.Equal(t, expectResult, param)

    complete = Complete{Args: []string{metaOperate}, CurrentArgs: util.NullString}
    expectResult = []prompt.Suggest{{Text: clear, Description: util.GetMessage(util.MSG_META_USAGE_TIP)}}
    param = complete.getSystemParam()
    assert.Equal(t, expectResult, param)

    complete = Complete{Args: []string{autoCompleteOperate}, CurrentArgs: util.NullString}
    expectResult = []prompt.Suggest{
        {Text: config.On, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_ON_USAGE_TIP)},
        {Text: config.Off, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_OFF_USAGE_TIP)},
    }
    param = complete.getSystemParam()
    assert.Equal(t, expectResult, param)

    complete = Complete{Args: []string{logOperate}, CurrentArgs: util.NullString}
    expectResult = []prompt.Suggest{
        {Text: config.SetOperation, Description: util.GetMessage(util.MSG_LOG_SET_USAGE_TIP)},
        {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_LOG_SHOW_USAGE_TIP)},
    }
    param = complete.getSystemParam()
    assert.Equal(t, expectResult, param)
}

func createFile(name string, content string) error {
    f, err := os.Create(name)
    if err != nil {
        return err
    }
    defer f.Close()
    _, err = f.WriteString(fmt.Sprintf("%s\n", content))
    return err
}

func TestCombApiAndVersion(t *testing.T) {
    version := combApiAndVersion("aa", "bb")
    assert.Equal(t, "aa/bb", version)
    version = combApiAndVersion("aa", util.NullString)
    assert.Equal(t, "aa/", version)
}

func TestCompleteParamValues(t *testing.T) {
    util.InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    complete := Complete{CurrentArgs: "--flavor_id="}
    command := &Command{service: "HWCloudCliTest", operation: "CreateAppsV1NamespacedDeployment/v1", isMultiple: true, isAutoComplete: false}
    tmpRegion := &meta.UserParamValue{Value: "br-iaas-odin1", IsCustom: false, IsEncrypt: false, HasParsed: true}
    var err error
    command.definition, err = getProductTemplate(command, tmpRegion)
    assert.Nil(t, err)
    context := initializeNewCLIContext()
    context.command = command
    paramValues := complete.completeParamValues(context, tmpRegion)
    except := []prompt.Suggest{
        {Text: "--flavor_id=\"CUSTOM-XG:X-X:X-X\""},
        {Text: "--flavor_id=\"LARGE-50G:4.0C:8G\""},
        {Text: "--flavor_id=\"MICRO-5G:0.5C:1G\""},
        {Text: "--flavor_id=\"SMALL-10G:1.0C:2G\""},
        {Text: "--flavor_id=\"STANDARD-30G:2.0C:4G\""},
        {Text: "--flavor_id=\"XLARGE-100G:4.0C:16G\""},
    }
    assert.Equal(t, except, paramValues)

    complete.CurrentArgs = "--region="
    context.command = &Command{service: "vpc", operation: "listvpcs", isMultiple: false}
    context.command.definition, err = getProductTemplate(context.command, tmpRegion)
    assert.Nil(t, err)
    paramValues = complete.completeParamValues(context, tmpRegion)
    except = []prompt.Suggest{
        {Text: "--region=\"br-iaas-odin1\""},
        {Text: "--region=\"cn-north-7\""},
    }
    assert.Equal(t, except, paramValues)

    complete.CurrentArgs = "--sendNotify="
    context.command = &Command{service: "HWCloudCliTest", operation: "AddCorpPattern/v1", isMultiple: true}
    context.command.definition, err = getProductTemplate(context.command, tmpRegion)
    assert.Nil(t, err)
    paramValues = complete.completeParamValues(context, tmpRegion)
    except = []prompt.Suggest{
        {Text: "--sendNotify=false"},
        {Text: "--sendNotify=true"},
    }
    assert.Equal(t, except, paramValues)

    complete.CurrentArgs = "--country="
    paramValues = complete.completeParamValues(context, tmpRegion)
    except = []prompt.Suggest{
        {Text: "--country=\"chinaPR\""},
    }
    assert.Equal(t, except, paramValues)
}

func TestGetParamValueFromYaml(t *testing.T) {
    param := meta.InnerParam{
        ParamName: "test",
        ParamType: string(booleanType),
    }
    paramValues := getParamValueFromYaml(param, "--test=")
    except := []prompt.Suggest{
        {Text: "--test=false"},
        {Text: "--test=true"},
    }
    assert.Equal(t, except, paramValues)
    param = meta.InnerParam{
        ParamName: "test",
        ParamType: string(stringType),
        EnumValue: []interface{}{"zh-CN", "en-US"},
    }
    paramValues = getParamValueFromYaml(param, "--test=")
    except = []prompt.Suggest{
        {Text: "--test=\"en-US\""},
        {Text: "--test=\"zh-CN\""},
    }
    assert.Equal(t, except, paramValues)
    param = meta.InnerParam{
        ParamName: "test",
        ParamType: string(stringType),
        Default:   "chinaPR",
    }
    paramValues = getParamValueFromYaml(param, "--test=")
    except = []prompt.Suggest{
        {Text: "--test=\"chinaPR\""},
    }
    assert.Equal(t, except, paramValues)
}

func TestCompleteRegionValue(t *testing.T) {
    complete := Complete{
        CurrentArgs: util.NullString,
        Parameter:   []string{"--region=cn-xx-2"},
    }
    regionList := &meta.ApiRegionList{
        RegionList: []string{
            "cn-north-7",
        },
    }
    suggests := complete.completeRegionValue(0, "cn-xx-2", regionList)
    except := []prompt.Suggest{
        {Text: "--cli-region=\"cn-north-7\""},
    }
    assert.ElementsMatch(t, except, suggests)

    complete.CurrentArgs = "--cl"
    complete.Parameter = []string{"--cc=vv", "--region=cn-xx-3", "--test.1=vv"}
    regionList.RegionList = []string{"cn-xx-4", "cn-xx-2"}
    suggests = complete.completeRegionValue(1, "cn-xx-3", regionList)
    except = []prompt.Suggest{
        {Text: "--cli-region=\"cn-xx-2\""},
        {Text: "--cli-region=\"cn-xx-4\""},
    }
    assert.ElementsMatch(t, except, suggests)

    complete.CurrentArgs = "--reg"
    complete.Parameter = []string{"--reg"}
    regionList.RegionList = []string{"cn-xx-7", "cn-xx-1"}
    suggests = complete.completeRegionValue(-1, "cn-xx-2", regionList)
    except = []prompt.Suggest{
        {Text: "--region=\"cn-xx-1\""},
        {Text: "--region=\"cn-xx-7\""},
    }
    assert.ElementsMatch(t, except, suggests)

    complete.CurrentArgs = "--cli-region=c"
    complete.Parameter = []string{"--region=cn-xx-2", "--cli-region=c"}
    regionList.RegionList = []string{"cn-xx-7", "cn-xx-1"}
    suggests = complete.completeRegionValue(-2, "c", regionList)
    except = []prompt.Suggest{
        {Text: "--cli-region=\"cn-xx-1\""},
        {Text: "--cli-region=\"cn-xx-7\""},
    }
    assert.ElementsMatch(t, except, suggests)

    complete.CurrentArgs = "--r"
    complete.Parameter = []string{"--r", "--cli-region=cn-xx-2"}
    regionList.RegionList = []string{"cn-xx-7", "cn-xx-1"}
    suggests = complete.completeRegionValue(-2, "cn-xx-2", regionList)
    assert.Nil(t, suggests)
}

func TestCompleteSysParamValues(t *testing.T) {
    complete := &Complete{Args: []string{"configure", "set"}, CurrentArgs: "--lang"}
    suggests := complete.completeSysParamValues(false)
    assert.Len(t, suggests, 0)

    complete.CurrentArgs = "--="
    suggests = complete.completeSysParamValues(false)
    assert.Len(t, suggests, 0)

    complete.CurrentArgs = "--cli-lang="
    suggests = complete.completeSysParamValues(false)
    assert.Len(t, suggests, 2)
    assert.Equal(t, "--cli-lang=\"cn\"", suggests[0].Text)
    assert.Equal(t, "--cli-lang=\"en\"", suggests[1].Text)

    complete.CurrentArgs = "--cli-custom="
    suggests = complete.completeSysParamValues(false)
    assert.Len(t, suggests, 2)
    assert.Equal(t, "--cli-custom=\"false\"", suggests[0].Text)
    assert.Equal(t, "--cli-custom=\"true\"", suggests[1].Text)

    suggests = complete.completeSysParamValues(true)
    assert.Len(t, suggests, 1)
    assert.Equal(t, "--cli-custom=\"false\"", suggests[0].Text)
}

func TestCheckSysParamLegal(t *testing.T) {
    complete := &Complete{Parameter: []string{"--cli-access-key=", "--Help"}, CurrentArgs: "--cli-lang"}
    legal := complete.checkSysParamLegal(paramCommandForComplete)
    assert.True(t, legal)

    complete.CurrentArgs = "--cli-lang="
    legal = complete.checkSysParamLegal(paramCommandForComplete)
    assert.False(t, legal)

    complete.Parameter = []string{"--cli-access-key=ss", "--help", "--level=info"}
    complete.CurrentArgs = "--profile="
    legal = complete.checkSysParamLegal(paramCommandForComplete)
    assert.False(t, legal)

    complete.Parameter = []string{"-Y", "--debug"}
    complete.CurrentArgs = "--c"
    legal = complete.checkSysParamLegal([]string{clear})
    assert.True(t, legal)

    complete.Parameter = []string{"--cli-access-key=ss", "--help", "--cli-region=xx"}
    complete.CurrentArgs = "--cli-profile="
    confParameter, ok := confParameters[config.SetOperation]
    assert.True(t, ok)
    if !ok {
        return
    }
    legal = complete.checkSysParamLegal(confParameter)
    assert.True(t, legal)

    complete.Parameter = []string{"--cli-custom=true", "--help", "--cli-region=xx"}
    legal = complete.checkSysParamLegal(confParameter)
    assert.True(t, legal)
}

func TestServiceAutoComplete(t *testing.T) {
    autoCompleteCommand := &Command{isAutoComplete: true}
    complete := &Complete{Args: []string{"log", "set"}}
    suggest := complete.serviceAutoComplete(autoCompleteCommand)
    assert.Len(t, suggest, 4)

    complete = &Complete{Args: []string{"log", "set"}, Parameter: []string{"--level=info", "--Help"}, CurrentArgs: "--max-"}
    suggest = complete.serviceAutoComplete(autoCompleteCommand)
    assert.Len(t, suggest, 0)

    complete = &Complete{Args: []string{"log", "set"}, Parameter: []string{"--level=info", "--deBug", "--max-file-num=ss"}, CurrentArgs: "--max-"}
    suggest = complete.serviceAutoComplete(autoCompleteCommand)
    assert.Len(t, suggest, 2)

    complete = &Complete{Args: []string{"meta"}, Parameter: []string{"-Y", "--deBug"}, CurrentArgs: "--c"}
    suggest = complete.serviceAutoComplete(autoCompleteCommand)
    assert.Len(t, suggest, 1)

    complete = &Complete{Args: []string{"meta"}, Parameter: []string{"-Y", "--deBug", "--clear"}, CurrentArgs: "--c"}
    suggest = complete.serviceAutoComplete(autoCompleteCommand)
    assert.Len(t, suggest, 0)
}

func TestParamEqualsSysCommandParam(t *testing.T) {
    inputParam := "--hElp"
    paramKey, _ := getParamDetail(inputParam)
    equal := paramEqualsSysCommandParam(paramKey, "--help")
    assert.True(t, equal)

    inputParam = "--help=cc"
    paramKey, _ = getParamDetail(inputParam)
    equal = paramEqualsSysCommandParam(paramKey, "--help")
    assert.False(t, equal)

    inputParam = "-Y"
    paramKey, _ = getParamDetail(inputParam)
    equal = paramEqualsSysCommandParam(paramKey, "-y")
    assert.True(t, equal)

    inputParam = "--region=rr"
    paramKey, _ = getParamDetail(inputParam)
    equal = paramEqualsSysCommandParam(paramKey, "--region")
    assert.True(t, equal)

    inputParam = "--Region=rr"
    paramKey, _ = getParamDetail(inputParam)
    equal = paramEqualsSysCommandParam(paramKey, "--region")
    assert.False(t, equal)
}

func TestBuildSysParamValueSuggest(t *testing.T) {
    userParam := meta.UserParams{}
    suggests, matched := buildSysParamValueSuggest("hElp", false, userParam)
    assert.Len(t, suggests, 0)
    assert.False(t, matched)

    suggests, matched = buildSysParamValueSuggest("level", false, userParam)
    assert.Len(t, suggests, 3)
    assert.True(t, matched)

    suggests, matched = buildSysParamValueSuggest(config.LangWithCli, false, userParam)
    assert.Len(t, suggests, 2)
    assert.True(t, matched)

    suggests, matched = buildSysParamValueSuggest("Lang", false, userParam)
    assert.Len(t, suggests, 0)
    assert.False(t, matched)
    _ = meta.SetDefaultPath()
    configPath := filepath.Join(meta.GetRootPath(), "config.json")
    util.RemovePath(configPath)
    suggests, matched = buildSysParamValueSuggest(config.ProfileFieldWithCli, true, userParam)
    assert.Len(t, suggests, 0)
    assert.True(t, matched)

    suggests, matched = buildSysParamValueSuggest(config.CustomFlagWithCli, true, userParam)
    assert.Len(t, suggests, 1)
    assert.True(t, matched)
}

func TestCompleteMetaParam(t *testing.T) {
    suggest := completeMetaParam([]string{"-Y", "--deBug"})
    assert.Len(t, suggest, 1)

    suggest = completeMetaParam([]string{"--Help"})
    assert.Len(t, suggest, 0)

    suggest = completeMetaParam([]string{"--aa"})
    assert.Len(t, suggest, 0)

    suggest = completeMetaParam([]string{"--clear"})
    assert.Len(t, suggest, 0)
}

func TestBuildConfigureOperateSuggests(t *testing.T) {
    suggest := buildConfigureOperateSuggests()
    assert.Len(t, suggest, 6)
    assert.Equal(t, config.InitOperation, suggest[0].Text)
    assert.Equal(t, util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP), suggest[0].Description)
}

func TestBuildAutoCompleteOperateSuggests(t *testing.T) {
    suggest := buildAutoCompleteOperateSuggests()
    assert.Len(t, suggest, 2)
    assert.Equal(t, config.On, suggest[0].Text)
    assert.Equal(t, util.GetMessage(util.MSG_AUTO_COMPLETE_ON_USAGE_TIP), suggest[0].Description)
}

func TestBuildSystemCommandSuggest(t *testing.T) {
    suggest := buildSystemCommandSuggest()
    assert.Len(t, suggest, 7)
    assert.Equal(t, configureOperate, suggest[0].Text)
    assert.Equal(t, util.GetMessage(util.MSG_CONFIG_HELP_TIP), suggest[0].Description)
    assert.Equal(t, templateOperate, suggest[6].Text)
    assert.Equal(t, util.GetMessage(util.MSG_TEMPLATE_HELP_TIP), suggest[6].Description)
}

func TestCompleteProjectID(t *testing.T) {
    tmpInteractiveMode := util.InteractiveMode
    util.InteractiveMode = false
    param := meta.InnerParam{ParamName: userProjectId, Position: string(path)}
    completed := completeProjectID("DevCloud", param)
    assert.False(t, completed)

    completed = completeProjectID("Test", param)
    assert.False(t, completed)

    param.ParamName = paramProjectIdWithCli
    completed = completeProjectID("Test", param)
    assert.False(t, completed)

    param.ParamName = userProjectId
    param.Position = string(query)
    completed = completeProjectID("Test", param)
    assert.False(t, completed)

    util.InteractiveMode = true
    param.ParamName = userProjectId
    param.Position = string(path)
    completed = completeProjectID("DevCloud", param)
    assert.False(t, completed)

    completed = completeProjectID("Test", param)
    assert.True(t, completed)
    util.InteractiveMode = tmpInteractiveMode
}

func TestCompleteProjectIDValue(t *testing.T) {
    context := initializeNewCLIContext()
    context.inputParams[config.ProfileField] = &meta.UserParamValue{Value: "test", HasParsed: true}
    regionValue := &meta.UserParamValue{Value: "br-iaas-odin1", HasParsed: true}
    suggests := completeProjectIDValue(context, regionValue)
    assert.Len(t, suggests, 0)

    context.inputParams = meta.UserParams{
        config.AccessKey: &meta.UserParamValue{Value: "xxx", HasParsed: true},
        config.SecretKey: &meta.UserParamValue{Value: "xxx", HasParsed: true},
    }
    suggests = completeProjectIDValue(context, regionValue)
    assert.Len(t, suggests, 0)
}

func TestUnquoteValue(t *testing.T) {
    value := unquoteValue("ss")
    assert.Equal(t, "ss", value)
    value = unquoteValue("\"ss\"")
    assert.Equal(t, "ss", value)
    value = unquoteValue("\"ss")
    assert.Equal(t, "\"ss", value)
}

func TestBuildCtxParam(t *testing.T) {
    getProjectIdCtx := initializeNewCLIContext()
    context := initializeNewCLIContext()
    context.inputParams = meta.UserParams{
        config.AccessKey:        &meta.UserParamValue{Value: "sss", HasParsed: true},
        config.AccessKeyWithCli: &meta.UserParamValue{Value: "rrr", HasParsed: true},
        config.ModeWithCli:      &meta.UserParamValue{Value: "xxx", HasParsed: true},
    }
    err := buildCtxParam(context, getProjectIdCtx)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, getProjectIdCtx.options, 1)
    assert.Len(t, getProjectIdCtx.authParams, 1)

    getProjectIdCtx.authParams = meta.UserParams{}
    getProjectIdCtx.options = meta.UserParams{}
    context.inputParams = meta.UserParams{
        config.SecretKey:        &meta.UserParamValue{Value: "sss", HasParsed: true},
        config.AccessKeyWithCli: &meta.UserParamValue{Value: "rrr", HasParsed: true},
        config.ModeWithCli:      &meta.UserParamValue{Value: "xxx", HasParsed: true},
        config.ProfileField:     &meta.UserParamValue{Value: "uu", HasParsed: true},
        config.UserNameWithCli:  &meta.UserParamValue{Value: "ttt", HasParsed: true},
        config.UserName:         &meta.UserParamValue{Value: "eee", HasParsed: true},
    }
    err = buildCtxParam(context, getProjectIdCtx)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, getProjectIdCtx.options, 2)
    assert.Len(t, getProjectIdCtx.authParams, 3)
}

func TestBuildPromptProjectIdProfile(t *testing.T) {
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    context := initializeNewCLIContext()
    context.inputParams = meta.UserParams{
        config.SecretKey:        &meta.UserParamValue{Value: "sss", HasParsed: true},
        config.AccessKeyWithCli: &meta.UserParamValue{Value: "rrr", HasParsed: true},
        config.ModeWithCli:      &meta.UserParamValue{Value: "xxx", HasParsed: true},
        config.UserNameWithCli:  &meta.UserParamValue{Value: "ttt", HasParsed: true},
        config.UserName:         &meta.UserParamValue{Value: "eee", HasParsed: true},
        config.Password:         &meta.UserParamValue{Value: "aaa", HasParsed: true},
    }
    currentProfile := &config.Profile{Region: defaultRegionValue}
    err := buildPromptProjectIdProfile(context, currentProfile, regionValue)
    assert.Nil(t, err)
    assert.Equal(t, meta.AkSk, currentProfile.AuthMode)

    context.inputParams[config.ProfileField] = &meta.UserParamValue{Value: "\"uuu\"", HasParsed: true}
    currentProfile = &config.Profile{Region: defaultRegionValue}
    err = buildPromptProjectIdProfile(context, currentProfile, regionValue)
    assert.Nil(t, err)
    assert.Equal(t, meta.AkSk, currentProfile.AuthMode)
}

func TestProjectIdIsPrompted(t *testing.T) {
    tmpProjectIDs := promptProjectIDs
    promptProjectIDs = []string{}
    params := meta.UserParams{
        userProjectId: &meta.UserParamValue{Value: "\"sss\"", HasParsed: true}}
    hasPrompted := projectIdIsPrompted(params)
    assert.False(t, hasPrompted)

    hasPrompted = projectIdIsPrompted(meta.UserParams{})
    assert.False(t, hasPrompted)

    promptProjectIDs = append(promptProjectIDs, "sss")
    hasPrompted = projectIdIsPrompted(params)
    assert.True(t, hasPrompted)

    params[userProjectId] = &meta.UserParamValue{Value: "sss", HasParsed: true}
    hasPrompted = projectIdIsPrompted(params)
    assert.True(t, hasPrompted)

    hasPrompted = projectIdIsPrompted(meta.UserParams{})
    assert.False(t, hasPrompted)
    assert.Len(t, promptProjectIDs, 0)
    promptProjectIDs = tmpProjectIDs
}
