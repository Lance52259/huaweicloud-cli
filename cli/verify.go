// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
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

func getRequiredParams(command *model.Command) []common.InnerParam {
	var requiredParams []common.InnerParam
	if len(command.Params) == 0 {
		return requiredParams
	}
	for _, innerParam := range command.Params {
		if innerParam.Position == string(model.Path) {
			if innerParam.GetParamName() == model.ApiParamProjectId && !isSpecialCategory(command.ServiceCategory) {
				command.HasProjectIdParam = true
			} else if innerParam.GetParamName() == apiParamDomainId && config.IsGlobalService {
				command.HasDomainIdParam = true
			}
		}

		if innerParam.Required && innerParam.SpecType != resource.TagOneOf && innerParam.SpecType != resource.TagAnyOf {
			requiredParams = append(requiredParams, innerParam)
		}
	}
	return requiredParams
}

// 判断服务的类别是否为软件开发服务类
func isSpecialCategory(category string) bool {
	return category == "软件开发生产线" || category == "CodeArts"
}

// 判断当前参数是否是白名单参数
func isInParamWhitelist(param common.InnerParam, serviceCategory string) bool {
	name := param.GetParamName()
	if param.Position == string(model.Path) {
		return (name == model.ApiParamProjectId && !isSpecialCategory(serviceCategory)) ||
			(name == apiParamDomainId && config.IsGlobalService)
	}
	return param.Position == string(model.Header) &&
		util.IsElemInSliceIgnoreCase(name, []string{config.XAuthToken, model.HeaderAuthorization, model.HeaderDate, util.HeaderContentType})
}

// 判断是否缺少此必填参数
func requiredParamMissed(param common.InnerParam, serviceCategory string) bool {
	return param.Required && !isInParamWhitelist(param, serviceCategory)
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
		jsonInputValue.ParamPosition = common.SysAndApiPosParam
		// 非特殊接口则不询问用户参数位置归属,直接返回jsonInput的值
		return true, parseJsonInputParamValue(ctx, jsonInputValue, jsonInputKey)
	}
	if err := model.IsInCustomizeBody(jsonInputValue, jsonInputKey, customizeBodyApi); err != nil {
		return true, err
	}
	if jsonInputValue.ParamPosition == common.SystemPosParam || jsonInputValue.ParamPosition == common.SysAndApiPosParam {
		// 特殊接口,经用户确认将jsonInput作为系统参数,则返回当前jsonInput数据,同时标识当前jsonInput参数是系统参数,避免transformParam()时再次询问用户
		return true, parseJsonInputParamValue(ctx, jsonInputValue, jsonInputKey)
	}
	return false, nil
}

// 当用户已确认jsonInput的参数是系统参数时，解析jsonInput的参数值
func parseJsonInputParamValue(ctx *model.Context, jsonInputValue *common.InputParam, jsonInputKey string) error {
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
	var containsRequire bool
	var missedRequiredParam []string
	var requiredName string
	for _, requireParam := range requiredParams {
		containsRequire = false
		requiredName = requireParam.GetParamName()
		if isInParamWhitelist(requireParam, ctx.Command.ServiceCategory) {
			continue
		}
		for _, paramValue := range ctx.InputParams {
			if paramValue.MatchedApiParam.GetParamName() == requiredName {
				containsRequire = true
				break
			}
		}
		if !containsRequire {
			missedRequiredParam = append(missedRequiredParam, requiredName)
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

// 将参数名中的字符串类型的数字转成数字,作为索引
func getAndCheckArrayIdx(paraName, index string) (int, error) {
	arrayIdx, err := strconv.Atoi(index)
	if err != nil || arrayIdx < 0 {
		return arrayIdx, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_INDEX_INVALID_ERROR, paraName))
	}

	if arrayIdx == 0 {
		return arrayIdx, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_INDEX_0_ERROR, paraName))
	}
	// 入参索引位从1开始,故此处获取实际索引位时减1
	return arrayIdx - 1, nil
}

func getContentTypeParam(headers common.InputParams) bool {
	for header := range headers {
		if strings.EqualFold(util.HeaderContentType, header) {
			return true
		}
	}
	return false
}

// ShuffleInputParams 把非参数字段移动到参数前
func ShuffleInputParams(params []string) {
	optionIdx := 0
	for index := 0; index < len(params); index++ {
		if !model.IsParam(params[index]) && !model.IsNoValueParam(params[index]) {
			continue
		}
		optionIdx = index
		for ii := optionIdx + 1; ii < len(params); ii++ {
			if !model.IsParam(params[ii]) && !model.IsNoValueParam(params[ii]) {
				params[ii], params[optionIdx] = params[optionIdx], params[ii]
				break
			}
		}
	}
}

// CheckDuplicateParam 校验参数是否重复
func CheckDuplicateParam(params []string) error {
	if len(params) <= 1 {
		return nil
	}
	tempParams := make([]string, len(params))
	copy(tempParams, params)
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
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_RESERVED_PARAM_WITH_CLI_DUPLICATE_ERROR, paramKeyCur, util.GetSupportUrl(util.JsonInputSupport)))
	}
	if nonCliReservedParam {
		return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_RESERVED_PARAM_DUPLICATE_ERROR, paramKeyCur, config.ReservedParamLib[paramKeyCur], util.CliName))
	}
	return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, paramKeyCur))
}

// 校验补全时的参数格式和是否重复
func checkCompParamFormatAndDup(params []string, currentParam string) bool {
	if model.IsParam(currentParam) && strings.Contains(currentParam, util.EqualSign) {
		params = append(params, currentParam)
	}
	// 校验参数是否重复
	if CheckDuplicateParam(params) != nil {
		return false
	}
	result := true
	for _, v := range params {
		// 判断是否包含--help参数
		if strings.EqualFold(v, util.ParamPrefix+util.Help) {
			return true
		}
		if !checkParamFormat(v) {
			result = false
		}
	}
	return result
}

func removeSystemParam(params common.InputParams, targetParams ...string) {
	// 移除--debug,-y,--dryrun,--help等选项.因入参中此参数可忽略大小写,故使用strings.EqualFold()
	targetKeyInMap := make([]string, 0)
	for paramKey, paramValue := range params {
		for _, v := range targetParams {
			if strings.EqualFold(paramKey, v) && paramValue.Value == util.NullString {
				targetKeyInMap = append(targetKeyInMap, paramKey)
				break
			}
		}
	}
	for _, paramKey := range targetKeyInMap {
		delete(params, paramKey)
	}
}
