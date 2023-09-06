// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package util

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
	"testing"
)

func TestIsFileContentType(t *testing.T) {
	assert.False(t, IsFileContentType(NullString))
	assert.True(t, IsFileContentType("application/zip"))
	assert.False(t, IsFileContentType("xapplication/zip"))
}

func TestHandleFileResponse(t *testing.T) {
	bodyStr := "{\"Error\": {\"Code\": \"AccessDenied\", \"Message\": \"Access Denied\", \"RequestId\": \"testRequestIdValueOfNormalLength\"}}"
	resp := &http.Response{Header: map[string][]string{"Content-Disposition": {"fileName="}}, Body: ioutil.NopCloser(bytes.NewBufferString(bodyStr))}
	err := HandleFileResponse(resp)
	EqualError(t, err, fmt.Sprint(OpenApiError, GetMessage(MSG_RESPONSE_FILE_NAME_UNKNOW_ERROR)))
	fileName := "TestHandleFileResponse.txt"
	resp.Header["Content-Disposition"] = []string{"fileName=" + fileName}
	err = HandleFileResponse(resp)
	assert.Nil(t, err)
	info, err := os.Stat(fileName)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotZero(t, info.Size())
	RemovePath(fileName)
}

func TestGetResponseFileName(t *testing.T) {
	fileName := getResponseFileName(nil)
	assert.Empty(t, fileName)
	resp := http.Header{}
	fileName = getResponseFileName(resp)
	assert.Empty(t, fileName)
	resp["test"] = []string{"testA"}
	fileName = getResponseFileName(resp)
	assert.Empty(t, fileName)
	resp["Content-Disposition"] = []string{"testA"}
	fileName = getResponseFileName(resp)
	assert.Empty(t, fileName)
	resp["Content-Disposition"] = []string{"testA", "name=test"}
	fileName = getResponseFileName(resp)
	assert.Equal(t, "test", fileName)

}

func TestCheckResponseBody(t *testing.T) {
	_, err := checkResponseBody(nil, true)
	EqualError(t, err, GetMessage(MSG_RESPONSE_EMPTY_ERROR))

	resp := http.Response{StatusCode: 403, Header: http.Header{HeaderContentType: []string{"application/json"}}, Body: ioutil.NopCloser(bytes.NewBufferString(NullString))}
	body, err := checkResponseBody(&resp, true)
	EqualError(t, err, GetMessage(MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))
	assert.Nil(t, body)

	bodyStr := "{\"Error\": {\"Code\": \"AccessDenied\", \"Message\": \"Access Denied\", \"RequestId\": \"testRequestIdValueOfNormalLength\"}}"
	resp = http.Response{StatusCode: 403, Body: ioutil.NopCloser(bytes.NewBufferString(bodyStr))}
	body, err = checkResponseBody(&resp, true)
	EqualError(t, err, "API response body: {\"Error\": {\"Code\": \"AccessDenied\", \"Message\": \"Access Denied\", \"RequestId\": \"testRequestIdValueOfNormalLength\"}}")
	assert.Nil(t, body)

	resp = http.Response{StatusCode: 200}
	body, err = checkResponseBody(&resp, true)
	EqualError(t, err, GetMessage(MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))
	assert.Nil(t, body)

	bodyStr = "{\"Bucket\": {\"Name\": \"roma\"}}"
	resp.Body = ioutil.NopCloser(bytes.NewBufferString(bodyStr))
	body, err = checkResponseBody(&resp, true)
	assert.Nil(t, err)
	assert.Equal(t, []byte(bodyStr), body)
	resp.Body = ioutil.NopCloser(bytes.NewBufferString(bodyStr))
	body, err = checkResponseBody(&resp, false)
	assert.Nil(t, err)
	assert.Equal(t, []byte(bodyStr), body)

	resp.Header = http.Header{HeaderContentType: []string{HtmlContentType}}
	resp.StatusCode = 500
	resp.Body = ioutil.NopCloser(bytes.NewBufferString(bodyStr))
	body, err = checkResponseBody(&resp, true)
	assert.Nil(t, body)
	EqualError(t, err, "API response body is too long, Check the details in the log file.")
}

func TestRecordRequestId(t *testing.T) {
	RemovePath(logFileForTest)
	resp := &http.Response{}
	setInfoLevelLogForTest()
	RecordRequestId(resp, true)
	bodyStr := "{\"Error\": {\"Code\": \"AccessDenied\", \"Message\": \"Access Denied\", \"RequestId\": \"testRequestIdValueOfNormalLength\"}}"
	resp.StatusCode = 300
	resp.Body = ioutil.NopCloser(bytes.NewBufferString(bodyStr))
	resp.Header = map[string][]string{"X-Request-Id": {"123"}}
	RecordRequestId(resp, true)
	file, err := ioutil.ReadFile(logFileForTest)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Contains(t, string(file), "INFO [][] - API response X-Request-Id is 123, status code is 300.")

	resp.StatusCode = 403
	resp.Request = &http.Request{URL: &url.URL{Host: "test.xx", Scheme: "requestSchema", Path: "/test/"}}
	RecordRequestId(resp, false)
	file, err = ioutil.ReadFile(logFileForTest)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Contains(t, string(file), "ERROR [][] - URL: requestSchema://test.xx/test/, API response X-Request-Id is 123, status code is 403.")
}

func TestGetReqId(t *testing.T) {
	resp := &http.Response{}
	assert.Equal(t, NullString, GetReqId(resp))
	resp.Header = http.Header{}
	assert.Equal(t, NullString, GetReqId(resp))
	resp.Header.Set("X-Request-Id", "test")
	assert.Equal(t, "test", GetReqId(resp))
}

func TestGetResponseBody(t *testing.T) {
	resp := &http.Response{}
	responseBody, err := GetResponseBody(resp, false)
	EqualError(t, err, GetMessage(MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))
	assert.Nil(t, responseBody)
	bodyStr := "{\"Error\": {\"Code\": \"AccessDenied\", \"Message\": \"Access Denied\", \"RequestId\": \"testRequestIdValueOfNormalLength\"}}"
	resp.StatusCode = 200
	resp.Body = ioutil.NopCloser(bytes.NewBufferString(bodyStr))
	responseBody, err = GetResponseBody(resp, false)
	assert.Nil(t, err)
	assert.Equal(t, []byte(bodyStr), responseBody)
}

func TestStandardDownloadFileName(t *testing.T) {
	name := standardDownloadFileName("\"file.txt\"")
	assert.Equal(t, "file.txt", name)
	name = standardDownloadFileName("\"-1959714607\\aa.zip\"")
	assert.Equal(t, "_1959714607_aa.zip", name)
	name = standardDownloadFileName("\"test\"The" + Asterisk + "new<file|name.txt\"")
	assert.Equal(t, "testThe_new_file_name.txt", name)
}

func TestGetContentType(t *testing.T) {
	response := &http.Response{Header: http.Header{}}
	contentType := GetContentType(response)
	assert.Empty(t, contentType)
	response.Header["Content-Type"] = []string{"test1", "test2"}
	contentType = GetContentType(response)
	assert.Equal(t, "test1", contentType)
}
