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

func TestPrepareForClientIdAndSecret(t *testing.T) {
	clientName := "cli"
	request, bodyStr, err := prepareForClientIdAndSecret(clientName)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, request.Body, 5)
	assert.Contains(t, bodyStr, `"client_name":"cli"`)
	assert.Equal(t, model.HttpsScheme, request.Scheme)
	assert.Equal(t, "/v1/clients", request.Path)
	assert.Equal(t, util.PostMethod, request.Method)
	assert.False(t, request.XApiExplorerAuth)
	if assert.Len(t, request.HostList, 1) {
		assert.Equal(t, identityCenterRegionUrl, request.HostList[0])
	}
}

func TestSendRequestForClientIdAndSecret(t *testing.T) {
	cas, err := sendRequestForClientIdAndSecret()
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	}
	assert.Nil(t, cas)
}

func TestObtainClientIdAndSecretFromRsp(t *testing.T) {
	cas, err := obtainClientIdAndSecretFromRsp(nil)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR))))
	assert.Nil(t, cas)

	rsp := &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString(`{"test": {"client_id": "test_client_id"}}`))}
	cas, err = obtainClientIdAndSecretFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"Response body has no client_info.")))
	assert.Nil(t, cas)

	rsp.Body = io.NopCloser(bytes.NewBufferString(
		`{"client_info": {"client_id": "test_client_id","client_secret": "test_client_secret","client_secret_expires_at": 600}}`))
	cas, err = obtainClientIdAndSecretFromRsp(rsp)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, config.SecureBytes("test_client_id"), cas.ClientId)
	assert.Equal(t, config.SecureBytes("test_client_secret"), cas.ClientSecret)
}
