// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
	"github.com/c-bata/go-prompt"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"strconv"
	"strings"
)

func dontContainsRegion(options common.InputParams) bool {
	_, containsRegion := options[config.Region]
	_, containsRegionWithCli := options[config.RegionWithCli]
	return containsRegion || containsRegionWithCli
}

// 获取当前接口待补全的参数：同时完成：1.校验参数合法性；2.非必要参数不展示；3.纯数组类型参数直接提示数字
func (complete *Complete) getApiParamPrompts(compCtx *model.Context, paramSlice []prompt.Suggest) []prompt.Suggest {
	if err := compCtx.TransformInputParams(); err != nil {
		return paramSlice
	}
	if !dontContainsRegion(compCtx.Options) {
		// 添加默认参数cli-region
		paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + config.RegionWithCli,
			Description: "(required) [string] " + getRegionOrProjectUsage(config.RegionWithCli)})
	}
	var description string
	for _, apiParam := range compCtx.Command.Params {
		if apiParam.ParamName == util.NullString || model.IsHiddenParams(apiParam, compCtx.Command.Service) {
			continue
		}
		promptParamName := buildPromptParamName(apiParam)
		if len(promptParamName) == 0 {
			continue
		}
		description = buildPromptParamDesc(apiParam, compCtx.Command.ServiceCategory)
		for _, name := range promptParamName {
			paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + name, Description: description})
		}
	}
	return paramSlice
}

func isPureArrayParam(apiParamName string) bool {
	return strings.Contains(apiParamName, util.ParamArray) && !strings.Contains(apiParamName, util.ParamObject)
}

func isNotInputted(matched common.LastMatched) bool {
	return matched.Partial == util.NullString && matched.Total == util.NullString
}

func buildPromptParamName(apiParam common.InnerParam) []string {
	if isNotInputted(apiParam.LastMatched) {
		return buildNotInputtedParamName(apiParam)
	}
	if apiParam.LastMatched.Partial != util.NullString {
		// 部分匹配的部分，若与参数名前半部分（不含[N]或{*}）完全匹配,则此参数不再提示
		matchedPart := getPartialMatchPart(apiParam.LastMatched.Partial, apiParam.ParamName)
		if !strings.Contains(matchedPart, util.ParamObject) && !strings.Contains(matchedPart, util.ParamArray) {
			return []string{}
		}
	}
	if strings.Contains(apiParam.ParamName, util.ParamObject) {
		return []string{apiParam.ParamName}
	}
	if strings.Contains(apiParam.ParamName, util.ParamArray) {
		return buildArrayPrompt(apiParam)
	}
	return []string{}
}

func getPartialMatchPart(partial, paramName string) string {
	partialSplit := strings.Split(partial, util.Separator)
	paramSplit := strings.Split(paramName, util.Separator)
	return strings.Join(paramSplit[:len(partialSplit)], util.Separator)
}

// 构造待提示参数的描述信息
func buildPromptParamDesc(apiParam common.InnerParam, category string) string {
	description := replaceSpecialCharacters(apiParam.Usage)
	if isNeedChangeDescription(apiParam, category) {
		description = getRegionOrProjectUsage(config.SystemProjectIdWithCli)
	}
	if apiParam.ParamType != util.NullString {
		if strings.Contains(apiParam.ParamType, util.ParamTypeNonFlag) {
			apiParam.ParamType = strings.ReplaceAll(apiParam.ParamType, util.ParamTypeNonFlag, util.GetMessage(util.MSG_PARAM_TYPE_NOT_DECLARED_TIPS))
		}
		description = util.LeftBracket + apiParam.ParamType + util.RightBracket + util.OneSpaceStr + description
	}
	if apiParam.Required && isNotInputted(apiParam.LastMatched) {
		description = "(required) " + description
	}
	return description
}

// 替换描述信息中的特殊字符
func replaceSpecialCharacters(desc string) string {
	for _, v := range []string{util.Tabs, "•"} {
		desc = strings.ReplaceAll(desc, v, util.NullString)
	}
	return desc
}

// 根据数组类型参数的名称构建提示时的参数名
func buildNotInputtedParamName(apiParam common.InnerParam) []string {
	if isPureArrayParam(apiParam.ParamName) {
		return []string{strings.ReplaceAll(apiParam.ParamName, util.ParamArray, itemInitIndex)}
	}
	return []string{apiParam.ParamName}
}

// 根据数组类型参数的名称构建提示时的参数名
func buildArrayPrompt(apiParam common.InnerParam) []string {
	apiKeys := strings.Split(apiParam.ParamName, util.Separator)
	lastInputParamKeys := strings.Split(model.GetLastParam(apiParam.LastMatched.Total, apiParam.LastMatched.Partial), util.Separator)
	if len(lastInputParamKeys) == 0 {
		return []string{strings.ReplaceAll(apiParam.ParamName, util.ParamArray, itemInitIndex)}
	}
	if len(apiKeys) == len(lastInputParamKeys) {
		return buildTotalMatchArrayPrompt(apiParam, apiKeys, lastInputParamKeys)
	}
	return buildPartialMatchArrayPrompt(apiParam, apiKeys, lastInputParamKeys)
}

// 对于纯数组类型的参数，根据已输入的排序后最后一个‘部分匹配’参数，构造该参数的下一个提示名称
func buildPartialMatchArrayPrompt(apiParam common.InnerParam, apiKeys, inputParamKeys []string) []string {
	var prompts []string
	suffix := util.Separator + strings.ReplaceAll(strings.Join(apiKeys[len(inputParamKeys):], util.Separator), util.ParamArray, itemInitIndex)
	for i := len(inputParamKeys) - 1; i >= 0; i-- {
		if apiKeys[i] == util.ParamArray && util.IsDigits(inputParamKeys[i]) {
			value, err := strconv.Atoi(inputParamKeys[i])
			if err != nil {
				return []string{apiParam.ParamName}
			}
			inputParamKeys[i] = strconv.Itoa(value + 1)
			prompts = append(prompts, strings.Join(inputParamKeys, util.Separator)+suffix)
			inputParamKeys[i] = itemInitIndex
		}
	}
	return prompts
}

// 对于纯数组类型的参数，根据已输入的排序后最后一个‘完全匹配’参数，构造该参数的下一个提示名称
func buildTotalMatchArrayPrompt(apiParam common.InnerParam, apiKeys, inputParamKeys []string) []string {
	var prompts []string
	acrossNTime := 0
	for i := len(apiKeys) - 1; i >= 0; i-- {
		if apiKeys[i] == util.ParamArray && util.IsDigits(inputParamKeys[i]) {
			acrossNTime++
			value, err := strconv.Atoi(inputParamKeys[i])
			if err != nil {
				return []string{apiParam.ParamName}
			}
			// 预防超出数组个数最大限制
			if acrossNTime == 1 && apiParam.MaxItems > 0 && float64(value+1) > apiParam.MaxItems {
				inputParamKeys[i] = itemInitIndex
				continue
			}
			inputParamKeys[i] = strconv.Itoa(value + 1)
			prompts = append(prompts, strings.Join(inputParamKeys, util.Separator))
			inputParamKeys[i] = itemInitIndex
		}
	}
	return prompts
}

// 补全系统命令参数，对已输入paramKey校验（即当前命令是否允许输入该参数）
func (complete *Complete) checkSysParamLegal(ctx *model.Context, paramCommand []string) bool {
	if model.IsParam(complete.CurrentArgs) && strings.Contains(complete.CurrentArgs, util.EqualSign) {
		paramKey, paramValue := model.GetParamDetail(complete.CurrentArgs)
		ctx.InputParams[paramKey] = &common.InputParam{Value: paramValue, IsCustom: config.IsCustom(paramValue)}
	}
	var isAllowed bool
	for inputParamKey := range ctx.InputParams {
		isAllowed = false
		for _, param := range paramCommand {
			// 自动补全时,输入已过期参数后,不继续补全
			if util.IsElemInSlice(param, config.GetExpiredParams()) {
				continue
			}
			param = withCliFirst(param)
			if util.IsElemInSliceIgnoreCase(inputParamKey, model.SysParamWhiteList) || isTheSameParam(inputParamKey, param) {
				isAllowed = true
				break
			}
		}
		if !isAllowed {
			return false
		}
	}
	return true
}

// 避免提示互相冲突的参数,如:table输出与json输出; account与AK/SK,Token; cli-custom值为true时,与除cli-profile外的参数冲突
func isConflictParam(currentParamKey, currentParamValue string, suggestParam string) bool {
	// 避免提示不建议用户使用的参数
	if isTheSameParam(currentParamKey, suggestParam) {
		return true
	}
	outputConflict := [][]string{{config.OutputRowsWithCli, config.OutputColsWithCli, util.OutputNumWithCli}, {config.JsonFilterWithCli}}
	certConflict := [][]string{config.AkSkAuthentication, config.AccountAuthentication, config.TokenAuthentication, {config.SourceProfile}}
	currentParamGroup := config.IndexInitValue
	suggestParamGroup := config.IndexInitValue
	for _, conflictParams := range [][][]string{outputConflict, certConflict} {
		for index, group := range conflictParams {
			if model.IsContainReservedParam(currentParamKey, group) != util.NullString {
				currentParamGroup = index
			}
			if model.IsContainReservedParam(suggestParam, group) != util.NullString {
				suggestParamGroup = index
			}
			if currentParamGroup != config.IndexInitValue && suggestParamGroup != config.IndexInitValue {
				return currentParamGroup != suggestParamGroup
			}
		}
		currentParamGroup = config.IndexInitValue
		suggestParamGroup = config.IndexInitValue
	}
	if currentParamKey == config.CustomFlagWithCli && util.UnquoteValue(currentParamValue) == util.TrueStr {
		if suggestParam == config.ProfileFieldWithCli {
			return false
		}
		return model.IsContainReservedParam(suggestParam, config.GetConfigureSetParams()) != util.NullString
	}
	if currentParamKey != config.ProfileFieldWithCli &&
		model.IsContainReservedParam(suggestParam, config.GetConfigureSetParams()) != util.NullString {
		return currentParamKey == config.CustomFlagWithCli
	}
	return false
}

// 仅输入系统命令service的情况下，判断已输入的参数是否合法
func (complete *Complete) checkSysParamLegalWhenOnlyService(ctx *model.Context) bool {
	paramList, ok := model.GetSystemParamMap()[ctx.Command.Service]
	if !ok {
		return complete.checkSysParamLegal(ctx, model.SysParamWhiteList)
	}
	var allowParams []string
	allParams := map[string]bool{}
	for _, paramsFunc := range paramList {
		for _, param := range paramsFunc() {
			exist, ok := allParams[param]
			if ok && exist {
				continue
			}
			allParams[param] = true
			allowParams = append(allowParams, param)
		}
	}
	return complete.checkSysParamLegal(ctx, allowParams)
}
