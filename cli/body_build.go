// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package cli

import (
	"encoding/json"
	"errors"
	"hwcloudcli/common"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
	"strconv"
	"strings"
)

type matchBodyParser struct {
	paramValue  *common.InputParam
	paramKey    string
	apiParamSpt []string
	inputSpt    []string
}

func (mbp *matchBodyParser) getParamKey() string {
	return mbp.paramKey
}

func (mbp *matchBodyParser) setParamNameSplit() {
	if mbp.paramValue.MatchedApiParam.IsPlaceholder {
		mbp.apiParamSpt = []string{resource.TagBody}
		mbp.inputSpt = []string{resource.TagBody}
	} else {
		mbp.apiParamSpt = strings.Split(resource.TagBody+util.Separator+mbp.paramValue.MatchedApiParam.ParamName, util.Separator)
		mbp.inputSpt = strings.Split(resource.TagBody+util.Separator+mbp.paramKey, util.Separator)
	}
}

func (mbp *matchBodyParser) getInputSplit() []string {
	return mbp.inputSpt
}

func (mbp *matchBodyParser) currentIsDigits(i int) bool {
	return util.IsDigits(mbp.inputSpt[i]) && len(mbp.apiParamSpt) > i && mbp.apiParamSpt[i] == util.ParamArray
}

func (mbp *matchBodyParser) checkAndSetValue(parentItem *interface{}, index int, currentKey string) error {
	if model.IsPartialMatch(mbp.paramValue.MatchedApiType) {
		return mbp.checkAndSetValueForPartialMatched(parentItem, index, currentKey)
	}
	return mbp.checkAndSetValueForTotalMatched(parentItem, index, currentKey)
}

// 判断当前参数是否是基础数据类型
func isBaseParamType(paramType string) bool {
	return util.IsElemInSlice(paramType, []string{string(model.StringType), string(model.FileType),
		string(model.IntegerType), string(model.NumberType), string(model.FloatType), string(model.BooleanType)})
}

// 给基础类型参数赋值
func buildBashTypeParam(upItem map[string]interface{}, mbp *matchBodyParser, currentKey string) error {
	parsedValue, err := model.IsBaseTypeValueValid(&(mbp.paramValue.MatchedApiParam),
		mbp.paramValue.MatchedApiParam.ParamType, mbp.getParamKey(), mbp.paramValue.Value)
	if err != nil {
		return err
	}
	upItem[currentKey] = buildTotalMatchedBodyValue(parsedValue, mbp.paramValue.IsEncrypt)
	return nil
}

func (mbp *matchBodyParser) checkAndSetValueForTotalMatched(parentItem *interface{}, index int, currentKey string) error {
	if parentMap, ok := (*parentItem).(map[string]interface{}); ok {
		// xx.yy(其中yy对应的值是map),给yy赋值
		if strings.HasPrefix(mbp.paramValue.MatchedApiParam.ParamType, util.ParamTypeNonFlag) {
			// 此处为处理“not”下的参数类型赋值，包括“!array”和“!object”；参数类型有“not”标记，即不确定其类型时，直接赋值，不必类型转换
			parentMap[currentKey] = buildTotalMatchedBodyValue(mbp.paramValue.Value, mbp.paramValue.IsEncrypt)
			return nil
		}
		if isBaseParamType(mbp.paramValue.MatchedApiParam.ParamType) {
			return buildBashTypeParam(parentMap, mbp, currentKey)
		} else if strings.EqualFold(mbp.paramValue.MatchedApiParam.ParamType, string(model.ObjectType)) {
			setObjectParamValue(currentKey, mbp.paramValue, parentMap)
			return nil
		}
	} else if parentArr, ok := (*parentItem).([]interface{}); ok && model.IsArrayParamType(mbp.paramValue.MatchedApiParam.ParamType) {
		// xx.[N](其中[N]对应的值是array),给[N]赋值
		return parseSliceArrayLike(&parentArr, mbp, index)
	}
	return errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR, mbp.getParamKey(), mbp.paramValue.MatchedApiParam.ParamType))
}

func (mbp *matchBodyParser) checkAndSetValueForPartialMatched(parentItem *interface{}, index int, currentKey string) error {
	if parentMap, ok := (*parentItem).(map[string]interface{}); ok {
		// xx.yy,给yy赋值
		return checkAndSetMapBlankValue(parentMap, mbp, currentKey)
	} else if parentArr, ok := (*parentItem).([]interface{}); ok {
		// xx.[N](其中[N]对应的是array),给[N]赋值
		return checkAndSetArrBlankValue(&parentArr, mbp, index)
	}
	return errors.New(util.GetMessageWithOneParam(util.MSG_PARAM_UNKNOW_TYPE_ERROR, mbp.getParamKey()))
}

func setObjectParamValue(paramKey string, paramValue *common.InputParam, upItem map[string]interface{}) {
	var paramMap interface{}
	if json.Unmarshal([]byte(paramValue.Value), &paramMap) != nil {
		// 如果不是json字符串，转换失败，直接作为字符串赋给对应paramKey
		upItem[paramKey] = buildTotalMatchedBodyValue(paramValue.Value, paramValue.IsEncrypt)
	} else {
		upItem[paramKey] = buildTotalMatchedBodyValue(paramMap, paramValue.IsEncrypt)
	}
}

// IsArrayIndexValid 数组元素个数校验
func IsArrayIndexValid(paramStruct common.InnerParam, paramValue []interface{}, index int, paramKey string) error {
	if paramStruct.MaxItems > 0 && float64(index) > paramStruct.MaxItems {
		return errors.New(util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, paramKey, strconv.FormatFloat(paramStruct.MinItems, 'f', -1, 64), strconv.FormatFloat(paramStruct.MaxItems, 'f', -1, 64)))
	}
	if index > len(paramValue) {
		return errors.New(util.GetMessage(util.MSG_PARAM_FAILED_INDEX_OUT_RANGE_ERROR))
	}
	return nil
}

// 给预留索引位的数组中的对应索引位赋值
func parseSliceArrayLike(parentArr *[]interface{}, mbp *matchBodyParser, index int) error {
	if err := IsArrayIndexValid(mbp.paramValue.MatchedApiParam, *parentArr, index, mbp.getParamKey()); err != nil {
		return err
	}
	parsedValue, err := model.IsBaseTypeValueValid(&(mbp.paramValue.MatchedApiParam), model.GetArrayParamType(mbp.paramValue.MatchedApiParam.ParamType), mbp.getParamKey(), mbp.paramValue.Value)
	if err != nil {
		return err
	}
	(*parentArr)[index-1] = buildTotalMatchedBodyValue(parsedValue, mbp.paramValue.IsEncrypt)
	return nil
}

// 根据bodyMap的框架，填充body体参数的值
func setBodyParamValue(bp *matchBodyParser, bodyMap map[string]interface{}) error {
	objName := util.NullString
	var parentItem interface{}
	var childItem interface{}
	var index int
	var err error
	if bodyMap == nil {
		return util.UseTagError(util.GetMessage(util.MSG_META_BODY_MAP_IS_EMPTY_ERROR))
	}
	bp.setParamNameSplit()
	childItem = bodyMap
	parentItem = bodyMap
	inputSplit := bp.getInputSplit()
	currentMapKey := util.NullString
	needSkipIdx := -1
	for idx, level := range inputSplit {
		// objName用于保存目前处理的参数的层级，主要用于报错时的提示
		objName += level + util.Separator
		// needSkipIdx用于处理参数名中包含不用于切分层级结构的“.”的场景
		if idx <= needSkipIdx {
			continue
		}
		if bp.currentIsDigits(idx) {
			// 处理数组类型的数据层级
			if index, err = handleArrayWhenSetParam(&childItem, &parentItem, inputSplit, idx); err != nil {
				return err
			}
			parentItem = childItem
			if ca, ok := childItem.([]interface{}); ok {
				// 用户参数索引从1开始，故实际数据是当前索引的前一位
				childItem = ca[index-1]
			}
		} else {
			// 处理map类型的数据层级
			// currentMapKey用于保存目前处理的map中的key,便于后续在该map中为其赋值
			currentMapKey = level
			parentItem = childItem
			val, ok := childItem.(map[string]interface{})
			if !ok {
				return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_GET_OBJ_BY_META_FAILED_ERROR, bp.getParamKey(), strings.TrimPrefix(strings.TrimSuffix(objName, util.Separator), "body.")))
			}
			if childItem, ok = val[currentMapKey]; ok {
				continue
			}
			if childItem, currentMapKey, needSkipIdx = getBodyValueWhenKeyNotExist(val, inputSplit, idx); childItem == nil {
				return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_GET_OBJ_BY_META_FAILED_ERROR, bp.getParamKey(), strings.TrimPrefix(strings.TrimSuffix(objName, util.Separator), "body.")))
			}
			if _, ok := val[util.NullString]; ok {
				// 如果是自定义名字的对象,将对应的自定义名字设置上
				parentItem.(map[string]interface{})[currentMapKey] = childItem
			}
		}
	}
	if err = bp.checkAndSetValue(&parentItem, index, currentMapKey); err != nil {
		return util.UseTagError(err)
	}
	return nil
}

// 当currentMap中不存在当前的key时，根据具体情况处理
func getBodyValueWhenKeyNotExist(val map[string]interface{}, inputSplit []string, currentIndex int) (interface{}, string, int) {
	currentKey := inputSplit[currentIndex]
	if customized, ok := val[util.NullString]; ok {
		// 如果是自定义名字的对象，先通过空字符串获取到对象
		return util.DeepCopyObjItems(customized), currentKey, currentIndex
	}
	// 如果不是自定义名字的对象，对参数名当前层级以“.”叠加，
	inputSplitLen := len(inputSplit)
	if currentIndex == len(inputSplit)-1 {
		return nil, currentKey, currentIndex
	}
	tempKey := currentKey
	for i := currentIndex + 1; i < inputSplitLen; i++ {
		tempKey += util.Separator + inputSplit[i]
		if customized, ok := val[tempKey]; ok {
			return customized, tempKey, i
		}
	}
	return nil, currentKey, currentIndex
}

// 使用原始的body体，通过cli层级关系填充json，然后删除空白的参数
func buildBodyInner(bodyParams common.InputParams, sortedBodyParams []string, bodyMap map[string]interface{}) (interface{}, error) {
	var err error
	for _, name := range sortedBodyParams {
		// 获取参数的参数名
		inputParam, ok := bodyParams[name]
		if !ok {
			continue
		}
		if !model.IsMatch(inputParam.MatchedApiType) {
			return nil, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, name))
		}
		if err = setBodyParamValue(&matchBodyParser{paramKey: name, paramValue: inputParam}, bodyMap); err != nil {
			return nil, err
		}
	}
	// 清理body中的因自定义参数的占位符而添加的模板空值参数，这些参数在模板填充过程中并未被赋值，入参中的具体参数名及参数值被追加其后
	return cleanupBodyItem(bodyMap), nil
}

// 提取结构体中的用户入参，清理其中的初始值
func cleanupBodyItem(value interface{}) interface{} {
	if valueMap, ok := value.(map[string]interface{}); ok {
		newMap := make(map[string]interface{})
		for k, v := range valueMap {
			// 去除空字符串参数的 value中存在填充的默认值情况
			if k == util.NullString {
				continue
			}
			simplified := cleanupBodyItem(v)
			if s, ok := simplified.(wrapper); ok {
				newMap[k] = s.value
			} else if simplified != nil {
				newMap[k] = simplified
			}
		}
		if len(newMap) == 0 {
			// 将长度为0(或仅声明类型，实际为nil)的map作为interface{}返回后,会使其无法被正确判断为nil,故此处做处理直接返回nil
			return nil
		}
		return newMap
	} else if valueSlice, ok := value.([]interface{}); ok {
		newSlice := make([]interface{}, 0)
		for _, v := range valueSlice {
			simplified := cleanupBodyItem(v)
			if s, ok := simplified.(wrapper); ok {
				newSlice = append(newSlice, s.value)
			} else if simplified != nil {
				newSlice = append(newSlice, simplified)
			}
		}
		if len(newSlice) == 0 {
			return nil
		}
		return newSlice
	}
	if _, ok := value.(wrapper); !ok {
		return nil
	}
	return value
}

// 校验array类型的“部分匹配”的参数参数值是否符合逻辑
func checkAndSetArrBlankValue(parentArr *[]interface{}, mbp *matchBodyParser, index int) error {
	if index > len(*parentArr) {
		return errors.New(util.GetMessage(util.MSG_PARAM_FAILED_INDEX_OUT_RANGE_ERROR))
	}
	if _, ok := (*parentArr)[index-1].(map[string]interface{}); ok {
		if mbp.paramValue.Value != util.EmptyMap {
			return errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, string(model.MapParamType), mbp.getParamKey()))
		}
		(*parentArr)[index-1] = wrapper{value: bodyValueForDryRun(make(map[string]interface{}), mbp.paramValue.IsEncrypt)}
	} else if _, ok = (*parentArr)[index-1].([]interface{}); ok {
		if mbp.paramValue.Value != util.EmptyArray {
			return errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, string(model.ArrayType), mbp.getParamKey()))
		}
		(*parentArr)[index-1] = wrapper{value: bodyValueForDryRun(make([]interface{}, 0), mbp.paramValue.IsEncrypt)}
	}
	return nil
}

// 根据参数是否需要匿名处理，返回处理后的body参数值
func bodyValueForDryRun(value interface{}, isEncrypt bool) interface{} {
	if isDryRun() && isEncrypt {
		return util.AnonymizeAll()
	}
	return value
}

// 对于“完全匹配”的参数根据实际参数值，返回 wrapper 类型的值，以便后续参数构造，及删除body框架中的初始值
func buildTotalMatchedBodyValue(value interface{}, isEncrypt bool) wrapper {
	return wrapper{value: bodyValueForDryRun(value, isEncrypt)}
}

// 校验map类型的“部分匹配”的参数参数值是否符合逻辑
func checkAndSetMapBlankValue(parentMap map[string]interface{}, mbp *matchBodyParser, currentKey string) error {
	if _, ok := parentMap[currentKey].(map[string]interface{}); ok {
		if mbp.paramValue.Value != util.EmptyMap {
			return errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, string(model.MapParamType), mbp.getParamKey()))
		}
		parentMap[currentKey] = wrapper{value: bodyValueForDryRun(make(map[string]interface{}), mbp.paramValue.IsEncrypt)}
	} else if _, ok = parentMap[currentKey].([]interface{}); ok {
		if mbp.paramValue.Value != util.EmptyArray {
			return errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, string(model.ArrayType), mbp.getParamKey()))
		}
		parentMap[currentKey] = wrapper{value: bodyValueForDryRun(make([]interface{}, 0), mbp.paramValue.IsEncrypt)}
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
