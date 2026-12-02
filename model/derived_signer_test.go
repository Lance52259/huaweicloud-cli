// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package model

import (
	"bytes"
	"errors"
	"io"
	"net/http"
	"net/url"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/util"
)

func TestSignDerivedAKSK(t *testing.T) {
	request := &http.Request{
		Header: make(http.Header),
		URL:    &url.URL{Path: util.RefSeparator},
		Body:   io.NopCloser(bytes.NewBuffer([]byte("test"))),
	}
	request.Header.Add(util.HeaderContentSha256, "test")
	err := signDerivedAKSK(request, derivedAKSKAuth{[]byte("testAK"), []byte("testSK"), []byte(util.NullString), "iotda", "test"})
	assert.Nil(t, err)
	assert.Contains(t, request.Header.Get(util.HeaderAuth), util.DerivationAlgorithm+" Credential=testAK/")
	assert.Contains(t, request.Header.Get(util.HeaderAuth), "/test/iotda, SignedHeaders=x-sdk-content-sha256;x-sdk-date,")
}

func TestSignedHeaders(t *testing.T) {
	headers := make(http.Header)
	headers.Add(util.HeaderContentType, "test")
	headerList := signedHeaders(headers)
	assert.Len(t, headerList, 0)
	headers.Add(util.HeaderContentSha256, "test")
	headerList = signedHeaders(headers)
	assert.Equal(t, util.HeaderContentSha256, headerList[0])
}

func TestJoinSignedHeaders(t *testing.T) {
	signerHeaders := []string{"Test1", "test2"}
	headerStr := joinSignedHeaders(signerHeaders)
	assert.Equal(t, "test1;test2", headerStr)
}

func TestCanonicalRequest(t *testing.T) {
	request := &http.Request{
		Header: make(http.Header),
		URL:    &url.URL{Path: util.RefSeparator},
		Body:   io.NopCloser(bytes.NewBuffer([]byte("test")))}
	var signerHeaders []string
	canonicalReq, err := canonicalRequest(request, signerHeaders)
	assert.Nil(t, err)
	assert.Contains(t, canonicalReq, "\n/\n\n\n\n\n9f86d081")

	request.Header.Add(util.HeaderContentSha256, "test")
	canonicalReq, err = canonicalRequest(request, signerHeaders)
	assert.Nil(t, err)
	assert.Equal(t, "\n/\n\n\n\n\ntest", canonicalReq)
}

func TestCanonicalHeaders(t *testing.T) {
	request := &http.Request{
		Header: make(http.Header),
		URL:    &url.URL{Host: "testHost"},
	}
	var signerHeaders []string
	headerStr := canonicalHeaders(request, signerHeaders)
	assert.Equal(t, util.NewlineSeparator, headerStr)

	signerHeaders = append(signerHeaders, util.HeaderHost)
	request.Header.Add(util.HeaderHost, "test")
	request.Header.Add("Test01", "test02")
	headerStr = canonicalHeaders(request, signerHeaders)
	assert.Equal(t, "host:testHost\n", headerStr)

	signerHeaders = append(signerHeaders, "Test01")
	headerStr = canonicalHeaders(request, signerHeaders)
	assert.Equal(t, "host:testHost\ntest01:test02\n", headerStr)
}

func TestCanonicalBody(t *testing.T) {
	request := &http.Request{Body: io.NopCloser(bytes.NewBuffer([]byte{}))}
	canonicalBodyStr, err := canonicalBody(request)
	assert.Nil(t, err)
	assert.Contains(t, canonicalBodyStr, "e3b0c4")
	assert.Equal(t, http.NoBody, request.Body)
	assert.Equal(t, int64(0), request.ContentLength)

	request.Body = io.NopCloser(bytes.NewBuffer([]byte("test")))
	canonicalBodyStr, err = canonicalBody(request)
	assert.Nil(t, err)
	assert.Contains(t, canonicalBodyStr, "9f86d0")
	assert.Equal(t, io.NopCloser(bytes.NewBuffer([]byte("test"))), request.Body)
	assert.Equal(t, int64(4), request.ContentLength)
}

type closeErrorBody struct{}

func (closeErrorBody) Read([]byte) (int, error) { return 0, io.EOF }

func (closeErrorBody) Close() error { return errors.New("close error") }

func TestCanonicalBodyCloseError(t *testing.T) {
	request := &http.Request{Body: closeErrorBody{}}
	_, err := canonicalBody(request)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), util.GetMessageWithOneParam(util.MSG_CLOSE_REQUEST_BODY_FAILED, "close error"))
}

func TestStringToSignDerived(t *testing.T) {
	hashStr, err := stringToSignDerived("canonicalRequest", "iotdm", time.Now())
	assert.Nil(t, err)
	assert.Contains(t, hashStr, util.DerivationAlgorithm+util.NewlineSeparator)
	assert.Contains(t, hashStr, "iotdm\n52720711e97500e48eda91ad8bc7c83b2caa23ddae28671dfb1d7c06e46c6709")
}

func TestSetBasicDateForHeader(t *testing.T) {
	request := &http.Request{Header: make(http.Header)}
	newTime := setBasicDateForHeader(request)
	assert.Equal(t, newTime.UTC().Format(util.DerivedBasicDateFormat), request.Header[HeaderXDate][0])

	request.Header[HeaderXDate] = []string{"test"}
	newTime = setBasicDateForHeader(request)
	assert.Equal(t, newTime.UTC().Format(util.DerivedBasicDateFormat), request.Header[HeaderXDate][0])

}

func TestCanonicalURL(t *testing.T) {
	canonicalUrl := canonicalURL(util.NullString)
	assert.Equal(t, util.RefSeparator, canonicalUrl)

	canonicalUrl = canonicalURL("/test/url")
	assert.Equal(t, "/test/url/", canonicalUrl)

	canonicalUrl = canonicalURL("/test/url/")
	assert.Equal(t, "/test/url/", canonicalUrl)
}

func TestSignStringToSign(t *testing.T) {
	hm, err := signDerived("test", []byte{'t'})
	assert.Nil(t, err)
	assert.Contains(t, hm, "ac2e18")
}

func TestHmacsha256(t *testing.T) {
	testBytes, err := hmacsha256([]byte{'t'}, "test")
	assert.Nil(t, err)
	assert.Len(t, testBytes, 32)
}

func TestGetDerivationKey(t *testing.T) {
	derivationKey, err := getDerivationKey([]byte("testAK"), []byte("testSK"), "testInfo")
	assert.Nil(t, err)
	assert.Contains(t, string(derivationKey), "51859e")
}
