// Package model
// Copyright (c) Huawei Technologies Co., Ltd. 2024-2026. All rights reserved.
package model

import (
	"bytes"
	"errors"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"io"
	"net/http"
	"strings"
)

// RequestSendConfig 请求发送配置
type RequestSendConfig struct {
	Profile     *config.Profile // 认证Profile，nil表示不签名
	AuthMode    common.AuthMode // 单一AuthMode，当cliRequest.AuthMode为空时使用
	RetryCount  int             // 网络重试次数
	IsTargetApi bool            // 是否为目标API调用（影响错误提示）
}

// SendCLIRequest 统一请求发送入口
// 处理：URL构建 -> 请求创建 -> Header/Cookie设置 -> 可选签名 -> 发送 -> 跨Host重试
// 不处理：响应解析（由调用方负责）、Dry-run（由调用方提前判断）
func SendCLIRequest(cliRequest *CLIRequest, cfg *RequestSendConfig) (*http.Response, error) {
	if cliRequest == nil {
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, "nil request"))
	}
	if cfg == nil {
		cfg = &RequestSendConfig{}
	}

	// 预格式化Body，确保多 Host 重试时 body 可重复读取
	bodyBytes, bodyErr := preReadBody(cliRequest.Body)
	if bodyErr != nil {
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, bodyErr.Error()))
	}

	var rsp *http.Response
	var err error
	for i, host := range cliRequest.HostList {
		// 1. 创建请求（含Header/Cookie设置）
		req, reqErr := buildRequest(cliRequest, host, bodyBytes)
		if reqErr != nil {
			err = reqErr
			continue
		}

		// 2. 签名（仅当配置了Profile且请求需要认证时）
		if signErr := signRequest(req, cliRequest, cfg, i); signErr != nil {
			err = signErr
			continue
		}

		// 3. 发送请求
		util.CLIDebug("RequestUrl: " + ConstructUrl(cliRequest.Scheme, host, cliRequest.Path, cliRequest.Query))
		rsp, err = SendRequest(req, cfg.RetryCount, cfg.IsTargetApi)
		if err != nil {
			util.DebugAndLog(err.Error())
			err = util.OpenApiTagError(err)
			continue
		}

		// 4. 检查响应，非最后一个Host且失败时继续尝试下一个Host
		if shouldRetryNextHost(rsp, i, len(cliRequest.HostList)) {
			continue
		}

		return rsp, nil
	}

	return rsp, err
}

// preReadBody 预读Body为字节流，确保多 Host 重试时 body 可重复读取
func preReadBody(body interface{}) ([]byte, error) {
	bodyReader, bodyErr := FormatRequestBody(body)
	if bodyErr != nil {
		return nil, bodyErr
	}
	return io.ReadAll(bodyReader)
}

// buildRequest 创建HTTP请求并设置Header与Cookie
func buildRequest(cliRequest *CLIRequest, host string, bodyBytes []byte) (*http.Request, error) {
	var body io.Reader
	if len(bodyBytes) > 0 {
		body = bytes.NewReader(bodyBytes)
	} else {
		body = io.NopCloser(bytes.NewBuffer([]byte(util.NullString)))
	}
	urlStr := ConstructUrl(cliRequest.Scheme, host, cliRequest.Path, cliRequest.Query)
	req, reqErr := http.NewRequest(strings.ToUpper(cliRequest.Method), urlStr, body)
	if reqErr != nil {
		util.CLIDebug("Failed to build request. Cause: " + CutErrorUrl(reqErr))
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, CutErrorUrl(reqErr)))
	}
	addHeaders(req, cliRequest)
	addCookies(req, cliRequest)
	return req, nil
}

// addHeaders 添加请求头：优先使用入参Headers，否则按ContentType或默认application/json
func addHeaders(req *http.Request, cliRequest *CLIRequest) {
	hasContentType := false
	for k, v := range cliRequest.Headers {
		if v != nil {
			req.Header.Add(k, v.Value)
			if strings.EqualFold(k, util.HeaderContentType) {
				hasContentType = true
			}
		}
	}
	if !hasContentType {
		ct := cliRequest.ContentType
		if ct == util.NullString {
			ct = JsonContentType
		}
		req.Header.Add(util.HeaderContentType, ct)
	}
}

// addCookies 添加Cookie
func addCookies(req *http.Request, cliRequest *CLIRequest) {
	for k, v := range cliRequest.Cookie {
		if v != nil {
			req.AddCookie(&http.Cookie{
				Name:     k,
				Value:    strings.TrimPrefix(v.Value, k+util.EqualSign),
				HttpOnly: true,
			})
		}
	}
}

// signRequest 按index对应的AuthMode对请求签名
func signRequest(req *http.Request, cliRequest *CLIRequest, cfg *RequestSendConfig, index int) error {
	if cfg.Profile != nil && cliRequest.XApiExplorerAuth {
		authMode := cfg.AuthMode
		if len(cliRequest.AuthMode) > index {
			authMode = cliRequest.AuthMode[index]
		}
		if signErr := GetCred(req, cfg.Profile, authMode); signErr != nil {
			util.DebugAndLog(signErr.Error())
			return util.CliTagError(util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, signErr.Error()))
		}
	}
	return nil
}

// shouldRetryNextHost 判断当前Host响应是否失败且仍需尝试下一个Host
func shouldRetryNextHost(rsp *http.Response, index, hostCount int) bool {
	if rsp == nil || (!util.IsSuccess(rsp.StatusCode) && index < hostCount-1) {
		if rsp != nil && rsp.Body != nil {
			if closeErr := rsp.Body.Close(); closeErr != nil {
				util.DebugAndLog("Failed to close response body. Cause: " + closeErr.Error())
			}
		}
		return true
	}
	return false
}

// FormatRequestBody 将interface{}类型的Body转换为io.Reader
// io.Reader 类型会被预读为 []byte，确保多 Host 重试时 body 可重复读取
func FormatRequestBody(body interface{}) (io.Reader, error) {
	if body == nil {
		return io.NopCloser(bytes.NewBuffer([]byte(util.NullString))), nil
	}
	switch v := body.(type) {
	case string:
		if len(v) == 0 {
			return io.NopCloser(bytes.NewBuffer([]byte(util.NullString))), nil
		}
		return strings.NewReader(v), nil
	case []byte:
		return bytes.NewReader(v), nil
	case io.Reader:
		data, err := io.ReadAll(v)
		if err != nil {
			return nil, errors.New("failed to read request body: " + err.Error())
		}
		return bytes.NewReader(data), nil
	default:
		return nil, errors.New("invalid request data")
	}
}
