// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package sso

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
	"net/http"
	"testing"
)

func TestPrepareForPermissionSetName(t *testing.T) {
	request := prepareForPermissionSetName("test_account_id")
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

func TestSendRequestForPermissionSetName(t *testing.T) {
	permissionSetNames, err := sendRequestForPermissionSetName([]byte("test_access_token"), "test_account_id")
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	}
	assert.Nil(t, permissionSetNames)
}

func TestObtainPermissionSetNameFromRsp(t *testing.T) {
	accountIds, err := obtainPermissionSetNameFromRsp(nil)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR))))
	assert.Nil(t, accountIds)

	rsp := &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString(`{"test": "test_agency_list"}`))}
	accountIds, err = obtainPermissionSetNameFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"Response body has no permission set message.")))
	assert.Nil(t, accountIds)

	rsp.Body = io.NopCloser(bytes.NewBufferString(`{"agency_list": "test_agency_list"}`))
	accountIds, err = obtainPermissionSetNameFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"Response body has no permission set message.")))
	assert.Nil(t, accountIds)

	rsp.Body = io.NopCloser(bytes.NewBufferString(`{"agency_list": ["test_agency_list"]}`))
	accountIds, err = obtainPermissionSetNameFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"Permission set message not map type.")))
	assert.Nil(t, accountIds)
	rsp.Body = io.NopCloser(bytes.NewBufferString(
		`{"agency_list": [{"permission_set_name": "test_permission_set_name"}]}`))
	accountIds, err = obtainPermissionSetNameFromRsp(rsp)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
		"After parsing the response body has no permission set message.")))
	assert.Nil(t, accountIds)

	rsp.Body = io.NopCloser(bytes.NewBufferString(
		`{"agency_list": [{"permission_set_name": "test_permission_set_name","agency_urn": "test_agency_urn"}]}`))
	accountIds, err = obtainPermissionSetNameFromRsp(rsp)
	assert.Nil(t, err)
	assert.Equal(t, map[string]string{"test_permission_set_name": "test_agency_urn"}, accountIds)
}
