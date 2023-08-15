// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package auth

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
	assert.Equal(t, model.TagHttps, request.Scheme)
	assert.Equal(t, "/v1/credentials", request.Path)
	assert.Equal(t, util.GetMethod, request.Method)
	assert.False(t, request.XApiExplorerAuth)
	if assert.Len(t, request.HostList, 1) {
		assert.Equal(t, identityCenterPortalUrl, request.HostList[0])
	}
	assert.Equal(t, "?target_account_id=test_account_id&agency_urn=test_agency_urn", request.Query)
}

func TestSendRequestForStsToken(t *testing.T) {
	stsToken, err := sendRequestForStsToken("test_access_token", "test_account_id", "test_agency_urn")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	}
	assert.Equal(t, util.NullString, stsToken.AccessKeyId)
	assert.Equal(t, util.NullString, stsToken.SecretAccessKey)
	assert.Equal(t, util.NullString, stsToken.SessionToken)
	assert.Equal(t, util.NullString, stsToken.ExpiresAt)
}

func TestObtainStsTokenFromRsp(t *testing.T) {
	stsToken, err := obtainStsTokenFromRsp(nil)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR,
		"response is null")))
	assert.Equal(t, util.NullString, stsToken.AccessKeyId+stsToken.SecretAccessKey+stsToken.SessionToken)
	assert.Equal(t, util.NullString, stsToken.ExpiresAt)

	rsp := &http.Response{StatusCode: 200, Body: ioutil.NopCloser(bytes.NewBufferString("{\"test\": \"test_account_list\"}"))}
	stsToken, err = obtainStsTokenFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR,
		"response body has no agency credential message.")))
	assert.Equal(t, util.NullString, stsToken.AccessKeyId+stsToken.SecretAccessKey+stsToken.SessionToken)
	assert.Equal(t, util.NullString, stsToken.ExpiresAt)

	rsp.Body = ioutil.NopCloser(bytes.NewBufferString("{\"agency_credentials\": \"test_account_list\"}"))
	stsToken, err = obtainStsTokenFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR,
		"agency credential message not map type.")))
	assert.Equal(t, util.NullString, stsToken.AccessKeyId+stsToken.SecretAccessKey+stsToken.SessionToken)
	assert.Equal(t, util.NullString, stsToken.ExpiresAt)

	rsp.Body = ioutil.NopCloser(bytes.NewBufferString(
		"{\"agency_credentials\": {\"access_key_id\": \"test_access_key_id\",\"secret_access_key\": \"test_secret_access_key\"}}"))
	stsToken, err = obtainStsTokenFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR,
		"get agency credential message is empty.")))
	assert.Equal(t, "test_access_key_id", stsToken.AccessKeyId)
	assert.Equal(t, "test_secret_access_key", stsToken.SecretAccessKey)
	assert.Equal(t, util.NullString, stsToken.SessionToken)
	assert.Equal(t, util.NullString, stsToken.ExpiresAt)

	rsp.Body = ioutil.NopCloser(bytes.NewBufferString(
		"{\"agency_credentials\": {\"access_key_id\": \"test_access_key_id\",\"secret_access_key\": \"test_secret_access_key\"" +
			",\"session_token\": \"test_session_token\",\"expiration\": 600}}"))
	stsToken, err = obtainStsTokenFromRsp(rsp)
	assert.Nil(t, err)
	assert.Equal(t, "test_access_key_id", stsToken.AccessKeyId)
	assert.Equal(t, "test_secret_access_key", stsToken.SecretAccessKey)
	assert.Equal(t, "test_session_token", stsToken.SessionToken)
	assert.Equal(t, "600", stsToken.ExpiresAt)
}
