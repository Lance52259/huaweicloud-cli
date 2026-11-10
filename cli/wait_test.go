// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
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

	// 不存在的字段被 JMESPath 解析为 nil，转换为 "null"，与 "0" 不匹配时应继续等待而非报错
	bodyStr := `{"request_id": 0,"vpcs": [{"name": "test"}]}`
	resp.StatusCode = 200
	resp.Body = io.NopCloser(bytes.NewBufferString(bodyStr))
	wait, success, err = parseRspForWait(resp, waiter, time.Now().Unix()+10)
	assert.True(t, wait)
	assert.False(t, success)
	assert.Nil(t, err)

	waiter.Expr = "request_id"
	resp.Body = io.NopCloser(bytes.NewBufferString(bodyStr))
	wait, success, err = parseRspForWait(resp, waiter, time.Now().Unix()+10)
	assert.False(t, wait)
	assert.True(t, success)
	assert.Nil(t, err)

	waiter.To = "999"
	resp.Body = io.NopCloser(bytes.NewBufferString(bodyStr))
	wait, success, err = parseRspForWait(resp, waiter, int64(0))
	assert.False(t, wait)
	assert.False(t, success)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithThreeParam(util.MSG_WAITER_TIMEOUT_ERROR,
		waiter.Expr, "0", "999")))
}

func TestParseRspForWait_StringFieldMatch(t *testing.T) {
	// 验证本次修复的核心问题：字符串字段应直接比较而非包含 JSON 引号
	bodyStr := `{"server": {"id": "c414f3e1-0672-4523-9311-971adb2a817d", "status": "ACTIVE"}}`
	resp := &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString(bodyStr))}

	waiter := &model.WaitInfo{Expr: "server.status", To: "ACTIVE"}
	wait, success, err := parseRspForWait(resp, waiter, time.Now().Unix()+10)
	assert.False(t, wait)
	assert.True(t, success)
	assert.Nil(t, err)

	resp.Body = io.NopCloser(bytes.NewBufferString(bodyStr))
	waiter.To = "SHUTOFF"
	wait, success, err = parseRspForWait(resp, waiter, time.Now().Unix()+10)
	assert.True(t, wait)
	assert.False(t, success)
	assert.Nil(t, err)
}

func TestParseRspForWait_AllTypes(t *testing.T) {
	type testCase struct {
		name       string
		body       string
		expr       string
		to         string
		wantMatch  bool
		wantResult string
	}

	tests := []testCase{
		{
			name:       "string enum match",
			body:       `{"status":"ACTIVE"}`,
			expr:       "status",
			to:         "ACTIVE",
			wantMatch:  true,
			wantResult: "ACTIVE",
		},
		{
			name:       "string enum mismatch",
			body:       `{"status":"BUILD"}`,
			expr:       "status",
			to:         "ACTIVE",
			wantMatch:  false,
			wantResult: "BUILD",
		},
		{
			name:       "integer zero match",
			body:       `{"count":0}`,
			expr:       "count",
			to:         "0",
			wantMatch:  true,
			wantResult: "0",
		},
		{
			name:       "positive integer match",
			body:       `{"count":42}`,
			expr:       "count",
			to:         "42",
			wantMatch:  true,
			wantResult: "42",
		},
		{
			name:       "negative integer match",
			body:       `{"count":-5}`,
			expr:       "count",
			to:         "-5",
			wantMatch:  true,
			wantResult: "-5",
		},
		{
			name:       "decimal number match",
			body:       `{"ratio":3.14}`,
			expr:       "ratio",
			to:         "3.14",
			wantMatch:  true,
			wantResult: "3.14",
		},
		{
			name:       "boolean true match",
			body:       `{"enabled":true}`,
			expr:       "enabled",
			to:         "true",
			wantMatch:  true,
			wantResult: "true",
		},
		{
			name:       "boolean false match",
			body:       `{"enabled":false}`,
			expr:       "enabled",
			to:         "false",
			wantMatch:  true,
			wantResult: "false",
		},
		{
			name:       "null value match",
			body:       `{"fault":null}`,
			expr:       "fault",
			to:         "null",
			wantMatch:  true,
			wantResult: "null",
		},
		{
			name:       "missing field treated as null",
			body:       `{"other":"value"}`,
			expr:       "nonexistent",
			to:         "null",
			wantMatch:  true,
			wantResult: "null",
		},
		{
			name:       "nested path string match",
			body:       `{"server":{"flavor":{"id":"x1.1u.1g"}}}`,
			expr:       "server.flavor.id",
			to:         "x1.1u.1g",
			wantMatch:  true,
			wantResult: "x1.1u.1g",
		},
		{
			name:       "array element access",
			body:       `{"items":["a","b","c"]}`,
			expr:       "items[1]",
			to:         "b",
			wantMatch:  true,
			wantResult: "b",
		},
		{
			name:       "UUID string match",
			body:       `{"id":"c414f3e1-0672-4523-9311-971adb2a817d"}`,
			expr:       "id",
			to:         "c414f3e1-0672-4523-9311-971adb2a817d",
			wantMatch:  true,
			wantResult: "c414f3e1-0672-4523-9311-971adb2a817d",
		},
		{
			name:       "empty string match",
			body:       `{"description":""}`,
			expr:       "description",
			to:         "",
			wantMatch:  true,
			wantResult: "",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			resp := &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString(tc.body))}
			waiter := &model.WaitInfo{Expr: tc.expr, To: tc.to}
			wait, success, err := parseRspForWait(resp, waiter, time.Now().Unix()+10)
			assert.Nil(t, err)
			if tc.wantMatch {
				assert.False(t, wait)
				assert.True(t, success, "Expected %q to match %q", tc.wantResult, tc.to)
			} else {
				assert.True(t, wait)
				assert.False(t, success)
			}
		})
	}
}

func TestParseRspForWait_CompositeTypeUnsupported(t *testing.T) {
	// 复合类型（array/object）的字符串化结果不应匹配普通字符串预期值
	bodyStr := `{"tags":["a","b"]}`
	resp := &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString(bodyStr))}
	waiter := &model.WaitInfo{Expr: "tags", To: "[\"a\",\"b\"]"}
	wait, success, err := parseRspForWait(resp, waiter, time.Now().Unix()+10)
	assert.True(t, wait)
	assert.False(t, success)
	assert.Nil(t, err)

	bodyStr = `{"metadata":{"key":"value"}}`
	resp.Body = io.NopCloser(bytes.NewBufferString(bodyStr))
	waiter.Expr = "metadata"
	waiter.To = "{\"key\":\"value\"}"
	wait, success, err = parseRspForWait(resp, waiter, time.Now().Unix()+10)
	assert.True(t, wait)
	assert.False(t, success)
	assert.Nil(t, err)
}

func TestParseRspForWait_InvalidJSON(t *testing.T) {
	bodyStr := `{invalid json`
	resp := &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString(bodyStr))}
	waiter := &model.WaitInfo{Expr: "status", To: "ACTIVE"}
	wait, success, err := parseRspForWait(resp, waiter, time.Now().Unix()+10)
	assert.False(t, wait)
	assert.False(t, success)
	assert.NotNil(t, err)
}

func TestParseRspForWait_JMESPathSyntaxError(t *testing.T) {
	bodyStr := `{"status":"ACTIVE"}`
	resp := &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString(bodyStr))}
	waiter := &model.WaitInfo{Expr: "invalid[syntax", To: "ACTIVE"}
	wait, success, err := parseRspForWait(resp, waiter, time.Now().Unix()+10)
	assert.False(t, wait)
	assert.False(t, success)
	assert.NotNil(t, err)
}

func TestConvertToComparableString(t *testing.T) {
	tests := []struct {
		name     string
		input    interface{}
		expected string
	}{
		{
			"plain string",
			"ACTIVE",
			"ACTIVE",
		},
		{
			"empty string",
			"",
			"",
		},
		{
			"UUID string",
			"c414f3e1-0672-4523-9311-971adb2a817d",
			"c414f3e1-0672-4523-9311-971adb2a817d",
		},
		{
			"string with special chars",
			`path\to\file`,
			`path\to\file`,
		},
		{
			"string with quotes",
			`it's a "test"`,
			`it's a "test"`,
		},
		{
			"zero float64",
			float64(0),
			"0",
		},
		{
			"positive integer as float64",
			float64(42),
			"42",
		},
		{
			"negative integer as float64",
			float64(-5),
			"-5",
		},
		{
			"decimal float64",
			float64(3.14),
			"3.14",
		},
		{
			"large integer as float64",
			float64(1e15),
			"1000000000000000",
		},
		{
			"true boolean",
			true,
			"true",
		},
		{
			"false boolean",
			false,
			"false",
		},
		{
			"nil value",
			nil,
			"null",
		},
		{
			"array type",
			[]interface{}{"a", "b"},
			"<unsupported type: []interface {}>",
		},
		{
			"map type",
			map[string]interface{}{"k": "v"},
			"<unsupported type: map[string]interface {}>",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := convertToComparableString(tt.input)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestGetSpecifiedValueForWaiter(t *testing.T) {
	data := map[string]interface{}{
		"server": map[string]interface{}{
			"id":     "abc-123",
			"status": "ACTIVE",
			"flavor": map[string]interface{}{
				"id": "x1.1u.1g",
			},
		},
		"count": float64(5),
		"tags":  []interface{}{"t1", "t2"},
		"fault": nil,
	}

	tests := []struct {
		name      string
		expr      string
		wantValue interface{}
		wantErr   bool
	}{
		{
			"top-level string",
			"server.status",
			"ACTIVE",
			false,
		},
		{
			"top-level number",
			"count",
			float64(5),
			false,
		},
		{
			"nested two levels",
			"server.flavor.id",
			"x1.1u.1g",
			false,
		},
		{
			"null field",
			"fault",
			nil,
			false,
		},
		{
			"array element",
			"tags[0]",
			"t1",
			false,
		},
		{
			"array length function",
			"length(tags)",
			float64(2),
			false,
		},
		{
			"nonexistent field returns nil",
			"nonexistent",
			nil,
			false,
		},
		{
			"syntax error",
			"invalid[[",
			nil,
			true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := getSpecifiedValueForWaiter(tt.expr, data)
			if tt.wantErr {
				assert.NotNil(t, err)
			} else {
				assert.Nil(t, err)
				assert.Equal(t, tt.wantValue, got)
			}
		})
	}
}

func TestReBuildError(t *testing.T) {
	errMsg := util.GetMessageWithOneParam(util.MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, util.GetMessage(util.MSG_EMPTY_DATA_TO_PRINT_ERROR))
	assert.Equal(t, util.GetMessage(util.MSG_EMPTY_DATA_TO_PRINT_ERROR), reBuildError(errMsg))

	errMsg = util.GetMessageWithOneParam(util.MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, util.GetMessageWithTwoParam(
		util.MSG_OUTPUT_ROWS_EXPRESSION_ERROR, util.QueryParam, util.RightBracket))
	assert.Equal(t, util.GetMessageWithTwoParam(util.MSG_OUTPUT_ROWS_EXPRESSION_ERROR, "expr", util.RightBracket),
		reBuildError(errMsg))
}
