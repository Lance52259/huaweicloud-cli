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

func TestPrepareForAgencyName(t *testing.T) {
	request := prepareForAgencyName("test_account_id")
	assert.Nil(t, request.Body)
	assert.Equal(t, model.HttpsScheme, request.Scheme)
	assert.Equal(t, "/v1/assigned-agencies", request.Path)
	assert.Equal(t, util.GetMethod, request.Method)
	assert.False(t, request.XApiExplorerAuth)
	if assert.Len(t, request.HostList, 1) {
		assert.Equal(t, identityCenterPortalUrl, request.HostList[0])
	}
	assert.Equal(t, "?account_id=test_account_id", request.Query)
}

func TestSendRequestForAgencyName(t *testing.T) {
	agencyNames, err := sendRequestForAgencyName("test_access_token", "test_account_id")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	}
	assert.Nil(t, agencyNames)
}

func TestObtainAgencyNameFromRsp(t *testing.T) {
	accountIds, err := obtainAgencyNameFromRsp(nil)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR))))
	assert.Nil(t, accountIds)

	rsp := &http.Response{StatusCode: 200, Body: ioutil.NopCloser(bytes.NewBufferString("{\"test\": \"test_agency_list\"}"))}
	accountIds, err = obtainAgencyNameFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"Response body has no agency message.")))
	assert.Nil(t, accountIds)

	rsp.Body = ioutil.NopCloser(bytes.NewBufferString("{\"agency_list\": \"test_agency_list\"}"))
	accountIds, err = obtainAgencyNameFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"Response body has no agency message.")))
	assert.Nil(t, accountIds)

	rsp.Body = ioutil.NopCloser(bytes.NewBufferString("{\"agency_list\": [\"test_agency_list\"]}"))
	accountIds, err = obtainAgencyNameFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"Agency message not map type.")))
	assert.Nil(t, accountIds)

	rsp.Body = ioutil.NopCloser(bytes.NewBufferString(
		"{\"agency_list\": [{\"agency_name\": \"test_agency_name\"}]}"))
	accountIds, err = obtainAgencyNameFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"After parsing the response body has no agency message.")))
	assert.Nil(t, accountIds)

	rsp.Body = ioutil.NopCloser(bytes.NewBufferString(
		"{\"agency_list\": [{\"agency_name\": \"test_agency_name\",\"agency_urn\": \"test_agency_urn\"}]}"))
	accountIds, err = obtainAgencyNameFromRsp(rsp)
	assert.Nil(t, err)
	assert.Equal(t, map[string]string{"test_agency_name": "test_agency_urn"}, accountIds)
}
