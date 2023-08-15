// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package model

import (
	"encoding/json"
	"errors"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func (ctx *Context) TransformInputParams() error {
	for paramKey, paramValue := range ctx.InputParams {
		if isSysWhiteParam(paramValue, paramKey) || (strings.EqualFold(paramKey, util.ParamDryRun) && paramValue.Value == util.NullString) {
			continue
		}
		cliReservedParam, nonCliReservedParam := CheckIsReservedParam(paramKey)
		if cliReservedParam {
			if err := ctx.parseAndAddSysParamToCtx(paramKey, paramValue, false); err != nil {
				return err
			}
		} else {
			if nonCliReservedParam {
				checkHasCliReservedParam(ctx.InputParams, paramKey, paramValue)
			}
			// 只存在旧系统参数时，旧系统参数为region时默认为接口参数（此时如果接口中确实有region，参数会放入接口中；如接口无region，参数会轮空），其他参数(如用户名...)默认为系统参数
			if err := ctx.transformParam(paramKey, paramValue, nonCliReservedParam); err != nil {
				return err
			}
		}
	}
	if err := ctx.checkSingleAuthParamGroup(); err != nil {
		return util.UseTagError(err)
	}
	return ctx.getInputJsonFile()
}

func isSysWhiteParam(paramValue *meta.InputParam, paramKey string) bool {
	return util.IsElemInSliceIgnoreCase(paramKey, SysParamWhiteList) && paramValue.Value == util.NullString
}

// 判断当前命令中是否同时存在新系统参数和旧系统参数，存在时，旧系统参数默认为接口参数
func checkHasCliReservedParam(paramMap meta.InputParams, paramKey string, paramValue *meta.InputParam) {
	cliParamKey, ok := config.ReservedParamLib[paramKey]
	if !ok {
		return
	}
	_, ok = paramMap[cliParamKey]
	if !ok {
		return
	}
	if paramValue.ParamPosition != meta.ApiPosParam {
		util.Warnln(util.GetMessageWithFourParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIPS, cliParamKey, paramKey, cliParamKey, util.CliName))
	}
	// 同时存在新系统参数和旧系统参数时，旧系统参数默认为接口参数
	paramValue.ParamPosition = meta.ApiPosParam
}

// 检查当前入参是否是CLI系统参数
func CheckIsReservedParam(targetParam string) (isCliSysParam, isSysParam bool) {
	for _, reservedParam := range buildSysNoCliParams() {
		if targetParam == reservedParam {
			return false, true
		}
		if reservedParamWithCli, ok := config.ReservedParamLib[reservedParam]; ok {
			if targetParam == reservedParamWithCli {
				return true, false
			}
		}
	}
	for _, v := range buildSysCliParams() {
		if targetParam == v {
			return true, false
		}
	}
	return false, false
}

// 构建不同站点支持的非cli-的系统参数
func buildSysNoCliParams() []string {
	sysNoCliParams := []string{config.Region, config.AccessKey, config.SecretKey, config.DomainId, config.ProfileField,
		config.SystemProjectId, config.Mode, config.JsonInput, config.OutputCols, config.OutputRows, config.OutputNum,
		config.ReadTimeout, config.ConnectTimeout, config.RetryCount, config.XAuthToken, config.SecurityToken, config.JsonFilter}
	if !util.IsElemInSlice(util.Station, util.NoSupportAccountStation) {
		sysNoCliParams = append(sysNoCliParams, config.AccountAuthentication...)
	}
	return sysNoCliParams
}

// 构建不同站点支持的cli-的系统参数
func buildSysCliParams() []string {
	sysCliParams := []string{util.OutputWithCli, util.QueryWithCli, config.AgDomainId, config.AgDomainName, config.AgName,
		config.SourceProfile, config.SkipSecureVerify, config.EndpointWithCli, config.Warning}
	return config.AddDeaParamByStation(sysCliParams)
}

// 将cli输入参数转换为内部API可识别参数
func (ctx *Context) transformParam(paramKey string, paramValue *meta.InputParam, isReservedParam bool) error {
	var err error
	// 将参数放到ctx的对应位置
	if ctx.Command == nil || ctx.Command.Definition == nil || len(ctx.Command.Definition.Params) == 0 {
		return ctx.buildCtxWhenIsNotApiParam(paramKey, paramValue, isReservedParam)
	}
	ctx.associateMatchParam(paramValue, paramKey)
	apiParam := paramValue.MatchedApiParam
	if apiParam.ParamName != util.NullString {
		if apiParam.ParamName == config.XAuthToken && ParamPosition(apiParam.Position) == Header {
			return ctx.parseAndAddSysParamToCtx(paramKey, paramValue, apiParam.Format == meta.PasswordFormat)
		}
		if !isReservedParam {
			return ctx.checkAndAddApiParamToCtx(paramKey, paramValue, apiParam)
		}
		// 当前参数与无cli前缀的CLI系统参数重名，且无法确定为接口参数时，需询问用户参数位置归属
		if paramValue.ParamPosition == util.NullString {
			if ctx.Command.IsAutoComplete {
				paramValue.ParamPosition = meta.SystemPosParam
			} else if err = IsInCustomizeBody(paramValue, paramKey, apiParam.ParamName == util.ParamObject); err != nil {
				return err
			}
		}
		if paramValue.ParamPosition == meta.SystemPosParam {
			return ctx.parseAndAddSysParamToCtx(paramKey, paramValue, false)
		} else if paramValue.ParamPosition == meta.ApiPosParam {
			return ctx.checkAndAddApiParamToCtx(paramKey, paramValue, apiParam)
		} else if paramValue.ParamPosition == meta.SysAndApiPosParam {
			return ctx.checkAndAddSysPlusApiParamToCtx(paramKey, paramValue, apiParam)
		}
	}
	return ctx.buildCtxWhenIsNotApiParam(paramKey, paramValue, isReservedParam)
}

// 获取与当前入参关联的API参数：“完全匹配”优先,多个“部分匹配”的情况下,取第一个；匹配成功后将当前入参赋值给API的LastMatched（用于自动补全逻辑）
func (ctx *Context) associateMatchParam(paramValue *meta.InputParam, paramKey string) {
	var partialMatchApiParamIndex []int
	for i := 0; i < len(ctx.Command.Definition.Params); i++ {
		matchType := GetMatchType(ctx.Command.Definition.Params[i], paramKey)
		if !IsMatch(matchType) {
			continue
		}
		if IsTotalMatch(matchType) {
			paramValue.MatchedApiType = meta.TotalMatched
			paramValue.MatchedApiParam = ctx.Command.Definition.Params[i]
			ctx.Command.Definition.Params[i].LastMatched.Total = GetLastParam(ctx.Command.Definition.Params[i].LastMatched.Total, paramKey)
			return
		}
		partialMatchApiParamIndex = append(partialMatchApiParamIndex, i)
	}
	if len(partialMatchApiParamIndex) == 0 {
		return
	}
	paramValue.MatchedApiType = meta.PartialMatched
	paramValue.MatchedApiParam = ctx.Command.Definition.Params[partialMatchApiParamIndex[0]]
	for _, index := range partialMatchApiParamIndex {
		ctx.Command.Definition.Params[index].LastMatched.Partial = GetLastParam(ctx.Command.Definition.Params[index].LastMatched.Partial, paramKey)
	}
}

func GetLastParam(existed, current string) string {
	all := ParamNames{existed, current}
	sort.Sort(all)
	return all[1]
}

// 当参数已确认不属于目标API时，确定参数的归属位置
func (ctx *Context) buildCtxWhenIsNotApiParam(paramKey string, paramValue *meta.InputParam, isReservedParam bool) error {
	if paramValue.ParamPosition == meta.ApiPosParam {
		// 接口参数中不存在当前系统参数的同名参数，且入参中有cli-xx和xx时，忽略当前参数
		return nil
	}
	if isReservedParam || paramKey == UserProjectId {
		return ctx.parseAndAddSysParamToCtx(paramKey, paramValue, false)
	}
	return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
}

// 解析，并向ctx添加：系统参数
func (ctx *Context) parseAndAddSysParamToCtx(paramKey string, paramValue *meta.InputParam, isPasswordFormat bool) error {
	if err := ctx.ParseCustomParamValue(paramValue, paramKey); err != nil {
		return err
	}
	if isPasswordFormat {
		paramValue.IsEncrypt = true
	}
	return ctx.putParamToCtxByPosition(option, paramKey, paramValue)
}

// 解析，校验，并向ctx添加：Api参数
func (ctx *Context) checkAndAddApiParamToCtx(paramKey string, paramValue *meta.InputParam, innerParam meta.InnerParam) error {
	if err := ctx.ParseCustomParamValue(paramValue, paramKey); err != nil {
		return err
	}
	if innerParam.Format == meta.PasswordFormat {
		paramValue.IsEncrypt = true
	}
	return ctx.checkApiParamToCtx(paramKey, paramValue, innerParam)
}

func transArrayQueryParam(paramKey string, paramValue string, innerParam *meta.InnerParam) error {
	if !strings.Contains(innerParam.ParamName, util.ParamArray) || ParamPosition(innerParam.Position) != Query {
		return nil
	}
	paramKeys := strings.Split(paramKey, util.Separator)
	num, err := strconv.Atoi(paramKeys[len(paramKeys)-1])
	if err != nil {
		return errors.New(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
	}

	// 数组元素校验
	if innerParam.ParamType == string(ArrayStringType) {
		err = IsStringValueValid(innerParam, paramKey, paramValue)
	} else if innerParam.ParamType == string(arrayIntegerType) {
		_, err = IsIntegerValueValid(innerParam, paramKey, paramValue)
	} else if innerParam.ParamType == string(arrayBooleanType) {
		err = IsBoolValueValid(innerParam, paramKey, paramValue)
	} else if innerParam.ParamType == string(arrayNumberType) || innerParam.ParamType == string(arrayFloatType) {
		_, err = IsFloatValueValid(innerParam, paramKey, paramValue)
	}
	if err != nil {
		return err
	}

	// 数组元素个数校验
	if innerParam.MaxItems != 0 && float64(num) > (innerParam.MaxItems) {
		return errors.New(util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, paramKey, strconv.FormatFloat(innerParam.MinItems, 'f', -1, 64), strconv.FormatFloat(innerParam.MaxItems, 'f', -1, 64)))
	}

	return nil
}

// 校验，并向ctx添加：Api参数
func (ctx *Context) checkApiParamToCtx(paramKey string, paramValue *meta.InputParam, apiParam meta.InnerParam) error {
	err := checkNotBodyParam(apiParam, paramKey, paramValue.Value)
	if err != nil {
		return util.UseTagError(err)
	}
	if err = ctx.checkInputBodyParam(paramKey, paramValue); err != nil {
		return err
	}
	if !strings.Contains(apiParam.ParamName, util.ParamObject) {
		if err = transArrayQueryParam(paramKey, paramValue.Value, &apiParam); err != nil {
			return util.UseTagError(err)
		}
	}
	return ctx.putParamToCtxByPosition(ParamPosition(apiParam.Position), paramKey, paramValue)
}

// 解析，校验，并向ctx添加：系统参数 + Api参数
func (ctx *Context) checkAndAddSysPlusApiParamToCtx(paramKey string, paramValue *meta.InputParam, innerParam meta.InnerParam) error {
	if err := ctx.parseAndAddSysParamToCtx(paramKey, paramValue, false); err != nil {
		return err
	}
	if innerParam.Format == meta.PasswordFormat {
		paramValue.IsEncrypt = true
	}
	return ctx.checkApiParamToCtx(paramKey, paramValue, innerParam)
}

// 按位置信息将参数放入ctx对象的指定位置
func (ctx *Context) putParamToCtxByPosition(paramPosition ParamPosition, paramKey string, paramValue *meta.InputParam) error {
	if paramValue.Value == util.NullString {
		if paramPosition == Body {
			paramValue.Value = util.ParamWithEmptyValue
		} else {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey))
		}
	}
	if paramPosition == option || paramKey == UserProjectId {
		if param := isAuthParamWithCli(paramKey); param {
			ctx.AuthParams[paramKey] = paramValue
		} else {
			ctx.Options[paramKey] = paramValue
		}
	}
	switch paramPosition {
	case Body:
		ctx.BodyParams[paramKey] = paramValue
	case Path:
		ctx.PathParams[paramKey] = paramValue
	case Query:
		ctx.QueryParams[paramKey] = paramValue
	case Header:
		ctx.HeaderParams[paramKey] = paramValue
	case formData:
		ctx.FormData[paramKey] = paramValue
	case cookie:
		ctx.CookieParams[paramKey] = paramValue
	case option:
		return nil
	default:
		return util.CliTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_POSITION_ERROR, paramKey, string(paramPosition)))
	}
	return nil
}

func isConflict(f, s string) bool {
	if len(f) == len(s) {
		return f == s
	}
	if len(f) < len(s) {
		return s[:len(f)] == f && string(s[len(f)]) == util.Separator
	}
	return f[:len(s)] == s && string(f[len(s)]) == util.Separator
}

func (ctx *Context) compareWithAllBodyParams(paramKey string) error {
	for existParamKey := range ctx.BodyParams {
		if isConflict(existParamKey, paramKey) {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_BODY_PARAM_CONFLICT_ERROR, paramKey, existParamKey))
		}
	}
	return nil
}

func (ctx *Context) checkInputBodyParam(paramKey string, paramValue *meta.InputParam) error {
	if IsPartialMatch(paramValue.MatchedApiType) && !isBlankValue(paramValue.Value) {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_BODY_PARTIAL_PARAM_VALUE_INVALID_ERROR, paramKey))
	}
	return ctx.compareWithAllBodyParams(paramKey)
}

// 判断入参是否与CLI预留权限参数重名
func isAuthParamWithCli(input string) bool {
	for _, param := range GetCertifySysParams() {
		if input == param {
			return true
		}
		cliAuthParam, ok := config.ReservedParamLib[param]
		if ok && input == cliAuthParam {
			return true
		}
	}
	return false
}

// 判断入参是否与CLI预留权限参数重名
func GetCertifySysParams() []string {
	certifySysParams := []string{config.AccessKey, config.SecretKey, config.DomainId, config.XAuthToken,
		config.SecurityToken, config.SystemProjectId, UserProjectId, config.AgDomainId, config.AgDomainName,
		config.AgName, config.SourceProfile}
	if !util.IsElemInSlice(util.Station, util.NoSupportAccountStation) {
		certifySysParams = append(certifySysParams, config.AccountAuthentication...)
	}
	return certifySysParams
}

func (ctx *Context) checkSingleAuthParamGroup() error {
	var errMessage string
	if config.AnyTargetParamExist(config.AkSkAuthentication, ctx.AuthParams) {
		errMessage += aKSKAuthMode + util.VerticalLine
	}
	if config.AnyTargetParamExist(config.AccountAuthentication, ctx.AuthParams) {
		errMessage += accountAuthMode + util.VerticalLine
	}
	if config.AnyTargetParamExist(config.TokenAuthentication, ctx.AuthParams) {
		errMessage += tokenAuthMode + util.VerticalLine
	}
	if strings.Count(errMessage, util.VerticalLine) > 1 {
		return errors.New(util.GetMessageWithOneParam(util.MSG_MORE_THAN_ONE_AUTH_TYPE_ERROR, strings.TrimSuffix(errMessage, util.VerticalLine)))
	}
	return nil
}

func (ctx *Context) getInputJsonFile() error {
	if ctx.Command == nil || ctx.Command.JsonInputInfo == nil || ctx.Command.JsonInputInfo.JsonKey == util.NullString {
		return nil
	}
	// cli-jsonInput仅支持json文件
	if !strings.EqualFold(filepath.Ext(ctx.Command.JsonInputInfo.JsonValue), meta.JsonSuffix) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INCORRECT_FILE_TYPE_ERROR, ctx.Command.JsonInputInfo.JsonKey, meta.JsonSuffix))
	}
	realPath, err := util.CheckInputFileSize(ctx.Command.JsonInputInfo.JsonValue, util.MaxMetadataFileSize)
	if err != nil {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, ctx.Command.JsonInputInfo.JsonKey, err.Error()))
	}
	jsonBytes, err := util.ReadFileWithLock(realPath)
	if err != nil {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, ctx.Command.JsonInputInfo.JsonKey, err.Error()))
	}

	err = json.Unmarshal(jsonBytes, &ctx.Command.JsonInputInfo.JsonContent)
	if err != nil {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_JSONINPUT_FILE_PARSE_ERROR, ctx.Command.JsonInputInfo.JsonKey))
	}
	// 校验jsonInput文件的格式是否正确
	if isAllPropertiesEmpty(ctx.Command.JsonInputInfo.JsonContent) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_JSONINPUT_FORMAT_ERROR, ctx.Command.JsonInputInfo.JsonKey, util.GetSupportUrl(util.JsonInputSupport)))
	}
	return nil
}

// 判断当前jsonInput结构体是否所有属性都为空
func isAllPropertiesEmpty(jsonContent *JsonInputMap) bool {
	return jsonContent.Header == nil && jsonContent.Path == nil && jsonContent.Query == nil &&
		jsonContent.FormData == nil && jsonContent.Cookie == nil && jsonContent.Body == nil
}

func IsPartialMatch(matchType meta.ParamMatchType) bool {
	return matchType == meta.PartialMatched
}

func IsTotalMatch(matchType meta.ParamMatchType) bool {
	return matchType == meta.TotalMatched
}

func IsMatch(matchType meta.ParamMatchType) bool {
	return matchType != meta.NotMatched
}

// 部分匹配,校验入参是否为目标参数
func GetMatchType(apiParam meta.InnerParam, paramKey string) meta.ParamMatchType {
	if paramKey == apiParam.ParamName && !strings.Contains(apiParam.ParamName, util.ParamArray) && !strings.Contains(apiParam.ParamName, util.ParamObject) {
		return meta.TotalMatched
	}
	return matchParams(apiParam, paramKey)
}

// 判断 originParamKey 是否匹配 apiParam
func matchParams(apiParam meta.InnerParam, paramKey string) meta.ParamMatchType {
	apiParamSpt := strings.Split(apiParam.ParamName, util.Separator)
	inputParamSpt := strings.Split(paramKey, util.Separator)
	if len(apiParamSpt) < len(inputParamSpt) {
		return meta.NotMatched
	}
	if matchParamSplits(inputParamSpt, apiParamSpt) {
		if len(apiParamSpt) == len(inputParamSpt) {
			return meta.TotalMatched
		}
		// 目前只允许body位置参数部分匹配
		if apiParam.Position == ParamPositionBody {
			return meta.PartialMatched
		}
	}
	return meta.NotMatched
}

func isBlankValue(value string) bool {
	return value == "[]" || value == "{}"
}

// 比较两者是否实为同一参数
func matchParamSplits(inputParamArr, apiParamArr []string) bool {
	for index, value := range inputParamArr {
		if value != apiParamArr[index] {
			if (apiParamArr[index] == util.ParamArray && util.IsDigits(value)) || apiParamArr[index] == util.ParamObject {
				continue
			}
			return false
		} else if apiParamArr[index] == util.ParamArray && value == util.ParamArray {
			return false
		}
	}
	return true
}

type ParamNames []string

// 返回长度值
func (u ParamNames) Len() int {
	return len(u)
}

// 重写交换方法
func (u ParamNames) Swap(i, j int) {
	u[i], u[j] = u[j], u[i]
}

// 重写排序方法
func (u ParamNames) Less(i, j int) bool {
	iList := strings.Split(u[i], util.Separator)
	jList := strings.Split(u[j], util.Separator)
	length := getMinValue(len(iList), len(jList))
	for k := 0; k < length; k++ {
		iValue, err := strconv.Atoi(iList[k])
		if err != nil || iValue < 0 {
			if iList[k] == jList[k] {
				continue
			} else {
				return iList[k] < jList[k]
			}
		}
		jValue, err := strconv.Atoi(jList[k])
		if err != nil || jValue < 0 {
			if iList[k] == jList[k] {
				continue
			} else {
				return iList[k] < jList[k]
			}
		}

		if iValue == jValue {
			continue
		} else {
			return iValue < jValue
		}
	}

	return len(iList) < len(jList)
}

func getMinValue(a, b int) int {
	if a < b {
		return a
	}
	return b
}
