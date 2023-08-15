// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package auth

import (
	"bytes"
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"net/http"
	"time"
)

// 为获取ClientId和ClientSecret构造cliRequest
func prepareForClientIdAndSecret(clientName, scope string) (*meta.CLIRequest, string, error) {
	bodyMap := map[string]interface{}{
		"client_name":                clientName,
		"client_type":                "public",
		"token_endpoint_auth_method": "client_secret_post",
		"grant_types":                []string{"urn:ietf:params:oauth:grant-type:device_code"},
		"response_types":             []string{"code"},
	}
	if scope != util.NullString {
		bodyMap["scopes"] = []string{scope}
	}
	cliRequest := &meta.CLIRequest{
		Scheme:           model.TagHttps,
		Path:             "/v1/clients",
		Method:           util.PostMethod,
		XApiExplorerAuth: false,
		HostList:         []string{identityCenterRegionUrl},
		Body:             bodyMap,
	}

	bodyStr, err := util.ConvertMapToJsonStr(cliRequest.Body)
	if err != nil {
		return cliRequest, util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	return cliRequest, bodyStr, err
}

// 远程获取ClientId和ClientSecret
func sendRequestForClientIdAndSecret(scope string) (*config.ClientIdAndSecret, error) {
	clientIdAndSecret := &config.ClientIdAndSecret{}
	clientName := fmt.Sprintf("%s_%d", util.CliShortName, time.Now().Unix())
	cliRequest, bodyStr, err := prepareForClientIdAndSecret(clientName, scope)
	if err != nil {
		return clientIdAndSecret, err
	}
	var url string
	var request *http.Request
	for _, host := range cliRequest.HostList {
		url = model.ConstructUrl(cliRequest.Scheme, host, cliRequest.Path, cliRequest.Query)
		if request, err = http.NewRequest(cliRequest.Method, url, bytes.NewBuffer([]byte(bodyStr))); err != nil {
			util.CLIDebug(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
			err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
			continue
		}
		request.Header.Add(util.HeaderContentType, model.TagApplicationJson)
		util.CLIDebug("RequestUrl: " + url)
		if clientIdAndSecret, err = obtainClientIdAndSecret(request); err != nil {
			util.CLIDebug(err.Error())
			err = util.OpenApiTagError(err)
			continue
		}
	}
	return clientIdAndSecret, err
}

// 发送request请求并从Response中解析ClientId、ClientSecret信息
func obtainClientIdAndSecret(request *http.Request) (*config.ClientIdAndSecret, error) {
	rsp, err := model.SendRequest(request, 0, false)
	if err != nil {
		return nil, err
	}
	return obtainClientIdAndSecretFromRsp(rsp)
}

// 从Response中解析ClientId、ClientSecret信息
func obtainClientIdAndSecretFromRsp(rsp *http.Response) (*config.ClientIdAndSecret, error) {
	var clientIdAndSecret config.ClientIdAndSecret
	bodyMap, err := model.GetResponseBodyMap(rsp)
	if err != nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	clientIdMap, ok := bodyMap["client_info"].(map[string]interface{})
	if !ok {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "ResponseBody has no client_info"))
	}
	if clientId, ok := clientIdMap["client_id"].(string); ok && clientId != util.NullString {
		clientIdAndSecret.ClientId = clientId
	}
	if clientSecret, ok := clientIdMap["client_secret"].(string); ok && clientSecret != util.NullString {
		clientIdAndSecret.ClientSecret = clientSecret
	}
	return &clientIdAndSecret, nil
}
