// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package cli

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
	"net/http"
	"testing"
	"time"
)

func TestBuildWaitInfo(t *testing.T) {
	wait, err := buildWaitInfo(nil)
	assert.Nil(t, wait)
	assert.Nil(t, err)

	optionParams := common.InputParams{config.WaiterParam: nil}
	wait, err = buildWaitInfo(optionParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR,
		config.WaiterParam)))

	optionParams[config.WaiterParam] = &common.InputParam{Value: util.NullString}
	wait, err = buildWaitInfo(optionParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR,
		config.WaiterParam)))

	optionParams[config.WaiterParam] = &common.InputParam{Value: "test"}
	wait, err = buildWaitInfo(optionParams)
	assert.Nil(t, wait)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_OUTPUT_PARAM_INVAILD_ERROR,
		config.WaiterParam, "invalid character 'e' in literal true (expecting 'r')")))

	optionParams[config.WaiterParam] = &common.InputParam{Value: `{"expr":"length(vpcs)","to":"5","timeout":40}`}
	wait, err = buildWaitInfo(optionParams)
	assert.Equal(t, "length(vpcs)", wait.Expr)
	assert.Equal(t, "5", wait.To)
	assert.Equal(t, 40, wait.Timeout)
	assert.Equal(t, defaultInterval, wait.Interval)
	assert.Nil(t, err)
}

func TestCheckWaitParam_Required(t *testing.T) {
	wait, err := checkWaitParam(nil)
	assert.Equal(t, util.NullString, wait.Expr)
	assert.Equal(t, util.NullString, wait.To)
	assert.Equal(t, 0, wait.Timeout)
	assert.Equal(t, 0, wait.Interval)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_OUTPUT_ROWS_EXPRESSION_ERROR,
		config.WaiterParam, "expr")))

	waitParam := make(map[string]interface{})
	waitParam["expr"] = 1
	wait, err = checkWaitParam(waitParam)
	assert.Equal(t, util.NullString, wait.Expr)
	assert.Equal(t, util.NullString, wait.To)
	assert.Equal(t, 0, wait.Timeout)
	assert.Equal(t, 0, wait.Interval)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "expr",
		util.GetMessage(util.MSG_PARAM_WAITER_STRING_TYPE_ERROR))))
	assert.Len(t, waitParam, 1)

	waitParam["expr"] = "len(vpcs)"
	wait, err = checkWaitParam(waitParam)
	assert.Equal(t, "len(vpcs)", wait.Expr)
	assert.Equal(t, util.NullString, wait.To)
	assert.Equal(t, 0, wait.Timeout)
	assert.Equal(t, 0, wait.Interval)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_OUTPUT_ROWS_EXPRESSION_ERROR,
		config.WaiterParam, "to")))
	assert.Len(t, waitParam, 0)

	waitParam["expr"] = "len(vpcs)"
	waitParam["to"] = 1
	wait, err = checkWaitParam(waitParam)
	assert.Equal(t, "len(vpcs)", wait.Expr)
	assert.Equal(t, util.NullString, wait.To)
	assert.Equal(t, 0, wait.Timeout)
	assert.Equal(t, 0, wait.Interval)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "to",
		util.GetMessage(util.MSG_PARAM_WAITER_STRING_TYPE_ERROR))))
	assert.Len(t, waitParam, 1)

	waitParam["expr"] = "len(vpcs)"
	waitParam["to"] = "5"
	wait, err = checkWaitParam(waitParam)
	assert.Equal(t, "len(vpcs)", wait.Expr)
	assert.Equal(t, "5", wait.To)
	assert.Equal(t, 180, wait.Timeout)
	assert.Equal(t, 5, wait.Interval)
	assert.Nil(t, err)
	assert.Len(t, waitParam, 0)
}

func TestCheckWaitParam_Timeout(t *testing.T) {
	waitParam := make(map[string]interface{})
	waitParam["expr"] = "len(vpcs)"
	waitParam["to"] = "5"
	waitParam["timeout"] = "5"
	wait, err := checkWaitParam(waitParam)
	assert.Equal(t, "len(vpcs)", wait.Expr)
	assert.Equal(t, "5", wait.To)
	assert.Equal(t, 0, wait.Timeout)
	assert.Equal(t, 0, wait.Interval)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "timeout",
		util.GetMessage(util.MSG_PARAM_WAITER_INT_TYPE_ERROR))))
	assert.Len(t, waitParam, 1)

	waitParam["expr"] = "len(vpcs)"
	waitParam["to"] = "5"
	waitParam["timeout"] = 5.5
	wait, err = checkWaitParam(waitParam)
	assert.Equal(t, "len(vpcs)", wait.Expr)
	assert.Equal(t, "5", wait.To)
	assert.Equal(t, 0, wait.Timeout)
	assert.Equal(t, 0, wait.Interval)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "timeout",
		util.GetMessage(util.MSG_PARAM_WAITER_INT_TYPE_ERROR))))
	assert.Len(t, waitParam, 1)

	waitParam["expr"] = "len(vpcs)"
	waitParam["to"] = "5"
	waitParam["timeout"] = float64(0)
	wait, err = checkWaitParam(waitParam)
	assert.Equal(t, "len(vpcs)", wait.Expr)
	assert.Equal(t, "5", wait.To)
	assert.Equal(t, 0, wait.Timeout)
	assert.Equal(t, 0, wait.Interval)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "timeout",
		fmt.Sprintf("Min.: %d; max.: %d", minTimeout, maxTimeout))))
	assert.Len(t, waitParam, 1)

	waitParam["expr"] = "len(vpcs)"
	waitParam["to"] = "5"
	waitParam["timeout"] = float64(5)
	wait, err = checkWaitParam(waitParam)
	assert.Equal(t, "len(vpcs)", wait.Expr)
	assert.Equal(t, "5", wait.To)
	assert.Equal(t, 5, wait.Timeout)
	assert.Equal(t, 5, wait.Interval)
	assert.Nil(t, err)
	assert.Len(t, waitParam, 0)
}

func TestCheckWaitParam_Interval(t *testing.T) {
	waitParam := make(map[string]interface{})
	waitParam["expr"] = "len(vpcs)"
	waitParam["to"] = "5"
	waitParam["timeout"] = float64(5)
	waitParam["interval"] = "2"
	wait, err := checkWaitParam(waitParam)
	assert.Equal(t, 5, wait.Timeout)
	assert.Equal(t, 0, wait.Interval)
	assert.Equal(t, "len(vpcs)", wait.Expr)
	assert.Equal(t, "5", wait.To)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "interval",
		util.GetMessage(util.MSG_PARAM_WAITER_INT_TYPE_ERROR))))
	assert.Len(t, waitParam, 1)

	waitParam["expr"] = "len(vpcs)"
	waitParam["to"] = "5"
	waitParam["timeout"] = float64(5)
	waitParam["interval"] = 2.2
	wait, err = checkWaitParam(waitParam)
	assert.Equal(t, "len(vpcs)", wait.Expr)
	assert.Equal(t, "5", wait.To)
	assert.Equal(t, 5, wait.Timeout)
	assert.Equal(t, 0, wait.Interval)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "interval",
		util.GetMessage(util.MSG_PARAM_WAITER_INT_TYPE_ERROR))))
	assert.Len(t, waitParam, 1)

	waitParam["expr"] = "len(vpcs)"
	waitParam["to"] = "5"
	waitParam["timeout"] = float64(5)
	waitParam["interval"] = float64(11)
	wait, err = checkWaitParam(waitParam)
	assert.Equal(t, "len(vpcs)", wait.Expr)
	assert.Equal(t, "5", wait.To)
	assert.Equal(t, 5, wait.Timeout)
	assert.Equal(t, 0, wait.Interval)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "interval",
		fmt.Sprintf("Min.: %d; max.: %d", minInterval, maxInterval))))
	assert.Len(t, waitParam, 1)

	waitParam["expr"] = "len(vpcs)"
	waitParam["to"] = "5"
	waitParam["timeout"] = float64(5)
	waitParam["interval"] = float64(2)
	wait, err = checkWaitParam(waitParam)
	assert.Equal(t, "len(vpcs)", wait.Expr)
	assert.Equal(t, "5", wait.To)
	assert.Equal(t, 5, wait.Timeout)
	assert.Equal(t, 2, wait.Interval)
	assert.Nil(t, err)
	assert.Len(t, waitParam, 0)
}

func TestCheckWaitParam_Extra_Param(t *testing.T) {
	waitParam := map[string]interface{}{"expr": "len(vpcs)", "to": "5", "timeout": float64(5), "interval": float64(2), "extraParam1": "1"}
	wait, err := checkWaitParam(waitParam)
	assert.Equal(t, "len(vpcs)", wait.Expr)
	assert.Equal(t, "5", wait.To)
	assert.Equal(t, 5, wait.Timeout)
	assert.Equal(t, 2, wait.Interval)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_UNKNOWN_KEY_ERROR,
		config.WaiterParam, "extraParam1")))
	assert.Len(t, waitParam, 1)

	waitParam = map[string]interface{}{"expr": "len(vpcs)", "to": "5", "timeout": float64(5), "interval": float64(2),
		"extraParam1": "1", "extraParam2": "2", "extraParam3": "3", "extraParam4": "4"}
	wait, err = checkWaitParam(waitParam)
	assert.Equal(t, "len(vpcs)", wait.Expr)
	assert.Equal(t, "5", wait.To)
	assert.Equal(t, 5, wait.Timeout)
	assert.Equal(t, 2, wait.Interval)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_UNKNOWN_KEY_ERROR,
		config.WaiterParam, "extraParam1,extraParam2,extraParam3,extraParam4")))
	assert.Len(t, waitParam, 4)

	waitParam = map[string]interface{}{"expr": "len(vpcs)", "to": "5", "timeout": float64(5), "interval": float64(2),
		"extraParam1": "1", "extraParam2": "2", "extraParam3": "3", "extraParam4": "4", "extraParam5": "5", "extraParam6": "6"}
	wait, err = checkWaitParam(waitParam)
	assert.Equal(t, "len(vpcs)", wait.Expr)
	assert.Equal(t, "5", wait.To)
	assert.Equal(t, 5, wait.Timeout)
	assert.Equal(t, 2, wait.Interval)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_UNKNOWN_KEY_ERROR,
		config.WaiterParam, "extraParam1,extraParam2,extraParam3,extraParam4,extraParam5...")))
	assert.Len(t, waitParam, 6)
}

func TestCheckTimeout(t *testing.T) {
	timeout, err := checkTimeout("5")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "timeout",
		util.GetMessage(util.MSG_PARAM_WAITER_INT_TYPE_ERROR))))
	assert.Equal(t, 0, timeout)

	timeout, err = checkTimeout(5.5)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "timeout",
		util.GetMessage(util.MSG_PARAM_WAITER_INT_TYPE_ERROR))))
	assert.Equal(t, 0, timeout)

	timeout, err = checkTimeout(float64(-1))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "timeout",
		fmt.Sprintf("Min.: %d; max.: %d", minTimeout, maxTimeout))))
	assert.Equal(t, 0, timeout)

	timeout, err = checkTimeout(float64(601))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "timeout",
		fmt.Sprintf("Min.: %d; max.: %d", minTimeout, maxTimeout))))
	assert.Equal(t, 0, timeout)

	timeout, err = checkTimeout(float64(600))
	assert.Nil(t, err)
	assert.Equal(t, 600, timeout)

	timeout, err = checkTimeout(float64(1))
	assert.Nil(t, err)
	assert.Equal(t, 1, timeout)
}

func TestCheckInterval(t *testing.T) {
	interval, err := checkInterval("5")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "interval",
		util.GetMessage(util.MSG_PARAM_WAITER_INT_TYPE_ERROR))))
	assert.Equal(t, 0, interval)

	interval, err = checkInterval(5.5)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "interval",
		util.GetMessage(util.MSG_PARAM_WAITER_INT_TYPE_ERROR))))
	assert.Equal(t, 0, interval)

	interval, err = checkInterval(float64(1))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "interval",
		fmt.Sprintf("Min.: %d; max.: %d", minInterval, maxInterval))))
	assert.Equal(t, 0, interval)

	interval, err = checkInterval(float64(11))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "interval",
		fmt.Sprintf("Min.: %d; max.: %d", minInterval, maxInterval))))
	assert.Equal(t, 0, interval)

	interval, err = checkInterval(float64(10))
	assert.Nil(t, err)
	assert.Equal(t, 10, interval)

	interval, err = checkInterval(float64(2))
	assert.Nil(t, err)
	assert.Equal(t, 2, interval)
}

func TestCheckExtraParam(t *testing.T) {
	err := checkExtraParam(nil)
	assert.Nil(t, err)

	err = checkExtraParam(map[string]interface{}{})
	assert.Nil(t, err)

	waitParam := map[string]interface{}{"extraParam1": "1"}
	err = checkExtraParam(waitParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_UNKNOWN_KEY_ERROR,
		config.WaiterParam, "extraParam1")))

	waitParam = map[string]interface{}{"extraParam1": "1", "extraParam2": "2", "extraParam3": "3", "extraParam4": "4"}
	err = checkExtraParam(waitParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_UNKNOWN_KEY_ERROR,
		config.WaiterParam, "extraParam1,extraParam2,extraParam3,extraParam4")))

	waitParam = map[string]interface{}{"extraParam1": "1", "extraParam2": "2", "extraParam3": "3", "extraParam4": "4",
		"extraParam5": "5", "extraParam6": "6"}
	err = checkExtraParam(waitParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_UNKNOWN_KEY_ERROR,
		config.WaiterParam, "extraParam1,extraParam2,extraParam3,extraParam4,extraParam5...")))
}

func TestGetMapKeys(t *testing.T) {
	key := getMapKeys(nil)
	assert.Len(t, key, 0)

	key = getMapKeys(map[string]interface{}{})
	assert.Len(t, key, 0)

	waitParam := map[string]interface{}{"extraParam1": "1"}
	key = getMapKeys(waitParam)
	assert.Equal(t, key, []string{"extraParam1"})

	waitParam = map[string]interface{}{"extraParam1": "1", "extraParam2": "2", "extraParam3": "3", "extraParam4": "4"}
	key = getMapKeys(waitParam)
	assert.Equal(t, key, []string{"extraParam1", "extraParam2", "extraParam3", "extraParam4"})

	waitParam = map[string]interface{}{"extraParam1": "1", "extraParam2": "2", "extraParam3": "3", "extraParam4": "4",
		"extraParam5": "5", "extraParam6": "6"}
	key = getMapKeys(waitParam)
	assert.Equal(t, key, []string{"extraParam1", "extraParam2", "extraParam3", "extraParam4", "extraParam5", "extraParam6"})
}

func TestWaitExecute(t *testing.T) {
	bodyStr := `{"vpcs": [{"name": "test"}]}`
	resp := &http.Response{Body: io.NopCloser(bytes.NewBufferString(bodyStr))}
	ctx := model.NewContext()
	ctx.Command.Wait = &model.WaitInfo{Expr: "request_id", To: "0"}
	ctx.Command.Output = config.BuildInitOutputInfo()
	waitExecute(ctx, resp, model.CLIRequest{})

	bodyStr = `{"request_id": 0,"vpcs": [{"name": "test"}]}`
	resp.StatusCode = 200
	resp.Body = io.NopCloser(bytes.NewBufferString(bodyStr))
	waitExecute(ctx, resp, model.CLIRequest{})
}

func TestParseRspForWait(t *testing.T) {
	resp := &http.Response{}
	waiter := &model.WaitInfo{Expr: "aa", To: "0"}
	wait, success, err := parseRspForWait(resp, waiter, time.Now().Unix())
	assert.False(t, wait)
	assert.False(t, success)
	util.EqualError(t, err, util.GetMessage(util.MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))

	bodyStr := `{"request_id": 0,"vpcs": [{"name": "test"}]}`
	resp.StatusCode = 200
	resp.Body = io.NopCloser(bytes.NewBufferString(bodyStr))
	wait, success, err = parseRspForWait(resp, waiter, time.Now().Unix())
	assert.False(t, wait)
	assert.False(t, success)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_WAITER_ERROR, "expr",
		reBuildError(util.GetMessage(util.MSG_EMPTY_DATA_TO_PRINT_ERROR)))))

	waiter.Expr = "request_id"
	wait, success, err = parseRspForWait(resp, waiter, time.Now().Unix())
	assert.False(t, wait)
	assert.True(t, success)
	assert.Nil(t, err)

	waiter.To = "request_id"
	wait, success, err = parseRspForWait(resp, waiter, int64(0))
	assert.False(t, wait)
	assert.False(t, success)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithThreeParam(util.MSG_WAITER_TIMEOUT_ERROR,
		waiter.Expr, "0", "request_id")))
}

func TestReBuildError(t *testing.T) {
	errMsg := util.GetMessageWithOneParam(util.MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, util.GetMessage(util.MSG_EMPTY_DATA_TO_PRINT_ERROR))
	assert.Equal(t, util.GetMessage(util.MSG_EMPTY_DATA_TO_PRINT_ERROR), reBuildError(errMsg))

	errMsg = util.GetMessageWithOneParam(util.MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, util.GetMessageWithTwoParam(
		util.MSG_OUTPUT_ROWS_EXPRESSION_ERROR, util.QueryParam, util.RightBracket))
	assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_OUTPUT_ROWS_EXPRESSION_ERROR, "expr", util.RightBracket),
		reBuildError(errMsg))
}
