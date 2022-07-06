// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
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
    bodyStr := "{\"Error\": {\"Code\": \"AccessDenied\", \"Message\": \"Access Denied\", \"RequestId\": \"38735671cxxxxxxxxxxxxxxxc7e81228\"}}"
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
    EqualError(t, err, "response is null")

    resp := http.Response{StatusCode: 403, Body: ioutil.NopCloser(bytes.NewBufferString(NullString))}
    body, err := checkResponseBody(&resp, true)
    EqualError(t, err, GetMessage(MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))
    assert.Nil(t, body)

    bodyStr := "{\"Error\": {\"Code\": \"AccessDenied\", \"Message\": \"Access Denied\", \"RequestId\": \"38735671cxxxxxxxxxxxxxxxc7e81228\"}}"
    resp = http.Response{StatusCode: 403, Body: ioutil.NopCloser(bytes.NewBufferString(bodyStr))}
    body, err = checkResponseBody(&resp, true)
    EqualError(t, err, "API response body: {\"Error\": {\"Code\": \"AccessDenied\", \"Message\": \"Access Denied\", \"RequestId\": \"38735671cxxxxxxxxxxxxxxxc7e81228\"}}")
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
}

func TestRecordRequestId(t *testing.T) {
    RemovePath(logFileForTest)
    resp := &http.Response{}
    setInfoLevelLogForTest()
    RecordRequestId(resp, true)
    bodyStr := "{\"Error\": {\"Code\": \"AccessDenied\", \"Message\": \"Access Denied\", \"RequestId\": \"38735671cxxxxxxxxxxxxxxxc7e81228\"}}"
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
    resp.Request = &http.Request{URL: &url.URL{Host: "test.com", Scheme: "https", Path: "/aaa/"}}
    RecordRequestId(resp, false)
    file, err = ioutil.ReadFile(logFileForTest)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Contains(t, string(file), "ERROR [][] - URL: https://test.com/aaa/, API response X-Request-Id is 123, status code is 403.")
}

func TestGetResponseBody(t *testing.T) {
    resp := &http.Response{}
    responseBody, err := GetResponseBody(resp, false)
    assert.NotNil(t, err)
    assert.Nil(t, responseBody)
    bodyStr := "{\"Error\": {\"Code\": \"AccessDenied\", \"Message\": \"Access Denied\", \"RequestId\": \"38735671cxxxxxxxxxxxxxxxc7e81228\"}}"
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
    assert.Equal(t, "-1959714607_aa.zip", name)
    name = standardDownloadFileName("\"test\"The*new<file|name.txt\"")
    assert.Equal(t, "testThe_new_file_name.txt", name)
}
