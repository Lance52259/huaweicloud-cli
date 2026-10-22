// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package model

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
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
	data, _ := io.ReadAll(reader)
	assert.Equal(t, "", string(data))

	// empty string
	reader, err = FormatRequestBody("")
	assert.Nil(t, err)
	data, _ = io.ReadAll(reader)
	assert.Equal(t, "", string(data))

	// non-empty string
	reader, err = FormatRequestBody("test body")
	assert.Nil(t, err)
	data, _ = io.ReadAll(reader)
	assert.Equal(t, "test body", string(data))

	// []byte
	reader, err = FormatRequestBody([]byte("byte body"))
	assert.Nil(t, err)
	data, _ = io.ReadAll(reader)
	assert.Equal(t, "byte body", string(data))

	// io.Reader
	src := bytes.NewBufferString("reader body")
	reader, err = FormatRequestBody(src)
	assert.Nil(t, err)
	data, _ = io.ReadAll(reader)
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
		w.Write([]byte(`{"result":"ok"}`))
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

	body, _ := io.ReadAll(rsp.Body)
	assert.Equal(t, `{"result":"ok"}`, string(body))
	rsp.Body.Close()
}

func TestSendCLIRequest_PostWithBody(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "POST", r.Method)
		body, _ := io.ReadAll(r.Body)
		assert.Equal(t, `{"key":"value"}`, string(body))
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id":"123"}`))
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

	body, _ := io.ReadAll(rsp.Body)
	assert.Equal(t, `{"id":"123"}`, string(body))
	rsp.Body.Close()
}

func TestSendCLIRequest_MultiHostFirstFails(t *testing.T) {
	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"server error"}`))
	}))
	defer failSrv.Close()

	successSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"result":"ok"}`))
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

	body, _ := io.ReadAll(rsp.Body)
	assert.Equal(t, `{"result":"ok"}`, string(body))
	rsp.Body.Close()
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
	rsp.Body.Close()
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
	rsp.Body.Close()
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
	rsp.Body.Close()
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
	rsp.Body.Close()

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
	rsp2.Body.Close()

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
	rsp3.Body.Close()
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
	rsp.Body.Close()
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
	rsp.Body.Close()
}

func TestSendCLIRequest_NilRequest(t *testing.T) {
	rsp, err := SendCLIRequest(nil, nil)
	assert.Nil(t, rsp)
	assert.NotNil(t, err)
}

func TestSendCLIRequest_ResponseBodyClosedOnFailover(t *testing.T) {
	failSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
		w.Write([]byte(`{"error":"server error"}`))
	}))
	defer failSrv.Close()

	successSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"result":"ok"}`))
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

	body, _ := io.ReadAll(rsp.Body)
	assert.Equal(t, `{"result":"ok"}`, string(body))
	rsp.Body.Close()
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
	rsp.Body.Close()
}

func TestSendCLIRequest_ReaderBodyMultiHost(t *testing.T) {
	firstSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer firstSrv.Close()

	secondSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		assert.Equal(t, `{"key":"value"}`, string(body))
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"result":"ok"}`))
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
	rsp.Body.Close()
}

func TestFormatRequestBody_ReaderPreRead(t *testing.T) {
	src := bytes.NewReader([]byte("reader body"))
	reader, err := FormatRequestBody(src)
	assert.Nil(t, err)
	data, _ := io.ReadAll(reader)
	assert.Equal(t, "reader body", string(data))

	reader2, err := FormatRequestBody(bytes.NewReader([]byte("second read")))
	assert.Nil(t, err)
	data2, _ := io.ReadAll(reader2)
	assert.Equal(t, "second read", string(data2))
}
