// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "github.com/c-bata/go-prompt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "sort"
    "strconv"
    "strings"
)

// 获取当前已输入的参数，后续补全时不重复提示 & 对已输入的参数key做校验（校验已输入参数是否允许在当前接口中输入）
func (complete *Complete) getHiddenParams(compContext *Context, itemParamMap, userDefinedParamMap map[string]string) ([]string, bool, error) {
    var hasRegion bool
    printHiddenParams := hiddenParams
    if util.IsElemInSliceIgnoreCase(compContext.command.service, denyAkSkService) {
        printHiddenParams = denyAkSkHiddenParams
    }
    sort.Sort(UserParamSlice(complete.Parameter))
    for _, param := range complete.Parameter {
        paramKey, _ := getParamDetail(param)
        paramValue, ok := compContext.inputParams[paramKey]
        if !ok {
            return nil, hasRegion, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
        }
        // 校验已输入参数是否是允许输入的系统参数/接口参数
        originParamKey, isItemParam, err := checkInputParamAllow(compContext, paramKey, paramValue)
        if err != nil {
            return nil, hasRegion, err
        }
        if isItemParam {
            // 数组类型的参数可重复提示
            itemParamMap[originParamKey] = paramKey
            continue
        }
        // 自定义map类型的参数可重复提示
        if strings.Contains(originParamKey, util.ParamObject) {
            userDefinedParamMap[originParamKey] = paramKey
            continue
        }
        printHiddenParams = append(printHiddenParams, originParamKey)
        if originParamKey == config.Region || originParamKey == config.RegionWithCli {
            hasRegion = true
        }
    }
    return printHiddenParams, hasRegion, nil
}

// 获取当前接口待补全的参数：同时完成：1.校验参数合法性；2.非必要参数不展示；3.纯数组类型参数直接提示数字
func (complete *Complete) getApiParamPrompts(compContext *Context, paramSlice []prompt.Suggest) []prompt.Suggest {
    itemParamMap := make(map[string]string, len(complete.Parameter))
    userDefinedParamMap := make(map[string]string, len(complete.Parameter))
    // 处理参数，非必要参数不展示
    printHiddenParams, hasRegion, err := complete.getHiddenParams(compContext, itemParamMap, userDefinedParamMap)
    if err != nil {
        return paramSlice
    }
    if !hasRegion {
        // 添加默认参数cli-region
        paramSlice = append(paramSlice, prompt.Suggest{Text: paramRegionWithCli, Description: "(required) [string] " + getRegionOrProjectUsage(config.RegionWithCli)})
    }
    var description string
    for _, param := range compContext.command.definition.Params {
        if param.ParamName == util.NullString || util.IsElemInSliceIgnoreCase(param.ParamName, printHiddenParams) {
            continue
        }
        description = replaceSpecialCharacters(param.Usage)
        if isNeedChangeDescription(&param, compContext.command.serviceCategory) {
            description = getRegionOrProjectUsage(config.SystemProjectIdWithCli)
        }
        if param.ParamType != util.NullString {
            if strings.Contains(param.ParamType, util.ParamTypeNonFlag) {
                param.ParamType = strings.ReplaceAll(param.ParamType, util.ParamTypeNonFlag, util.GetMessage(util.MSG_PARAM_TYPE_NOT_DECLARED_TIP))
            }
            description = util.LeftBracket + param.ParamType + util.RightBracket + util.OneSpaceStr + description
        }
        _, itemInputted := itemParamMap[param.ParamName]
        _, userDefinedInputted := userDefinedParamMap[param.ParamName]
        if !itemInputted && !userDefinedInputted && param.Required {
            description = "(required) " + description
        }
        if strings.Contains(param.ParamName, util.ParamArray) && !strings.Contains(param.ParamName, util.ParamObject) {
            paramSlice = append(paramSlice, ItemParamKey(itemParamMap, param, description)...)
            continue
        }
        paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + param.ParamName, Description: description})
    }
    return paramSlice
}

// 替换描述信息中的特殊字符
func replaceSpecialCharacters(desc string) string {
    for _, v := range []string{util.Tabs, "•"} {
        desc = strings.ReplaceAll(desc, v, util.NullString)
    }
    return desc
}

// 根据数组类型参数的名称构建提示时的参数key
func ItemParamKey(itemParamMap map[string]string, param meta.InnerParam, description string) []prompt.Suggest {
    var itemPrompt []prompt.Suggest
    inputParam, ok := itemParamMap[param.ParamName]
    if !ok {
        itemPrompt = append(itemPrompt, prompt.Suggest{Text: util.ParamPrefix + strings.ReplaceAll(param.ParamName, util.ParamArray, itemInitIndex), Description: description})
        return itemPrompt
    }
    paramKeys := strings.Split(param.ParamName, util.Separator)
    inputParamKeys := strings.Split(inputParam, util.Separator)
    acrossNTime := 0
    for i := len(paramKeys) - 1; i >= 0; i-- {
        if paramKeys[i] == util.ParamArray && util.IsDigits(inputParamKeys[i]) {
            acrossNTime++
            value, err := strconv.Atoi(inputParamKeys[i])
            if err != nil {
                return []prompt.Suggest{{Text: util.ParamPrefix + param.ParamName, Description: description}}
            }
            // 预防超出数组个数最大限制
            if acrossNTime == 1 && param.MaxItems > 0 && float64(value+1) > param.MaxItems {
                inputParamKeys[i] = itemInitIndex
                continue
            }
            inputParamKeys[i] = strconv.Itoa(value + 1)
            itemPrompt = append(itemPrompt, prompt.Suggest{Text: util.ParamPrefix + strings.Join(inputParamKeys, util.Separator), Description: description})
            inputParamKeys[i] = itemInitIndex
        }
    }
    return itemPrompt
}

// 校验自动补全时已输入参数是否是允许输入的系统参数/接口参数;同时校验参数值是否为空
func checkInputParamAllow(compContext *Context, paramKey string, paramValue *meta.UserParamValue) (string, bool, error) {
    if err := parseCustomParamValue(paramValue, compContext.command, compContext.inputParams, paramKey); err != nil {
        return paramKey, false, err
    }
    if util.IsElemInSliceIgnoreCase(paramKey, apiNoValueParamList) {
        return paramKey, false, nil
    }
    cliReservedParam, nonCliReservedParam := checkIsReservedParam(paramKey)
    if cliReservedParam {
        if paramValue.Value == util.NullString {
            return paramKey, false, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey))
        }
        return paramKey, false, nil
    } else if nonCliReservedParam {
        if paramValue.Value == util.NullString {
            cliParamKey, ok := config.ReservedParamLib[paramKey]
            if !ok {
                return paramKey, false, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey))
            }
            if _, ok := compContext.inputParams[cliParamKey]; !ok {
                return paramKey, false, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey))
            }
        }
        return paramKey, false, nil
    }
    var paramMach bool
    for _, innerParam := range compContext.command.definition.Params {
        if paramMach, _ = checkIsParamObject(innerParam.ParamName, paramKey); paramMach {
            originParamKey, isItemParam, err := checkItemParamKeyValid(paramKey, innerParam)
            if err != nil {
                return originParamKey, isItemParam, err
            }
            if innerParam.Position != paramPositionBody && paramValue.Value == util.NullString {
                return originParamKey, isItemParam, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey))
            }
            return originParamKey, isItemParam, nil
        }
    }
    if paramKey == userProjectId {
        if paramValue.Value == util.NullString {
            return paramKey, false, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey))
        }
        return paramKey, false, nil
    }
    return util.NullString, false, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
}

// 校验入参中数组类型的参数的名字是否合法，即:保证参数名中的[N]被数字替代
func checkItemParamKeyValid(paramName string, innerParam meta.InnerParam) (string, bool, error) {
    if strings.Contains(innerParam.ParamName, util.ParamArray) {
        if innerParam.ParamName == paramName {
            return innerParam.ParamName, false, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramName))
        }
        paramKeys := strings.Split(innerParam.ParamName, util.Separator)
        inputParamKeys := strings.Split(paramName, util.Separator)
        for k, v := range paramKeys {
            // 如果用户的入参中包含[N]没有被替换成数字，即认为参数输入错误，不再提示
            if v == util.ParamArray && inputParamKeys[k] == util.ParamArray {
                return innerParam.ParamName, false, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramName))
            }
        }
        if strings.Contains(innerParam.ParamName, util.ParamObject) {
            return innerParam.ParamName, false, nil
        }
        return innerParam.ParamName, true, nil
    }
    return innerParam.ParamName, false, nil
}

// 补全系统命令参数，对已输入参数key校验（即当前命令是否允许输入该参数）
func (complete *Complete) checkSysParamLegal(paramCommand []string) bool {
    if isParam(complete.CurrentArgs) && strings.Contains(complete.CurrentArgs, util.EqualSign) {
        paramKey, paramValue := getParamDetail(complete.CurrentArgs)
        complete.userParams[paramKey] = &meta.UserParamValue{Value: paramValue, IsCustom: config.IsCustom(paramValue)}
    }
    var isAllowed bool
    for inputParamKey := range complete.userParams {
        isAllowed = false
        for _, param := range paramCommand {
            if util.IsElemInSlice(param, config.ExpiredParams) {
                continue
            }
            // g42环境暂不支持在线模式，执行help命令时屏蔽cli-offline参数
            if param == config.Offline && config.IsG42Environment() {
                continue
            }
            
            param = withCliFirst(param)
            if util.IsElemInSliceIgnoreCase(inputParamKey, cliSysParamWhiteList) || isTheSameParam(inputParamKey, param) {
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
    if isTheSameParam(currentParamKey, suggestParam) {
        return true
    }
    outputConflict := [][]string{{config.OutputRowsWithCli, config.OutputColsWithCli, config.OutputNumWithCli}, {config.JsonFilterWithCli}}
    authConflict := [][]string{config.AkSkAuthentication, config.AccountAuthentication, config.TokenAuthentication, {config.SourceProfile}}
    currentParamGroup := config.IndexInitValue
    suggestParamGroup := config.IndexInitValue
    for _, conflictParams := range [][][]string{outputConflict, authConflict} {
        for index, group := range conflictParams {
            if isContainReservedParam(currentParamKey, group) != util.NullString {
                currentParamGroup = index
            }
            if isContainReservedParam(suggestParam, group) != util.NullString {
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
        return isContainReservedParam(suggestParam, config.ConfigureSetParams) != util.NullString
    }
    if currentParamKey != config.ProfileFieldWithCli && isContainReservedParam(suggestParam, config.ConfigureSetParams) != util.NullString {
        return currentParamKey == config.CustomFlagWithCli
    }
    return false
}

// 仅输入系统命令service的情况下，判断已输入的参数是否合法
func (complete *Complete) checkSysParamLegalWhenOnlyService(service string) bool {
    paramList, ok := systemParamMap[service]
    if !ok {
        return complete.checkSysParamLegal(cliSysParamWhiteList)
    }
    var allowParams []string
    allParams := map[string]bool{}
    for _, params := range paramList {
        for _, param := range params {
            exist, ok := allParams[param]
            if ok && exist {
                continue
            }
            allParams[param] = true
            allowParams = append(allowParams, param)
        }
    }
    return complete.checkSysParamLegal(allowParams)
}
