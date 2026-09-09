// Package sso
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package sso

import (
	"hwcloudcli/common"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"net/http"
)

// 为获取sts token列表构造cliRequest
func prepareForStsToken(ai, au string) *model.CLIRequest {
	return &model.CLIRequest{
		Scheme:           model.HttpsScheme,
		Path:             "/v1/credentials",
		Method:           "GET",
		XApiExplorerAuth: false,
		HostList:         []string{identityCenterPortalUrl},
		Query:            "?target_account_id=" + ai + "&agency_urn=" + au,
	}
}

// 远程获取sts token map信息
func sendRequestForStsToken(at []byte, ai, au string) (map[string]interface{}, error) {
	cliRequest := prepareForStsToken(ai, au)
	cliRequest.Headers = common.InputParams{
		"access-token": &common.InputParam{Value: string(at)},
	}
	rsp, err := model.SendCLIRequest(cliRequest, &model.RequestSendConfig{
		RetryCount:  0,
		IsTargetApi: false,
	})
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
