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

type bodyParser interface {
	resetIndex(i int) int
	setParamNameSplit()
	getParamName() string
	getInputSplit() []string
	currentIsDigits(i int) bool
	checkAndSetValue(*interface{}, int) error
}

type tMatchBodyParser struct {
	paramValue  *meta.InputParamValue
	apiParam    meta.InnerParam
	paramKey    string
	apiParamSpt []string
	inputSpt    []string
}

type pMatchBodyParser struct {
	paramValue *meta.InputParamValue
	paramKey   string
	inputSpt   []string
}

func (p *tMatchBodyParser) getParamName() string {
	return strings.TrimPrefix(p.paramKey, "body.")
}

func (p *pMatchBodyParser) getParamName() string {
	return strings.TrimPrefix(p.paramKey, "body.")
}

func (p *tMatchBodyParser) resetIndex(i int) int {
	return i
}

func (p *pMatchBodyParser) resetIndex(i int) int {
	return 0
}

func (p *tMatchBodyParser) setParamNameSplit() {
	p.apiParamSpt = strings.Split("body."+p.apiParam.ParamName, util.Separator)
	p.inputSpt = strings.Split(p.paramKey, util.Separator)
}

func (p *pMatchBodyParser) setParamNameSplit() {
	p.inputSpt = strings.Split(p.paramKey, util.Separator)
}

func (p *tMatchBodyParser) getInputSplit() []string {
	return p.inputSpt
}

func (p *pMatchBodyParser) getInputSplit() []string {
	return p.inputSpt
}

func (p *tMatchBodyParser) currentIsDigits(i int) bool {
	return util.IsDigits(p.inputSpt[i]) && len(p.apiParamSpt) > i && p.apiParamSpt[i] == util.ParamArray
}

func (p *pMatchBodyParser) currentIsDigits(i int) bool {
	return util.IsDigits(p.inputSpt[i])
}

func (p *tMatchBodyParser) checkAndSetValue(parentItem *interface{}, index int) error {
	currentKey := getTotalMatchKeyFromKeys(p.inputSpt, p.apiParamSpt)
	if parentMap, ok := (*parentItem).(map[string]interface{}); ok {
		if strings.HasPrefix(p.apiParam.ParamType, util.ParamTypeNonFlag) {
			// 此处为处理“not”下的参数类型赋值，包括“!array”和“!object”；参数类型有“not”标记，即不确定其类型时，直接赋值，不必类型转换
			parentMap[currentKey] = valueForDryRun(p.paramValue)
			return nil
		}
		if paramFunc, ok := parseParamKeyAndValue[p.apiParam.ParamType]; ok {
			return paramFunc(parentMap, currentKey, p.getParamName(), p.paramValue, p.apiParam)
		} else if model.ParamTypeIsItem(p.apiParam.ParamType) {
			return parseArrayLike(parentMap, p, index, currentKey)
		} else if strings.EqualFold(p.apiParam.ParamType, string(model.ObjectType)) {
			setObjectParamValue(currentKey, p.paramValue, parentMap)
			return nil
		}
	} else if parentArr, ok := (*parentItem).([]interface{}); ok && model.ParamTypeIsItem(p.apiParam.ParamType) {
		return parseSliceArrayLike(&parentArr, p, index, currentKey)
	}
	return errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR, p.getParamName(), p.apiParam.ParamType))
}

func (p *pMatchBodyParser) checkAndSetValue(parentItem *interface{}, index int) error {
	sliceLen := len(p.inputSpt)
	currentKey := p.inputSpt[sliceLen-1]
	isDigit := util.IsDigits(currentKey)
	if isDigit {
		currentKey = p.inputSpt[sliceLen-2]
	}
	value := buildBlankValue(p.paramValue)
	if parentMap, ok := (*parentItem).(map[string]interface{}); ok {
		if isDigit {
			if parentArr, ok := parentMap[currentKey].([]interface{}); ok {
				return checkAndSetArrBlankValue(&parentArr, value, index, p.getParamName())
			}
		}
		return checkAndSetMapBlankValue(parentMap, currentKey, value, index, p.getParamName())
	} else if parentArr, ok := (*parentItem).([]interface{}); ok {
		if index > len(parentArr) {
			return fmt.Errorf(util.GetMessage(util.MSG_PARAM_FAILED_INDEX_OUT_RANGE_ERROR))
		}
		return checkAndSetArrBlankValue(&parentArr, value, index, p.getParamName())
	}
	return errors.New(util.GetMessageWithOneParam(util.MSG_PARAM_UNKNOW_TYPE_ERROR, p.getParamName()))
}

func getTotalMatchKeyFromKeys(sliceKeys, paramKey []string) string {
	sliceLen := len(sliceKeys)
	tempKey := sliceKeys[sliceLen-1]
	if util.IsDigits(tempKey) && len(paramKey) >= sliceLen && paramKey[sliceLen-1] == util.ParamArray {
		tempKey = sliceKeys[sliceLen-2]
	}
	return tempKey
}

func setObjectParamValue(paramKey string, paramValue *meta.InputParamValue, upItem map[string]interface{}) {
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
func parseArrayLike(parentItem map[string]interface{}, p *tMatchBodyParser, index int, currentKey string) error {
	if err := IsArrayValueValid(p.apiParam, parentItem[currentKey].([]interface{}), index, p.getParamName()); err != nil {
		return err
	}
	paramType := getArrayParamType(p.apiParam.ParamType)
	upItemMap := map[string]interface{}{currentKey: p.paramValue.Value}
	if paramFunc, ok := parseParamKeyAndValue[paramType]; ok {
		err := paramFunc(upItemMap, currentKey, p.getParamName(), p.paramValue, p.apiParam)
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
func parseSliceArrayLike(parentArr *[]interface{}, p *tMatchBodyParser, index int, currentKey string) error {
	if err := IsArrayValueValid(p.apiParam, *parentArr, index, p.getParamName()); err != nil {
		return err
	}
	paramType := getArrayParamType(p.apiParam.ParamType)
	currentMap := map[string]interface{}{currentKey: p.paramValue.Value}
	if paramFunc, ok := parseParamKeyAndValue[paramType]; ok {
		err := paramFunc(currentMap, currentKey, p.getParamName(), p.paramValue, p.apiParam)
		if err != nil {
			return err
		}
	}
	(*parentArr)[index-1] = currentMap[currentKey]
	return nil
}

// 构建“部分匹配”参数的body值
func setBodyParamValue(bp bodyParser, bodyMap map[string]interface{}) (err error) {
	objName := util.NullString
	var parentItem interface{}
	var childItem interface{}
	var bridgeItem []interface{}
	var index int
	if bodyMap == nil {
		util.CLIDebug("BodyMap is null.")
		return util.CliTagError(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR))
	}
	bp.setParamNameSplit()
	childItem = bodyMap
	parentItem = bodyMap
	inputSplit := bp.getInputSplit()
	inputSplitLen := len(inputSplit)
	for i := 0; i < inputSplitLen; i++ {
		objName += inputSplit[i] + util.Separator
		if bp.currentIsDigits(i) {
			if index, err = handleArrayWhenSetParam(&childItem, &parentItem, &bridgeItem, inputSplit, i); err != nil {
				return err
			}
			if i != inputSplitLen-1 {
				parentItem = childItem
			}
			continue
		}
		parentItem = childItem
		val, ok := childItem.(map[string]interface{})
		if !ok {
			if index, err = handleArrayWhenSetParam(&childItem, &parentItem, &bridgeItem, inputSplit, i); err != nil {
				return err
			}
			continue
		}
		if childItem = val[inputSplit[i]]; childItem == nil {
			index = bp.resetIndex(index)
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

// 使用原始的body体，通过cli层级关系 填充json，然后删除空白的参数
func buildBodyInner(bodyParams meta.InputParams, sortedBodyParams []string, bodyMap map[string]interface{}, paramLib []meta.InnerParam) (interface{}, error) {
	var validBody interface{}
	var match meta.InnerParam
	var err error
	for _, name := range sortedBodyParams {
		// 获取参数的参数名
		value, ok := bodyParams[name]
		if !ok {
			continue
		}
		if model.IsPartialMatch(value.MatchType) {
			bp := &pMatchBodyParser{paramKey: addBodyPrefix(name), paramValue: value}
			if err = setBodyParamValue(bp, bodyMap); err != nil {
				return nil, err
			}
			continue
		}
		match, err = getInnerParam(paramLib, name)
		if err != nil {
			return nil, util.UseTagError(err)
		}
		bp := &tMatchBodyParser{paramKey: addBodyPrefix(name), paramValue: value, apiParam: match}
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
func buildBlankValue(paramValue *meta.InputParamValue) simplifyValue {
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
		realIndex := index - 1
		if realIndex == -1 {
			parentMap[currentKey] = value
		} else {
			(parentMap[currentKey].([]interface{}))[realIndex] = value
		}
	}
	return nil
}

// 遇到数字表示当前项目为数组,构造数组对象处理;bridgeItem用于关联父子数组的关系,不可删除
func handleArrayWhenSetParam(childItem, parentItem *interface{}, bridgeItem *[]interface{}, splitKeys []string, idx int) (int, error) {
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
		if parentMap, ok := (*parentItem).(map[string]interface{}); ok {
			childArr = append(childArr, newItem)
			parentMap[splitKeys[idx-1]] = childArr
		} else if _, ok := (*parentItem).([]interface{}); ok {
			childArr = append(childArr, newItem)
			*parentItem = childArr
			if preItemLen := len(*bridgeItem); preItemLen > 0 {
				(*bridgeItem)[preItemLen-1] = *parentItem
			}
		} else {
			return 0, util.CliTagError(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR))
		}
	}
	*bridgeItem = childArr[:len(childArr)-1]
	*childItem = childArr[currentIdx-1]
	return currentIdx, nil
}
