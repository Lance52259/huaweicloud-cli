// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
	"github.com/stretchr/testify/assert"
	"net/http"
	"net/url"
	"testing"
)

func TestHmacSha1(t *testing.T) {
	testKey := []byte("Y8g7q")
	testValue := []byte("1234")
	expected := []byte{0x12, 0x96, 0xfc, 0x58, 0xba, 0x1b, 0xe8, 0x53, 0xd9, 0xb6, 0x3d, 0xab, 0x19, 0x66, 0x4, 0x7d, 0xef, 0x2e, 0x70, 0x80}
	result := hmacSha1(testKey, testValue)
	assert.Equal(t, expected, result)
}

func TestGetBucketName(t *testing.T) {
	testUrl := &url.URL{Host: "bucket.obs.test", Scheme: "requestSchema", Path: "object.txt"}
	result := getBucketName(testUrl)
	assert.Equal(t, "bucket", result)

	testUrl.Host = "obs.test"
	result = getBucketName(testUrl)
	assert.Equal(t, NullString, result)

	testUrl.Host = NullString
	result = getBucketName(testUrl)
	assert.Equal(t, NullString, result)
}

func TestGetCanonicalizeResource(t *testing.T) {
	testUrl := &url.URL{Host: "testA.testB.testC.myhuaweicloud" + DotCom, Scheme: "requestSchema", Path: "/object.txt"}
	Noteln(testUrl.String())
	dstUrl := getCanonicalizeResource(testUrl)
	assert.Equal(t, "/testA/object.txt", dstUrl)

	testUrl.RawQuery = "acl"
	Noteln(testUrl.String())
	dstUrl = getCanonicalizeResource(testUrl)
	assert.Equal(t, "/testA/object.txt?acl", dstUrl)

	testUrl.RawQuery = "param1=value1+param2=value2"
	Noteln(testUrl.String())
	dstUrl = getCanonicalizeResource(testUrl)
	assert.Equal(t, "/testA/object.txt?param1=value1+param2=value2", dstUrl)

	testUrl.Path = NullString
	Noteln(testUrl.String())
	dstUrl = getCanonicalizeResource(testUrl)
	assert.Equal(t, "/testA/", dstUrl)

	testUrl.Host = obsHostPrefix + ".testA.myhuaweicloud" + DotCom
	Noteln(testUrl.String())
	dstUrl = getCanonicalizeResource(testUrl)
	assert.Equal(t, RefSeparator, dstUrl)

	testUrl = &url.URL{Host: "testA.testB.testC" + DotCom, Scheme: "requestSchema", Path: "/object.txt"}
	Noteln(testUrl.String())
	dstUrl = getCanonicalizeResource(testUrl)
	assert.Equal(t, "/testA.testB.testC"+DotCom+"/object.txt", dstUrl)
}

func TestGetSignHeader(t *testing.T) {
	paramMap := map[string][]string{
		"Content-Type": {"application/json;charset=UTF-8"},
		"Date":         {"Tue, 25 Aug 2020 08:51:59 GMT"},
	}
	tempHeader, signMembers := getSignHeader(paramMap)

	expectedTempHeader := map[string][]string{
		headerContentMd5:  {NullString},
		HeaderContentType: {"application/json;charset=UTF-8"},
		"date":            {"Tue, 25 Aug 2020 08:51:59 GMT"},
	}
	expectedSignMembers := []string{headerContentMd5, HeaderContentType, "date"}
	assert.Equal(t, expectedTempHeader, tempHeader)
	assert.Equal(t, expectedSignMembers, signMembers)

	paramMap[headerContentMd5] = []string{"content"}
	tempHeader, signMembers = getSignHeader(paramMap)
	expectedTempHeader = map[string][]string{
		headerContentMd5:  {"content"},
		HeaderContentType: {"application/json;charset=UTF-8"},
		"date":            {"Tue, 25 Aug 2020 08:51:59 GMT"},
	}
	assert.Equal(t, expectedTempHeader, tempHeader)
	assert.Equal(t, expectedSignMembers, signMembers)
}

func TestGetObsHeader(t *testing.T) {
	tempHeader := map[string][]string{
		"testKey":         {"testKey", "testKey"},
		"x-obs-test":      {"application/json", "charset=UTF-8"},
		"x-obs-meta-test": {"Tue", "08:51:59", "GMT"},
	}
	signMember := "testKey"
	result := getObsHeader(tempHeader, signMember)
	expected := "testKey,testKey"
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
	inputHeaders[HeaderStsTokenObs] = []string{"testToken"}
	inputHeaders[HeaderHost] = []string{"bucket.obs.test.myhuaweicloud.xx"}
	inputHeaders["x-obs-meta-name"] = []string{"name1", "name2"}
	dstHeader = getCanonicalizeHeader(inputHeaders)
	assert.Equal(t, "\n\n\nx-obs-date:Tue, 15 Oct 2015 07:20:09 GMT\nx-obs-meta-name:name1,name2\n"+HeaderStsTokenObs+Colon+"testToken", dstHeader)
}

func TestGetStringToSign(t *testing.T) {
	method := "GET"
	canonicalizeHeader := "Header"
	canonicalizeUrl := "requestSchema://test.endpoint/"
	result := getStringToSign(method, canonicalizeHeader, canonicalizeUrl)
	expected := "GET\nHeader\nrequestSchema://test.endpoint/"
	assert.Equal(t, expected, result)
}

func TestGetCredentialOBSAKSK(t *testing.T) {
	request, err := http.NewRequest("GET", "requestSchema://test.endpoint/", nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = GetCredOBSAkSk(request, []byte("testAK"), []byte("testSK"), []byte(NullString), NullString)
	assert.Nil(t, err)
	assert.Len(t, request.Header[HeaderAuth], 1)

	delete(request.Header, HeaderAuth)
	temp := DryRunMode
	DryRunMode = true
	err = GetCredOBSAkSk(request, []byte("testAK"), []byte("testSK"), []byte("testST"), "debugRequestHost")
	DryRunMode = temp
	assert.Nil(t, err)
	assert.Len(t, request.Header[HeaderAuth], 1)
	assert.Equal(t, []string{"testST"}, request.Header["X-Obs-Security-Token"])

	err = GetCredOBSAkSk(request, []byte("testAK"), []byte(NullString), []byte(NullString), NullString)
	assert.NotNil(t, err)
}

func TestBase64Encode(t *testing.T) {
	expected := "test"
	testBytes := []byte{0xb5, 0xeb, 0x2d}
	result := Base64Encode(testBytes)
	assert.Equal(t, expected, result)
}

func TestBase64Decode(t *testing.T) {
	expected := []byte{0xb5, 0xeb, 0x2d}
	result, err := Base64Decode("test")
	assert.Nil(t, err)
	assert.Equal(t, expected, result)
}
