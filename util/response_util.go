// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package util

import (
    "errors"
    "fmt"
    "io/ioutil"
    "net/http"
    "strings"
)

// 根据response的contentType类型判断返回值是否要作为文件保存
func IsFileContentType(contentType string) bool {
    for _, fileContentType := range fileContentTypes {
        if strings.HasPrefix(contentType, fileContentType) {
            return true
        }
    }
    return false
}

// 获取response中要保存的文件的名称
func HandleFileResponse(response *http.Response) error {
    fileName := getResponseFileName(response.Header)
    if fileName == NullString {
        return OpenApiTagError(GetMessage(MSG_RESPONSE_FILE_NAME_UNKNOW_ERROR))
    }
    return DownloadFileToLocal(fileName, response.Body)
}

// 从response的"Content-Disposition"返回头中获取要保存的文件的名称
func getResponseFileName(header http.Header) string {
    if header == nil {
        return NullString
    }
    for _, content := range header.Values("Content-Disposition") {
        for _, fileName := range []string{"fileName=", "name="} {
            if strings.Contains(content, fileName) {
                name := strings.Split(content, fileName)
                if len(name) == 2 && len(name[1]) > 0 {
                    return standardDownloadFileName(name[1])
                }
            }
        }
    }
    return NullString
}

// 对要下载的文件的名称格式化处理
func standardDownloadFileName(fileName string) string {
    if strings.HasPrefix(fileName, ParamOnePrefix) {
        strings.Replace(fileName, ParamOnePrefix, "_", 1)
    }
    for _, char := range []string{"\\", "/", "<", ":", "*", "?", ">", "|"} {
        fileName = strings.ReplaceAll(fileName, char, "_")
    }
    fileName = UnquoteValue(fileName)
    // 当引号不成对出现时，UnquoteValue方法无效，此时手工删除名称中的双引号
    return strings.ReplaceAll(fileName, "\"", NullString)
}

// 请求失败时打印并日志记录请求头中的X-Request-Id
func RecordRequestId(response *http.Response, debugFlag bool) {
    if response == nil || len(response.Header) == 0 {
        return
    }
    for _, header := range []string{"X-Request-Id", "X-Obs-Request-Id"} {
        if requestId := response.Header.Get(header); requestId != NullString {
            logStr := fmt.Sprintf("API response X-Request-Id is %s, status code is %v.", requestId, response.StatusCode)
            if debugFlag {
                CLIDebug(fmt.Sprintf("API response X-Request-Id is %s.", requestId))
            } else if response.Request != nil {
                logStr = fmt.Sprintf("URL: %s, %s", response.Request.URL.String(), logStr)
            }
            if IsSuccess(response.StatusCode) {
                CliLogInfo(logStr)
            } else {
                CliLogError(logStr)
            }
            break
        }
    }
}

// 检查response是否正常返回，并返回其body体
func checkResponseBody(response *http.Response, debugFlag bool) ([]byte, error) {
    if response == nil {
        return nil, errors.New("response is null")
    }
    if response.Body == nil {
        return nil, errors.New(GetMessage(MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))
    }
    bodyByte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        return nil, fmt.Errorf("API response status code is %s", response.Status)
    }
    defer response.Body.Close()
    if len(string(bodyByte)) == 0 {
        return nil, errors.New(GetMessage(MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))
    }
    if !IsSuccess(response.StatusCode) {
        if debugFlag {
            CLIDebug(fmt.Sprintf("API response status code is %v.", response.StatusCode))
        }
        return nil, errors.New("API response body: " + strings.TrimSpace(strings.ReplaceAll(string(bodyByte), NewlineSeparator, OneSpaceStr)))
    }
    return bodyByte, nil
}

// 获取response的body体
func GetResponseBody(response *http.Response, debugFlag bool) ([]byte, error) {
    responseBody, err := checkResponseBody(response, debugFlag)
    if err != nil {
        RecordRequestId(response, debugFlag)
    }
    return responseBody, err
}
