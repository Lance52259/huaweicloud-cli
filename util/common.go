// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package util

import (
    "bytes"
    "encoding/json"
    "fmt"
    "github.com/aymerick/raymond"
    x2j "github.com/basgys/goxml2json"
    "io"
    "io/ioutil"
    "os"
    "os/user"
    "path/filepath"
    "runtime"
    "strconv"
    "strings"
    "unicode"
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
        return NullString, fmt.Errorf(GetMessageWithOneParam(MSG_FILE_CANNOT_FIND_ERROR, paramName))
    }
    info, err := os.Stat(realPath)
    if err != nil {
        if os.IsPermission(err) {
            return NullString, fmt.Errorf(GetMessageWithOneParam(MSG_FILE_READ_HAS_NO_DIR_PERMISSION_ERROR, paramName))
        }
        return NullString, fmt.Errorf(GetMessageWithOneParam(MSG_FILE_CANNOT_FIND_ERROR, paramName))
    }
    if info.Size() > maxFileSize {
        if maxFileSize == MaxMetadataFileSize {
            return NullString, fmt.Errorf(GetMessageWithOneParam(MSG_READ_METADATA_FILE_OVERSIZE_ERROR, paramName))
        }
        return NullString, fmt.Errorf(GetMessageWithOneParam(MSG_CURRENT_UPDATE_FILE_OVERSIZED_ERROR, paramName))
    }
    return realPath, nil
}

// 将字符串转为interface{}类型
func ConvertStrToMap(str string, v interface{}) error {
    var strData = []byte(str)
    err := json.Unmarshal(strData, v)
    if err != nil {
        return err
    }

    return nil
}

// 将interface{}转为字符串类型
func ConvertMapToJsonStr(srcMap interface{}) (string, error) {
    if srcMap == nil {
        return NullString, nil
    }

    jsonStr, err := json.Marshal(srcMap)
    if err != nil {
        return NullString, err
    }

    return string(jsonStr), nil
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
        for _, v := range objMap {
            if !isEmpty(v) {
                return false
            }
        }

        return true
    } else if objSlice, ok := obj.([]interface{}); ok {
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
            var tmpvar = CopyValidObjItem(v)
            if !isEmpty(tmpvar) {
                newMap[k] = tmpvar
            }
        }

        return newMap
    } else if valueSlice, ok := value.([]interface{}); ok {
        newSlice := make([]interface{}, len(valueSlice))
        for k, v := range valueSlice {
            var tmpvar = CopyValidObjItem(v)
            if !isEmpty(tmpvar) {
                newSlice[k] = tmpvar
            }
        }

        return newSlice
    }

    // 普通类型
    return value
}

func isDigit(char byte) bool {
    if (char <= '9') && (char >= '0') {
        return true
    }

    return false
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
func PrintJson(input string, write io.Writer) {
    if len(input) == 0 {
        return
    }
    replaceUnicode, _ := replaceUnicode(input, NullString)
    var prettyJson bytes.Buffer
    err := json.Indent(&prettyJson, []byte(replaceUnicode), NullString, SpaceStr)
    if err != nil {
        CliError.Errorln(GetMessageWithOneParam(MSG_JSON_PARSE_FAIL_PRINT_ERROR, err.Error()))
        return
    }

    fmt.Fprintf(write, "%s\n", prettyJson.String())
}

func PrintPrettyJson(input string) {
    if len(input) == 0 {
        return
    }
    replaceUnicode, _ := replaceUnicode(input, NullString)
    var prettyJson bytes.Buffer
    err := json.Indent(&prettyJson, []byte(replaceUnicode), NullString, SpaceStr)
    if err != nil {
        CliError.Errorln(GetMessageWithOneParam(MSG_JSON_PARSE_FAIL_PRINT_ERROR, err.Error()))
        return
    }

    fmt.Println(prettyJson.String())
}

// 预处理response信息
func GetPrettyJson(input, service string) (string, string) {
    replaceUnicode, errorCenterLink := replaceUnicode(input, service)
    var prettyJson bytes.Buffer
    err := json.Indent(&prettyJson, []byte(replaceUnicode), NullString, SpaceStr)
    if err != nil {
        return replaceUnicode, errorCenterLink
    }
    return prettyJson.String(), errorCenterLink
}

// 把参数中的中文unicode编码转为中文显示
func replaceUnicode(input, service string) (string, string) {
    var bodyMap interface{}
    err := ConvertStrToMap(input, &bodyMap)
    if err != nil {
        CLIDebug(fmt.Sprintf("Convert string to map err while executor. err: %v.", err))
        if service != NullString {
            return input, GetMessageWithOneParam(MSG_ERROR_CENTER_LINK_WITH_NO_CODE_TIPS, service)
        }
        return input, NullString
    }
    errorCenterLink := contestErrorCenterLink(bodyMap, service)
    bodyStr, err := ConvertMapToJsonStr(bodyMap)
    if err != nil {
        CLIDebug(fmt.Sprintf("Convert map to json err while executor. err: %v.", err))
        return input, errorCenterLink
    }
    return bodyStr, errorCenterLink
}

// 根据返回体拼装错误中心访问链接
func contestErrorCenterLink(body interface{}, service string) string {
    if service == NullString {
        return NullString
    }
    bodyMap, ok := body.(map[string]interface{})
    if !ok {
        return GetMessageWithOneParam(MSG_ERROR_CENTER_LINK_WITH_NO_CODE_TIPS, service)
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
                return GetMessageWithTwoParam(MSG_ERROR_CENTER_LINK_WITH_CODE_TIPS, errorCodeString, service)
            }
            // 如果是字符串数组类型，如[xxxx]，取数组第一个（一般也只有一个）
            errorCodeSet, isSet := errorCodeValue.([]interface{})
            if !isSet {
                continue
            }
            errorCodeSetString, isSetString := errorCodeSet[0].(string)
            if isSetString {
                return GetMessageWithTwoParam(MSG_ERROR_CENTER_LINK_WITH_CODE_TIPS, errorCodeSetString, service)
            }
            // 都不是的情况下，返回链接为服务的错误中心主页
            return GetMessageWithOneParam(MSG_ERROR_CENTER_LINK_WITH_NO_CODE_TIPS, service)
        }
        // 长度为2时，从第一次结果中取第二层的参数
        errorCodeValueMap, isMap := errorCodeValue.(map[string]interface{})
        if !isMap {
            return GetMessageWithOneParam(MSG_ERROR_CENTER_LINK_WITH_NO_CODE_TIPS, service)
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
                return GetMessageWithTwoParam(MSG_ERROR_CENTER_LINK_WITH_CODE_TIPS, strconv.FormatFloat(errorCodeFloat, 'f', -1, 64), service)
            }
            continue
        }

        return GetMessageWithTwoParam(MSG_ERROR_CENTER_LINK_WITH_CODE_TIPS, errorCodeString, service)
    }
    // 咩都冇，则返回链接为服务的错误中心主页
    return GetMessageWithOneParam(MSG_ERROR_CENTER_LINK_WITH_NO_CODE_TIPS, service)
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

// 递归渲染（限制5次以避免死循环）
func Render(source string, context interface{}) string {
    var err error
    for i := 0; i < 5 && strings.Contains(source, "{{"); i++ {
        source, err = raymond.Render(source, context)
        if err != nil {
            Errorln("Render request failed: ", err)
        }
    }
    return source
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
            return nil, fmt.Errorf(GetMessageWithOneParam(MSG_READ_FILE_DIR_PERMISSION_ERROR, filepath.Base(filename)))
        }
        return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_READ_FILE_ERROR, filepath.Base(filename), err.Error()))
    }
    if info.Size() > MaxMetadataFileSize {
        return nil, fmt.Errorf(GetMessageWithOneParam(MSG_READ_METADATA_FILE_OVERSIZE_ERROR, filepath.Base(filename)))
    }
    fd, err := os.Open(filename)
    if err != nil {
        if os.IsPermission(err) {
            return nil, fmt.Errorf(GetMessageWithOneParam(MSG_OPEN_METADATA_FILE_BY_PERMISSION_ERROR, filepath.Base(filename)))
        }
        if os.IsNotExist(err) {
            return nil, fmt.Errorf(GetMessageWithOneParam(MSG_OPEN_METADATA_DIR_NOT_EXIST_ERROR, filepath.Base(filename)))
        }
        return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_OPEN_METADATA_FILE_ERROR, filepath.Base(filename), err.Error()))
    }
    defer fd.Close()

    if err := GetFileLock(fd); err != nil {
        return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_CACHE_LOAD_FAILED_ERROR, filepath.Base(filename), err.Error()))
    }

    defer func() {
        if err := ReleaseFileLock(fd); err != nil {
            CLIDebug(GetMessageWithTwoParam(MSG_RELEASE_FILE_LOCK_FAILED_ERROR, filepath.Base(filename), err.Error()))
        }
    }()

    fileByte, err := ioutil.ReadAll(fd)
    if err != nil {
        return nil, fmt.Errorf(GetMessageWithTwoParam(MSG_READ_FILE_ERROR, filepath.Base(filename), err.Error()))
    }

    return fileByte, nil
}

// 加锁写入文件
func WriteFileWithLock(filename string, data []byte) error {
    fd, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
    if err != nil {
        if os.IsPermission(err) {
            return fmt.Errorf(GetMessageWithOneParam(MSG_CACHE_WRITE_TO_LOCAL_PERMISSION_ERROR, filepath.Base(filename)))
        }
        if os.IsNotExist(err) {
            return fmt.Errorf(GetMessageWithOneParam(MSG_CACHE_WRITE_TO_LOCAL_DIR_NOT_EXIST_ERROR, filepath.Base(filename)))
        }
        return fmt.Errorf(GetMessageWithTwoParam(MSG_CACHE_WRITE_TO_LOCAL_ERROR, filepath.Base(filename), err.Error()))
    }
    defer fd.Close()

    err = GetFileLock(fd)
    if err != nil {
        return fmt.Errorf(GetMessageWithTwoParam(MSG_CACHE_WRITE_TO_LOCAL_ERROR, filepath.Base(filename), err.Error()))
    }
    defer func() {
        if err := ReleaseFileLock(fd); err != nil {
            CLIDebug(GetMessageWithTwoParam(MSG_RELEASE_FILE_LOCK_FAILED_ERROR, filepath.Base(filename), err.Error()))
        }
    }()

    n, err := fd.Write(data)
    if err != nil {
        if strings.Contains(err.Error(), NoSpaceToWritStr) {
            return fmt.Errorf(GetMessageWithOneParam(MSG_CACHE_WRITE_TO_LOCAL_NO_SPACE_ERROR, filepath.Base(filename)))
        }
        return fmt.Errorf(GetMessageWithTwoParam(MSG_CACHE_WRITE_TO_LOCAL_ERROR, filepath.Base(filename), err.Error()))
    }

    if n < len(data) {
        return fmt.Errorf(GetMessage(MSG_WRITE_CONTENT_TO_FILE_ERROR))
    }

    return nil
}

// 判断数组/切片中是否包含某一元素
func IsContainParam(key string, param []string) bool {
    for index := 0; index < len(param); index++ {
        if strings.EqualFold(param[index], key) {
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
        if (value != ParamObject && value != ParamArray) && value != inputParamArr[index] {
            return false
        }
    }
    return true
}

// 拷贝文件
func CopyFile(dstName, srcName string) (written int64, err error) {
    src, err := os.Open(srcName)
    if err != nil {
        return
    }
    defer src.Close()
    dst, err := os.OpenFile(dstName, os.O_WRONLY|os.O_CREATE, 0600)
    if err != nil {
        return
    }
    defer dst.Close()
    return io.Copy(dst, src)
}

// 删除文件/文件夹
func RemovePath(paths ...string) {
    for _, path := range paths {
        if _, err := os.Stat(path); !os.IsNotExist(err) {
            err := os.RemoveAll(path)
            if err != nil {
                CLIDebug(fmt.Sprintf("Failed to delete file : %s.", filepath.Base(path)))
            }
        }
    }
}

// 重命名文件/文件夹
func RenamePath(oldPath, newPath string) {
    if _, err := os.Stat(oldPath); err == nil {
        if err := os.Rename(oldPath, newPath); err != nil {
            CLIDebug(fmt.Sprintf("Failed to rename file %s.", filepath.Base(oldPath)))
        }
    }
}

// 对私密信息进行脱敏处理
func Anonymize(str string) string {
    if len(str) > 6 {
        return str[0:3] + AnonymousString + str[len(str)-3:]
    } else if len(str) > 2 {
        return str[0:1] + strings.Repeat("*", len(str)-2) + str[len(str)-1:]
    }
    return str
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
