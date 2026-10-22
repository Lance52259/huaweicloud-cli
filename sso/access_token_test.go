// Copyright (c) 2026 Huawei Technologies Co., Ltd.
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

func TestPrepareForAccessToken(t *testing.T) {
	ca := &config.ClientIdAndSecret{ClientId: "test_client_id", ClientSecret: "test_client_secret"}
	request, bodyStr, err := prepareForAccessToken(ca, util.NullString, util.NullString)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, request.Body, 5)
	assert.Contains(t, bodyStr, `"client_id":"test_client_id","client_secret":"test_client_secret"`)
	assert.Equal(t, model.HttpsScheme, request.Scheme)
	assert.Equal(t, "/v1/tokens", request.Path)
	assert.Equal(t, util.PostMethod, request.Method)
	assert.False(t, request.XApiExplorerAuth)
	if assert.Len(t, request.HostList, 1) {
		assert.Equal(t, identityCenterRegionUrl, request.HostList[0])
	}

	deviceCode := "test_device_code"
	startUrl := "https://test.starturl.com"
	request, bodyStr, err = prepareForAccessToken(ca, deviceCode, startUrl)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, request.Body, 5)
	assert.Contains(t, bodyStr, `"device_code":"test_device_code","grant_type":`+
		`"urn:ietf:params:oauth:grant-type:device_code","redirect_uri":"https://test.starturl.com"`)
}

func TestSendRequestForAccessToken(t *testing.T) {
	ca := &config.ClientIdAndSecret{ClientId: "test_client_id", ClientSecret: "test_client_secret"}
	at, flag, err := sendRequestForAccessToken(ca, util.NullString, util.NullString)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	}
	assert.False(t, flag)
	assert.Nil(t, at)
}

func TestObtainAccessTokenFromRsp(t *testing.T) {
	at, flag, err := obtainAccessTokenFromRsp(nil)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		util.GetMessage(util.MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))))
	assert.Nil(t, at)
	assert.False(t, flag)

	rsp := &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString(`{"test": "test_device_code"}`))}
	at, flag, err = obtainAccessTokenFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"Response body has no token_info.")))
	assert.Nil(t, at)
	assert.False(t, flag)

	rsp.Body = io.NopCloser(bytes.NewBufferString(`{"token_info": "test_device_code"}`))
	at, flag, err = obtainAccessTokenFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"Response body has no token_info.")))
	assert.Nil(t, at)
	assert.False(t, flag)

	rsp.Body = io.NopCloser(bytes.NewBufferString(
		`{"token_info": {"access_token": "test_access_token","expires_in": "test_expires_in"}}`))
	at, flag, err = obtainAccessTokenFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"Response body has no expires_in.")))
	if err != nil {
		return
	}
	assert.Nil(t, at)
	assert.False(t, flag)

	rsp.Body = io.NopCloser(bytes.NewBufferString(
		`{"token_info": {"access_token": "test_access_token","expires_in": "600""}}`))
	at, flag, err = obtainAccessTokenFromRsp(rsp)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test_access_token", at.AccessToken)
	assert.Equal(t, util.NullString, at.ExpiresAt)

	rsp.Body = io.NopCloser(bytes.NewBufferString(
		`{"token_info": {"access_token": "test_access_token","expires_in": 600}}`))
	at, flag, err = obtainAccessTokenFromRsp(rsp)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test_access_token", at.AccessToken)
	assert.Equal(t, "600", at.ExpiresAt)

	rsp.Body = io.NopCloser(bytes.NewBufferString(
		`{"token_info": {"access_token": 12345,"expires_in": 600}}`))
	at, flag, err = obtainAccessTokenFromRsp(rsp)
	if assert.NotNil(t, err) {
		if cliErr, ok := err.(util.CliErrorType); ok {
			assert.Contains(t, cliErr.GetErrorMessage(), util.OpenApiError)
		} else {
			assert.Failf(t, "unexpected error type", "got %T, expected util.CliErrorType", err)
		}
	}
	assert.Nil(t, at)
	assert.False(t, flag)

	rsp.Body = io.NopCloser(bytes.NewBufferString(
		`{"token_info": {"access_token": "test_access_token","expires_in": 0}}`))
	at, flag, err = obtainAccessTokenFromRsp(rsp)
	if assert.NotNil(t, err) {
		if cliErr, ok := err.(util.CliErrorType); ok {
			assert.Contains(t, cliErr.GetErrorMessage(), util.OpenApiError)
		} else {
			assert.Failf(t, "unexpected error type", "got %T, expected util.CliErrorType", err)
		}
	}
	assert.Nil(t, at)
	assert.False(t, flag)
}

func TestGetAccessTokenRspBodyMap_Success(t *testing.T) {
	at, flag, err := getAccessTokenRspBodyMap(nil)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		util.GetMessage(util.MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))))
	assert.Nil(t, at)
	assert.False(t, flag)

	rsp := &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString(util.NullString))}
	at, flag, err = getAccessTokenRspBodyMap(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		util.GetMessage(util.MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))))
	assert.Nil(t, at)
	assert.False(t, flag)

	rsp = &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString("test"))}
	at, flag, err = getAccessTokenRspBodyMap(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"invalid character 'e' in literal true (expecting 'r')")))
	assert.False(t, flag)
	assert.Nil(t, at)

	rsp = &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString("test"))}
	at, flag, err = getAccessTokenRspBodyMap(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"invalid character 'e' in literal true (expecting 'r')")))
	assert.False(t, flag)
	assert.Nil(t, at)

	rsp.Body = io.NopCloser(bytes.NewBufferString(
		`{"token_info": {"access_token": "test_access_token","expires_in": "test_expires_in"}}`))
	at, flag, err = getAccessTokenRspBodyMap(rsp)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.False(t, flag)
	assert.Equal(t, map[string]interface{}{"token_info": map[string]interface{}{"access_token": "test_access_token", "expires_in": "test_expires_in"}}, at)
}

func TestGetAccessTokenRspBodyMap_Failed(t *testing.T) {
	rsp := &http.Response{StatusCode: 400,
		Body: io.NopCloser(bytes.NewBufferString(`{"error_code": 1}`))}
	at, flag, err := getAccessTokenRspBodyMap(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		`{"error_code": 1}`)))
	assert.Nil(t, at)
	assert.False(t, flag)

	rsp.Body = io.NopCloser(bytes.NewBufferString(`{"test": "IIC.1608"}`))
	at, flag, err = getAccessTokenRspBodyMap(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		`{"test": "IIC.1608"}`)))
	assert.Nil(t, at)
	assert.False(t, flag)

	rsp.Body = io.NopCloser(bytes.NewBufferString(
		`{"error_code": "IIC.1608","error_msg": "HeaderAuthorization pending exception"}`))
	at, flag, err = getAccessTokenRspBodyMap(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"authorization pending exception")))
	assert.Nil(t, at)
	assert.True(t, flag)

	rsp.Body = io.NopCloser(bytes.NewBufferString(
		`{"error_code": "IIC.1613","error_msg": "Access denied"}`))
	at, flag, err = getAccessTokenRspBodyMap(rsp)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		util.GetMessage(util.MSG_CANCEL_AUTHORIZATION_ERROR))))
	assert.Nil(t, at)
	assert.False(t, flag)

	rsp.Body = io.NopCloser(bytes.NewBufferString(
		`{"error_code": "IIC.1612","error_msg": "Invalid grant exception"}`))
	at, flag, err = getAccessTokenRspBodyMap(rsp)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		util.GetMessage(util.MSG_CONFIG_SSO_LOGIN_TIMEOUT_ERROR))))
	assert.Nil(t, at)
	assert.False(t, flag)

	rsp.Body = io.NopCloser(bytes.NewBufferString(
		`{"error_code": "IIC.1628","error_msg": "Authentication failed"}`))
	at, flag, err = getAccessTokenRspBodyMap(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		`{"error_code": "IIC.1628","error_msg": "Authentication failed"}`)))
	assert.Nil(t, at)
	assert.False(t, flag)

	rsp = &http.Response{StatusCode: 400, Body: nil}
	at, flag, err = getAccessTokenRspBodyMap(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		util.GetMessage(util.MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))))
	assert.Nil(t, at)
	assert.False(t, flag)
}
