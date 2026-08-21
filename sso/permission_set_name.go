// Package sso
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package sso

import (
	"bytes"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"net/http"
)

// 为获取permissionSetName列表构造cliRequest
func prepareForPermissionSetName(ai string) *model.CLIRequest {
	return &model.CLIRequest{
		Scheme:           model.HttpsScheme,
		Path:             "/v1/assigned-agencies",
		Method:           "GET",
		XApiExplorerAuth: false,
		HostList:         []string{identityCenterPortalUrl},
		Query:            "?account_id=" + ai,
	}
}

// 远程获取permissionSetName列表
func sendRequestForPermissionSetName(at []byte, ai string) (map[string]string, error) {
	var permissionSetNames map[string]string
	requestForPermissionSetName := prepareForPermissionSetName(ai)
	var permissionSetNameUrl string
	var err error
	var request *http.Request
	for _, host := range requestForPermissionSetName.HostList {
		permissionSetNameUrl = model.ConstructUrl(requestForPermissionSetName.Scheme, host,
			requestForPermissionSetName.Path, requestForPermissionSetName.Query)
		if request, err = http.NewRequest(requestForPermissionSetName.Method, permissionSetNameUrl,
			bytes.NewBuffer([]byte(util.NullString))); err != nil {
			util.CLIDebug(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
			err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
			continue
		}
		request.Header.Add(util.HeaderContentType, model.JsonContentType)
		request.Header.Add("access-token", string(at))
		util.CLIDebug("RequestUrl: " + permissionSetNameUrl)
		if permissionSetNames, err = obtainPermissionSetName(request); err == nil {
			return permissionSetNames, nil
		}
		util.CLIDebug(err.Error())
	}
	return permissionSetNames, err
}

// 发送request请求并从Response中解析permissionSetName列表信息
func obtainPermissionSetName(request *http.Request) (map[string]string, error) {
	rsp, err := model.SendRequest(request, 0, false)
	if err != nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	return obtainPermissionSetNameFromRsp(rsp)
}

// 从Response中解析permissionSetName列表
func obtainPermissionSetNameFromRsp(rsp *http.Response) (map[string]string, error) {
	permissionSetNames := make(map[string]string)
	bodyMap, err := model.GetResponseBodyMap(rsp)
	if err != nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	permissionSetNameList, ok := bodyMap["agency_list"].([]interface{})
	if !ok || len(permissionSetNameList) == 0 {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Response body has no permission set message."))
	}
	for _, permissionSetNameInf := range permissionSetNameList {
		permissionSetNameMap, ok := permissionSetNameInf.(map[string]interface{})
		if !ok {
			return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Permission set message not map type."))
		}
		if permissionSetName, ok := permissionSetNameMap["permission_set_name"].(string); ok && permissionSetName != util.NullString {
			if agencyUrn, ok := permissionSetNameMap["agency_urn"].(string); ok && agencyUrn != util.NullString {
				permissionSetNames[permissionSetName] = agencyUrn
			}
		}
	}
	if len(permissionSetNames) == 0 {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
			"After parsing the response body has no permission set message."))
	}
	return permissionSetNames, nil
}
