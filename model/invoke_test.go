// Copyright (c) Huawei Technologies Co., Ltd. 2022-2026. All rights reserved.
package model

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/config"
	"hwcloudcli/util"
)

func TestConstructUrl(t *testing.T) {
	result := ConstructUrl(HttpsScheme, "test.host", "/v1/test/path", "?test=query")
	assert.Equal(t, HttpsScheme+"://test.host/v1/test/path?test=query", result)
}

func TestSleepRandomTime(t *testing.T) {
	timeBefore := time.Now().Second()
	SleepRandomTime(1, 4)
	timeAfter := time.Now().Second()
	timeGap := timeAfter - timeBefore
	if timeGap < 0 {
		timeGap = timeGap + 60
	}
	assert.True(t, timeGap >= 1 && timeGap <= 5)
}

func TestGetUserAgentValue(t *testing.T) {
	util.Station = "ecloud"
	testAgent := getUserAgentValue()
	assert.Equal(t, "ECloud-CLI/0.1", testAgent)
	util.Station = "g42"
	testAgent = getUserAgentValue()
	assert.Equal(t, "G42Cloud-CLI/0.1", testAgent)
	util.Station = "cae"
	testAgent = getUserAgentValue()
	assert.Equal(t, "CaeCloud-CLI/0.1", testAgent)
	util.Station = "cn"
	err := os.Setenv("STACK", "cloudshell")
	assert.Nil(t, err)
	if err == nil {
		testAgent = getUserAgentValue()
		assert.Equal(t, "HCloud-CloudShell-CLI/0.1", testAgent)
		err = os.Unsetenv("STACK")
		assert.Nil(t, err)
	}
	testAgent = getUserAgentValue()
	assert.Equal(t, "HCloud-CLI/0.1", testAgent)
}

func TestGetResponseBodyMap(t *testing.T) {
	response := &http.Response{Body: io.NopCloser(strings.NewReader("test")), StatusCode: 200}
	bodyMap, err := GetResponseBodyMap(response)
	assert.Nil(t, bodyMap)
	if err != nil {
		assert.Contains(t, err.Error(), "invalid character")
	}
	response.Body = io.NopCloser(strings.NewReader(`{"ss":"bb"}`))
	bodyMap, err = GetResponseBodyMap(response)
	assert.Equal(t, map[string]interface{}{"ss": "bb"}, bodyMap)
	assert.Nil(t, err)
}

// TestSendSimpleRequest 验证 SendSimpleRequest 对无效 URL 的错误处理
func TestSendSimpleRequest(t *testing.T) {
	request, err := http.NewRequest(util.GetMethod, util.NullString, bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	bodyMap, err := SendSimpleRequest(request, config.TimeoutMap[config.ReadTimeoutOldParam], config.TimeoutMap[config.ConnectTimeoutOldParam])
	assert.Nil(t, bodyMap)
	if err != nil {
		assert.Contains(t, err.Error(), "unsupported protocol scheme")
	}
}

func TestIsAllowReqScheme(t *testing.T) {
	assert.True(t, isAllowReqScheme(HttpsScheme))
	assert.True(t, isAllowReqScheme("http"))
	assert.False(t, isAllowReqScheme("test"))
}

// TestSendRequest 验证 SendRequest 对无效 URL 的错误处理
func TestSendRequest(t *testing.T) {
	request, err := http.NewRequest("GET", "testUrl", bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	_, err = SendRequest(request, 2, true)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString)))

	request, err = http.NewRequest("GET", HttpsScheme+"://invalid.example.invalid/test", bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = SendRequest(request, 2, true)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "no such host")
	}

	request.URL.Scheme = "test"
	_, err = SendRequest(request, 2, true)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, request.URL.Scheme)))
}

func TestCutErrorUrl(t *testing.T) {
	testErr := errors.New("test url")
	err := &url.Error{Op: http.MethodGet, URL: HttpsScheme + "://test", Err: testErr}
	assert.Equal(t, "test url", CutErrorUrl(err))
	assert.Equal(t, "test url", CutErrorUrl(testErr))
}

func TestCutErrorUrl_Error_Nil(t *testing.T) {
	err := &url.Error{Op: http.MethodGet, URL: HttpsScheme + "://test", Err: nil}
	assert.Equal(t, util.NullString, CutErrorUrl(nil))
	assert.Equal(t, util.NullString, CutErrorUrl(err))
}
