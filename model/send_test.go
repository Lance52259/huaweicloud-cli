// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package model

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
)

func TestFormatRequestBody(t *testing.T) {
	// nil body
	reader, err := FormatRequestBody(nil)
	assert.Nil(t, err)
	assert.NotNil(t, reader)
	data, readErr := io.ReadAll(reader)
	assert.Nil(t, readErr)
	assert.Equal(t, "", string(data))

	// empty string
	reader, err = FormatRequestBody("")
	assert.Nil(t, err)
	data, readErr = io.ReadAll(reader)
	assert.Nil(t, readErr)
	assert.Equal(t, "", string(data))

	// non-empty string
	reader, err = FormatRequestBody("test body")
	assert.Nil(t, err)
	data, readErr = io.ReadAll(reader)
	assert.Nil(t, readErr)
	assert.Equal(t, "test body", string(data))

	// []byte
	reader, err = FormatRequestBody([]byte("byte body"))
	assert.Nil(t, err)
	data, readErr = io.ReadAll(reader)
	assert.Nil(t, readErr)
	assert.Equal(t, "byte body", string(data))

	// io.Reader
	src := bytes.NewBufferString("reader body")
	reader, err = FormatRequestBody(src)
	assert.Nil(t, err)
	data, readErr = io.ReadAll(reader)
	assert.Nil(t, readErr)
	assert.Equal(t, "reader body", string(data))

	// invalid type
	reader, err = FormatRequestBody(12345)
	assert.Nil(t, reader)
	assert.NotNil(t, err)
}

func TestSendCLIRequest_Success(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "/test/path", r.URL.Path)
		assert.Equal(t, "param=value", r.URL.RawQuery)
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if _, writeErr := w.Write([]byte(`{"result":"ok"}`)); writeErr != nil {
			t.Logf("Failed to write response: %v", writeErr)
		}
	}))
	defer srv.Close()

	cliRequest := &CLIRequest{
		Scheme:   "http",
		Method:   "GET",
		Path:     "/test/path",
		Query:    "?param=value",
		HostList: []string{srv.Listener.Addr().String()},
	}

	rsp, err := SendCLIRequest(cliRequest, &RequestSendConfig{RetryCount: 0, IsTargetApi: false})
	assert.Nil(t, err)
	if rsp == nil {
		t.Fatal("expected non-nil response")
	}
	assert.True(t, util.IsSuccess(rsp.StatusCode))

	body, readErr := io.ReadAll(rsp.Body)
	assert.Nil(t, readErr)
	assert.Equal(t, `{"result":"ok"}`, string(body))
	if closeErr := rsp.Body.Close(); closeErr != nil {
		t.Logf("Failed to close response body: %v", closeErr)
	}
}

func TestSendCLIRequest_PostWithBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		body, readErr := io.ReadAll(r.Body)
		assert.Nil(t, readErr)
		assert.Equal(t, `{"key":"value"}`, string(body))
		w.WriteHeader(http.StatusCreated)
		if _, writeErr := w.Write([]byte(`{"id":"123"}`)); writeErr != nil {
			t.Logf("Failed to write response: %v", writeErr)
		}
	}))
	defer srv.Close()

	cliRequest := &CLIRequest{
		Scheme:   "http",
		Method:   "POST",
		Path:     "/api/resource",
		Body:     `{"key":"value"}`,
		HostList: []string{srv.Listener.Addr().String()},
	}

	rsp, err := SendCLIRequest(cliRequest, &RequestSendConfig{RetryCount: 0})
	assert.Nil(t, err)
	if rsp == nil {
		t.Fatal("expected non-nil response")
	}
	assert.Equal(t, http.StatusCreated, rsp.StatusCode)

	body, readErr := io.ReadAll(rsp.Body)
	assert.Nil(t, readErr)
	assert.Equal(t, `{"id":"123"}`, string(body))
	if closeErr := rsp.Body.Close(); closeErr != nil {
		t.Logf("Failed to close response body: %v", closeErr)
	}
}

func TestSendCLIRequest_MultiHostFirstFails(t *testing.T) {
	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		if _, writeErr := w.Write([]byte(`{"error":"server error"}`)); writeErr != nil {
			t.Logf("Failed to write response: %v", writeErr)
		}
	}))
	defer failSrv.Close()

	successSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		if _, writeErr := w.Write([]byte(`{"result":"ok"}`)); writeErr != nil {
			t.Logf("Failed to write response: %v", writeErr)
		}
	}))
	defer successSrv.Close()

	cliRequest := &CLIRequest{
		Scheme:   "http",
		Method:   "GET",
		Path:     "/test",
		HostList: []string{failSrv.Listener.Addr().String(), successSrv.Listener.Addr().String()},
	}

	rsp, err := SendCLIRequest(cliRequest, &RequestSendConfig{RetryCount: 0, IsTargetApi: false})
	assert.Nil(t, err)
	if rsp == nil {
		t.Fatal("expected non-nil response")
	}
	assert.Equal(t, http.StatusOK, rsp.StatusCode)

	body, readErr := io.ReadAll(rsp.Body)
	assert.Nil(t, readErr)
	assert.Equal(t, `{"result":"ok"}`, string(body))
	if closeErr := rsp.Body.Close(); closeErr != nil {
		t.Logf("Failed to close response body: %v", closeErr)
	}
}

func TestSendCLIRequest_AllHostsFail(t *testing.T) {
	srv1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv1.Close()

	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer srv2.Close()

	cliRequest := &CLIRequest{
		Scheme:   "http",
		Method:   "GET",
		Path:     "/test",
		HostList: []string{srv1.Listener.Addr().String(), srv2.Listener.Addr().String()},
	}

	rsp, err := SendCLIRequest(cliRequest, &RequestSendConfig{RetryCount: 0, IsTargetApi: false})
	assert.Nil(t, err)
	if rsp == nil {
		t.Fatal("expected non-nil response")
	}
	assert.Equal(t, http.StatusInternalServerError, rsp.StatusCode)
	if closeErr := rsp.Body.Close(); closeErr != nil {
		t.Logf("Failed to close response body: %v", closeErr)
	}
}

func TestSendCLIRequest_EmptyHostList(t *testing.T) {
	cliRequest := &CLIRequest{
		Scheme:   "http",
		Method:   "GET",
		Path:     "/test",
		HostList: []string{},
	}

	rsp, err := SendCLIRequest(cliRequest, nil)
	assert.Nil(t, rsp)
	assert.Nil(t, err)
}

func TestSendCLIRequest_WithHeaders(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "token123", r.Header.Get("X-Auth-Token"))
		assert.Equal(t, "custom/json", r.Header.Get("Content-Type"))
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cliRequest := &CLIRequest{
		Scheme:   "http",
		Method:   "GET",
		Path:     "/test",
		HostList: []string{srv.Listener.Addr().String()},
		Headers: common.InputParams{
			"X-Auth-Token": &common.InputParam{Value: "token123"},
			"Content-Type": &common.InputParam{Value: "custom/json"},
		},
	}

	rsp, err := SendCLIRequest(cliRequest, nil)
	assert.Nil(t, err)
	if rsp == nil {
		t.Fatal("expected non-nil response")
	}
	assert.Equal(t, http.StatusOK, rsp.StatusCode)
	if closeErr := rsp.Body.Close(); closeErr != nil {
		t.Logf("Failed to close response body: %v", closeErr)
	}
}

func TestSendCLIRequest_WithCookies(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("session")
		assert.Nil(t, err)
		assert.NotNil(t, cookie)
		assert.Equal(t, "abc123", cookie.Value)
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cliRequest := &CLIRequest{
		Scheme:   "http",
		Method:   "GET",
		Path:     "/test",
		HostList: []string{srv.Listener.Addr().String()},
		Cookie: common.InputParams{
			"session": &common.InputParam{Value: "abc123"},
		},
	}

	rsp, err := SendCLIRequest(cliRequest, nil)
	assert.Nil(t, err)
	if rsp == nil {
		t.Fatal("expected non-nil response")
	}
	assert.Equal(t, http.StatusOK, rsp.StatusCode)
	if closeErr := rsp.Body.Close(); closeErr != nil {
		t.Logf("Failed to close response body: %v", closeErr)
	}
}

func TestSendCLIRequest_ContentTypePriority(t *testing.T) {
	// Case 1: ContentType in Headers takes priority
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "application/xml", r.Header.Get("Content-Type"))
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cliRequest := &CLIRequest{
		Scheme:      "http",
		Method:      "POST",
		Path:        "/test",
		HostList:    []string{srv.Listener.Addr().String()},
		ContentType: "application/json",
		Headers: common.InputParams{
			"Content-Type": &common.InputParam{Value: "application/xml"},
		},
	}
	rsp, err := SendCLIRequest(cliRequest, nil)
	assert.Nil(t, err)
	if closeErr := rsp.Body.Close(); closeErr != nil {
		t.Logf("Failed to close response body: %v", closeErr)
	}

	// Case 2: ContentType in CLIRequest (no Content-Type in Headers)
	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "application/xml", r.Header.Get("Content-Type"))
		w.WriteHeader(http.StatusOK)
	}))
	defer srv2.Close()

	cliRequest2 := &CLIRequest{
		Scheme:      "http",
		Method:      "POST",
		Path:        "/test",
		HostList:    []string{srv2.Listener.Addr().String()},
		ContentType: "application/xml",
	}
	rsp2, err2 := SendCLIRequest(cliRequest2, nil)
	assert.Nil(t, err2)
	if closeErr := rsp2.Body.Close(); closeErr != nil {
		t.Logf("Failed to close response body: %v", closeErr)
	}

	// Case 3: Default application/json (no Content-Type anywhere)
	srv3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		w.WriteHeader(http.StatusOK)
	}))
	defer srv3.Close()

	cliRequest3 := &CLIRequest{
		Scheme:   "http",
		Method:   "POST",
		Path:     "/test",
		HostList: []string{srv3.Listener.Addr().String()},
	}
	rsp3, err3 := SendCLIRequest(cliRequest3, nil)
	assert.Nil(t, err3)
	if closeErr := rsp3.Body.Close(); closeErr != nil {
		t.Logf("Failed to close response body: %v", closeErr)
	}
}

func TestSendCLIRequest_NoSignWhenProfileNil(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify no Authorization header is set
		assert.Empty(t, r.Header.Get("Authorization"))
		assert.Empty(t, r.Header.Get("X-Auth-Token"))
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cliRequest := &CLIRequest{
		Scheme:           "http",
		Method:           "GET",
		Path:             "/test",
		HostList:         []string{srv.Listener.Addr().String()},
		XApiExplorerAuth: true,
	}

	rsp, err := SendCLIRequest(cliRequest, &RequestSendConfig{Profile: nil})
	assert.Nil(t, err)
	if rsp == nil {
		t.Fatal("expected non-nil response")
	}
	assert.Equal(t, http.StatusOK, rsp.StatusCode)
	if closeErr := rsp.Body.Close(); closeErr != nil {
		t.Logf("Failed to close response body: %v", closeErr)
	}
}

func TestSendCLIRequest_NoSignWhenXApiExplorerAuthFalse(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Empty(t, r.Header.Get("Authorization"))
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cliRequest := &CLIRequest{
		Scheme:           "http",
		Method:           "GET",
		Path:             "/test",
		HostList:         []string{srv.Listener.Addr().String()},
		XApiExplorerAuth: false,
	}

	rsp, err := SendCLIRequest(cliRequest, nil)
	assert.Nil(t, err)
	if rsp == nil {
		t.Fatal("expected non-nil response")
	}
	assert.Equal(t, http.StatusOK, rsp.StatusCode)
	if closeErr := rsp.Body.Close(); closeErr != nil {
		t.Logf("Failed to close response body: %v", closeErr)
	}
}

func TestSendCLIRequest_NilRequest(t *testing.T) {
	rsp, err := SendCLIRequest(nil, nil)
	assert.Nil(t, rsp)
	assert.NotNil(t, err)
}

func TestSendCLIRequest_ResponseBodyClosedOnFailover(t *testing.T) {
	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		if _, writeErr := w.Write([]byte(`{"error":"server error"}`)); writeErr != nil {
			t.Logf("Failed to write response: %v", writeErr)
		}
	}))
	defer failSrv.Close()

	successSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		if _, writeErr := w.Write([]byte(`{"result":"ok"}`)); writeErr != nil {
			t.Logf("Failed to write response: %v", writeErr)
		}
	}))
	defer successSrv.Close()

	cliRequest := &CLIRequest{
		Scheme:   "http",
		Method:   "GET",
		Path:     "/test",
		HostList: []string{failSrv.Listener.Addr().String(), successSrv.Listener.Addr().String()},
	}

	rsp, err := SendCLIRequest(cliRequest, &RequestSendConfig{RetryCount: 0, IsTargetApi: false})
	assert.Nil(t, err)
	if rsp == nil {
		t.Fatal("expected non-nil response")
	}
	assert.Equal(t, http.StatusOK, rsp.StatusCode)

	body, readErr := io.ReadAll(rsp.Body)
	assert.Nil(t, readErr)
	assert.Equal(t, `{"result":"ok"}`, string(body))
	if closeErr := rsp.Body.Close(); closeErr != nil {
		t.Logf("Failed to close response body: %v", closeErr)
	}
}

func TestSendCLIRequest_ContentTypeNilHeaderValue(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "application/json", r.Header.Get("Content-Type"))
		w.WriteHeader(http.StatusOK)
	}))
	defer srv.Close()

	cliRequest := &CLIRequest{
		Scheme:   "http",
		Method:   "POST",
		Path:     "/test",
		HostList: []string{srv.Listener.Addr().String()},
		Headers: common.InputParams{
			"Content-Type": nil,
		},
	}
	rsp, err := SendCLIRequest(cliRequest, nil)
	assert.Nil(t, err)
	if closeErr := rsp.Body.Close(); closeErr != nil {
		t.Logf("Failed to close response body: %v", closeErr)
	}
}

func TestSendCLIRequest_ReaderBodyMultiHost(t *testing.T) {
	firstSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer firstSrv.Close()

	secondSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, readErr := io.ReadAll(r.Body)
		assert.Nil(t, readErr)
		assert.Equal(t, `{"key":"value"}`, string(body))
		w.WriteHeader(http.StatusOK)
		if _, writeErr := w.Write([]byte(`{"result":"ok"}`)); writeErr != nil {
			t.Logf("Failed to write response: %v", writeErr)
		}
	}))
	defer secondSrv.Close()

	cliRequest := &CLIRequest{
		Scheme:   "http",
		Method:   "POST",
		Path:     "/test",
		Body:     bytes.NewReader([]byte(`{"key":"value"}`)),
		HostList: []string{firstSrv.Listener.Addr().String(), secondSrv.Listener.Addr().String()},
	}
	rsp, err := SendCLIRequest(cliRequest, &RequestSendConfig{RetryCount: 0, IsTargetApi: false})
	assert.Nil(t, err)
	if rsp == nil {
		t.Fatal("expected non-nil response")
	}
	assert.Equal(t, http.StatusOK, rsp.StatusCode)
	if closeErr := rsp.Body.Close(); closeErr != nil {
		t.Logf("Failed to close response body: %v", closeErr)
	}
}

func TestFormatRequestBody_ReaderPreRead(t *testing.T) {
	src := bytes.NewReader([]byte("reader body"))
	reader, err := FormatRequestBody(src)
	assert.Nil(t, err)
	data, readErr := io.ReadAll(reader)
	assert.Nil(t, readErr)
	assert.Equal(t, "reader body", string(data))

	reader2, err := FormatRequestBody(bytes.NewReader([]byte("second read")))
	assert.Nil(t, err)
	data2, readErr := io.ReadAll(reader2)
	assert.Nil(t, readErr)
	assert.Equal(t, "second read", string(data2))
}

// TestSendCLIRequest_NoRetryOn4xx 验证 4xx 客户端错误不应触发多 Host 故障转移重试。
// 4xx 错误（如 400 Bad Request、401 Unauthorized、403 Forbidden、404 Not Found）
// 是客户端问题，相同的请求发送到其他 Host 也会得到相同的结果，不应浪费网络资源重试。
// 当前实现（shouldRetryNextHost）对所有非 2xx/3xx 状态码均触发重试，这是一个已知缺陷。
// 修复后，仅 5xx 服务端错误和连接错误应触发 Host 故障转移。
func TestSendCLIRequest_NoRetryOn4xx(t *testing.T) {
	clientErrorCodes := []int{
		http.StatusBadRequest,          // 400
		http.StatusUnauthorized,        // 401
		http.StatusForbidden,           // 403
		http.StatusNotFound,            // 404
		http.StatusMethodNotAllowed,    // 405
		http.StatusConflict,            // 409
		http.StatusUnprocessableEntity, // 422
	}

	for _, code := range clientErrorCodes {
		t.Run(http.StatusText(code), func(t *testing.T) {
			var requestCount atomic.Int32
			srv1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requestCount.Add(1)
				w.WriteHeader(code)
				if _, writeErr := w.Write([]byte(`{"error":"client error"}`)); writeErr != nil {
					t.Logf("Failed to write response: %v", writeErr)
				}
			}))
			defer srv1.Close()

			srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requestCount.Add(1)
				w.WriteHeader(http.StatusOK)
				if _, writeErr := w.Write([]byte(`{"result":"ok"}`)); writeErr != nil {
					t.Logf("Failed to write response: %v", writeErr)
				}
			}))
			defer srv2.Close()

			cliRequest := &CLIRequest{
				Scheme:   "http",
				Method:   "GET",
				Path:     "/test",
				HostList: []string{srv1.Listener.Addr().String(), srv2.Listener.Addr().String()},
			}

			rsp, err := SendCLIRequest(cliRequest, &RequestSendConfig{RetryCount: 0, IsTargetApi: false})
			assert.Nil(t, err)
			if rsp != nil && rsp.Body != nil {
				if closeErr := rsp.Body.Close(); closeErr != nil {
					t.Logf("Failed to close response body: %v", closeErr)
				}
			}

			// 期望：4xx 错误不应触发重试，请求次数应为 1（仅发送到第一个 Host）
			// 当前 bug：requestCount == 2（4xx 也触发了 Host 故障转移）
			assert.Equal(t, int32(1), requestCount.Load(),
				"4xx status %d should NOT trigger host failover retry, but got %d requests", code, requestCount.Load())
		})
	}
}

// TestSendCLIRequest_RetryOn5xx 验证 5xx 服务端错误应触发多 Host 故障转移重试。
// 5xx 错误表示服务端问题，切换到其他 Host 可能成功，因此应触发重试。
func TestSendCLIRequest_RetryOn5xx(t *testing.T) {
	serverErrorCodes := []int{
		http.StatusInternalServerError, // 500
		http.StatusBadGateway,          // 502
		http.StatusServiceUnavailable,  // 503
		http.StatusGatewayTimeout,      // 504
	}

	for _, code := range serverErrorCodes {
		t.Run(http.StatusText(code), func(t *testing.T) {
			var requestCount atomic.Int32
			srv1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requestCount.Add(1)
				w.WriteHeader(code)
				if _, writeErr := w.Write([]byte(`{"error":"server error"}`)); writeErr != nil {
					t.Logf("Failed to write response: %v", writeErr)
				}
			}))
			defer srv1.Close()

			srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requestCount.Add(1)
				w.WriteHeader(http.StatusOK)
				if _, writeErr := w.Write([]byte(`{"result":"ok"}`)); writeErr != nil {
					t.Logf("Failed to write response: %v", writeErr)
				}
			}))
			defer srv2.Close()

			cliRequest := &CLIRequest{
				Scheme:   "http",
				Method:   "GET",
				Path:     "/test",
				HostList: []string{srv1.Listener.Addr().String(), srv2.Listener.Addr().String()},
			}

			rsp, err := SendCLIRequest(cliRequest, &RequestSendConfig{RetryCount: 0, IsTargetApi: false})
			assert.Nil(t, err)
			if rsp != nil && rsp.Body != nil {
				if closeErr := rsp.Body.Close(); closeErr != nil {
					t.Logf("Failed to close response body: %v", closeErr)
				}
			}

			// 期望：5xx 错误应触发重试，请求次数应为 2
			assert.Equal(t, int32(2), requestCount.Load(),
				"5xx status %d SHOULD trigger host failover retry, but got %d requests", code, requestCount.Load())
		})
	}
}

// TestSendCLIRequest_4xxReturnsFirstHostResponse 验证当 4xx 错误不触发重试时，
// 返回的是第一个 Host 的响应（包含错误信息），而非最后一个 Host 的响应。
func TestSendCLIRequest_4xxReturnsFirstHostResponse(t *testing.T) {
	srv1 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		if _, writeErr := w.Write([]byte(`{"error_code":"IAM.0001","error_msg":"Authentication failed"}`)); writeErr != nil {
			t.Logf("Failed to write response: %v", writeErr)
		}
	}))
	defer srv1.Close()

	srv2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		if _, writeErr := w.Write([]byte(`{"result":"should not reach here"}`)); writeErr != nil {
			t.Logf("Failed to write response: %v", writeErr)
		}
	}))
	defer srv2.Close()

	cliRequest := &CLIRequest{
		Scheme:   "http",
		Method:   "GET",
		Path:     "/test",
		HostList: []string{srv1.Listener.Addr().String(), srv2.Listener.Addr().String()},
	}

	rsp, err := SendCLIRequest(cliRequest, &RequestSendConfig{RetryCount: 0, IsTargetApi: false})
	assert.Nil(t, err)
	if rsp == nil {
		t.Fatal("expected non-nil response")
	}
	defer func() {
		if closeErr := rsp.Body.Close(); closeErr != nil {
			t.Logf("Failed to close response body: %v", closeErr)
		}
	}()

	// 期望：返回 401 状态码（第一个 Host 的响应）
	assert.Equal(t, http.StatusUnauthorized, rsp.StatusCode)

	body, readErr := io.ReadAll(rsp.Body)
	assert.Nil(t, readErr)
	assert.Contains(t, string(body), "Authentication failed")
}

// TestShouldRetryNextHost_4xxDoesNotRetry 直接测试 shouldRetryNextHost 函数，
// 验证 4xx 状态码不应触发重试（当前实现存在缺陷，所有非成功状态码均触发重试）。
func TestShouldRetryNextHost_4xxDoesNotRetry(t *testing.T) {
	clientErrors := []int{400, 401, 403, 404, 405, 409, 422}

	for _, code := range clientErrors {
		t.Run(http.StatusText(code), func(t *testing.T) {
			rsp := &http.Response{
				StatusCode: code,
				Body:       io.NopCloser(bytes.NewBufferString("")),
			}

			// index=0, hostCount=2：还有下一个 Host 可重试
			shouldRetry := shouldRetryNextHost(rsp, 0, 2)

			// 期望：4xx 不应触发重试
			// 当前 bug：shouldRetry == true
			assert.False(t, shouldRetry,
				"4xx status %d should NOT trigger retry to next host", code)
		})
	}
}

// TestShouldRetryNextHost_5xxDoesRetry 直接测试 shouldRetryNextHost 函数，
// 验证 5xx 状态码应触发重试。
func TestShouldRetryNextHost_5xxDoesRetry(t *testing.T) {
	serverErrors := []int{500, 502, 503, 504}

	for _, code := range serverErrors {
		t.Run(http.StatusText(code), func(t *testing.T) {
			rsp := &http.Response{
				StatusCode: code,
				Body:       io.NopCloser(bytes.NewBufferString("")),
			}

			// index=0, hostCount=2：还有下一个 Host 可重试
			shouldRetry := shouldRetryNextHost(rsp, 0, 2)

			// 期望：5xx 应触发重试
			assert.True(t, shouldRetry,
				"5xx status %d SHOULD trigger retry to next host", code)
		})
	}
}

// TestShouldRetryNextHost_NilResponse 验证无响应时应触发重试。
func TestShouldRetryNextHost_NilResponse(t *testing.T) {
	// rsp=nil 表示连接失败，应尝试下一个 Host
	shouldRetry := shouldRetryNextHost(nil, 0, 2)
	assert.True(t, shouldRetry, "nil response should trigger retry to next host")
}

// TestShouldRetryNextHost_LastHost 验证最后一个 Host 不应再触发重试。
func TestShouldRetryNextHost_LastHost(t *testing.T) {
	rsp := &http.Response{
		StatusCode: http.StatusInternalServerError,
		Body:       io.NopCloser(bytes.NewBufferString("")),
	}

	// index=1, hostCount=2：已是最后一个 Host
	shouldRetry := shouldRetryNextHost(rsp, 1, 2)
	assert.False(t, shouldRetry, "last host should not trigger retry")
}
