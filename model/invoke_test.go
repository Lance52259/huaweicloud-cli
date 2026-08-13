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

	"hwcloudcli/common"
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

func TestGetMaskingIpData(t *testing.T) {
	message := `Get "requestUrl": dial tcp 127.0.0.1:443: i/o timeout`
	data := getMaskingIpData(message)
	assert.Equal(t, `Get "requestUrl": dial tcp *.*.*.*:443: i/o timeout`, data)

	message = `Get "requestUrl": dial tcp 127.0.1:443: i/o timeout`
	data = getMaskingIpData(message)
	assert.Equal(t, `Get "requestUrl": dial tcp 127.0.1:443: i/o timeout`, data)

	message = `Get "requestUrl": dial tcp 127.0.0.1: i/o timeout`
	data = getMaskingIpData(message)
	assert.Equal(t, `Get "requestUrl": dial tcp *.*.*.*: i/o timeout`, data)

	message = `Get "requestUrl?online_cli=true": Proxy Authentication Required`
	data = getMaskingIpData(message)
	assert.Equal(t, `Get "requestUrl?online_cli=true": Proxy Authentication Required`, data)

	message = `Get "requestUrl": dial tcp 0:0:0:0:0:0:0:1:443: i/o timeout`
	data = getMaskingIpData(message)
	assert.Equal(t, `Get "requestUrl": dial tcp *:*:*:*:*:*:*:*:443: i/o timeout`, data)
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

// TestSendSimpleRequest 验证 SendSimpleRequest 对无效 URL 的错误处理和网络依赖测试的跳过逻辑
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
	if os.Getenv("Depository") == "" {
		t.Skip("skipping network-dependent test: Depository env not set")
	}
	servicesUrl := fmt.Sprintf("%slatest/%s/%s", os.Getenv("Depository")+"/openapi-metadata/", common.OfflineMetaRepo, common.ServiceListOriginCnFile)
	request, err = http.NewRequest(util.GetMethod, servicesUrl+ShaSuffix, bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	if err != nil {
		return
	}

	request.Header.Add(util.HeaderContentType, JsonContentType)
	bodyMap, err = SendSimpleRequest(request, config.TimeoutMap[config.ReadTimeoutOldParam], config.TimeoutMap[config.ConnectTimeoutOldParam])
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, bodyMap.Body)
}

func TestIsAllowReqScheme(t *testing.T) {
	assert.True(t, isAllowReqScheme(HttpsScheme))
	assert.True(t, isAllowReqScheme("http"))
	assert.False(t, isAllowReqScheme("test"))
}

// TestSendRequest 验证 SendRequest 对无效 URL 的错误处理和网络依赖测试的跳过逻辑
func TestSendRequest(t *testing.T) {
	request, err := http.NewRequest("GET", "testUrl", bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	_, err = SendRequest(request, 2, true)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString)))

	if os.Getenv("Api_Url") == "" {
		t.Skip("skipping network-dependent test: Api_Url env not set")
	}
	servicesUrl := os.Getenv("Api_Url") + "/v4/products?online_cli=true"
	request, err = http.NewRequest("GET", servicesUrl, bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	_, err = SendRequest(request, 0, false)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	request.URL.Scheme = "test"
	_, err = SendRequest(request, 2, true)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, request.URL.Scheme)))

	tempUrl := strings.ReplaceAll(servicesUrl, "cn-north-7", "br-iaas-odin1")
	request, err = http.NewRequest("GET", tempUrl, bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	_, err = SendRequest(request, 0, false)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "no such host")
	}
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
