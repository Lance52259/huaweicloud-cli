// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "encoding/json"
    "fmt"
    "github.com/c-bata/go-prompt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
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
    userParams  meta.UserParams
}

var completeParam = map[string]map[string][]string{
    configureOperate: confParameters,
    logOperate:       logParameters,
    templateOperate:  templateParameters,
}

// 进行命令自动补全
func (complete *Complete) AutoCompletion() []prompt.Suggest {
    util.DebugMode = false
    args := complete.Args
    currentArgs := complete.CurrentArgs
    var resultList []prompt.Suggest

    // 校验参数是否重复及各参数的格式是否合法
    if !checkCompParamFormatAndDup(complete.Parameter, complete.CurrentArgs) {
        return resultList
    }

    autoCompleteCommand := &Command{isAutoComplete: true}
    if len(args) == 2 {
        autoCompleteCommand.service = args[0]
        autoCompleteCommand.operation = args[1]
    } else if len(args) == 1 {
        autoCompleteCommand.service = args[0]
    }
    // 构建ClientSkipSecureVerify便于后续处理
    userParams, err := parseInputParamToUserParams(autoCompleteCommand, complete.Parameter)
    if err != nil {
        return resultList
    }
    complete.userParams = userParams
    if needSkipParam(autoCompleteCommand) {
        if err = buildSkipSecureVerify(userParams, autoCompleteCommand); err != nil {
            return resultList
        }
    }
    config.TimeoutMap[config.ReadTimeout] = time.Second
    config.TimeoutMap[config.ConnectTimeout] = 500 * time.Millisecond

    if len(args) >= 1 {
        return complete.serviceAutoComplete(autoCompleteCommand)
    }
    // 校验当前已输入系统参数的合法性
    if !complete.checkSysParamLegal(paramCommandForComplete) {
        return resultList
    }
    if strings.Contains(currentArgs, util.EqualSign) {
        // 有等号时补全参数的value
        return complete.completeSysParamValues(autoCompleteCommand)
    } else if strings.HasPrefix(currentArgs, util.ParamOnePrefix) {
        // 补全系统参数
        return complete.getSysCommandPromptSuggest(paramCommandForComplete, autoCompleteCommand)
    }
    // 获取所有服务
    if serviceDefinitionList, _, err := getAllService(autoCompleteCommand.isAutoComplete); err == nil {
        resultList = removeDupServiceSuggest(serviceDefinitionList)
    }
    resultList = append(resultList, buildSystemCommandSuggest()...)
    sortPromptSuggest(resultList)
    return resultList
}

func sortPromptSuggest(result []prompt.Suggest) {
    sort.Slice(result, func(i, j int) bool {
        if result[i].Text == util.ParamPrefix+config.RegionWithCli {
            return true
        }
        if result[j].Text == util.ParamPrefix+config.RegionWithCli {
            return false
        }
        iHasPrefix := strings.HasPrefix(result[i].Description, "(required) ")
        jHasPrefix := strings.HasPrefix(result[j].Description, "(required) ")
        if iHasPrefix && jHasPrefix {
            return result[i].Text < result[j].Text
        }

        if iHasPrefix {
            return true
        }

        if jHasPrefix {
            return false
        }

        return result[i].Text < result[j].Text
    })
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
            if util.IsElemInSliceIgnoreCase(inputParamKey, cliSysParamWhiteList) || paramEqualsSysCommandParam(inputParamKey, param) {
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

// 补全系统命令参数时不重复提示已输入参数
func (complete *Complete) getSysCommandPromptSuggest(paramCommand []string, autoCompleteCommand *Command) []prompt.Suggest {
    var suggestList []prompt.Suggest
    var flag bool
    if autoCompleteCommand.isHelp {
        return suggestList
    }
    needSkipCustomFlag := needSkipCustomFlagParam(autoCompleteCommand)
    for _, suggestParam := range paramCommand {
        if needSkipCustomFlag && suggestParam == paramCustomFlagWithCli {
            continue
        }
        for inputParamKey, inputParamValue := range complete.userParams {
            if paramEqualsSysCommandParam(inputParamKey, suggestParam) || isConflictParam(inputParamKey, inputParamValue.Value, suggestParam[2:]) {
                flag = true
                break
            }
        }
        if flag {
            flag = false
            continue
        }
        if suggestParam[2:] == config.ProfileFieldWithCli && isProfileFieldRequired(autoCompleteCommand) {
            suggestList = append(suggestList, prompt.Suggest{Text: suggestParam, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIP)})
            continue
        }
        if paramDescription, ok := config.ReservedParamOptions[suggestParam[2:]]; ok {
            suggestList = append(suggestList, prompt.Suggest{Text: suggestParam, Description: util.GetMessage(paramDescription)})
        }
    }
    return suggestList
}

// 若当前待提示的参数是cli-profile,且当前命令是configure delete,则cli-profile提示信息特殊处理
func isProfileFieldRequired(autoCompleteCommand *Command) bool {
    return autoCompleteCommand.service == configureOperate && autoCompleteCommand.operation == config.DeleteOperation
}

// 若当前是交互模式,且命令是configure set,则不提示cli-custom参数.因为该参数缺省为“--cli-custom=false”,若提示用户可能赋值为true,可能会出现交互式中无法退出的问题
func needSkipCustomFlagParam(autoCompleteCommand *Command) bool {
    return util.InteractiveMode && autoCompleteCommand.service == configureOperate && autoCompleteCommand.operation == config.SetOperation
}

// 避免提示互相冲突的参数
func isConflictParam(currentParamKey, currentParamValue string, suggestParam string) bool {
    userConflictParams := []string{config.AccessKeyWithCli, config.SecretKeyWithCli, config.SecurityTokenWithCli,
        config.XAuthTokenWithCli}
    userAuthenticationParams := []string{config.UserNameWithCli, config.PasswordWithCli, config.DomainWithCli}
    tableOutputParams := []string{config.OutputRowsWithCli, config.OutputColsWithCli, config.OutputNumWithCli}
    customConflictParams := []string{config.ModeWithCli, config.RegionWithCli, config.AccessKeyWithCli, config.SecretKeyWithCli,
        config.XAuthTokenWithCli, config.SecurityTokenWithCli, config.LangWithCli, config.SystemProjectIdWithCli, config.DomainIdWithCli,
        config.ReadTimeoutWithCli, config.ConnectTimeoutWithCli, config.RetryCountWithCli, config.SkipSecureVerify}
    if currentParamKey == config.JsonFilterWithCli {
        return util.IsElemInSlice(suggestParam, tableOutputParams)
    }
    if util.IsElemInSlice(currentParamKey, tableOutputParams) {
        return suggestParam == config.JsonFilterWithCli
    }
    if util.IsElemInSlice(currentParamKey, userAuthenticationParams) {
        return util.IsElemInSlice(suggestParam, userConflictParams)
    }
    if util.IsElemInSlice(currentParamKey, userConflictParams) {
        return util.IsElemInSlice(suggestParam, userAuthenticationParams)
    }
    if currentParamKey == config.CustomFlagWithCli && unquoteValue(currentParamValue) == config.TrueStr {
        return util.IsElemInSlice(suggestParam, customConflictParams)
    }
    if util.IsElemInSlice(currentParamKey, customConflictParams) {
        return currentParamKey == config.CustomFlagWithCli
    }
    return false
}

// 判断当前参数与待补全的参数是否相等
func paramEqualsSysCommandParam(inputParam, param string) bool {
    if isNoValueParam(param) {
        return strings.EqualFold(inputParam, param)
    }
    return inputParam == param[2:]
}

func PrintAutoComplete(services []prompt.Suggest, currentArgs string) {
    w := os.Stdout
    for _, service := range services {
        if !strings.HasPrefix(strings.ToLower(service.Text), strings.ToLower(currentArgs)) {
            continue
        }
        if strings.Contains(currentArgs, util.EqualSign) {
            if split := strings.Split(service.Text, util.EqualSign); len(split) > 1 {
                util.WritePrint(w, "%s\n", split[1])
            }
        } else {
            util.WritePrint(w, "%s\n", service.Text)
        }
    }
}

func PrintAutoCompleteForTookit(services []prompt.Suggest, currentArgs string) {
    w := os.Stdout
    var newServices []prompt.Suggest
    for _, service := range services {
        if !strings.HasPrefix(strings.ToLower(service.Text), strings.ToLower(currentArgs)) {
            continue
        }
        if strings.Contains(currentArgs, util.EqualSign) {
            if split := strings.Split(service.Text, util.EqualSign); len(split) > 1 {
                newServices = append(newServices, prompt.Suggest{Text: split[1], Description: service.Description})
            }
        } else {
            newServices = append(newServices, service)
        }
    }
    jsonStr, err := json.Marshal(newServices)
    if err == nil {
        util.WritePrint(w, "%s\n", string(jsonStr))
    }
}

// 自动补全系统命令或服务接口参数
func (complete *Complete) serviceAutoComplete(autoCompleteCommand *Command) []prompt.Suggest {
    if autoCompleteCommand.service == util.NullString {
        return nil
    }
    // 获取系统命令及参数
    if util.IsElemInSlice(strings.ToLower(autoCompleteCommand.service), systemCommand) {
        return complete.getSystemParam(autoCompleteCommand)
    }
    // 获取服务及接口参数
    return complete.getServiceParameter(autoCompleteCommand)
}

// 获取系统命令或参数
func (complete *Complete) getSystemParam(autoCompleteCommand *Command) []prompt.Suggest {
    autoCompleteCommand.service = strings.ToLower(autoCompleteCommand.service)
    var suggestList []prompt.Suggest
    if autoCompleteCommand.operation == util.NullString {
        if autoCompleteCommand.service == metaOperate {
            return completeMetaParam(complete.Parameter)
        } else if autoCompleteCommand.service == updateOperate {
            return complete.completeUpdateParam(autoCompleteCommand)
        } else if systemOperationSuggest, ok := systemOperationSuggests[autoCompleteCommand.service]; ok {
            return systemOperationSuggest()
        }
    } else {
        return complete.getSystemCommandParam(autoCompleteCommand)
    }
    return suggestList
}

// 校验和补全update命令的参数
func (complete *Complete) completeUpdateParam(autoCompleteCommand *Command) []prompt.Suggest {
    // 校验当前已输入的update命令参数的合法性
    if !complete.checkSysParamLegal(updateParam) {
        return nil
    }
    if strings.Contains(complete.CurrentArgs, util.EqualSign) {
        return complete.completeSysParamValues(autoCompleteCommand)
    }
    return complete.getSysCommandPromptSuggest(updateParam, autoCompleteCommand)
}

// 校验和补全meta命令的参数
func completeMetaParam(params []string) []prompt.Suggest {
    // 校验当前已输入meta命令系统参数的合法性
    for _, param := range params {
        if strings.EqualFold(paramHelp, param) || strings.EqualFold(clear, param) {
            return nil
        }
        if !util.IsElemInSliceIgnoreCase(param, cliSysParamWhiteList) {
            return nil
        }
    }
    return []prompt.Suggest{{Text: clear, Description: util.GetMessage(util.MSG_META_USAGE_TIP)}}
}

// 获取configure/log/template的相关参数
func (complete *Complete) getSystemCommandParam(autoCompleteCommand *Command) []prompt.Suggest {
    autoCompleteCommand.operation = strings.ToLower(autoCompleteCommand.operation)
    if paramList, ok := completeParam[autoCompleteCommand.service]; ok {
        sysParameter, ok := paramList[autoCompleteCommand.operation]
        if !ok {
            return nil
        }
        // 校验当前已输入的configure/log/template命令参数的合法性
        if !complete.checkSysParamLegal(sysParameter) {
            return nil
        }
        if strings.Contains(complete.CurrentArgs, util.EqualSign) {
            return complete.completeSysParamValues(autoCompleteCommand)
        }
        return complete.getSysCommandPromptSuggest(sysParameter, autoCompleteCommand)
    }
    return nil
}

// 根据当前系统参数判断是否要补全参数的value值
func (complete *Complete) completeSysParamValues(autoCompleteCommand *Command) []prompt.Suggest {
    var paramSlice []prompt.Suggest
    if !isParam(complete.CurrentArgs) {
        return paramSlice
    }
    idx := strings.Index(complete.CurrentArgs, util.EqualSign)
    if idx <= 2 {
        return paramSlice
    }
    // configure set 命令在交互模式下不提示custom参数
    needSkipCustomFlag := needSkipCustomFlagParam(autoCompleteCommand)
    currentParamKey := complete.CurrentArgs[2:idx]
    paramSlice, _ = buildSysParamValueSuggest(currentParamKey, needSkipCustomFlag, meta.UserParams{})
    sortPromptSuggest(paramSlice)
    return paramSlice
}

// 补全系统参数的value值，例如：--cli-lang，--level，--cli-mode，--cli-custom，--cli-profile, cli-output-num
func buildSysParamValueSuggest(currentParamKey string, isSkipCustomFlag bool, userParams meta.UserParams) ([]prompt.Suggest, bool) {
    paramSlice := make([]prompt.Suggest, 0)
    if sysParamValue, ok := config.SystemParamValue[currentParamKey]; ok {
        if isSkipCustomFlag && currentParamKey == config.CustomFlag {
            paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(config.FalseStr)})
            return paramSlice, true
        }
        for _, value := range sysParamValue {
            paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(value)})
        }
        return paramSlice, true
    }
    for sysParamKey, sysParamValueList := range config.SystemParamValue {
        sysParamKeyWithCli, ok := config.ReservedParamLib[sysParamKey]
        if !ok || sysParamKeyWithCli != currentParamKey {
            continue
        }
        if isSkipCustomFlag && currentParamKey == config.CustomFlagWithCli {
            paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(config.FalseStr)})
            return paramSlice, true
        }
        for _, value := range sysParamValueList {
            paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(value)})
        }
        return paramSlice, true
    }
    if currentParamKey != config.ProfileFieldWithCli {
        return paramSlice, false
    }
    configuration, err := config.GetConfiguration()
    if err != nil || len(configuration.Profiles) == 0 {
        return paramSlice, true
    }

    if projectIdIsPrompted(userParams) {
        return []prompt.Suggest{{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(configuration.CurrentProfile)}}, true
    }

    for _, pf := range configuration.Profiles {
        paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(pf.ProfileName)})
    }
    return paramSlice, true
}

// 获取服务接口或参数
func (complete *Complete) getServiceParameter(autoCompleteCommand *Command) []prompt.Suggest {
    argsLen := len(complete.Args)
    serviceName := strings.ToLower(complete.Args[0])
    serviceParamSlice := make([]prompt.Suggest, 0)
    if argsLen == 1 {
        operationList, _, err := getServiceOperations(serviceName, autoCompleteCommand.isAutoComplete)
        if err != nil {
            return serviceParamSlice
        }
        serviceParamSlice = getParamSuggests(operationList)
    } else if argsLen == 2 {
        serviceParamSlice = complete.getServiceParam(autoCompleteCommand)
    }
    sortPromptSuggest(serviceParamSlice)
    return serviceParamSlice
}

// 拼接api接口名和版本号
func combApiAndVersion(apiName string, version string) string {
    return apiName + util.RefSeparator + version
}

// 获取服务参数列表
func (complete *Complete) getServiceParam(autoCompleteCommand *Command) []prompt.Suggest {
    var paramSlice []prompt.Suggest
    standardService, category, err := isServiceValid(autoCompleteCommand)
    if err != nil {
        return paramSlice
    }
    autoCompleteCommand.service = standardService
    autoCompleteCommand.serviceCategory = category
    operationList, err := isOperationValid(autoCompleteCommand)
    if err != nil {
        return paramSlice
    }
    autoCompleteCommand.isMultiple = operationList.IsMultiple
    regionList, _, err := GetApiRegionList(autoCompleteCommand)
    if err != nil || regionList == nil {
        return paramSlice
    }

    if isParam(complete.CurrentArgs) {
        paramKey, paramValue := getParamDetail(complete.CurrentArgs)
        if len(paramValue) > 0 {
            complete.userParams[paramKey] = &meta.UserParamValue{Value: paramValue, IsCustom: config.IsCustom(paramValue)}
        }
    }
    region, regionIndex, _ := getRegionForYaml(autoCompleteCommand, complete.userParams)
    if !util.IsElemInSlice(region.Value, regionList.RegionList) {
        return complete.completeRegionValue(regionIndex, region.Value, regionList)
    }
    // 根据region信息添加接口版本信息
    addApiVersionInfo(autoCompleteCommand, region.Value)
    autoCompleteCommand.definition, err = getProductTemplate(autoCompleteCommand, region)
    if err != nil {
        return paramSlice
    }
    compContext := initializeNewCLIContext()
    compContext.command = autoCompleteCommand
    compContext.inputParams = complete.userParams
    // 输入等号时提示参数值
    if strings.Contains(complete.CurrentArgs, util.EqualSign) {
        return complete.completeParamValues(compContext, region)
    }
    if autoCompleteCommand.isHelp {
        return paramSlice
    }
    // 校验参数合法性；非必要参数不展示；纯数组类型参数直接提示数字
    return complete.getApiParamPrompts(compContext, paramSlice)
}

// 当前region不正确时，提示正确的region值
func (complete *Complete) completeRegionValue(regionIndex int, region string, regionList *meta.ApiRegionList) []prompt.Suggest {
    var paramSlice []prompt.Suggest
    // 当错误的region值来自于cli-region时,且complete.CurrentArgs不是“--cli-region=”,说明region存在于complete.Parameter中，无法挽回，故不再提示任何内容；
    // 若complete.CurrentArgs为“--cli-region=”,会因为参数重复而终止提示；
    if regionIndex == config.CliRegionInCommandMark && paramRegionWithCli+util.EqualSign+region != complete.CurrentArgs {
        return paramSlice
    }

    regionKey := paramRegionEqual
    // 1. 命令行中已输入“--cli-region=正确的region值的一半”,提示“--cli-region=正确的region值”
    // 2. 已存在“--region=错误的region值”,提示“--cli-region=正确的region值” (此处用于保证：命令中已输入“--region=错误的region值”的情况下，继续输入“--r”的时候，不会再次提示“--region”参数)
    // 3. 正在输入“--cli-regi...”时,提示“--cli-region=正确的region值”
    if (regionIndex == config.CliRegionInCommandMark || (regionIndex == config.RegionInCommandMark && len(complete.Parameter) >= 1)) || strings.HasPrefix(paramRegionWithCli+util.EqualSign, complete.CurrentArgs) {
        regionKey = paramRegionWithCli + util.EqualSign
    }
    for _, value := range regionList.RegionList {
        paramSlice = append(paramSlice, prompt.Suggest{Text: regionKey + strconv.Quote(value)})
    }
    return paramSlice
}

// 自动补全当前参数的value值
func (complete *Complete) completeParamValues(compContext *Context, regionValue *meta.UserParamValue) []prompt.Suggest {
    var paramSlice []prompt.Suggest
    if compContext.command == nil || !isParam(complete.CurrentArgs) {
        return paramSlice
    }
    idx := strings.Index(complete.CurrentArgs, util.EqualSign)
    if idx <= 2 {
        return paramSlice
    }
    currentParamKey := complete.CurrentArgs[2:idx]
    if currentParamKey == config.Region || currentParamKey == config.RegionWithCli {
        if projectIdIsPrompted(compContext.inputParams) {
            return []prompt.Suggest{{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(regionValue.Value)}}
        }
        regionList, _, err := GetApiRegionList(compContext.command)
        if err == nil {
            for _, value := range regionList.RegionList {
                paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(value)})
            }
        }
        return paramSlice
    }
    if compContext.command.isHelp {
        return paramSlice
    }

    if paramSlice, matched := buildSysParamValueSuggest(currentParamKey, false, compContext.inputParams); matched {
        return paramSlice
    }
    if compContext.command.definition == nil || compContext.command.definition.Params == nil {
        return paramSlice
    }
    for _, param := range compContext.command.definition.Params {
        if paramMach, _ := checkIsParamObject(param.ParamName, currentParamKey); paramMach {
            if completeProjectID(compContext.command.serviceCategory, param) {
                return completeProjectIDValue(compContext, regionValue)
            }
            return getParamValueFromYaml(param, complete.CurrentArgs[:idx+1])
        }
    }
    return paramSlice
}

// 根据当前命令中的内容判断project_id的值是否来自于交互式提示
func projectIdIsPrompted(params meta.UserParams) bool {
    if len(promptProjectIDs) == 0 {
        return false
    }
    projectValue, ok := params[userProjectId]
    if !ok {
        // 若当前命令行中无project_id参数，清空已获取的project列表
        promptProjectIDs = []string{}
        return false
    }
    for _, projectId := range promptProjectIDs {
        if unquoteValue(projectValue.Value) == projectId {
            return true
        }
    }
    return false
}

// 仅交互式模式下支持补全projectID值
func completeProjectID(serviceCategory string, innerParam meta.InnerParam) bool {
    return util.InteractiveMode && innerParam.Position == string(path) && innerParam.ParamName == userProjectId && !isSpecialCategory(serviceCategory)
}

// 自动补全projectID值
func completeProjectIDValue(compContext *Context, regionValue *meta.UserParamValue) []prompt.Suggest {
    var paramSlice []prompt.Suggest
    promptProjectIDs = []string{}
    currentProfile := config.Profile{Region: regionValue.Value}
    if err := buildPromptProjectIdProfile(compContext, &currentProfile, regionValue); err != nil {
        return paramSlice
    }
    projectIds := getProjectIdsFromRemote(compContext, &currentProfile, regionValue)
    for projectId, projectName := range projectIds {
        paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + userProjectId + util.EqualSign + strconv.Quote(projectId), Description: "ProjectName: " + projectName})
        promptProjectIDs = append(promptProjectIDs, projectId)
    }
    return paramSlice
}

func buildPromptProjectIdProfile(compContext *Context, currentProfile *config.Profile, regionValue *meta.UserParamValue) error {
    var err error
    getProjectIdContext := initializeNewCLIContext()
    getProjectIdContext.command.hasProjectIdParam = true
    err = buildCtxParam(compContext, getProjectIdContext)
    if err != nil {
        return err
    }
    if useAnonymousProfile(AkSkAuthentication, getProjectIdContext.authParams) {
        return buildTempAKSKProfile(getProjectIdContext, currentProfile)
    } else if useAnonymousProfile(userAuthentication, getProjectIdContext.authParams) {
        if err = buildTempTokenProfile(getProjectIdContext, currentProfile); err != nil {
            return err
        }
        return getIamToken(getProjectIdContext.authParams, getProjectIdContext.command.hasProjectIdParam, currentProfile, regionValue)
    } else if useAnonymousProfile(TokenAuthentication, getProjectIdContext.authParams) {
        if err = buildTempInputTokenProfile(getProjectIdContext, currentProfile); err != nil {
            return err
        }
        _ = exchangeCurrentToken(getProjectIdContext.command.hasProjectIdParam, currentProfile, regionValue)
        return currentProfile.IsValid()
    }
    tempRegion := currentProfile.Region
    *currentProfile, err = getCurrentProfile(getProjectIdContext.options)
    if err != nil {
        agencyProfile, agencyErr := getEcsAgencyTempAKSK()
        if agencyErr != nil {
            return err
        }
        *currentProfile = agencyProfile
    }
    currentProfile.Region = tempRegion
    modeKey, modeValue := config.GetReservedParamValue(getProjectIdContext.options, config.Mode)
    if err = currentProfile.SetAuthMode(modeKey, modeValue.Value); err != nil {
        return err
    }
    _ = exchangeCurrentToken(getProjectIdContext.command.hasProjectIdParam, currentProfile, regionValue)
    return currentProfile.IsValid()
}

// 将入参的profile，mode放到获取project的context的option参数中；将认证参数放到authParams参数中，方便后续分情况处理
func buildCtxParam(compContext *Context, getProjectIdCtx *Context) error {
    options := []string{config.ProfileField, config.Mode}
    for _, option := range options {
        paramKey, paramValue := config.GetReservedParamValue(compContext.inputParams, option)
        if paramKey == util.NullString {
            continue
        }
        paramValue.Value = unquoteValue(paramValue.Value)
        err := parseCustomParamValue(paramValue, compContext.command, compContext.inputParams, paramKey)
        if err != nil {
            return err
        }
        if len(paramValue.Value) > 0 {
            getProjectIdCtx.options[paramKey] = paramValue
        }
    }
    for _, authParam := range authReservedCommand {
        paramKey, paramValue := config.GetReservedParamValue(compContext.inputParams, authParam)
        if paramKey == util.NullString {
            continue
        }
        paramValue.Value = unquoteValue(paramValue.Value)
        err := parseCustomParamValue(paramValue, compContext.command, compContext.inputParams, paramKey)
        if err != nil {
            return err
        }
        if len(paramValue.Value) > 0 {
            getProjectIdCtx.authParams[paramKey] = paramValue
        }
    }
    return nil
}

// 参数值去引号
func unquoteValue(value string) string {
    unquoteParamValue, err := strconv.Unquote(value)
    if err == nil {
        value = unquoteParamValue
    }
    return value
}

// 自动补全时提示参数的value值选项，包括：bool类型，枚举类型，默认值
func getParamValueFromYaml(param meta.InnerParam, paramKey string) []prompt.Suggest {
    if param.ParamType == string(booleanType) {
        return []prompt.Suggest{{Text: paramKey + config.FalseStr}, {Text: paramKey + config.TrueStr}}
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

func isNeedChangeDescription(param *meta.InnerParam, category string) bool {
    if param.ParamName == config.SystemProjectId {
        return true
    }
    return param.ParamName == userProjectId && param.Position == string(path) && !isSpecialCategory(category)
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
    current := args[allArgsLen-1]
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
            if index == 1 && line[index-1] == '\\' {
                continue
            } else if index > 1 && line[index-1] == '\\' && line[index-2] != '\\' {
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
    configOperationSuggests := []prompt.Suggest{
        {Text: config.InitOperation, Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP)},
        {Text: config.SetOperation, Description: util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIP)},
        {Text: config.ListOperation, Description: util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIP)},
        {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP)},
        {Text: config.DeleteOperation, Description: util.GetMessage(util.MSG_CONFIG_DELETE_USAGE_TIP)},
        {Text: config.TestOperation, Description: util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIP)},
        {Text: config.ClearOperation, Description: util.GetMessage(util.MSG_CONFIG_CLEAR_USAGE_TIP)},
    }
    if util.InteractiveMode {
        return configOperationSuggests[1:]
    }
    return configOperationSuggests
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
        {Text: templateOperate, Description: util.GetMessage(util.MSG_TEMPLATE_HELP_TIP)},
    }
}

func buildTemplateOperateSuggests() []prompt.Suggest {
    return []prompt.Suggest{
        {Text: config.ListOperation, Description: util.GetMessage(util.MSG_TEMPLATE_LIST_USAGE_TIP)},
        {Text: config.DownloadOperation, Description: util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_USAGE_TIP)},
    }
}
