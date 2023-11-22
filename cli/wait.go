// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"fmt"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"math"
	"sort"
	"strings"
)

const (
	defaultTimeout  = 180
	defaultInterval = 5
	maxTimeout      = 600
	minTimeout      = 1
	maxInterval     = 10
	minInterval     = 2
)

func buildWaitInfo(optionParams common.InputParams) (*model.WaitInfo, error) {
	paramKey, paramValue := config.GetReservedParamValue(optionParams, config.WaiterParam)
	if paramKey == util.NullString {
		return nil, nil
	}
	if paramValue == nil || strings.TrimSpace(paramValue.Value) == util.NullString {
		return nil, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey))
	}
	waitParam := make(map[string]interface{})
	if err := util.ConvertStrToMap(paramValue.Value, &waitParam); err != nil {
		return nil, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_OUTPUT_PARAM_INVAILD_ERROR, paramKey, err.Error()))
	}
	return checkWaitParam(waitParam)
}

func checkWaitParam(waitParam map[string]interface{}) (*model.WaitInfo, error) {
	waitInfo := &model.WaitInfo{}
	if exprValue, ok := waitParam["expr"]; ok {
		expr, ok := exprValue.(string)
		if !ok {
			return waitInfo, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "expr",
				util.GetMessage(util.MSG_PARAM_WAITER_STRING_TYPE_ERROR)))
		}
		waitInfo.Expr = expr
		delete(waitParam, "expr")
	} else {
		return waitInfo, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_OUTPUT_ROWS_EXPRESSION_ERROR, config.WaiterParam, "expr"))
	}

	if toValue, ok := waitParam["to"]; ok {
		to, ok := toValue.(string)
		if !ok {
			return waitInfo, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "to",
				util.GetMessage(util.MSG_PARAM_WAITER_STRING_TYPE_ERROR)))
		}
		waitInfo.To = to
		delete(waitParam, "to")
	} else {
		return waitInfo, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_OUTPUT_ROWS_EXPRESSION_ERROR, config.WaiterParam, "to"))
	}

	if timeOutValue, ok := waitParam["timeout"]; ok {
		timeout, err := checkTimeout(timeOutValue)
		if err != nil {
			return waitInfo, err
		}
		waitInfo.Timeout = timeout
		delete(waitParam, "timeout")
	} else {
		waitInfo.Timeout = defaultTimeout
	}

	if intervalValue, ok := waitParam["interval"]; ok {
		interval, err := checkInterval(intervalValue)
		if err != nil {
			return waitInfo, err
		}
		waitInfo.Interval = interval
		delete(waitParam, "interval")
	} else {
		waitInfo.Interval = defaultInterval
	}

	return waitInfo, checkExtraParam(waitParam)
}

func checkTimeout(timeOutValue interface{}) (int, error) {
	timeoutFloat, ok := timeOutValue.(float64)
	if !ok || timeoutFloat != math.Trunc(timeoutFloat) {
		return 0, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "timeout",
			util.GetMessage(util.MSG_PARAM_WAITER_INT_TYPE_ERROR)))
	}
	timeout := int(timeoutFloat)
	if timeout < minTimeout || timeout > maxTimeout {
		return 0, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "timeout",
			fmt.Sprintf("Min.: %d; max.: %d", minTimeout, maxTimeout)))
	}
	return timeout, nil
}

func checkInterval(intervalValue interface{}) (int, error) {
	intervalFloat, ok := intervalValue.(float64)
	if !ok || intervalFloat != math.Trunc(intervalFloat) {
		return 0, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "interval",
			util.GetMessage(util.MSG_PARAM_WAITER_INT_TYPE_ERROR)))
	}
	interval := int(intervalFloat)
	if interval < minInterval || interval > maxInterval {
		return 0, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "interval",
			fmt.Sprintf("Min.: %d; max.: %d", minInterval, maxInterval)))
	}
	return interval, nil
}

func checkExtraParam(waitParam map[string]interface{}) error {
	if len(waitParam) <= 0 {
		return nil
	}
	keys := getMapKeys(waitParam)
	// 避免用户输入错误参数过多导致报错信息过长，此处最多提示5个不合法参数
	if len(keys) > 5 {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_UNKNOWN_KEY_ERROR, config.WaiterParam,
			strings.Join(keys[:5], util.Comma)+config.Ellipsis))
	}
	return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_UNKNOWN_KEY_ERROR, config.WaiterParam,
		strings.Join(keys, util.Comma)))
}

func getMapKeys(m map[string]interface{}) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
