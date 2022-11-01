// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
	"encoding/json"
	"errors"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"sort"
	"strconv"
	"strings"
)

func checkParamFormat(param string) bool {
	if model.IsNoValueParam(param) {
		return true
	}

	if model.IsParam(param) {
		idx := strings.Index(param, util.EqualSign)
		return idx > 2 && idx <= len(param)-1
	}

	return false
}

func checkAndSetOutputParams(command *model.Command, optionParams meta.InputParams) error {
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
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, command.Output.TableNumKey, util.BracketSliceToString(config.BoolValueList)))
		}
		command.Output.OutputFormat = util.TableFormat
		cols, rows := config.GetColAndRowValues(outputValues)
		command.Output.FilterExpression = rows
		command.Output.Fields = cols
	}
	return nil
}

func getRequiredParams(command *model.Command) []meta.InnerParam {
	var requiredParams []meta.InnerParam
	if command.Definition == nil || len(command.Definition.Params) == 0 {
		return requiredParams
	}
	for _, innerParam := range command.Definition.Params {
		if innerParam.Position == string(model.Path) {
			if innerParam.ParamName == model.UserProjectId && !isSpecialCategory(command.ServiceCategory) {
				command.HasProjectIdParam = true
			} else if innerParam.ParamName == pathDomainId && config.IsGlobalService {
				command.HasDomainIdParam = true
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
	whiteList := []string{config.XAuthToken, model.Authorization, model.Date, util.HeaderContentType}
	if param.Position == string(model.Path) {
		return (param.ParamName == model.UserProjectId && !isSpecialCategory(serviceCategory)) ||
			(param.ParamName == pathDomainId && config.IsGlobalService)
	}
	return util.IsElemInSliceIgnoreCase(param.ParamName, whiteList) && param.Position == string(model.Header)
}

func isJsonInput(ctx *model.Context) (bool, error) {
	jsonInputKey, jsonInputValue := config.GetReservedParamValueAndWarning(ctx.InputParams, config.JsonInput)
	if jsonInputKey == util.NullString {
		return false, nil
	}
	if jsonInputKey == config.JsonInputWithCli {
		return true, parseJsonInputParamValue(ctx, jsonInputValue, jsonInputKey)
	}
	_, customizeBodyApi := model.IsSpecialServiceApi(ctx.Command.Service, ctx.Command.Operation)
	if !customizeBodyApi {
		jsonInputValue.ParamType = meta.SysAndApiTypeParam
		// 非特殊接口则不询问用户参数位置归属,直接返回jsonInput的值
		return true, parseJsonInputParamValue(ctx, jsonInputValue, jsonInputKey)
	}
	if err := model.IsInCustomizeBody(jsonInputValue, jsonInputKey, customizeBodyApi); err != nil {
		return true, err
	}
	if jsonInputValue.ParamType == meta.SystemTypeParam || jsonInputValue.ParamType == meta.SysAndApiTypeParam {
		// 特殊接口,经用户确认将jsonInput作为系统参数,则返回当前jsonInput数据,同时标识当前jsonInput参数是系统参数,避免transformParam()时再次询问用户
		return true, parseJsonInputParamValue(ctx, jsonInputValue, jsonInputKey)
	}
	return false, nil
}

// 当用户已确认jsonInput的参数是系统参数时，解析jsonInput的参数值
func parseJsonInputParamValue(ctx *model.Context, jsonInputValue *meta.InputParamValue, jsonInputKey string) error {
	util.Warnln(util.GetMessageWithOneParam(util.MSG_JSONINPUT_PARAMETERS_PRECEDING_TIPS, jsonInputKey))
	if jsonInputValue.Value == util.NullString {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, jsonInputKey))
	}
	if err := ctx.ParseCustomParamValue(jsonInputValue, jsonInputKey); err != nil {
		return err
	}
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{JsonKey: jsonInputKey, JsonValue: jsonInputValue.Value}
	return nil
}

func checkRequiredParam(ctx *model.Context) error {
	jsonInput, err := isJsonInput(ctx)
	if err != nil {
		return err
	}
	requiredParams := getRequiredParams(ctx.Command)
	if len(requiredParams) == 0 || jsonInput {
		return nil
	}
	var isMissRequire bool
	var missedRequiredParam []string
	for _, requireParam := range requiredParams {
		isMissRequire = true
		if isInParamWhitelist(requireParam, ctx.Command.ServiceCategory) {
			continue
		}
		for paramKey := range ctx.InputParams {
			if !model.IsNotMatch(model.GetMatchType(requireParam, paramKey)) {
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

// 对于“部分匹配”的参数根据实际参数值，返回 simplifyValue 类型的值，以便后续参数构造
func buildBlankValue(paramValue *meta.InputParamValue) simplifyValue {
	if paramValue.Value == util.NullString {
		return simplifyValue{valueType: blankString, transformedValue: valueForBlank(paramValue, blankString)}
	}
	if paramValue.Value == "{}" {
		return simplifyValue{valueType: blankMap, transformedValue: valueForBlank(paramValue, blankMap)}
	}
	if paramValue.Value == "[]" {
		return simplifyValue{valueType: blackArr, transformedValue: valueForBlank(paramValue, blackArr)}
	}
	value := valueForDryRun(paramValue)
	var result interface{}
	// 如果不是json字符串，转换失败，直接作为字符串赋给对应paramKey
	err := json.Unmarshal([]byte(value), &result)
	if err != nil {
		return simplifyValue{valueType: customString, transformedValue: value}
	}
	return simplifyValue{valueType: customInterface, transformedValue: result}
}

// 校验map类型的“部分匹配”的参数参数值是否符合逻辑
func checkAndSetMapBlankValue(parentMap map[string]interface{}, currentKey string, value simplifyValue, index int, paramKey string) error {
	if _, ok := parentMap[currentKey].(map[string]interface{}); ok {
		if value.valueType != blankMap {
			return errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, string(model.MapParamType), paramKey))
		}
		parentMap[currentKey] = value
		return nil
	}
	if _, ok := parentMap[currentKey].([]interface{}); ok {
		if value.valueType != blackArr {
			return errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, string(model.ArrayType), paramKey))
		}
		realIndex := index - 1
		if realIndex == -1 {
			parentMap[currentKey] = value
		} else {
			(parentMap[currentKey].([]interface{}))[realIndex] = value
		}
	}
	return nil
}

// 校验array类型的“部分匹配”的参数参数值是否符合逻辑
func checkAndSetArrBlankValue(parentArr *[]interface{}, value simplifyValue, index int, paramKey string) error {
	if _, ok := (*parentArr)[index-1].(map[string]interface{}); ok {
		if value.valueType != blankMap {
			return errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, string(model.MapParamType), paramKey))
		}
		(*parentArr)[index-1] = value
	}
	if _, ok := (*parentArr)[index-1].([]interface{}); ok {
		if value.valueType != blackArr {
			return errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, string(model.ArrayType), paramKey))
		}
		(*parentArr)[index-1] = value
	}
	return nil
}

// 将参数名中的字符串类型的数字转成数字，作为索引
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

func getContentTypeParam(headers meta.InputParams) bool {
	for header := range headers {
		if strings.EqualFold(util.HeaderContentType, header) {
			return true
		}
	}
	return false
}

// 校验参数是否重复
func hasDuplicateParam(inputParams []string) error {
	if len(inputParams) <= 1 {
		return nil
	}
	tempParams := make([]string, len(inputParams))
	copy(tempParams, inputParams)
	sort.Strings(tempParams)
	for index := 0; index < len(tempParams)-1; index++ {
		paramKeyCur, paramValueCur := model.GetParamDetail(tempParams[index])
		if strings.Contains(paramValueCur, " -") {
			return util.UseTagError(util.GetMessage(util.MSG_SPEIC_QUOTE_ERROR))
		}
		if !model.IsParam(tempParams[index]) || !model.IsParam(tempParams[index+1]) {
			continue
		}
		if strings.EqualFold(tempParams[index], tempParams[index+1]) && model.IsNoValueParam(tempParams[index]) {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, tempParams[index]))
		}
		paramKeyPost, _ := model.GetParamDetail(tempParams[index+1])
		if paramKeyCur == paramKeyPost {
			return handleDuplicateParamError(paramKeyCur)
		}
	}
	_, paramValue := model.GetParamDetail(tempParams[len(tempParams)-1])
	if strings.Contains(paramValue, " -") {
		return util.UseTagError(util.GetMessage(util.MSG_SPEIC_QUOTE_ERROR))
	}
	return nil
}

func handleDuplicateParamError(paramKeyCur string) error {
	cliReservedParam, nonCliReservedParam := model.CheckIsReservedParam(paramKeyCur)
	if cliReservedParam {
		if util.IsECloudEnvironment() {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_RESERVED_PARAM_WITH_CLI_DUPLICATE_ERROR_FOR_ECLOUD, paramKeyCur))
		}
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_RESERVED_PARAM_WITH_CLI_DUPLICATE_ERROR, paramKeyCur, util.GetSupportUrl(util.JsonInputSupport)))
	}
	if nonCliReservedParam {
		return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_RESERVED_PARAM_DUPLICATE_ERROR, paramKeyCur, config.ReservedParamLib[paramKeyCur], util.CliName))
	}
	return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, paramKeyCur))
}

// 校验补全时的参数格式和是否重复
func checkCompParamFormatAndDup(inputParams []string, currentParam string) bool {
	tempInputParams := inputParams
	if model.IsParam(currentParam) && strings.Contains(currentParam, util.EqualSign) {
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

func preProcessCommand(commandStr []string) error {
	shuffleInputParams(commandStr)
	return hasDuplicateParam(commandStr)
}

// 把非参数字段移动到参数前
func shuffleInputParams(commandStr []string) {
	optionIdx := 0
	for index := 0; index < len(commandStr); index++ {
		if !model.IsParam(commandStr[index]) && !model.IsNoValueParam(commandStr[index]) {
			continue
		}
		optionIdx = index
		for ii := optionIdx + 1; ii < len(commandStr); ii++ {
			if !model.IsParam(commandStr[ii]) && !model.IsNoValueParam(commandStr[ii]) {
				commandStr[ii], commandStr[optionIdx] = commandStr[optionIdx], commandStr[ii]
				break
			}
		}
	}
}

func removeSystemParam(inputParams meta.InputParams, targetParams ...string) {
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
		if strings.EqualFold(commandStr[i], model.Yes) {
			util.IsMutual = true
			break
		}
	}
}
