// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package cli

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"strconv"
	"strings"
	"testing"
)

func TestCheckAndSetValue_Map(t *testing.T) {
	params := []string{"--external_fields.paramJson={\"id\":\"123\",\"name\":\"123\"}",
		"--external_fields.timestamps=7", "--external_fields.id=\"home\""}
	var upItem interface{}
	upItemMap := map[string]interface{}{"body": map[string]interface{}{"external_fields": map[string]interface{}{}}}
	apiParam := meta.InnerParam{ParamName: "external_fields." + util.ParamObject, Required: false,
		Position: model.ParamPositionBody, ParamType: "object", Usage: "根据用户自定义数据类型,填入相应的数值。"}
	bp := &matchBodyParser{}
	var ok bool
	for index := 0; index < len(params); index++ {
		inputKey, inputValue := model.GetParamDetail(params[index])
		bp.paramValue = &meta.InputParam{Value: inputValue, HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: meta.TotalMatched}
		bp.paramKey = addBodyPrefix(inputKey)
		bp.setParamNameSplit()
		upItem, ok = upItemMap["body"].(map[string]interface{})["external_fields"].(map[string]interface{})
		if !ok {
			return
		}
		err := bp.checkAndSetValue(&(upItem), 0, getTotalMatchKeyFromKeysForTest(bp.inputSpt, bp.apiParamSpt))
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.NotNil(t, upItem.(map[string]interface{})[strings.TrimPrefix(inputKey, "external_fields.")])
	}
	assert.Equal(t, "123", upItemMap["body"].(map[string]interface{})["external_fields"].(map[string]interface{})["paramJson"].(map[string]interface{})["id"])

	bp.paramValue.MatchedApiParam.ParamType = util.ParamTypeNonFlag + string(model.StringType)
	bp.paramKey = addBodyPrefix("external_fields.testKey")
	bp.paramValue.Value = "testValue"
	bp.setParamNameSplit()
	upItem, ok = upItemMap["body"].(map[string]interface{})["external_fields"].(map[string]interface{})
	if !ok {
		return
	}
	err := bp.checkAndSetValue(&upItem, 0, getTotalMatchKeyFromKeysForTest(bp.inputSpt, bp.apiParamSpt))
	assert.Nil(t, err)
	assert.NotNil(t, upItem.(map[string]interface{})["testKey"])
	upItem = "test"
	err = bp.checkAndSetValue(&upItem, 0, getTotalMatchKeyFromKeysForTest(bp.inputSpt, bp.apiParamSpt))
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR, "external_fields.testKey", bp.paramValue.MatchedApiParam.ParamType))
}

func getTotalMatchKeyFromKeysForTest(sliceKeys, paramKey []string) string {
	sliceLen := len(sliceKeys)
	tempKey := sliceKeys[sliceLen-1]
	if util.IsDigits(tempKey) && len(paramKey) >= sliceLen && paramKey[sliceLen-1] == util.ParamArray {
		tempKey = sliceKeys[sliceLen-2]
	}
	return tempKey
}

func TestCheckAndSetValue_Array(t *testing.T) {
	var upItem interface{}
	params := []string{"--1.1=test01", "--1.2=test02", "--1.3=数组嵌套测试01", "--2.1=数组嵌套测试02"}
	upItemArray := []interface{}{
		[]interface{}{util.NullString, util.NullString, util.NullString},
		[]interface{}{util.NullString}}
	apiParam := meta.InnerParam{ParamName: util.ParamArray + util.Separator + util.ParamArray, Required: false,
		Position: model.ParamPositionBody, ParamType: "array<array<string>>", Usage: "数组嵌套参数类型。"}
	bp := &matchBodyParser{}
	var lastIndex int
	var currentIndex int
	var lastKey string
	var err error
	for index := 0; index < len(params); index++ {
		input := params[index]
		inputKey, inputValue := model.GetParamDetail(input)
		bp.paramKey = addBodyPrefix(inputKey)
		bp.paramValue = &meta.InputParam{Value: inputValue, HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: meta.TotalMatched}
		bp.setParamNameSplit()
		lastKey = getTotalMatchKeyFromKeysForTest(bp.inputSpt, bp.apiParamSpt)
		lastIndex, err = strconv.Atoi(lastKey)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		if upItemArray != nil {
			upItem = upItemArray[lastIndex-1]
		}
		currentIndex, err = strconv.Atoi(bp.inputSpt[len(bp.inputSpt)-1])
		assert.Nil(t, err)
		if err != nil {
			return
		}
		err = bp.checkAndSetValue(&upItem, currentIndex, lastKey)
		assert.Nil(t, err)
		if err != nil {
			return
		}
	}
	assert.Equal(t, "test01", upItemArray[0].([]interface{})[0])
	assert.Equal(t, "test02", upItemArray[0].([]interface{})[1])
	assert.Equal(t, "数组嵌套测试01", upItemArray[0].([]interface{})[2])
	assert.Equal(t, "数组嵌套测试02", upItemArray[1].([]interface{})[0])
}

func TestSetObjectParamValue(t *testing.T) {
	var aa interface{}
	value := &meta.InputParam{
		Value:     "[\"test\"]",
		IsEncrypt: false,
	}
	upItem := map[string]interface{}{
		"testSetObjectParamValue": aa,
	}
	setObjectParamValue("testSetObjectParamValue", value, upItem)
	assert.EqualValues(t, []interface{}{"test"}, upItem["testSetObjectParamValue"])

	value = &meta.InputParam{
		Value:     "{\"testKey\":\"testValue\"}",
		IsEncrypt: false,
	}
	setObjectParamValue("testSetObjectParamValue", value, upItem)
	actual := map[string]interface{}{
		"testKey": "testValue",
	}
	assert.EqualValues(t, actual, upItem["testSetObjectParamValue"])

	value = &meta.InputParam{
		Value:     "123",
		IsEncrypt: false,
	}
	setObjectParamValue("testSetObjectParamValue", value, upItem)
	assert.EqualValues(t, 123, upItem["testSetObjectParamValue"])

	value = &meta.InputParam{
		Value:     "testB",
		IsEncrypt: false,
	}
	setObjectParamValue("testSetObjectParamValue", value, upItem)
	assert.EqualValues(t, "testB", upItem["testSetObjectParamValue"])

	mode := util.DryRunMode
	util.DryRunMode = true
	value = &meta.InputParam{
		Value:     "test",
		IsEncrypt: true,
	}
	setObjectParamValue("testSetObjectParamValue", value, upItem)
	assert.EqualValues(t, util.AnonymousString, upItem["testSetObjectParamValue"])
	util.DryRunMode = mode
}

func TestParseSliceArrayLike(t *testing.T) {
	item := &[]interface{}{util.NullString}
	apiParam := meta.InnerParam{ParamName: "test." + util.ParamArray, ParamType: "array<string>", MinItems: 1, MaxItems: 2}
	bp := &matchBodyParser{paramValue: &meta.InputParam{Value: "test1", HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: meta.TotalMatched}, paramKey: "test.1"}
	err := parseSliceArrayLike(item, bp, 1, "1")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, *item, 1)
	assert.Equal(t, "test1", (*item)[0])
	bp.paramValue.Value = "test1"
	err = parseSliceArrayLike(item, bp, 2, "1")
	assert.NotNil(t, err)
	*item = append(*item, util.NullString)
	bp.paramValue.Value = "test2"
	err = parseSliceArrayLike(item, bp, 2, "1")
	assert.Nil(t, err)
	if err == nil {
		assert.Len(t, *item, 2)
		assert.Equal(t, "test2", (*item)[1])
	}
}

func TestParseArrayLike(t *testing.T) {
	upItem := make(map[string]interface{}, 2)
	upItem["testKey"] = []interface{}{"test1", "test2"}
	apiParam := meta.InnerParam{ParamName: "testKey" + util.Separator + util.ParamArray, MinItems: 1, MaxItems: 2, ParamType: "array<string>"}
	p := &matchBodyParser{paramValue: &meta.InputParam{Value: "test", HasParsed: true, MatchedApiType: meta.TotalMatched, MatchedApiParam: apiParam}, paramKey: "testKey.1"}
	err := parseArrayLike(upItem, p, 2, "testKey")
	assert.Nil(t, err)
	assert.Equal(t, "test", upItem["testKey"].([]interface{})[1].(string))
	p.paramValue.Value = "testValue"
	err = parseArrayLike(upItem, p, 1, "testKey")
	assert.Nil(t, err)
	assert.Equal(t, "testValue", upItem["testKey"].([]interface{})[0].(string))
	upItem["testKey"] = []interface{}{"test1", "test2", util.NullString}
	p.paramValue.Value = "test3"
	err = parseArrayLike(upItem, p, 3, "testKey")
	assert.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, p.paramKey, strconv.FormatFloat(p.paramValue.MatchedApiParam.MinItems, 'f', -1, 64), strconv.FormatFloat(p.paramValue.MatchedApiParam.MaxItems, 'f', -1, 64)))

	p.paramValue.MatchedApiParam = meta.InnerParam{MinItems: 1, MaxItems: 2, Minimum: 1, Maximum: 5, ParamType: "array<integer>"}
	upItem["testKey"] = []interface{}{1, 2}
	p.paramValue.Value = "3"
	err = parseArrayLike(upItem, p, 2, "testKey")
	assert.Nil(t, err)
	assert.Equal(t, 3, upItem["testKey"].([]interface{})[1].(int))

	p.paramValue.Value = "4.2"
	err = parseArrayLike(upItem, p, 2, "testKey")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, p.paramValue.MatchedApiParam.ParamType, p.paramKey))
}

func TestIsArrayValueValid(t *testing.T) {
	upItem := make(map[string]interface{}, 2)
	upItem["testKey"] = []interface{}{"test1", "test2"}
	tmpParam := meta.InnerParam{ParamType: "array<string>"}
	err := IsArrayValueValid(tmpParam, upItem["testKey"].([]interface{}), 1, "testKey")
	assert.Nil(t, err)
	tmpParam.MinItems = 1
	tmpParam.MaxItems = 2
	err = IsArrayValueValid(tmpParam, upItem["testKey"].([]interface{}), 1, "testKey")
	assert.Nil(t, err)
	upItem["testKey"] = []interface{}{"test1", "test2", "test3"}
	err = IsArrayValueValid(tmpParam, upItem["testKey"].([]interface{}), 3, "testKey")
	assert.NotNil(t, err)
}

func TestGetArrayParamType(t *testing.T) {
	paramType := getArrayParamType("string")
	assert.Equal(t, "string", paramType)

	paramType = getArrayParamType("array")
	assert.Equal(t, "array", paramType)

	paramType = getArrayParamType("array<string>")
	assert.Equal(t, "string", paramType)

	paramType = getArrayParamType("array<array<string>>")
	assert.Equal(t, "string", paramType)
}

func TestSetBodyParamValue_map_nameContainsDot(t *testing.T) {
	testApiParam := meta.InnerParam{ParamName: "aa.bb.cc.dd/ee", ParamType: string(model.StringType), Position: model.ParamPositionBody}
	testInputParam := &meta.InputParam{Value: "test", HasParsed: true, MatchedApiType: meta.TotalMatched, MatchedApiParam: testApiParam}
	bp := &matchBodyParser{paramKey: addBodyPrefix(testApiParam.ParamName), paramValue: testInputParam}
	bodyMap := map[string]interface{}{
		"body": map[string]interface{}{"aa": map[string]interface{}{"bb": map[string]interface{}{"dd.cc/ee": util.NullString}}}}
	err := setBodyParamValue(bp, bodyMap)
	assert.NotNil(t, err)
	if err != nil {
		util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_GET_OBJ_BY_META_FAILED_ERROR, bp.getParamName(), "aa.bb.cc")))
	}
	bodyMap = map[string]interface{}{
		"body": map[string]interface{}{"aa": map[string]interface{}{"bb": map[string]interface{}{"cc.dd/ee": util.NullString}}}}
	err = setBodyParamValue(bp, bodyMap)
	assert.Nil(t, err)
}

func TestSetBodyParamValue_map_nameContainsCustom(t *testing.T) {
	testApiParam := meta.InnerParam{ParamName: "aa.{*}", ParamType: string(model.StringType), Position: model.ParamPositionBody}
	testInputParam := &meta.InputParam{Value: "test", HasParsed: true, MatchedApiType: meta.TotalMatched, MatchedApiParam: testApiParam}
	bp := &matchBodyParser{paramKey: addBodyPrefix("aa.bb/cc"), paramValue: testInputParam}
	bodyMap := map[string]interface{}{"body": map[string]interface{}{"aa": map[string]interface{}{util.NullString: util.NullString}}}
	err := setBodyParamValue(bp, bodyMap)
	assert.Nil(t, err)
	newBodyMap := map[string]interface{}{"body": map[string]interface{}{"aa": map[string]interface{}{util.NullString: util.NullString, "bb/cc": "test"}}}
	assert.EqualValues(t, newBodyMap, bodyMap)

	bp = &matchBodyParser{paramKey: addBodyPrefix("aa.1"), paramValue: testInputParam}
	bodyMap = map[string]interface{}{"body": map[string]interface{}{"aa": map[string]interface{}{util.NullString: util.NullString}}}
	err = setBodyParamValue(bp, bodyMap)
	assert.Nil(t, err)
	newBodyMap = map[string]interface{}{"body": map[string]interface{}{"aa": map[string]interface{}{util.NullString: util.NullString, "1": "test"}}}
	assert.EqualValues(t, newBodyMap, bodyMap)
}

func TestSetBodyParamValue_array(t *testing.T) {
	testApiParam := meta.InnerParam{ParamName: "aa.[N]", ParamType: string(model.ArrayStringType), Position: model.ParamPositionBody}
	testInputParam := &meta.InputParam{Value: "test", HasParsed: true, MatchedApiType: meta.TotalMatched, MatchedApiParam: testApiParam}
	bp := &matchBodyParser{paramKey: addBodyPrefix("aa.1"), paramValue: testInputParam}
	bodyMap := map[string]interface{}{"body": map[string]interface{}{"aa": []interface{}{util.NullString}}}
	err := setBodyParamValue(bp, bodyMap)
	assert.Nil(t, err)
	newBodyMap := map[string]interface{}{"body": map[string]interface{}{"aa": []interface{}{"test", util.NullString}}}
	assert.EqualValues(t, newBodyMap, bodyMap)

	testApiParam = meta.InnerParam{ParamName: "aa.[N].[N]", ParamType: "array<array<string>>", Position: model.ParamPositionBody}
	testInputParam.MatchedApiParam = testApiParam
	bp = &matchBodyParser{paramKey: addBodyPrefix("aa.2.1"), paramValue: testInputParam}
	bodyMap = map[string]interface{}{"body": map[string]interface{}{"aa": []interface{}{
		[]interface{}{util.NullString},
		[]interface{}{util.NullString}}}}
	err = setBodyParamValue(bp, bodyMap)
	assert.Nil(t, err)
	newBodyMap = map[string]interface{}{"body": map[string]interface{}{"aa": []interface{}{
		[]interface{}{util.NullString},
		[]interface{}{"test", util.NullString},
		[]interface{}{util.NullString}}}}
	assert.EqualValues(t, newBodyMap, bodyMap)
}

func TestSetBodyParamValue_bodyMapIsNil(t *testing.T) {
	testApiParam := meta.InnerParam{ParamName: "aa.bb", ParamType: string(model.StringType), Position: model.ParamPositionBody}
	testInputParam := &meta.InputParam{Value: "test", HasParsed: true, MatchedApiType: meta.TotalMatched, MatchedApiParam: testApiParam}
	bp := &matchBodyParser{paramKey: addBodyPrefix("aa.bb"), paramValue: testInputParam}
	var bodyMap map[string]interface{}
	err := setBodyParamValue(bp, bodyMap)
	assert.NotNil(t, err)
	if err != nil {
		util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_META_BODY_MAP_IS_EMPTY_ERROR)))
	}
}

func TestParseBodyMapWhenKeyNotExist(t *testing.T) {
	inputSplit := []string{"body", "aa", "bb", "cc", "dd/ee"}
	bodyMap := map[string]interface{}{"cc.dd/ee": util.NullString}
	childItem, currentKey, i := getBodyValueWhenKeyNotExist(bodyMap, inputSplit, 3)
	assert.Equal(t, 4, i)
	assert.Equal(t, "cc.dd/ee", currentKey)
	assert.Equal(t, util.NullString, childItem)
	bodyMap = map[string]interface{}{"ff": util.NullString}
	childItem, currentKey, i = getBodyValueWhenKeyNotExist(bodyMap, inputSplit, 3)
	assert.Equal(t, 3, i)
	assert.Equal(t, "cc", currentKey)
	assert.Nil(t, childItem)
	inputSplit = []string{"body", "aa"}
	bodyMap = map[string]interface{}{util.NullString: util.NullString}
	childItem, currentKey, i = getBodyValueWhenKeyNotExist(bodyMap, inputSplit, 1)
	assert.Equal(t, 1, i)
	assert.Equal(t, "aa", currentKey)
	assert.Equal(t, util.NullString, childItem)
}
