// Package model
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2024. All rights reserved.
package model

import (
	"crypto/rand"
	"errors"
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"math/big"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

func ConstructUrl(scheme, host, path, query string) string {
	return scheme + "://" + host + path + query
}

func SendSimpleRequest(req *http.Request, readTimeout, connectTimeout time.Duration) (*http.Response, error) {
	req.Header.Add(util.HeaderXLanguage, util.RequestHeaderLang)
	req.Header.Add(util.HeaderContentType, JsonContentType)
	client, err := BuildHttpClient(readTimeout, connectTimeout)
	if err != nil {
		return nil, err
	}
	req.Header.Add(HeaderUserAgent, getUserAgentValue())
	return client.Do(req)
}

// 校验请求协议
func isAllowReqScheme(reqUrl string) bool {
	return strings.EqualFold(reqUrl, HttpsScheme) || strings.EqualFold(reqUrl, "http")
}

func SendRequest(req *http.Request, retryCount int, isTargetApi bool) (*http.Response, error) {
	if !isAllowReqScheme(req.URL.Scheme) {
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, req.URL.Scheme))
	}
	req.Header.Add(HeaderUserAgent, getUserAgentValue())
	client, err := BuildHttpClient(config.TimeoutMap[config.ReadTimeoutOldParam], config.TimeoutMap[config.ConnectTimeoutOldParam])
	if err != nil {
		return nil, err
	}
	for i := 0; i <= retryCount; i++ {
		// 因为网络问题导致接口调用失败时，进行随机间隔时间重试
		if i > 0 {
			util.CLIDebug(fmt.Sprintf("Wait a moment for the %dst retrying…", i))
			SleepRandomTime(1, 4)
		}
		response, err := client.Do(req)
		if err != nil {
			if strings.Contains(err.Error(), util.NoConnection) || strings.Contains(err.Error(), util.IoTimeout) {
				util.DebugAndLog(fmt.Sprintf("API response error is %s.", getMaskingIpData(CutErrorUrl(err))))
				continue
			} else if strings.Contains(err.Error(), "Client.Timeout") {
				util.DebugAndLog(fmt.Sprintf("API response error is %s.", getMaskingIpData(CutErrorUrl(err))))
				return response, util.UseTagError(util.GetMessage(util.MSG_READ_TIMEOUT_TIPS))
			} else {
				// 此处不确定为APIE还是OPENAPI的error,故先不赋值错误分类标签
				return response, errors.New(getMaskingIpData(CutErrorUrl(err)))
			}
		} else if response != nil && isConnectError(response.StatusCode) {
			util.DebugAndLog(fmt.Sprintf("API response status code is %v.", response.StatusCode))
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

// CutErrorUrl 将url.Error的e.Op, e.URL属性隐藏，不输出url（url中可能包含加密参数的明文）
func CutErrorUrl(err error) string {
	var urlErr *url.Error
	if err == nil {
		return util.NullString
	}
	if errors.As(err, &urlErr) {
		if urlErr == nil || urlErr.Err == nil {
			return util.NullString
		}
		return urlErr.Err.Error()
	}
	return err.Error()
}

// SleepRandomTime 休眠timeBase-timeBase+timeFloat秒之间的随机时间
func SleepRandomTime(timeBase, timeFloat int64) {
	// 生成一个随机数，范围在[timeBase, timeBase+timeFloat]之间
	n, err := rand.Int(rand.Reader, big.NewInt(timeFloat))
	if err != nil {
		// 休眠timeBase毫秒
		time.Sleep(time.Duration(timeBase) * time.Second)
	} else {
		// 休眠n+timeBase毫秒
		time.Sleep(time.Duration(n.Int64()+timeBase) * time.Second)
	}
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
	userAgent, ok := util.UserAgentMap[util.Station]
	if !ok {
		userAgent = fmt.Sprintf("Cloud-CLI/%s", util.CliVersion)
	}
	if util.CheckCloudShell() {
		return strings.ReplaceAll(userAgent, "-CLI", "-CloudShell-CLI")
	}
	return userAgent
}

func GetResponseBodyMap(rsp *http.Response) (map[string]interface{}, error) {
	bodyByte, err := util.GetResponseBody(rsp, true)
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
