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

func TestPrepareForStsToken(t *testing.T) {
	request := prepareForStsToken("test_account_id", "test_agency_urn")
	assert.Nil(t, request.Body)
	assert.Equal(t, model.HttpsScheme, request.Scheme)
	assert.Equal(t, "/v1/credentials", request.Path)
	assert.Equal(t, util.GetMethod, request.Method)
	assert.False(t, request.XApiExplorerAuth)
	if assert.Len(t, request.HostList, 1) {
		assert.Equal(t, identityCenterPortalUrl, request.HostList[0])
	}
	assert.Equal(t, "?target_account_id=test_account_id&agency_urn=test_agency_urn", request.Query)
}

func TestSendRequestForStsToken(t *testing.T) {
	stsTokenMap, err := sendRequestForStsToken("test_access_token", "test_account_id", "test_agency_urn")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	}
	assert.Len(t, stsTokenMap, 0)
}

func TestObtainStsTokenFromRsp(t *testing.T) {
	stsTokenMap, err := obtainStsTokenFromRsp(nil)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR))))
	assert.Len(t, stsTokenMap, 0)

	rsp := &http.Response{StatusCode: 200, Body: ioutil.NopCloser(bytes.NewBufferString("{\"test\": \"test_account_list\"}"))}
	stsTokenMap, err = obtainStsTokenFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"Response body has no agency credential message.")))
	assert.Len(t, stsTokenMap, 0)

	rsp.Body = ioutil.NopCloser(bytes.NewBufferString("{\"agency_credentials\": \"test_account_list\"}"))
	stsTokenMap, err = obtainStsTokenFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"Agency credential message not map type.")))
	assert.Len(t, stsTokenMap, 0)

	rsp.Body = ioutil.NopCloser(bytes.NewBufferString(
		"{\"agency_credentials\": {\"access_key_id\": \"test_access_key_id\",\"secret_access_key\": \"test_secret_access_key\"}}"))
	stsTokenMap, err = obtainStsTokenFromRsp(rsp)
	assert.Nil(t, err)
}
