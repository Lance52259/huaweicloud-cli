// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package util

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
)

// 获取当前用户的家路径
func GetHomePath() (string, error) {
	usr, err := user.Current()
	if err != nil {
		return NullString, err
	}
	return usr.HomeDir, nil
}

// 对用户文件扩展名做校验
func IsBlackUploadFileExt(fileExt string) bool {
	return IsElemInSliceIgnoreCase(fileExt, blackUploadFileExt)
}

// 对文件后缀名及文件大小进行校验
func CheckInputFileExtAndSize(filePath string, maxFileSize int64) (string, error) {
	realPath, err := CheckInputFileSize(filePath, maxFileSize)
	if err != nil {
		return realPath, err
	}
	if IsBlackUploadFileExt(filepath.Ext(realPath)) {
		return realPath, UseTagError(GetMessage(MSG_FILE_INVALID_NAME_EXTENSION_ERROR))
	}
	return realPath, nil
}

// 校验用户入参中，被传入文件的大小,不超过20M; cli-jsonInput文件不超过5MB
func CheckInputFileSize(filePath string, maxFileSize int64) (string, error) {
	realPath, err := filepath.Abs(filePath)
	if err != nil {
		return realPath, UseTagError(GetMessage(MSG_PARAM_FILE_CANNOT_FIND_ERROR))
	}
	return realPath, checkFileSize(realPath, maxFileSize)
}

func checkFileSize(realPath string, maxFileSize int64) error {
	info, err := os.Stat(realPath)
	if err != nil {
		return UseTagError(handleStatParamFileErr(err))
	}
	if info.IsDir() {
		return UseTagError(GetMessage(MSG_PARAM_FILE_CANNOT_FIND_ERROR))
	}
	if info.Size() > maxFileSize {
		if maxFileSize == MaxMetadataFileSize {
			return UseTagError(GetMessage(MSG_FILE_OVERSIZE_ERROR))
		}
		return UseTagError(GetMessageWithOneParam(MSG_UPLOAD_FILE_OVERSIZED_ERROR, CliName))
	}
	return nil
}

func handleStatParamFileErr(err error) string {
	if os.IsPermission(err) {
		return GetMessage(MSG_FILE_PERMISSION_ERROR)
	}
	return GetMessage(MSG_PARAM_FILE_CANNOT_FIND_ERROR)
}

// 如果是自定义名字的对象 先通过空字符串获取到对象
func DeepCopyObjItems(srcObj interface{}) interface{} {
	if objMap, ok := srcObj.(map[string]interface{}); ok {
		newMap := make(map[string]interface{})
		for k, v := range objMap {
			newMap[k] = DeepCopyObjItems(v)
		}
		return newMap
	} else if objSlice, ok := srcObj.([]interface{}); ok {
		newSlice := make([]interface{}, len(objSlice))
		for index, value := range objSlice {
			newSlice[index] = DeepCopyObjItems(value)
		}
		return newSlice
	}
	// 普通类型
	return NullString
}

func isEmpty(obj interface{}) bool {
	if objMap, ok := obj.(map[string]interface{}); ok {
		if len(objMap) == 0 {
			return true
		}
		for _, v := range objMap {
			if !isEmpty(v) {
				return false
			}
		}
		return true
	} else if objSlice, ok := obj.([]interface{}); ok {
		if len(objSlice) == 0 {
			return true
		}
		for _, v := range objSlice {
			if !isEmpty(v) {
				return false
			}
		}
		return true
	}
	return obj == nil || obj == NullString
}

// 拷贝非空值
func CopyValidObjItem(value interface{}) interface{} {
	if valueMap, ok := value.(map[string]interface{}); ok {
		newMap := make(map[string]interface{})
		for k, v := range valueMap {
			// 去除空字符串参数的 value中存在填充的默认值情况
			if k == NullString {
				continue
			}
			var tmpVar = CopyValidObjItem(v)
			if !isEmpty(tmpVar) {
				newMap[k] = tmpVar
			}
		}
		return newMap
	} else if valueSlice, ok := value.([]interface{}); ok {
		newSlice := make([]interface{}, 0)
		for _, v := range valueSlice {
			var tmpVar = CopyValidObjItem(v)
			if !isEmpty(tmpVar) {
				newSlice = append(newSlice, tmpVar)
			}
		}
		return newSlice
	}
	// 普通类型
	return value
}

func isDigit(char byte) bool {
	return (char <= '9') && (char >= '0')
}

// 判断字符串中字符是否全为数字
func IsDigits(input string) bool {
	for index := 0; index < len(input); index++ {
		if !isDigit(input[index]) {
			return false
		}
	}
	return true
}

// 命令中指定了--cli-json-filter时，把参数中的中文unicode编码转为中文显示,并对结果进行JMESPath过滤
func JsonOutput(outputDef *OutputInfo, originBody string) (string, error) {
	processedBody := unicodeToChinese(originBody)
	result, err := GetFilteredJsonResult(outputDef, processedBody)
	if err != nil {
		return PrettyJsonStr(processedBody), err
	}
	return PrettyJsonStr(result), nil
}

// 对入参的json字符串格式化并输出
func UnicodeAndPrintPrettyJson(write io.Writer, originStr string) {
	if originStr == NullString {
		return
	}
	WritePrint(write, "%s\n", PrettyJsonStr(unicodeToChinese(originStr)))
}

// 对json结果格式化并输出
func PrettyJsonStr(jsonStr string) string {
	var formatJsonStr bytes.Buffer
	if err := json.Indent(&formatJsonStr, []byte(jsonStr), NullString, SpaceStr); err != nil {
		CLIDebug("Failed to indent bytes. Cause: " + err.Error())
		Warnln(GetMessageWithTwoParam(MSG_JSON_OR_XML_PARSE_FAIL_PRINT_ERROR, "json", err.Error()))
	} else {
		jsonStr = formatJsonStr.String()
	}
	return jsonStr
}

// 将response.Body中的unicode编码转成中文显示
func unicodeToChinese(raw string) string {
	unquoted, err := strconv.Unquote(strings.ReplaceAll(strconv.Quote(raw), `\\u`, `\u`))
	if err != nil {
		CliLogError("Failed to unquote string. Cause: " + err.Error())
		return raw
	}
	return unquoted
}

// 根据“cli-json-filter”的值对json结果进行过滤
func GetFilteredJsonResult(opi *OutputInfo, processedBody string) (string, error) {
	if opi.FilterExpression == NullString {
		return processedBody, nil
	}
	var dateMap interface{}
	err := ConvertStrToMap(processedBody, &dateMap)
	if err != nil {
		CLIDebug("Failed to convert string to map. Cause: " + err.Error())
		return processedBody, UseTagError(GetMessageWithTwoParam(MSG_OUTPUT_KNOWN_ERROR, "json", err.Error()))
	}
	result, err := getSpecifiedValueForJson(opi.FilterExpression, dateMap, opi.JsonFilterKey)
	if err != nil {
		CLIDebug("Failed to filter JSON result. Cause: " + err.Error())
		return processedBody, UseTagError(GetMessageWithOneParam(MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, err.Error()))
	}
	marshal, err := ConvertMapToJsonStr(result)
	if err != nil {
		CLIDebug("Failed to convert JMESPath query result to string. Cause: " + err.Error())
		return processedBody, UseTagError(GetMessageWithOneParam(MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, err.Error()))
	}
	return marshal, nil
}

// 判断是否包含--help参数
func IsHelp(paramArr []string) bool {
	for _, param := range paramArr {
		if strings.EqualFold(param, "--help") {
			return true
		}
	}
	return false
}

// 判断是否为自定义host
func IsSelfDefHost(hostStr string) bool {
	if strings.HasSuffix(hostStr, "myhuaweicloud"+DotCom) || strings.HasSuffix(hostStr, "huawei"+DotCom) || strings.HasSuffix(hostStr, "myhwclouds"+DotCom) {
		return false
	}
	return strings.HasSuffix(hostStr, DotCom) || strings.HasSuffix(hostStr, dotCn)
}

// 判断切片中是否包含某一元素(判断时忽略大小写)
func IsElemInSliceIgnoreCase(elem string, sliceValue []string) bool {
	for _, tempElem := range sliceValue {
		if strings.EqualFold(elem, tempElem) {
			return true
		}
	}
	return false
}

// 对私密信息进行部分脱敏处理
func AnonymizePartial(b []byte) string {
	r := []rune(string(b))
	if len(r) > 6 {
		return string(r[0:3]) + AnonymousString + string(r[len(r)-3:])
	} else if len(r) > 2 {
		return string(r[0:1]) + strings.Repeat(Asterisk, len(r)-2) + string(r[len(r)-1:])
	} else {
		return strings.Repeat(Asterisk, len(r))
	}
}

// 对私密信息进行完全脱敏处理
func AnonymizeAll() string {
	return AnonymousString
}

// 判断元素是否在切片中
func IsElemInSlice(elem string, sliceValue []string) bool {
	for _, tempElem := range sliceValue {
		if elem == tempElem {
			return true
		}
	}
	return false
}

func IsSuccess(statusCode int) bool {
	return statusCode >= 200 && statusCode < 400
}

func ClearByteMemory(sensitiveData ...[]byte) {
	for _, data := range sensitiveData {
		for i := 0; i < len(data); i++ {
			data[i] = 0
		}
	}
}

// 参数值去引号
func UnquoteValue(value string) string {
	unquoteParamValue, err := strconv.Unquote(value)
	if err == nil {
		return unquoteParamValue
	}
	return value
}

// 将字符串数组转为[aa|bb|cc]格式的字符串					····
func BracketJoined(list []string) string {
	return LeftBracket + strings.Join(list, VerticalLine) + RightBracket
}

// 返回support文档链接
func GetSupportUrl(usage supportDocUsage) string {
	supportDoc, ok := SupportDocUrlMap[usage]
	if !ok {
		return SupportBaseUrl
	}
	supportUrl, ok := supportDoc[Station]
	if !ok {
		return SupportBaseUrl
	}
	return SupportBaseUrl + supportUrl
}

// 解压时输出动画,提醒用户持续响应中
func SpinnerDuringBusy(done chan struct{}, wg *sync.WaitGroup, massage string) {
	WarnWithOutLineWrap(massage)
	defer wg.Done()
	ticker := time.NewTicker(time.Second)
	for i := 1; ; i++ {
		select {
		case <-done:
			WarnPrintf("\r%s...\n", massage)
			return
		case <-ticker.C:
			if i%4 == 0 {
				WarnPrintf("\b\b\b%3c\b\b\b", ' ')
			} else {
				WarnPrintf("%c", '.')
			}
		}
	}
}