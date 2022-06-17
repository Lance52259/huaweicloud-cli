// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "github.com/c-bata/go-prompt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "testing"
)

var (
    currentInnerParams = []meta.InnerParam{
        {ParamName: "aa"},
        {ParamName: "id.[N]", ParamType: string(arrayStringType)},
        {ParamName: "id.[N].[N]", ParamType: string(arrayStringType), MaxItems: 2},
        {ParamName: "id.{*}"},
        {ParamName: "test.{*}.[N]", ParamType: string(arrayStringType)},
        {ParamName: "group.[N].id", ParamType: string(arrayStringType)},
        {ParamName: "test.test1"},
    }
)

func TestGetHiddenParams(t *testing.T) {
    complete := Complete{Parameter: []string{"--region=cc", "--id.1=cc", "--idd.aa=ww", "--test.test1=uu"}}
    context := initializeNewCLIContext()
    itemParamMap := make(map[string]string, len(complete.Parameter))
    userDefinedParamMap := make(map[string]string, len(complete.Parameter))
    context.inputParams = meta.UserParams{config.Region: &meta.UserParamValue{Value: "cc", HasParsed: true}}
    _, _, err := complete.getHiddenParams(context, itemParamMap, userDefinedParamMap)
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, "id.1")).Error())

    context.inputParams = meta.UserParams{
        config.Region: &meta.UserParamValue{Value: "cc", HasParsed: true},
        "id.1":        &meta.UserParamValue{Value: "cc", HasParsed: true},
        "idd.aa":      &meta.UserParamValue{Value: "ww", HasParsed: true},
        "test.test1":  &meta.UserParamValue{Value: "uu", HasParsed: true},
    }
    context.command = &Command{service: "HWCloudCliTest", definition: &meta.ApiDefinition{Params: currentInnerParams}, isAutoComplete: true}
    parseCompleteParameter(complete.Parameter, context)
    _, _, err = complete.getHiddenParams(context, itemParamMap, userDefinedParamMap)
    assert.NotNil(t, err)

    complete.Parameter = []string{"--region=cc", "--id.{*}=ss", paramHelp, util.ParamDryRun}
    context.inputParams = meta.UserParams{
        config.Region:    &meta.UserParamValue{Value: "cc", HasParsed: true},
        "id.{*}":         &meta.UserParamValue{Value: "ss", HasParsed: true},
        paramHelp:        &meta.UserParamValue{Value: util.NullString, HasParsed: true},
        util.ParamDryRun: &meta.UserParamValue{Value: util.NullString, HasParsed: true},
    }
    context.command.isHelp = true
    parseCompleteParameter(complete.Parameter, context)
    cleanParamMap(itemParamMap, userDefinedParamMap)
    hidden, hasRegion, err := complete.getHiddenParams(context, itemParamMap, userDefinedParamMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.True(t, hasRegion)
    assert.ElementsMatch(t, append(hiddenParams, config.Region, paramHelp, util.ParamDryRun), hidden)
    assert.Len(t, itemParamMap, 0)
    assert.Len(t, userDefinedParamMap, 1)
}

func TestGetHiddenParamsArray(t *testing.T) {
    complete := Complete{Parameter: []string{"--aa=bb", "--id.1=cc", "--id.{*}=vv", "--group.1.id=rr", "--group.2.id=rr"}}
    itemParamMap := make(map[string]string, len(complete.Parameter))
    userDefinedParamMap := make(map[string]string, len(complete.Parameter))
    context := initializeNewCLIContext()
    context.command = &Command{service: "HWCloudCliTest", definition: &meta.ApiDefinition{Params: currentInnerParams}, isAutoComplete: true}
    parseCompleteParameter(complete.Parameter, context)
    hidden, hasRegion, err := complete.getHiddenParams(context, itemParamMap, userDefinedParamMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.False(t, hasRegion)
    assert.ElementsMatch(t, append(hiddenParams, "aa"), hidden)
    assert.Len(t, itemParamMap, 2)
    assert.Equal(t, "id.1", itemParamMap["id.[N]"])
    assert.Equal(t, "group.2.id", itemParamMap["group.[N].id"])
    assert.Len(t, userDefinedParamMap, 1)

    complete.Parameter = []string{"--aa=bb", "--id.1=cc", "--id.{*}=vv", "--group.[N].id=rr"}
    parseCompleteParameter(complete.Parameter, context)
    cleanParamMap(itemParamMap, userDefinedParamMap)
    _, _, err = complete.getHiddenParams(context, itemParamMap, userDefinedParamMap)
    assert.NotNil(t, err)

    complete.Parameter = []string{"--region=cc", "--group.2.id=rr", "--group.1.id=rr", "--group.3.id=rr", "--id.{*}=vv", "--test.test1=uu"}
    parseCompleteParameter(complete.Parameter, context)
    cleanParamMap(itemParamMap, userDefinedParamMap)
    hidden, hasRegion, err = complete.getHiddenParams(context, itemParamMap, userDefinedParamMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.True(t, hasRegion)
    assert.ElementsMatch(t, append(hiddenParams, "region", "test.test1"), hidden)
    assert.Len(t, itemParamMap, 1)
    assert.Equal(t, "group.3.id", itemParamMap["group.[N].id"])
    assert.Len(t, userDefinedParamMap, 1)

    context.command.service = meetingServer
    complete.Parameter = []string{"--aa=bb", "--id.1=cc", "--id.2=rc", "--id.{*}=vv", "--id.nn=vv", "--test.bb.1=mm"}
    parseCompleteParameter(complete.Parameter, context)
    cleanParamMap(itemParamMap, userDefinedParamMap)
    hidden, hasRegion, err = complete.getHiddenParams(context, itemParamMap, userDefinedParamMap)
    assert.Nil(t, err)
    if err == nil {
        assert.False(t, hasRegion)
        assert.ElementsMatch(t, append(denyAkSkHiddenParams, "aa"), hidden)
        assert.Len(t, itemParamMap, 1)
        assert.Equal(t, "id.2", itemParamMap["id.[N]"])
        assert.Len(t, userDefinedParamMap, 2)
    }
}

// 清空map内容的同时，不改变map的地址
func cleanParamMap(itemParamMap, userDefinedParamMap map[string]string) {
    for k := range itemParamMap {
        delete(itemParamMap, k)
    }
    for k := range userDefinedParamMap {
        delete(userDefinedParamMap, k)
    }
}

func parseCompleteParameter(params []string, context *Context) {
    for _, param := range params {
        paramKey, paramValue := getParamDetail(param)
        if paramKey == paramHelp && paramValue == util.NullString {
            context.command.isHelp = true
        }
        context.inputParams[paramKey] = &meta.UserParamValue{Value: paramValue, HasParsed: true}
    }
}

func TestItemParamKey(t *testing.T) {
    itemParamMap := map[string]string{}
    param := meta.InnerParam{
        ParamName: "a.[N].b",
        ParamType: string(arrayStringType),
        MaxItems:  3,
    }
    suggests := ItemParamKey(itemParamMap, param, "test description")
    assert.Len(t, suggests, 1)
    assert.Equal(t, "--a.1.b", suggests[0].Text)

    itemParamMap["a.[N].b"] = "a.1.b"
    suggests = ItemParamKey(itemParamMap, param, "test description")
    assert.Len(t, suggests, 1)
    assert.Equal(t, "--a.2.b", suggests[0].Text)

    itemParamMap["a.[N].b"] = "a.3.b"
    suggests = ItemParamKey(itemParamMap, param, "test description")
    assert.Len(t, suggests, 0)

    itemParamMap = map[string]string{"a.[N].b.[N]": "a.1.b.2"}
    param.ParamName = "a.[N].b.[N]"
    suggests = ItemParamKey(itemParamMap, param, "test description")
    assert.Len(t, suggests, 2)
    assert.Equal(t, "--a.1.b.3", suggests[0].Text)
    assert.Equal(t, "--a.2.b.1", suggests[1].Text)

    param.MaxItems = 2
    itemParamMap = map[string]string{"a.[N].b.[N]": "a.1.b.2"}
    suggests = ItemParamKey(itemParamMap, param, "test description")
    assert.Len(t, suggests, 1)
    assert.Equal(t, "--a.2.b.1", suggests[0].Text)

    itemParamMap = map[string]string{"[N].a.[N].b.[N]": "1.a.1.b.3"}
    param.ParamName = "[N].a.[N].b.[N]"
    suggests = ItemParamKey(itemParamMap, param, "test description")
    assert.Len(t, suggests, 2)
    assert.Equal(t, "--1.a.2.b.1", suggests[0].Text)
    assert.Equal(t, "--2.a.1.b.1", suggests[1].Text)
}

func TestGetApiParamPrompts(t *testing.T) {
    complete := &Complete{Parameter: []string{}}
    compCommand := &Command{service: "HWCloudCliTest", definition: &meta.ApiDefinition{Params: currentInnerParams}, isAutoComplete: true, serviceCategory: "category"}
    context := initializeNewCLIContext()
    context.command = compCommand
    prompts := complete.getApiParamPrompts(context, []prompt.Suggest{})
    assert.Len(t, prompts, 8)

    compCommand.definition.Params = append(compCommand.definition.Params, meta.InnerParam{ParamName: config.SystemProjectId, ParamType: string(stringType)})
    prompts = complete.getApiParamPrompts(context, []prompt.Suggest{})
    assert.Len(t, prompts, 9)

    compCommand.definition.Params = append(compCommand.definition.Params, meta.InnerParam{ParamName: "test", ParamType: util.ParamTypeNonFlag + string(stringType)})
    prompts = complete.getApiParamPrompts(context, []prompt.Suggest{})
    assert.Len(t, prompts, 10)

    complete.Parameter = []string{"--cli-region=aa"}
    parseCompleteParameter(complete.Parameter, context)
    prompts = complete.getApiParamPrompts(context, []prompt.Suggest{})
    assert.Len(t, prompts, 9)

    complete.Parameter = []string{"--region=aa"}
    parseCompleteParameter(complete.Parameter, context)
    prompts = complete.getApiParamPrompts(context, []prompt.Suggest{})
    assert.Len(t, prompts, 9)

    complete.Parameter = []string{"--region=aa", "--id.1=cc"}
    parseCompleteParameter(complete.Parameter, context)
    prompts = complete.getApiParamPrompts(context, []prompt.Suggest{})
    assert.Len(t, prompts, 9)

    complete.Parameter = []string{"--region=aa", "--id.1.1=cc"}
    parseCompleteParameter(complete.Parameter, context)
    prompts = complete.getApiParamPrompts(context, []prompt.Suggest{})
    assert.Len(t, prompts, 10)

    complete.Parameter = []string{"--region=aa", "--aa=bb", "--id.1.1=cc", "--id.1.2=cc"}
    parseCompleteParameter(complete.Parameter, context)
    prompts = complete.getApiParamPrompts(context, []prompt.Suggest{})
    assert.Len(t, prompts, 8)

    complete.Parameter = []string{"--region=aa", "--aa=bb", "--id.1.1=cc", "--id.1.2=cc", "--test.{*}.1=yy"}
    parseCompleteParameter(complete.Parameter, context)
    prompts = complete.getApiParamPrompts(context, []prompt.Suggest{})
    assert.Len(t, prompts, 8)

    complete.Parameter = []string{"--region=aa", "--aa=bb", "--id.1.1=cc", "--id.1.2=cc", "--test.{*}.bb=yy"}
    parseCompleteParameter(complete.Parameter, context)
    prompts = complete.getApiParamPrompts(context, []prompt.Suggest{})
    assert.Len(t, prompts, 0)
}

func TestCheckInputParamAllowForCliParam(t *testing.T) {
    paramValue := &meta.UserParamValue{Value: util.NullString, HasParsed: true}
    command := &Command{isAutoComplete: true, definition: &meta.ApiDefinition{Params: []meta.InnerParam{}}}
    userParams, err := parseInputParamToUserParams(command, []string{"--hElp", "-Y", "--dryRun"})
    assert.Nil(t, err)
    if err != nil {
        return
    }
    compContext := initializeCLIContext(command, nil, userParams)
    for userParamKey, userParamValue := range compContext.inputParams {
        matchedParam, isItemParam, err := checkInputParamAllow(compContext, userParamKey, userParamValue)
        assert.Nil(t, err)
        if err != nil {
            return
        }
        assert.Equal(t, userParamKey, matchedParam)
        assert.False(t, isItemParam)
    }

    matchedParam, isItemParam, err := checkInputParamAllow(compContext, util.ParamDryRun, paramValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, util.ParamDryRun, matchedParam)
    assert.False(t, isItemParam)

    _, _, err = checkInputParamAllow(compContext, config.Region, paramValue)
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.Region)).Error())

    _, _, err = checkInputParamAllow(compContext, userProjectId, paramValue)
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, userProjectId)).Error())

    matchedParam, isItemParam, err = checkInputParamAllow(compContext, userProjectId, &meta.UserParamValue{Value: "test", HasParsed: true})
    assert.Nil(t, err)
    assert.Equal(t, userProjectId, matchedParam)
    assert.False(t, isItemParam)

    compContext.inputParams[config.RegionWithCli] = &meta.UserParamValue{Value: "cn-xxxx-3", IsCustom: false, IsEncrypt: false, HasParsed: true}
    matchedParam, isItemParam, err = checkInputParamAllow(compContext, config.Region, paramValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, config.Region, matchedParam)
    assert.False(t, isItemParam)

    _, _, err = checkInputParamAllow(compContext, config.RegionWithCli, paramValue)
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.RegionWithCli)).Error())

    compContext.inputParams[config.AccessKey] = &meta.UserParamValue{Value: "custom.ak", IsCustom: true, IsEncrypt: false, HasParsed: false}
    _, _, err = checkInputParamAllow(compContext, config.AccessKey, &meta.UserParamValue{Value: util.NullString, HasParsed: false, IsCustom: true})
    assert.Contains(t, err.Error(), util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
}

func TestCheckInputParamAllowForApiParam(t *testing.T) {
    paramValue := &meta.UserParamValue{Value: util.NullString, HasParsed: true}
    command := &Command{isAutoComplete: true, definition: &meta.ApiDefinition{Params: []meta.InnerParam{}}}
    userParams, err := parseInputParamToUserParams(command, []string{})
    assert.Nil(t, err)
    if err != nil {
        return
    }
    compContext := initializeCLIContext(command, nil, userParams)
    compContext.command.definition.Params = []meta.InnerParam{
        {ParamName: "b.c.c", Position: paramPositionBody}, {ParamName: "c.d", Position: paramPositionQuery}}
    matchedParam, isItemParam, err := checkInputParamAllow(compContext, "b.c.c", paramValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "b.c.c", matchedParam)
    assert.False(t, isItemParam)

    matchedParam, isItemParam, err = checkInputParamAllow(compContext, "c.d", paramValue)
    assert.NotNil(t, err)
    assert.Equal(t, "c.d", matchedParam)
    assert.False(t, isItemParam)

    paramValue.Value = "test"
    compContext.command.definition.Params = []meta.InnerParam{
        {ParamName: "a.[N].b", ParamType: string(arrayStringType)}, {ParamName: "a.{*}.b"}}
    matchedParam, isItemParam, err = checkInputParamAllow(compContext, "a.1.b", paramValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "a.[N].b", matchedParam)
    assert.True(t, isItemParam)

    matchedParam, isItemParam, err = checkInputParamAllow(compContext, "a.[N].b", paramValue)
    assert.NotNil(t, err)
    assert.Equal(t, "a.[N].b", matchedParam)
    assert.False(t, isItemParam)

    matchedParam, isItemParam, err = checkInputParamAllow(compContext, "a.cc.b", paramValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "a.{*}.b", matchedParam)
    assert.False(t, isItemParam)

    matchedParam, isItemParam, err = checkInputParamAllow(compContext, "a.cc.b.3", paramValue)
    assert.NotNil(t, err)
    assert.Equal(t, util.NullString, matchedParam)
    assert.False(t, isItemParam)
}

func TestCheckItemParamKeyValid(t *testing.T) {
    param := meta.InnerParam{ParamName: "{*}.[N].bb"}
    paramKey, isItemParam, err := checkItemParamKeyValid("aa.[N].bb", param)
    assert.NotNil(t, err)
    assert.Equal(t, param.ParamName, paramKey)
    assert.False(t, isItemParam)

    paramKey, isItemParam, err = checkItemParamKeyValid("aa.2.bb", param)
    assert.Nil(t, err)
    assert.Equal(t, "{*}.[N].bb", paramKey)
    assert.False(t, isItemParam)

    param.ParamName = "{*}.{*}.bb"
    paramKey, isItemParam, err = checkItemParamKeyValid("aa.[N].bb", param)
    assert.Nil(t, err)
    assert.Equal(t, "{*}.{*}.bb", paramKey)
    assert.False(t, isItemParam)

    param.ParamName = "[N].[N].bb"
    paramKey, isItemParam, err = checkItemParamKeyValid("1.2.bb", param)
    assert.Nil(t, err)
    assert.Equal(t, "[N].[N].bb", paramKey)
    assert.True(t, isItemParam)

    param.ParamName = "aa.cc.bb"
    paramKey, isItemParam, err = checkItemParamKeyValid("aa.cc.bb", param)
    assert.Nil(t, err)
    assert.Equal(t, "aa.cc.bb", paramKey)
    assert.False(t, isItemParam)

}

func TestReplaceSpecialCharacters(t *testing.T) {
    characters := replaceSpecialCharacters("测试特殊符号替换")
    assert.Equal(t, "测试特殊符号替换", characters)
    characters = replaceSpecialCharacters("测试\t特殊\t符号\t替换\t")
    assert.Equal(t, "测试特殊符号替换", characters)
    characters = replaceSpecialCharacters("•测试特殊符号替换1,•测试特殊符号替换2")
    assert.Equal(t, "测试特殊符号替换1,测试特殊符号替换2", characters)
}

func TestCheckSysParamLegal(t *testing.T) {
    complete := &Complete{Parameter: []string{"--cli-access-key=", "--Help"}, CurrentArgs: "--cli-lang",
        userParams: meta.UserParams{config.AccessKeyWithCli: &meta.UserParamValue{Value: util.NullString, IsCustom: false}}}
    legal := complete.checkSysParamLegal(OptionsLibForHelp)
    assert.True(t, legal)

    complete.CurrentArgs = "--cli-lang="
    legal = complete.checkSysParamLegal(OptionsLibForHelp)
    assert.False(t, legal)

    complete.Parameter = []string{"--cli-access-key=ss", paramHelp, "--level=info"}
    complete.userParams = meta.UserParams{config.AccessKeyWithCli: &meta.UserParamValue{Value: "ss", IsCustom: false},
        config.Level: &meta.UserParamValue{Value: util.InfoLevel, IsCustom: false}}
    complete.CurrentArgs = "--profile="
    legal = complete.checkSysParamLegal(OptionsLibForHelp)
    assert.False(t, legal)

    complete.Parameter = []string{"-Y", util.ParamDebug}
    complete.userParams = meta.UserParams{yes: &meta.UserParamValue{Value: util.NullString, IsCustom: false},
        util.ParamDebug: &meta.UserParamValue{Value: util.NullString, IsCustom: false}}
    complete.CurrentArgs = "--c"
    legal = complete.checkSysParamLegal([]string{config.OutputRows, clear})
    assert.True(t, legal)

    complete.Parameter = []string{"--cli-access-key=ss", paramHelp, "--cli-region=xx"}
    complete.userParams = meta.UserParams{config.AccessKeyWithCli: &meta.UserParamValue{Value: "ss", IsCustom: false},
        config.RegionWithCli: &meta.UserParamValue{Value: "xx", IsCustom: false}}
    complete.CurrentArgs = "--cli-profile="
    confParameter, ok := config.ConfigureCmdParams[config.SetOperation]
    assert.True(t, ok)
    if !ok {
        return
    }
    legal = complete.checkSysParamLegal(confParameter)
    assert.True(t, legal)

    complete.Parameter = []string{"--cli-custom=true", paramHelp, "--cli-region=xx"}
    complete.userParams = meta.UserParams{config.CustomFlagWithCli: &meta.UserParamValue{Value: util.TrueStr, IsCustom: false},
        config.RegionWithCli: &meta.UserParamValue{Value: "xx", IsCustom: false}}
    legal = complete.checkSysParamLegal(confParameter)
    assert.True(t, legal)
}

func TestIsConflictParam(t *testing.T) {
    isConflict := isConflictParam(config.CustomFlagWithCli, util.TrueStr, config.ModeWithCli)
    assert.True(t, isConflict)
    isConflict = isConflictParam(config.CustomFlagWithCli, util.NullString, config.UserNameWithCli)
    assert.False(t, isConflict)
    isConflict = isConflictParam(config.AccessKeyWithCli, util.NullString, config.UserNameWithCli)
    assert.True(t, isConflict)
    isConflict = isConflictParam(config.UserNameWithCli, util.NullString, config.AccessKeyWithCli)
    assert.True(t, isConflict)
    isConflict = isConflictParam(config.JsonFilterWithCli, util.NullString, config.OutputColsWithCli)
    assert.True(t, isConflict)
    isConflict = isConflictParam(config.OutputColsWithCli, util.NullString, config.JsonFilterWithCli)
    assert.True(t, isConflict)
    isConflict = isConflictParam(config.OutputColsWithCli, util.NullString, config.OutputRowsWithCli)
    assert.False(t, isConflict)
    isConflict = isConflictParam(config.SourceProfile, util.NullString, config.DomainWithCli)
    assert.True(t, isConflict)
    isConflict = isConflictParam(config.SecurityTokenWithCli, util.NullString, config.XAuthTokenWithCli)
    assert.True(t, isConflict)
}

func TestCheckSysParamLegalWhenOnlyService(t *testing.T) {
    complete := &Complete{Args: []string{updateOperate}, userParams: map[string]*meta.UserParamValue{
        util.ParamDebug: {Value: util.NullString, HasParsed: true}, paramHelp: {Value: util.NullString, HasParsed: true}}}
    result := complete.checkSysParamLegalWhenOnlyService(updateOperate)
    assert.True(t, result)
    complete.Args = []string{autoCompleteOperate}
    result = complete.checkSysParamLegalWhenOnlyService(updateOperate)
    assert.True(t, result)
    complete.userParams[config.Region] = &meta.UserParamValue{Value: util.NullString, HasParsed: true}
    result = complete.checkSysParamLegalWhenOnlyService(updateOperate)
    assert.False(t, result)
    complete.Args = []string{autoCompleteOperate}
    result = complete.checkSysParamLegalWhenOnlyService(updateOperate)
    assert.False(t, result)
}
