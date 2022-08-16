// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"math"
	"strconv"
	"strings"
)

func checkNotBodyParam(paramValue string, innerParam meta.InnerParam) error {
	// 非body体参数校验
	if ParamPosition(innerParam.Position) != Body {
		if strings.HasPrefix(innerParam.ParamType, util.ParamTypeNonFlag) {
			return nil
		}
		if innerParam.ParamType == string(StringType) {
			return IsStringValueValid(&innerParam, paramValue)
		} else if innerParam.ParamType == string(IntegerType) {
			_, err := IsIntegerValueValid(&innerParam, paramValue)
			return err
		} else if innerParam.ParamType == string(FloatType) || innerParam.ParamType == string(NumberType) {
			_, err := IsFloatValueValid(&innerParam, paramValue)
			return err
		} else if innerParam.ParamType == string(BooleanType) {
			return IsBoolValueValid(&innerParam, paramValue)
		}
	}
	return nil
}

// 校验string类型的参数的枚举值和长度
func IsStringValueValid(paramStruct *meta.InnerParam, paramValue string) error {
	if paramValue == util.ParamWithEmptyValue {
		paramValue = util.NullString
	}
	if len(paramStruct.EnumValue) > 0 {
		return checkEnumValue(paramStruct, paramValue)
	}

	if paramStruct.MinLength == 0 && paramStruct.MaxLength == 0 {
		return nil
	}
	valueLen := len(paramValue)
	if paramStruct.MinLength > 0 && paramStruct.MaxLength <= 0 {
		if float64(valueLen) < paramStruct.MinLength {
			return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_LENGTH_ERROR, paramStruct.ParamName, convertMinValue(paramStruct.MinLength)))
		}
		return nil
	}
	if float64(valueLen) < paramStruct.MinLength || float64(valueLen) > paramStruct.MaxLength {
		return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_LENGTH_ERROR, paramStruct.ParamName, convertMinAndMaxValue(paramStruct.MinLength, paramStruct.MaxLength)))
	}
	return nil
}

// 校验是否符合枚举值
func checkEnumValue(paramStruct *meta.InnerParam, paramValue string) error {
	enumList := make([]string, len(paramStruct.EnumValue))
	for key, enumValue := range paramStruct.EnumValue {
		enumStr, err := util.InterfaceToString(paramStruct.ParamName, enumValue)
		if err != nil {
			continue
		}
		enumList[key] = enumStr
		if paramValue == enumStr {
			return nil
		}
	}
	return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, paramStruct.ParamName, config.BracketSliceToString(enumList)))
}

// 校验float类型参数的最大和最小值
func IsFloatValueValid(paramStruct *meta.InnerParam, paramValue string) (float64, error) {
	value, err := strconv.ParseFloat(paramValue, floatCount)
	if err != nil {
		return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, paramStruct.ParamType, paramStruct.ParamName))
	}
	if len(paramStruct.EnumValue) > 0 {
		return value, checkEnumValue(paramStruct, paramValue)
	}
	if paramStruct.Minimum != math.MinInt64 && value < paramStruct.Minimum {
		if paramStruct.Maximum == math.MaxInt64 {
			return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramStruct.ParamName, convertMinValue(paramStruct.Minimum)))
		}
		return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramStruct.ParamName, convertMinAndMaxValue(paramStruct.Minimum, paramStruct.Maximum)))
	}
	if paramStruct.Maximum != math.MaxInt64 && value > paramStruct.Maximum {
		if paramStruct.Minimum == math.MinInt64 {
			return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramStruct.ParamName, convertMaxValue(paramStruct.Maximum)))
		}
		return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramStruct.ParamName, convertMinAndMaxValue(paramStruct.Minimum, paramStruct.Maximum)))
	}
	return value, nil
}

// 校验Integer类型参数的最大和最小值
func IsIntegerValueValid(paramStruct *meta.InnerParam, paramValue string) (int, error) {
	value, err := strconv.Atoi(paramValue)
	if err != nil {
		return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, paramStruct.ParamType, paramStruct.ParamName))
	}
	if len(paramStruct.EnumValue) > 0 {
		return value, checkEnumValue(paramStruct, paramValue)
	}
	if paramStruct.Minimum != math.MinInt64 && float64(value) < paramStruct.Minimum {
		if paramStruct.Maximum == math.MaxInt64 {
			return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramStruct.ParamName, convertMinValue(paramStruct.Minimum)))
		}
		return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramStruct.ParamName, convertMinAndMaxValue(paramStruct.Minimum, paramStruct.Maximum)))
	}
	if paramStruct.Maximum != math.MaxInt64 && float64(value) > paramStruct.Maximum {
		if paramStruct.Minimum == math.MinInt64 {
			return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramStruct.ParamName, convertMaxValue(paramStruct.Maximum)))
		}
		return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramStruct.ParamName, convertMinAndMaxValue(paramStruct.Minimum, paramStruct.Maximum)))
	}
	return value, nil
}

func convertMinValue(min float64) string {
	return fmt.Sprintf("Min.: %s", strconv.FormatFloat(min, 'f', -1, 64))
}

func convertMaxValue(min float64) string {
	return fmt.Sprintf("Max.: %s", strconv.FormatFloat(min, 'f', -1, 64))
}

func convertMinAndMaxValue(min, max float64) string {
	return fmt.Sprintf("Min.: %s; max.: %s", strconv.FormatFloat(min, 'f', -1, 64), strconv.FormatFloat(max, 'f', -1, 64))
}

// 校验bool类型的参数
func IsBoolValueValid(paramStruct *meta.InnerParam, paramValue string) error {
	_, err := strconv.ParseBool(paramValue)
	if err != nil {
		return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, paramStruct.ParamType, paramStruct.ParamName))
	}
	return nil
}
