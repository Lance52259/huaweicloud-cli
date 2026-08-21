// Package sso
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package sso

import (
	"bytes"
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"net/http"
	"strconv"
	"time"
)

// 为获取ClientId和ClientSecret构造cliRequest
func prepareForClientIdAndSecret(clientName string) (*model.CLIRequest, string, error) {
	bodyMap := map[string]interface{}{
		"client_name":                clientName,
		"client_type":                "public",
		"token_endpoint_auth_method": "client_secret_post",
		"grant_types":                []string{"urn:ietf:params:oauth:grant-type:device_code"},
		"response_types":             []string{"code"},
	}
	cliRequest := &model.CLIRequest{
		Scheme:           model.HttpsScheme,
		Path:             "/v1/clients",
		Method:           util.PostMethod,
		XApiExplorerAuth: false,
		HostList:         []string{identityCenterRegionUrl},
		Body:             bodyMap,
	}

	bodyStr, err := util.ConvertMapToJsonStr(cliRequest.Body)
	if err != nil {
		return cliRequest, util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	return cliRequest, bodyStr, err
}

// 远程获取ClientId和ClientSecret
func sendRequestForClientIdAndSecret() (*config.ClientIdAndSecret, error) {
	clientIdAndSecret := &config.ClientIdAndSecret{}
	clientName := fmt.Sprintf("%s_%d", util.CliShortName, time.Now().Unix())
	cliRequest, bodyStr, err := prepareForClientIdAndSecret(clientName)
	if err != nil {
		return clientIdAndSecret, err
	}
	var clientIdUrl string
	var request *http.Request
	for _, host := range cliRequest.HostList {
		clientIdUrl = model.ConstructUrl(cliRequest.Scheme, host, cliRequest.Path, cliRequest.Query)
		if request, err = http.NewRequest(cliRequest.Method, clientIdUrl, bytes.NewBuffer([]byte(bodyStr))); err != nil {
			util.CLIDebug(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
			err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
			continue
		}
		request.Header.Add(util.HeaderContentType, model.JsonContentType)
		util.CLIDebug("RequestUrl: " + clientIdUrl)
		if clientIdAndSecret, err = obtainClientIdAndSecret(request); err == nil {
			return clientIdAndSecret, nil
		}
		util.CLIDebug(err.Error())
	}
	return clientIdAndSecret, err
}

// 发送request请求并从Response中解析ClientId、ClientSecret信息
func obtainClientIdAndSecret(request *http.Request) (*config.ClientIdAndSecret, error) {
	rsp, err := model.SendRequest(request, 0, false)
	if err != nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	return obtainClientIdAndSecretFromRsp(rsp)
}

// 从Response中解析ClientId、ClientSecret信息
func obtainClientIdAndSecretFromRsp(rsp *http.Response) (*config.ClientIdAndSecret, error) {
	bodyMap, err := model.GetResponseBodyMap(rsp)
	if err != nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	clientIdMap, ok := bodyMap["client_info"].(map[string]interface{})
	if !ok {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Response body has no client_info."))
	}
	clientId, ok := clientIdMap["client_id"].(string)
	if !ok || clientId == util.NullString {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Response body has no client_id."))
	}
	clientSecret, ok := clientIdMap["client_secret"].(string)
	if !ok || clientSecret == util.NullString {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Response body has no client_secret."))
	}
	expireTime, ok := clientIdMap["client_secret_expires_at"].(float64)
	if !ok || expireTime == 0 {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Response body has no client_secret_expires_at."))
	}
	return &config.ClientIdAndSecret{ClientId: config.SecureBytes(clientId), ClientSecret: config.SecureBytes(clientSecret), ExpiresAt: strconv.FormatInt(int64(expireTime), 10)}, nil
}
