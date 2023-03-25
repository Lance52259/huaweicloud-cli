// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"errors"
	"fmt"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"math"
	"strconv"
	"strings"
)

func checkNotBodyParam(innerParam meta.InnerParam, paramKey, paramValue string) error {
	// 非body体参数校验
	if ParamPosition(innerParam.Position) != Body {
		if strings.HasPrefix(innerParam.ParamType, util.ParamTypeNonFlag) {
			return nil
		}
		if innerParam.ParamType == string(StringType) {
			return IsStringValueValid(&innerParam, paramKey, paramValue)
		} else if innerParam.ParamType == string(IntegerType) {
			_, err := IsIntegerValueValid(&innerParam, paramKey, paramValue)
			return err
		} else if innerParam.ParamType == string(FloatType) || innerParam.ParamType == string(NumberType) {
			_, err := IsFloatValueValid(&innerParam, paramKey, paramValue)
			return err
		} else if innerParam.ParamType == string(BooleanType) {
			return IsBoolValueValid(&innerParam, paramKey, paramValue)
		}
	}
	return nil
}

// 校验string类型的参数的枚举值和长度
func IsStringValueValid(apiParam *meta.InnerParam, paramKey, paramValue string) error {
	if paramValue == util.ParamWithEmptyValue {
		paramValue = util.NullString
	}
	if len(apiParam.EnumValue) > 0 {
		return checkEnumValue(apiParam, paramKey, paramValue)
	}

	if apiParam.MinLength == 0 && apiParam.MaxLength == 0 {
		return nil
	}
	valueLen := len(paramValue)
	if apiParam.MinLength > 0 && apiParam.MaxLength <= 0 {
		if float64(valueLen) < apiParam.MinLength {
			return errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_LENGTH_ERROR, paramKey, convertMinValue(apiParam.MinLength)))
		}
		return nil
	}
	if float64(valueLen) < apiParam.MinLength || float64(valueLen) > apiParam.MaxLength {
		return errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_LENGTH_ERROR, paramKey, convertMinAndMaxValue(apiParam.MinLength, apiParam.MaxLength)))
	}
	return nil
}

// 校验是否符合枚举值
func checkEnumValue(paramStruct *meta.InnerParam, paramKey, paramValue string) error {
	enumList := make([]string, len(paramStruct.EnumValue))
	for enumKey, enumValue := range paramStruct.EnumValue {
		enumStr, err := util.InterfaceToString(paramStruct.ParamName, enumValue)
		if err != nil {
			continue
		}
		enumList[enumKey] = enumStr
		if paramValue == enumStr {
			return nil
		}
	}
	return errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, paramKey, util.BracketSliceToString(enumList)))
}

// 校验float类型参数的最大和最小值
func IsFloatValueValid(apiParam *meta.InnerParam, paramKey, paramValue string) (float64, error) {
	value, err := strconv.ParseFloat(paramValue, floatCount)
	if err != nil {
		return 0, errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, apiParam.ParamType, paramKey))
	}
	if len(apiParam.EnumValue) > 0 {
		return value, checkEnumValue(apiParam, paramKey, paramValue)
	}
	if apiParam.Minimum != math.MinInt64 && value < apiParam.Minimum {
		if apiParam.Maximum == math.MaxInt64 {
			return 0, errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinValue(apiParam.Minimum)))
		}
		return 0, errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(apiParam.Minimum, apiParam.Maximum)))
	}
	if apiParam.Maximum != math.MaxInt64 && value > apiParam.Maximum {
		if apiParam.Minimum == math.MinInt64 {
			return 0, errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMaxValue(apiParam.Maximum)))
		}
		return 0, errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(apiParam.Minimum, apiParam.Maximum)))
	}
	return value, nil
}

// 校验Integer类型参数的最大和最小值
func IsIntegerValueValid(apiParam *meta.InnerParam, paramKey, paramValue string) (int, error) {
	value, err := strconv.Atoi(paramValue)
	if err != nil {
		return 0, errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, apiParam.ParamType, paramKey))
	}
	if len(apiParam.EnumValue) > 0 {
		return value, checkEnumValue(apiParam, paramKey, paramValue)
	}
	if apiParam.Minimum != math.MinInt64 && float64(value) < apiParam.Minimum {
		if apiParam.Maximum == math.MaxInt64 {
			return 0, errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinValue(apiParam.Minimum)))
		}
		return 0, errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(apiParam.Minimum, apiParam.Maximum)))
	}
	if apiParam.Maximum != math.MaxInt64 && float64(value) > apiParam.Maximum {
		if apiParam.Minimum == math.MinInt64 {
			return 0, errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMaxValue(apiParam.Maximum)))
		}
		return 0, errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, convertMinAndMaxValue(apiParam.Minimum, apiParam.Maximum)))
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
func IsBoolValueValid(apiParam *meta.InnerParam, paramKey, paramValue string) error {
	_, err := strconv.ParseBool(paramValue)
	if err != nil {
		return errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, apiParam.ParamType, paramKey))
	}
	return nil
}
