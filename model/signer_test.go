// Package model
// Copyright (c) Huawei Technologies Co., Ltd. 2025-2025. All rights reserved.
package model

import (
	"bytes"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/util"
	"io"
	"net/http"
	"net/url"
	"testing"
	"time"
)

func TestSign_no_date_header(t *testing.T) {
	signer := Signer{accessKey: []byte("ak"), secretKey: []byte("sk")}
	headerMap := map[string][]string{"param1": {"value1a", "value1b"}}
	urlTest := &url.URL{Path: "/test/path1", RawQuery: "test=ss&&aa=bb"}
	request := &http.Request{
		URL:    urlTest,
		Header: headerMap,
		Body:   io.NopCloser(bytes.NewBufferString("test"))}
	err := signer.Sign(request)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Contains(t, request.Header.Get(HeaderAuthorization),
		"SDK-HMAC-SHA256 Access=ak, SignedHeaders=param1;x-sdk-date, Signature=")
}

func TestSign_has_date_header(t *testing.T) {
	signer := Signer{accessKey: []byte("ak"), secretKey: []byte("sk")}
	headerMap := map[string][]string{HeaderXDate: {"20250411T085833Z"}}
	urlTest := &url.URL{Path: "/test/path1", RawQuery: "test=ss&&aa=bb"}
	request := &http.Request{
		URL:    urlTest,
		Header: headerMap,
		Body:   io.NopCloser(bytes.NewBufferString("test"))}
	err := signer.Sign(request)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	expectStr := "SDK-HMAC-SHA256 Access=ak, SignedHeaders=x-sdk-date, Signature=932a5bdfb5d27a449d884d461c92c169440b93f154763c98e8c52706bd01522c"
	assert.Equal(t, expectStr, request.Header.Get(HeaderAuthorization))
}

func TestStringToSign(t *testing.T) {
	nowTime := time.Now()
	signStr, err := stringToSign("test", nowTime)
	assert.Nil(t, err)
	assert.Equal(t, "SDK-HMAC-SHA256\n"+nowTime.UTC().Format(util.DerivedBasicDateFormat)+
		"\n9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08", signStr)
}

func TestGetRequestHeaders_no_header(t *testing.T) {
	headerMap := map[string][]string{}
	request := &http.Request{Header: headerMap}
	headers := getRequestHeaders(request)
	assert.Nil(t, headers)
}

func TestGetRequestHeaders_has_header(t *testing.T) {
	headerMap := map[string][]string{"param1": {"value1a", "value1b"},
		"param2": {"value1c"}}
	request := &http.Request{Header: headerMap}
	headers := getRequestHeaders(request)
	assert.Equal(t, []string{"param1", "param2"}, headers)
}

func TestCanonicalReq_header_no_content(t *testing.T) {
	headerMap := map[string][]string{"param1": {"value1a", "value1b"}}
	urlTest := &url.URL{Path: "/test/path1", RawQuery: "test=ss&&aa=bb"}
	request := &http.Request{
		URL:    urlTest,
		Header: headerMap,
		Body:   io.NopCloser(bytes.NewBufferString("test"))}
	queryString, err := canonicalReq(request, []string{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "\n/test/path1/\naa=bb&test=ss\n\n\n\n9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08", queryString)
}

func TestCanonicalReq_header_has_content(t *testing.T) {
	headerMap := map[string][]string{HeaderContentSha256: {"value1a", "value1b"}}
	urlTest := &url.URL{Path: "/test/path2", RawQuery: "test=ss&&aa=bb"}
	request := &http.Request{
		URL:    urlTest,
		Header: headerMap,
		Body:   io.NopCloser(bytes.NewBufferString("test"))}
	queryString, err := canonicalReq(request, []string{})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "\n/test/path2/\naa=bb&test=ss\n\n\n\nvalue1a", queryString)
}

func TestCanonicalLowerHeaders_host(t *testing.T) {
	urlTest := &url.URL{Path: "/test/path2", RawQuery: "test=ss&&aa=bb", Host: "testHost"}
	headerMap := map[string][]string{"Host": {"value1a", "value1b"}}
	request := &http.Request{Header: headerMap, URL: urlTest}
	headers := []string{"host"}
	headerString := canonicalLowerHeaders(request, headers)
	assert.Equal(t, "host:testHost\n", headerString)
}

func TestCanonicalQueryString_sort(t *testing.T) {
	urlTest := &url.URL{RawQuery: "test=ss&&aa=bb&cc=dd"}
	request := &http.Request{URL: urlTest}
	queryString := canonicalQueryString(request)
	assert.Equal(t, "aa=bb&cc=dd&test=ss", queryString)
}

func TestCanonicalQueryString_escape(t *testing.T) {
	urlTest := &url.URL{RawQuery: "t}est=ss"}
	request := &http.Request{URL: urlTest}
	queryString := canonicalQueryString(request)
	assert.Equal(t, "t%7Dest=ss", queryString)
}

func TestShouldEscape_true(t *testing.T) {
	except := shouldEscape('s')
	assert.False(t, except)
}

func TestShouldEscape_false(t *testing.T) {
	except := shouldEscape('=')
	assert.True(t, except)
}

func TestEscape_no_shouldEscape_byte(t *testing.T) {
	except := escape("test")
	assert.Equal(t, "test", except)
}

func TestEscape_has_shouldEscape_byte(t *testing.T) {
	except := escape("\\test]中文")
	assert.Equal(t, "%5Ctest%5D%E4%B8%AD%E6%96%87", except)
}
