// Package util
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package util

import (
	"strconv"
	"strings"
)

// GetErrInfo 把参数中的中文unicode编码转为中文显示,对结果进行JMESPath过滤,同时根据该返回值构造错误中心链接
func GetErrInfo(originStr string) (errorCode string, errorMsg string) {
	processedBody := unicodeToChinese(originStr)
	var dateMap interface{}
	if err := ConvertStrToMap(processedBody, &dateMap); err != nil {
		CLIDebug("Failed to convert string to map. Cause: " + err.Error())
		return
	}
	return getErrCodeAndMsgFromRespBody(dateMap)
}

// 从调用云服务API的请求的返回体中获取筛选出来的error code和error message
func getErrCodeAndMsgFromRespBody(body interface{}) (errorCode string, errorMsg string) {
	re := &responseError{codes: make([]string, 0), messages: make([]string, 0)}
	if bodyMap, ok := body.(map[string]interface{}); ok {
		re.getErrCodesAndMsgsFromMap(bodyMap)
	} else if bodyArray, ok := body.([]interface{}); ok {
		re.getErrCodesAndMsgsFromSlices(bodyArray)
	} else {
		return
	}
	return re.filterErrCodeAndMsg()
}

func (re *responseError) getErrCodesAndMsgsFromSlices(bodyArray []interface{}) {
	for _, child := range bodyArray {
		childMap, ok := child.(map[string]interface{})
		if ok {
			re.getErrCodesAndMsgsFromMap(childMap)
		}
	}
}

// 从调用云服务API的请求的返回体中解析获取所有可能用到的error code和error message
func (re *responseError) getErrCodesAndMsgsFromMap(bodyMap map[string]interface{}) {
	if len(bodyMap) == 0 {
		return
	}
	var errorCode string
	var errorMsg string
	for bodyKey, bodyValue := range bodyMap {
		if IsElemInSliceIgnoreCase(bodyKey, errorCodeSlice) {
			errorCode = getErrCode(bodyValue)
			if !IsElemInSliceIgnoreCase(errorCode, re.codes) {
				re.codes = append(re.codes, errorCode)
			}
		} else if IsElemInSliceIgnoreCase(bodyKey, errorMessageSlice) {
			errorMsg = getErrMessage(bodyValue)
			if !IsElemInSliceIgnoreCase(errorMsg, re.messages) {
				re.messages = append(re.messages, errorMsg)
			}
		} else if childMap, ok := bodyValue.(map[string]interface{}); ok {
			re.getErrCodesAndMsgsFromMap(childMap)
		} else if childArrays, ok := bodyValue.([]interface{}); ok {
			re.getErrCodesAndMsgsFromSlices(childArrays)
		}
	}
}

// 从调用云服务API的请求的返回体中解析获取error code
func getErrCode(codeValue interface{}) string {
	if codeValue == nil {
		return NullString
	}
	if codeStr, ok := codeValue.(string); ok {
		return codeStr
	} else if codeSlice, ok := codeValue.([]interface{}); ok {
		if len(codeSlice) == 0 {
			return NullString
		}
		// 如果是字符串数组类型，如[xxxx]，取数组第一个（一般也只有一个）
		if codeFirstStr, ok := codeSlice[0].(string); ok {
			return codeFirstStr
		}
	} else if errorCodeFloat, ok := codeValue.(float64); ok {
		// 不是字符串（即标准错误码：服务名.错误编号）的情况下，取一次float类型（即只有错误编号）
		return strconv.FormatFloat(errorCodeFloat, 'f', -1, 64)
	}
	return NullString
}

// 从调用云服务API的请求的返回体中解析获取error message
func getErrMessage(codeValue interface{}) string {
	if codeValue == nil {
		return NullString
	}
	if codeStr, ok := codeValue.(string); ok {
		return codeStr
	}
	return NullString
}

// 从所有的error code和error message列表中筛选最符合的
func (re *responseError) filterErrCodeAndMsg() (errorCode string, errorMsg string) {
	if re == nil {
		return
	}
	return getExceptedErrCode(re.codes), getExceptedErrMsg(re.messages)
}

// 优先选择服务名.错误码的格式
func getExceptedErrCode(codes []string) string {
	var exceptCode string
	if len(codes) <= 0 {
		return exceptCode
	}
	for _, code := range codes {
		if exceptCode == NullString {
			exceptCode = code
			continue
		}
		if strings.Contains(code, Separator) {
			return code
		}
	}
	return exceptCode
}

// 存在多个error message时，无法确定使用哪一条，故直接置空；只存在一条时，直接使用
func getExceptedErrMsg(messages []string) string {
	msgLen := len(messages)
	if msgLen <= 0 || msgLen > 1 {
		return NullString
	}
	return messages[0]
}
