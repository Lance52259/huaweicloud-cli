// Package model
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2024. All rights reserved.
package model

import (
	"errors"
	"fmt"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// 非body体参数校验
func checkNotBodyParam(innerParam common.InnerParam, paramKey, paramValue string) error {
	if ParamPosition(innerParam.Position) == Body || strings.HasPrefix(innerParam.ParamType, util.ParamTypeNonFlag) {
		return nil
	}
	_, err := IsBaseTypeValueValid(&innerParam, innerParam.ParamType, paramKey, paramValue)
	return err
}

// IsStringValueValid 校验string类型的参数的枚举值和长度
func IsStringValueValid(apiParam *common.InnerParam, paramKey, paramValue string) error {
	if len(apiParam.EnumValue) > 0 {
		return checkEnumValue(apiParam, paramKey, paramValue)
	}

	if apiParam.MinLength == 0 && apiParam.MaxLength == 0 {
		return nil
	}
	valueLen := len(paramValue)
	if apiParam.MinLength > 0 && apiParam.MaxLength <= 0 {
		// 最大长度小于等于零，标识只定义了最小长度，错误信息中不提示最大长度的内容，避免引起用户误解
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
func checkEnumValue(param *common.InnerParam, paramKey, paramValue string) error {
	name := param.GetParamName()
	enumList := make([]string, len(param.EnumValue))
	for enumKey, enumValue := range param.EnumValue {
		enumStr, err := util.InterfaceToString(name, enumValue)
		if err != nil {
			continue
		}
		enumList[enumKey] = enumStr
		if paramValue == enumStr {
			return nil
		}
	}
	return errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, paramKey, util.BracketJoined(enumList)))
}

// IsFloatValueValid 校验float类型参数的最大和最小值
func IsFloatValueValid(apiParam *common.InnerParam, paramKey, paramValue string) (float64, error) {
	value, err := strconv.ParseFloat(paramValue, 64)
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

// IsIntegerValueValid 校验Integer类型参数的最大和最小值
func IsIntegerValueValid(apiParam *common.InnerParam, paramKey, paramValue string) (int, error) {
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

// IsBoolValueValid 校验bool类型的参数值是否合法
func IsBoolValueValid(apiParam *common.InnerParam, paramKey, paramValue string) (bool, error) {
	boolValue, err := strconv.ParseBool(paramValue)
	if err != nil {
		return boolValue, errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, apiParam.ParamType, paramKey))
	}
	return boolValue, nil
}

// IsBaseTypeValueValid 校验基础类型的参数值是否合法
func IsBaseTypeValueValid(innerParam *common.InnerParam, paramType, paramKey, paramValue string) (interface{}, error) {
	switch paramType {
	case string(StringType), string(FileType):
		return paramValue, IsStringValueValid(innerParam, paramKey, paramValue)
	case string(IntegerType):
		return IsIntegerValueValid(innerParam, paramKey, paramValue)
	case string(NumberType), string(FloatType):
		return IsFloatValueValid(innerParam, paramKey, paramValue)
	case string(BooleanType):
		return IsBoolValueValid(innerParam, paramKey, paramValue)
	default:
		return paramValue, nil
	}
}

// GetRowParamType 获取参数的原始类型:数组类型参数的最里层的参数类型
func GetRowParamType(paramType string) string {
	if !IsArrayParamType(paramType) {
		return paramType
	}
	compile := regexp.MustCompile("array<(.*)>")
	for IsArrayParamType(paramType) {
		subMatch := compile.FindStringSubmatch(paramType)
		if len(subMatch) == 2 {
			paramType = subMatch[1]
		} else {
			return paramType
		}
	}
	return paramType
}
