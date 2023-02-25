// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"regexp"
	"strconv"
	"strings"
)

type matchBodyParser struct {
	paramValue  *meta.InputParam
	paramKey    string
	apiParamSpt []string
	inputSpt    []string
}

func (mbp *matchBodyParser) getParamName() string {
	return strings.TrimPrefix(mbp.paramKey, "body.")
}

func (mbp *matchBodyParser) setParamNameSplit() {
	mbp.apiParamSpt = strings.Split("body."+mbp.paramValue.MatchedApiParam.ParamName, util.Separator)
	mbp.inputSpt = strings.Split(mbp.paramKey, util.Separator)
}

func (mbp *matchBodyParser) getInputSplit() []string {
	return mbp.inputSpt
}

func (mbp *matchBodyParser) currentIsDigits(i int) bool {
	return util.IsDigits(mbp.inputSpt[i]) && len(mbp.apiParamSpt) > i && mbp.apiParamSpt[i] == util.ParamArray
}

func (mbp *matchBodyParser) checkAndSetValue(parentItem *interface{}, index int) error {
	if model.IsPartialMatch(mbp.paramValue.MatchedApiType) {
		return mbp.checkAndSetValueForPartialMatched(parentItem, index)
	}
	return mbp.checkAndSetValueForTotalMatched(parentItem, index)
}

func (mbp *matchBodyParser) checkAndSetValueForTotalMatched(parentItem *interface{}, index int) error {
	currentKey := getTotalMatchKeyFromKeys(mbp.inputSpt, mbp.apiParamSpt)
	if parentMap, ok := (*parentItem).(map[string]interface{}); ok {
		// xx.yy（其中yy对应的值是map）,给yy赋值
		if strings.HasPrefix(mbp.paramValue.MatchedApiParam.ParamType, util.ParamTypeNonFlag) {
			// 此处为处理“not”下的参数类型赋值，包括“!array”和“!object”；参数类型有“not”标记，即不确定其类型时，直接赋值，不必类型转换
			parentMap[currentKey] = valueForDryRun(mbp.paramValue)
			return nil
		}
		if paramFunc, ok := parseParamKeyAndValue[mbp.paramValue.MatchedApiParam.ParamType]; ok {
			return paramFunc(parentMap, currentKey, mbp.getParamName(), mbp.paramValue, mbp.paramValue.MatchedApiParam)
		} else if model.ParamTypeIsItem(mbp.paramValue.MatchedApiParam.ParamType) {
			// xx.yy.[N]（其中[N]对应的值是map），给[N]赋值（理论上说走不到这个分支上）
			return parseArrayLike(parentMap, mbp, index, currentKey)
		} else if strings.EqualFold(mbp.paramValue.MatchedApiParam.ParamType, string(model.ObjectType)) {
			setObjectParamValue(currentKey, mbp.paramValue, parentMap)
			return nil
		}
	} else if parentArr, ok := (*parentItem).([]interface{}); ok && model.ParamTypeIsItem(mbp.paramValue.MatchedApiParam.ParamType) {
		// xx.[N]（其中[N]对应的值是array），给[N]赋值
		return parseSliceArrayLike(&parentArr, mbp, index, currentKey)
	}
	return errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR, mbp.getParamName(), mbp.paramValue.MatchedApiParam.ParamType))
}

func (mbp *matchBodyParser) checkAndSetValueForPartialMatched(parentItem *interface{}, index int) error {
	sliceLen := len(mbp.inputSpt)
	currentKey := mbp.inputSpt[sliceLen-1]
	isDigit := mbp.currentIsDigits(sliceLen - 1)
	if isDigit {
		currentKey = mbp.inputSpt[sliceLen-2]
	}
	value := buildBlankValue(mbp.paramValue)
	if parentMap, ok := (*parentItem).(map[string]interface{}); ok {
		if isDigit {
			// xx.yy.[N]（其中[N]对应的是map），给[N]赋值（理论上说走不到这个分支上）
			if parentArr, ok := parentMap[currentKey].([]interface{}); ok {
				return checkAndSetArrBlankValue(&parentArr, value, index, mbp.getParamName())
			}
		} else {
			// xx.yy，给yy赋值
			return checkAndSetMapBlankValue(parentMap, currentKey, value, index, mbp.getParamName())
		}
	} else if parentArr, ok := (*parentItem).([]interface{}); ok {
		// xx.[N]（其中[N]对应的是array），给[N]赋值
		if index > len(parentArr) {
			return fmt.Errorf(util.GetMessage(util.MSG_PARAM_FAILED_INDEX_OUT_RANGE_ERROR))
		}
		return checkAndSetArrBlankValue(&parentArr, value, index, mbp.getParamName())
	}
	return errors.New(util.GetMessageWithOneParam(util.MSG_PARAM_UNKNOW_TYPE_ERROR, mbp.getParamName()))
}

func getTotalMatchKeyFromKeys(sliceKeys, paramKey []string) string {
	sliceLen := len(sliceKeys)
	tempKey := sliceKeys[sliceLen-1]
	if util.IsDigits(tempKey) && len(paramKey) >= sliceLen && paramKey[sliceLen-1] == util.ParamArray {
		tempKey = sliceKeys[sliceLen-2]
	}
	return tempKey
}

func setObjectParamValue(paramKey string, paramValue *meta.InputParam, upItem map[string]interface{}) {
	var paramMap interface{}
	var strData = []byte(valueForDryRun(paramValue))
	// 如果不是json字符串，转换失败，直接作为字符串赋给对应paramKey
	if json.Unmarshal(strData, &paramMap) != nil {
		upItem[paramKey] = valueForDryRun(paramValue)
	} else {
		upItem[paramKey] = paramMap
	}
}

// 给map中的数组类型参数的对应索引位赋值
func parseArrayLike(parentItem map[string]interface{}, p *matchBodyParser, index int, currentKey string) error {
	if err := IsArrayValueValid(p.paramValue.MatchedApiParam, parentItem[currentKey].([]interface{}), index, p.getParamName()); err != nil {
		return err
	}
	paramType := getArrayParamType(p.paramValue.MatchedApiParam.ParamType)
	upItemMap := map[string]interface{}{currentKey: p.paramValue.Value}
	if paramFunc, ok := parseParamKeyAndValue[paramType]; ok {
		err := paramFunc(upItemMap, currentKey, p.getParamName(), p.paramValue, p.paramValue.MatchedApiParam)
		if err != nil {
			return err
		}
	}
	(parentItem[currentKey].([]interface{}))[index-1] = upItemMap[currentKey]
	return nil
}

// 获取数组类型参数的最里层的参数类型
func getArrayParamType(paramType string) string {
	if !model.ParamTypeIsItem(paramType) {
		return paramType
	}
	compile := regexp.MustCompile("array<(.*)>")
	for model.ParamTypeIsItem(paramType) {
		subMatch := compile.FindStringSubmatch(paramType)
		if len(subMatch) == 2 {
			paramType = subMatch[1]
		} else {
			return paramType
		}
	}
	return paramType
}

// 数组元素个数校验
func IsArrayValueValid(paramStruct meta.InnerParam, paramValue []interface{}, index int, paramKey string) error {
	if paramStruct.MaxItems > 0 && float64(index) > paramStruct.MaxItems {
		return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, paramKey, strconv.FormatFloat(paramStruct.MinItems, 'f', -1, 64), strconv.FormatFloat(paramStruct.MaxItems, 'f', -1, 64)))
	}
	if index > len(paramValue) {
		return fmt.Errorf(util.GetMessage(util.MSG_PARAM_FAILED_INDEX_OUT_RANGE_ERROR))
	}
	return nil
}

// 给预留索引位的数组中的对应索引位赋值
func parseSliceArrayLike(parentArr *[]interface{}, p *matchBodyParser, index int, currentKey string) error {
	if err := IsArrayValueValid(p.paramValue.MatchedApiParam, *parentArr, index, p.getParamName()); err != nil {
		return err
	}
	paramType := getArrayParamType(p.paramValue.MatchedApiParam.ParamType)
	currentMap := map[string]interface{}{currentKey: p.paramValue.Value}
	if paramFunc, ok := parseParamKeyAndValue[paramType]; ok {
		err := paramFunc(currentMap, currentKey, p.getParamName(), p.paramValue, p.paramValue.MatchedApiParam)
		if err != nil {
			return err
		}
	}
	(*parentArr)[index-1] = currentMap[currentKey]
	return nil
}

// 构建“部分匹配”参数的body值
func setBodyParamValue(bp *matchBodyParser, bodyMap map[string]interface{}) (err error) {
	objName := util.NullString
	var parentItem interface{}
	var childItem interface{}
	var index int
	if bodyMap == nil {
		util.CLIDebug("BodyMap is null.")
		return util.UseTagError(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR))
	}
	bp.setParamNameSplit()
	childItem = bodyMap
	parentItem = bodyMap
	inputSplit := bp.getInputSplit()
	inputSplitLen := len(inputSplit)
	for i := 0; i < inputSplitLen; i++ {
		objName += inputSplit[i] + util.Separator
		if bp.currentIsDigits(i) {
			if index, err = handleArrayWhenSetParam(&childItem, &parentItem, inputSplit, i); err != nil {
				return err
			}
			parentItem = childItem
			ca, ok := childItem.([]interface{})
			if ok {
				// 用户参数索引从1开始，故实际数据是当前索引的前一位
				childItem = ca[index-1]
			}
			continue
		}
		parentItem = childItem
		val, ok := childItem.(map[string]interface{})
		if !ok {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_META_BODY_PARAM_DOTS_PARSE_FAILED_ERROR, bp.getParamName(), util.GetSupportUrl(util.JsonInputSupport)))
		}
		if childItem = val[inputSplit[i]]; childItem == nil {
			// 如果是自定义名字的对象 先通过空字符串获取到对象
			childItem = util.DeepCopyObjItems(val[util.NullString])
			if childItem == nil {
				return util.CliTagError(util.GetMessageWithTwoParam(util.MSG_GET_OBJ_BY_META_FAILED_ERROR, bp.getParamName(), strings.TrimPrefix(strings.TrimSuffix(objName, util.Separator), "body.")))
			}
			// 然后将对应的自定义名字设置上
			parentItem.(map[string]interface{})[inputSplit[i]] = childItem
		}
	}
	if err := bp.checkAndSetValue(&parentItem, index); err != nil {
		return util.UseTagError(err)
	}
	return nil
}

// 构造body时，校验当前body参数是否已成功匹配到api参数
func matchedApiParam(apiParam meta.InnerParam) bool {
	return apiParam.ParamName != util.NullString
}

// 使用原始的body体，通过cli层级关系 填充json，然后删除空白的参数
func buildBodyInner(bodyParams meta.InputParams, sortedBodyParams []string, bodyMap map[string]interface{}) (interface{}, error) {
	var validBody interface{}
	var err error
	for _, name := range sortedBodyParams {
		// 获取参数的参数名
		inputParam, ok := bodyParams[name]
		if !ok {
			continue
		}
		if !matchedApiParam(inputParam.MatchedApiParam) {
			return nil, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, name))
		}
		bp := &matchBodyParser{paramKey: addBodyPrefix(name), paramValue: inputParam}
		if err = setBodyParamValue(bp, bodyMap); err != nil {
			return nil, err
		}
	}
	// 清理body中的因自定义参数的占位符而添加的模板空值参数，这些参数在模板填充过程中并未被赋值，入参中的具体参数名及参数值被追加其后
	validBody = util.CopyValidObjItem(bodyMap)
	return restoringEmptyValue(validBody), nil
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

// 对于“部分匹配”的参数根据实际参数值，返回 simplifyValue 类型的值，以便后续参数构造
func buildBlankValue(paramValue *meta.InputParam) simplifyValue {
	if svt, ok := simplifyTypeMap[paramValue.Value]; ok {
		return simplifyValue{valueType: svt, transformedValue: valueForBlank(paramValue, svt)}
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
		parentMap[currentKey] = value
	}
	return nil
}

// 遇到数字表示当前项目为数组,构造数组对象处理
func handleArrayWhenSetParam(childItem, parentItem *interface{}, splitKeys []string, idx int) (int, error) {
	paramName := strings.TrimPrefix(strings.Join(splitKeys, util.Separator), "body.")
	childArr, ok := (*childItem).([]interface{})
	if !ok {
		return 0, util.CliTagError(util.GetMessageWithOneParam(util.MSG_META_PARAM_NOT_ARRAY_ERROR, paramName))
	}
	childSliceLen := len(childArr)
	currentIdx, err := getAndCheckArrayIdx(paramName, splitKeys[idx])
	if err != nil {
		return 0, err
	}
	if currentIdx > childSliceLen {
		// 如果当前索引与已有的数组长度差异大于1，说明入参不连续，索引位出现跳跃式增长，不允许
		return 0, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_NOCONTINUOUS_ERROR, paramName))
	}
	if currentIdx == childSliceLen {
		// 以数组中上一个索引位的内容为模板，克隆一份其空内容（value值清空），作为待添加的新索引位的目标参数
		var newItem = util.DeepCopyObjItems(childArr[childSliceLen-1])
		childArr = append(childArr, newItem)
		*childItem = childArr
		if parentMap, ok := (*parentItem).(map[string]interface{}); ok {
			parentMap[splitKeys[idx-1]] = childArr
		} else if parentArr, ok := (*parentItem).([]interface{}); ok {
			paramIndex, err := getAndCheckArrayIdx(paramName, splitKeys[idx-1])
			if err != nil {
				return 0, err
			}
			(parentArr)[paramIndex-1] = childArr
		} else {
			return 0, util.UseTagError(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR))
		}
	}
	return currentIdx, nil
}
