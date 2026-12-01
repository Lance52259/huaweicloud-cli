// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

func TestBuildBodyInner_Map_BaseType(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"external_fields", util.ParamObject}, Position: model.ParamPositionBody,
		ParamType: string(model.BooleanType), Usage: "根据用户自定义数据类型,填入相应的数值。"}
	bodyParams := common.InputParams{
		"external_fields.testKey": &common.InputParam{InputKey: []string{"external_fields", "testKey"},
			Value: util.FalseStr, HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: common.TotalMatched},
	}
	cliReq := model.GetCliRequestFromCtx(model.NewContext())
	sortedBodyParams := [][]string{{"external_fields", "testKey"}}
	err := buildBodyInner(&cliReq, bodyParams, sortedBodyParams)
	assert.Nil(t, err)
	except := map[string]interface{}{"external_fields": map[string]interface{}{"testKey": false}}
	assert.Equal(t, except, cliReq.Body)
}

func TestBuildBodyInner_Map_NonSpecifyType(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"external_fields", util.ParamObject}, Position: model.ParamPositionBody,
		ParamType: util.ParamTypeNonFlag + string(model.BooleanType), Usage: "根据用户自定义数据类型,填入相应的数值。"}
	bodyParams := common.InputParams{
		"external_fields.testKey": &common.InputParam{InputKey: []string{"external_fields", "testKey"},
			Value: "testValue", HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: common.TotalMatched},
	}
	cliReq := model.GetCliRequestFromCtx(model.NewContext())
	sortedBodyParams := [][]string{{"external_fields", "testKey"}}
	err := buildBodyInner(&cliReq, bodyParams, sortedBodyParams)
	assert.Nil(t, err)
	except := map[string]interface{}{"external_fields": map[string]interface{}{"testKey": "testValue"}}
	assert.Equal(t, except, cliReq.Body)
}

func TestBuildBodyInner_Array_ItemType(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"external_fields", util.ParamArray}, Position: model.ParamPositionBody,
		ParamType: string(model.ArrayStringType), Usage: "根据用户自定义数据类型,填入相应的数值。"}
	bodyParams := common.InputParams{
		"external_fields.1": &common.InputParam{InputKey: []string{"external_fields", "1"},
			Value: "testValue", HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: common.TotalMatched},
	}
	cliReq := model.GetCliRequestFromCtx(model.NewContext())
	sortedBodyParams := [][]string{{"external_fields", "1"}}
	err := buildBodyInner(&cliReq, bodyParams, sortedBodyParams)
	assert.Nil(t, err)
	except := map[string]interface{}{"external_fields": []interface{}{"testValue"}}
	assert.Equal(t, except, cliReq.Body)
}

func TestBuildBodyInner_EmptyMap(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"external_fields", util.ParamObject}, Position: model.ParamPositionBody,
		ParamType: string(model.StringType), Usage: "根据用户自定义数据类型,填入相应的数值。"}
	bodyParams := common.InputParams{
		"external_fields": &common.InputParam{InputKey: []string{"external_fields"},
			Value: util.EmptyMap, HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: common.PartialMatched},
	}
	cliReq := model.GetCliRequestFromCtx(model.NewContext())
	sortedBodyParams := [][]string{{"external_fields"}}
	err := buildBodyInner(&cliReq, bodyParams, sortedBodyParams)
	assert.Nil(t, err)
	except := map[string]interface{}{"external_fields": map[string]interface{}{}}
	assert.Equal(t, except, cliReq.Body)
}

func TestBuildBodyInner(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"test", util.ParamArray, util.ParamArray, util.ParamArray}, Position: model.TagBody,
		ParamType: "array<array<array<string>>>", Format: common.CommonFormat}
	apiObjParam := common.InnerParam{Name: []string{"ref", util.ParamObject, "test"}, Position: model.TagBody,
		ParamType: string(model.BooleanType), Format: common.CommonFormat}
	bodyParams := common.InputParams{
		"ref.test.test": &common.InputParam{InputKey: []string{"ref", "test", "test"},
			Value: util.TrueStr, HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiObjParam},
		"test.1.1.1": &common.InputParam{InputKey: []string{"test", "1", "1", "1"},
			Value: "first", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam},
		"test.1.2.1": &common.InputParam{InputKey: []string{"test", "1", "2", "1"},
			Value: "second", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam},
		"test.1.2.2": &common.InputParam{InputKey: []string{"test", "1", "2", "2"},
			Value: "third", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam},
		"test.1.3.1": &common.InputParam{InputKey: []string{"test", "1", "3", "1"},
			Value: "fourth", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam},
		"test.2.1.1": &common.InputParam{InputKey: []string{"test", "2", "1", "1"},
			Value: "fifth", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam},
		"test.3.1.1": &common.InputParam{InputKey: []string{"test", "3", "1", "1"},
			Value: "sixth", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam},
		"test.3.2": &common.InputParam{InputKey: []string{"test", "3", "2"},
			Value: util.EmptyArray, HasParsed: true, MatchedApiType: common.PartialMatched, MatchedApiParam: apiParam}}
	sortedBodyParams := [][]string{{"ref", "test", "test"}, {"test", "1", "1", "1"}, {"test", "1", "2", "1"},
		{"test", "1", "2", "2"}, {"test", "1", "3", "1"}, {"test", "2", "1", "1"}, {"test", "3", "1", "1"}, {"test", "3", "2"}}
	cliReq := model.GetCliRequestFromCtx(model.NewContext())
	err := buildBodyInner(&cliReq, bodyParams, sortedBodyParams)
	assert.Nil(t, err)
	except := map[string]interface{}{"ref": map[string]interface{}{"test": map[string]interface{}{"test": true}},
		"test": []interface{}{
			[]interface{}{[]interface{}{"first"}, []interface{}{"second", "third"}, []interface{}{"fourth"}},
			[]interface{}{[]interface{}{"fifth"}},
			[]interface{}{[]interface{}{"sixth"}, []interface{}{}}}}
	assert.EqualValues(t, except, cliReq.Body)

	sortedBodyParams = append(sortedBodyParams, []string{"notMatch"})
	err = buildBodyInner(&cliReq, bodyParams, sortedBodyParams)
	assert.Nil(t, err)
	assert.EqualValues(t, except, cliReq.Body)

	bodyParams["notMatch"] = &common.InputParam{InputKey: []string{"notMatch"},
		Value: "second", HasParsed: true, MatchedApiType: common.NotMatched, MatchedApiParam: apiParam}
	err = buildBodyInner(&cliReq, bodyParams, sortedBodyParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, "notMatch")))
	delete(bodyParams, "notMatch")

	bodyParams["ref.test.test"] = &common.InputParam{InputKey: []string{"ref", "test", "test"},
		Value: "second", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiObjParam}
	err = buildBodyInner(&cliReq, bodyParams, sortedBodyParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, apiObjParam.ParamType, "ref.test.test")))
}

func TestBuildReqBody_ArrayOutOfRange(t *testing.T) {
	cliReq := model.GetCliRequestFromCtx(model.NewContext())
	apiParam := common.InnerParam{Name: []string{"rr", util.ParamArray}, ParamType: "array<boolean>", MaxItems: 2}
	bodyParam := &common.InputParam{InputKey: []string{"rr", "1"},
		Value: util.FalseStr, HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	var err error
	cliReq.Body, err = buildReqBody(cliReq.Body, bodyParam, 0)
	assert.Nil(t, err)
	except := map[string]interface{}{"rr": []interface{}{false}}
	assert.Equal(t, except, cliReq.Body)

	bodyParam.InputKey = []string{"rr", "2"}
	cliReq.Body, err = buildReqBody(cliReq.Body, bodyParam, 0)
	assert.Nil(t, err)
	except = map[string]interface{}{"rr": []interface{}{false, false}}
	assert.Equal(t, except, cliReq.Body)

	bodyParam.InputKey = []string{"rr", "3"}
	cliReq.Body, err = buildReqBody(cliReq.Body, bodyParam, 0)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR,
		strings.Join(bodyParam.InputKey, util.Separator), "0", "2")))
	assert.Equal(t, except, cliReq.Body)

	apiParam.MaxItems = 3
	bodyParam = &common.InputParam{InputKey: []string{"rr", "3"},
		Value: "test", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	cliReq.Body, err = buildReqBody(cliReq.Body, bodyParam, 0)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, apiParam.ParamType, strings.Join(bodyParam.InputKey, util.Separator))))
	except = map[string]interface{}{"rr": []interface{}{false, false, nil}}
	assert.Equal(t, except, cliReq.Body)
}

func TestBuildReqBody_Error(t *testing.T) {
	cliReq := model.GetCliRequestFromCtx(model.NewContext())
	apiParam := common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamObject, util.ParamArray, "cc"}, ParamType: string(model.StringType)}
	// 数组索引错误
	bodyParam := &common.InputParam{InputKey: []string{"rr", "0", "test", "2", "cc"},
		Value: "testValue", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	var err error
	cliReq.Body, err = buildReqBody(cliReq.Body, bodyParam, 0)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_INDEX_0_ERROR, strings.Join(bodyParam.InputKey, util.Separator))))

	// 数组索引跳跃
	bodyParam.InputKey = []string{"rr", "1", "test", "2", "cc"}
	cliReq.Body, err = buildReqBody(cliReq.Body, bodyParam, 0)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_NOCONTINUOUS_ERROR, strings.Join(bodyParam.InputKey, util.Separator))))

	bodyParam.InputKey = []string{"rr", "1", "test", "1", "cc"}
	cliReq.Body, err = buildReqBody(cliReq.Body, bodyParam, 0)
	assert.Nil(t, err)
	except := map[string]interface{}{
		"rr": []interface{}{map[string]interface{}{"test": []interface{}{map[string]interface{}{"cc": "testValue"}}}}}
	assert.Equal(t, except, cliReq.Body)

	// 数组索引跳跃
	bodyParam = &common.InputParam{InputKey: []string{"rr", "3", "ee", "pp", "rr"},
		Value: "testValue", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	cliReq.Body, err = buildReqBody(cliReq.Body, bodyParam, 0)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_NOCONTINUOUS_ERROR, strings.Join(bodyParam.InputKey, util.Separator))))

	// 追加body参数时错误:array层级追加的不是array
	apiParam = common.InnerParam{Name: []string{"rr", "uu", "ee", "pp", util.ParamObject}, ParamType: string(model.StringType)}
	bodyParam = &common.InputParam{InputKey: []string{"rr", "uu", "ee", "pp", "qq"},
		Value: "testValue", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	cliReq.Body, err = buildReqBody(cliReq.Body, bodyParam, 0)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_GET_OBJ_BY_META_FAILED_ERROR, strings.Join(bodyParam.InputKey, util.Separator), "uu")))
	assert.Equal(t, except, cliReq.Body)

	// 追加body参数时错误:map层级追加的不是map
	apiParam = common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamArray, "pp", util.ParamObject}, ParamType: string(model.StringType)}
	bodyParam = &common.InputParam{InputKey: []string{"rr", "1", "1", "pp", "qq"},
		Value: "testValue", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	cliReq.Body, err = buildReqBody(cliReq.Body, bodyParam, 0)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_GET_OBJ_BY_META_FAILED_ERROR, strings.Join(bodyParam.InputKey, util.Separator), "1")))
	assert.Equal(t, except, cliReq.Body)
}

func TestBuildReqBody_Success(t *testing.T) {
	cliReq := model.GetCliRequestFromCtx(model.NewContext())
	apiParam := common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamObject, util.ParamArray, "cc"}, ParamType: string(model.StringType)}
	// 数组索引错误
	bodyParam := &common.InputParam{InputKey: []string{"rr", "1", "test", "1", "cc"},
		Value: "testValue", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	var err error
	cliReq.Body, err = buildReqBody(cliReq.Body, bodyParam, 0)
	assert.Nil(t, err)
	except := map[string]interface{}{
		"rr": []interface{}{map[string]interface{}{"test": []interface{}{map[string]interface{}{"cc": "testValue"}}}}}
	assert.Equal(t, except, cliReq.Body)

	// 追加body参数
	apiParam = common.InnerParam{Name: []string{"rr", util.ParamArray, "ee", "pp", util.ParamObject}, ParamType: string(model.StringType)}
	bodyParam = &common.InputParam{InputKey: []string{"rr", "1", "ee", "pp", "rr"},
		Value: "testValue", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	cliReq.Body, err = buildReqBody(cliReq.Body, bodyParam, 0)
	assert.Nil(t, err)
	except = map[string]interface{}{
		"rr": []interface{}{map[string]interface{}{
			"test": []interface{}{map[string]interface{}{"cc": "testValue"}},
			"ee":   map[string]interface{}{"pp": map[string]interface{}{"rr": "testValue"}}}}}
	assert.EqualValues(t, except, cliReq.Body)

	bodyParam.InputKey = []string{"rr", "2", "ee", "pp", "rr"}
	cliReq.Body, err = buildReqBody(cliReq.Body, bodyParam, 0)
	assert.Nil(t, err)
	except = map[string]interface{}{
		"rr": []interface{}{
			map[string]interface{}{
				"test": []interface{}{map[string]interface{}{"cc": "testValue"}},
				"ee":   map[string]interface{}{"pp": map[string]interface{}{"rr": "testValue"}}},
			map[string]interface{}{
				"ee": map[string]interface{}{"pp": map[string]interface{}{"rr": "testValue"}}},
		}}
	assert.EqualValues(t, except, cliReq.Body)
}

func TestBuildReqBody_ArrayInArray(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{util.ParamArray, util.ParamArray}, Position: model.ParamPositionBody,
		ParamType: "array<array<string>>", Usage: "数组嵌套参数类型。"}
	bodyParams := []common.InputParam{
		{InputKey: []string{"1", "1"}, Value: "test01", HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: common.TotalMatched},
		{InputKey: []string{"1", "2"}, Value: "test02", HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: common.TotalMatched},
		{InputKey: []string{"1", "3"}, Value: "数组嵌套测试01", HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: common.TotalMatched},
		{InputKey: []string{"2", "1"}, Value: "数组嵌套测试02", HasParsed: true, MatchedApiParam: apiParam, MatchedApiType: common.TotalMatched},
	}
	cliReq := model.GetCliRequestFromCtx(model.NewContext())
	var err error
	for _, param := range bodyParams {
		(&cliReq).Body, err = buildReqBody((&cliReq).Body, &param, 0)
		assert.Nil(t, err)
		if err != nil {
			return
		}
	}
	except := []interface{}{
		[]interface{}{"test01", "test02", "数组嵌套测试01"},
		[]interface{}{"数组嵌套测试02"}}
	assert.EqualValues(t, except, cliReq.Body)
}

func TestBuildReqBody_Map_NameContainsDot(t *testing.T) {
	testApiParam := common.InnerParam{Name: []string{"aa", "bb", "cc.dd/ee"}, ParamType: string(model.StringType), Position: model.ParamPositionBody}
	inputParam := &common.InputParam{InputKey: []string{"aa", "bb", "cc", "dd/ee"},
		Value: "test", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: testApiParam}
	cliReq := model.GetCliRequestFromCtx(model.NewContext())
	var err error
	inputParam.InputKey = []string{"aa", "bb", "cc.dd/ee"}
	(&cliReq).Body, err = buildReqBody((&cliReq).Body, inputParam, 0)
	assert.Nil(t, err)
	except := map[string]interface{}{
		"aa": map[string]interface{}{"bb": map[string]interface{}{"cc.dd/ee": "test"}}}
	assert.EqualValues(t, except, cliReq.Body)
}

func TestBuildReqBody_Map_NameContainsCustom(t *testing.T) {
	testApiParam := common.InnerParam{Name: []string{"aa", util.ParamObject}, ParamType: string(model.StringType), Position: model.ParamPositionBody}
	inputParam := &common.InputParam{InputKey: []string{"aa", "bb/ee"},
		Value: "test", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: testApiParam}
	cliReq := model.GetCliRequestFromCtx(model.NewContext())
	var err error
	(&cliReq).Body, err = buildReqBody((&cliReq).Body, inputParam, 0)
	assert.Nil(t, err)
	except := map[string]interface{}{"aa": map[string]interface{}{"bb/ee": "test"}}
	assert.EqualValues(t, except, cliReq.Body)

	inputParam.InputKey = []string{"aa", "1"}
	(&cliReq).Body, err = buildReqBody((&cliReq).Body, inputParam, 0)
	assert.Nil(t, err)
	except = map[string]interface{}{"aa": map[string]interface{}{"bb/ee": "test", "1": "test"}}
	assert.EqualValues(t, except, cliReq.Body)
}

func TestBuildReqBody_Array(t *testing.T) {
	testApiParam := common.InnerParam{Name: []string{"aa", util.ParamArray},
		ParamType: string(model.ArrayStringType), Position: model.ParamPositionBody}
	inputParam := &common.InputParam{InputKey: []string{"aa", "1"},
		Value: "test", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: testApiParam}
	cliReq := model.GetCliRequestFromCtx(model.NewContext())
	var err error
	(&cliReq).Body, err = buildReqBody((&cliReq).Body, inputParam, 0)
	assert.Nil(t, err)
	except := map[string]interface{}{"aa": []interface{}{"test"}}
	assert.EqualValues(t, except, cliReq.Body)

	testApiParam = common.InnerParam{Name: []string{"aa", util.ParamArray, util.ParamArray},
		ParamType: "array<array<string>>", Position: model.ParamPositionBody}
	inputParam = &common.InputParam{InputKey: []string{"aa", "2", "1"},
		Value: "test", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: testApiParam}
	(&cliReq).Body = map[string]interface{}{"aa": []interface{}{[]interface{}{util.NullString}, []interface{}{util.NullString}}}
	(&cliReq).Body, err = buildReqBody((&cliReq).Body, inputParam, 0)
	assert.Nil(t, err)
	except = map[string]interface{}{"aa": []interface{}{[]interface{}{util.NullString}, []interface{}{"test"}}}
	assert.EqualValues(t, except, cliReq.Body)
}

func TestBuildReqBody_BodyLevelIsNotArray(t *testing.T) {
	testApiParam := common.InnerParam{Name: []string{"aa", "bb"}, ParamType: string(model.StringType), Position: model.ParamPositionBody}
	inputParam := &common.InputParam{InputKey: []string{"aa", "bb"},
		Value: "test", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: testApiParam}
	cliReq := model.GetCliRequestFromCtx(model.NewContext())
	var err error
	(&cliReq).Body, err = buildReqBody((&cliReq).Body, inputParam, 0)
	assert.Nil(t, err)
	except := map[string]interface{}{"aa": map[string]interface{}{"bb": "test"}}
	assert.EqualValues(t, except, cliReq.Body)

	testApiParam = common.InnerParam{Name: []string{"aa", util.ParamArray}, ParamType: string(model.ArrayStringType), Position: model.ParamPositionBody}
	inputParam = &common.InputParam{InputKey: []string{"aa", "1"},
		Value: "test", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: testApiParam}
	(&cliReq).Body, err = buildReqBody((&cliReq).Body, inputParam, 0)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_GET_OBJ_BY_META_FAILED_ERROR, strings.Join(inputParam.InputKey, util.Separator), "1")))
}

func TestGetArrayIndex(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamObject, util.ParamArray}, ParamType: string(model.ArrayStringType), MaxItems: 2}
	bodyParam := &common.InputParam{InputKey: []string{"rr", "1", "test", "1"},
		Value: "testValue", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	idx, err := getArrayIndex(bodyParam, "1", 1)
	assert.Nil(t, err)
	assert.Equal(t, 0, idx)
	idx, err = getArrayIndex(bodyParam, "1", 3)
	assert.Nil(t, err)
	assert.Equal(t, 0, idx)
	bodyParam.InputKey = []string{"rr", "1", "test", "3"}
	idx, err = getArrayIndex(bodyParam, "3", 3)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR,
		strings.Join(bodyParam.InputKey, util.Separator), "0", "2")))
	assert.Equal(t, 2, idx)
	bodyParam.InputKey = []string{"rr", "-1", "test", "3"}
	idx, err = getArrayIndex(bodyParam, "-1", 1)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_INDEX_INVALID_ERROR, strings.Join(bodyParam.InputKey, util.Separator))))
	assert.Equal(t, -1, idx)
}

func TestAssignReqBodyValue_TotalMatchNonType(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamObject}, ParamType: util.ParamTypeNonFlag + string(model.IntegerType),
		Minimum: 2, Maximum: 4}
	bodyParam := &common.InputParam{InputKey: []string{"rr", "1", "test"},
		Value: "3", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	bodyValue, err := assignReqBodyValue(bodyParam)
	assert.Nil(t, err)
	assert.Equal(t, "3", bodyValue)
}

func TestAssignReqBodyValue_TotalMatchBase(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamObject}, ParamType: string(model.StringType),
		MinLength: 2, MaxLength: 4}
	bodyParam := &common.InputParam{InputKey: []string{"rr", "1", "test"},
		Value: "test", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	bodyValue, err := assignReqBodyValue(bodyParam)
	assert.Nil(t, err)
	assert.Equal(t, "test", bodyValue)

	bodyParam.Value = "testValue"
	bodyValue, err = assignReqBodyValue(bodyParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_LENGTH_ERROR,
		strings.Join(bodyParam.InputKey, util.Separator), "Min.: 2; max.: 4")))
	assert.Nil(t, bodyValue)
}

func TestAssignReqBodyValue_TotalMatchObject(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamObject}, ParamType: string(model.ObjectType)}
	bodyParam := &common.InputParam{InputKey: []string{"rr", "1", "test", "1"},
		Value: `{"test":{"aa":{"bb":"cc"}}}`, HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	bodyValue, err := assignReqBodyValue(bodyParam)
	assert.Nil(t, err)
	except := map[string]interface{}{"test": map[string]interface{}{"aa": map[string]interface{}{"bb": "cc"}}}
	assert.Equal(t, except, bodyValue)

	bodyParam.Value = util.NullString
	bodyValue, err = assignReqBodyValue(bodyParam)
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, bodyValue)
}

func TestAssignReqBodyValue_TotalMatchArray(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamObject, util.ParamArray},
		ParamType: string(model.ArrayStringType), EnumValue: []interface{}{"test", "testValue"}}
	bodyParam := &common.InputParam{InputKey: []string{"rr", "1", "test", "1"},
		Value: "testValue", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	bodyValue, err := assignReqBodyValue(bodyParam)
	assert.Nil(t, err)
	assert.Equal(t, "testValue", bodyValue)

	bodyParam.Value = "testValue1"
	bodyValue, err = assignReqBodyValue(bodyParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR,
		strings.Join(bodyParam.InputKey, util.Separator), util.BracketJoined([]string{"test", "testValue"}))))
	assert.Nil(t, bodyValue)
}

func TestAssignReqBodyValue_PartialMatchArray(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamObject, util.ParamArray}, ParamType: string(model.ArrayStringType)}
	bodyParam := &common.InputParam{InputKey: []string{"rr", "1", "test"},
		Value: util.EmptyArray, HasParsed: true, MatchedApiType: common.PartialMatched, MatchedApiParam: apiParam}
	bodyValue, err := assignReqBodyValue(bodyParam)
	assert.Nil(t, err)
	except := make([]interface{}, 0)
	assert.Equal(t, except, bodyValue)

	bodyParam.Value = util.EmptyMap
	bodyValue, err = assignReqBodyValue(bodyParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR,
		string(model.ArrayType), strings.Join(bodyParam.InputKey, util.Separator))))
	assert.Nil(t, bodyValue)
}

func TestAssignReqBodyValue_PartialMatchMap(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamObject, util.ParamArray}, ParamType: string(model.ArrayStringType)}
	bodyParam := &common.InputParam{InputKey: []string{"rr", "1"},
		Value: util.EmptyMap, HasParsed: true, MatchedApiType: common.PartialMatched, MatchedApiParam: apiParam}
	bodyValue, err := assignReqBodyValue(bodyParam)
	assert.Nil(t, err)
	except := make(map[string]interface{})
	assert.Equal(t, except, bodyValue)

	bodyParam.Value = util.EmptyArray
	bodyValue, err = assignReqBodyValue(bodyParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR,
		string(model.MapParamType), strings.Join(bodyParam.InputKey, util.Separator))))
	assert.Nil(t, bodyValue)
}

func TestAssignReqBodyValue_UnknownType(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"rr", util.ParamArray}, ParamType: "test"}
	bodyParam := &common.InputParam{InputKey: []string{"rr", "1"},
		Value: util.EmptyMap, HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	bodyValue, err := assignReqBodyValue(bodyParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR,
		strings.Join(bodyParam.InputKey, util.Separator), bodyParam.MatchedApiParam.ParamType)))
	assert.Nil(t, bodyValue)
}

func TestParseObjectParamValue(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamObject, util.ParamArray}, ParamType: string(model.ObjectType)}
	bodyParam := &common.InputParam{InputKey: []string{"rr", "1", "test", "1"},
		Value: `{"test":{"aa":{"bb":"cc"}}}`, HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	bodyValue := parseObjectParamValue(bodyParam)
	except := map[string]interface{}{"test": map[string]interface{}{"aa": map[string]interface{}{"bb": "cc"}}}
	assert.Equal(t, except, bodyValue)

	bodyParam.Value = util.NullString
	bodyValue = parseObjectParamValue(bodyParam)
	assert.Equal(t, util.NullString, bodyValue)
}

func TestIsBaseParamType(t *testing.T) {
	assert.True(t, isBaseParamType(string(model.StringType)))
	assert.True(t, isBaseParamType(string(model.BooleanType)))
	assert.False(t, isBaseParamType(string(model.ObjectType)))
	assert.False(t, isBaseParamType(string(model.ArrayStringType)))
}

func TestCurrentIsDigits(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamObject}, ParamType: string(model.ObjectType)}
	bodyParam := &common.InputParam{InputKey: []string{"rr", "1", "1"},
		Value: "testValue", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	assert.True(t, currentIsDigits(bodyParam, 1))
	assert.False(t, currentIsDigits(bodyParam, 2))
}

func TestParseBaseParamValue(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"rr"}, ParamType: string(model.BooleanType)}
	bodyParam := &common.InputParam{InputKey: []string{"rr"},
		Value: util.FalseStr, HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	bodyValue, err := parseBaseParamValue(bodyParam)
	assert.Nil(t, err)
	assert.False(t, bodyValue.(bool))

	bodyParam.Value = "test"
	bodyValue, err = parseBaseParamValue(bodyParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, apiParam.ParamType, "rr")))
	assert.Nil(t, bodyValue)
}

func TestParseSliceParamValue(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"rr", util.ParamArray}, ParamType: "array<float>", Minimum: 1, Maximum: 2}
	bodyParam := &common.InputParam{InputKey: []string{"rr", "1"},
		Value: "1.1", HasParsed: true, MatchedApiType: common.TotalMatched, MatchedApiParam: apiParam}
	bodyValue, err := parseSliceParamValue(bodyParam)
	assert.Nil(t, err)
	assert.Equal(t, 1.1, bodyValue.(float64))

	bodyParam.Value = "test"
	bodyValue, err = parseSliceParamValue(bodyParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR,
		apiParam.ParamType, strings.Join(bodyParam.InputKey, util.Separator))))
	assert.Nil(t, bodyValue)
}

func TestParsePartialParamValue(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"rr", util.ParamArray, "uu"}, ParamType: string(model.BooleanType)}
	bodyParam := &common.InputParam{InputKey: []string{"rr", "1"},
		Value: util.EmptyMap, HasParsed: true, MatchedApiType: common.PartialMatched, MatchedApiParam: apiParam}
	bodyValue, err := parsePartialParamValue(bodyParam)
	assert.Nil(t, err)
	except := make(map[string]interface{})
	assert.Equal(t, except, bodyValue)

	bodyParam.Value = util.EmptyArray
	bodyValue, err = parsePartialParamValue(bodyParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR,
		string(model.MapParamType), strings.Join(bodyParam.InputKey, util.Separator))))
	assert.Nil(t, bodyValue)

	bodyParam = &common.InputParam{InputKey: []string{"rr"},
		Value: util.EmptyArray, HasParsed: true, MatchedApiType: common.PartialMatched, MatchedApiParam: apiParam}
	bodyValue, err = parsePartialParamValue(bodyParam)
	assert.Nil(t, err)
	except1 := make([]interface{}, 0)
	assert.Equal(t, except1, bodyValue)

	bodyParam.Value = util.EmptyMap
	bodyValue, err = parsePartialParamValue(bodyParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR,
		string(model.ArrayType), strings.Join(bodyParam.InputKey, util.Separator))))
	assert.Nil(t, bodyValue)

	bodyParam.InputKey = []string{"rr", "1", "uu"}
	bodyValue, err = parsePartialParamValue(bodyParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR,
		strings.Join(bodyParam.InputKey, util.Separator))))
	assert.Nil(t, bodyValue)
}

func TestBodyValueForDryRun(t *testing.T) {
	assert.Equal(t, map[string]interface{}{}, bodyValueForDryRun(map[string]interface{}{}, false))
	util.DryRunMode = true
	assert.Equal(t, util.AnonymousString, bodyValueForDryRun(map[string]interface{}{}, true))
	util.DryRunMode = false
}

func TestParseObjectParamValue_JSONParseFailure(t *testing.T) {
	apiParam := common.InnerParam{Name: []string{"rr", util.ParamArray, util.ParamObject}, ParamType: string(model.ObjectType)}

	tests := []struct {
		name       string
		inputValue string
	}{
		{
			name:       "invalid JSON short value",
			inputValue: "not-json",
		},
		{
			name:       "invalid JSON long value",
			inputValue: strings.Repeat("a", 150),
		},
		{
			name:       "invalid JSON with special characters",
			inputValue: `{key:"value\nwith\ttabs}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			param := &common.InputParam{
				Value:           tt.inputValue,
				IsEncrypt:       false,
				HasParsed:       true,
				MatchedApiType:  common.TotalMatched,
				MatchedApiParam: apiParam,
			}

			result := parseObjectParamValue(param)

			// Verify returns the original string value on parse failure
			assert.Equal(t, tt.inputValue, result)
		})
	}
}
