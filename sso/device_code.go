// Package sso
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package sso

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

type DeviceCode struct {
	DeviceCode      string
	VerificationUri string
	ExpireAt        int64
}

func getDeviceCode(sa *config.SsoAuth, startUrl string) (*DeviceCode, error) {
	if sa.ClientIdAndSecret == nil {
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "No client id."))
	}
	return sendRequestForDeviceCode(sa.ClientIdAndSecret, startUrl)
}

// 为获取DeviceCode构造cliRequest
func prepareForDeviceCode(cas *config.ClientIdAndSecret, startUrl string) (*model.CLIRequest, string, error) {
	cliRequest := &model.CLIRequest{
		Scheme:           model.HttpsScheme,
		Path:             "/v1/device/authorize",
		Method:           util.PostMethod,
		XApiExplorerAuth: false,
		HostList:         []string{identityCenterRegionUrl},
		Body: map[string]interface{}{
			"client_id":     string(cas.ClientId),
			"client_secret": string(cas.ClientSecret),
			"start_url":     startUrl,
		},
	}

	bodyStr, err := util.ConvertMapToJsonStr(cliRequest.Body)
	if err != nil {
		return cliRequest, util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	return cliRequest, bodyStr, err
}

// 远程获取DeviceCode
func sendRequestForDeviceCode(cas *config.ClientIdAndSecret, startUrl string) (*DeviceCode, error) {
	cliRequest, bodyStr, err := prepareForDeviceCode(cas, startUrl)
	if err != nil {
		return nil, err
	}
	cliRequest.Body = bodyStr
	rsp, err := model.SendCLIRequest(cliRequest, &model.RequestSendConfig{
		RetryCount:  0,
		IsTargetApi: false,
	})
	if err != nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	return obtainDeviceCodeFromRsp(rsp)
}

// 从Response中解析DeviceCode信息
func obtainDeviceCodeFromRsp(rsp *http.Response) (*DeviceCode, error) {
	bodyMap, err := model.GetResponseBodyMap(rsp)
	if err != nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	deviceCode, ok := bodyMap["device_code"].(string)
	if !ok || deviceCode == util.NullString {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Response body has no device_code."))
	}
	verUri, ok := bodyMap["verification_uri_complete"].(string)
	if !ok || verUri == util.NullString {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Response body has no verification_uri_complete."))
	}
	if u, err := url.Parse(verUri); err != nil || u.Scheme != "https" || u.Host == "" {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "invalid verification_uri_complete from IdP response"))
	}
	// 根据配置语言跳转对应语言页面
	verUri = strings.ReplaceAll(verUri, "login.html#", fmt.Sprintf("login.html?locale=%s#", util.RequestHeaderLang))
	expireAt, ok := bodyMap["expires_in"].(float64)
	if !ok || expireAt == 0 {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Response body has no expires_in."))
	}
	return &DeviceCode{DeviceCode: deviceCode, VerificationUri: verUri, ExpireAt: int64(expireAt) + time.Now().Unix()}, nil
}
