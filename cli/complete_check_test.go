// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
	"fmt"
	"github.com/c-bata/go-prompt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"testing"
)

var (
	currentInnerParams = []meta.InnerParam{
		{ParamName: "aa"},
		{ParamName: "id.[N]", ParamType: string(model.ArrayStringType)},
		{ParamName: "id.[N].[N]", ParamType: string(model.ArrayStringType), MaxItems: 2},
		{ParamName: "id.{*}"},
		{ParamName: "test.{*}.[N]", ParamType: string(model.ArrayStringType)},
		{ParamName: "group.[N].id", ParamType: string(model.ArrayStringType)},
		{ParamName: "test.test1"},
	}
)

func TestGetHiddenParams(t *testing.T) {
	complete := Complete{Parameter: []string{"--region=cc", "--id.1=cc", "--idd.aa=ww", "--test.test1=uu"}}
	context := model.InitializeNewCLIContext()
	itemParamMap := make(map[string]string, len(complete.Parameter))
	userDefinedParamMap := make(map[string]string, len(complete.Parameter))
	context.InputParams = meta.UserParams{config.Region: &meta.UserParamValue{Value: "cc", HasParsed: true}}
	_, _, err := complete.getHiddenParams(context, itemParamMap, userDefinedParamMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, "id.1")))

	context.InputParams = meta.UserParams{
		config.Region: &meta.UserParamValue{Value: "cc", HasParsed: true},
		"id.1":        &meta.UserParamValue{Value: "cc", HasParsed: true},
		"idd.aa":      &meta.UserParamValue{Value: "ww", HasParsed: true},
		"test.test1":  &meta.UserParamValue{Value: "uu", HasParsed: true},
	}
	context.Command = &model.Command{Service: "HWCloudCliTest", Definition: &meta.ApiDefinition{Params: currentInnerParams}, IsAutoComplete: true}
	parseCompleteParameter(complete.Parameter, context)
	_, _, err = complete.getHiddenParams(context, itemParamMap, userDefinedParamMap)
	assert.NotNil(t, err)

	complete.Parameter = []string{"--region=cc", "--id.{*}=ss", model.ParamHelp, util.ParamDryRun}
	context.InputParams = meta.UserParams{
		config.Region:    &meta.UserParamValue{Value: "cc", HasParsed: true},
		"id.{*}":         &meta.UserParamValue{Value: "ss", HasParsed: true},
		model.ParamHelp:  &meta.UserParamValue{Value: util.NullString, HasParsed: true},
		util.ParamDryRun: &meta.UserParamValue{Value: util.NullString, HasParsed: true},
	}
	context.Command.IsHelp = true
	parseCompleteParameter(complete.Parameter, context)
	cleanParamMap(itemParamMap, userDefinedParamMap)
	hidden, hasRegion, err := complete.getHiddenParams(context, itemParamMap, userDefinedParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, hasRegion)
	assert.ElementsMatch(t, append(hiddenParams, config.Region, model.ParamHelp, util.ParamDryRun), hidden)
	assert.Len(t, itemParamMap, 0)
	assert.Len(t, userDefinedParamMap, 1)
}

func TestGetHiddenParamsArray(t *testing.T) {
	complete := Complete{Parameter: []string{"--aa=bb", "--id.1=cc", "--id.{*}=vv", "--group.1.id=rr", "--group.2.id=rr"}}
	itemParamMap := make(map[string]string, len(complete.Parameter))
	userDefinedParamMap := make(map[string]string, len(complete.Parameter))
	context := model.InitializeNewCLIContext()
	context.Command = &model.Command{Service: "HWCloudCliTest", Definition: &meta.ApiDefinition{Params: currentInnerParams}, IsAutoComplete: true}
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

	context.Command.Service = meetingServer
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

func parseCompleteParameter(params []string, context *model.Context) {
	for _, param := range params {
		paramKey, paramValue := model.GetParamDetail(param)
		if paramKey == model.ParamHelp && paramValue == util.NullString {
			context.Command.IsHelp = true
		}
		context.InputParams[paramKey] = &meta.UserParamValue{Value: paramValue, HasParsed: true}
	}
}

func TestItemParamKey(t *testing.T) {
	itemParamMap := map[string]string{}
	param := meta.InnerParam{
		ParamName: "a.[N].b",
		ParamType: string(model.ArrayStringType),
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
	compCommand := &model.Command{Service: "HWCloudCliTest", Definition: &meta.ApiDefinition{Params: currentInnerParams}, IsAutoComplete: true, ServiceCategory: "category"}
	context := model.InitializeNewCLIContext()
	context.Command = compCommand
	prompts := complete.getApiParamPrompts(context, []prompt.Suggest{})
	assert.Len(t, prompts, 8)

	compCommand.Definition.Params = append(compCommand.Definition.Params, meta.InnerParam{ParamName: config.SystemProjectId, ParamType: string(model.StringType)})
	prompts = complete.getApiParamPrompts(context, []prompt.Suggest{})
	assert.Len(t, prompts, 9)

	compCommand.Definition.Params = append(compCommand.Definition.Params, meta.InnerParam{ParamName: "test", ParamType: util.ParamTypeNonFlag + string(model.StringType)})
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
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn,
		ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{})
	ctx.Command.IsAutoComplete = true
	ctx.Command.Definition = &meta.ApiDefinition{Params: []meta.InnerParam{}}
	ctx.InputParams = meta.UserParams{
		model.ParamHelp:  &meta.UserParamValue{Value: util.NullString, HasParsed: true},
		model.Yes:        &meta.UserParamValue{Value: util.NullString, HasParsed: true},
		util.ParamDryRun: &meta.UserParamValue{Value: util.NullString, HasParsed: true},
	}
	for userParamKey, userParamValue := range ctx.InputParams {
		matchedParam, isItemParam, err := checkInputParamAllow(ctx, userParamKey, userParamValue)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Equal(t, userParamKey, matchedParam)
		assert.False(t, isItemParam)
	}

	matchedParam, isItemParam, err := checkInputParamAllow(ctx, util.ParamDryRun, paramValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.ParamDryRun, matchedParam)
	assert.False(t, isItemParam)

	_, _, err = checkInputParamAllow(ctx, config.Region, paramValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.Region)))

	_, _, err = checkInputParamAllow(ctx, model.UserProjectId, paramValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, model.UserProjectId)))

	matchedParam, isItemParam, err = checkInputParamAllow(ctx, model.UserProjectId, &meta.UserParamValue{Value: "test", HasParsed: true})
	assert.Nil(t, err)
	assert.Equal(t, model.UserProjectId, matchedParam)
	assert.False(t, isItemParam)

	ctx.InputParams[config.RegionWithCli] = &meta.UserParamValue{Value: "cn-xxxx-3", IsCustom: false, IsEncrypt: false, HasParsed: true}
	matchedParam, isItemParam, err = checkInputParamAllow(ctx, config.Region, paramValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, config.Region, matchedParam)
	assert.False(t, isItemParam)

	_, _, err = checkInputParamAllow(ctx, config.RegionWithCli, paramValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.RegionWithCli)))

	ctx.InputParams[config.AccessKey] = &meta.UserParamValue{Value: "custom.ak", IsCustom: true, IsEncrypt: false, HasParsed: false}
	_, _, err = checkInputParamAllow(ctx, config.AccessKey, &meta.UserParamValue{Value: util.NullString, HasParsed: false, IsCustom: true})
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
	}
}

func TestCheckInputParamAllowForApiParam(t *testing.T) {
	paramValue := &meta.UserParamValue{Value: util.NullString, HasParsed: true}
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	ctx.Command.IsAutoComplete = true
	ctx.Command.Definition = &meta.ApiDefinition{Params: []meta.InnerParam{
		{ParamName: "b.c.c", Position: model.ParamPositionBody}, {ParamName: "c.d", Position: model.ParamPositionQuery}}}

	matchedParam, isItemParam, err := checkInputParamAllow(ctx, "b.c.c", paramValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "b.c.c", matchedParam)
	assert.False(t, isItemParam)

	matchedParam, isItemParam, err = checkInputParamAllow(ctx, "c.d", paramValue)
	assert.NotNil(t, err)
	assert.Equal(t, "c.d", matchedParam)
	assert.False(t, isItemParam)

	paramValue.Value = "test"
	ctx.Command.Definition.Params = []meta.InnerParam{
		{ParamName: "a.[N].b", ParamType: string(model.ArrayStringType)}, {ParamName: "a.{*}.b"}}
	matchedParam, isItemParam, err = checkInputParamAllow(ctx, "a.1.b", paramValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "a.[N].b", matchedParam)
	assert.True(t, isItemParam)

	matchedParam, isItemParam, err = checkInputParamAllow(ctx, "a.[N].b", paramValue)
	assert.NotNil(t, err)
	assert.Equal(t, "a.[N].b", matchedParam)
	assert.False(t, isItemParam)

	matchedParam, isItemParam, err = checkInputParamAllow(ctx, "a.cc.b", paramValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "a.{*}.b", matchedParam)
	assert.False(t, isItemParam)

	matchedParam, isItemParam, err = checkInputParamAllow(ctx, "a.cc.b.3", paramValue)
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
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	ctx.InputParams = meta.UserParams{config.AccessKeyWithCli: &meta.UserParamValue{Value: util.NullString, IsCustom: false}}
	complete := &Complete{Parameter: []string{"--cli-access-key=", "--Help"}, CurrentArgs: "--cli-lang"}
	legal := complete.checkSysParamLegal(ctx, OptionsLibForHelp)
	assert.True(t, legal)

	complete.CurrentArgs = "--cli-lang="
	legal = complete.checkSysParamLegal(ctx, OptionsLibForHelp)
	assert.False(t, legal)

	complete.Parameter = []string{"--cli-access-key=ss", model.ParamHelp, "--level=info"}
	ctx.InputParams = meta.UserParams{config.AccessKeyWithCli: &meta.UserParamValue{Value: "ss", IsCustom: false},
		config.Level: &meta.UserParamValue{Value: util.InfoLevel, IsCustom: false}}
	complete.CurrentArgs = "--profile="
	legal = complete.checkSysParamLegal(ctx, OptionsLibForHelp)
	assert.False(t, legal)

	complete.Parameter = []string{"-Y", util.ParamDebug}
	ctx.InputParams = meta.UserParams{model.Yes: &meta.UserParamValue{Value: util.NullString, IsCustom: false},
		util.ParamDebug: &meta.UserParamValue{Value: util.NullString, IsCustom: false}}
	complete.CurrentArgs = "--c"
	legal = complete.checkSysParamLegal(ctx, []string{config.OutputRows, model.Clear})
	assert.True(t, legal)

	complete.Parameter = []string{"--cli-access-key=ss", model.ParamHelp, "--cli-region=xx"}
	ctx.InputParams = meta.UserParams{config.AccessKeyWithCli: &meta.UserParamValue{Value: "ss", IsCustom: false},
		config.RegionWithCli: &meta.UserParamValue{Value: "xx", IsCustom: false}}
	complete.CurrentArgs = "--cli-profile="
	confParameter, ok := config.ConfigureCmdParams[config.SetOperation]
	assert.True(t, ok)
	if !ok {
		return
	}
	legal = complete.checkSysParamLegal(ctx, confParameter)
	assert.True(t, legal)

	complete.Parameter = []string{"--cli-custom=true", model.ParamHelp, "--cli-region=xx"}
	ctx.InputParams = meta.UserParams{config.CustomFlagWithCli: &meta.UserParamValue{Value: util.TrueStr, IsCustom: false},
		config.RegionWithCli: &meta.UserParamValue{Value: "xx", IsCustom: false}}
	legal = complete.checkSysParamLegal(ctx, confParameter)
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
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{})
	ctx.Command.Service = model.UpdateOperate
	ctx.InputParams = map[string]*meta.UserParamValue{
		util.ParamDebug: {Value: util.NullString, HasParsed: true}, model.ParamHelp: {Value: util.NullString, HasParsed: true}}
	complete := &Complete{Args: []string{model.UpdateOperate}}
	result := complete.checkSysParamLegalWhenOnlyService(ctx)
	assert.True(t, result)
	complete.Args = []string{model.AutoCompleteOperate}
	result = complete.checkSysParamLegalWhenOnlyService(ctx)
	assert.True(t, result)
	ctx.InputParams[config.Region] = &meta.UserParamValue{Value: util.NullString, HasParsed: true}
	result = complete.checkSysParamLegalWhenOnlyService(ctx)
	assert.False(t, result)
	complete.Args = []string{model.AutoCompleteOperate}
	result = complete.checkSysParamLegalWhenOnlyService(ctx)
	assert.False(t, result)
}
