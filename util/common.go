// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
    "bytes"
    "encoding/json"
    "fmt"
    x2j "github.com/basgys/goxml2json"
    "io"
    "io/ioutil"
    "net/http"
    "os"
    "os/user"
    "path/filepath"
    "runtime"
    "strconv"
    "strings"
    "unicode"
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

// 校验被上传文件的大小,不超过20M; jsonInput文件不超过600KB
func CheckUploadFileSize(paramValue, paramName string, maxFileSize int64) (string, error) {
    realPath, err := filepath.Abs(paramValue)
    if err != nil {
        return NullString, fmt.Errorf(GetMessageWithOneParam(MSG_PARAM_FILE_CANNOT_FIND_ERROR, paramName))
    }
    info, err := os.Stat(realPath)
    if err != nil {
        if os.IsPermission(err) {
            return NullString, fmt.Errorf(GetMessageWithOneParam(MSG_READ_PARAM_FILE_DIR_PERMISSION_ERROR, paramName))
        }
        return NullString, fmt.Errorf(GetMessageWithOneParam(MSG_PARAM_FILE_CANNOT_FIND_ERROR, paramName))
    }
    if info.Size() > maxFileSize {
        if maxFileSize == MaxMetadataFileSize {
            return NullString, fmt.Errorf(GetMessageWithOneParam(MSG_READ_METADATA_FILE_OVERSIZE_ERROR, paramName))
        }
        return NullString, fmt.Errorf(GetMessageWithTwoParam(MSG_CURRENT_UPLOAD_FILE_OVERSIZED_ERROR, CliName, paramName))
    }
    return realPath, nil
}

// 将字符串转为interface{}类型
func ConvertStrToMap(str string, v interface{}) error {
    var strData = []byte(str)
    return json.Unmarshal(strData, v)
}

// 将interface{}转为字符串类型
func ConvertMapToJsonStr(srcMap interface{}) (string, error) {
    if srcMap == nil {
        return "{}", nil
    }
    jsonStr, err := ToEscapeByte(srcMap)
    if err != nil {
        return NullString, err
    }

    return string(jsonStr), nil
}

// 将interface{}转为[]byte,并对其中的转义符进行替换
func ToEscapeByte(srcMap interface{}) ([]byte, error) {
    jsonBytes, err := json.Marshal(srcMap)
    if err != nil {
        return []byte(NullString), err
    }
    return bytes.ReplaceAll(jsonBytes, []byte("\\\\"), []byte("\\")), nil
}

// 将interface{}转为[]byte,对其中的转义符进行替换,并按指定格式输出
func ToEscapeByteWithIndent(srcMap interface{}, prefix, indent string) ([]byte, error) {
    jsonBytes, err := ToEscapeByte(srcMap)
    if err != nil {
        return nil, err
    }
    var buf bytes.Buffer
    err = json.Indent(&buf, jsonBytes, prefix, indent)
    if err != nil {
        return nil, err
    }
    return buf.Bytes(), nil
}

// 将interface{}转为[]byte.因结果用于保存到本地,与Unmarshal()方法成对使用,自动修复转义问题,故此时无需对原内容转义
func ToDefaultStyleByte(srcDate interface{}) ([]byte, error) {
    return json.MarshalIndent(srcDate, NullString, Tabs)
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
        Errorln(AddCliErrorTag(GetMessageWithTwoParam(MSG_JSON_OR_XML_PARSE_FAIL_PRINT_ERROR, "json", err.Error())))
        CliLogError(GetMessageWithTwoParam(MSG_JSON_OR_XML_PARSE_FAIL_PRINT_ERROR, "json", err.Error()))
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
    return strconv.Unquote(strings.Replace(strconv.Quote(raw), `\\u`, `\u`, -1))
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

// 将xml形式的数据转为json形式（obs服务的接口返回为xml形式）
func ConvertXMLtoJson(xmlStr string) (string, error) {
    xml := strings.NewReader(xmlStr)
    jsonStr, err := x2j.Convert(xml)
    if err != nil {
        return NullString, err
    }
    return jsonStr.String(), nil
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

// 计算字符串中的中文个数
func GetChineseWordCount(str string) int {
    var count int
    for _, v := range str {
        if unicode.Is(unicode.Han, v) {
            count++
        }
    }
    return count
}

// 判断是否为自定义host
func IsSelfDefHost(hostStr string) bool {
    // obs normal endpoint
    if strings.HasSuffix(hostStr, "myhuaweicloud.com") || strings.HasSuffix(hostStr, "huawei.com") || strings.HasSuffix(hostStr, "myhwclouds.com") {
        return false
    }
    if strings.HasSuffix(hostStr, ".com") || strings.HasSuffix(hostStr, ".cn") {
        return true
    }
    return false
}

// 加锁读取文件
func ReadFileWithLock(filename string) ([]byte, error) {
    info, err := os.Stat(filename)
    if err != nil {
        if os.IsPermission(err) {
            return nil, fmt.Errorf(GetMessageWithOneParam(MSG_READ_METADATA_FILE_DIR_PERMISSION_ERROR, filename))
        }
        if os.IsNotExist(err) {
            return nil, fmt.Errorf(GetMessageWithOneParam(MSG_READ_METADATA_FILE_NOT_EXIST_ERROR, filename))
        }
        return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_READ_METADATA_FILE_ERROR, filename, err.Error()))
    }
    if info.Size() > MaxMetadataFileSize {
        return nil, fmt.Errorf(GetMessageWithOneParam(MSG_READ_METADATA_FILE_OVERSIZE_ERROR, filename))
    }
    fd, err := os.Open(filename)
    if err != nil {
        if os.IsPermission(err) {
            return nil, fmt.Errorf(GetMessageWithOneParam(MSG_OPEN_METADATA_FILE_BY_PERMISSION_ERROR, filename))
        }
        return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_OPEN_METADATA_FILE_ERROR, filename, err.Error()))
    }
    defer fd.Close()

    if err := GetFileLock(fd); err != nil {
        return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_READ_METADATA_FILE_ERROR, filename, err.Error()))
    }

    defer func() {
        if err := ReleaseFileLock(fd); err != nil {
            CLIDebug(GetMessageWithTwoParam(MSG_RELEASE_FILE_LOCK_FAILED_ERROR, filename, err.Error()))
        }
    }()

    fileByte, err := ioutil.ReadAll(fd)
    if err != nil {
        return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_READ_METADATA_FILE_ERROR, filename, err.Error()))
    }

    return fileByte, nil
}

// 加锁写入文件
func WriteFileWithLock(filename string, data []byte) error {
    fd, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
    if err != nil {
        if os.IsPermission(err) {
            return fmt.Errorf(GetMessageWithOneParam(MSG_CACHE_WRITE_TO_LOCAL_PERMISSION_ERROR, filename))
        }
        if os.IsNotExist(err) {
            return fmt.Errorf(GetMessageWithOneParam(MSG_CACHE_WRITE_TO_LOCAL_DIR_NOT_EXIST_ERROR, filename))
        }
        return fmt.Errorf(GetMessageWithTwoParam(MSG_CACHE_WRITE_TO_LOCAL_ERROR, filename, err.Error()))
    }
    defer fd.Close()

    err = GetFileLock(fd)
    if err != nil {
        return fmt.Errorf(GetMessageWithTwoParam(MSG_CACHE_WRITE_TO_LOCAL_ERROR, filename, err.Error()))
    }
    defer func() {
        if err := ReleaseFileLock(fd); err != nil {
            CLIDebug(GetMessageWithTwoParam(MSG_RELEASE_FILE_LOCK_FAILED_ERROR, filename, err.Error()))
        }
    }()

    n, err := fd.Write(data)
    if err != nil {
        if strings.Contains(err.Error(), NoSpaceToWritStr) {
            return fmt.Errorf(GetMessageWithOneParam(MSG_CACHE_WRITE_TO_LOCAL_NO_SPACE_ERROR, filename))
        }
        return fmt.Errorf(GetMessageWithTwoParam(MSG_CACHE_WRITE_TO_LOCAL_ERROR, filename, err.Error()))
    }

    if n < len(data) {
        return fmt.Errorf(GetMessageWithOneParam(MSG_WRITE_CONTENT_TO_FILE_ERROR, filename))
    }

    return nil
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

// 删除文件/文件夹
func RemovePath(paths ...string) {
    for _, path := range paths {
        if _, err := os.Stat(path); !os.IsNotExist(err) {
            err := os.RemoveAll(path)
            if err != nil {
                CLIDebug("Failed to delete file. File path: " + path)
            }
        }
    }
}

// 重命名文件/文件夹
func RenamePath(oldPath, newPath string) {
    if _, err := os.Stat(oldPath); err == nil {
        if err := os.Rename(oldPath, newPath); err != nil {
            CLIDebug("Failed to rename file. Current name: " + oldPath)
        }
    }
}

// 对私密信息进行脱敏处理
func Anonymize(plainByte []byte) string {
    if len(plainByte) > 6 {
        return string(plainByte[0:3]) + AnonymousString + string(plainByte[len(plainByte)-3:])
    } else if len(plainByte) > 2 {
        return string(plainByte[0:1]) + strings.Repeat(Asterisk, len(plainByte)-2) + string(plainByte[len(plainByte)-1:])
    } else {
        return strings.Repeat(Asterisk, len(plainByte))
    }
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

func InterfaceToString(name string, value interface{}) (string, error) {
    if result, ok := value.(string); ok {
        return result, nil
    } else if v, ok := value.(float64); ok {
        return strconv.FormatFloat(v, 'f', -1, 64), nil
    } else if v, ok := value.(bool); ok {
        return strconv.FormatBool(v), nil
    } else if v, ok := value.(int); ok {
        return strconv.Itoa(v), nil
    }
    return NullString, fmt.Errorf(GetMessageWithOneParam(MSG_PARAM_UNKNOW_TYPE_ERROR, name))
}

// 检查是否为cloud shell环境
func CheckCloudShell() bool {
    cloudShell := os.Getenv(specialEnvFlag)
    return cloudShell == cloudShellValue
}

// 检查是否为hcloud tookit环境
func CheckHcloudTookit() bool {
    cloudShell := os.Getenv(specialEnvFlag)
    fmt.Println(specialEnvFlag)
    fmt.Println(cloudShell)
    fmt.Println(hcloudToolkitValue)
    return cloudShell == hcloudToolkitValue
}

func IsSuccess(statusCode int) bool {
    return statusCode >= 200 && statusCode < 400
}

func CheckResponseBody(response *http.Response) error {
    if response == nil {
        return fmt.Errorf("response is null")
    }
    if !IsSuccess(response.StatusCode) {
        if bodyByte, err := ioutil.ReadAll(response.Body); err == nil {
            CLIDebug("API response body: " + strings.TrimSpace(strings.ReplaceAll(string(bodyByte), NewlineSeparator, OneSpaceStr)))
        }
        return fmt.Errorf("API response status code is %v", response.Status)
    }
    if response.Body == nil {
        return fmt.Errorf("response body is empty")
    }
    return nil
}

func SetRequestHeaderLang() {
    RequestHeaderLang = RequestHeaderCn
    if Language == LangEn {
        RequestHeaderLang = RequestHeaderEn
    }
}

func ClearStringMemory(sensitiveData ...string) {
    for _, data := range sensitiveData {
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
