// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package cli

import (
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
		{ParamName: "aa", Position: model.ParamPositionBody},
		{ParamName: "id" + util.ArraySuffix, ParamType: string(model.ArrayStringType), Position: model.ParamPositionQuery},
		{ParamName: "id" + util.ArraySuffix + util.ArraySuffix, ParamType: string(model.ArrayStringType), MaxItems: 2, Position: model.ParamPositionBody},
		{ParamName: "id." + util.ParamObject, Position: model.ParamPositionBody},
		{ParamName: "test." + util.ParamObject + util.ArraySuffix, ParamType: string(model.ArrayStringType), Position: model.ParamPositionBody},
		{ParamName: "group" + util.ArraySuffix + ".id", ParamType: string(model.ArrayStringType), Position: model.ParamPositionBody},
		{ParamName: "test.test1", Position: model.ParamPositionBody},
	}
)

// 清空map内容的同时，不改变map的引用
func cleanParamMap(itemParamMap, testDefinedParamMap map[string]string) {
	for k := range itemParamMap {
		delete(itemParamMap, k)
	}
	for k := range testDefinedParamMap {
		delete(testDefinedParamMap, k)
	}
}

func parseCompleteParameter(params []string, ctx *model.Context) {
	ctx.InputParams = meta.InputParams{}
	ctx.BodyParams = meta.InputParams{}
	for _, param := range params {
		paramKey, paramValue := model.GetParamDetail(param)
		if paramKey == model.ParamHelp && paramValue == util.NullString {
			ctx.Command.IsHelp = true
		}
		ctx.InputParams[paramKey] = &meta.InputParam{Value: paramValue, HasParsed: true}
	}
}

func TestBuildPromptParamName_NormalParam(t *testing.T) {
	param := meta.InnerParam{
		ParamName: "a.b.c",
		ParamType: string(model.StringType), MaxLength: 3, LastMatched: meta.LastMatched{}}
	suggests := buildPromptParamName(param)
	assert.Len(t, suggests, 1)
	assert.EqualValues(t, param.ParamName, suggests[0])

	param.LastMatched.Total = "a.b.c"
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 0)

	param.LastMatched.Total = util.NullString
	param.LastMatched.Partial = "a"
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 0)
}

func TestBuildPromptParamName_ObjectParam(t *testing.T) {
	param := meta.InnerParam{
		ParamName: "a." + util.ParamObject + util.Separator + util.ParamArray,
		ParamType: string(model.ArrayStringType), LastMatched: meta.LastMatched{}}
	suggests := buildPromptParamName(param)
	assert.Len(t, suggests, 1)
	assert.EqualValues(t, param.ParamName, suggests[0])

	param.LastMatched.Partial = "a.b"
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 1)
	assert.EqualValues(t, param.ParamName, suggests[0])

	param.LastMatched.Total = "a.b.1"
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 1)
	assert.EqualValues(t, param.ParamName, suggests[0])

	param.LastMatched.Partial = "a"
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 0)
}

func TestBuildPromptParamName_PureArrayParam(t *testing.T) {
	param := meta.InnerParam{
		ParamName: "a." + util.ParamArray + util.Separator + util.ParamArray + ".b" + util.Separator + util.ParamArray,
		ParamType: string(model.ArrayStringType), MaxItems: 3, LastMatched: meta.LastMatched{}}
	suggests := buildPromptParamName(param)
	assert.Len(t, suggests, 1)
	assert.EqualValues(t, []string{"a.1.1.b.1"}, suggests)

	param.LastMatched.Partial = "a"
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 0)

	param.LastMatched.Partial = "a.2"
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 1)
	assert.Equal(t, "a.3.1.b.1", suggests[0])

	param.LastMatched.Partial = "a.2.2"
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 2)
	assert.EqualValues(t, []string{"a.2.3.b.1", "a.3.1.b.1"}, suggests)

	param.LastMatched.Partial = "a.2.2.b"
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 2)
	assert.EqualValues(t, []string{"a.2.3.b.1", "a.3.1.b.1"}, suggests)

	param.LastMatched.Total = "a.3.2.b.2"
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 3)
	assert.EqualValues(t, []string{"a.3.2.b.3", "a.3.3.b.1", "a.4.1.b.1"}, suggests)

	param.LastMatched.Total = "a.3.2.b.3"
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 2)
	assert.EqualValues(t, []string{"a.3.3.b.1", "a.4.1.b.1"}, suggests)
}

func TestGetApiParamPrompts(t *testing.T) {
	complete := &Complete{Parameter: []string{}}
	compCommand := &model.Command{Service: "HWCloudCliTest", Definition: &meta.ApiDefinition{Params: currentInnerParams}, IsAutoComplete: true, ServiceCategory: "category"}
	ctx := model.InitializeNewCLIContext()
	ctx.Command = compCommand
	prompts := complete.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 8)

	compCommand.Definition.Params = append(compCommand.Definition.Params, meta.InnerParam{ParamName: model.Date, ParamType: string(model.StringType), Position: model.ParamPositionHeader},
		meta.InnerParam{ParamName: config.SystemProjectId, ParamType: string(model.StringType), Position: model.ParamPositionBody})
	prompts = complete.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 9)

	compCommand.Definition.Params = append(compCommand.Definition.Params, meta.InnerParam{ParamName: "test", ParamType: util.ParamTypeNonFlag + string(model.StringType), Position: model.ParamPositionBody})
	prompts = complete.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 10)

	complete.Parameter = []string{"--cli-region=aa"}
	parseCompleteParameter(complete.Parameter, ctx)
	prompts = complete.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 9)

	complete.Parameter = []string{"--region=aa"}
	parseCompleteParameter(complete.Parameter, ctx)
	prompts = complete.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 9)

	complete.Parameter = []string{"--region=aa", "--id.1=cc"}
	parseCompleteParameter(complete.Parameter, ctx)
	prompts = complete.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 9)

	complete.Parameter = []string{"--region=aa", "--id.1.1=cc"}
	parseCompleteParameter(complete.Parameter, ctx)
	prompts = complete.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 10)

	complete.Parameter = []string{"--region=aa", "--aa=bb", "--id.1.1=cc", "--id.1.2=cc"}
	parseCompleteParameter(complete.Parameter, ctx)
	prompts = complete.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 8)

	complete.Parameter = []string{"--region=aa", "--aa=bb", "--id.1.1=cc", "--id.1.2=cc", "--test." + util.ParamObject + ".1=yy"}
	parseCompleteParameter(complete.Parameter, ctx)
	prompts = complete.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 8)

	complete.Parameter = []string{"--region=aa", "--aa=bb", "--id.1.1=cc", "--id.1.2=cc", "--test." + util.ParamObject + ".bb=yy"}
	parseCompleteParameter(complete.Parameter, ctx)
	prompts = complete.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 0)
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
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{})
	ctx.InputParams = meta.InputParams{config.AccessKeyWithCli: &meta.InputParam{Value: util.NullString, IsCustom: false}}
	complete := &Complete{Parameter: []string{util.ParamPrefix + config.AccessKeyWithCli + util.EqualSign, "--Help"}, CurrentArgs: util.ParamPrefix + config.LangWithCli}
	legal := complete.checkSysParamLegal(ctx, OptionsLibForHelp)
	assert.True(t, legal)

	complete.CurrentArgs = util.ParamPrefix + config.LangWithCli + util.EqualSign
	legal = complete.checkSysParamLegal(ctx, OptionsLibForHelp)
	assert.False(t, legal)

	complete.Parameter = []string{util.ParamPrefix + config.AccessKeyWithCli + util.EqualSign + "ss", model.ParamHelp, util.ParamPrefix + config.Level + util.EqualSign + util.InfoLevel}
	ctx.InputParams = meta.InputParams{config.AccessKeyWithCli: &meta.InputParam{Value: "ss", IsCustom: false},
		config.Level: &meta.InputParam{Value: util.InfoLevel, IsCustom: false}}
	complete.CurrentArgs = util.ParamPrefix + config.ProfileField + util.EqualSign
	legal = complete.checkSysParamLegal(ctx, OptionsLibForHelp)
	assert.False(t, legal)

	complete.Parameter = []string{"-Y", util.ParamDebug}
	ctx.InputParams = meta.InputParams{util.Yes: &meta.InputParam{Value: util.NullString, IsCustom: false},
		util.ParamDebug: &meta.InputParam{Value: util.NullString, IsCustom: false}}
	complete.CurrentArgs = "--c"
	legal = complete.checkSysParamLegal(ctx, []string{config.OutputRows, model.Clear})
	assert.True(t, legal)

	complete.Parameter = []string{util.ParamPrefix + config.AccessKeyWithCli + util.EqualSign + "ss", model.ParamHelp, util.ParamPrefix + config.RegionWithCli + util.EqualSign + "xx"}
	ctx.InputParams = meta.InputParams{config.AccessKeyWithCli: &meta.InputParam{Value: "ss", IsCustom: false},
		config.RegionWithCli: &meta.InputParam{Value: "xx", IsCustom: false}}
	complete.CurrentArgs = util.ParamPrefix + config.ProfileFieldWithCli + util.EqualSign
	confParameter, ok := config.ConfigureCmdParams[config.SetOperation]
	assert.True(t, ok)
	if !ok {
		return
	}
	legal = complete.checkSysParamLegal(ctx, confParameter)
	assert.True(t, legal)

	complete.Parameter = []string{util.ParamPrefix + config.CustomFlagWithCli + util.EqualSign + util.TrueStr, model.ParamHelp, util.ParamPrefix + config.RegionWithCli + util.EqualSign + "xx"}
	ctx.InputParams = meta.InputParams{config.CustomFlagWithCli: &meta.InputParam{Value: util.TrueStr, IsCustom: false},
		config.RegionWithCli: &meta.InputParam{Value: "xx", IsCustom: false}}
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
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{})
	ctx.Command.Service = model.UpdateOperate
	ctx.InputParams = map[string]*meta.InputParam{
		util.ParamDebug: {Value: util.NullString, HasParsed: true}, model.ParamHelp: {Value: util.NullString, HasParsed: true}}
	complete := &Complete{Args: []string{model.UpdateOperate}}
	result := complete.checkSysParamLegalWhenOnlyService(ctx)
	assert.True(t, result)
	complete.Args = []string{model.AutoCompleteOperate}
	result = complete.checkSysParamLegalWhenOnlyService(ctx)
	assert.True(t, result)
	ctx.InputParams[config.Region] = &meta.InputParam{Value: util.NullString, HasParsed: true}
	result = complete.checkSysParamLegalWhenOnlyService(ctx)
	assert.False(t, result)
	complete.Args = []string{model.AutoCompleteOperate}
	result = complete.checkSysParamLegalWhenOnlyService(ctx)
	assert.False(t, result)
}

func TestBuildNotInputtedParamName(t *testing.T) {
	apiParam := meta.InnerParam{ParamName: util.ParamObject}
	name := buildNotInputtedParamName(apiParam)
	assert.Len(t, name, 1)
	assert.EqualValues(t, []string{util.ParamObject}, name)
	apiParam.ParamName = util.ParamArray
	name = buildNotInputtedParamName(apiParam)
	assert.EqualValues(t, []string{"1"}, name)
}
