// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package cli

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
	"strconv"
	"strings"
	"testing"
)

func TestCheckAndSetValueForTotalMatched_Map_ObjectType(t *testing.T) {
	params := []string{`--external_fields.paramJson={"id":"123","name":"test"}`, "--external_fields.timestamps=7", `--external_fields.id="home"`}
	var upItem interface{}
	upItemMap := map[string]interface{}{"body": map[string]interface{}{"external_fields": map[string]interface{}{util.NullString: util.EmptyMap}}}
	apiParam := common.InnerParam{ParamName: "external_fields." + util.ParamObject, Required: false,
		Position: model.ParamPositionBody, ParamType: "object", Usage: "根据用户自定义数据类型,填入相应的数值。"}
	mbp := &matchBodyParser{}
	var ok bool
	for _, param := range params {
		inputKey, inputValue := model.GetParamDetail(param)
		mbp.paramValue = &common.InputParam{Value: inputValue, HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: common.TotalMatched}
		mbp.paramKey = inputKey
		mbp.setParamNameSplit()
		upItem, ok = upItemMap["body"].(map[string]interface{})["external_fields"].(map[string]interface{})
		if !ok {
			return
		}
		err := mbp.checkAndSetValueForTotalMatched(&(upItem), 0, getTotalMatchKeyFromKeysForTest(mbp.inputSpt, mbp.apiParamSpt))
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.NotNil(t, upItem.(map[string]interface{})[strings.TrimPrefix(inputKey, "external_fields.")])
	}
	except := map[string]interface{}{
		"body": map[string]interface{}{
			"external_fields": map[string]interface{}{util.NullString: "{}",
				"paramJson":  wrapper{value: map[string]interface{}{"id": "123", "name": "test"}},
				"timestamps": wrapper{value: float64(7)},
				"id":         wrapper{value: "home"}}}}
	assert.Equal(t, except, upItemMap)

	upItem = "test"
	err := mbp.checkAndSetValueForTotalMatched(&upItem, 0, getTotalMatchKeyFromKeysForTest(mbp.inputSpt, mbp.apiParamSpt))
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR, "external_fields.id", mbp.paramValue.MatchedApiParam.ParamType))
}

func TestCheckAndSetValueForTotalMatched_Map_BaseType(t *testing.T) {
	upItemMap := map[string]interface{}{"body": map[string]interface{}{"external_fields": map[string]interface{}{util.NullString: false}}}
	apiParam := common.InnerParam{ParamName: "external_fields." + util.ParamObject, Required: false,
		Position: model.ParamPositionBody, ParamType: string(model.BooleanType), Usage: "根据用户自定义数据类型,填入相应的数值。"}
	mbp := &matchBodyParser{paramKey: "external_fields.testKey",
		paramValue: &common.InputParam{Value: util.FalseStr, HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: common.TotalMatched}}
	mbp.setParamNameSplit()
	var upItem interface{}
	var ok bool
	upItem, ok = upItemMap["body"].(map[string]interface{})["external_fields"].(map[string]interface{})
	if !ok {
		return
	}
	err := mbp.checkAndSetValueForTotalMatched(&upItem, 0, getTotalMatchKeyFromKeysForTest(mbp.inputSpt, mbp.apiParamSpt))
	assert.Nil(t, err)
	except := map[string]interface{}{"body": map[string]interface{}{"external_fields": map[string]interface{}{util.NullString: false, "testKey": wrapper{value: false}}}}
	assert.Equal(t, except, upItemMap)
}

func TestCheckAndSetValueForTotalMatched_Map_NonSpecifyType(t *testing.T) {
	upItemMap := map[string]interface{}{"body": map[string]interface{}{"external_fields": map[string]interface{}{util.NullString: util.NullString}}}
	apiParam := common.InnerParam{ParamName: "external_fields." + util.ParamObject, Required: false,
		Position: model.ParamPositionBody, ParamType: util.ParamTypeNonFlag + string(model.BooleanType), Usage: "根据用户自定义数据类型,填入相应的数值。"}
	mbp := &matchBodyParser{paramKey: "external_fields.testKey",
		paramValue: &common.InputParam{Value: "testValue", HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: common.TotalMatched}}
	mbp.setParamNameSplit()
	var upItem interface{}
	var ok bool
	upItem, ok = upItemMap["body"].(map[string]interface{})["external_fields"].(map[string]interface{})
	if !ok {
		return
	}
	err := mbp.checkAndSetValueForTotalMatched(&upItem, 0, getTotalMatchKeyFromKeysForTest(mbp.inputSpt, mbp.apiParamSpt))
	assert.Nil(t, err)
	except := map[string]interface{}{"body": map[string]interface{}{"external_fields": map[string]interface{}{util.NullString: util.NullString, "testKey": wrapper{value: "testValue"}}}}
	assert.Equal(t, except, upItemMap)
}

func TestCheckAndSetValueForTotalMatched_Array_ItemType(t *testing.T) {
	upItemMap := map[string]interface{}{"body": map[string]interface{}{"external_fields": []interface{}{util.NullString}}}
	apiParam := common.InnerParam{ParamName: "external_fields." + util.ParamArray, Required: false,
		Position: model.ParamPositionBody, ParamType: string(model.ArrayStringType), Usage: "根据用户自定义数据类型,填入相应的数值。"}
	mbp := &matchBodyParser{paramKey: "external_fields.1",
		paramValue: &common.InputParam{Value: "testValue", HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: common.TotalMatched}}
	mbp.setParamNameSplit()
	var upItem interface{}
	var ok bool
	upItem, ok = upItemMap["body"].(map[string]interface{})["external_fields"].([]interface{})
	if !ok {
		return
	}
	err := mbp.checkAndSetValueForTotalMatched(&upItem, 1, getTotalMatchKeyFromKeysForTest(mbp.inputSpt, mbp.apiParamSpt))
	assert.Nil(t, err)
	except := map[string]interface{}{"body": map[string]interface{}{"external_fields": []interface{}{wrapper{value: "testValue"}}}}
	assert.Equal(t, except, upItemMap)
}

func TestCheckAndSetValueForPartialMatched_EmptyArray(t *testing.T) {
	upItemMap := map[string]interface{}{"body": map[string]interface{}{"external_fields": []interface{}{[]interface{}{util.NullString}, []interface{}{util.NullString}}}}
	apiParam := common.InnerParam{ParamName: "external_fields" + util.ParamArray, Required: false,
		Position: model.ParamPositionBody, ParamType: "array<array<string>>", Usage: "根据用户自定义数据类型,填入相应的数值。"}
	mbp := &matchBodyParser{paramKey: "external_fields.1",
		paramValue: &common.InputParam{Value: util.EmptyArray, HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: common.PartialMatched}}
	mbp.setParamNameSplit()
	var upItem interface{}
	var ok bool
	upItem, ok = upItemMap["body"].(map[string]interface{})["external_fields"].([]interface{})
	if !ok {
		return
	}
	err := mbp.checkAndSetValueForPartialMatched(&upItem, 1, getTotalMatchKeyFromKeysForTest(mbp.inputSpt, mbp.apiParamSpt))
	assert.Nil(t, err)
	except := map[string]interface{}{"body": map[string]interface{}{"external_fields": []interface{}{wrapper{value: []interface{}{}}, []interface{}{util.NullString}}}}
	assert.Equal(t, except, upItemMap)

	err = mbp.checkAndSetValueForPartialMatched(&upItem, 3, getTotalMatchKeyFromKeysForTest(mbp.inputSpt, mbp.apiParamSpt))
	util.EqualError(t, err, util.GetMessage(util.MSG_PARAM_FAILED_INDEX_OUT_RANGE_ERROR))
}

func TestCheckAndSetValueForPartialMatched_EmptyMap(t *testing.T) {
	upItemMap := map[string]interface{}{"body": map[string]interface{}{"external_fields": map[string]interface{}{util.NullString: false}}}
	apiParam := common.InnerParam{ParamName: "external_fields." + util.ParamObject, Required: false,
		Position: model.ParamPositionBody, ParamType: string(model.StringType), Usage: "根据用户自定义数据类型,填入相应的数值。"}
	mbp := &matchBodyParser{paramKey: "external_fields",
		paramValue: &common.InputParam{Value: util.EmptyMap, HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: common.PartialMatched}}
	mbp.setParamNameSplit()
	var upItem interface{}
	var ok bool
	upItem, ok = upItemMap["body"].(map[string]interface{})
	if !ok {
		return
	}
	err := mbp.checkAndSetValueForPartialMatched(&upItem, 0, "external_fields")
	assert.Nil(t, err)
	except := map[string]interface{}{"body": map[string]interface{}{"external_fields": wrapper{value: map[string]interface{}{}}}}
	assert.Equal(t, except, upItemMap)
	upItem = "test"

	err = mbp.checkAndSetValueForPartialMatched(&upItem, 0, "external_fields")
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_UNKNOW_TYPE_ERROR, mbp.getParamKey()))
}

func TestBuildBodyInner(t *testing.T) {
	apiParam := common.InnerParam{ParamName: "test.[N].[N].[N]", Position: resource.TagBody, ParamType: "array<array<array<string>>>", Format: common.CommonFormat}
	apiObjParam := common.InnerParam{ParamName: "ref.{*}.test", Position: resource.TagBody, ParamType: string(model.BooleanType), Format: common.CommonFormat}
	bodyParams := common.InputParams{
		"ref.test.test": &common.InputParam{Value: util.TrueStr, HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiObjParam},
		"test.1.1.1":    &common.InputParam{Value: "first", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam},
		"test.1.2.1":    &common.InputParam{Value: "second", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam},
		"test.1.2.2":    &common.InputParam{Value: "third", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam},
		"test.1.3.1":    &common.InputParam{Value: "fourth", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam},
		"test.2.1.1":    &common.InputParam{Value: "fifth", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam},
		"test.3.1.1":    &common.InputParam{Value: "sixth", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam},
		"test.3.2":      &common.InputParam{Value: util.EmptyArray, HasParsed: true, MatchedApiType: common.PartialMatched, MatchedApiParam: apiParam},
	}
	bodyMap := map[string]interface{}{
		"body": map[string]interface{}{
			"ref":  map[string]interface{}{util.NullString: map[string]interface{}{"test": false}},
			"test": []interface{}{[]interface{}{[]interface{}{util.NullString}}},
			"propertiesInRef": map[string]interface{}{
				"policy": map[string]interface{}{
					"tags": []interface{}{map[string]interface{}{"key": util.NullString, "values": []interface{}{util.NullString}}}}}}}
	sortedBodyParams := []string{"ref.test.test", "test.1.1.1", "test.1.2.1", "test.1.2.2", "test.1.3.1", "test.2.1.1", "test.3.1.1", "test.3.2"}
	bodyInner, err := buildBodyInner(bodyParams, sortedBodyParams, bodyMap)
	assert.Nil(t, err)
	except := map[string]interface{}{
		"body": map[string]interface{}{
			"ref": map[string]interface{}{"test": map[string]interface{}{"test": true}},
			"test": []interface{}{
				[]interface{}{[]interface{}{"first"}, []interface{}{"second", "third"}, []interface{}{"fourth"}},
				[]interface{}{[]interface{}{"fifth"}},
				[]interface{}{[]interface{}{"sixth"}, []interface{}{}}}}}
	assert.EqualValues(t, except, bodyInner)

	sortedBodyParams = append(sortedBodyParams, "test")
	bodyInner, err = buildBodyInner(bodyParams, sortedBodyParams, bodyMap)
	assert.Nil(t, err)
	assert.EqualValues(t, except, bodyInner)

	bodyParams["test"] = &common.InputParam{Value: "second", HasParsed: true, MatchedApiType: common.NotMatched, MatchedApiParam: apiParam}
	bodyInner, err = buildBodyInner(bodyParams, sortedBodyParams, bodyMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, "test")))
	delete(bodyParams, "test")

	bodyParams["ref.test.test"] = &common.InputParam{Value: "second", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiObjParam}
	bodyInner, err = buildBodyInner(bodyParams, sortedBodyParams, bodyMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, apiObjParam.ParamType, "ref.test.test")))
}

func TestCleanupBodyItem(t *testing.T) {
	bodyMap := map[string]interface{}{"body": map[string]interface{}{
		"paths": map[string]interface{}{
			util.NullString: map[string]interface{}{
				util.NullString: map[string]interface{}{
					"schemes": []interface{}{util.NullString}, "security": []interface{}{map[string]interface{}{util.NullString: []interface{}{util.NullString}}}, "control": []interface{}{util.NullString}}},
			"rrr": wrapper{value: map[string]interface{}{}},
			"aaa": map[string]interface{}{
				util.NullString: map[string]interface{}{
					"parameters": []interface{}{map[string]interface{}{"address": util.NullString, "bandwidth": util.NullString, "enable": util.NullString, "id": util.NullString}},
					"responses":  map[string]interface{}{util.NullString: map[string]interface{}{"aa": util.NullString, "bb": util.NullString, "cc": util.NullString, "dd": util.NullString}}},
				"bbb": map[string]interface{}{
					"parameters": []interface{}{
						wrapper{value: map[string]interface{}{}},
						map[string]interface{}{"intValue": wrapper{value: 0}, "boolValue": wrapper{value: false}, "floatValue": wrapper{value: 0.0}, "stringValue": wrapper{value: util.NullString}},
						wrapper{value: map[string]interface{}{}},
						wrapper{value: map[string]interface{}{}},
						map[string]interface{}{"ee": util.NullString, "ff": util.NullString, "gg": util.NullString, "hh": util.NullString}},
					"responses": map[string]interface{}{
						util.NullString: map[string]interface{}{"address": util.NullString},
						"c":             map[string]interface{}{"key": wrapper{value: "1111"}},
						"d":             map[string]interface{}{"key": wrapper{value: false}}},
					"schemes": []interface{}{wrapper{value: "e"}, wrapper{value: "f"}, util.NullString},
					"security": []interface{}{
						map[string]interface{}{util.NullString: []interface{}{util.NullString}, "11": wrapper{value: []interface{}{}}, "13": []interface{}{wrapper{value: "o"}, util.NullString}, "12": []interface{}{wrapper{value: "y"}, wrapper{value: "u"}, wrapper{value: util.NullString}, util.NullString}},
						map[string]interface{}{util.NullString: []interface{}{util.NullString}, "21": wrapper{value: []interface{}{}}},
						map[string]interface{}{util.NullString: []interface{}{util.NullString}, "31": wrapper{value: []interface{}{}}},
						map[string]interface{}{util.NullString: []interface{}{util.NullString}, "41": []interface{}{wrapper{value: "l"}, util.NullString}},
						map[string]interface{}{util.NullString: []interface{}{util.NullString}, "51": wrapper{value: []interface{}{}}},
						map[string]interface{}{util.NullString: []interface{}{util.NullString}}},
					"control": []interface{}{wrapper{value: "control1"}, wrapper{value: "control2"}, util.NullString}}},
			"test1": wrapper{value: map[string]interface{}{}}, "test2": wrapper{value: map[string]interface{}{}}}}}
	except := map[string]interface{}{"body": map[string]interface{}{
		"paths": map[string]interface{}{"rrr": map[string]interface{}{},
			"aaa": map[string]interface{}{"bbb": map[string]interface{}{
				"parameters": []interface{}{map[string]interface{}{},
					map[string]interface{}{"boolValue": false, "floatValue": float64(0), "intValue": 0, "stringValue": util.NullString}, map[string]interface{}{}, map[string]interface{}{}},
				"responses": map[string]interface{}{"c": map[string]interface{}{"key": "1111"}, "d": map[string]interface{}{"key": false}},
				"schemes":   []interface{}{"e", "f"},
				"security": []interface{}{
					map[string]interface{}{"11": []interface{}{}, "13": []interface{}{"o"}, "12": []interface{}{"y", "u", ""}},
					map[string]interface{}{"21": []interface{}{}}, map[string]interface{}{"31": []interface{}{}},
					map[string]interface{}{"41": []interface{}{"l"}}, map[string]interface{}{"51": []interface{}{}}},
				"control": []interface{}{"control1", "control2"}}},
			"test1": map[string]interface{}{}, "test2": map[string]interface{}{}}}}
	assert.EqualValues(t, except, cleanupBodyItem(bodyMap))
}

func TestCheckAndSetArrBlankValue(t *testing.T) {
	parentArr := []interface{}{[]interface{}{util.NullString}}
	mbp := &matchBodyParser{paramKey: "test", paramValue: &common.InputParam{Value: "testValue", HasParsed: true}}
	err := checkAndSetArrBlankValue(&parentArr, mbp, 1)
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, string(model.ArrayType), "test"))

	mbp.paramValue.Value = util.EmptyArray
	err = checkAndSetArrBlankValue(&parentArr, mbp, 1)
	assert.Nil(t, err)
	except := []interface{}{wrapper{value: []interface{}{}}}
	assert.Equal(t, except, parentArr)

	parentArr = []interface{}{map[string]interface{}{util.NullString: util.NullString}}
	err = checkAndSetArrBlankValue(&parentArr, mbp, 1)
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, string(model.MapParamType), "test"))

	mbp.paramValue.Value = util.EmptyMap
	err = checkAndSetArrBlankValue(&parentArr, mbp, 1)
	assert.Nil(t, err)
	except = []interface{}{wrapper{value: map[string]interface{}{}}}
	assert.Equal(t, except, parentArr)
}

func TestBodyValueForDryRun(t *testing.T) {
	assert.Equal(t, map[string]interface{}{}, bodyValueForDryRun(map[string]interface{}{}, false))
	util.DryRunMode = true
	assert.Equal(t, util.AnonymousString, bodyValueForDryRun(map[string]interface{}{}, true))
	util.DryRunMode = false
}

func TestBuildTotalMatchedBodyValue(t *testing.T) {
	assert.Equal(t, wrapper{value: []interface{}{}}, buildTotalMatchedBodyValue([]interface{}{}, false))
}

func TestCheckAndSetMapBlankValue(t *testing.T) {
	parentArr := map[string]interface{}{"test": []interface{}{util.NullString}}
	mbp := &matchBodyParser{paramKey: "test", paramValue: &common.InputParam{Value: "testValue", HasParsed: true}}
	err := checkAndSetMapBlankValue(parentArr, mbp, "test")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, string(model.ArrayType), "test"))

	mbp.paramValue.Value = util.EmptyArray
	err = checkAndSetMapBlankValue(parentArr, mbp, "test")
	assert.Nil(t, err)
	except := map[string]interface{}{"test": wrapper{value: []interface{}{}}}
	assert.Equal(t, except, parentArr)

	parentArr = map[string]interface{}{"test": map[string]interface{}{util.NullString: util.NullString}}
	err = checkAndSetMapBlankValue(parentArr, mbp, "test")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, string(model.MapParamType), "test"))

	mbp.paramValue.Value = util.EmptyMap
	err = checkAndSetMapBlankValue(parentArr, mbp, "test")
	assert.Nil(t, err)
	except = map[string]interface{}{"test": wrapper{value: map[string]interface{}{}}}
	assert.Equal(t, except, parentArr)
}

func getTotalMatchKeyFromKeysForTest(sliceKeys, paramKey []string) string {
	sliceLen := len(sliceKeys)
	tempKey := sliceKeys[sliceLen-1]
	if util.IsDigits(tempKey) && len(paramKey) >= sliceLen && paramKey[sliceLen-1] == util.ParamArray {
		tempKey = sliceKeys[sliceLen-2]
	}
	return tempKey
}

func TestCheckAndSetValueForTotalMatched_ArrayInArray(t *testing.T) {
	var upItem interface{}
	params := []string{"--1.1=test01", "--1.2=test02", "--1.3=数组嵌套测试01", "--2.1=数组嵌套测试02"}
	upItemArray := []interface{}{[]interface{}{util.NullString, util.NullString, util.NullString, util.NullString},
		[]interface{}{util.NullString, util.NullString}}
	apiParam := common.InnerParam{ParamName: util.ParamArray + util.Separator + util.ParamArray, Required: false,
		Position: model.ParamPositionBody, ParamType: "array<array<string>>", Usage: "数组嵌套参数类型。"}
	bp := &matchBodyParser{}
	var lastIndex int
	var currentIndex int
	var lastKey string
	var err error
	for _, input := range params {
		inputKey, inputValue := model.GetParamDetail(input)
		bp.paramKey = inputKey
		bp.paramValue = &common.InputParam{Value: inputValue, HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: common.TotalMatched}
		bp.setParamNameSplit()
		lastKey = getTotalMatchKeyFromKeysForTest(bp.inputSpt, bp.apiParamSpt)
		lastIndex, err = strconv.Atoi(lastKey)
		assert.Nil(t, err)
		if err != nil {
			return
		}
		upItem = upItemArray[lastIndex-1]
		currentIndex, err = strconv.Atoi(bp.inputSpt[len(bp.inputSpt)-1])
		assert.Nil(t, err)
		if err != nil {
			return
		}
		err = bp.checkAndSetValueForTotalMatched(&upItem, currentIndex, lastKey)
		assert.Nil(t, err)
		if err != nil {
			return
		}
	}
	except := []interface{}{
		[]interface{}{wrapper{value: "test01"}, wrapper{value: "test02"}, wrapper{value: "数组嵌套测试01"}, util.NullString},
		[]interface{}{wrapper{value: "数组嵌套测试02"}, util.NullString}}
	assert.EqualValues(t, except, upItemArray)
}

func TestSetObjectParamValue(t *testing.T) {
	var aa interface{}
	value := &common.InputParam{
		Value:     `["test"]`,
		IsEncrypt: false,
	}
	upItem := map[string]interface{}{
		"testSetObjectParamValue": aa,
	}
	setObjectParamValue("testSetObjectParamValue", value, upItem)
	assert.Equal(t, wrapper{value: []interface{}{"test"}}, upItem["testSetObjectParamValue"])

	value = &common.InputParam{
		Value:     `{"testKey":"testValue"}`,
		IsEncrypt: false,
	}
	setObjectParamValue("testSetObjectParamValue", value, upItem)
	actual := wrapper{value: map[string]interface{}{
		"testKey": "testValue",
	}}
	assert.EqualValues(t, actual, upItem["testSetObjectParamValue"])

	value = &common.InputParam{
		Value:     "123",
		IsEncrypt: false,
	}
	setObjectParamValue("testSetObjectParamValue", value, upItem)
	assert.Equal(t, wrapper{value: float64(123)}, upItem["testSetObjectParamValue"])

	value = &common.InputParam{
		Value:     "testB",
		IsEncrypt: false,
	}
	setObjectParamValue("testSetObjectParamValue", value, upItem)
	assert.Equal(t, wrapper{value: "testB"}, upItem["testSetObjectParamValue"])

	mode := util.DryRunMode
	util.DryRunMode = true
	value = &common.InputParam{
		Value:     "test",
		IsEncrypt: true,
	}
	setObjectParamValue("testSetObjectParamValue", value, upItem)
	assert.Equal(t, wrapper{value: util.AnonymousString}, upItem["testSetObjectParamValue"])
	util.DryRunMode = mode
}

func TestParseSliceArrayLike(t *testing.T) {
	item := &[]interface{}{util.NullString}
	apiParam := common.InnerParam{ParamName: "test." + util.ParamArray, ParamType: string(model.ArrayStringType), MinItems: 1, MaxItems: 2}
	bp := &matchBodyParser{paramValue: &common.InputParam{Value: "test1", HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: common.TotalMatched}, paramKey: "test.1"}
	err := parseSliceArrayLike(item, bp, 1)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, *item, 1)
	assert.Equal(t, wrapper{value: "test1"}, (*item)[0])
	bp.paramValue.Value = "test1"
	err = parseSliceArrayLike(item, bp, 2)
	util.EqualError(t, err, util.GetMessage(util.MSG_PARAM_FAILED_INDEX_OUT_RANGE_ERROR))
	*item = append(*item, util.NullString)
	bp.paramValue.Value = "test2"
	err = parseSliceArrayLike(item, bp, 2)
	assert.Nil(t, err)
	if err == nil {
		assert.Len(t, *item, 2)
		assert.Equal(t, wrapper{value: "test2"}, (*item)[1])
	}
}

func TestIsArrayIndexValid(t *testing.T) {
	upItem := make(map[string]interface{}, 2)
	upItem["testKey"] = []interface{}{"test1", "test2"}
	tmpParam := common.InnerParam{ParamType: string(model.ArrayStringType)}
	err := IsArrayIndexValid(tmpParam, upItem["testKey"].([]interface{}), 1, "testKey")
	assert.Nil(t, err)
	tmpParam.MinItems = 1
	tmpParam.MaxItems = 2
	err = IsArrayIndexValid(tmpParam, upItem["testKey"].([]interface{}), 1, "testKey")
	assert.Nil(t, err)
	upItem["testKey"] = []interface{}{"test1", "test2", "test3"}
	err = IsArrayIndexValid(tmpParam, upItem["testKey"].([]interface{}), 3, "testKey")
	util.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, "testKey", "1", "2"))
}

func TestSetBodyParamValue_map_nameContainsDot(t *testing.T) {
	testApiParam := common.InnerParam{ParamName: "aa.bb.cc.dd/ee", ParamType: string(model.StringType), Position: model.ParamPositionBody}
	testInputParam := &common.InputParam{Value: "test", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: testApiParam}
	bp := &matchBodyParser{paramKey: testApiParam.ParamName, paramValue: testInputParam}
	bodyMap := map[string]interface{}{
		"body": map[string]interface{}{"aa": map[string]interface{}{"bb": map[string]interface{}{"dd.cc/ee": util.NullString}}}}
	err := setBodyParamValue(bp, bodyMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithTwoParam(util.MSG_GET_OBJ_BY_META_FAILED_ERROR, bp.getParamKey(), "aa.bb.cc")))

	bodyMap = map[string]interface{}{
		"body": map[string]interface{}{"aa": map[string]interface{}{"bb": map[string]interface{}{"cc.dd/ee": util.NullString}}}}
	err = setBodyParamValue(bp, bodyMap)
	assert.Nil(t, err)
}

func TestSetBodyParamValue_map_nameContainsCustom(t *testing.T) {
	testApiParam := common.InnerParam{ParamName: "aa.{*}", ParamType: string(model.StringType), Position: model.ParamPositionBody}
	testInputParam := &common.InputParam{Value: "test", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: testApiParam}
	bp := &matchBodyParser{paramKey: "aa.bb/cc", paramValue: testInputParam}
	bodyMap := map[string]interface{}{"body": map[string]interface{}{"aa": map[string]interface{}{util.NullString: util.NullString}}}
	err := setBodyParamValue(bp, bodyMap)
	assert.Nil(t, err)
	except := map[string]interface{}{"body": map[string]interface{}{"aa": map[string]interface{}{util.NullString: util.NullString, "bb/cc": wrapper{value: "test"}}}}
	assert.EqualValues(t, except, bodyMap)

	bp = &matchBodyParser{paramKey: "aa.1", paramValue: testInputParam}
	bodyMap = map[string]interface{}{"body": map[string]interface{}{"aa": map[string]interface{}{util.NullString: util.NullString}}}
	err = setBodyParamValue(bp, bodyMap)
	assert.Nil(t, err)
	except = map[string]interface{}{"body": map[string]interface{}{"aa": map[string]interface{}{util.NullString: util.NullString, "1": wrapper{value: "test"}}}}
	assert.EqualValues(t, except, bodyMap)
}

func TestSetBodyParamValue_array(t *testing.T) {
	testApiParam := common.InnerParam{ParamName: "aa.[N]", ParamType: string(model.ArrayStringType), Position: model.ParamPositionBody}
	testInputParam := &common.InputParam{Value: "test", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: testApiParam}
	bp := &matchBodyParser{paramKey: "aa.1", paramValue: testInputParam}
	bodyMap := map[string]interface{}{"body": map[string]interface{}{"aa": []interface{}{util.NullString}}}
	err := setBodyParamValue(bp, bodyMap)
	assert.Nil(t, err)
	except := map[string]interface{}{"body": map[string]interface{}{"aa": []interface{}{wrapper{value: "test"}, util.NullString}}}
	assert.EqualValues(t, except, bodyMap)

	testApiParam = common.InnerParam{ParamName: "aa.[N].[N]", ParamType: "array<array<string>>", Position: model.ParamPositionBody}
	testInputParam.MatchedApiParam = testApiParam
	bp = &matchBodyParser{paramKey: "aa.2.1", paramValue: testInputParam}
	bodyMap = map[string]interface{}{"body": map[string]interface{}{"aa": []interface{}{
		[]interface{}{util.NullString}, []interface{}{util.NullString}}}}
	err = setBodyParamValue(bp, bodyMap)
	assert.Nil(t, err)
	except = map[string]interface{}{"body": map[string]interface{}{"aa": []interface{}{
		[]interface{}{util.NullString}, []interface{}{wrapper{value: "test"}, util.NullString}, []interface{}{util.NullString}}}}
	assert.EqualValues(t, except, bodyMap)
}

func TestSetBodyParamValue_bodyMapIsNil(t *testing.T) {
	testApiParam := common.InnerParam{ParamName: "aa.bb", ParamType: string(model.StringType), Position: model.ParamPositionBody}
	testInputParam := &common.InputParam{Value: "test", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: testApiParam}
	bp := &matchBodyParser{paramKey: "aa.bb", paramValue: testInputParam}
	var bodyMap map[string]interface{}
	err := setBodyParamValue(bp, bodyMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_META_BODY_MAP_IS_EMPTY_ERROR)))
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

func TestGetInputKey(t *testing.T) {
	mbp := &matchBodyParser{paramKey: "testA.testB.testC"}
	assert.Equal(t, "testA.testB.testC", mbp.getParamKey())
}

func TestSetParamNameSplit(t *testing.T) {
	mbp := &matchBodyParser{paramKey: "testA.testB.testC",
		paramValue: &common.InputParam{Value: "test",
			HasParsed:       true,
			MatchedApiType:  common.TotalMatched,
			MatchedApiParam: common.InnerParam{ParamName: "{*}.{*}.testC", ParamType: string(model.StringType), Position: resource.TagBody}}}
	mbp.setParamNameSplit()
	assert.Equal(t, []string{"body", "testA", "testB", "testC"}, mbp.inputSpt)
	assert.Equal(t, []string{"body", "{*}", "{*}", "testC"}, mbp.apiParamSpt)

	mbp.paramValue.MatchedApiParam.IsPlaceholder = true
	mbp.setParamNameSplit()
	assert.Equal(t, []string{"body"}, mbp.inputSpt)
	assert.Equal(t, []string{"body"}, mbp.apiParamSpt)
}

func TestIsBaseParamType(t *testing.T) {
	assert.True(t, isBaseParamType(string(model.StringType)))
	assert.True(t, isBaseParamType(string(model.BooleanType)))
	assert.False(t, isBaseParamType(string(model.ObjectType)))
}

func TestBuildBashTypeParam(t *testing.T) {
	mbp := &matchBodyParser{paramKey: "test.numberParam",
		paramValue: &common.InputParam{Value: "1.1",
			HasParsed:       true,
			MatchedApiType:  common.TotalMatched,
			MatchedApiParam: common.InnerParam{ParamName: util.ParamObject + "numberParam", ParamType: string(model.NumberType), Minimum: 1, Maximum: 2}}}
	item := map[string]interface{}{"booleanParam": 1}
	assert.Nil(t, buildBashTypeParam(item, mbp, "booleanParam"))
	assert.Equal(t, map[string]interface{}{"booleanParam": wrapper{value: 1.1}}, item)
}
