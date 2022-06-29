// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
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

// 参数格式 --param
func isParam(input string) bool {
    return strings.HasPrefix(input, util.ParamPrefix)
}

func isHelpParam(input string) bool {
    return strings.EqualFold(input, paramHelp)
}

func isNoValueParam(input string) bool {
    return util.IsElemInSliceIgnoreCase(input, cliNoValueParamList)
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

func checkAndSetOutputParams(optionParams meta.UserParams, command *Command) error {
    command.Output = config.BuildInitOutputInfo()
    if len(optionParams) == 0 {
        return nil
    }
    outputValues := make(map[string]string)
    for _, outputFormatParam := range config.OutputFormatParams {
        paramKey, paramValue := config.GetReservedParamValue(optionParams, outputFormatParam)
        if paramKey != util.NullString {
            if strings.TrimSpace(paramValue.Value) == util.NullString {
                return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
            }
            outputValues[outputFormatParam] = paramValue.Value
            config.SetOutputParamKey(command.Output, paramKey)
        }
    }
    if outputValues[util.QueryWithCli] != util.NullString && outputValues[util.OutputWithCli] == util.NullString {
        outputValues[util.OutputWithCli] = util.JsonFormat
    }
    if outputValues[util.OutputWithCli] != util.NullString {
        if err := config.CheckOutputFormatParams(outputValues, command.Output); err != nil {
            return err
        }
        command.Output.QueryOutput = &util.Output{
            Format:    outputValues[util.OutputWithCli],
            Query:     outputValues[util.QueryWithCli],
            RowNumber: outputValues[config.OutputNum]}
    } else {
        if outputValues[config.JsonFilter] != util.NullString {
            if outputValues[config.OutputRows] == util.NullString &&
                outputValues[config.OutputCols] == util.NullString &&
                outputValues[config.OutputNum] == util.NullString {
                command.Output.FilterExpression = outputValues[config.JsonFilter]
                return nil
            }
            return util.UseTagError(util.GetMessage(util.MSG_OUTPUT_FORMAT_DUPLICATE_ERROR))
        }
        if outputValues[config.OutputRows] == util.NullString && outputValues[config.OutputCols] == util.NullString {
            return nil
        }
        if outputValues[config.OutputNum] != util.NullString && !util.IsElemInSlice(outputValues[config.OutputNum], config.BoolValueList) {
            return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, command.Output.TableNumKey, config.BracketSliceToString(config.BoolValueList)))
        }
        command.Output.OutputFormat = util.TableFormat
        cols, rows := config.GetColAndRowValues(outputValues)
        command.Output.FilterExpression = rows
        command.Output.Fields = cols
    }
    return nil
}

func isMetaCmdValid(metaCommand meta.UserParams) bool {
    for paramKey := range metaCommand {
        if !strings.EqualFold(paramKey, clear) {
            util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey)))
            return false
        }
    }

    return true
}

func getParamMapAndCheck(ctx *Context) error {
    validParamMap, ok := systemParamMap[ctx.command.service]
    if !ok {
        return nil
    }
    validParams, ok := validParamMap[ctx.command.operation]
    if !ok {
        return nil
    }
    if err := checkSystemParamKey(ctx.inputParams, validParams); err != nil {
        return err
    }
    // 因为入参的混乱,即有可能包含cli-xx和xx的任何数据,在此时对入参进行清理和归整
    return config.CheckSystemParamValue(ctx.inputParams, validParams, ctx.command.operation == config.SetOperation)
}

// 校验系统命令的operation是否合法
func checkMultiCmdInput(command *Command, allowOperations []string) bool {
    if command.operation == util.NullString {
        if !command.isHelp {
            util.Errorln(util.UseTagError(util.GetMessage(util.MSG_OPERATION_NO_ERROR)))
        }
        return false
    }
    if !util.IsElemInSliceIgnoreCase(command.operation, allowOperations) {
        util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_ERROR, command.operation)))
        return false
    }

    return true
}

func getRequiredParams(command *Command) []meta.InnerParam {
    var requiredParams []meta.InnerParam
    if command.definition == nil || len(command.definition.Params) == 0 {
        return requiredParams
    }
    for _, innerParam := range command.definition.Params {
        if innerParam.Position == string(path) {
            if innerParam.ParamName == userProjectId && !isSpecialCategory(command.serviceCategory) {
                command.hasProjectIdParam = true
            } else if innerParam.ParamName == userDomainId && config.IsGlobalService {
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
    if param.Position == string(path) {
        return (param.ParamName == userProjectId && !isSpecialCategory(serviceCategory)) ||
            (param.ParamName == userDomainId && config.IsGlobalService)
    }
    return util.IsElemInSliceIgnoreCase(param.ParamName, whiteList) && param.Position == string(header)
}

func isJsonInput(command *Command, inputParams meta.UserParams) (bool, error) {
    jsonInputKey, jsonInputValue := config.GetReservedParamValueAndWarning(inputParams, config.JsonInput, command.isAutoComplete)
    if jsonInputKey == util.NullString {
        return false, nil
    }
    if jsonInputKey == config.JsonInputWithCli {
        return true, parseJsonInputParamValue(command, inputParams, jsonInputValue, jsonInputKey)
    } else {
        _, customizeBodyApi := isSpecialServiceApi(command.service, command.operation)
        if !customizeBodyApi {
            jsonInputValue.ParamType = meta.SysAndApiTypeParam
            // 非特殊接口不需要询问用户参数位置归属,直接返回jsonInput的值
            return true, parseJsonInputParamValue(command, inputParams, jsonInputValue, jsonInputKey)
        }
        systemParam, both, err := isInCustomizeBody(jsonInputKey, jsonInputValue.Value, customizeBodyApi)
        if err != nil {
            return true, err
        }
        if systemParam {
            jsonInputValue.ParamType = meta.SystemTypeParam
            // 特殊接口,经用户确认将jsonInput作为系统参数,则返回当前jsonInput数据,同时标识当前jsonInput参数是系统参数,避免transformParam()时再次询问用户
            return true, parseJsonInputParamValue(command, inputParams, jsonInputValue, jsonInputKey)
        }
        if both {
            jsonInputValue.ParamType = meta.SysAndApiTypeParam
            return true, parseJsonInputParamValue(command, inputParams, jsonInputValue, jsonInputKey)
        }
        jsonInputValue.ParamType = meta.ApiTypeParam
    }
    return false, nil
}

// 当用户已确认jsonInput的参数是系统参数时，解析jsonInput的参数值
func parseJsonInputParamValue(command *Command, inputParams meta.UserParams, jsonInputValue *meta.UserParamValue, jsonInputKey string) error {
    util.Warnln(util.GetMessageWithOneParam(util.MSG_JSONINPUT_PARAMETERS_PRECEDING_TIPS, jsonInputKey))
    if jsonInputValue.Value == util.NullString {
        return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, jsonInputKey))
    }
    if err := parseCustomParamValue(jsonInputValue, command, inputParams, jsonInputKey); err != nil {
        return err
    }
    command.jsonInputInfo = &jsonInputInfo{key: jsonInputKey, value: jsonInputValue.Value}
    return nil
}

func checkRequiredParam(command *Command, inputParams meta.UserParams) error {
    jsonInput, err := isJsonInput(command, inputParams)
    if err != nil {
        return err
    }
    requiredParams := getRequiredParams(command)
    if len(requiredParams) == 0 || jsonInput {
        return nil
    }
    var isMissRequire bool
    var missedRequiredParam []string
    for _, requireParam := range requiredParams {
        isMissRequire = true
        if isInParamWhitelist(requireParam, command.serviceCategory) {
            continue
        }
        for paramKey := range inputParams {
            if paramMach, _ := checkIsParamObject(requireParam.ParamName, paramKey); paramMach {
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
        return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, missedRequiredParam[0]))
    }
    if len(missedRequiredParam) >= maxParamPrintCount {
        missedRequiredParam = append(missedRequiredParam[:maxParamPrintCount], config.Ellipsis)
    }
    requiredParamStr := util.NewlineSeparator + strings.Join(missedRequiredParam, util.NewlineSeparator)
    return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, requiredParamStr))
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
                util.Errorln(util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_MISMATCH_ERROR, srcString, templateString)))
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

func checkAndSetParamValue(upItem *interface{}, index int, paramKey string, paramValue *meta.UserParamValue, innerParam meta.InnerParam) error {
    if upItemMap, ok := (*upItem).(map[string]interface{}); ok {
        if strings.HasPrefix(innerParam.ParamType, util.ParamTypeNonFlag) {
            // 此处为处理“not”下的参数类型赋值，包括“!array”和“!object”；参数类型有“not”标记，即不确定其类型时，直接赋值，不做类型转换
            upItemMap[paramKey] = valueForDryRun(paramValue)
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

func getAndCheckArrayIdx(paraName, index string) (int, error) {
    arrayIdx, err := strconv.Atoi(index)
    if err != nil || arrayIdx < 0 {
        return arrayIdx, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_INDEX_INVALID_ERROR, paraName))
    }

    if arrayIdx == 0 {
        return arrayIdx, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_INDEX_0_ERROR, paraName))
    }

    return arrayIdx, nil
}

func getContentTypeParam(headers meta.UserParams) bool {
    for key := range headers {
        if strings.EqualFold(contentTypeKey, key) {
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
            return util.UseTagError(util.GetMessage(util.MSG_SPEIC_QUOTE_ERROR))
        }
        if !isParam(tempParams[index]) || !isParam(tempParams[index+1]) {
            continue
        }
        if strings.EqualFold(tempParams[index], tempParams[index+1]) && isNoValueParam(tempParams[index]) {
            return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, tempParams[index]))
        }
        paramKeyPost, _ := getParamDetail(tempParams[index+1])
        if paramKeyCur == paramKeyPost {
            cliReservedParam, nonCliReservedParam := checkIsReservedParam(paramKeyCur)
            if cliReservedParam {
                return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_RESERVED_PARAM_WITH_CLI_DUPLICATE_ERROR, paramKeyCur, supportJsonInputUrl))
            }
            if nonCliReservedParam {
                return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_RESERVED_PARAM_DUPLICATE_ERROR, paramKeyCur, config.ReservedParamLib[paramKeyCur], util.CliName))
            }
            return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, paramKeyCur))
        }
    }
    _, paramValue := getParamDetail(tempParams[len(tempParams)-1])
    if strings.Contains(paramValue, " -") {
        return util.UseTagError(util.GetMessage(util.MSG_SPEIC_QUOTE_ERROR))
    }
    return nil
}

// 校验补全时的参数格式和是否重复
func checkCompParamFormatAndDup(inputParams []string, currentParam string) bool {
    tempInputParams := inputParams
    if isParam(currentParam) && strings.Contains(currentParam, util.EqualSign) {
        tempInputParams = append(tempInputParams, currentParam)
    }
    // 校验参数是否重复
    err := hasDuplicateParam(tempInputParams)
    if err != nil {
        return false
    }
    if util.IsHelp(tempInputParams) {
        return true
    }
    for _, v := range tempInputParams {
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
        if !isParam(commandStr[index]) && !isNoValueParam(commandStr[index]) {
            continue
        }
        optionIdx = index
        for ii := optionIdx + 1; ii < len(commandStr); ii++ {
            if !isParam(commandStr[ii]) && !isNoValueParam(commandStr[ii]) {
                commandStr[ii], commandStr[optionIdx] = commandStr[optionIdx], commandStr[ii]
                break
            }
        }
    }
}

func removeSystemParam(inputParams meta.UserParams, targetParams ...string) {
    // 移除--debug,-y,--dryrun,--help等选项.因入参中此参数可忽略大小写,故使用strings.EqualFold()
    targetKeyInMap := make([]string, 0)
    for paramKey, paramValue := range inputParams {
        for _, v := range targetParams {
            if strings.EqualFold(paramKey, v) && paramValue.Value == util.NullString {
                targetKeyInMap = append(targetKeyInMap, paramKey)
                break
            }
        }
    }
    for _, paramKey := range targetKeyInMap {
        delete(inputParams, paramKey)
    }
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
func checkTimeoutParams(context *Context) error {
    // 设置readTimeout的值
    readTimeoutInCommand, err := setTimeoutByCondition(context, config.ReadTimeout)
    if err != nil {
        return err
    }
    // 设置connectTimeout的值
    connectTimeoutInCommand, err := setTimeoutByCondition(context, config.ConnectTimeout)
    if err != nil {
        return err
    }

    if readTimeoutInCommand.Value != util.NullString && connectTimeoutInCommand.Value != util.NullString {
        util.CLIDebug(fmt.Sprintf("Read and connection timeouts are %ss and %ss respectively.", valueForDebug(readTimeoutInCommand), valueForDebug(connectTimeoutInCommand)))
        return nil
    }
    if context.command.customProfile == nil {
        currentProfile, err := getApiCommandCustomProfile(*(context.command), context.inputParams, config.ReadTimeout)
        if err != nil {
            profileKey, _ := config.GetReservedParamValue(context.inputParams, config.ProfileField)
            if profileKey == util.NullString && config.NoConfigExistError(err.Error()) {
                util.CLIDebug(fmt.Sprintf("Read and connection timeouts are %gs and %gs respectively.", config.TimeoutMap[config.ReadTimeout].Seconds(), config.TimeoutMap[config.ConnectTimeout].Seconds()))
                return nil
            }
            return err
        }
        context.command.customProfile = &currentProfile
    }
    // 从配置文件中取值
    if readTimeoutInCommand.Value == util.NullString && context.command.customProfile.ReadTimeout > 0 {
        config.TimeoutMap[config.ReadTimeout] = time.Duration(context.command.customProfile.ReadTimeout) * time.Second
        readTimeoutInCommand.Value = strconv.Itoa(context.command.customProfile.ReadTimeout)
    }
    if connectTimeoutInCommand.Value == util.NullString && context.command.customProfile.ConnectTimeout > 0 {
        config.TimeoutMap[config.ConnectTimeout] = time.Duration(context.command.customProfile.ConnectTimeout) * time.Second
        connectTimeoutInCommand.Value = strconv.Itoa(context.command.customProfile.ConnectTimeout)
    }
    util.CLIDebug(fmt.Sprintf("Read and connection timeouts are %ss and %ss respectively.", valueForDebug(readTimeoutInCommand), valueForDebug(connectTimeoutInCommand)))
    return nil
}

// true代表timeout的值是从命令行输入的参数中获取
func setTimeoutByCondition(context *Context, standardTimeoutParam string) (*meta.UserParamValue, error) {
    timeoutKey, timeoutValue := config.GetReservedParamValueAndWarning(context.inputParams, standardTimeoutParam, context.command.isAutoComplete)
    if timeoutKey == util.NullString {
        return &meta.UserParamValue{}, nil
    }
    timeoutValue.ParamType = meta.SysAndApiTypeParam
    err := parseCustomParamValue(timeoutValue, context.command, context.inputParams, timeoutKey)
    if err != nil {
        return &meta.UserParamValue{}, err
    }
    err = setTimeout(timeoutKey, standardTimeoutParam, timeoutValue)
    return timeoutValue, err
}

func setTimeout(paramName, standardTimeoutParam string, value *meta.UserParamValue) error {
    timeout, err := strconv.Atoi(value.Value)
    if err != nil || timeout <= 0 {
        return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramName, fmt.Sprintf("Min.: %d", config.MinTimeout)))
    }
    config.TimeoutMap[standardTimeoutParam] = time.Duration(timeout) * time.Second
    value.IntValue = timeout
    return nil
}

// 校验系统级命令的参数是否是该命令允许输入的参数；同时校验参数是否输入了多种指定output类型的参数
func checkSystemParamKey(userParams meta.UserParams, sysParam []string) error {
    if len(sysParam) == 0 {
        if len(userParams) > 0 {
            return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, buildInvalidParamMess(userParams)))
        }
        return nil
    }
    var flag bool
    for paramKey, userParamValue := range userParams {
        flag = false
        for _, param := range sysParam {
            // g42环境暂不支持在线模式，执行set命令时校验cli-offline参数报错处理
            if paramKey == config.Offline && config.IsG42Environment() {
                return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_THIS_VERSION_ERROR, util.CliName, paramKey))
            }

            // 若参数等于系统参数或带cli-前缀的系统参数
            if paramKey == param {
                flag = true
                break
            }
            cliParam, ok := config.ReservedParamLib[param]
            if ok && paramKey == cliParam {
                flag = true
                break
            }
        }
        if !flag {
            return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
        }

        if userParamValue.Value == util.NullString {
            cliUserKey, ok := config.ReservedParamLib[paramKey]
            if !ok {
                return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey))
            }
            cliUserValue, ok := userParams[cliUserKey]
            if !ok {
                return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey))
            } else if cliUserValue.Value == util.NullString {
                return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, cliUserKey))
            }
        }
    }
    return nil
}

// 提示不正确的参数列表,默认提示前三个,超过的用...代替
func buildInvalidParamMess(userParams meta.UserParams) string {
    var param string
    var index int
    for paramKey := range userParams {
        if index < config.DefaultWrongParamNumInMess {
            param += paramKey + util.Comma
            index++
            continue
        }
        param = strings.TrimSuffix(param, util.Comma) + config.Ellipsis
        return param
    }
    return strings.TrimSuffix(param, util.Comma)
}
