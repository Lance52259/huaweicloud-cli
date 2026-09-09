// Package sso
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package sso

import (
	"net/http"

	"hwcloudcli/common"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

// 为获取accountId列表构造cliRequest
func prepareForAccountId() *model.CLIRequest {
	return &model.CLIRequest{
		Scheme:           model.HttpsScheme,
		Path:             "/v1/assigned-accounts",
		Method:           "GET",
		XApiExplorerAuth: false,
		HostList:         []string{identityCenterPortalUrl},
	}
}

// 远程获取accountId列表
func sendRequestForAccountId(at []byte) (map[string]string, error) {
	cliRequest := prepareForAccountId()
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
	return obtainAccountIdFromRsp(rsp)
}

// 从Response中解析accountId列表
func obtainAccountIdFromRsp(rsp *http.Response) (map[string]string, error) {
	accountIds := make(map[string]string)
	bodyMap, err := model.GetResponseBodyMap(rsp)
	if err != nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	accountIdList, ok := bodyMap["account_list"].([]interface{})
	if !ok || len(accountIdList) == 0 {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Response body has no account message."))
	}
	for _, accountIdInf := range accountIdList {
		accountIdMap, ok := accountIdInf.(map[string]interface{})
		if !ok {
			return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Accounts message not map type."))
		}
		if accountId, ok := accountIdMap["account_id"].(string); ok && accountId != util.NullString {
			if accountName, ok := accountIdMap["account_name"].(string); ok && accountName != util.NullString {
				accountIds[accountName] = accountId
			}
		}
	}

	if len(accountIds) == 0 {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
			"After parsing the response body has no accounts message."))
	}
	return accountIds, nil
}
