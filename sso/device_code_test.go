// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package sso

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
	"net/http"
	"testing"
)

func TestGetDeviceCode(t *testing.T) {
	sa := &config.SsoAuth{}
	dc, err := getDeviceCode(sa, util.NullString)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "No client id.")))
	assert.Nil(t, dc)

	sa.ClientIdAndSecret = &config.ClientIdAndSecret{ClientId: config.SecureBytes("test_client_id"), ClientSecret: config.SecureBytes("test_client_secret")}
	dc, err = getDeviceCode(sa, util.NullString)
	assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	assert.Nil(t, dc)
}

func TestPrepareForDeviceCode(t *testing.T) {
	ca := &config.ClientIdAndSecret{ClientId: config.SecureBytes("test_client_id"), ClientSecret: config.SecureBytes("test_client_secret")}
	request, bodyStr, err := prepareForDeviceCode(ca, "https://test.com")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, request.Body, 3)
	assert.Contains(t, bodyStr, `"start_url":"https://test.com"`)
	assert.Equal(t, model.HttpsScheme, request.Scheme)
	assert.Equal(t, "/v1/device/authorize", request.Path)
	assert.Equal(t, util.PostMethod, request.Method)
	assert.False(t, request.XApiExplorerAuth)
	if assert.Len(t, request.HostList, 1) {
		assert.Equal(t, identityCenterRegionUrl, request.HostList[0])
	}
}

func TestSendRequestForDeviceCode(t *testing.T) {
	ca := &config.ClientIdAndSecret{ClientId: config.SecureBytes("test_client_id"), ClientSecret: config.SecureBytes("test_client_secret")}
	cas, err := sendRequestForDeviceCode(ca, "https://test.com")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	}
	assert.Nil(t, cas)
}

func TestObtainDeviceCodeFromRsp(t *testing.T) {
	dc, err := obtainDeviceCodeFromRsp(nil)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR))))
	assert.Nil(t, dc)

	rsp := &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString(`{"device_code": "test_device_code"}`))}
	dc, err = obtainDeviceCodeFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"Response body has no verification_uri_complete.")))
	if err != nil {
		return
	}
	assert.Equal(t, "test_device_code", dc.DeviceCode)
	assert.Equal(t, util.NullString, dc.VerificationUri)
	assert.Equal(t, int64(0), dc.ExpireAt)

	rsp.Body = io.NopCloser(bytes.NewBufferString(
		`{"device_code": "test_device_code","verification_uri_complete":` +
			` "test_verification_uri_complete","expires_in": "test_expires_in"}`))
	dc, err = obtainDeviceCodeFromRsp(rsp)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test_device_code", dc.DeviceCode)
	assert.Equal(t, "test_verification_uri_complete", dc.VerificationUri)
	assert.Equal(t, int64(0), dc.ExpireAt)

	rsp.Body = io.NopCloser(bytes.NewBufferString(
		`{"device_code": "test_device_code","verification_uri_complete":` +
			` "test_verification_uri_complete","expires_in": 123}`))
	dc, err = obtainDeviceCodeFromRsp(rsp)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test_device_code", dc.DeviceCode)
	assert.Equal(t, "test_verification_uri_complete", dc.VerificationUri)
	assert.True(t, dc.ExpireAt > 123)
}
