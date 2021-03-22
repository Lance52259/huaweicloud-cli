// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "fmt"
    "github.com/c-bata/go-prompt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "os"
    "sort"
    "strconv"
    "strings"
    "time"
)

type Complete struct {
    CurrentArgs string
    Args        []string
    Parameter   []string
}

// 进行命令自动补全
func (complete *Complete) AutoCompletion() []prompt.Suggest {
    args := complete.Args
    currentArgs := complete.CurrentArgs
    TimeoutMap[config.ReadTimeout] = 500 * time.Millisecond
    TimeoutMap[config.ConnectTimeout] = 200 * time.Millisecond
    var resultList []prompt.Suggest
    // 校验参数是否重复及各参数的格式是否合法
    if !checkCompParamFormatAndDup(complete.Parameter, complete.CurrentArgs) {
        return resultList
    }
    if len(args) >= 1 {
        return complete.serviceAutoComplete()
    }
    // 校验当前已输入系统参数的合法性
    if !complete.checkSysParamLegal(paramCommand) {
        return resultList
    }
    if strings.Contains(currentArgs, util.EqualSign) {
        // 有等号时补全参数的value
        return complete.completeSysParamValues()
    } else if strings.HasPrefix(currentArgs, util.ParamOnePrefix) {
        // 补全系统参数
        return complete.getPromptSuggest(paramCommand)
    }
    // 获取所有服务
    if serviceDefinitionList, _, err := getAllService(); err == nil {
        resultList = removeDupServiceSuggest(serviceDefinitionList)
    }
    resultList = append(resultList, buildSystemCommandSuggest()...)
    sortPromptSuggest(resultList)
    return resultList
}

func sortPromptSuggest(result []prompt.Suggest) {
    sort.Slice(result, func(i, j int) bool {
        return result[i].Text < result[j].Text
    })
}

// 补全系统命令参数，对已输入参数key校验（即当前命令是否允许输入该参数）
func (complete *Complete) checkSysParamLegal(paramCommand []string) bool {
    inputParam := make([]string, len(complete.Parameter))
    copy(inputParam, complete.Parameter)
    if isParam(complete.CurrentArgs) && strings.Contains(complete.CurrentArgs, util.EqualSign) {
        inputParam = append(inputParam, complete.CurrentArgs)
    }
    for _, param := range paramCommand {
        for i := len(inputParam) - 1; i >= 0; i-- {
            if paramEqualsSysCommandParam(inputParam[i], param) || util.IsContainParam(inputParam[i], cliSysParamWhiteList) {
                inputParam = append(inputParam[:i], inputParam[i+1:]...)
            }
        }
    }
    if len(inputParam) > 0 {
        return false
    }
    return true
}

// 补全系统命令参数时不重复提示已输入参数
func (complete *Complete) getPromptSuggest(paramCommand []string) []prompt.Suggest {
    var suggestList []prompt.Suggest
    var flag bool
    if util.IsHelp(complete.Parameter) {
        return suggestList
    }
    for _, suggestParam := range paramCommand {
        for _, param := range complete.Parameter {
            if paramEqualsSysCommandParam(param, suggestParam) {
                flag = true
                break
            }
        }
        if flag {
            flag = false
            continue
        }
        if paramDescription, ok := config.ReservedParamOptions[suggestParam[2:]]; ok {
            suggestList = append(suggestList, prompt.Suggest{Text: suggestParam, Description: util.GetMessage(paramDescription)})
        }
    }
    return suggestList
}

// 判断当前参数与待补全的参数是否相等
func paramEqualsSysCommandParam(inputParam, param string) bool {
    inputParamKey, _ := getParamDetail(inputParam)
    if isNoValueParam(param) {
        if strings.EqualFold(inputParamKey, param) {
            return true
        }
    } else if inputParamKey == param[2:] {
        return true
    }
    return false
}

func PrintAutoComplete(services []prompt.Suggest, currentArgs string) {
    w := os.Stdout
    var err error
    for _, service := range services {
        if !strings.HasPrefix(strings.ToLower(service.Text), strings.ToLower(currentArgs)) {
            continue
        }
        if strings.Contains(currentArgs, util.EqualSign) {
            if split := strings.Split(service.Text, util.EqualSign); len(split) > 1 {
                _, err = PrintfWithFormat(w, "%s\n", split[1])
            }
        } else {
            _, err = PrintfWithFormat(w, "%s\n", service.Text)
        }
        if err != nil {
            return
        }
    }
}

// 自动补全系统命令或服务接口参数
func (complete *Complete) serviceAutoComplete() []prompt.Suggest {
    if len(complete.Args) < 1 {
        return nil
    }
    // 获取系统命令及参数
    if util.IsElemInSlice(strings.ToLower(complete.Args[0]), systemOperates) {
        return complete.getSystemParam()
    }
    // 获取服务及接口参数
    return complete.getServiceParameter()
}

// 获取系统命令或参数
func (complete *Complete) getSystemParam() []prompt.Suggest {
    args := complete.Args
    serviceName := strings.ToLower(args[0])
    var suggestList []prompt.Suggest
    if len(args) == 1 {
        if serviceName == metaOperate {
            return completeMetaParam(complete.Parameter)
        } else if systemOperationSuggest, ok := systemOperationSuggests[serviceName]; ok {
            return systemOperationSuggest()
        }
    } else if len(args) == 2 {
        return complete.getConfigureOrLogParam(serviceName, strings.ToLower(args[1]))
    }
    return suggestList
}

// 校验和补全meta命令的参数
func completeMetaParam(params []string) []prompt.Suggest {
    // 校验当前已输入meta命令系统参数的合法性
    for _, param := range params {
        if strings.EqualFold(paramHelp, param) || strings.EqualFold(clear, param) {
            return nil
        }
        if !util.IsContainParam(param, cliSysParamWhiteList) {
            return nil
        }
    }
    return []prompt.Suggest{{Text: clear, Description: util.GetMessage(util.MSG_META_USAGE_TIP)}}
}

// 获取configure或log的相关参数
func (complete *Complete) getConfigureOrLogParam(serviceName, apiName string) []prompt.Suggest {
    if serviceName == configureOperate {
        confParameter, ok := confParameters[apiName]
        if !ok {
            return nil
        }
        // 校验当前已输入的configure命令参数的合法性
        if !complete.checkSysParamLegal(confParameter) {
            return nil
        }
        if strings.Contains(complete.CurrentArgs, util.EqualSign) {
            return complete.completeSysParamValues()
        }
        return complete.getPromptSuggest(confParameter)
    } else if serviceName == logOperate {
        logParameter, ok := logParameters[apiName]
        if !ok {
            return nil
        }
        // 校验当前已输入的log命令参数的合法性
        if !complete.checkSysParamLegal(logParameter) {
            return nil
        }
        if strings.Contains(complete.CurrentArgs, util.EqualSign) {
            return complete.completeSysParamValues()
        }
        return complete.getPromptSuggest(logParameter)
    }
    return nil
}

// 根据当前系统参数判断是否要补全参数的value值
func (complete *Complete) completeSysParamValues() []prompt.Suggest {
    var paramSlice []prompt.Suggest
    if !isParam(complete.CurrentArgs) {
        return paramSlice
    }
    idx := strings.Index(complete.CurrentArgs, util.EqualSign)
    if idx <= 2 {
        return paramSlice
    }
    currentParamKey := complete.CurrentArgs[2:idx]
    paramSlice = buildSysParamValueSuggest(currentParamKey)
    sortPromptSuggest(paramSlice)
    return paramSlice
}

// 补全系统参数的value值，例如：--lang，--level，--mode，--profile
func buildSysParamValueSuggest(currentParamKey string) []prompt.Suggest {
    var paramSlice []prompt.Suggest
    if sysParamValue, ok := config.SystemParamValue[currentParamKey]; ok {
        for _, value := range sysParamValue {
            paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(value)})
        }
    } else if currentParamKey == config.ProfileField {
        configuration, err := config.GetConfiguration()
        if err != nil || len(configuration.Profiles) == 0 {
            return paramSlice
        }
        for _, pf := range configuration.Profiles {
            paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(pf.ProfileName)})
        }
    }
    return paramSlice
}

// 获取服务接口或参数
func (complete *Complete) getServiceParameter() []prompt.Suggest {
    argsLen := len(complete.Args)
    serviceName := strings.ToLower(complete.Args[0])
    if argsLen == 1 {
        operationList, _, err := getServiceOperations(serviceName)
        if err != nil {
            return nil
        }
        serviceParamSlice := getParamSuggests(operationList)
        sortPromptSuggest(serviceParamSlice)
        return serviceParamSlice
    } else if argsLen == 2 {
        return complete.getServiceParam(serviceName, complete.Args[1])
    }
    return nil
}

// 拼接api接口名和版本号
func combApiAndVersion(apiName string, version string) string {
    return apiName + util.RefSeparator + version
}

// 获取服务参数列表
func (complete *Complete) getServiceParam(serviceName, operation string) []prompt.Suggest {
    var paramSlice []prompt.Suggest
    standardService, category, err := isServiceValid(serviceName)
    if err != nil {
        return paramSlice
    }
    compCommand := &Command{service: standardService, serviceCategory: category, isAutoComplete: true}
    operationList, err := isOperationValid(compCommand, operation)
    if err != nil {
        return paramSlice
    }
    compCommand.isMultiple = operationList.IsMultiple
    regionList, _, err := GetApiRegionList(compCommand.service, strings.Split(compCommand.operation, util.RefSeparator))
    if err != nil || regionList == nil {
        return paramSlice
    }
    allParam := append(complete.Parameter, complete.CurrentArgs)
    region, regionIndex := compCommand.getCommandRegion(allParam)
    if !util.IsElemInSlice(region, regionList.RegionList) {
        return complete.completeRegionValue(regionIndex, region, regionList)
    }
    // 根据region信息添加接口版本信息
    addApiVersionInfo(compCommand, region)
    compCommand.definition, err = getProductTemplate(compCommand, region)
    if err != nil {
        return paramSlice
    }
    // 排序
    sort.Sort(ParamSlice(compCommand.definition.Params))

    // 输入等号时提示参数值
    if strings.Contains(complete.CurrentArgs, util.EqualSign) {
        return complete.completeParamValues(compCommand)
    }
    if util.IsHelp(complete.Parameter) {
        return paramSlice
    }
    // 处理参数，非必要参数不展示
    printHiddenParams, hasRegion, err := complete.getHiddenParams(compCommand.service, compCommand.definition.Params)
    if err != nil {
        return paramSlice
    }
    if !hasRegion {
        // 添加默认参数region
        paramSlice = append(paramSlice, prompt.Suggest{Text: paramRegionWithCli, Description: "(required) [string] " + getRegionOrProjectUsage(config.Region)})
    }
    var description string
    for _, param := range compCommand.definition.Params {
        if param.ParamName == util.NullString || util.IsElemInSlice(param.ParamName, printHiddenParams) {
            continue
        }
        description = param.Usage
        if isNeedChangeDescription(&param, category) {
            description = getRegionOrProjectUsage(config.SystemProjectId)
        }
        if param.ParamType != util.NullString {
            description = "[" + param.ParamType + "] " + description
        }
        if param.Required {
            description = "(required) " + description
        }
        paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + param.ParamName, Description: description})
    }
    return paramSlice
}

// 获取当前region值,并去除值中的引号
func (c *Command) getCommandRegion(allParam []string) (string, int) {
    region, regionIndex := getRegionForYaml(allParam, c.service, c.operation, true)
    unquoteRegion, err := strconv.Unquote(region)
    if err == nil {
        region = unquoteRegion
    }
    return region, regionIndex
}

// 当前region不正确时，提示正确的region值
func (complete *Complete) completeRegionValue(regionIndex int, region string, regionList *meta.ApiRegionList) []prompt.Suggest {
    var paramSlice []prompt.Suggest
    // region的值来自于cli-region的时候，且当前输入的参数非“--cli-region=x”时，不再提示region参数值
    if regionIndex == config.CliRegionMark && paramRegionWithCliEqual+region != complete.CurrentArgs {
        // 若错误的region来自于当前输入行的cli-region，则不再提示补全任何参数
        return paramSlice
    }

    regionKey := paramRegionEqual
    // 命令行中已输入“--cli-region=x”/已存在“--region=xx”/正在输入“--cli-region=”时，提示“--cli-region=xxx”
    if (regionIndex == config.CliRegionMark || (regionIndex > 0 && len(complete.Parameter) > 1)) || strings.HasPrefix(paramRegionWithCliEqual, complete.CurrentArgs) {
        regionKey = paramRegionWithCliEqual
    }
    for _, value := range regionList.RegionList {
        paramSlice = append(paramSlice, prompt.Suggest{Text: regionKey + strconv.Quote(value)})
    }
    sortPromptSuggest(paramSlice)
    return paramSlice
}

// 自动补全当前参数的value值
func (complete *Complete) completeParamValues(compCommand *Command) []prompt.Suggest {
    var paramSlice []prompt.Suggest
    if compCommand == nil || !isParam(complete.CurrentArgs) {
        return paramSlice
    }
    idx := strings.Index(complete.CurrentArgs, util.EqualSign)
    if idx <= 2 {
        return paramSlice
    }
    currentParamKey := complete.CurrentArgs[2:idx]
    if currentParamKey == config.Region || currentParamKey == config.RegionWithCli {
        regionList, _, err := GetApiRegionList(compCommand.service, strings.Split(compCommand.operation, util.RefSeparator))
        if err == nil {
            for _, value := range regionList.RegionList {
                paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(value)})
            }
            sortPromptSuggest(paramSlice)
        }
        return paramSlice
    }
    if util.IsHelp(complete.Parameter) {
        return paramSlice
    }
    if paramSlice = buildSysParamValueSuggest(currentParamKey); len(paramSlice) > 0 {
        return paramSlice
    }
    if compCommand.definition == nil || compCommand.definition.Params == nil {
        return paramSlice
    }
    for _, param := range compCommand.definition.Params {
        if paramMach, _ := checkIsParamObject(param.ParamName, replaceDigits(currentParamKey)); paramMach {
            return getParamValueFromYaml(param, complete.CurrentArgs[:idx+1])
        }
    }
    return paramSlice
}

// 自动补全时提示参数的value值选项，包括：bool类型，枚举类型，默认值
func getParamValueFromYaml(param meta.InnerParam, paramKey string) []prompt.Suggest {
    if param.ParamType == string(booleanType) {
        return []prompt.Suggest{{Text: paramKey + "true"}, {Text: paramKey + "false"}}
    }
    var paramSlice []prompt.Suggest
    if len(param.EnumValue) > 0 {
        for _, value := range param.EnumValue {
            enumStr, ok := value.(string)
            if ok {
                paramSlice = append(paramSlice, prompt.Suggest{Text: paramKey + strconv.Quote(enumStr)})
            }
        }
        sortPromptSuggest(paramSlice)
        return paramSlice
    }
    if param.Default != nil {
        if param.ParamType == string(stringType) || param.ParamType == string(arrayStringType) {
            if defaultStr, ok := param.Default.(string); ok {
                return append(paramSlice, prompt.Suggest{Text: paramKey + strconv.Quote(defaultStr)})
            }
        } else {
            return append(paramSlice, prompt.Suggest{Text: paramKey + fmt.Sprint(param.Default)})
        }
    }

    return paramSlice
}

// 获取当前已输入的参数，后续补全时不重复提示 & 对已输入的参数key做校验（校验已输入参数是否允许在当前接口中输入）
func (complete *Complete) getHiddenParams(service string, apiParams []meta.InnerParam) ([]string, bool, error) {
    var hasRegion bool
    printHiddenParams := hiddenParams
    if util.IsContainParam(service, denyAkSkService) {
        printHiddenParams = denyAkSkHiddenParams
    }
    // 命令行中已有参数不重复提示
    for _, inputParam := range complete.Parameter {
        paramKey, _ := getParamDetail(inputParam)
        // 校验已输入参数是否是允许输入的系统参数/接口参数
        if !checkInputParamAllow(paramKey, apiParams) {
            return nil, hasRegion, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
        }
        // 自定义map和数组类型的参数可重复提示
        if strings.Contains(paramKey, util.ParamArray) || strings.Contains(paramKey, util.ParamObject) {
            continue
        }
        printHiddenParams = append(printHiddenParams, paramKey)
        if paramKey == config.Region || paramKey == config.RegionWithCli {
            hasRegion = true
        }
    }
    return printHiddenParams, hasRegion, nil
}

// 校验自动补全时已输入参数是否是允许输入的系统参数/接口参数
func checkInputParamAllow(paramKey string, apiParams []meta.InnerParam) bool {
    if util.IsContainParam(paramKey, apiNoValueParamList) {
        return true
    }
    cliReservedParam, nonCliReservedParam := checkIsReservedParam(paramKey)
    if cliReservedParam || nonCliReservedParam {
        return true
    }
    originParamKey := replaceDigits(paramKey)
    for index := 0; index < len(apiParams); index++ {
        innerParam := apiParams[index]
        requireParam := innerParam.ParamName
        if paramMach, _ := checkIsParamObject(requireParam, originParamKey); paramMach {
            return true
        }
    }
    if paramKey == userProjectId {
        return true
    }
    return false
}

func isNeedChangeDescription(param *meta.InnerParam, category string) bool {
    if param.ParamName == config.SystemProjectId {
        return true
    }
    return param.ParamName == userProjectId && param.Position == string(path) && !isSpecialCategory(category)
}

// 格式化输出
func PrintfWithFormat(w io.Writer, format string, args ...interface{}) (int, error) {
    return fmt.Fprint(w, fmt.Sprintf(format, args...))
}

// bash环境获取命令行输入信息
func ParseAutoCompletionForBash() *Complete {
    return ParseCompletion(os.Getenv(util.CompLine), os.Getenv(util.CompPoint))
}

// 解析命令行输入信息并对参数做预处理
func ParseCompletion(line, point string) *Complete {
    if line == util.NullString {
        return nil
    }

    compPoint, err := strconv.Atoi(point)

    if err != nil {
        return nil
    }

    if compPoint >= len(line) {
        compPoint = len(line)
    }

    args := parseLineForAutoCompletion(line, compPoint)
    allArgsLen := len(args)
    if allArgsLen == 0 {
        return nil
    } else if allArgsLen == 1 {
        return &Complete{}
    }
    var current string
    current = args[allArgsLen-1]
    args = args[:allArgsLen-1]

    // 将args中以"-"为前缀的参数放至参数列表
    var paramArgs []string
    for i := allArgsLen - 2; i >= 0; i-- {
        if strings.HasPrefix(args[i], util.ParamOnePrefix) {
            paramArgs = append(paramArgs, args[i])
            args = append(args[:i], args[i+1:]...)
        }
    }
    // 去除命令行中的“hcloud”
    args = args[1:]
    return &Complete{
        CurrentArgs: current,
        Args:        args,
        Parameter:   paramArgs,
    }
}

// 解析命令行信息
func parseLineForAutoCompletion(line string, point int) []string {
    var param []rune
    args := make([]string, 0)
    var inQuote bool
    for index, char := range line[:point] {
        switch char {
        case ' ', '\t':
            if inQuote {
                param = append(param, char)
                continue
            }
            if param != nil {
                args = append(args, string(param))
            }
            param = nil
        case '"':
            param = append(param, char)
            if index > 0 && line[index-1] == '\\' {
                continue
            }
            inQuote = !inQuote
        default:
            param = append(param, char)
        }
    }

    return append(args, string(param))
}

func buildConfigureOperateSuggests() []prompt.Suggest {
    return []prompt.Suggest{
        {Text: config.InitOperation, Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP)},
        {Text: config.SetOperation, Description: util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIP)},
        {Text: config.ListOperation, Description: util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIP)},
        {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP)},
        {Text: config.DeleteOperation, Description: util.GetMessage(util.MSG_CONFIG_DELETE_USAGE_TIP)},
        {Text: config.TestOperation, Description: util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIP)},
    }
}

func buildAutoCompleteOperateSuggests() []prompt.Suggest {
    return []prompt.Suggest{
        {Text: config.On, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_ON_USAGE_TIP)},
        {Text: config.Off, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_OFF_USAGE_TIP)},
    }
}

func buildLogOperateMap() []prompt.Suggest {
    return []prompt.Suggest{
        {Text: config.SetOperation, Description: util.GetMessage(util.MSG_LOG_SET_USAGE_TIP)},
        {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_LOG_SHOW_USAGE_TIP)},
    }
}

func buildSystemCommandSuggest() []prompt.Suggest {
    return []prompt.Suggest{
        {Text: configureOperate, Description: util.GetMessage(util.MSG_CONFIG_HELP_TIP)},
        {Text: updateOperate, Description: util.GetMessage(util.MSG_UPDATE_USAGE_TIP)},
        {Text: metaOperate, Description: util.GetMessage(util.MSG_META_USAGE_TIP)},
        {Text: versionOperate, Description: util.GetMessage(util.MSG_VERSION_USAGE_TIP)},
        {Text: autoCompleteOperate, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_HELP_TIP)},
        {Text: logOperate, Description: util.GetMessage(util.MSG_LOG_HELP_TIP)},
    }
}
