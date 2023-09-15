// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package sso

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io/ioutil"
	"net/http"
	"testing"
)

func TestPrepareForAccountId(t *testing.T) {
	request := prepareForAccountId()
	assert.Nil(t, request.Body)
	assert.Equal(t, model.HttpsScheme, request.Scheme)
	assert.Equal(t, "/v1/assigned-accounts", request.Path)
	assert.Equal(t, util.GetMethod, request.Method)
	assert.False(t, request.XApiExplorerAuth)
	if assert.Len(t, request.HostList, 1) {
		assert.Equal(t, identityCenterPortalUrl, request.HostList[0])
	}
}

func TestSendRequestForAccountId(t *testing.T) {
	accountIds, err := sendRequestForAccountId("test_access_token")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	}
	assert.Nil(t, accountIds)
}

func TestObtainAccountIdFromRsp(t *testing.T) {
	accountIds, err := obtainAccountIdFromRsp(nil)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR))))
	assert.Nil(t, accountIds)

	rsp := &http.Response{StatusCode: 200, Body: ioutil.NopCloser(bytes.NewBufferString("{\"test\": \"test_account_list\"}"))}
	accountIds, err = obtainAccountIdFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"Response body has no account message.")))
	assert.Nil(t, accountIds)

	rsp.Body = ioutil.NopCloser(bytes.NewBufferString("{\"account_list\": \"test_account_list\"}"))
	accountIds, err = obtainAccountIdFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"Response body has no account message.")))
	assert.Nil(t, accountIds)

	rsp.Body = ioutil.NopCloser(bytes.NewBufferString("{\"account_list\": [\"test_account_list\"]}"))
	accountIds, err = obtainAccountIdFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"Accounts message not map type.")))
	assert.Nil(t, accountIds)

	rsp.Body = ioutil.NopCloser(bytes.NewBufferString(
		"{\"account_list\": [{\"account_id\": \"test_account_id\"}]}"))
	accountIds, err = obtainAccountIdFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"After parsing the response body has no accounts message.")))
	assert.Nil(t, accountIds)

	rsp.Body = ioutil.NopCloser(bytes.NewBufferString(
		"{\"account_list\": [{\"account_id\": \"test_account_id\",\"account_name\": \"test_account_name\"}]}"))
	accountIds, err = obtainAccountIdFromRsp(rsp)
	assert.Nil(t, err)
	assert.Equal(t, map[string]string{"test_account_name": "test_account_id"}, accountIds)
}
