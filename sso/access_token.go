// Package sso
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package sso

import (
	"bytes"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
	"net/http"
	"strconv"
)

// 为获取AccessToken构造cliRequest
func prepareForAccessToken(cas *config.ClientIdAndSecret, deviceCode, startUrl string) (*model.CLIRequest, string, error) {
	cliRequest := &model.CLIRequest{
		Scheme:           model.HttpsScheme,
		Path:             "/v1/tokens",
		Method:           util.PostMethod,
		XApiExplorerAuth: false,
		HostList:         []string{identityCenterRegionUrl},
		Body: map[string]interface{}{
			"client_id":     string(cas.ClientId),
			"client_secret": string(cas.ClientSecret),
			"device_code":   deviceCode,
			"grant_type":    "urn:ietf:params:oauth:grant-type:device_code",
			"redirect_uri":  startUrl,
		},
	}

	bodyStr, err := util.ConvertMapToJsonStr(cliRequest.Body)
	if err != nil {
		return cliRequest, util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	return cliRequest, bodyStr, err
}

// 远程获取AccessToken
func sendRequestForAccessToken(cas *config.ClientIdAndSecret, deviceCode, startUrl string) (*config.AccessTokenResult, bool, error) {
	var at *config.AccessTokenResult
	cliRequest, bodyStr, err := prepareForAccessToken(cas, deviceCode, startUrl)
	if err != nil {
		return at, false, err
	}
	var accessTokenUrl string
	var request *http.Request
	var flag bool
	for _, host := range cliRequest.HostList {
		accessTokenUrl = model.ConstructUrl(cliRequest.Scheme, host, cliRequest.Path, cliRequest.Query)
		if request, err = http.NewRequest(cliRequest.Method, accessTokenUrl, bytes.NewBuffer([]byte(bodyStr))); err != nil {
			err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
			continue
		}
		request.Header.Add(util.HeaderContentType, model.JsonContentType)
		if at, flag, err = obtainAccessToken(request); err == nil {
			return at, flag, nil
		}
	}
	return at, flag, err
}

// 发送request请求并从Response中解析AccessToken信息
func obtainAccessToken(request *http.Request) (*config.AccessTokenResult, bool, error) {
	rsp, err := model.SendRequest(request, 0, false)
	if err != nil {
		return nil, false, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	return obtainAccessTokenFromRsp(rsp)
}

// 从Response中解析AccessToken信息
func obtainAccessTokenFromRsp(rsp *http.Response) (*config.AccessTokenResult, bool, error) {
	bodyMap, flag, err := getAccessTokenRspBodyMap(rsp)
	if err != nil {
		return nil, flag, err
	}
	tokenMap, ok := bodyMap["token_info"].(map[string]interface{})
	if !ok {
		return nil, false, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Response body has no token_info."))
	}
	accessToken, ok := tokenMap["access_token"].(string)
	if !ok || accessToken == util.NullString {
		return nil, false, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Response body has no access_token."))
	}
	expireTime, ok := tokenMap["expires_in"].(float64)
	if !ok || expireTime == 0 {
		return nil, false, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, "Response body has no expires_in."))
	}
	return &config.AccessTokenResult{AccessToken: config.SecureBytes(accessToken), ExpiresAt: strconv.FormatInt(int64(expireTime), 10)}, false, nil
}

// 判断是否需要继续循环获取AccessToken
func getAccessTokenRspBodyMap(rsp *http.Response) (map[string]interface{}, bool, error) {
	if rsp == nil || rsp.Body == nil {
		return nil, false, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
			util.GetMessage(util.MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR)))
	}
	bodyByte, err := io.ReadAll(rsp.Body)
	if err != nil {
		return nil, false, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
			util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_BODY_ERROR, err.Error())))
	}
	defer rsp.Body.Close()
	defer util.ClearByteMemory(bodyByte)
	if len(bodyByte) == 0 {
		return nil, false, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
			util.GetMessage(util.MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR)))
	}
	util.RecordRequestId(rsp, false)
	sample := make(map[string]interface{})
	if err := util.ConvertStrToMap(string(bodyByte), &sample); err != nil {
		return nil, false, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, err.Error()))
	}
	if !util.IsSuccess(rsp.StatusCode) {
		errCode, ok := sample["error_code"].(string)
		if !ok {
			return nil, false, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, string(bodyByte)))
		}
		if errCode == "IIC.1608" {
			// error_code为IIC.1608时,表示用户登录中,需要循环获取AccessToken
			return nil, true, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
				"authorization pending exception"))
		} else if errCode == "IIC.1613" {
			// error_code为IIC.1613时,表示用户取消授权,需要停止获取AccessToken并返回错误
			return nil, false, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
				util.GetMessage(util.MSG_CANCEL_AUTHORIZATION_ERROR)))
		} else if errCode == "IIC.1612" {
			// error_code为IIC.1612时,表示用户登录超时,需要停止获取AccessToken
			return nil, false, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR,
				util.GetMessage(util.MSG_CONFIG_SSO_LOGIN_TIMEOUT_ERROR)))
		}
		return nil, false, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_SSO_LOGIN_ERROR, string(bodyByte)))
	}
	return sample, false, nil
}
