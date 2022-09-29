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

// 对用户上传文件扩展名做校验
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

// 校验用户入参中，被上传文件的大小,不超过20M; cli-jsonInput文件不超过5MB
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
		for key, value := range objMap {
			newMap[key] = DeepCopyObjItems(value)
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
			// 去除key值为空的 value中存在填充的默认值情况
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

// 以json形式输出
func PrintPrettyJson(outputDef *OutputInfo, input string, write io.Writer) {
	if len(input) == 0 {
		return
	}
	replacedInput, _ := replaceUnicodeAndFilterResult(outputDef, input, NullString)
	FormatPrintJsonResult(replacedInput, write)
}

// 对json结果格式化并输出
func FormatPrintJsonResult(jsonStr string, write io.Writer) {
	var formatJsonStr bytes.Buffer
	if err := json.Indent(&formatJsonStr, []byte(jsonStr), NullString, SpaceStr); err != nil {
		CLIDebug("Failed to indent bytes. Cause: " + err.Error())
		Errorln(CliTagError(GetMessageWithTwoParam(MSG_JSON_OR_XML_PARSE_FAIL_PRINT_ERROR, "json", err.Error())))
	} else {
		jsonStr = formatJsonStr.String()
	}
	WritePrint(write, "%s\n", jsonStr)
}

// 根据write对象是否为空，输出参数内容
func WritePrint(write io.Writer, format string, outputStr ...interface{}) {
	if write == nil {
		fmt.Println(outputStr...)
	} else {
		fmt.Fprintf(write, format, outputStr...)
	}
}

// 处理response内容，对其内容过滤并从中拼接出错误中心链接
func GetPrettyJson(outputDef *OutputInfo, input, service string) (string, string) {
	replacedUnicode, errorCenterLink := replaceUnicodeAndFilterResult(outputDef, input, service)
	var prettyJson bytes.Buffer
	err := json.Indent(&prettyJson, []byte(replacedUnicode), NullString, SpaceStr)
	if err != nil {
		return replacedUnicode, errorCenterLink
	}
	return prettyJson.String(), errorCenterLink
}

// 将response.Body中的unicode编码转成中文显示
func unicodeToChinese(raw string) (string, error) {
	return strconv.Unquote(strings.ReplaceAll(strconv.Quote(raw), `\\u`, `\u`))
}

// 把参数中的中文unicode编码转为中文显示,对结果进行JMESPath过滤,同时根据该返回值构造错误中心链接
func replaceUnicodeAndFilterResult(outputDef *OutputInfo, originStr, service string) (string, string) {
	originValue, err := unicodeToChinese(originStr)
	if err != nil {
		originValue = originStr
	}

	if service == NullString && outputDef.FilterExpression == NullString {
		return originValue, NullString
	}
	var dateMap interface{}
	err = ConvertStrToMap(originStr, &dateMap)
	if err != nil {
		CLIDebug("Failed to convert string to map. Cause: " + err.Error())
		if service != NullString {
			return originValue, GetMessageWithTwoParam(MSG_ERROR_CENTER_LINK_WITH_NO_CODE_TIPS, errorCenterBaseUrl, service)
		}
		return originValue, NullString
	}
	return GetFilteredJsonResult(dateMap, originValue, outputDef), contestErrorCenterLink(dateMap, service)
}

// 根据jsonFilter的值对json结果进行过滤
func GetFilteredJsonResult(dateMap interface{}, originValue string, outputInfo *OutputInfo) string {
	if outputInfo.OutputFormat != RawFormat || outputInfo.FilterExpression == NullString {
		return originValue
	}
	result, err := getSpecifiedValueForJson(outputInfo.FilterExpression, dateMap, outputInfo.JsonFilterKey)
	if err != nil {
		CLIDebug("Failed to filter JSON result. Cause: " + err.Error())
		Warnln(GetMessageWithOneParam(MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, err.Error()))
		return originValue
	}
	marshal, err := ConvertMapToJsonStr(result)
	if err != nil {
		CLIDebug("Failed to convert JMESPath query result to string. Cause: " + err.Error())
		Warnln(GetMessageWithOneParam(MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, err.Error()))
		return originValue
	}
	return marshal
}

// 根据返回体拼装错误中心访问链接
func contestErrorCenterLink(body interface{}, service string) string {
	if service == NullString {
		return NullString
	}
	bodyMap, ok := body.(map[string]interface{})
	if !ok {
		return GetMessageWithTwoParam(MSG_ERROR_CENTER_LINK_WITH_NO_CODE_TIPS, errorCenterBaseUrl, service)
	}

	for _, v := range ErrorCodeSlice {
		split := strings.Split(v, Separator)
		errorCodeValue, containsOne := bodyMap[split[0]]
		if !containsOne {
			continue
		}
		if len(split) == 1 {
			// 长度为1时，不取float类型的数据；如果是字符串类型，即服务名.错误码的格式：
			errorCodeString, isString := errorCodeValue.(string)
			if isString {
				return GetMessageWithThreeParam(MSG_ERROR_CENTER_LINK_WITH_CODE_TIPS, errorCenterBaseUrl, errorCodeString, service)
			}
			// 如果是字符串数组类型，如[xxxx]，取数组第一个（一般也只有一个）
			errorCodeSet, isSet := errorCodeValue.([]interface{})
			if !isSet {
				continue
			}
			if errorCodeSetString, isSetString := errorCodeSet[0].(string); isSetString {
				return GetMessageWithThreeParam(MSG_ERROR_CENTER_LINK_WITH_CODE_TIPS, errorCenterBaseUrl, errorCodeSetString, service)
			}
			// 都不是的情况下，返回链接为服务的错误中心主页
			return GetMessageWithTwoParam(MSG_ERROR_CENTER_LINK_WITH_NO_CODE_TIPS, errorCenterBaseUrl, service)
		}
		// 长度为2时，从第一次结果中取第二层的参数
		errorCodeValueMap, isMap := errorCodeValue.(map[string]interface{})
		if !isMap {
			return GetMessageWithTwoParam(MSG_ERROR_CENTER_LINK_WITH_NO_CODE_TIPS, errorCenterBaseUrl, service)
		}
		errorCodeValue, containsTwo := errorCodeValueMap[split[1]]
		if !containsTwo {
			continue
		}
		errorCodeString, isString := errorCodeValue.(string)
		if !isString {
			// 不是字符串（即标准错误码：服务名.错误编号）的情况下，再取一次float类型（即只有错误编号），float不取三位数
			errorCodeFloat, isFloat := errorCodeValue.(float64)
			if isFloat && errorCodeFloat > 999 {
				return GetMessageWithThreeParam(MSG_ERROR_CENTER_LINK_WITH_CODE_TIPS, errorCenterBaseUrl, strconv.FormatFloat(errorCodeFloat, 'f', -1, 64), service)
			}
			continue
		}

		return GetMessageWithThreeParam(MSG_ERROR_CENTER_LINK_WITH_CODE_TIPS, errorCenterBaseUrl, errorCodeString, service)
	}
	// 咩都冇，则返回链接为服务的错误中心主页
	return GetMessageWithTwoParam(MSG_ERROR_CENTER_LINK_WITH_NO_CODE_TIPS, errorCenterBaseUrl, service)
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
	// obs normal endpoint
	if strings.HasSuffix(hostStr, "myhuaweicloud.com") || strings.HasSuffix(hostStr, "huawei.com") || strings.HasSuffix(hostStr, "myhwclouds.com") {
		return false
	}
	return strings.HasSuffix(hostStr, ".com") || strings.HasSuffix(hostStr, ".cn")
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

// 用于自定义参数输入判断paths.{*}.{*}.operationId
// originParamKey 输入参数
// targetParamArr 包含{*}的自定义参数项
// 判断对于参数originParamKey是否满足targetParamArr描述的自定义参数要求
func IsParameterMatchName(originParamKey, targetParam string) bool {
	inputParamArr := strings.Split(originParamKey, Separator)
	targetParamArr := strings.Split(targetParam, Separator)
	if len(inputParamArr) != len(targetParamArr) {
		return false
	}
	for index, value := range targetParamArr {
		if value != inputParamArr[index] {
			if value == ParamObject || (value == ParamArray && IsDigits(inputParamArr[index])) {
				continue
			}
			return false
		}
	}
	return true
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
func AnonymizePartial(plainByte []byte) string {
	if len(plainByte) > 6 {
		return string(plainByte[0:3]) + AnonymousString + string(plainByte[len(plainByte)-3:])
	} else if len(plainByte) > 2 {
		return string(plainByte[0:1]) + strings.Repeat(Asterisk, len(plainByte)-2) + string(plainByte[len(plainByte)-1:])
	} else {
		return strings.Repeat(Asterisk, len(plainByte))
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
	return Environment == cnEnv
}

// 返回是否为华为云预发环境
func IsGammaEnvironment() bool {
	return Environment == gammaEnv
}

// 返回是否为伙伴云G42环境
func IsG42Environment() bool {
	return Environment == g42Env
}

// 返回是否为移动云环境
func IsECloudEnvironment() bool {
	return Environment == eCloudEnv
}

// 判断是否为内网（beta）环境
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
	} else {
		CliName = "KooCLI"
		CliShortName = "hcloud"
	}
}
