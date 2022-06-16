// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
    "github.com/stretchr/testify/assert"
    "net/http"
    "testing"
)

func TestGetCredentialAKSK(t *testing.T) {
    url := "https://test.endpoint:8443/HWCloudCliTest"
    request, err := http.NewRequest("GET", url, nil)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = GetCredentialAKSK(request, []byte("test"), []byte(NullString), []byte(NullString))
    assert.NotNil(t, err)
    err = GetCredentialAKSK(request, []byte(NullString), []byte("test"), []byte( NullString))
    assert.NotNil(t, err)
    err = GetCredentialAKSK(request, []byte("test"), []byte("test"), []byte(NullString))
    assert.Nil(t, err)
    assert.Len(t, request.Header, 2)
    err = GetCredentialAKSK(request, []byte("test"), []byte("test"), []byte("test"))
    assert.Nil(t, err)
    assert.Len(t, request.Header, 3)
}

func TestHmacSha1(t *testing.T) {
    key := []byte("Y8g7q")
    value := []byte("1234")
    expected := []byte{0x12, 0x96, 0xfc, 0x58, 0xba, 0x1b, 0xe8, 0x53, 0xd9, 0xb6, 0x3d, 0xab, 0x19, 0x66, 0x4, 0x7d, 0xef, 0x2e, 0x70, 0x80}
    result := hmacSha1(key, value)
    assert.Equal(t, expected, result)
}

func TestGetBucketName(t *testing.T) {
    host := "https://bucket.obs.xxxxxx/object.txt"
    result := getBucketName(host)
    assert.Equal(t, "bucket", result)

    host = "https://obs.xxxxxx/object.txt"
    result = getBucketName(host)
    assert.Equal(t, NullString, result)

    host = "https:"
    result = getBucketName(host)
    assert.Equal(t, NullString, result)
}

func TestGetCanonicalizeResource(t *testing.T) {
    var url string
    url = "https://yyyyyy.xxx.xxxx.myhuaweicloud.com/object.txt"
    request, err := http.NewRequest("GET", url, nil)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    dstUrl := getCanonicalizeResource(request.URL)
    assert.Equal(t, "/yyyyyy/object.txt", dstUrl)

    url = "https://yyyyyy.xxx.xxxx.myhuaweicloud.com"
    request, err = http.NewRequest("GET", url, nil)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    dstUrl = getCanonicalizeResource(request.URL)
    assert.Equal(t, "/yyyyyy/", dstUrl)

    url = "https://"+obsHostPrefix+".xxxx.myhuaweicloud.com"
    request, err = http.NewRequest("GET", url, nil)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    dstUrl = getCanonicalizeResource(request.URL)
    assert.Equal(t, RefSeparator, dstUrl)

    url = "https://yyyyyy.xxx.xxxx.myhuaweicloud.com/object.txt?acl"
    request, err = http.NewRequest("GET", url, nil)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    dstUrl = getCanonicalizeResource(request.URL)
    assert.Equal(t, "/yyyyyy/object.txt?acl", dstUrl)

    url = "https://yyyyyy.xxx.xxxx.myhuaweicloud.com/object.txt?key1=value1&key2=value2"
    request, err = http.NewRequest("GET", url, nil)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    dstUrl = getCanonicalizeResource(request.URL)
    assert.Equal(t, "/yyyyyy/object.txt?key1=value1&key2=value2", dstUrl)

    url = "https://yyyyyy.xxx.xxx.com/object.txt"
    request, err = http.NewRequest("GET", url, nil)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    dstUrl = getCanonicalizeResource(request.URL)
    assert.Equal(t, "/yyyyyy.xxx.xxx.com/object.txt", dstUrl)
}

func TestGetSignHeader(t *testing.T) {
    paramMap := map[string][]string{
        "Content-Type": {"application/json;charset=UTF-8"},
        "Date":         {"Tue, 25 Aug 2020 08:51:59 GMT"},
    }
    tempHeader, signMembers := getSignHeader(paramMap)

    expectedTempHeader := map[string][]string{
        "content-md5":  {NullString},
        "content-type": {"application/json;charset=UTF-8"},
        "date":         {"Tue, 25 Aug 2020 08:51:59 GMT"},
    }
    expectedSignMembers := []string{"content-md5", "content-type", "date"}
    assert.Equal(t, expectedTempHeader, tempHeader)
    assert.Equal(t, expectedSignMembers, signMembers)

    paramMap["content-md5"] = []string{"content-md5"}
    tempHeader, signMembers = getSignHeader(paramMap)
    expectedTempHeader = map[string][]string{
        "content-md5":  {"content-md5"},
        "content-type": {"application/json;charset=UTF-8"},
        "date":         {"Tue, 25 Aug 2020 08:51:59 GMT"},
    }
    assert.Equal(t, expectedTempHeader, tempHeader)
    assert.Equal(t, expectedSignMembers, signMembers)
}

func TestGetObsHeader(t *testing.T) {
    tempHeader := map[string][]string{
        "content-md5":     {"content-md5", "content-md5"},
        "x-obs-test":      {"application/json", "charset=UTF-8"},
        "x-obs-meta-test": {"Tue", "08:51:59", "GMT"},
    }
    signMember := "content-md5"
    result := getObsHeader(tempHeader, signMember)
    expected := "content-md5,content-md5"
    assert.Equal(t, expected, result)

    signMember = "x-obs-test"
    result = getObsHeader(tempHeader, signMember)
    expected = "x-obs-test:application/json,charset=UTF-8"
    assert.Equal(t, expected, result)

    signMember = "x-obs-meta-test"
    result = getObsHeader(tempHeader, signMember)
    expected = "x-obs-meta-test:Tue,08:51:59,GMT"
    assert.Equal(t, expected, result)
}

func TestGetCanonicalizeHeader(t *testing.T) {

    inputHeaders := make(map[string][]string)
    inputHeaders[headerDate] = []string{"Sat, 12 Oct 2015 08:12:38 GMT"}
    dstHeader := getCanonicalizeHeader(inputHeaders)
    assert.Equal(t, "\n\nSat, 12 Oct 2015 08:12:38 GMT", dstHeader)

    inputHeaders[headerDateObs] = []string{"Tue, 15 Oct 2015 07:20:09 GMT"}
    inputHeaders[HeaderStsTokenObs] = []string{"YwkaRTbdY8g7q"}
    inputHeaders[HeaderHost] = []string{"bucket.obs.test.myhuaweicloud.com"}
    inputHeaders["x-obs-meta-name"] = []string{"name1", "name2"}

    dstHeader = getCanonicalizeHeader(inputHeaders)

    assert.Equal(t, "\n\n\nx-obs-date:Tue, 15 Oct 2015 07:20:09 GMT\nx-obs-meta-name:name1,name2\nx-obs-security-token:YwkaRTbdY8g7q", dstHeader)
}

func TestGetStringToSign(t *testing.T) {
    method := "GET"
    canonicalizeHeader := "Header"
    canonicalizeUrl := "https://test.endpoint/"
    result := getStringToSign(method, canonicalizeHeader, canonicalizeUrl)
    expected := "GET\nHeader\nhttps://test.endpoint/"
    assert.Equal(t, expected, result)
}

func TestGetCredentialOBSAKSK(t *testing.T) {
    url := "https://test.endpoint/"
    request, err := http.NewRequest("GET", url, nil)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = GetCredentialOBSAKSK(request, []byte("accessKey"), []byte("secretKey"), []byte(NullString), NullString)
    assert.Nil(t, err)
    assert.Len(t, request.Header["Authorization"], 1)

    delete(request.Header, "Authorization")
    temp := DryRunMode
    DryRunMode = true
    err = GetCredentialOBSAKSK(request, []byte("accessKey"), []byte("secretKey"), []byte("test"), "debugRequestHost")
    DryRunMode = temp
    assert.Nil(t, err)
    assert.Len(t, request.Header["Authorization"], 1)
    assert.Equal(t, []string{"test"}, request.Header["X-Obs-Security-Token"])

    err = GetCredentialOBSAKSK(request, []byte("accessKey"), []byte(NullString), []byte(NullString), NullString)
    assert.NotNil(t, err)
}

func TestBase64Encode(t *testing.T) {
    expected := "test"
    encodeStr := []byte{0xb5, 0xeb, 0x2d}
    result := Base64Encode(encodeStr)
    assert.Equal(t, expected, result)
}

func TestBase64Decode(t *testing.T) {
    expected := []byte{0xb5, 0xeb, 0x2d}
    result, err := Base64Decode("test")
    assert.Nil(t, err)
    assert.Equal(t, expected, result)
}
