// Package util
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2024. All rights reserved.
package util

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// GetHomePath 获取当前用户的家路径
func GetHomePath() (string, error) {
	usr, err := user.Current()
	if err != nil {
		return NullString, err
	}
	return usr.HomeDir, nil
}

// IsBlackUploadFileExt 对用户文件扩展名做校验
func IsBlackUploadFileExt(fileExt string) bool {
	return IsElemInSliceIgnoreCase(fileExt, blackUploadFileExt)
}

// CheckInputFileExtAndSize 对文件后缀名及文件大小进行校验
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

// CheckInputFileSize 校验用户入参中，被传入文件的大小,不超过20M; cli-jsonInput文件不超过5MB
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

func isDigit(char byte) bool {
	return (char <= '9') && (char >= '0')
}

// IsDigits 判断字符串中字符是否全为数字
func IsDigits(input string) bool {
	for index := 0; index < len(input); index++ {
		if !isDigit(input[index]) {
			return false
		}
	}
	return true
}

// JsonOutput 命令中指定了--cli-json-filter时,把参数中的中文unicode编码转为中文显示,并对结果进行JMESPath过滤
func JsonOutput(outputDef *OutputInfo, originBody string) (string, error) {
	result, err := GetFilteredJsonResult(outputDef, originBody)
	if err != nil {
		return PrettyJsonStr(originBody), err
	}
	return PrettyJsonStr(result), nil
}

// UnicodeAndPrintPrettyJson 对入参的json字符串格式化并输出
func UnicodeAndPrintPrettyJson(write io.Writer, originStr string) {
	if originStr == NullString {
		return
	}
	WritePrint(write, "%s\n", PrettyJsonStr(originStr))
}

// PrettyJsonStr 对json结果格式化并输出
func PrettyJsonStr(jsonStr string) string {
	var formatJsonStr bytes.Buffer
	if err := json.Indent(&formatJsonStr, []byte(jsonStr), NullString, SpaceStr); err != nil {
		CLIDebug("Failed to indent bytes. Cause: " + err.Error())
		Warnln(GetMessageWithTwoParam(MSG_JSON_OR_XML_PARSE_FAIL_PRINT_ERROR, JsonFormat, err.Error()))
	} else {
		jsonStr = formatJsonStr.String()
	}
	return unicodeToChinese(jsonStr)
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

// GetFilteredJsonResult 根据"cli-json-filter"的值对json结果进行过滤
func GetFilteredJsonResult(opi *OutputInfo, processedBody string) (string, error) {
	if opi.FilterExpression == NullString {
		return processedBody, nil
	}
	var dateMap interface{}
	err := ConvertStrToMap(processedBody, &dateMap)
	if err != nil {
		CLIDebug("Failed to convert string to map. Cause: " + err.Error())
		return processedBody, UseTagError(GetMessageWithTwoParam(MSG_OUTPUT_KNOWN_ERROR, JsonFormat, err.Error()))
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

// IsSelfDefHost 判断是否为自定义host
func IsSelfDefHost(hostStr string) bool {
	if strings.HasSuffix(hostStr, "myhuaweicloud"+DotCom) || strings.HasSuffix(hostStr, "huawei"+DotCom) || strings.HasSuffix(hostStr, "myhwclouds"+DotCom) {
		return false
	}
	return strings.HasSuffix(hostStr, DotCom) || strings.HasSuffix(hostStr, dotCn)
}

// IsElemInSliceIgnoreCase 判断切片中是否包含某一元素(判断时忽略大小写)
func IsElemInSliceIgnoreCase(elem string, sliceValue []string) bool {
	for _, tempElem := range sliceValue {
		if strings.EqualFold(elem, tempElem) {
			return true
		}
	}
	return false
}

// AnonymizePartial 对敏感数据进行部分脱敏处理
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

// AnonymizeAll 对敏感数据进行完全脱敏处理
func AnonymizeAll() string {
	return AnonymousString
}

// IsElemInSlice 判断元素是否在切片中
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
		runtime.KeepAlive(data)
	}
}

// UnquoteValue 参数值去引号
func UnquoteValue(value string) string {
	unquoteParamValue, err := strconv.Unquote(value)
	if err == nil {
		return unquoteParamValue
	}
	return value
}

// BracketJoined 将字符串数组转为[aa|bb|cc]格式的字符串					····
func BracketJoined(list []string) string {
	return LeftBracket + strings.Join(list, VerticalLine) + RightBracket
}

// GetSupportUrl 返回support文档链接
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

// SpinnerDuringBusy 解压时输出动画,提醒用户持续响应中
func SpinnerDuringBusy(done chan struct{}, massage string) {
	WarnWithOutLineWrap(massage)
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

func GetLangFormHeaderLang() string {
	if RequestHeaderLang == RequestHeaderEn {
		return LangEn
	}
	return LangCn
}

// PathType 路径类型，标识各类路径遍历特征
type PathType string

// 各类型路径遍历特征常量
const (
	PathTypeParentLinux  PathType = "../" // Linux/类Unix 父目录跳转前缀
	PathTypeSlashDotDot  PathType = "/.." // Linux/类Unix 父目录跳转后缀
	PathTypeParentWin    PathType = `..\` // Windows 父目录跳转前缀
	PathTypeWinDotDot    PathType = `\..` // Windows 父目录跳转后缀
	PathTypeDotDot       PathType = ".."  // 裸双点
	PathTypeAbsSlash     PathType = "/"   // Linux 绝对路径前缀
	PathTypeAbsBackslash PathType = `\`   // Windows 绝对路径前缀
)

// RejectPathTraversal 检查参数是否存在路径遍历风险
// 拒绝 ../、/..、..\、\..、裸 ..、绝对路径前缀（/、\）,允许 .. 开头的合法文件名（如 "..secretfile"）
// 参数：paramValue: 参数值
// 返回：检测到路径遍历风险时返回错误，安全时返回 nil
func RejectPathTraversal(paramValue string) error {
	if strings.Contains(paramValue, string(PathTypeParentLinux)) || strings.Contains(paramValue, string(PathTypeSlashDotDot)) ||
		strings.Contains(paramValue, string(PathTypeParentWin)) || strings.Contains(paramValue, string(PathTypeWinDotDot)) ||
		paramValue == string(PathTypeDotDot) || strings.HasPrefix(paramValue, string(PathTypeAbsSlash)) || strings.HasPrefix(paramValue, string(PathTypeAbsBackslash)) {
		return CliTagError(GetMessage(MSG_COMPRESSING_FILE_PATH_INVALID_ERROR))
	}
	return nil
}
