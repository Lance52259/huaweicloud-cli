// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "sort"
    "strconv"
    "strings"
    "time"
)

func checkParamFormat(param string) bool {
    if isNoValueParam(param) {
        return true
    }

    if isParam(param) {
        idx := strings.Index(param, util.EqualSign)
        return idx > 2 && idx <= len(param)-1
    }

    return false
}

func checkParamsFormat(params []string) error {
    for index := 0; index < len(params); index++ {
        if !checkParamFormat(params[index]) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_FORMAT_ERROR, params[index]))
        }
    }
    return nil
}

// 参数格式 --param
func isParam(input string) bool {
    return strings.HasPrefix(input, util.ParamPrefix)
}

func isHelpParam(input string) bool {
    return strings.EqualFold(input, paramHelp)
}

func isNoValueParam(input string) bool {
    return util.IsContainParam(input, cliNoValueParamList)
}

func getParamDetail(param string) (paramKey, paramValue string) {
    if isNoValueParam(param) {
        return param, util.NullString
    }

    if isParam(param) {
        idx := strings.Index(param, util.EqualSign)
        if (idx > 2) && (idx < len(param)-1) {
            paramKey = param[2:idx]
            paramValue = param[idx+1:]
        } else if idx == -1 {
            paramKey = param[2:]
        } else if idx == len(param)-1 {
            if param != "--=" {
                paramKey = param[2:idx]
                return
            }
            paramKey = param
        }
    }

    return
}

func getItemValueByName(inputs []string, target string) string {
    for index := 0; index < len(inputs); index++ {
        input := inputs[index]
        inputKey, inputValue := getParamDetail(input)
        if strings.EqualFold(inputKey, target) {
            return inputValue
        }
    }

    return util.NullString
}

func checkAndSetOutputParams(cliContext *Context, command *Command) error {
    command.Output = config.BuildInitOutputInfo()
    paramSlice := cliContext.options
    if len(paramSlice) == 0 {
        return nil
    }
    var tableParam [4]string
    // tableParam:0.output-rows的值; 1.output-cols的值; 2.output-num的值; 3.json-filter的值
    for _, inputParam := range paramSlice {
        paramKey, paramValue := getParamDetail(inputParam)
        if strings.TrimSpace(paramValue) == util.NullString {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
        }
        for k, v := range config.OutputFormatParams {
            if paramKey == v || paramKey == config.ReservedParamLib[v] {
                tableParam[k] = paramValue
                config.SetOutputParamKey(command.Output, paramKey)
                break
            }
        }
    }
    if len(tableParam[3]) != 0 {
        if len(tableParam[0]) == 0 && len(tableParam[1]) == 0 && len(tableParam[2]) == 0 {
            command.Output.FilterExpression = tableParam[3]
            return nil
        }
        return fmt.Errorf(util.GetMessage(util.MSG_OUTPUT_FORMAT_DUPLICATE_ERROR))
    }
    if len(tableParam[0]) == 0 && len(tableParam[1]) == 0 {
        return nil
    }
    command.Output.OutputFormat = util.TableFormat
    cols, rows := config.GetColAndRowValues(tableParam)
    command.Output.FilterExpression = rows
    command.Output.Fields = cols
    return nil
}

func isMetaCmdValid(metaCommand []string) bool {
    metaParam := metaCommand[2:]
    for _, param := range metaParam {
        if !strings.EqualFold(param, clear) {
            util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, param))
            return false
        }
    }

    return true
}

func getParamMapAndCheck(operation string, cmdStr []string) (map[string]string, error) {
    if strings.EqualFold(operation, config.TestOperation) || strings.EqualFold(operation, config.InitOperation) {
        if len(cmdStr) > 3 {
            return nil, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, cmdStr[3]))
        }
        return nil, nil
    } else if err := checkParamsFormat(cmdStr[3:]); err != nil {
        return nil, err
    }
    paramMap := parseInputParamToMap(cmdStr[3:])
    return paramMap, CheckSystemParams(paramMap, config.ConfigureParams[operation])
}

func checkMultiCmdInput(multiLevelCmd, checkParamSlice []string) bool {
    if len(multiLevelCmd) < 3 {
        util.UseError.Errorln(util.GetMessage(util.MSG_OPERATION_NO_ERROR))
        return false
    }
    operation := multiLevelCmd[2]
    if isHelpParam(operation) {
        return false
    }
    if !util.IsContainParam(operation, checkParamSlice) {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_ERROR, operation))
        return false
    }

    return true
}

func getRequiredParams(command *Command) []meta.InnerParam {
    var requiredParams []meta.InnerParam
    for index := 0; index < len(ParamsLib); index++ {
        innerParam := ParamsLib[index]
        if innerParam.Position == string(path) {
            if strings.EqualFold(innerParam.ParamName, userProjectId) && !isSpecialCategory(command.serviceCategory) {
                command.hasProjectIdParam = true
            } else if strings.EqualFold(innerParam.ParamName, userDomainId) {
                command.hasDomainIdParam = true
            }
        }

        if innerParam.Required && innerParam.SpecType != tagOneOf && innerParam.SpecType != tagAnyOf {
            requiredParams = append(requiredParams, innerParam)
        }
    }

    return requiredParams
}

// 判断服务的类别是否为软件开发服务类
func isSpecialCategory(category string) bool {
    return category == "软件开发服务" || category == "DevCloud"
}

// 判断当前参数是否是白名单参数
func isInParamWhitelist(param meta.InnerParam, serviceCategory string) bool {
    whiteList := []string{config.XAuthToken, authorization, date, contentTypeKey}
    if param.ParamName == userProjectId && param.Position == string(path) && !isSpecialCategory(serviceCategory) {
        return true
    }
    if param.ParamName == userDomainId && param.Position == string(path) {
        return true
    }
    return util.IsContainParam(param.ParamName, whiteList) && param.Position == string(header)
}

func isJsonInput(inputParams []string) bool {
    for jj := 0; jj < len(inputParams); jj++ {
        inputParam := inputParams[jj]
        paramKey, _ := getParamDetail(inputParam)
        if paramKey == config.JsonInput || paramKey == config.JsonInputWithCli {
            util.Warnln(util.GetMessage(util.MAG_JSONINPUT_PARAMETERS_PRECEDING_TIPS))
            return true
        }
    }

    return false
}

func checkRequiredParam(command *Command, inputParams []string) error {
    requiredParams := getRequiredParams(command)

    if len(requiredParams) == 0 || isJsonInput(inputParams) {
        return nil
    }

    var isMissRequire bool
    var missedRequiredParam []string
    for ii := 0; ii < len(requiredParams); ii++ {

        isMissRequire = true
        requireParam := requiredParams[ii]

        if isInParamWhitelist(requireParam, command.serviceCategory) {
            continue
        }

        for jj := 0; jj < len(inputParams); jj++ {
            inputParam := inputParams[jj]
            paramKey, _ := getParamDetail(inputParam)
            originParamKey := replaceDigits(paramKey)
            requireParam := requireParam.ParamName
            if paramMach, _ := checkIsParamObject(requireParam, originParamKey); paramMach {
                isMissRequire = false
                break
            }
        }

        if isMissRequire {
            missedRequiredParam = append(missedRequiredParam, requireParam.ParamName)
        }
    }

    if len(missedRequiredParam) <= 0 {
        return nil
    }
    if len(missedRequiredParam) == 1 {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, missedRequiredParam[0]))
    }
    if len(missedRequiredParam) > maxParamPrintCount {
        missedRequiredParam = append(missedRequiredParam[:maxParamPrintCount], "...")
    }
    requiredParamStr := util.NewlineSeparator + strings.Join(missedRequiredParam, util.NewlineSeparator)
    return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, requiredParamStr))
}

// 将参数中数组的索引转为模板中的N
func replaceDigits(srcString string) (dstString string) {
    keys := strings.Split(srcString, util.Separator)
    for index := 0; index < len(keys); index++ {
        if util.IsDigits(keys[index]) {
            dstString += util.Separator + util.ParamArray
        } else {
            dstString += util.Separator + keys[index]
        }
    }

    return dstString[1:]
}

func checkNotBodyParam(paramValue string, innerParam meta.InnerParam) (err error) {
    // 非body体参数校验
    if ParamPosition(innerParam.Position) != body {
        if strings.HasPrefix(innerParam.ParamType, util.ParamTypeNonFlag) {
            return nil
        }
        if innerParam.ParamType == string(stringType) {
            err = IsStringValueValid(&innerParam, paramValue)
        } else if innerParam.ParamType == string(integerType) {
            _, err = IsIntegerValueValid(&innerParam, paramValue)
        } else if innerParam.ParamType == string(floatType) || innerParam.ParamType == string(numberType) {
            _, err = IsFloatValueValid(&innerParam, paramValue)
        } else if innerParam.ParamType == string(booleanType) {
            err = IsBoolValueValid(&innerParam, paramValue)
        }
    }
    return
}

// 还原参数中的数组索引
// srcString为带索引的参数
// templateString为待替换的模板参数
func resumeDigits(srcString string, templateString string) (dstString string) {
    srcKeys := strings.Split(srcString, util.Separator)
    templateKeys := strings.Split(templateString, util.Separator)

    // 没有数字，说明没有数组，不用处理
    if len(srcKeys) == 1 {
        dstString = srcString
        return
    }

    // 按顺序保存数组索引
    var digits []string
    for index := 0; index < len(srcKeys); index++ {
        if util.IsDigits(srcKeys[index]) {
            digits = append(digits, srcKeys[index])
        }
    }

    // 没有数组索引
    if len(digits) == 0 {
        dstString = templateString
        return
    }

    var counts = 0
    var digitsIdx = 0
    for index := 0; index < len(templateKeys); index++ {
        if templateKeys[index] == util.ParamArray {
            counts++
            if len(digits) < counts {
                util.Errorln(util.GetMessageWithTwoParam(util.MSG_PARAM_MISMATCH_ERROR, srcString, templateString))
                return util.NullString
            }
            dstString += util.Separator + digits[digitsIdx]
            digitsIdx++

        } else {
            dstString += util.Separator + templateKeys[index]
        }
    }

    return dstString[1:]
}

func checkAndSetParamValue(upItem *interface{}, index int, paramKey, paramValue string, innerParam meta.InnerParam) error {
    if upItemMap, ok := (*upItem).(map[string]interface{}); ok {
        if strings.HasPrefix(innerParam.ParamType, util.ParamTypeNonFlag) {
            // 此处为处理“not”下的参数类型赋值，包括“!array”和“!object”；参数类型有“not”标记，即不确定其类型时，直接赋值，不做类型转换
            upItemMap[paramKey] = paramValue
            return nil
        }
        if paramFunc, ok := parseParamKeyAndValue[innerParam.ParamType]; ok {
            return paramFunc(upItemMap, paramKey, paramValue, innerParam)
        } else if paramTypeIsItem(innerParam.ParamType) {
            return parseArrayLike(upItemMap, index, paramKey, paramValue, innerParam)
        } else if strings.EqualFold(innerParam.ParamType, string(objectType)) {
            setObjectParamValue(paramKey, paramValue, upItemMap)
            return nil
        }
    } else if itemArray, ok := (*upItem).([]interface{}); ok && paramTypeIsItem(innerParam.ParamType) {
        return parseSliceArrayLike(&itemArray, index, paramKey, paramValue, innerParam)
    }
    return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR, paramKey, innerParam.ParamType))

}

func getAndCheckArrayIdx(paraName, key string) (int, error) {
    arrayIdx, err := strconv.Atoi(key)
    if err != nil || arrayIdx < 0 {
        return arrayIdx, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_INDEX_INVALID_ERROR, paraName))
    }

    if arrayIdx == 0 {
        return arrayIdx, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_INDEX_0_ERROR, paraName))
    }

    return arrayIdx, nil
}

func getContentTypeParam(headers []string) bool {
    headerLen := len(headers)
    for index := 0; index < headerLen; index++ {
        itemKey, _ := getParamDetail(headers[index])
        if strings.EqualFold(contentTypeKey, itemKey) {
            return true
        }
    }

    return false
}

func hasDuplicateParam(inputParams []string) error {
    if len(inputParams) <= 1 {
        return nil
    }
    tempParams := make([]string, len(inputParams))
    copy(tempParams, inputParams)
    sort.Strings(tempParams)
    for index := 0; index < len(tempParams)-1; index++ {
        paramKeyCur, paramValueCur := getParamDetail(tempParams[index])
        if strings.Contains(paramValueCur, " -") {
            return fmt.Errorf(util.GetMessage(util.MSG_SPEIC_QUOTE_ERROR))
        }
        if !isParam(tempParams[index]) || !isParam(tempParams[index+1]) {
            continue
        }
        if strings.EqualFold(tempParams[index], tempParams[index+1]) && isNoValueParam(tempParams[index]) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, tempParams[index]))
        }
        paramKeyPost, _ := getParamDetail(tempParams[index+1])
        if paramKeyCur == paramKeyPost {
            cliReservedParam, nonCliReservedParam := checkIsReservedParam(paramKeyCur)
            if cliReservedParam {
                return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_RESERVED_PARAM_WITH_CLI_DUPLICATE_ERROR, paramKeyCur, supportJsonInputUrl))
            }
            if nonCliReservedParam {
                return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_RESERVED_PARAM_DUPLICATE_ERROR, paramKeyCur, paramKeyCur, config.ReservedParamLib[paramKeyCur]))
            }
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, paramKeyCur))
        }
    }
    _, paramValue := getParamDetail(tempParams[len(tempParams)-1])
    if strings.Contains(paramValue, " -") {
        return fmt.Errorf(util.GetMessage(util.MSG_SPEIC_QUOTE_ERROR))
    }
    return nil
}

// 校验补全时的参数格式和是否重复
func checkCompParamFormatAndDup(inputParams []string, currentParam string) bool {
    if isParam(currentParam) && strings.Contains(currentParam, util.EqualSign) {
        inputParams = append(inputParams, currentParam)
    }
    // 校验参数是否重复
    err := hasDuplicateParam(inputParams)
    if err != nil {
        return false
    }
    if util.IsHelp(inputParams) {
        return true
    }
    for _, v := range inputParams {
        if !checkParamFormat(v) {
            return false
        }
    }
    return true
}

func preProcessCommand(commandStr []string) {
    // 把非参数字段移动到参数前
    optionIdx := 0
    for index := 0; index < len(commandStr); index++ {
        if !isParam(commandStr[index]) {
            continue
        }
        optionIdx = index
        for ii := optionIdx + 1; ii < len(commandStr); ii++ {
            if !isParam(commandStr[ii]) {
                commandStr[ii], commandStr[optionIdx] = commandStr[optionIdx], commandStr[ii]
                break
            }
        }
    }
}

// 校验只有hcloud或只有hcloud和参数的命令
func preCheckHelp(input []string) (bool, error) {
    if len(input) < 2 {
        return true, nil
    }

    if isParam(input[1]) {
        if util.IsHelp(input) {
            return true, nil
        }
        return false, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_UNKNOW_COMMAND_ERROR, input[1]))
    }
    return false, nil
}

func removeSystemParam(inputParams []string, targetParams ...string) []string {
    // 移除--debug, -y, --dryrun 选项
    for i := len(inputParams) - 1; i >= 0; i-- {
        for _, v := range targetParams {
            if strings.EqualFold(inputParams[i], v) {
                inputParams = append(inputParams[:i], inputParams[i+1:]...)
                break
            }
        }
    }
    return inputParams
}

// 判断是否为交互模式（默认为非交互模式）
func SetCliIsMutual(commandStr []string) {
    for i := 0; i < len(commandStr); i++ {
        if strings.EqualFold(commandStr[i], yes) {
            config.IsMutual = true
            break
        }
    }
}

// 校验参数的格式是否合法；同时预处理readTimeout和connectTimeout的值:默认cli-xxx优先处理
func checkParamsFormatAndTimeoutParams(commandParam []string) error {
    var paramsMap = make(map[string]string)
    for _, v := range commandParam {
        if !checkParamFormat(v) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_FORMAT_ERROR, v))
        }
        paramKey, paramValue := getParamDetail(v)
        if util.IsElemInSlice(paramKey, timeoutParamList) {
            paramsMap[paramKey] = paramValue
        }
    }

    // 设置readTimeout的值
    isReadTimeoutFromCommand, err := setTimeoutByCondition(paramsMap, config.ReadTimeout, config.ReadTimeoutWithCli, config.MaxReadTimeout)
    if err != nil {
        return err
    }
    // 设置connectTimeout的值
    isConnectTimeoutFromCommand, err := setTimeoutByCondition(paramsMap, config.ConnectTimeout, config.ConnectTimeoutWithCli, config.MaxConnectTimeout)
    if err != nil {
        return err
    }

    if isReadTimeoutFromCommand && isConnectTimeoutFromCommand {
        util.CLIDebug(fmt.Sprintf("The values of read timeout and connection timeout are %gs and %gs respectively.", config.TimeoutMap[config.ReadTimeout].Seconds(), config.TimeoutMap[config.ConnectTimeout].Seconds()))
        return nil
    }

    var profileName string
    if val, ok := paramsMap[config.ProfileFieldWithCli]; ok {
        profileName = val
    } else if val, ok := paramsMap[config.ProfileField]; ok {
        profileName = val
    }

    // 从配置文件中取值
    currentProfile, err := config.GetProfile(profileName)
    if err == nil {
        if !isConnectTimeoutFromCommand && currentProfile.ConnectTimeout > 0 {
            config.TimeoutMap[config.ConnectTimeout] = time.Duration(currentProfile.ConnectTimeout) * time.Second
        }
        if !isReadTimeoutFromCommand && currentProfile.ReadTimeout > 0 {
            config.TimeoutMap[config.ReadTimeout] = time.Duration(currentProfile.ReadTimeout) * time.Second
        }
    }
    util.CLIDebug(fmt.Sprintf("The values of read timeout and connection timeout are %gs and %gs respectively.", config.TimeoutMap[config.ReadTimeout].Seconds(), config.TimeoutMap[config.ConnectTimeout].Seconds()))
    return nil
}

// true代表timeout的值是从命令行输入的参数中获取
func setTimeoutByCondition(timeoutMap map[string]string, timeout, timeoutWithCli string, maxTimeout int) (bool, error) {
    if timeoutWithCliStr, ok := timeoutMap[timeoutWithCli]; ok {
        return true, setTimeout(timeoutWithCli, timeoutWithCliStr, maxTimeout)
    } else if timeoutStr, ok := timeoutMap[timeout]; ok {
        return true, setTimeout(timeout, timeoutStr, maxTimeout)
    }
    return false, nil
}

func setTimeout(key, value string, maxTimeout int) error {
    timeout, err := strconv.Atoi(value)
    if err != nil || timeout <= 0 || timeout > maxTimeout {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, key, fmt.Sprintf("min=%d,max=%d", config.MinTimeout, maxTimeout)))
    }
    key = strings.TrimPrefix(key, config.CLIParamPrefix)
    config.TimeoutMap[key] = time.Duration(timeout) * time.Second
    return nil
}

func checkLogSetParam(paramMap map[string]string) (map[string]int, error) {
    logMap := make(map[string]int, 4)
    if len(paramMap) == 0 {
        return logMap, fmt.Errorf(util.GetMessage(util.MSG_PARAM_NO_ERROR))
    }
    for k, v := range paramMap {
        operationFunc, ok := config.LogCheckOperations[k]
        if !ok {
            return logMap, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, k))
        }
        value, err := operationFunc(k, v)
        if err != nil {
            return logMap, err
        }
        logMap[k] = value
    }
    return logMap, nil
}

func checkParams(serviceCmd []string) error {
    if util.IsHelp(serviceCmd) {
        return nil
    }
    return checkParamsFormatAndTimeoutParams(serviceCmd)
}

// 校验系统级命令的参数是否是该命令允许输入的参数；同时校验参数是否输入了多种指定output类型的参数
func CheckSystemParams(paramMap map[string]string, sysParam []string) error {
    var flag bool
    jMESPathParam := []string{config.JsonFilter, config.JsonFilterWithCli}
    tableOutputParam := []string{config.OutputRows, config.OutputCols, config.OutputNum, config.OutputRowsWithCli, config.OutputColsWithCli, config.OutputNumWithCli}
    jMESParam := false
    tableParam := false
    for k := range paramMap {
        flag = false
        for _, param := range sysParam {
            // 若参数等于系统参数或带cli-前缀的系统参数
            if k == param || k == config.ReservedParamLib[param] {
                flag = true
                break
            }
        }
        if !flag {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, k))
        }

        if paramMap[k] == util.NullString {
            cliKey, ok := paramMap[config.ReservedParamLib[k]]
            if !ok {
                return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, k))
            } else if cliKey == util.NullString {
                return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.ReservedParamLib[k]))
            }
        }
        if util.IsElemInSlice(k, jMESPathParam) {
            jMESParam = true
        } else if util.IsElemInSlice(k, tableOutputParam) {
            tableParam = true
        }
        if jMESParam && tableParam {
            return fmt.Errorf(util.GetMessage(util.MSG_OUTPUT_FORMAT_DUPLICATE_ERROR))
        }
    }
    return nil
}
