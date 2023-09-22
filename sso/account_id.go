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

// 为获取accountId列表构造cliRequest
func prepareForAccountId() *meta.CLIRequest {
	return &meta.CLIRequest{
		Scheme:           model.HttpsScheme,
		Path:             "/v1/assigned-accounts",
		Method:           "GET",
		XApiExplorerAuth: false,
		HostList:         []string{identityCenterPortalUrl},
	}
}

// 远程获取accountId列表
func sendRequestForAccountId(at string) (map[string]string, error) {
	var accountIds map[string]string
	cliRequest := prepareForAccountId()
	var err error
	var accountIdUrl string
	var requestForAccountId *http.Request
	for _, host := range cliRequest.HostList {
		accountIdUrl = model.ConstructUrl(cliRequest.Scheme, host, cliRequest.Path, cliRequest.Query)
		if requestForAccountId, err = http.NewRequest(cliRequest.Method, accountIdUrl, bytes.NewBuffer([]byte(util.NullString))); err != nil {
			util.CLIDebug(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
			err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
			continue
		}
		requestForAccountId.Header.Add(util.HeaderContentType, model.JsonContentType)
		requestForAccountId.Header.Add("access-token", at)
		util.CLIDebug("RequestUrl: " + accountIdUrl)
		if accountIds, err = obtainAccountId(requestForAccountId); err == nil {
			return accountIds, nil
		}
		util.CLIDebug(err.Error())
	}
	return accountIds, err
}

// 发送request请求并从Response中解析accountId列表信息
func obtainAccountId(request *http.Request) (map[string]string, error) {
	rsp, err := model.SendRequest(request, 0, false)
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
