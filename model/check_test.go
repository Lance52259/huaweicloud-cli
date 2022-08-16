// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"math"
	"testing"
)

func TestCheckNotBodyParamMaxAndMin(t *testing.T) {
	innerParam := meta.InnerParam{
		Position:  ParamPositionQuery,
		ParamType: "integer",
		Maximum:   8,
		Minimum:   3,
	}
	err := checkNotBodyParam("1", innerParam)
	assert.NotNil(t, err)
	err = checkNotBodyParam("5", innerParam)
	assert.Nil(t, err)
	innerParam = meta.InnerParam{
		Position:  ParamPositionQuery,
		ParamType: "number",
		Maximum:   8.8,
		Minimum:   3.3,
	}
	err = checkNotBodyParam("1.1", innerParam)
	assert.NotNil(t, err)
	err = checkNotBodyParam("5.5", innerParam)
	assert.Nil(t, err)
}

func TestCheckNotBodyParam(t *testing.T) {
	innerParam := meta.InnerParam{
		Position: ParamPositionBody,
	}
	err := checkNotBodyParam("123", innerParam)
	assert.Nil(t, err)

	innerParam = meta.InnerParam{
		Position:  ParamPositionQuery,
		ParamType: "string",
		MinLength: 3,
		MaxLength: 8,
	}
	err = checkNotBodyParam("12", innerParam)
	assert.NotNil(t, err)
	err = checkNotBodyParam("NVTMTXKI", innerParam)
	assert.Nil(t, err)

	enum := []interface{}{"aaa", "bbb", "ccc"}
	innerParam = meta.InnerParam{
		Position:  ParamPositionQuery,
		ParamType: "string",
		EnumValue: enum,
	}
	err = checkNotBodyParam("123", innerParam)
	assert.NotNil(t, err)
	err = checkNotBodyParam("aaa", innerParam)
	assert.Nil(t, err)

	innerParam = meta.InnerParam{
		Position:  ParamPositionQuery,
		ParamType: "boolean",
	}
	err = checkNotBodyParam("abc", innerParam)
	assert.NotNil(t, err)
	err = checkNotBodyParam("false", innerParam)
	assert.Nil(t, err)
	err = checkNotBodyParam("1.1", innerParam)
	assert.NotNil(t, err)
	err = checkNotBodyParam("1", innerParam)
	assert.Nil(t, err)

	innerParam.ParamType = util.ParamTypeNonFlag + string(NumberType)
	err = checkNotBodyParam("abc", innerParam)
	assert.Nil(t, err)
}

func TestIsStringValueValid(t *testing.T) {
	tmpParam := meta.InnerParam{
		ParamType: string(StringType),
		ParamName: "adminpass",
		EnumValue: []interface{}{"testKey", "testValue", "test"},
		MaxLength: 10}
	valid := IsStringValueValid(&tmpParam, "testKey")
	assert.Nil(t, valid)
	valid = IsStringValueValid(&tmpParam, "testKey1")
	assert.NotNil(t, valid)
	tmpParam.EnumValue = nil
	valid = IsStringValueValid(&tmpParam, "testValueOne")
	assert.NotNil(t, valid)
	tmpParam.MaxLength = 0
	valid = IsStringValueValid(&tmpParam, "testValueOne")
	assert.Nil(t, valid)
}

func TestIsIntegerValueValid(t *testing.T) {
	tmpParam := meta.InnerParam{ParamName: "test", ParamType: string(IntegerType)}
	_, err := IsIntegerValueValid(&tmpParam, "22")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))

	tmpParam.EnumValue = []interface{}{1, 2, 3}
	value, err := IsIntegerValueValid(&tmpParam, "2")
	assert.Nil(t, err)
	assert.Equal(t, 2, value)
	_, err = IsIntegerValueValid(&tmpParam, "21")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, tmpParam.ParamName, config.BracketSliceToString([]string{"1", "2", "3"})))

	tmpParam.EnumValue = nil
	tmpParam.Minimum = math.MinInt64
	tmpParam.Maximum = math.MaxInt64
	value, err = IsIntegerValueValid(&tmpParam, "22")
	assert.Nil(t, err)
	assert.Equal(t, 22, value)

	tmpParam.Minimum = 10
	tmpParam.Maximum = math.MaxInt64
	_, err = IsIntegerValueValid(&tmpParam, "-2")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMinValue(tmpParam.Minimum)))

	tmpParam.Minimum = math.MinInt64
	tmpParam.Maximum = 30
	_, err = IsIntegerValueValid(&tmpParam, "32")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMaxValue(tmpParam.Maximum)))

	tmpParam.Minimum = 10
	value, err = IsIntegerValueValid(&tmpParam, "22")
	assert.Nil(t, err)
	assert.Equal(t, 22, value)
	_, err = IsIntegerValueValid(&tmpParam, "33")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))
	_, err = IsIntegerValueValid(&tmpParam, "-2")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))
}

func TestIsFloatValueValid(t *testing.T) {
	tmpParam := meta.InnerParam{ParamName: "test", ParamType: string(FloatType)}
	_, err := IsFloatValueValid(&tmpParam, "aa")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, tmpParam.ParamType, tmpParam.ParamName))

	_, err = IsFloatValueValid(&tmpParam, "22.2")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))

	tmpParam.EnumValue = []interface{}{1.1, 2.2, 3.3}
	value, err := IsFloatValueValid(&tmpParam, "2.2")
	assert.Nil(t, err)
	assert.Equal(t, 2.2, value)
	_, err = IsFloatValueValid(&tmpParam, "21.2")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, tmpParam.ParamName, config.BracketSliceToString([]string{"1.1", "2.2", "3.3"})))

	tmpParam.EnumValue = nil
	tmpParam.Minimum = math.MinInt64
	tmpParam.Maximum = math.MaxInt64
	value, err = IsFloatValueValid(&tmpParam, "22.2")
	assert.Nil(t, err)
	assert.Equal(t, 22.2, value)

	tmpParam.Minimum = 10.0
	_, err = IsFloatValueValid(&tmpParam, "2.2")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMinValue(tmpParam.Minimum)))

	tmpParam.Minimum = math.MinInt64
	tmpParam.Maximum = 30.0
	_, err = IsFloatValueValid(&tmpParam, "32")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMaxValue(tmpParam.Maximum)))

	tmpParam.Minimum = 10.0
	value, err = IsFloatValueValid(&tmpParam, "22.2")
	assert.Nil(t, err)
	assert.Equal(t, 22.2, value)
	_, err = IsFloatValueValid(&tmpParam, "33.3")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))
	_, err = IsFloatValueValid(&tmpParam, "-2.2")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))
}
