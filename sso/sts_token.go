// Package sso
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package sso

import (
	"bytes"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"net/http"
)

// 为获取sts token列表构造cliRequest
func prepareForStsToken(ai, au string) *meta.CLIRequest {
	return &meta.CLIRequest{
		Scheme:           model.HttpsScheme,
		Path:             "/v1/credentials",
		Method:           "GET",
		XApiExplorerAuth: false,
		HostList:         []string{identityCenterPortalUrl},
		Query:            "?target_account_id=" + ai + "&agency_urn=" + au,
	}
}

// 远程获取sts token map信息
func sendRequestForStsToken(at, ai, au string) (map[string]interface{}, error) {
	cliRequestForStsToken := prepareForStsToken(ai, au)
	var stsTokenUrl string
	var err error
	var request *http.Request
	stsTokenMap := make(map[string]interface{})
	for _, host := range cliRequestForStsToken.HostList {
		stsTokenUrl = model.ConstructUrl(cliRequestForStsToken.Scheme, host, cliRequestForStsToken.Path, cliRequestForStsToken.Query)
		if request, err = http.NewRequest(cliRequestForStsToken.Method, stsTokenUrl, bytes.NewBuffer([]byte(util.NullString))); err != nil {
			util.CLIDebug(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
			err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
			continue
		}
		request.Header.Add(util.HeaderContentType, model.JsonContentType)
		request.Header.Add("access-token", at)
		util.CLIDebug("RequestUrl: " + stsTokenUrl)
		if stsTokenMap, err = obtainStsToken(request); err == nil {
			return stsTokenMap, nil
		}
		util.CLIDebug(err.Error())
	}
	return stsTokenMap, err
}

// 发送request请求并从Response中解析sts token map信息
func obtainStsToken(request *http.Request) (map[string]interface{}, error) {
	rsp, err := model.SendRequest(request, 0, false)
	if err != nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	return obtainStsTokenFromRsp(rsp)
}

// 从Response中解析sts token map信息
func obtainStsTokenFromRsp(rsp *http.Response) (map[string]interface{}, error) {
	bodyMap, err := model.GetResponseBodyMap(rsp)
	if err != nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	credMsg, ok := bodyMap["agency_credentials"]
	if !ok {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
			"Response body has no agency credential message."))
	}
	credMap, ok := credMsg.(map[string]interface{})
	if !ok {
		return credMap, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
			"Agency credential message not map type."))
	}
	return credMap, nil
}
