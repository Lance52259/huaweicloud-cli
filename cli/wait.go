// Package cli
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/jmespath/go-jmespath"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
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

func waitExecute(ctx *model.Context, response *http.Response, cliRequest model.CLIRequest) {
	finishTime := time.Now().Unix() + int64(ctx.Command.Wait.Timeout)
	wg := &sync.WaitGroup{}
	wg.Add(1)
	// 用来通知协程结束
	sig := make(chan struct{})
	defer close(sig)
	firstWait := true
	tempDebugMode := util.DebugMode
	var isNeedWait, waitSuccess bool
	var err error
	for {
		isNeedWait, waitSuccess, err = parseRspForWait(response, ctx.Command.Wait, finishTime)
		if !isNeedWait {
			break
		}
		if firstWait {
			go func() {
				util.SpinnerDuringBusy(sig, util.GetMessage(util.MSG_WAITER_WAITING_TIPS))
				wg.Done()
			}()
			// 避免for循环过程中打印过多debug信息，设置DebugMode为false
			util.DebugMode = false
			firstWait = false
		}
		time.Sleep(time.Duration(ctx.Command.Wait.Interval) * time.Second)
		response, err = restInvoke(&cliRequest, &(ctx.DebugRequest), ctx.Command.Profile, ctx.Write)
		if err != nil {
			util.Errorln(err)
			break
		}
	}
	if !firstWait {
		// 向通道发送数据，通知spinner停止，并删除等待打印痕迹
		sig <- struct{}{}
		wg.Wait()
	}
	if err != nil {
		util.Errorln(err)
	}
	if waitSuccess {
		util.Infoln(util.GetMessageWithTwoParam(util.MSG_WAITER_WAITING_SUCCESS, ctx.Command.Wait.Expr, ctx.Command.Wait.To))
	} else {
		util.Warnln(util.GetMessage(util.MSG_WAITER_EXPR_ERROR))
	}
	util.DebugMode = tempDebugMode
}

func parseRspForWait(response *http.Response, waiter *model.WaitInfo, finishTime int64) (isNeedWait bool, waitSuccess bool, err error) {
	originBody, err := util.GetResponseBody(response, true)
	if err != nil {
		return false, false, err
	}
	defer func() {
		// 把response的body内容重新写入，供后续读取
		response.Body = io.NopCloser(bytes.NewBuffer(originBody))
	}()

	var data interface{}
	if err := util.ConvertStrToMap(string(originBody), &data); err != nil {
		return false, false, buildExprParseErr(err)
	}

	rawValue, err := getSpecifiedValueForWaiter(waiter.Expr, data)
	if err != nil {
		return false, false, buildExprParseErr(err)
	}

	result := convertToComparableString(rawValue)
	if result == waiter.To {
		return false, true, nil
	}
	if time.Now().Unix() > finishTime {
		return false, false, buildTimeoutErr(waiter.Expr, result, waiter.To)
	}
	return true, false, nil
}

func buildExprParseErr(err error) error {
	detail := reBuildError(err.Error())
	msg := util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "expr", detail)
	return util.UseTagError(msg)
}

func buildTimeoutErr(expr, actual, expected string) error {
	msg := util.GetMessageWithThreeParam(util.MSG_WAITER_TIMEOUT_ERROR, expr, actual, expected)
	return util.OpenApiTagError(msg)
}

func getSpecifiedValueForWaiter(expr string, data interface{}) (interface{}, error) {
	result, err := jmespath.Search(expr, data)
	if err != nil {
		return nil, err
	}
	return result, nil
}

func convertToComparableString(value interface{}) string {
	// JMESPath 从 map[string]interface{}（JSON 解析结果）中取值，Go 的 encoding/json 会将所有 JSON number 解码为 float64，
	// 无需补充诸如 int/int64/float32等类型。
	switch v := value.(type) {
	case string:
		return v
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case bool:
		return strconv.FormatBool(v)
	case nil:
		return "null"
	default:
		// waiter 是标量等值比较，array/object 无法有意义地匹配目标字符串
		return fmt.Sprintf("<unsupported type: %T>", v)
	}
}

func reBuildError(errMsg string) string {
	// JMESPath库抛出的原始错误带有冗长的固定前缀且使用内部参数名query，剥离前缀并将参数名统一替换为waiter对外暴露的expr便于用户定位问题。
	newErrMsg := strings.TrimPrefix(errMsg, util.GetMessageWithOneParam(util.MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, util.NullString))
	return strings.ReplaceAll(newErrMsg, util.QueryParam, "expr")
}
