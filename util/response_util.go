// Package util
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2024. All rights reserved.
package util

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
)

// IsFileContentType 根据response的contentType类型判断返回值是否要作为文件保存
func IsFileContentType(contentType string) bool {
	for _, fileContentType := range fileContentTypes {
		if strings.HasPrefix(contentType, fileContentType) {
			return true
		}
	}
	return false
}

// 根据response的contentType类型判断返回值是否是html文件
func isHtmlContentType(rsp *http.Response) bool {
	contentType := GetContentType(rsp)
	return strings.Contains(contentType, HtmlContentType) || strings.Contains(contentType, xHtmlContentType)
}

// HandleFileResponse 获取response中要保存的文件的名称
func HandleFileResponse(response *http.Response) error {
	fileName := getResponseFileName(response.Header)
	if fileName == NullString {
		return OpenApiTagError(GetMessage(MSG_RESPONSE_FILE_NAME_UNKNOW_ERROR))
	}
	return DownloadRspFileToLocal(fileName, response.Body)
}

// 从response的"Content-Disposition"返回头中获取要保存的文件的名称
func getResponseFileName(header http.Header) string {
	if header == nil {
		return NullString
	}
	for _, content := range header.Values("Content-Disposition") {
		for _, fileName := range []string{"fileName=", "name="} {
			if !strings.Contains(content, fileName) {
				continue
			}
			name := strings.Split(content, fileName)
			// 2代表content中包含"fileName="或"name=",则需"="后的内容(即index为1)进行处理
			if len(name) == 2 && len(name[1]) > 0 {
				return standardDownloadFileName(name[1])
			}
		}
	}
	return NullString
}

// 对要下载的文件的名称格式化处理
func standardDownloadFileName(fileName string) string {
	for _, char := range []string{"\\", RefSeparator, "<", Colon, Asterisk, QuestionMark, ">", VerticalLine} {
		fileName = strings.ReplaceAll(fileName, char, Underscore)
	}
	fileName = UnquoteValue(fileName)
	// 当引号不成对出现时，UnquoteValue方法无效，此时手工删除名称中的双引号
	fileName = strings.ReplaceAll(fileName, "\"", NullString)
	if strings.HasPrefix(fileName, ParamOnePrefix) {
		fileName = strings.Replace(fileName, ParamOnePrefix, Underscore, 1)
	}
	return fileName
}

// RecordRequestId 请求失败时打印并日志记录请求头中的X-Request-Id
func RecordRequestId(response *http.Response, debugFlag bool) {
	if requestId := GetReqId(response); requestId != NullString {
		logStr := fmt.Sprintf("API response X-Request-Id is %s, status code is %v.", requestId, response.StatusCode)
		if debugFlag {
			CLIDebug(fmt.Sprintf("API response X-Request-Id is %s.", requestId))
		}
		if response.Request != nil {
			logStr = fmt.Sprintf("URL: %s, %s", response.Request.URL.String(), logStr)
		}
		if IsSuccess(response.StatusCode) {
			CliLogInfo(logStr)
		} else {
			CliLogError(logStr)
		}
	}
}

// GetReqId 获取请求ID
func GetReqId(rsp *http.Response) string {
	if rsp == nil || len(rsp.Header) == 0 {
		return NullString
	}
	return rsp.Header.Get("X-Request-Id")
}

// 检查response是否正常返回，并返回其body体
func checkResponseBody(response *http.Response, debugFlag bool) ([]byte, error) {
	if response == nil {
		return nil, errors.New(GetMessage(MSG_RESPONSE_EMPTY_ERROR))
	}
	if response.Body == nil {
		return nil, errors.New(GetMessage(MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))
	}
	bodyByte, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, errors.New(GetMessageWithOneParam(MSG_READ_RESPONSE_BODY_ERROR, err.Error()))
	}
	defer response.Body.Close()
	if len(string(bodyByte)) == 0 {
		return nil, errors.New(GetMessage(MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))
	}
	if !IsSuccess(response.StatusCode) {
		if debugFlag {
			CLIDebug(fmt.Sprintf("API response status code is %v.", response.StatusCode))
		}
		bodyStr := strings.TrimSpace(strings.ReplaceAll(string(bodyByte), NewlineSeparator, OneSpaceStr))
		if isHtmlContentType(response) {
			CliLogError("API response body: " + bodyStr)
			bodyStr = "API response body is too long, Check the details in the log file."
		} else {
			bodyStr = "API response body: " + bodyStr
		}
		return nil, errors.New(bodyStr)
	}
	return bodyByte, nil
}

// GetResponseBody 获取response的body体
func GetResponseBody(response *http.Response, debugFlag bool) ([]byte, error) {
	responseBody, err := checkResponseBody(response, debugFlag)
	if err != nil {
		RecordRequestId(response, debugFlag)
	}
	return responseBody, err
}

func GetContentType(response *http.Response) string {
	return response.Header.Get(HeaderContentType)
}
