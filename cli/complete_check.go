// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "fmt"
    "github.com/c-bata/go-prompt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "sort"
    "strconv"
    "strings"
)

// 获取当前已输入的参数，后续补全时不重复提示 & 对已输入的参数key做校验（校验已输入参数是否允许在当前接口中输入）
func (complete *Complete) getHiddenParams(compCommand *Command, itemParamMap, userDefinedParamMap *map[string]string) ([]string, bool, error) {
    var hasRegion bool
    printHiddenParams := hiddenParams
    if util.IsContainParam(compCommand.service, denyAkSkService) {
        printHiddenParams = denyAkSkHiddenParams
    }
    sort.Sort(UserParamSlice(complete.Parameter))
    // 命令行中已有参数不重复提示.入参转换为map,方便后续处理
    paramMap := parseInputParamToMap(complete.Parameter)
    for _, param := range complete.Parameter {
        paramKey, paramValue := getParamDetail(param)
        // 校验已输入参数是否是允许输入的系统参数/接口参数
        originParamKey, isItemParam := checkInputParamAllow(paramKey, unquoteValue(paramValue), paramMap, compCommand.definition.Params)
        if originParamKey == util.NullString {
            return nil, hasRegion, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
        }
        if isItemParam {
            // 数组类型的参数可重复提示
            (*itemParamMap)[originParamKey] = paramKey
            continue
        }
        // 自定义map类型的参数可重复提示
        if strings.Contains(originParamKey, util.ParamObject) {
            (*userDefinedParamMap)[originParamKey] = paramKey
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
func (complete *Complete) getApiParamPrompts(compCommand *Command, paramSlice []prompt.Suggest, category string) []prompt.Suggest {
    itemParamMap := make(map[string]string, len(complete.Parameter))
    userDefinedParamMap := make(map[string]string, len(complete.Parameter))
    // 处理参数，非必要参数不展示
    printHiddenParams, hasRegion, err := complete.getHiddenParams(compCommand, &itemParamMap, &userDefinedParamMap)
    if err != nil {
        return paramSlice
    }
    if !hasRegion {
        // 添加默认参数cli-region
        paramSlice = append(paramSlice, prompt.Suggest{Text: paramRegionWithCli, Description: "(required) [string] " + getRegionOrProjectUsage(config.Region)})
    }
    var description string
    for _, param := range compCommand.definition.Params {
        if param.ParamName == util.NullString || util.IsElemInSlice(param.ParamName, printHiddenParams) {
            continue
        }
        description = replaceSpecialCharacters(param.Usage)
        if isNeedChangeDescription(&param, category) {
            description = getRegionOrProjectUsage(config.SystemProjectId)
        }
        if param.ParamType != util.NullString {
            if strings.Contains(param.ParamType, util.ParamTypeNonFlag) {
                param.ParamType = strings.ReplaceAll(param.ParamType, util.ParamTypeNonFlag, util.GetMessage(util.MSG_PARAM_TYPE_NOT_DECLARED_TIP))
            }
            description = "[" + param.ParamType + "] " + description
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
func checkInputParamAllow(paramKey, paramValue string, paramMap map[string]string, apiParams []meta.InnerParam) (string, bool) {
    if util.IsContainParam(paramKey, apiNoValueParamList) {
        return paramKey, false
    }
    cliReservedParam, nonCliReservedParam := checkIsReservedParam(paramKey)
    if cliReservedParam {
        if paramValue == util.NullString {
            return util.NullString, false
        }
        return paramKey, false
    } else if nonCliReservedParam {
        if paramValue == util.NullString {
            if _, ok := paramMap[config.ReservedParamLib[paramKey]]; !ok {
                return util.NullString, false
            }
        }
        return paramKey, false
    }
    originParamKey := replaceDigits(paramKey)
    var innerParam meta.InnerParam
    var paramMach bool
    for index := 0; index < len(apiParams); index++ {
        innerParam = apiParams[index]
        if paramMach, _ = checkIsParamObject(innerParam.ParamName, originParamKey); paramMach {
            originParamKey, isItemParam := checkItemParamKeyValid(paramKey, innerParam)
            if innerParam.Position != paramPositionBody && paramValue == util.NullString {
                return util.NullString, isItemParam
            }
            return originParamKey, isItemParam
        }
    }
    if paramKey == userProjectId {
        if paramValue == util.NullString {
            return util.NullString, false
        }
        return paramKey, false
    }
    return util.NullString, false
}

// 校验入参中数组类型的参数的key是否合法，即:保证参数名中的[N]被数字替代
func checkItemParamKeyValid(key string, innerParam meta.InnerParam) (string, bool) {
    if strings.Contains(innerParam.ParamName, util.ParamArray) {
        if innerParam.ParamName == key {
            return util.NullString, false
        }
        paramKeys := strings.Split(innerParam.ParamName, util.Separator)
        inputParamKeys := strings.Split(key, util.Separator)
        for k, v := range paramKeys {
            // 如果用户的入参中包含[N]没有被替换成数字，即认为参数输入错误，不再提示
            if v == util.ParamArray && inputParamKeys[k] == util.ParamArray {
                return util.NullString, false
            }
        }
        if strings.Contains(innerParam.ParamName, util.ParamObject) {
            return innerParam.ParamName, false
        }
        return innerParam.ParamName, true
    }
    return innerParam.ParamName, false
}
