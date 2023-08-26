// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package auth

import (
	"bytes"
	"errors"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"net/http"
	"time"
)

type DeviceCode struct {
	DeviceCode      string
	VerificationUri string
	ExpireAt        int64
}

func getDeviceCode(sa *config.SsoAuth, startUrl string) (*DeviceCode, error) {
	if sa.ClientIdAndSecret == nil {
		return nil, errors.New("no client id")
	}
	return sendRequestForDeviceCode(sa.ClientIdAndSecret, startUrl)
}

// 为获取DeviceCode构造cliRequest
func prepareForDeviceCode(cas *config.ClientIdAndSecret, startUrl string) (*meta.CLIRequest, string, error) {
	cliRequest := &meta.CLIRequest{
		Scheme:           model.TagHttps,
		Path:             "/v1/device/authorize",
		Method:           util.PostMethod,
		XApiExplorerAuth: false,
		HostList:         []string{identityCenterRegionUrl},
		Body: map[string]interface{}{
			"client_id":     cas.ClientId,
			"client_secret": cas.ClientSecret,
			"start_url":     startUrl,
		},
	}

	bodyStr, err := util.ConvertMapToJsonStr(cliRequest.Body)
	if err != nil {
		return cliRequest, util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	return cliRequest, bodyStr, err
}

// 远程获取DeviceCode
func sendRequestForDeviceCode(cas *config.ClientIdAndSecret, startUrl string) (*DeviceCode, error) {
	deviceCode := &DeviceCode{}
	cliRequest, bodyStr, err := prepareForDeviceCode(cas, startUrl)
	if err != nil {
		return deviceCode, err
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
		util.CLIDebug("RequestUrl: " + url)
		request.Header.Add(util.HeaderContentType, model.TagApplicationJson)
		if deviceCode, err = obtainDeviceCode(request); err == nil {
			return deviceCode, nil
		}
		util.CLIDebug(err.Error())
	}
	return deviceCode, err
}

// 发送request请求并从Response中解析DeviceCode信息
func obtainDeviceCode(request *http.Request) (*DeviceCode, error) {
	rsp, err := model.SendRequest(request, 0, false)
	if err != nil {
		return nil, util.OpenApiTagError(err)
	}
	return obtainDeviceCodeFromRsp(rsp)
}

// 从Response中解析DeviceCode信息
func obtainDeviceCodeFromRsp(rsp *http.Response) (*DeviceCode, error) {
	var dc DeviceCode
	bodyMap, err := model.GetResponseBodyMap(rsp)
	if err != nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
	}
	if deviceCode, ok := bodyMap["device_code"].(string); ok && deviceCode != util.NullString {
		dc.DeviceCode = deviceCode
	}
	if clientSecret, ok := bodyMap["verification_uri_complete"].(string); ok && clientSecret != util.NullString {
		dc.VerificationUri = clientSecret
	}
	if expireAt, ok := bodyMap["expires_in"].(float64); ok && expireAt != 0 {
		dc.ExpireAt = int64(expireAt) + time.Now().Unix()
	}
	return &dc, nil
}
