// Package cli
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"sort"
	"strconv"
	"strings"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

func checkParamFormat(param string) bool {
	if model.IsNoValueParam(param) {
		return true
	}

	if model.IsParam(param) {
		idx := strings.Index(param, util.EqualSign)
		// 参数类型为--key=value,故"="的索引大于2小于len(param)-1,代表key,value不为空
		return idx > 2 && idx <= len(param)-1
	}
	return false
}

func getRequiredParams(command *model.Command) []common.InnerParam {
	requiredParams := make([]common.InnerParam, 0)
	if len(command.Params) == 0 {
		return requiredParams
	}
	var name string
	for _, innerParam := range command.Params {
		if innerParam.Position == string(model.Path) {
			name = innerParam.GetParamName()
			if name == model.ApiParamProjectId && !isSpecialCategory(command.ServiceCategory) {
				command.HasProjectIdParam = true
			} else if name == apiParamDomainId && config.IsGlobalService {
				command.HasDomainIdParam = true
			}
		}

		if innerParam.Required && innerParam.SpecType != model.TagOneOf && innerParam.SpecType != model.TagAnyOf {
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
		util.IsElemInSliceIgnoreCase(name, []string{config.XAuthTokenOldParam, model.HeaderAuthorization, model.HeaderDate, util.HeaderContentType})
}

// 判断是否缺少此必填参数
func requiredParamMissed(param common.InnerParam, serviceCategory string) bool {
	return param.Required && !isInParamWhitelist(param, serviceCategory)
}

func isJsonInput(ctx *model.Context) error {
	jsonInputKey, jsonInputValue := config.GetReservedParamValueAndWarning(ctx.InputParams, config.JsonInputOldParam)
	if jsonInputKey == util.NullString {
		return nil
	}
	if jsonInputKey == config.CliJsonInput {
		return parseJsonInputParamValue(ctx, jsonInputValue, jsonInputKey)
	}
	_, customizeBodyApi := model.IsSpecialServiceApi(ctx.Command.Service, ctx.Command.Operation)
	if !customizeBodyApi {
		jsonInputValue.ParamPosition = common.SysAndApiPosParam
		// 非特殊接口则不询问用户参数位置归属,直接返回jsonInput的值
		return parseJsonInputParamValue(ctx, jsonInputValue, jsonInputKey)
	}
	if err := model.IsInCustomizeBody(jsonInputValue, jsonInputKey, customizeBodyApi); err != nil {
		return err
	}
	if jsonInputValue.ParamPosition == common.SystemPosParam || jsonInputValue.ParamPosition == common.SysAndApiPosParam {
		// 特殊接口,经用户确认将jsonInput作为系统参数,则返回当前jsonInput数据,同时标识当前jsonInput参数是系统参数,避免transformParam()时再次询问用户
		return parseJsonInputParamValue(ctx, jsonInputValue, jsonInputKey)
	}
	return nil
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
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{JsonKey: jsonInputKey, JsonFile: jsonInputValue.Value}
	return nil
}

func checkRequiredParam(ctx *model.Context) error {
	if ctx.Command != nil && ctx.Command.JsonInputInfo != nil && ctx.Command.JsonInputInfo.JsonFile != util.NullString {
		return nil
	}
	requiredParams := getRequiredParams(ctx.Command)
	if len(requiredParams) == 0 {
		return nil
	}
	missedRequiredParam := make([]string, 0)
	for _, requireParam := range requiredParams {
		if isInParamWhitelist(requireParam, ctx.Command.ServiceCategory) {
			continue
		}
		if !isNotInputted(requireParam.LastMatched) {
			continue
		}
		// body 中的对象/数组容器本身不需要单独传值：只要它的任一 body 子字段已输入，即视为满足必填
		if isBodyContainerParam(ctx, requireParam) && hasInputtedBodyChildParam(ctx, requireParam.GetParamName()) {
			continue
		}
		missedRequiredParam = append(missedRequiredParam, requireParam.GetParamName())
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

// normalizeParamIndex 将数组占位符 [N] 与实际数字下标统一归一为固定占位符，便于父子参数名比较
func normalizeParamIndex(name string) string {
	segments := strings.Split(name, util.Separator)
	for idx, segment := range segments {
		if segment == util.ParamArray || isArrayIndexSegment(segment) {
			segments[idx] = util.ParamArray
		}
	}
	return strings.Join(segments, util.Separator)
}

// isArrayIndexSegment 判断参数名中的某一段是否为数组实际下标（纯数字）
func isArrayIndexSegment(segment string) bool {
	if segment == "" {
		return false
	}
	for _, char := range segment {
		if char < '0' || char > '9' {
			return false
		}
	}
	return true
}

// isBodyContainerParam 判断参数是否为 body 中的容器节点（存在其他 body 参数以其为前缀）
func isBodyContainerParam(ctx *model.Context, param common.InnerParam) bool {
	if ctx.Command == nil || model.ParamPosition(param.Position) != model.Body {
		return false
	}
	prefix := normalizeParamIndex(param.GetParamName()) + util.Separator
	for _, other := range ctx.Command.Params {
		if model.ParamPosition(other.Position) != model.Body {
			continue
		}
		if strings.HasPrefix(normalizeParamIndex(other.GetParamName()), prefix) {
			return true
		}
	}
	return false
}

// hasInputtedBodyChildParam 判断 body 容器父节点 name 是否有任一 body 子字段已输入。
// 这里遍历 ctx.BodyParams（本次已输入的参数），而不是 ctx.Command.Params（接口定义全集）：
// 前者只包含实际输入的值，用于判断容器必填是否已由其子字段满足；
// 后者包含全部 body 参数定义，直接遍历会把未输入的子字段也误判为已输入。
func hasInputtedBodyChildParam(ctx *model.Context, name string) bool {
	prefix := normalizeParamIndex(name) + util.Separator
	for key := range ctx.BodyParams {
		if strings.HasPrefix(normalizeParamIndex(key), prefix) {
			return true
		}
	}
	return false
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
		return util.UseTagError(util.GetMessageWithThreeParam(util.MSG_RESERVED_PARAM_DUPLICATE_ERROR, paramKeyCur, config.ReservedParamLib[paramKeyCur], util.CliFullName))
	}
	return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, paramKeyCur))
}

// 校验补全时的参数格式和是否重复
func checkCompParamFormatAndDup(complete *Complete) bool {
	allParams := complete.Parameter
	if model.IsParam(complete.CurrentArgs) && strings.Contains(complete.CurrentArgs, util.EqualSign) {
		allParams = append(allParams, complete.CurrentArgs)
	}
	// 校验参数是否重复
	if CheckDuplicateParam(allParams) != nil {
		return false
	}
	result := true
	for _, v := range allParams {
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
	// 移除--debug,-y,--dryrun,--help等选项,因入参中此参数可忽略大小写,故使用strings.EqualFold()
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
