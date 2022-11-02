// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"math"
	"testing"
)

func TestCheckNotBodyParamMaxAndMin(t *testing.T) {
	apiParam := meta.InnerParam{
		ParamName: util.ParamObject,
		Position:  ParamPositionQuery,
		ParamType: "integer",
		Maximum:   8,
		Minimum:   3,
	}
	paramKey := "test"
	err := checkNotBodyParam(apiParam, paramKey, "1")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(apiParam.Minimum, apiParam.Maximum)))
	err = checkNotBodyParam(apiParam, paramKey, "5")
	assert.Nil(t, err)
	apiParam = meta.InnerParam{
		ParamName: util.ParamObject,
		Position:  ParamPositionQuery,
		ParamType: "number",
		Maximum:   8.8,
		Minimum:   3.3,
	}
	err = checkNotBodyParam(apiParam, paramKey, "1.1")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(apiParam.Minimum, apiParam.Maximum)))
	err = checkNotBodyParam(apiParam, paramKey, "5.5")
	assert.Nil(t, err)
}

func TestCheckNotBodyParam(t *testing.T) {
	apiParam := meta.InnerParam{
		ParamName: util.ParamObject,
		Position:  ParamPositionBody,
	}
	paramKey := "test"
	err := checkNotBodyParam(apiParam, paramKey, "123")
	assert.Nil(t, err)

	apiParam = meta.InnerParam{
		ParamName: util.ParamObject,
		Position:  ParamPositionQuery,
		ParamType: "string",
		MinLength: 3,
		MaxLength: 8,
	}
	err = checkNotBodyParam(apiParam, paramKey, "12")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_LENGTH_ERROR, paramKey, convertMinAndMaxValue(apiParam.MinLength, apiParam.MaxLength)))
	err = checkNotBodyParam(apiParam, paramKey, "NVTMTXKI")
	assert.Nil(t, err)

	enum := []interface{}{"aaa", "bbb", "ccc"}
	apiParam = meta.InnerParam{
		ParamName: util.ParamObject,
		Position:  ParamPositionQuery,
		ParamType: "string",
		EnumValue: enum,
	}
	err = checkNotBodyParam(apiParam, paramKey, "123")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, paramKey, util.BracketSliceToString([]string{"aaa", "bbb", "ccc"})))
	err = checkNotBodyParam(apiParam, paramKey, "aaa")
	assert.Nil(t, err)

	apiParam = meta.InnerParam{
		ParamName: util.ParamObject,
		Position:  ParamPositionQuery,
		ParamType: "boolean",
	}
	err = checkNotBodyParam(apiParam, paramKey, "abc")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, apiParam.ParamType, paramKey))
	err = checkNotBodyParam(apiParam, paramKey, "false")
	assert.Nil(t, err)
	err = checkNotBodyParam(apiParam, paramKey, "1.1")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, apiParam.ParamType, paramKey))
	err = checkNotBodyParam(apiParam, paramKey, "1")
	assert.Nil(t, err)

	apiParam.ParamType = util.ParamTypeNonFlag + string(NumberType)
	err = checkNotBodyParam(apiParam, paramKey, "abc")
	assert.Nil(t, err)
}

func TestIsStringValueValid(t *testing.T) {
	apiParam := meta.InnerParam{
		ParamType: string(StringType),
		ParamName: util.ParamObject,
		EnumValue: []interface{}{"testKey", "testValue", "test"},
		MaxLength: 10}
	paramKey := "test"
	err := IsStringValueValid(&apiParam, paramKey, "testKey")
	assert.Nil(t, err)
	err = IsStringValueValid(&apiParam, paramKey, "testKey1")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, paramKey, util.BracketSliceToString([]string{"testKey", "testValue", "test"})))
	apiParam.EnumValue = nil
	err = IsStringValueValid(&apiParam, paramKey, "testValueOne")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_LENGTH_ERROR, paramKey, convertMinAndMaxValue(apiParam.MinLength, apiParam.MaxLength)))
	apiParam.MaxLength = 0
	err = IsStringValueValid(&apiParam, paramKey, "testValueOne")
	assert.Nil(t, err)
}

func TestIsIntegerValueValid(t *testing.T) {
	tmpParam := meta.InnerParam{ParamName: util.ParamObject, ParamType: string(IntegerType)}
	paramKey := "test"
	_, err := IsIntegerValueValid(&tmpParam, paramKey, "22")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))

	tmpParam.EnumValue = []interface{}{1, 2, 3}
	value, err := IsIntegerValueValid(&tmpParam, paramKey, "2")
	assert.Nil(t, err)
	assert.Equal(t, 2, value)
	_, err = IsIntegerValueValid(&tmpParam, paramKey, "21")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, paramKey, util.BracketSliceToString([]string{"1", "2", "3"})))

	tmpParam.EnumValue = nil
	tmpParam.Minimum = math.MinInt64
	tmpParam.Maximum = math.MaxInt64
	value, err = IsIntegerValueValid(&tmpParam, paramKey, "22")
	assert.Nil(t, err)
	assert.Equal(t, 22, value)

	tmpParam.Minimum = 10
	tmpParam.Maximum = math.MaxInt64
	_, err = IsIntegerValueValid(&tmpParam, paramKey, "-2")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinValue(tmpParam.Minimum)))

	tmpParam.Minimum = math.MinInt64
	tmpParam.Maximum = 30
	_, err = IsIntegerValueValid(&tmpParam, paramKey, "32")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMaxValue(tmpParam.Maximum)))

	tmpParam.Minimum = 10
	value, err = IsIntegerValueValid(&tmpParam, paramKey, "22")
	assert.Nil(t, err)
	assert.Equal(t, 22, value)
	_, err = IsIntegerValueValid(&tmpParam, paramKey, "33")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))
	_, err = IsIntegerValueValid(&tmpParam, paramKey, "-2")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))
}

func TestIsFloatValueValid(t *testing.T) {
	tmpParam := meta.InnerParam{ParamName: util.ParamObject, ParamType: string(FloatType)}
	paramKey := "test"
	_, err := IsFloatValueValid(&tmpParam, paramKey, "aa")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, tmpParam.ParamType, paramKey))

	_, err = IsFloatValueValid(&tmpParam, paramKey, "22.2")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))

	tmpParam.EnumValue = []interface{}{1.1, 2.2, 3.3}
	value, err := IsFloatValueValid(&tmpParam, paramKey, "2.2")
	assert.Nil(t, err)
	assert.Equal(t, 2.2, value)
	_, err = IsFloatValueValid(&tmpParam, paramKey, "21.2")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, paramKey, util.BracketSliceToString([]string{"1.1", "2.2", "3.3"})))

	tmpParam.EnumValue = nil
	tmpParam.Minimum = math.MinInt64
	tmpParam.Maximum = math.MaxInt64
	value, err = IsFloatValueValid(&tmpParam, paramKey, "22.2")
	assert.Nil(t, err)
	assert.Equal(t, 22.2, value)

	tmpParam.Minimum = 10.0
	_, err = IsFloatValueValid(&tmpParam, paramKey, "2.2")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinValue(tmpParam.Minimum)))

	tmpParam.Minimum = math.MinInt64
	tmpParam.Maximum = 30.0
	_, err = IsFloatValueValid(&tmpParam, paramKey, "32")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMaxValue(tmpParam.Maximum)))

	tmpParam.Minimum = 10.0
	value, err = IsFloatValueValid(&tmpParam, paramKey, "22.2")
	assert.Nil(t, err)
	assert.Equal(t, 22.2, value)
	_, err = IsFloatValueValid(&tmpParam, paramKey, "33.3")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))
	_, err = IsFloatValueValid(&tmpParam, paramKey, "-2.2")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))
}
