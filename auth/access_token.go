// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package auth

import (
	"bytes"
	"errors"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io/ioutil"
	"net/http"
	"strconv"
)

// 为获取AccessToken构造cliRequest
func prepareForAccessToken(cas *config.ClientIdAndSecret, deviceCode, startUrl string) (*meta.CLIRequest, string, error) {
	cliRequest := &meta.CLIRequest{
		Scheme:           model.TagHttps,
		Path:             "/v1/tokens",
		Method:           util.PostMethod,
		XApiExplorerAuth: false,
		HostList:         []string{identityCenterRegionUrl},
		Body: map[string]interface{}{
			"client_id":     cas.ClientId,
			"client_secret": cas.ClientSecret,
			"device_code":   deviceCode,
			"grant_type":    "urn:ietf:params:oauth:grant-type:device_code",
			"redirect_uri":  startUrl,
		},
	}

	bodyStr, err := util.ConvertMapToJsonStr(cliRequest.Body)
	if err != nil {
		return cliRequest, util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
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
	var url string
	var request *http.Request
	var flag bool
	for _, host := range cliRequest.HostList {
		url = model.ConstructUrl(cliRequest.Scheme, host, cliRequest.Path, cliRequest.Query)
		if request, err = http.NewRequest(cliRequest.Method, url, bytes.NewBuffer([]byte(bodyStr))); err != nil {
			err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
			continue
		}
		request.Header.Add(util.HeaderContentType, model.TagApplicationJson)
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
		return nil, false, util.OpenApiTagError(err)
	}
	return obtainAccessTokenFromRsp(rsp)
}

// 从Response中解析AccessToken信息
func obtainAccessTokenFromRsp(rsp *http.Response) (*config.AccessTokenResult, bool, error) {
	var at config.AccessTokenResult
	bodyMap, flag, err := getAccessTokenRspBodyMap(rsp)
	if err != nil {
		return nil, flag, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	tokenMap, ok := bodyMap["token_info"].(map[string]interface{})
	if !ok {
		return nil, false, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "ResponseBody has no token_info"))
	}
	if accessToken, ok := tokenMap["access_token"].(string); ok && accessToken != util.NullString {
		at.AccessToken = accessToken
	}
	if expireTime, ok := tokenMap["expires_in"].(float64); ok && expireTime != 0 {
		at.ExpiresAt = strconv.FormatInt(int64(expireTime), 10)
	}
	return &at, false, nil
}

// 判断是否需要继续循环获取AccessToken
func getAccessTokenRspBodyMap(rsp *http.Response) (map[string]interface{}, bool, error) {
	if rsp == nil || rsp.Body == nil {
		return nil, false, errors.New(util.GetMessage(util.MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))
	}
	bodyByte, err := ioutil.ReadAll(rsp.Body)
	if err != nil {
		return nil, false, errors.New(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_BODY_ERROR, err.Error()))
	}
	defer rsp.Body.Close()
	if len(bodyByte) == 0 {
		return nil, false, errors.New(util.GetMessage(util.MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))
	}
	util.RecordRequestId(rsp, false)
	var sample map[string]interface{}
	if err := util.ConvertStrToMap(string(bodyByte), &sample); err != nil {
		return nil, false, err
	}
	// error_code为IIC.1608时，需要循环获取AccessToken
	if !util.IsSuccess(rsp.StatusCode) {
		errCode, ok := sample["error_code"]
		if !ok {
			return nil, false, errors.New(string(bodyByte))
		}
		errCodeStr, isStr := errCode.(string)
		if !isStr {
			return nil, false, errors.New(string(bodyByte))
		}
		if errCodeStr == "IIC.1608" {
			return nil, true, errors.New("authorization pending exception")
		} else if errCodeStr == "IIC.1613" {
			return nil, false, errors.New(util.GetMessage(util.MSG_CANCEL_AUTHORIZATION_ERROR))
		}
		return nil, false, errors.New(string(bodyByte))
	}
	return sample, false, nil
}
