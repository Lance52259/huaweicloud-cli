// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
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
    complete := ParseCompletion(util.NullString, "0")
    assert.Nil(t, complete)
    complete = ParseCompletion("test", "aa")
    assert.Nil(t, complete)
    complete = ParseCompletion(" ", "0")
    assert.Equal(t, &Complete{}, complete)
    line := util.CliShortName + " --help css ShowPolicy "
    complete = ParseCompletion(line, strconv.Itoa(len(line)))
    completion := &Complete{
        Args:        []string{"css", "ShowPolicy",},
        CurrentArgs: util.NullString,
        Parameter:   []string{paramHelp},
    }
    assert.Equal(t, completion, complete)
}

func TestAutoCompletion(t *testing.T) {
    SetCliLogger()
    commandLind := util.CliShortName + " --help "
    complete := ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
    suggests := complete.AutoCompletion()
    assert.True(t, len(suggests) >= 7)

    commandLind = util.CliShortName + " --"
    complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
    suggests = complete.AutoCompletion()
    assert.Contains(t, suggests, prompt.Suggest{Text: paramHelp, Description: util.GetMessage(util.MSG_HELP_USAGE_TIP)})

    commandLind = util.CliShortName + " -y --debug --help IAM KeystoneListProjects "
    complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
    suggests = complete.AutoCompletion()
    assert.Len(t, suggests, 2)
    if len(suggests) != 2 {
        return
    }
    assert.Contains(t, suggests[0].Text, paramRegionWithCli+util.EqualSign)

    commandLind = util.CliShortName + " HWCloudCliTest Add"
    complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
    suggests = complete.AutoCompletion()
    assert.Contains(t, suggests, prompt.Suggest{Text: "AddCorpPattern", Description: "AddCorpPattern"})

    commandLind = util.CliShortName + " --cli-lang="
    complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
    suggests = complete.AutoCompletion()
    assert.Len(t, suggests, 0)

    commandLind = util.CliShortName + " -- "
    complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
    suggests = complete.AutoCompletion()
    assert.Len(t, suggests, 0)

    commandLind = util.CliShortName + " update "
    complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
    suggests = complete.AutoCompletion()
    assert.Len(t, suggests, len(config.UpdateParams))

    commandLind = util.CliShortName + " --cli-mode="
    complete = ParseCompletion(commandLind, strconv.Itoa(len(commandLind)))
    suggests = complete.AutoCompletion()
    assert.Len(t, suggests, len(config.ModeList))
    config.TimeoutMap[config.ReadTimeout] = config.DefaultReadTimeout * time.Second
    config.TimeoutMap[config.ConnectTimeout] = config.DefaultConnectTimeout * time.Second
}

func TestGetPromptSuggest(t *testing.T) {
    tempInteractive := util.InteractiveMode
    util.InteractiveMode = true
    autoCompleteCommand := &Command{}
    paramList := []string{config.ProfileFieldWithCli, config.Interactive}
    complete := &Complete{}
    result := complete.getSysCommandPromptSuggest(paramList, autoCompleteCommand)
    expectedResult := []prompt.Suggest{
        {Text: util.ParamPrefix + config.ProfileFieldWithCli, Description: util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIP)},
        {Text: util.ParamInteractive, Description: util.GetMessage(util.MSG_INTERACTIVE_USAGE_TIP)}}
    assert.Equal(t, expectedResult, result)

    complete.userParams = meta.UserParams{"--deBug": &meta.UserParamValue{Value: util.NullString, IsCustom: false},
        config.RegionWithCli: &meta.UserParamValue{Value: "xx", IsCustom: false}}
    result = complete.getSysCommandPromptSuggest(OptionsLibForHelp, autoCompleteCommand)
    assert.Len(t, result, len(OptionsLibForHelp)-2)
    assert.NotContains(t, result, prompt.Suggest{Text: util.ParamDebug, Description: util.GetMessage(util.MSG_DEBUG_USAGE_TIP)})
    assert.NotContains(t, result, prompt.Suggest{Text: paramRegionWithCli, Description: util.GetMessage(util.MSG_REGION_USAGE_TIP)})
    assert.Contains(t, result, prompt.Suggest{Text: util.ParamPrefix + config.ProfileFieldWithCli, Description: util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIP)})

    complete.userParams = meta.UserParams{config.RegionWithCli: &meta.UserParamValue{Value: "xx", IsCustom: false}}
    autoCompleteCommand.isHelp = true
    result = complete.getSysCommandPromptSuggest(OptionsLibForHelp, autoCompleteCommand)
    assert.Len(t, result, 0)
    autoCompleteCommand.isHelp = false

    complete.Parameter = []string{"--Debug", "--level=ss", "--cli-profile=xx"}
    userParams, err := parseInputParamToUserParams(autoCompleteCommand, complete.Parameter)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    complete.userParams = userParams
    result = complete.getSysCommandPromptSuggest(OptionsLibForHelp, autoCompleteCommand)
    assert.Len(t, result, len(OptionsLibForHelp)-2)
    assert.Contains(t, result, prompt.Suggest{Text: util.ParamPrefix + config.UserNameWithCli, Description: util.GetMessage(util.MSG_OUTPUT_USERNAME_USAGE_TIP)})

    complete.userParams = meta.UserParams{config.ModeWithCli: &meta.UserParamValue{Value: "AKSK", IsCustom: false}}
    autoCompleteCommand.service = configureOperate
    autoCompleteCommand.operation = config.SetOperation
    result = complete.getSysCommandPromptSuggest(config.ConfigureSetParams, autoCompleteCommand)
    assert.Len(t, result, len(config.ConfigureSetParams)-2)
    assert.NotContains(t, result, prompt.Suggest{Text: util.ParamPrefix + config.CustomFlagWithCli, Description: util.GetMessage(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIP)})
    assert.Contains(t, result, prompt.Suggest{Text: util.ParamPrefix + config.ProfileFieldWithCli, Description: util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIP)})

    complete.userParams = meta.UserParams{config.CustomFlagWithCli: &meta.UserParamValue{Value: util.TrueStr, IsCustom: false}}
    autoCompleteCommand.operation = config.DeleteOperation
    result = complete.getSysCommandPromptSuggest(config.ConfigureDeleteParams, autoCompleteCommand)
    assert.Len(t, result, len(config.ConfigureDeleteParams)-1)
    assert.NotContains(t, result, prompt.Suggest{Text: util.ParamPrefix + config.CustomFlagWithCli, Description: util.GetMessage(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIP)})
    assert.Contains(t, result, prompt.Suggest{Text: util.ParamPrefix + config.ProfileFieldWithCli, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIP)})
    util.InteractiveMode = tempInteractive
}

func TestParseLineForAutoCompletion(t *testing.T) {
    line := util.CliShortName + " css ShowPolicy "
    result := parseLineForAutoCompletion(line, len(line))
    expectResult := []string{util.CliShortName, "css", "ShowPolicy", ""}
    assert.Equal(t, expectResult, result)

    line = util.CliShortName + ` ELB CreateCertificate/v3 --cli-region="br-iaas-odin1" --certificate.certificate="\naa" --dryrun --project_id=4ff018c314844f5fbaed94936df31948`
    result = parseLineForAutoCompletion(line, len(line))
    expectResult = []string{
        util.CliShortName, "ELB", "CreateCertificate/v3", "--cli-region=\"br-iaas-odin1\"", "--certificate.certificate=\"\\naa\"", "--dryrun", "--project_id=4ff018c314844f5fbaed94936df31948"}
    assert.Equal(t, expectResult, result)

    line = util.CliShortName + "    configure set "
    result = parseLineForAutoCompletion(line, len(line))
    expectResult = []string{util.CliShortName, configureOperate, config.SetOperation, util.NullString}
    assert.Equal(t, expectResult, result)

    line = util.CliShortName + ` vpc "listvpcs" --project_name="\" ="\"" " --project_id="\" ="\"" `
    result = parseLineForAutoCompletion(line, len(line))
    expectResult = []string{
        util.CliShortName,
        "vpc",
        "\"listvpcs\"",
        "--project_name=\"\\\" =\"\\\"\" \"",
        "--project_id=\"\\\" =\"\\\"\" ",
    }
    assert.Equal(t, expectResult, result)

    line = util.CliShortName + ` SMN PublishMessage --message_structure="{ \"hps\": { \"msg\": { \"type\": 1, \"body\": { \"key\": \"value\" } } } }" --mess_struct="{ "hps": { "msg": { "type": 1, "body": { "key": "value" } } } }" `
    result = parseLineForAutoCompletion(line, len(line))
    expectResult = []string{
        util.CliShortName,
        "SMN",
        "PublishMessage",
        "--message_structure=\"{ \\\"hps\\\": { \\\"msg\\\": { \\\"type\\\": 1, \\\"body\\\": { \\\"key\\\": \\\"value\\\" } } } }\"",
        "--mess_struct=\"{ \"hps\": { \"msg\": { \"type\": 1, \"body\": { \"key\": \"value\" } } } }\"",
        "",
    }
    assert.Equal(t, expectResult, result)

}

func TestGetServiceParam(t *testing.T) {
    tempLang := util.Language
    util.Language = util.LangCn
    autoCommand := &Command{service: "test"}
    complete := &Complete{Parameter: []string{"--cli-region=br-iaas-odin1"},
        userParams: meta.UserParams{config.RegionWithCli: &meta.UserParamValue{Value: "br-iaas-odin1", IsCustom: false}}}
    result := complete.getServiceParam(autoCommand)
    assert.Len(t, result, 0)
    autoCommand = &Command{service: "HWCloudCliTest", operation: "test/v1"}
    result = complete.getServiceParam(autoCommand)
    assert.Len(t, result, 0)
    autoCommand = &Command{service: "HWCloudCliTest", operation: "AddResource/v1"}
    complete.CurrentArgs = "--project-id=test"
    result = complete.getServiceParam(autoCommand)
    assert.Len(t, result, 0)
    complete.CurrentArgs = util.NullString
    result = complete.getServiceParam(autoCommand)
    expectedResult := []prompt.Suggest{
        {Text: "--X-Access-Token", Description: "(required) [string] token鉴权"},
        {Text: "--corp_id", Description: "(required) [string] 企业id"},
        {Text: "--1.count", Description: "(required) [integer] 资源数量"},
        {Text: "--1.expireDate", Description: "(required) [integer] 到期时间,utc时间戳"},
        {Text: "--1.type", Description: "(required) [string] 资源类型,前台通过查询接口返回该sp支持售卖的资源在界面上做相应屏蔽,当前为枚举类型."},
    }
    assert.Equal(t, expectedResult, result)
    autoCommand.isHelp = true
    result = complete.getServiceParam(autoCommand)
    assert.Len(t, result, 0)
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

func forGetConfigParamTest() map[string][]prompt.Suggest {
    buildConfigParamPromptsForTest()
    buildLogParamPromptsForTest()
    return map[string][]prompt.Suggest{
        config.SetOperation:    configSetResult,
        config.ListOperation:   configListResult,
        config.ShowOperation:   configShowResult,
        config.DeleteOperation: configDeleteResult,
    }
}

func buildConfigParamPromptsForTest() {
    configSetResult = []prompt.Suggest{}
    reservedParamOptions := config.GetSysParamDescTip()
    for _, param := range config.ConfigureSetParams {
        paramWithCli, ok := config.ReservedParamLib[param]
        if ok {
            param = paramWithCli
        }
        configSetResult = append(configSetResult, prompt.Suggest{Text: util.ParamPrefix + param, Description: reservedParamOptions[param]})
    }
    configListResult = []prompt.Suggest{
        {Text: util.ParamPrefix + config.CustomFlagWithCli, Description: util.GetMessage(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIP)},
        {Text: util.ParamPrefix + config.OutputWithCli, Description: util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIP, config.BracketSliceToString(config.OutputFormatList))},
        {Text: util.ParamPrefix + config.QueryWithCli, Description: util.GetMessage(util.MSG_QUERY_USAGE_TIP)},
        {Text: util.ParamPrefix + config.OutputNumWithCli, Description: util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIP)},
    }
    configShowResult = []prompt.Suggest{
        {Text: util.ParamPrefix + config.ProfileFieldWithCli, Description: util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIP)},
        {Text: util.ParamPrefix + config.CustomFlagWithCli, Description: util.GetMessage(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIP)},
        {Text: util.ParamPrefix + config.OutputWithCli, Description: util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIP, config.BracketSliceToString(config.OutputFormatList))},
        {Text: util.ParamPrefix + config.QueryWithCli, Description: util.GetMessage(util.MSG_QUERY_USAGE_TIP)},
        {Text: util.ParamPrefix + config.OutputNumWithCli, Description: util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIP)},
    }
    configDeleteResult = []prompt.Suggest{
        {Text: util.ParamPrefix + config.ProfileFieldWithCli, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIP)},
        {Text: util.ParamPrefix + config.CustomFlagWithCli, Description: util.GetMessage(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIP)},
        {Text: util.ParamPrefix + config.CustomKeyWithCli, Description: util.GetMessage(util.MSG_CUSTOM_PARAM_KEY_USAGE_TIP)},
    }
}

func buildLogParamPromptsForTest() {
    logSetResult = []prompt.Suggest{
        {Text: util.ParamPrefix + config.Level, Description: util.GetMessageWithOneParam(util.MSG_LOG_LEVEL_USAGE_TIP, config.BracketSliceToString(config.LevelList))},
        {Text: util.ParamPrefix + config.MaxFileSize, Description: util.GetMessage(util.MSG_LOG_MAX_FILE_SIZE_USAGE_TIP)},
        {Text: util.ParamPrefix + config.MaxFileNum, Description: util.GetMessage(util.MSG_LOG_MAX_FILE_NUM_USAGE_TIP)},
        {Text: util.ParamPrefix + config.RetentionPeriod, Description: util.GetMessage(util.MSG_LOG_RETENTION_PERIOD_USAGE_TIP)},
    }
}

func forGetMetaParamTest() map[string][]prompt.Suggest {
    metaDownloadResult := []prompt.Suggest{
        {Text: util.ParamPrefix + config.SkipSecureVerify, Description: util.GetMessage(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIP)},
        {Text: util.ParamPrefix + config.ProfileFieldWithCli, Description: util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIP)},
        {Text: util.ParamPrefix + config.ReadTimeoutWithCli, Description: util.GetMessageWithTwoParam(util.MSG_READ_TIMEOUT_USAGE_TIP, strconv.Itoa(config.MinTimeout), strconv.Itoa(config.DefaultReadTimeout))},
        {Text: util.ParamPrefix + config.ConnectTimeoutWithCli, Description: util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_USAGE_TIP, strconv.Itoa(config.MinTimeout), strconv.Itoa(config.DefaultConnectTimeout))},
    }
    return map[string][]prompt.Suggest{
        config.ClearOperation:    {},
        config.DownloadOperation: metaDownloadResult,
    }
}

func forGetTemplateParamTest() map[string][]prompt.Suggest {
    templateListResult = []prompt.Suggest{
        {Text: util.ParamPrefix + config.ProfileFieldWithCli, Description: util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIP)},
        {Text: util.ParamPrefix + config.SkipSecureVerify, Description: util.GetMessage(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIP)},
        {Text: util.ParamPrefix + config.OutputWithCli, Description: util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIP, config.BracketSliceToString(config.OutputFormatList))},
        {Text: util.ParamPrefix + config.QueryWithCli, Description: util.GetMessage(util.MSG_QUERY_USAGE_TIP)},
        {Text: util.ParamPrefix + config.OutputNumWithCli, Description: util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIP)},
        {Text: util.ParamPrefix + config.ReadTimeoutWithCli, Description: util.GetMessageWithTwoParam(util.MSG_READ_TIMEOUT_USAGE_TIP, strconv.Itoa(config.MinTimeout), strconv.Itoa(config.DefaultReadTimeout))},
        {Text: util.ParamPrefix + config.ConnectTimeoutWithCli, Description: util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_USAGE_TIP, strconv.Itoa(config.MinTimeout), strconv.Itoa(config.DefaultConnectTimeout))},
    }
    templateDownloadResult = []prompt.Suggest{
        {Text: util.ParamPrefix + config.TemplateId, Description: util.GetMessage(util.MSG_TEMPLATE_ID_USAGE_TIP)},
        {Text: util.ParamPrefix + config.DownloadPath, Description: util.GetMessage(util.MSG_TEMPLATE_DOWNLOADPATH_USAGE_TIP)},
        {Text: util.ParamPrefix + config.ProfileFieldWithCli, Description: util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIP)},
        {Text: util.ParamPrefix + config.SkipSecureVerify, Description: util.GetMessage(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIP)},
        {Text: util.ParamPrefix + config.ReadTimeoutWithCli, Description: util.GetMessageWithTwoParam(util.MSG_READ_TIMEOUT_USAGE_TIP, strconv.Itoa(config.MinTimeout), strconv.Itoa(config.DefaultReadTimeout))},
        {Text: util.ParamPrefix + config.ConnectTimeoutWithCli, Description: util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_USAGE_TIP, strconv.Itoa(config.MinTimeout), strconv.Itoa(config.DefaultConnectTimeout))},
    }
    return map[string][]prompt.Suggest{
        config.ListOperation:     templateListResult,
        config.DownloadOperation: templateDownloadResult,
    }
}

func TestGetSystemCommandParamForException(t *testing.T) {
    complete := &Complete{}
    var result []prompt.Suggest
    autoCompleteCommand := &Command{}
    result = complete.getSystemCommandParam(autoCompleteCommand)
    assert.Len(t, result, 0)
    autoCompleteCommand = &Command{service: configureOperate, operation: config.SetOperation}
    complete.userParams = meta.UserParams{"test": &meta.UserParamValue{Value: "cn", HasParsed: true}}
    result = complete.getSystemCommandParam(autoCompleteCommand)
    assert.Len(t, result, 0)
    complete.userParams = make(meta.UserParams, 0)
    complete.CurrentArgs = "--cli-lang="
    result = complete.getSystemCommandParam(autoCompleteCommand)
    assert.Equal(t, []prompt.Suggest([]prompt.Suggest{prompt.Suggest{Text: "--cli-lang=\"cn\"", Description: ""}, prompt.Suggest{Text: "--cli-lang=\"en\"", Description: ""}}), result)
}

func TestGetSystemCommandParam(t *testing.T) {
    tempLang := util.Language
    complete := &Complete{}
    var result []prompt.Suggest
    autoCompleteCommand := &Command{}
    for _, v := range []string{util.LangCn, util.LangEn} {
        util.Language = v
        configParamPrompt := forGetConfigParamTest()
        templateParamPrompt := forGetTemplateParamTest()
        metaParamPrompt := forGetMetaParamTest()
        autoCompleteCommand.service = configureOperate
        for _, val := range []string{config.SetOperation, config.ListOperation, config.ShowOperation, config.DeleteOperation, config.InitOperation, config.TestOperation, config.DefaultProfile} {
            autoCompleteCommand.operation = val
            result = complete.getSystemCommandParam(autoCompleteCommand)
            suggests, ok := configParamPrompt[val]
            if !ok {
                suggests = []prompt.Suggest{}
            }
            assert.EqualValues(t, suggests, result)
        }

        autoCompleteCommand.service = logOperate
        autoCompleteCommand.operation = config.SetOperation
        result = complete.getSystemCommandParam(autoCompleteCommand)
        assert.Equal(t, logSetResult, result)

        autoCompleteCommand.operation = config.ShowOperation
        result = complete.getSystemCommandParam(autoCompleteCommand)
        assert.Empty(t, result)

        autoCompleteCommand.service = templateOperate
        for _, val := range []string{config.ListOperation, config.DownloadOperation} {
            autoCompleteCommand.operation = val
            result = complete.getSystemCommandParam(autoCompleteCommand)
            assert.Equal(t, templateParamPrompt[val], result)
        }

        autoCompleteCommand.service = metaOperate
        for _, val := range []string{config.ClearOperation, config.DownloadOperation} {
            autoCompleteCommand.operation = val
            result = complete.getSystemCommandParam(autoCompleteCommand)
            assert.Equal(t, metaParamPrompt[val], result)
        }
    }
    util.Language = tempLang
}

func TestGetSystemParam(t *testing.T) {
    complete := Complete{Args: []string{configureOperate}, CurrentArgs: util.NullString}
    command := &Command{service: configureOperate}
    param := complete.getSystemParam(command)
    expectResult := []prompt.Suggest{
        {Text: config.InitOperation, Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP)},
        {Text: config.SetOperation, Description: util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIP)},
        {Text: config.ListOperation, Description: util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIP)},
        {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP)},
        {Text: config.DeleteOperation, Description: util.GetMessage(util.MSG_CONFIG_DELETE_USAGE_TIP)},
        {Text: config.TestOperation, Description: util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIP)},
        {Text: config.ClearOperation, Description: util.GetMessage(util.MSG_CONFIG_CLEAR_USAGE_TIP)},
    }
    assert.Equal(t, expectResult, param)

    complete = Complete{Args: []string{metaOperate}, CurrentArgs: util.NullString}
    expectResult = []prompt.Suggest{{Text: config.DownloadOperation, Description: util.GetMessage(util.MSG_META_DOWNLOAD_USAGE_TIP)}, {Text: config.ClearOperation, Description: util.GetMessage(util.MSG_META_CLEAR_USAGE_TIP)}}
    command.service = metaOperate
    param = complete.getSystemParam(command)
    assert.Equal(t, expectResult, param)

    complete = Complete{Args: []string{autoCompleteOperate}, CurrentArgs: util.NullString}
    expectResult = []prompt.Suggest{
        {Text: config.On, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_ON_USAGE_TIP)},
        {Text: config.Off, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_OFF_USAGE_TIP)},
    }
    command.service = autoCompleteOperate
    param = complete.getSystemParam(command)
    assert.Equal(t, expectResult, param)

    complete = Complete{Args: []string{logOperate}, CurrentArgs: util.NullString}
    expectResult = []prompt.Suggest{
        {Text: config.SetOperation, Description: util.GetMessage(util.MSG_LOG_SET_USAGE_TIP)},
        {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_LOG_SHOW_USAGE_TIP)},
    }
    command.service = logOperate
    param = complete.getSystemParam(command)
    assert.Equal(t, expectResult, param)
}

func createFile(name string, content string) error {
    f, err := os.Create(name)
    if err != nil {
        return err
    }
    defer f.Close()
    err = f.Chmod(0644)
    if err != nil {
        return err
    }
    _, err = f.WriteString(fmt.Sprintf("%s\n", content))
    return err
}

func TestCombApiAndVersion(t *testing.T) {
    version := combApiAndVersion("aa", "bb")
    assert.Equal(t, "aa/bb", version)
    version = combApiAndVersion("aa", util.NullString)
    assert.Equal(t, "aa/", version)
}

func buildContextForCompleteParamValuesTest() *Context {
    context := initializeNewCLIContext()
    command := &Command{service: "HWCloudCliTest", operation: "CreateAppsV1NamespacedDeployment/v1", isMultiple: true, isAutoComplete: false}
    tmpRegion := &meta.UserParamValue{Value: "br-iaas-odin1", IsCustom: false, IsEncrypt: false, HasParsed: true}
    endpoints, err := getServiceEndpoints(command)
    if err != nil || len(endpoints.GroupList) == 0 {
        return nil
    }
    command.host = getIamHostByRegion(tmpRegion.Value, endpoints)
    if command.host == util.NullString {
        return nil
    }
    command.definition, err = getApiDetails(command)
    if err != nil {
        return nil
    }
    command.definition.Request.Host = command.host
    context.command = command
    return context
}

func TestCompleteParamValues_empty(t *testing.T) {
    complete := Complete{}
    paramValues := complete.completeParamValues(initializeNewCLIContext(), &meta.UserParamValue{})
    assert.Empty(t, paramValues)
}

func TestCompleteParamValues(t *testing.T) {
    context := buildContextForCompleteParamValuesTest()
    tmpRegion := &meta.UserParamValue{Value: "br-iaas-odin1", IsCustom: false, IsEncrypt: false, HasParsed: true}
    complete := Complete{CurrentArgs: "--="}
    paramValues := complete.completeParamValues(context, &meta.UserParamValue{})
    assert.Empty(t, paramValues)
    complete.CurrentArgs = "--flavor_id="
    paramValues = complete.completeParamValues(context, tmpRegion)
    except := []prompt.Suggest{
        {Text: "--flavor_id=\"CUSTOM-XG:X-X:X-X\""}, {Text: "--flavor_id=\"LARGE-50G:4.0C:8G\""},
        {Text: "--flavor_id=\"MICRO-5G:0.5C:1G\""}, {Text: "--flavor_id=\"SMALL-10G:1.0C:2G\""},
        {Text: "--flavor_id=\"STANDARD-30G:2.0C:4G\""}, {Text: "--flavor_id=\"XLARGE-100G:4.0C:16G\""}}
    assert.Equal(t, except, paramValues)

    complete.CurrentArgs = "--region="
    context.command = &Command{service: "vpc", operation: "NeutronCreateSubnet/v2", isMultiple: false}
    var err error
    context.command.definition, err = getApiDetails(context.command)
    assert.Nil(t, err)
    paramValues = complete.completeParamValues(context, tmpRegion)
    except = []prompt.Suggest{{Text: "--region=\"br-iaas-odin1\""}, {Text: "--region=\"cn-north-7\""}}
    assert.Equal(t, except, paramValues)

    complete.CurrentArgs = "--subnet.enable_dhcp="
    paramValues = complete.completeParamValues(context, tmpRegion)
    except = []prompt.Suggest{{Text: "--subnet.enable_dhcp=false"}, {Text: "--subnet.enable_dhcp=true"}}
    assert.Equal(t, except, paramValues)

    complete.CurrentArgs = "--subnet.ipv6_ra_mode="
    paramValues = complete.completeParamValues(context, tmpRegion)
    except = []prompt.Suggest{{Text: "--subnet.ipv6_ra_mode=\"dhcpv6-stateful\""}}
    assert.Equal(t, except, paramValues)

    complete.CurrentArgs = "--region="
    context.inputParams = meta.UserParams{userProjectId: &meta.UserParamValue{Value: "test", HasParsed: true}}
    promptProjectIDs = []string{"test"}
    paramValues = complete.completeParamValues(context, tmpRegion)
    assert.Equal(t, []prompt.Suggest{prompt.Suggest{Text: "--region=\"br-iaas-odin1\"", Description: ""}}, paramValues)
    promptProjectIDs = []string{}

    context.command.isHelp = true
    paramValues = complete.completeParamValues(context, tmpRegion)
    assert.Equal(t, []prompt.Suggest{prompt.Suggest{Text: "--region=\"br-iaas-odin1\"", Description: ""}, prompt.Suggest{Text: "--region=\"cn-north-7\"", Description: ""}}, paramValues)

    complete.CurrentArgs = "--cli-lang="
    context.command.isHelp = false
    paramValues = complete.completeParamValues(context, tmpRegion)
    assert.Equal(t, []prompt.Suggest{prompt.Suggest{Text: "--cli-lang=\"cn\"", Description: ""}, prompt.Suggest{Text: "--cli-lang=\"en\"", Description: ""}}, paramValues)

    complete.CurrentArgs = "--cc="
    paramValues = complete.completeParamValues(context, tmpRegion)
    assert.Empty(t, paramValues)

    complete.CurrentArgs = "--test="
    context.command.definition = nil
    paramValues = complete.completeParamValues(context, tmpRegion)
    assert.Empty(t, paramValues)
}

func TestGetParamValueFromYaml(t *testing.T) {
    param := meta.InnerParam{ParamName: "test", ParamType: string(booleanType)}
    paramValues := getParamValueFromYaml(param, "--test=")
    assert.Equal(t, []prompt.Suggest{{Text: "--test=false"}, {Text: "--test=true"}}, paramValues)
    param.ParamType = string(stringType)
    param.EnumValue = []interface{}{"zh-CN", "en-US"}
    paramValues = getParamValueFromYaml(param, "--test=")
    assert.Equal(t, []prompt.Suggest{{Text: "--test=\"en-US\""}, {Text: "--test=\"zh-CN\""}}, paramValues)
    param.EnumValue = nil
    param.Default = "chinaPR"
    paramValues = getParamValueFromYaml(param, "--test=")
    assert.Equal(t, []prompt.Suggest{{Text: "--test=\"chinaPR\""}}, paramValues)

    param.ParamType = string(integerType)
    param.Default = 1
    paramValues = getParamValueFromYaml(param, "--test=")
    assert.Equal(t, []prompt.Suggest{{Text: "--test=1"}}, paramValues)

    param.Default = nil
    paramValues = getParamValueFromYaml(param, "--test=")
    assert.Empty(t, paramValues)
}

func TestCompleteRegionValue(t *testing.T) {
    complete := Complete{
        CurrentArgs: util.NullString,
        Parameter:   []string{"--region=cn-xx-2"},
    }

    regionList := []string{"cn-north-7"}
    suggests := complete.completeRegionValue(config.Region, "cn-xx-2", regionList)
    except := []prompt.Suggest{
        {Text: "--cli-region=\"cn-north-7\""},
    }
    assert.ElementsMatch(t, except, suggests)

    complete.CurrentArgs = "--cl"
    complete.Parameter = []string{"--cc=vv", "--region=cn-xx-3", "--test.1=vv"}
    regionList = []string{"cn-xx-4", "cn-xx-2"}
    suggests = complete.completeRegionValue(config.Region, "cn-xx-3", regionList)
    except = []prompt.Suggest{
        {Text: "--cli-region=\"cn-xx-2\""},
        {Text: "--cli-region=\"cn-xx-4\""},
    }
    assert.ElementsMatch(t, except, suggests)

    complete.CurrentArgs = "--reg"
    complete.Parameter = []string{"--reg"}
    regionList = []string{"cn-xx-7", "cn-xx-1"}
    suggests = complete.completeRegionValue(util.NullString, "cn-xx-2", regionList)
    except = []prompt.Suggest{
        {Text: "--region=\"cn-xx-1\""},
        {Text: "--region=\"cn-xx-7\""},
    }
    assert.ElementsMatch(t, except, suggests)

    complete.CurrentArgs = "--cli-region=c"
    complete.Parameter = []string{"--region=cn-xx-2", "--cli-region=c"}
    regionList = []string{"cn-xx-7", "cn-xx-1"}
    suggests = complete.completeRegionValue(config.RegionWithCli, "c", regionList)
    except = []prompt.Suggest{
        {Text: "--cli-region=\"cn-xx-1\""},
        {Text: "--cli-region=\"cn-xx-7\""},
    }
    assert.ElementsMatch(t, except, suggests)

    complete.CurrentArgs = "--r"
    complete.Parameter = []string{"--r", "--cli-region=cn-xx-2"}
    regionList = []string{"cn-xx-7", "cn-xx-1"}
    suggests = complete.completeRegionValue(config.RegionWithCli, "cn-xx-2", regionList)
    assert.Nil(t, suggests)
}

func TestCompleteSysParamValues(t *testing.T) {
    command := &Command{service: configureOperate, operation: config.SetOperation}
    complete := &Complete{Args: []string{configureOperate, config.SetOperation}, CurrentArgs: "test"}
    suggests := complete.completeSysParamValues(command)
    assert.Len(t, suggests, 0)

    complete.CurrentArgs = "--lang"
    suggests = complete.completeSysParamValues(command)
    assert.Len(t, suggests, 0)

    complete.CurrentArgs = "--="
    suggests = complete.completeSysParamValues(command)
    assert.Len(t, suggests, 0)

    complete.CurrentArgs = "--cli-lang="
    suggests = complete.completeSysParamValues(command)
    assert.Len(t, suggests, 2)
    assert.Equal(t, "--cli-lang=\"cn\"", suggests[0].Text)
    assert.Equal(t, "--cli-lang=\"en\"", suggests[1].Text)

    complete.CurrentArgs = "--cli-custom="
    suggests = complete.completeSysParamValues(command)
    assert.Len(t, suggests, 2)
    assert.Equal(t, "--cli-custom=\"false\"", suggests[0].Text)
    assert.Equal(t, "--cli-custom=\"true\"", suggests[1].Text)

    tempInteractive := util.InteractiveMode
    util.InteractiveMode = true
    command.service = configureOperate
    command.operation = config.SetOperation
    suggests = complete.completeSysParamValues(command)
    assert.Len(t, suggests, 1)
    assert.Equal(t, "--cli-custom=\"false\"", suggests[0].Text)
    util.InteractiveMode = tempInteractive
}

func TestServiceAutoComplete(t *testing.T) {
    autoCompleteCommand := &Command{operation: config.SetOperation, isAutoComplete: true}
    complete := &Complete{Args: []string{logOperate, config.SetOperation}}
    suggest := complete.serviceAutoComplete(autoCompleteCommand)
    assert.Len(t, suggest, 0)

    autoCompleteCommand.service = logOperate
    suggest = complete.serviceAutoComplete(autoCompleteCommand)
    assert.Len(t, suggest, 4)

    complete = &Complete{Args: []string{logOperate, config.SetOperation}, Parameter: []string{"--level=info", "--Help"}, CurrentArgs: "--max-"}
    userParams, err := parseInputParamToUserParams(autoCompleteCommand, complete.Parameter)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    complete.userParams = userParams
    suggest = complete.serviceAutoComplete(autoCompleteCommand)
    assert.Len(t, suggest, 0)
    autoCompleteCommand.isHelp = false

    complete = &Complete{Args: []string{logOperate, config.SetOperation}, Parameter: []string{"--level=info", "--deBug", "--max-file-num=ss"}, CurrentArgs: "--max-"}
    userParams, err = parseInputParamToUserParams(autoCompleteCommand, complete.Parameter)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    complete.userParams = userParams
    suggest = complete.serviceAutoComplete(autoCompleteCommand)
    assert.Len(t, suggest, 2)

    complete = &Complete{Args: []string{metaOperate}, Parameter: []string{"-Y", "--deBug"}, CurrentArgs: "d"}
    userParams, err = parseInputParamToUserParams(autoCompleteCommand, complete.Parameter)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    complete.userParams = userParams
    autoCompleteCommand.service = metaOperate
    autoCompleteCommand.operation = util.NullString
    suggest = complete.serviceAutoComplete(autoCompleteCommand)
    assert.Len(t, suggest, 2)

    complete = &Complete{Args: []string{metaOperate}, Parameter: []string{"-Y", "--deBug", clear}, CurrentArgs: "--c"}
    userParams, err = parseInputParamToUserParams(autoCompleteCommand, complete.Parameter)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    complete.userParams = userParams
    suggest = complete.serviceAutoComplete(autoCompleteCommand)
    assert.Len(t, suggest, 0)
}

func TestIsTheSameParam(t *testing.T) {
    inputParam := "--hElp"
    paramKey, _ := getParamDetail(inputParam)
    equal := isTheSameParam(paramKey, config.Help)
    assert.True(t, equal)

    inputParam = "--help=cc"
    paramKey, _ = getParamDetail(inputParam)
    equal = isTheSameParam(paramKey, config.Help)
    assert.False(t, equal)

    inputParam = "-Y"
    paramKey, _ = getParamDetail(inputParam)
    equal = isTheSameParam(paramKey, yes)
    assert.True(t, equal)

    inputParam = "--cli-region=rr"
    paramKey, _ = getParamDetail(inputParam)
    equal = isTheSameParam(paramKey, config.RegionWithCli)
    assert.True(t, equal)

    inputParam = "--Region=rr"
    paramKey, _ = getParamDetail(inputParam)
    equal = isTheSameParam(paramKey, config.RegionWithCli)
    assert.False(t, equal)
}

func TestBuildSysParamValueSuggest(t *testing.T) {
    userParam := meta.UserParams{}
    util.RemovePath(filepath.Join(meta.RootPath, "config.json"))
    suggests, matched := buildSysParamValueSuggest(config.ProfileFieldWithCli, true, userParam)
    assert.Len(t, suggests, 0)
    assert.True(t, matched)

    for _, boolValue := range []bool{true, false} {
        for _, param := range []string{config.LangWithCli, config.OutputNumWithCli, config.SkipSecureVerify,
            config.OutputWithCli, config.OutputNumWithCli, config.ModeWithCli, config.Level, config.Offline} {
            suggests, matched = buildSysParamValueSuggest(param, boolValue, userParam)
            assert.True(t, matched)
            assert.Len(t, suggests, len(config.SystemParamValue[param]))
        }
        for _, param := range []string{"hElp", config.Lang, "Lang"} {
            suggests, matched = buildSysParamValueSuggest(param, boolValue, userParam)
            assert.False(t, matched)
            assert.Len(t, suggests, 0)
        }
        suggests, matched = buildSysParamValueSuggest(config.CustomFlagWithCli, boolValue, userParam)
        assert.True(t, matched)
        if boolValue {
            assert.Len(t, suggests, 1)
        } else {
            assert.Len(t, suggests, len(config.SystemParamValue[config.CustomFlagWithCli]))
        }
    }
}

func TestCompleteProjectID(t *testing.T) {
    tmpInteractiveMode := util.InteractiveMode
    util.InteractiveMode = false
    param := meta.InnerParam{ParamName: userProjectId, Position: string(path)}
    completed := completeProjectID("DevCloud", param)
    assert.False(t, completed)

    completed = completeProjectID("Test", param)
    assert.False(t, completed)

    param.ParamName = util.ParamPrefix + config.SystemProjectIdWithCli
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
    context.inputParams[config.ProfileFieldWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    regionValue := &meta.UserParamValue{Value: "br-iaas-odin1", HasParsed: true}
    suggests := completeProjectIDValue(context, regionValue)
    assert.Len(t, suggests, 0)

    context.inputParams = meta.UserParams{
        config.AccessKeyWithCli: &meta.UserParamValue{Value: "xxx", HasParsed: true},
        config.SecretKeyWithCli: &meta.UserParamValue{Value: "xxx", HasParsed: true},
    }
    suggests = completeProjectIDValue(context, regionValue)
    assert.Len(t, suggests, 0)
}

func TestBuildPromptProjectIdProfile(t *testing.T) {
    regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
    context := initializeNewCLIContext()
    context.inputParams = meta.UserParams{
        config.SecretKeyWithCli: &meta.UserParamValue{Value: "sss", HasParsed: true},
        config.AccessKeyWithCli: &meta.UserParamValue{Value: "rrr", HasParsed: true},
        config.ModeWithCli:      &meta.UserParamValue{Value: "xxx", HasParsed: true},
        config.UserNameWithCli:  &meta.UserParamValue{Value: "ttt", HasParsed: true},
        config.UserName:         &meta.UserParamValue{Value: "eee", HasParsed: true},
        config.PasswordWithCli:  &meta.UserParamValue{Value: "aaa", HasParsed: true},
    }
    _, err := buildPromptProjectIdProfile(context, regionValue)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_MODE_CANNOT_DIFFERENT_WITH_OTHERS_ERROR, string(meta.AkSk), config.ModeWithCli, string(meta.AkSk))))

    delete(context.inputParams, config.ModeWithCli)
    currentProfile, err := buildPromptProjectIdProfile(context, regionValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, meta.AkSk, currentProfile.AuthMode)

    context.inputParams[config.ProfileFieldWithCli] = &meta.UserParamValue{Value: "\"uuu\"", HasParsed: true}
    currentProfile, err = buildPromptProjectIdProfile(context, regionValue)
    assert.Nil(t, err)
    assert.Equal(t, meta.AkSk, currentProfile.AuthMode)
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

    params[userProjectId] = &meta.UserParamValue{Value: "test", HasParsed: true}
    hasPrompted = projectIdIsPrompted(params)
    assert.False(t, hasPrompted)

    hasPrompted = projectIdIsPrompted(meta.UserParams{})
    assert.False(t, hasPrompted)
    assert.Len(t, promptProjectIDs, 0)
    promptProjectIDs = tmpProjectIDs
}

func TestPrintAutoComplete(t *testing.T) {
    write.Reset()
    PrintAutoComplete(write, []prompt.Suggest{}, "sup")
    assert.Equal(t, util.NullString, write.String())
    suggests := []prompt.Suggest{{Text: "suggest", Description: "testA"}, {Text: "text", Description: "testB"}}
    PrintAutoComplete(write, suggests, "sup")
    assert.Equal(t, util.NullString, write.String())
    PrintAutoComplete(write, suggests, "sug")
    assert.Equal(t, "suggest\n", write.String())
    write.Reset()
    PrintAutoComplete(write, suggests, "te")
    assert.Equal(t, "text\n", write.String())
    suggests = []prompt.Suggest{{Text: "--cli-mode=\"AKSK\"", Description: "testA"}, {Text: "--cli-mode=\"token\"", Description: "testB"}}
    write.Reset()
    PrintAutoComplete(write, suggests, "--cli-mode=")
    assert.Equal(t, "\"AKSK\"\n\"token\"\n", write.String())
}

func TestPrintAutoCompleteForToolKit(t *testing.T) {
    write.Reset()
    PrintAutoCompleteForToolKit(write, []prompt.Suggest{}, "sup")
    assert.Equal(t, util.NullString, write.String())
    suggests := []prompt.Suggest{{Text: "suggest", Description: "testA"}, {Text: "text", Description: "testB"}}
    PrintAutoCompleteForToolKit(write, suggests, "sup")
    assert.Equal(t, "null\n", write.String())
    write.Reset()
    PrintAutoCompleteForToolKit(write, suggests, "sug")
    assert.Equal(t, "[{\"Text\":\"suggest\",\"Description\":\"testA\"}]\n", write.String())
    write.Reset()
    PrintAutoCompleteForToolKit(write, suggests, "te")
    assert.Equal(t, "[{\"Text\":\"text\",\"Description\":\"testB\"}]\n", write.String())
    suggests = []prompt.Suggest{{Text: "--cli-mode=\"AKSK\"", Description: "testA"}, {Text: "--cli-mode=\"token\"", Description: "testB"}}
    write.Reset()
    PrintAutoCompleteForToolKit(write, suggests, "--cli-mode=")
    assert.Equal(t, "[{\"Text\":\"\\\"AKSK\\\"\",\"Description\":\"testA\"},{\"Text\":\"\\\"token\\\"\",\"Description\":\"testB\"}]\n", write.String())
}

func TestIsProfileFieldRequired(t *testing.T) {
    command := &Command{service: configureOperate, operation: config.DeleteOperation}
    result := isProfileFieldRequired(command)
    assert.True(t, result)
    command.operation = config.ShowOperation
    result = isProfileFieldRequired(command)
    assert.False(t, result)
}

func TestNeedSkipCustomFlagParam(t *testing.T) {
    command := &Command{service: configureOperate, operation: config.DeleteOperation}
    result := needSkipCustomFlagParam(command)
    assert.False(t, result)
    command.operation = config.SetOperation
    tempInteractive := util.InteractiveMode
    util.InteractiveMode = true
    result = needSkipCustomFlagParam(command)
    assert.True(t, result)
    util.InteractiveMode = tempInteractive
}

func TestCompleteUpdateParam(t *testing.T) {
    command := &Command{service: updateOperate}
    complete := &Complete{Args: []string{updateOperate}}
    suggest := complete.completeUpdateParam(command)
    assert.Len(t, suggest, 4)
    assert.Contains(t, suggest, prompt.Suggest{Text: util.ParamPrefix + config.SkipSecureVerify, Description: util.GetMessage(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIP)})
    complete.userParams = meta.UserParams{config.ModeWithCli: &meta.UserParamValue{Value: util.NullString, IsCustom: false}}
    suggest = complete.completeUpdateParam(command)
    assert.Len(t, suggest, 0)
    complete.userParams = meta.UserParams{}
    complete.CurrentArgs = "--cli-skip-secure-verify="
    suggest = complete.completeUpdateParam(command)
    assert.Len(t, suggest, 2)
    assert.Contains(t, suggest, prompt.Suggest{Text: "--cli-skip-secure-verify=\"true\""})
}

func TestWithCliFirst(t *testing.T) {
    target := withCliFirst(config.Lang)
    assert.Equal(t, config.LangWithCli, target)
    target = withCliFirst(yes)
    assert.Equal(t, yes, target)
    target = withCliFirst(config.AgencyName)
    assert.Equal(t, config.AgencyName, target)
}
