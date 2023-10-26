// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package cli

import (
	"github.com/c-bata/go-prompt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"testing"
)

var (
	currentInnerParams = []common.InnerParam{
		{Name: []string{"aa"}, Position: model.ParamPositionBody},
		{Name: []string{"id", util.ParamArray}, ParamType: string(model.ArrayStringType), Position: model.ParamPositionQuery},
		{Name: []string{"id", util.ParamArray, util.ParamArray}, ParamType: string(model.ArrayStringType), MaxItems: 2, Position: model.ParamPositionBody},
		{Name: []string{"id", util.ParamObject}, Position: model.ParamPositionBody},
		{Name: []string{"test", util.ParamObject, util.ParamArray}, ParamType: string(model.ArrayStringType), Position: model.ParamPositionBody},
		{Name: []string{"group", util.ParamArray, "id"}, ParamType: string(model.ArrayStringType), Position: model.ParamPositionBody},
		{Name: []string{"test", "test1"}, Position: model.ParamPositionBody},
	}
)

func parseCompleteParameterForTest(params []string, ctx *model.Context) {
	ctx.InputParams = common.InputParams{}
	ctx.BodyParams = common.InputParams{}
	for _, param := range params {
		paramKey, paramValue := model.GetParamDetail(param)
		if paramKey == util.ParamPrefix+util.Help && paramValue == util.NullString {
			ctx.Command.SetHelp(true)
		}
		ctx.InputParams[paramKey] = &common.InputParam{Value: paramValue, HasParsed: true}
	}
}

func TestBuildPromptParamName_NormalParam(t *testing.T) {
	param := common.InnerParam{
		Name:      []string{"a", "b", "c"},
		ParamType: string(model.StringType), MaxLength: 3, LastMatched: common.LastMatched{}}
	suggests := buildPromptParamName(param)
	assert.Len(t, suggests, 1)
	assert.EqualValues(t, param.GetParamName(), suggests[0])

	param.LastMatched.Total = []string{"a", "b", "c"}
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 0)

	param.LastMatched.Total = []string{util.NullString}
	param.LastMatched.Partial = []string{"a"}
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 0)
}

func TestBuildPromptParamName_ObjectParam(t *testing.T) {
	param := common.InnerParam{
		Name:      []string{"a", util.ParamObject, util.ParamArray},
		ParamType: string(model.ArrayStringType), LastMatched: common.LastMatched{}}
	suggests := buildPromptParamName(param)
	assert.Len(t, suggests, 1)
	assert.EqualValues(t, param.GetParamName(), suggests[0])

	param.LastMatched.Partial = []string{"a", "b"}
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 1)
	assert.EqualValues(t, param.GetParamName(), suggests[0])

	param.LastMatched.Total = []string{"a", "b", "1"}
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 1)
	assert.EqualValues(t, param.GetParamName(), suggests[0])

	param.LastMatched.Partial = []string{"a"}
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 0)
}

func TestBuildPromptParamName_PureArrayParam(t *testing.T) {
	param := common.InnerParam{
		Name:      []string{"a", util.ParamArray, util.ParamArray, "b", util.ParamArray},
		ParamType: string(model.ArrayStringType), MaxItems: 3, LastMatched: common.LastMatched{}}
	suggests := buildPromptParamName(param)
	assert.Len(t, suggests, 1)
	assert.EqualValues(t, []string{"a.1.1.b.1"}, suggests)

	param.LastMatched.Partial = []string{"a"}
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 0)

	param.LastMatched.Partial = []string{"a", "2"}
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 1)
	assert.Equal(t, "a.3.1.b.1", suggests[0])

	param.LastMatched.Partial = []string{"a", "2", "2"}
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 2)
	assert.EqualValues(t, []string{"a.2.3.b.1", "a.3.1.b.1"}, suggests)

	param.LastMatched.Partial = []string{"a", "2", "2", "b"}
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 2)
	assert.EqualValues(t, []string{"a.2.3.b.1", "a.3.1.b.1"}, suggests)

	param.LastMatched.Total = []string{"a", "3", "2", "b", "2"}
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 3)
	assert.EqualValues(t, []string{"a.3.2.b.3", "a.3.3.b.1", "a.4.1.b.1"}, suggests)

	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 3)
	assert.EqualValues(t, []string{"a.3.2.b.3", "a.3.3.b.1", "a.4.1.b.1"}, suggests)

	param.LastMatched.Total = []string{"a", "3", "2", "b", "3"}
	suggests = buildPromptParamName(param)
	assert.Len(t, suggests, 2)
	assert.EqualValues(t, []string{"a.3.3.b.1", "a.4.1.b.1"}, suggests)
}

func TestGetApiParamPrompts_HiddenParams(t *testing.T) {
	comp := &Complete{Parameter: []string{}}
	ctx := model.NewContext()
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Params = currentInnerParams
	ctx.Command.ServiceCategory = "category"
	ctx.Command.SetAutoComplete(true)
	prompts := comp.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 8)

	ctx.Command.Params = append(ctx.Command.Params,
		common.InnerParam{Name: []string{model.HeaderDate}, ParamType: string(model.StringType), Position: model.ParamPositionHeader},
		common.InnerParam{Name: []string{config.SystemProjectId}, ParamType: string(model.StringType), Position: model.ParamPositionBody})
	prompts = comp.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 9)

	ctx.Command.Params = append(ctx.Command.Params,
		common.InnerParam{Name: []string{"test"}, ParamType: util.ParamTypeNonFlag + string(model.StringType), Position: model.ParamPositionBody})
	prompts = comp.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 10)
}

func TestGetApiParamPrompts(t *testing.T) {
	comp := &Complete{Parameter: []string{}}
	ctx := model.NewContext()
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Params = currentInnerParams
	ctx.Command.Params = append(ctx.Command.Params,
		common.InnerParam{Name: []string{model.HeaderDate}, ParamType: string(model.StringType), Position: model.ParamPositionHeader},
		common.InnerParam{Name: []string{config.SystemProjectId}, ParamType: string(model.StringType), Position: model.ParamPositionBody},
		common.InnerParam{Name: []string{"test"}, ParamType: util.ParamTypeNonFlag + string(model.StringType), Position: model.ParamPositionBody})
	ctx.Command.ServiceCategory = "category"
	ctx.Command.SetAutoComplete(true)
	comp.Parameter = []string{"--cli-region=aa"}
	parseCompleteParameterForTest(comp.Parameter, ctx)
	prompts := comp.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 9)

	comp.Parameter = []string{"--region=aa"}
	parseCompleteParameterForTest(comp.Parameter, ctx)
	prompts = comp.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 9)

	comp.Parameter = []string{"--region=aa", "--id.1=cc"}
	parseCompleteParameterForTest(comp.Parameter, ctx)
	prompts = comp.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 9)

	comp.Parameter = []string{"--region=aa", "--id.1.1=cc"}
	parseCompleteParameterForTest(comp.Parameter, ctx)
	prompts = comp.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 10)

	comp.Parameter = []string{"--region=aa", "--aa=bb", "--id.1.1=cc", "--id.1.2=cc"}
	parseCompleteParameterForTest(comp.Parameter, ctx)
	prompts = comp.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 8)

	comp.Parameter = []string{"--region=aa", "--aa=bb", "--id.1.1=cc", "--id.1.2=cc", "--test." + util.ParamObject + ".1=yy"}
	parseCompleteParameterForTest(comp.Parameter, ctx)
	prompts = comp.getApiParamPrompts(ctx, []prompt.Suggest{})
	assert.Len(t, prompts, 8)

	comp.Parameter = []string{"--region=aa", "--aa=bb", "--id.1.1=cc", "--id.1.2=cc", "--test." + util.ParamObject + ".bb=yy"}
	parseCompleteParameterForTest(comp.Parameter, ctx)
	prompts = comp.getApiParamPrompts(ctx, []prompt.Suggest{})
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
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.InputParams = common.InputParams{config.AccessKeyWithCli: &common.InputParam{Value: util.NullString, IsCustom: false}}
	complete := &Complete{Parameter: []string{util.ParamPrefix + config.AccessKeyWithCli + util.EqualSign, "--HelpCmd"}, CurrentArgs: util.ParamPrefix + config.LangWithCli}
	legal := complete.checkSysParamLegal(ctx, getSysParams())
	assert.True(t, legal)

	complete.CurrentArgs = util.ParamPrefix + config.LangWithCli + util.EqualSign
	legal = complete.checkSysParamLegal(ctx, getSysParams())
	assert.False(t, legal)

	complete.Parameter = []string{util.ParamPrefix + config.AccessKeyWithCli + util.EqualSign + "ss", util.ParamPrefix + util.Help, util.ParamPrefix + config.Level + util.EqualSign + util.InfoLevel}
	ctx.InputParams = common.InputParams{config.AccessKeyWithCli: &common.InputParam{Value: "ss", IsCustom: false},
		config.Level: &common.InputParam{Value: util.InfoLevel, IsCustom: false}}
	complete.CurrentArgs = util.ParamPrefix + config.ProfileField + util.EqualSign
	legal = complete.checkSysParamLegal(ctx, getSysParams())
	assert.False(t, legal)

	complete.Parameter = []string{"-Y", util.ParamPrefix + util.Debug}
	ctx.InputParams = common.InputParams{util.ParamYes: &common.InputParam{Value: util.NullString, IsCustom: false},
		util.ParamPrefix + util.Debug: &common.InputParam{Value: util.NullString, IsCustom: false}}
	complete.CurrentArgs = "--c"
	legal = complete.checkSysParamLegal(ctx, []string{config.OutputRows, model.ParamClear})
	assert.True(t, legal)

	complete.Parameter = []string{util.ParamPrefix + config.AccessKeyWithCli + util.EqualSign + "ss", util.ParamPrefix + util.Help, util.ParamPrefix + config.RegionWithCli + util.EqualSign + "xx"}
	ctx.InputParams = common.InputParams{config.AccessKeyWithCli: &common.InputParam{Value: "ss", IsCustom: false},
		config.RegionWithCli: &common.InputParam{Value: "xx", IsCustom: false}}
	complete.CurrentArgs = util.ParamPrefix + config.ProfileFieldWithCli + util.EqualSign
	systemParamMap := model.GetSystemParamMap()
	configureParamMap, ok := systemParamMap[model.ConfigureOperate]
	assert.True(t, ok)
	if !ok {
		return
	}
	confParamFunc, ok := configureParamMap[config.SetOperation]
	assert.True(t, ok)
	if !ok {
		return
	}
	legal = complete.checkSysParamLegal(ctx, confParamFunc())
	assert.True(t, legal)

	complete.Parameter = []string{util.ParamPrefix + config.CustomFlagWithCli + util.EqualSign + util.TrueStr, util.ParamPrefix + util.Help, util.ParamPrefix + config.RegionWithCli + util.EqualSign + "xx"}
	ctx.InputParams = common.InputParams{config.CustomFlagWithCli: &common.InputParam{Value: util.TrueStr, IsCustom: false},
		config.RegionWithCli: &common.InputParam{Value: "xx", IsCustom: false}}
	legal = complete.checkSysParamLegal(ctx, confParamFunc())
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
	ctx, err := prepareContextForTest(&config.Profile{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Service = model.UpdateOperate
	ctx.InputParams = map[string]*common.InputParam{
		util.ParamPrefix + util.Debug: {Value: util.NullString, HasParsed: true}, util.ParamPrefix + util.Help: {Value: util.NullString, HasParsed: true}}
	complete := &Complete{Args: []string{model.UpdateOperate}}
	result := complete.checkSysParamLegalWhenOnlyService(ctx)
	assert.True(t, result)
	complete.Args = []string{model.AutoCompleteOperate}
	result = complete.checkSysParamLegalWhenOnlyService(ctx)
	assert.True(t, result)
	ctx.InputParams[config.Region] = &common.InputParam{Value: util.NullString, HasParsed: true}
	result = complete.checkSysParamLegalWhenOnlyService(ctx)
	assert.False(t, result)
	complete.Args = []string{model.AutoCompleteOperate}
	result = complete.checkSysParamLegalWhenOnlyService(ctx)
	assert.False(t, result)
}

func TestBuildNotInputtedParamName(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{util.ParamObject}}
	name := buildNotInputtedParamName(apiParam)
	assert.Len(t, name, 1)
	assert.EqualValues(t, []string{util.ParamObject}, name)
	apiParam.Name = []string{util.ParamArray}
	name = buildNotInputtedParamName(apiParam)
	assert.EqualValues(t, []string{"1"}, name)
}
