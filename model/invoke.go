// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"errors"
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func ConstructUrl(scheme, host, path, query string) string {
	return scheme + "://" + host + path + query
}

func SendSimpleRequest(request *http.Request, readTimeout, connectTimeout time.Duration) (*http.Response, error) {
	request.Header.Add(util.XLanguage, util.RequestHeaderLang)
	client, err := BuildHttpClient(readTimeout, connectTimeout)
	if err != nil {
		return nil, err
	}
	request.Header.Add(userAgentReqHeader, getUserAgentValue())
	return client.Do(request)
}

// 校验请求协议
func isAllowReqScheme(reqUrl string) bool {
	return strings.EqualFold(reqUrl, TagHttps) || strings.EqualFold(reqUrl, "http")
}

func SendRequest(request *http.Request, retryCount int) (*http.Response, error) {
	var isTargetApi bool
	if retryCount != -1 {
		isTargetApi = true
	} else {
		retryCount = 0
	}
	if !isAllowReqScheme(request.URL.Scheme) {
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, request.URL.Scheme))
	}
	request.Header.Add(userAgentReqHeader, getUserAgentValue())
	client, err := BuildHttpClient(config.TimeoutMap[config.ReadTimeout], config.TimeoutMap[config.ConnectTimeout])
	if err != nil {
		return nil, err
	}
	for i := 0; i < retryCount+1; i++ {
		response, err := client.Do(request)
		if err != nil {
			if strings.Contains(err.Error(), "No connection") || strings.Contains(err.Error(), "i/o timeout") {
				continue
			} else if strings.Contains(err.Error(), "Client.Timeout") {
				return response, util.UseTagError(util.GetMessage(util.MSG_READ_TIMEOUT_TIP))
			} else {
				// 此处不确定为APIE还是OPENAPI的error,故先不赋值错误分类标签
				return response, errors.New(getMaskingIpData(err.Error()))
			}
		} else if response != nil && isConnectError(response.StatusCode) {
			util.DebugAndLog(fmt.Sprintf("%s %s: API response status code is %v.", request.Method, request.URL.String(), response.Status))
			if i < retryCount {
				continue
			}
			if isTargetApi {
				// 此处不确定为APIE还是OPENAPI的error,故先不赋值错误分类标签
				return nil, errors.New(util.GetMessageWithThreeParam(util.MSG_SERVICE_RETRY_ERROR,
					strconv.Itoa(i+1), strconv.Itoa(i), response.Status))
			}
		}
		return response, nil
	}
	if isTargetApi {
		return nil, util.NetWorkTagError(util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_RETRY_ERROR,
			strconv.Itoa(retryCount+1), strconv.Itoa(retryCount)))
	}
	return nil, util.NetWorkTagError(util.GetMessage(util.MSG_CONNECT_TIMEOUT_ERROR))
}

// 对调用API返回的错误信息中的IP脱敏
func getMaskingIpData(message string) string {
	ipv4Exp := "(2(5[0-5]|[0-4]\\d)|[0-1]?\\d{1,2})(\\.(2(5[0-5]|[0-4]\\d)|[0-1]?\\d{1,2})){3}"
	ipv6Exp := "([\\da-fA-F]{1,4})(:([\\da-fA-F]{1,4})){7}"
	ipv4Compile, err := regexp.Compile(ipv4Exp)
	if err != nil {
		ipv6Compile, err := regexp.Compile(ipv6Exp)
		if err != nil {
			return message
		}
		return string(ipv6Compile.ReplaceAll([]byte(message), []byte("*:*:*:*:*:*:*:*")))
	}
	replacedIpv4 := ipv4Compile.ReplaceAll([]byte(message), []byte("*.*.*.*"))
	ipv6Compile, err := regexp.Compile(ipv6Exp)
	if err != nil {
		return string(replacedIpv4)
	}
	return string(ipv6Compile.ReplaceAll(replacedIpv4, []byte("*:*:*:*:*:*:*:*")))
}

func getUserAgentValue() string {
	if util.CheckCloudShell() {
		return fmt.Sprintf("CloudShell-CLI/%s", util.CliVersion)
	} else if util.IsG42Environment() {
		return fmt.Sprintf("G42Cloud-CLI/%s", util.CliVersion)
	} else if util.IsECloudEnvironment() {
		return fmt.Sprintf("ECloud-CLI/%s", util.CliVersion)
	} else if util.IsCaeEnvironment() {
		return fmt.Sprintf("CaeCloud-CLI/%s", util.CliVersion)
	} else {
		return fmt.Sprintf("HCloud-CLI/%s", util.CliVersion)
	}
}

func GetResponseBodyMap(response *http.Response) (map[string]interface{}, error) {
	bodyByte, err := util.GetResponseBody(response, true)
	if err != nil {
		return nil, err
	}
	return ResponseBodyToMap(bodyByte)
}

func ResponseBodyToMap(bodyByte []byte) (map[string]interface{}, error) {
	var sample map[string]interface{}
	if err := util.ConvertStrToMap(string(bodyByte), &sample); err != nil {
		return nil, err
	}
	return sample, nil
}
