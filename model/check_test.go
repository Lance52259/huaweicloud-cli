// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"math"
	"testing"
)

func TestCheckNotBodyParamMaxAndMin(t *testing.T) {
	apiParam := common.InnerParam{
		Name:      []string{util.ParamObject},
		Position:  ParamPositionQuery,
		ParamType: "integer",
		Maximum:   8,
		Minimum:   3,
	}
	paramKey := "test"
	err := checkNotBodyParam(apiParam, paramKey, "1")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(apiParam.Minimum, apiParam.Maximum)))
	err = checkNotBodyParam(apiParam, paramKey, "5")
	assert.Nil(t, err)
	apiParam = common.InnerParam{
		Name:      []string{util.ParamObject},
		Position:  ParamPositionQuery,
		ParamType: "number",
		Maximum:   8.8,
		Minimum:   3.3,
	}
	err = checkNotBodyParam(apiParam, paramKey, "1.1")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(apiParam.Minimum, apiParam.Maximum)))
	err = checkNotBodyParam(apiParam, paramKey, "5.5")
	assert.Nil(t, err)
}

func TestCheckNotBodyParam(t *testing.T) {
	apiParam := common.InnerParam{
		Name:     []string{util.ParamObject},
		Position: ParamPositionBody,
	}
	paramKey := "test"
	err := checkNotBodyParam(apiParam, paramKey, "123")
	assert.Nil(t, err)

	apiParam = common.InnerParam{
		Name:      []string{util.ParamObject},
		Position:  ParamPositionQuery,
		ParamType: "string",
		MinLength: 3,
		MaxLength: 8,
	}
	err = checkNotBodyParam(apiParam, paramKey, "12")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_LENGTH_ERROR, paramKey, convertMinAndMaxValue(apiParam.MinLength, apiParam.MaxLength)))
	err = checkNotBodyParam(apiParam, paramKey, "NVTMTXKI")
	assert.Nil(t, err)

	enum := []interface{}{"aaa", "bbb", "ccc"}
	apiParam = common.InnerParam{
		Name:      []string{util.ParamObject},
		Position:  ParamPositionQuery,
		ParamType: "string",
		EnumValue: enum,
	}
	err = checkNotBodyParam(apiParam, paramKey, "123")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, paramKey, util.BracketJoined([]string{"aaa", "bbb", "ccc"})))
	err = checkNotBodyParam(apiParam, paramKey, "aaa")
	assert.Nil(t, err)

	apiParam = common.InnerParam{
		Name:      []string{util.ParamObject},
		Position:  ParamPositionQuery,
		ParamType: "boolean",
	}
	err = checkNotBodyParam(apiParam, paramKey, "abc")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, apiParam.ParamType, paramKey))
	err = checkNotBodyParam(apiParam, paramKey, util.FalseStr)
	assert.Nil(t, err)
	err = checkNotBodyParam(apiParam, paramKey, "1.1")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, apiParam.ParamType, paramKey))
	err = checkNotBodyParam(apiParam, paramKey, "1")
	assert.Nil(t, err)

	apiParam.ParamType = util.ParamTypeNonFlag + string(NumberType)
	err = checkNotBodyParam(apiParam, paramKey, "abc")
	assert.Nil(t, err)
}

func TestIsStringValueValid(t *testing.T) {
	apiParam := common.InnerParam{
		ParamType: string(StringType),
		Name:      []string{util.ParamObject},
		EnumValue: []interface{}{"testKey", "testValue", "test"},
		MaxLength: 10}
	paramKey := "test"
	err := IsStringValueValid(&apiParam, paramKey, "testKey")
	assert.Nil(t, err)
	err = IsStringValueValid(&apiParam, paramKey, "testKey1")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, paramKey, util.BracketJoined([]string{"testKey", "testValue", "test"})))
	apiParam.EnumValue = nil
	err = IsStringValueValid(&apiParam, paramKey, "testValueOne")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_LENGTH_ERROR, paramKey, convertMinAndMaxValue(apiParam.MinLength, apiParam.MaxLength)))
	apiParam.MaxLength = 0
	err = IsStringValueValid(&apiParam, paramKey, "testValueOne")
	assert.Nil(t, err)
	apiParam.MinLength = 10
	err = IsStringValueValid(&apiParam, paramKey, "testValueOne")
	assert.Nil(t, err)
	err = IsStringValueValid(&apiParam, paramKey, "test")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_LENGTH_ERROR, paramKey, convertMinValue(apiParam.MinLength)))
}

func TestIsIntegerValueValid(t *testing.T) {
	tmpParam := common.InnerParam{Name: []string{util.ParamObject}, ParamType: string(IntegerType)}
	paramKey := "test"
	_, err := IsIntegerValueValid(&tmpParam, paramKey, "22")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))

	tmpParam.EnumValue = []interface{}{1, 2, 3}
	value, err := IsIntegerValueValid(&tmpParam, paramKey, "2")
	assert.Nil(t, err)
	assert.Equal(t, 2, value)
	_, err = IsIntegerValueValid(&tmpParam, paramKey, "21")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, paramKey, util.BracketJoined([]string{"1", "2", "3"})))

	tmpParam.EnumValue = nil
	tmpParam.Minimum = math.MinInt64
	tmpParam.Maximum = math.MaxInt64
	value, err = IsIntegerValueValid(&tmpParam, paramKey, "22")
	assert.Nil(t, err)
	assert.Equal(t, 22, value)

	tmpParam.Minimum = 10
	tmpParam.Maximum = math.MaxInt64
	_, err = IsIntegerValueValid(&tmpParam, paramKey, "-2")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinValue(tmpParam.Minimum)))

	tmpParam.Minimum = math.MinInt64
	tmpParam.Maximum = 30
	_, err = IsIntegerValueValid(&tmpParam, paramKey, "32")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMaxValue(tmpParam.Maximum)))

	tmpParam.Minimum = 10
	value, err = IsIntegerValueValid(&tmpParam, paramKey, "22")
	assert.Nil(t, err)
	assert.Equal(t, 22, value)
	_, err = IsIntegerValueValid(&tmpParam, paramKey, "33")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))
	_, err = IsIntegerValueValid(&tmpParam, paramKey, "-2")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))
}

func TestIsFloatValueValid(t *testing.T) {
	tmpParam := common.InnerParam{Name: []string{util.ParamObject}, ParamType: string(FloatType)}
	paramKey := "test"
	_, err := IsFloatValueValid(&tmpParam, paramKey, "aa")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, tmpParam.ParamType, paramKey))

	_, err = IsFloatValueValid(&tmpParam, paramKey, "22.2")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))

	tmpParam.EnumValue = []interface{}{1.1, 2.2, 3.3}
	value, err := IsFloatValueValid(&tmpParam, paramKey, "2.2")
	assert.Nil(t, err)
	assert.Equal(t, 2.2, value)
	_, err = IsFloatValueValid(&tmpParam, paramKey, "21.2")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, paramKey, util.BracketJoined([]string{"1.1", "2.2", "3.3"})))

	tmpParam.EnumValue = nil
	tmpParam.Minimum = math.MinInt64
	tmpParam.Maximum = math.MaxInt64
	value, err = IsFloatValueValid(&tmpParam, paramKey, "22.2")
	assert.Nil(t, err)
	assert.Equal(t, 22.2, value)

	tmpParam.Minimum = 10.0
	_, err = IsFloatValueValid(&tmpParam, paramKey, "2.2")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinValue(tmpParam.Minimum)))

	tmpParam.Minimum = math.MinInt64
	tmpParam.Maximum = 30.0
	_, err = IsFloatValueValid(&tmpParam, paramKey, "32")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMaxValue(tmpParam.Maximum)))

	tmpParam.Minimum = 10.0
	value, err = IsFloatValueValid(&tmpParam, paramKey, "22.2")
	assert.Nil(t, err)
	assert.Equal(t, 22.2, value)
	_, err = IsFloatValueValid(&tmpParam, paramKey, "33.3")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))
	_, err = IsFloatValueValid(&tmpParam, paramKey, "-2.2")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))
}

func TestIsBoolValueValid(t *testing.T) {
	innerParam := &common.InnerParam{Name: []string{util.ParamObject, "booleanParam"}, ParamType: string(BooleanType)}
	paramValue := &common.InputParam{Value: util.FalseStr, HasParsed: true}
	paramKey := "test.booleanParam"
	boolValue, err := IsBoolValueValid(innerParam, paramKey, paramValue.Value)
	assert.Nil(t, err)
	assert.False(t, boolValue)
	paramValue.Value = "test"
	boolValue, err = IsBoolValueValid(innerParam, paramKey, paramValue.Value)
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, innerParam.ParamType, "test.booleanParam"))
}

func TestIsBaseTypeValueValid_BooleanType(t *testing.T) {
	innerParam := &common.InnerParam{Name: []string{util.ParamObject, "booleanParam"}, ParamType: string(BooleanType)}
	valid, err := IsBaseTypeValueValid(innerParam, innerParam.ParamType, "test.booleanParam", util.TrueStr)
	assert.Nil(t, err)
	assert.True(t, valid.(bool))
}

func TestIsBaseTypeValueValid_StringType(t *testing.T) {
	innerParam := &common.InnerParam{Name: []string{util.ParamObject, "stringParam"}, ParamType: string(StringType)}
	valid, err := IsBaseTypeValueValid(innerParam, innerParam.ParamType, "test.stringParam", "test")
	assert.Nil(t, err)
	assert.Equal(t, "test", valid.(string))
}

func TestIsBaseTypeValueValid_IntegerType(t *testing.T) {
	innerParam := &common.InnerParam{Name: []string{util.ParamObject, "integerParam"}, ParamType: string(IntegerType),
		Minimum: math.MinInt, Maximum: math.MaxInt}
	valid, err := IsBaseTypeValueValid(innerParam, innerParam.ParamType, "test.integerParam", "1")
	assert.Nil(t, err)
	assert.Equal(t, 1, valid.(int))
}

func TestIsBaseTypeValueValid_FloatType(t *testing.T) {
	innerParam := &common.InnerParam{Name: []string{util.ParamObject, "floatParam"}, ParamType: string(FloatType),
		Minimum: math.MinInt, Maximum: math.MaxInt}
	valid, err := IsBaseTypeValueValid(innerParam, innerParam.ParamType, "test.floatParam", "1.1")
	assert.Nil(t, err)
	assert.Equal(t, 1.1, valid.(float64))
}

func TestIsBaseTypeValueValid_Default(t *testing.T) {
	innerParam := &common.InnerParam{Name: []string{util.ParamObject, "floatParam"}, ParamType: "test",
		Minimum: math.MinInt, Maximum: math.MaxInt}
	valid, err := IsBaseTypeValueValid(innerParam, innerParam.ParamType, "test", "1")
	assert.Nil(t, err)
	assert.Equal(t, "1", valid)
}

func TestGetRowParamType(t *testing.T) {
	paramType := GetRowParamType(string(StringType))
	assert.Equal(t, "string", paramType)

	paramType = GetRowParamType(string(ArrayType))
	assert.Equal(t, "array", paramType)

	paramType = GetRowParamType(string(ArrayStringType))
	assert.Equal(t, "string", paramType)

	paramType = GetRowParamType("array<array<string>>")
	assert.Equal(t, "string", paramType)
}
