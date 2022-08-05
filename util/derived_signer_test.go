// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package util

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    sign "gitlab.huawei.com/go/apigw/v2/core"
    "io/ioutil"
    "net/http"
    "net/url"
    "testing"
    "time"
)

// 衍生AKSK认证方式生成认证信息
func TestSignDerivedAKSK(t *testing.T) {
    request := &http.Request{
        Header: make(http.Header),
        URL:    &url.URL{Path: "/"},
        Body:   ioutil.NopCloser(bytes.NewBuffer([]byte("test"))),
    }
    request.Header.Add(HeaderContentSha256, "test")
    err := SignDerivedAKSK(request, DerivedAKSKAuth{[]byte("testAK"), []byte("testSK"), []byte(NullString), "iotda", "test"})
    assert.Nil(t, err)
    assert.Contains(t, request.Header.Get(HeaderAuth), "V11-HMAC-SHA256 Credential=testAK/")
    assert.Contains(t, request.Header.Get(HeaderAuth), "/test/iotda, SignedHeaders=x-sdk-content-sha256;x-sdk-date,")
}

func TestSignedHeaders(t *testing.T) {
    headers := make(http.Header)
    headers.Add(HeaderContentType, "test")
    headerList := SignedHeaders(headers)
    assert.Len(t, headerList, 0)
    headers.Add(HeaderContentSha256, "test")
    headerList = SignedHeaders(headers)
    assert.Equal(t, HeaderContentSha256, headerList[0])
}

func TestSignedHeaderStr(t *testing.T) {
    signerHeaders := []string{"Test1", "test2"}
    headerStr := SignedHeaderStr(signerHeaders)
    assert.Equal(t, "test1;test2", headerStr)
}

func TestCanonicalRequest(t *testing.T) {
    request := &http.Request{
        Header: make(http.Header),
        URL:    &url.URL{Path: "/"},
        Body:   ioutil.NopCloser(bytes.NewBuffer([]byte("test")))}
    signerHeaders := []string{}
    canonicalRequest, err := CanonicalRequest(request, signerHeaders)
    assert.Nil(t, err)
    assert.Contains(t, canonicalRequest, "\n/\n\n\n\n\n9f86d081")

    request.Header.Add(HeaderContentSha256, "test")
    canonicalRequest, err = CanonicalRequest(request, signerHeaders)
    assert.Nil(t, err)
    assert.Equal(t, "\n/\n\n\n\n\ntest", canonicalRequest)
}

func TestCanonicalHeaders(t *testing.T) {
    request := &http.Request{
        Header: make(http.Header),
        URL:    &url.URL{Host: "testHost"},
    }
    signerHeaders := []string{}
    headerStr := CanonicalHeaders(request, signerHeaders)
    assert.Equal(t, "\n", headerStr)

    signerHeaders = append(signerHeaders, HeaderHost)
    request.Header.Add(HeaderHost, "test")
    request.Header.Add("Test01", "test02")
    headerStr = CanonicalHeaders(request, signerHeaders)
    assert.Equal(t, "host:testHost\n", headerStr)

    signerHeaders = append(signerHeaders, "Test01")
    headerStr = CanonicalHeaders(request, signerHeaders)
    assert.Equal(t, "host:testHost\ntest01:test02\n", headerStr)
}

func TestCanonicalBody(t *testing.T) {
    request := &http.Request{Body: ioutil.NopCloser(bytes.NewBuffer([]byte{}))}
    canonicalBodyStr, err := CanonicalBody(request)
    assert.Nil(t, err)
    assert.Contains(t, canonicalBodyStr, "e3b0c4")
    assert.Equal(t, ioutil.NopCloser(bytes.NewBuffer([]byte{})), request.Body)

    request.Body = ioutil.NopCloser(bytes.NewBuffer([]byte("test")))
    canonicalBodyStr, err = CanonicalBody(request)
    assert.Nil(t, err)
    assert.Contains(t, canonicalBodyStr, "9f86d0")
    assert.Equal(t, ioutil.NopCloser(bytes.NewBuffer([]byte("test"))), request.Body)
}

func TestStringToSignDerived(t *testing.T) {
    hashStr, err := StringToSignDerived("canonicalRequest", "iotdm", time.Now())
    assert.Nil(t, err)
    assert.Contains(t, hashStr, "V11-HMAC-SHA256\n")
    assert.Contains(t, hashStr, "iotdm\n52720711e97500e48eda91ad8bc7c83b2caa23ddae28671dfb1d7c06e46c6709")
}

func TestSetBasicDateForHeader(t *testing.T) {
    request := &http.Request{Header: make(http.Header)}
    newTime := setBasicDateForHeader(request)
    assert.Equal(t, newTime.UTC().Format(BasicDateFormat), request.Header[sign.HeaderXDate][0])

    request.Header[sign.HeaderXDate] = []string{"test"}
    newTime = setBasicDateForHeader(request)
    assert.Equal(t, newTime.UTC().Format(BasicDateFormat), request.Header[sign.HeaderXDate][0])

}

func TestCanonicalURL(t *testing.T) {
    canonicalUrl := CanonicalURL("")
    assert.Equal(t, "/", canonicalUrl)

    canonicalUrl = CanonicalURL("/test/url")
    assert.Equal(t, "/test/url/", canonicalUrl)

    canonicalUrl = CanonicalURL("/test/url/")
    assert.Equal(t, "/test/url/", canonicalUrl)
}

func TestEscape(t *testing.T) {
    result := escape("test")
    assert.Equal(t, "test", result)
    result = escape("test url")
    assert.Equal(t, "test%20url", result)
}

func TestIsCommonChar(t *testing.T) {
    assert.True(t, isCommonChar('s'))
    assert.False(t, isCommonChar(' '))
}

func TestSignStringToSign(t *testing.T) {
    hm, err := SignStringToSign("test", []byte{'t'})
    assert.Nil(t, err)
    assert.Contains(t, hm, "ac2e18")
}

func TestHmacsha256(t *testing.T) {
    bytes, err := hmacsha256([]byte{'t'}, "test")
    assert.Nil(t, err)
    assert.Len(t, bytes, 32)
}

func TestGetDerivationKey(t *testing.T) {
    key, err := GetDerivationKey([]byte("testAK"), []byte("testSK"), "testInfo")
    assert.Nil(t, err)
    assert.Contains(t, key, "51859e")
}
