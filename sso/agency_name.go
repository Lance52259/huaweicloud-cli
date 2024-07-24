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
func prepareForAgencyName(ai string) *model.CLIRequest {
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
func sendRequestForPermissionSetName(at, ai string) (map[string]string, error) {
	var agencyNames map[string]string
	cliRequestForAgencyName := prepareForAgencyName(ai)
	var agencyNameUrl string
	var err error
	var request *http.Request
	for _, host := range cliRequestForAgencyName.HostList {
		agencyNameUrl = model.ConstructUrl(cliRequestForAgencyName.Scheme, host, cliRequestForAgencyName.Path, cliRequestForAgencyName.Query)
		if request, err = http.NewRequest(cliRequestForAgencyName.Method, agencyNameUrl, bytes.NewBuffer([]byte(util.NullString))); err != nil {
			util.CLIDebug(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
			err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
			continue
		}
		request.Header.Add(util.HeaderContentType, model.JsonContentType)
		request.Header.Add("access-token", at)
		util.CLIDebug("RequestUrl: " + agencyNameUrl)
		if agencyNames, err = obtainAgencyName(request); err == nil {
			return agencyNames, nil
		}
		util.CLIDebug(err.Error())
	}
	return agencyNames, err
}

// 发送request请求并从Response中解析permissionSetName列表信息
func obtainAgencyName(request *http.Request) (map[string]string, error) {
	rsp, err := model.SendRequest(request, 0, false)
	if err != nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	return obtainAgencyNameFromRsp(rsp)
}

// 从Response中解析agencyName列表
func obtainAgencyNameFromRsp(rsp *http.Response) (map[string]string, error) {
	agencyNames := make(map[string]string)
	bodyMap, err := model.GetResponseBodyMap(rsp)
	if err != nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	agencyNameList, ok := bodyMap["agency_list"].([]interface{})
	if !ok || len(agencyNameList) == 0 {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Response body has no permission set message."))
	}
	for _, agencyNameInf := range agencyNameList {
		accountIdMap, ok := agencyNameInf.(map[string]interface{})
		if !ok {
			return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Permission set message not map type."))
		}
		if agencyName, ok := accountIdMap["permission_set_name"].(string); ok && agencyName != util.NullString {
			if agencyUrn, ok := accountIdMap["agency_urn"].(string); ok && agencyUrn != util.NullString {
				agencyNames[agencyName] = agencyUrn
			}
		}
	}
	if len(agencyNames) == 0 {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
			"After parsing the response body has no permission set message."))
	}
	return agencyNames, nil
}
