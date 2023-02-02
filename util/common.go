// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"os/user"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"unsafe"
)

// 获取当前用户的家路径
func GetHomePath() (string, error) {
	usr, err := user.Current()
	if err != nil {
		return NullString, err
	}
	return usr.HomeDir, nil
}

// 判断是否是windows系统
func IsWindows() bool {
	return runtime.GOOS == "windows"
}

// 判断是否是mac系统
func IsMacOS() bool {
	return runtime.GOOS == "darwin"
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
		return UseTagError(handleOsStatParamFileError(err))
	}
	if info.IsDir() {
		return UseTagError(GetMessage(MSG_PARAM_FILE_CANNOT_FIND_ERROR))
	}
	if info.Size() > maxFileSize {
		if maxFileSize == MaxMetadataFileSize {
			return UseTagError(GetMessage(MSG_READ_FILE_OVERSIZE_ERROR))
		}
		return UseTagError(GetMessageWithOneParam(MSG_CURRENT_UPLOAD_FILE_OVERSIZED_ERROR, CliName))
	}
	return nil
}

func handleOsStatParamFileError(err error) error {
	if os.IsPermission(err) {
		return errors.New(GetMessage(MSG_FILE_DIR_PERMISSION_ERROR))
	}
	return errors.New(GetMessage(MSG_PARAM_FILE_CANNOT_FIND_ERROR))
}

// 如果是自定义名字的对象 先通过空字符串获取到对象
func DeepCopyObjItems(srcObj interface{}) interface{} {
	if objMap, ok := srcObj.(map[string]interface{}); ok {
		newMap := make(map[string]interface{})
		for k, v := range objMap {
			newMap[k] = DeepCopyObjItems(v)
		}

		// maybe nil
		return newMap
	} else if objSlice, ok := srcObj.([]interface{}); ok {
		newSlice := make([]interface{}, len(objSlice))
		for index, value := range objSlice {
			newSlice[index] = DeepCopyObjItems(value)
		}

		// maybe nil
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
		Errorln(CliTagError(GetMessageWithTwoParam(MSG_JSON_OR_XML_PARSE_FAIL_PRINT_ERROR, "json", err.Error())))
	} else {
		jsonStr = formatJsonStr.String()
	}
	return jsonStr
}

// 根据write对象是否为空，输出参数内容
func WritePrint(write io.Writer, format string, outputStr ...interface{}) {
	if write == nil {
		fmt.Println(outputStr...)
	} else {
		fmt.Fprintf(write, format, outputStr...)
	}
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

// 把参数中的中文unicode编码转为中文显示,对结果进行JMESPath过滤,同时根据该返回值构造错误中心链接
func GetErrInfo(originStr string) (errorCode string, errorMsg string) {
	processedBody := unicodeToChinese(originStr)
	var dateMap interface{}
	err := ConvertStrToMap(processedBody, &dateMap)
	if err != nil {
		CLIDebug("Failed to convert string to map. Cause: " + err.Error())
		return errorCode, errorMsg
	}
	errorCode, errorMsg = getErrCodeAndMsgFromRespBody(dateMap)
	return errorCode, errorMsg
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

// 从调用云服务API的请求的返回体中获取筛选出来的error code和error message
func getErrCodeAndMsgFromRespBody(body interface{}) (code string, msg string) {
	re := &responseError{codes: make([]string, 0), messages: make([]string, 0)}
	if bodyMap, ok := body.(map[string]interface{}); ok {
		re.getErrCodesAndMsgsFromMap(bodyMap)
	} else if bodyArray, ok := body.([]interface{}); ok {
		re.getErrCodesAndMsgsFromSlices(bodyArray)
	} else {
		return NullString, NullString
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
func (re *responseError) filterErrCodeAndMsg() (code string, msg string) {
	if re == nil {
		return NullString, NullString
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

// 判断是否包含--help参数
func IsHelp(commandStr []string) bool {
	for index := 0; index < len(commandStr); index++ {
		if strings.EqualFold(commandStr[index], "--help") {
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

// 加锁读取本地metadata文件
func ReadMetadataFileWithLock(filepath string) ([]byte, error) {
	info, err := os.Stat(filepath)
	if err != nil {
		return nil, HandleOsStatError(err)
	}
	if info.Size() > MaxMetadataFileSize {
		return nil, fmt.Errorf(GetMessage(MSG_READ_FILE_OVERSIZE_ERROR))
	}
	return ReadFileWithLock(filepath)
}

// 加锁读取文件
func ReadFileWithLock(filepath string) ([]byte, error) {
	fd, err := os.Open(filepath)
	if err != nil {
		return nil, handleOsOpenError(err)
	}
	defer fd.Close()

	if err = GetFileLock(fd); err != nil {
		return nil, err
	}
	defer func() {
		if err := ReleaseFileLock(fd); err != nil {
			CLIDebug(GetMessageWithOneParam(MSG_RELEASE_FILE_LOCK_FAILED_ERROR, err.Error()))
		}
	}()

	return ioutil.ReadAll(fd)
}

func HandleOsStatError(err error) error {
	if os.IsPermission(err) {
		return errors.New(GetMessage(MSG_FILE_DIR_PERMISSION_ERROR))
	}
	if os.IsNotExist(err) {
		return errors.New(GetMessage(MSG_FILE_NOT_EXIST_ERROR))
	}
	return err
}

func handleOsOpenError(err error) error {
	if os.IsPermission(err) {
		return errors.New(GetMessage(MSG_FILE_PERMISSION_ERROR))
	}
	return err
}

// 加锁写入文件
func WriteFileWithLock(filename string, data []byte) error {
	fd, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return HandleOsOpenForWriteError(err)
	}
	defer fd.Close()

	if err = GetFileLock(fd); err != nil {
		return err
	}
	defer func() {
		if err := ReleaseFileLock(fd); err != nil {
			CLIDebug(GetMessageWithOneParam(MSG_RELEASE_FILE_LOCK_FAILED_ERROR, err.Error()))
		}
	}()

	n, err := fd.Write(data)
	if err != nil {
		return err
	}

	if n < len(data) {
		return errors.New(GetMessage(MSG_WRITE_CONTENT_TO_FILE_ERROR))
	}
	return nil
}

func HandleOsOpenForWriteError(err error) error {
	if os.IsPermission(err) {
		return errors.New(GetMessage(MSG_FILE_PERMISSION_ERROR))
	}
	if os.IsNotExist(err) {
		return errors.New(GetMessage(MSG_FILE_DIR_NOT_EXIST_ERROR))
	}
	return err
}

func handleFdWriteError(err error) error {
	if strings.Contains(err.Error(), NoSpaceToWritStr) {
		return errors.New(GetMessage(MSG_FILE_WRITE_TO_LOCAL_NO_SPACE_ERROR))
	}
	return err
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

// 拷贝文件
func CopyFile(srcPath, dstPath string) error {
	in, err := os.Open(srcPath)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(dstPath, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}

// 对私密信息进行部分脱敏处理
func AnonymizePartial(b []byte) string {
	if len(b) > 6 {
		return string(b[0:3]) + AnonymousString + string(b[len(b)-3:])
	} else if len(b) > 2 {
		return string(b[0:1]) + strings.Repeat(Asterisk, len(b)-2) + string(b[len(b)-1:])
	} else {
		return strings.Repeat(Asterisk, len(b))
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

// 检查是否为cloud shell环境
func CheckCloudShell() bool {
	return os.Getenv(specialEnvFlag) == cloudShellValue
}

// 检查是否为hcloud toolkit环境
func CheckHcloudToolkit() bool {
	return os.Getenv(specialEnvFlag) == hcloudToolkitValue
}

func IsSuccess(statusCode int) bool {
	return statusCode >= 200 && statusCode < 400
}

func SetRequestHeaderLang(lang string) {
	RequestHeaderLang = RequestHeaderCn
	if lang == LangEn {
		RequestHeaderLang = RequestHeaderEn
	}
}

func ClearStringMemory(sensitiveData ...string) {
	for _, data := range sensitiveData {
		// 对单个字符表示的字符串，Go的runtime实现的字符串共享字符数据，位于统一的一个staticbytes数组中
		// 所以禁止清除它，否则程序后面运行时所有从单个字符解析出的字符串为'\0'值；避免设置口令、密码等敏感信息的长度小于等于1
		if len(data) <= 1 {
			return
		}
		bs := *(*[]byte)(unsafe.Pointer(&data))
		for i := 0; i < len(bs); i++ {
			bs[i] = 0
		}
	}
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
		value = unquoteParamValue
	}
	return value
}

// 将字符串数组转为[aa|bb|cc]格式的字符串
func BracketSliceToString(list []string) string {
	var buffer bytes.Buffer
	buffer.WriteString(LeftBracket)
	buffer.WriteString(strings.Join(list, VerticalLine))
	buffer.WriteString(RightBracket)
	return buffer.String()
}

// 返回是否为华为云国际站环境
func IsIntlEnvironment() bool {
	return Environment == intlEnv
}

// 返回是否为华为云中国站环境
func IsCnEnvironment() bool {
	return Environment == cnEnv || Environment == gammaEnv || Environment == betaEnv
}

// 返回是否为伙伴云G42环境
func IsG42Environment() bool {
	return Environment == g42Env
}

// 返回是否为移动云环境
func IsECloudEnvironment() bool {
	return Environment == eCloudEnv
}

// 返回是否为马电云环境
func IsCaeEnvironment() bool {
	return Environment == caeEnv
}

// 判断是否为测试（beta）环境
func IsBetaEnvironment() bool {
	return Environment == betaEnv
}

// 返回support文档链接
func GetSupportUrl(usage supportDocUsage) string {
	supportDoc, ok := SupportDocUrlMap[usage]
	if !ok {
		return SupportBaseUrl
	}
	supportUrl, ok := supportDoc[Environment]
	if !ok {
		return SupportBaseUrl
	}
	return SupportBaseUrl + supportUrl
}

// 设置cli名称及短名
func SetCliName() {
	if IsG42Environment() {
		CliName = "G42Cloud CLI"
		CliShortName = "g42"
	} else if IsECloudEnvironment() {
		CliName = "ECLI"
		CliShortName = "ecloud"
	} else if IsCaeEnvironment() {
		CliName = "CaeCLI"
		CliShortName = "cae"
	} else {
		CliName = "KooCLI"
		CliShortName = "hcloud"
	}
}
