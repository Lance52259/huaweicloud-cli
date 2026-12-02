// Package cli
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"hwcloudcli/common"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

// 使用原始的body体，通过cli层级关系填充json，然后删除空白的参数
func buildBodyInner(cliReq *model.CLIRequest, bodyParams common.InputParams, sortedBodyParams [][]string) error {
	var err error
	var inputName string
	for _, name := range sortedBodyParams {
		// 获取参数的参数名
		inputName = strings.Join(name, util.Separator)
		inputParam, ok := bodyParams[inputName]
		if !ok {
			continue
		}
		if !model.IsMatch(inputParam.MatchedApiType) {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, inputName))
		}
		if inputParam.MatchedApiParam.IsPlaceholder {
			cliReq.Body, err = assignReqBodyValue(inputParam)
		} else {
			cliReq.Body, err = buildReqBody(cliReq.Body, inputParam, 0)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

// 判断当前参数是否是基础数据类型
func isBaseParamType(paramType string) bool {
	return util.IsElemInSlice(paramType, []string{string(model.StringType), string(model.FileType),
		string(model.IntegerType), string(model.NumberType), string(model.FloatType), string(model.BooleanType)})
}

func currentIsDigits(p *common.InputParam, i int) bool {
	return util.IsDigits(p.InputKey[i]) && len(p.MatchedApiParam.Name) > i && p.MatchedApiParam.Name[i] == util.ParamArray
}

// 根据用户入参构建request请求体
func buildReqBody(body interface{}, p *common.InputParam, i int) (interface{}, error) {
	if i >= len(p.InputKey) {
		return assignReqBodyValue(p)
	}
	name := p.InputKey[i]
	if currentIsDigits(p, i) {
		idx, err := getArrayIndex(p, name, i)
		if err != nil {
			return body, err
		}
		if body == nil {
			if idx != 0 {
				return body, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_NOCONTINUOUS_ERROR, strings.Join(p.InputKey, util.Separator)))
			}
			child, err := buildReqBody(nil, p, i+1)
			return []interface{}{child}, err
		}
		parentArr, ok := body.([]interface{})
		if !ok || len(parentArr) <= 0 {
			return body, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_GET_OBJ_BY_META_FAILED_ERROR, strings.Join(p.InputKey, util.Separator), name))
		}
		if idx > len(parentArr) {
			return body, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_NOCONTINUOUS_ERROR, strings.Join(p.InputKey, util.Separator)))
		} else if idx == len(parentArr) {
			child, err := buildReqBody(nil, p, i+1)
			parentArr = append(parentArr, child)
			return parentArr, err
		}
		child, err := buildReqBody(parentArr[idx], p, i+1)
		parentArr[idx] = child
		return parentArr, err
	}
	if body == nil {
		child, err := buildReqBody(nil, p, i+1)
		return map[string]interface{}{name: child}, err
	}
	parentMap, ok := body.(map[string]interface{})
	if !ok {
		return body, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_GET_OBJ_BY_META_FAILED_ERROR, strings.Join(p.InputKey, util.Separator), name))
	}
	if objMap, ok := parentMap[name]; ok {
		child, err := buildReqBody(objMap, p, i+1)
		parentMap[name] = child
		return parentMap, err
	}
	child, err := buildReqBody(nil, p, i+1)
	parentMap[name] = child
	return parentMap, err
}

func getArrayIndex(p *common.InputParam, name string, i int) (int, error) {
	idx, err := getAndCheckArrayIdx(strings.Join(p.InputKey, util.Separator), name)
	if err != nil {
		return idx, err
	}
	// 最后一个数组层级时,判断当前索引位是否超出数组允许的最大长度
	if i == len(p.InputKey)-1 && p.MatchedApiParam.MaxItems > 0 && float64(idx) >= p.MatchedApiParam.MaxItems {
		return idx, util.UseTagError(util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, strings.Join(p.InputKey, util.Separator),
			strconv.FormatFloat(p.MatchedApiParam.MinItems, 'f', -1, 64), strconv.FormatFloat(p.MatchedApiParam.MaxItems, 'f', -1, 64)))
	}
	return idx, nil
}

func assignReqBodyValue(p *common.InputParam) (interface{}, error) {
	if p.MatchedApiType == common.TotalMatched {
		// 处理参数为!xxx类型的场景
		if strings.HasPrefix(p.MatchedApiParam.ParamType, util.ParamTypeNonFlag) {
			return bodyValueForDryRun(p.Value, p.IsEncrypt), nil
		}
		// 处理参数为基础类型(string/file/integer/number/float/boolean)的场景
		if isBaseParamType(p.MatchedApiParam.ParamType) {
			return parseBaseParamValue(p)
		}
		// 处理参数为object类型的场景
		if strings.EqualFold(p.MatchedApiParam.ParamType, string(model.ObjectType)) {
			return parseObjectParamValue(p), nil
		}
		// 处理参数为数组类型的场景
		if model.IsArrayParamType(p.MatchedApiParam.ParamType) {
			return parseSliceParamValue(p)
		}
	} else if p.MatchedApiType == common.PartialMatched {
		return parsePartialParamValue(p)
	}
	return nil, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR,
		strings.Join(p.InputKey, util.Separator), p.MatchedApiParam.ParamType))
}

func parseObjectParamValue(paramValue *common.InputParam) interface{} {
	var paramMap interface{}
	if err := json.Unmarshal([]byte(paramValue.Value), &paramMap); err != nil {
		// JSON解析失败时回退为字符串模式；仅记录长度信息，避免泄露敏感数据（如Token、密码等），同时提供足够的调试信息
		util.CLIDebug(fmt.Sprintf("Failed to parse value as JSON (length: %d), using as string, error: %v",
			len(paramValue.Value), err))
		// 如果不是json字符串，转换失败，直接作为字符串赋给对应paramKey
		return bodyValueForDryRun(paramValue.Value, paramValue.IsEncrypt)
	}
	return bodyValueForDryRun(paramMap, paramValue.IsEncrypt)
}

func parseBaseParamValue(p *common.InputParam) (interface{}, error) {
	parsedValue, err := model.IsBaseTypeValueValid(&(p.MatchedApiParam), p.MatchedApiParam.ParamType,
		strings.Join(p.InputKey, util.Separator), p.Value)
	if err != nil {
		return nil, util.UseTagError(err)
	}
	return bodyValueForDryRun(parsedValue, p.IsEncrypt), nil
}

func parseSliceParamValue(p *common.InputParam) (interface{}, error) {
	parsedValue, err := model.IsBaseTypeValueValid(&(p.MatchedApiParam),
		model.GetRowParamType(p.MatchedApiParam.ParamType), strings.Join(p.InputKey, util.Separator), p.Value)
	if err != nil {
		return nil, util.UseTagError(err)
	}
	return bodyValueForDryRun(parsedValue, p.IsEncrypt), nil
}

func parsePartialParamValue(p *common.InputParam) (interface{}, error) {
	if len(p.InputKey) >= len(p.MatchedApiParam.Name) {
		return nil, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, strings.Join(p.InputKey, util.Separator)))
	}
	// 若当前部分匹配的api参数名称的下一层级是"[N]",则此参数的值只能是"[]";否则只能是"{}"
	if p.MatchedApiParam.Name[len(p.InputKey)] == util.ParamArray {
		if p.Value != util.EmptyArray {
			return nil, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR,
				string(model.ArrayType), strings.Join(p.InputKey, util.Separator)))
		}
		return bodyValueForDryRun(make([]interface{}, 0), p.IsEncrypt), nil
	} else {
		if p.Value != util.EmptyMap {
			return nil, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR,
				string(model.MapParamType), strings.Join(p.InputKey, util.Separator)))
		}
		return bodyValueForDryRun(make(map[string]interface{}), p.IsEncrypt), nil
	}
}

// 根据参数是否需要匿名处理，返回处理后的body参数值
func bodyValueForDryRun(value interface{}, isEncrypt bool) interface{} {
	if isDryRun() && isEncrypt {
		return util.AnonymizeAll()
	}
	return value
}
