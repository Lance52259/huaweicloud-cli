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
    "runtime"
    "strings"
    "unicode"
)

func GetHomePath() string {
    usr, err := user.Current()
    if err != nil {
        Errorln(err)
    }

    return usr.HomeDir
}

func IsWindows() bool {
    return runtime.GOOS == "windows"
}

func IsMacOS() bool {
    return runtime.GOOS == "darwin"
}

func ReadJsonFile(file string) (map[string]interface{}, error) {
    jsonBytes, err := ioutil.ReadFile(file)
    if err != nil {
        return nil, fmt.Errorf(GetMessageWithOneParam(MSG_FILE_CANNOT_FIND_ERROR, Language, jsonInput))
    }

    var jsonMap map[string]interface{}
    err = json.Unmarshal(jsonBytes, &jsonMap)
    if err != nil {
        return nil, fmt.Errorf(GetMessage(MSG_JSONINPUT_FILE_PARSE_ERROR, Language))
    }

    return jsonMap, nil
}

// 校验被上传文件的大小，不超过20M
func CheckUpdateFileSize(paramValue, paramName string) error {
    info, err := os.Stat(paramValue)
    if err != nil {
        if os.IsExist(err) {
            if info.Size() > maxUpdateFileSize {
                return fmt.Errorf(GetMessageWithOneParam(MSG_CURRENT_UPDATE_FILE_OVERSIZED_ERROR, Language, paramName))
            }
            return nil
        }
        return fmt.Errorf(GetMessageWithOneParam(MSG_FILE_CANNOT_FIND_ERROR, Language, paramName))
    }
    if info.Size() > maxUpdateFileSize {
        return fmt.Errorf(GetMessageWithOneParam(MSG_CURRENT_UPDATE_FILE_OVERSIZED_ERROR, Language, paramName))
    }
    return nil
}

func ConvertStrToMap(str string, v interface{}) error {
    var strData = []byte(str)
    err := json.Unmarshal(strData, v)
    if err != nil {
        return fmt.Errorf(GetMessageWithOneParam(MSG_CONVERT_STR_TO_MAP_ERROR, Language, str))
    }

    return nil
}

func ConvertMapToJsonStr(srcMap interface{}) (string, error) {
    if srcMap == nil {
        return nullString, nil
    }

    jsonStr, err := json.Marshal(srcMap)
    if err != nil {
        return nullString, fmt.Errorf(GetMessageWithOneParam(MSG_JSON_MARSHAL_ERROR, Language, err.Error()))
    }

    return string(jsonStr), nil
}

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
    return nullString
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

    return obj == nil || obj == nullString
}

func CopyValidObjItem(value interface{}) interface{} {
    if valueMap, ok := value.(map[string]interface{}); ok {
        newMap := make(map[string]interface{})
        for k, v := range valueMap {
            // 去除key值为空的 value中存在填充的默认值情况
            if k == nullString {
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

func IsDigits(input string) bool {
    for index := 0; index < len(input); index++ {
        if !isDigit(input[index]) {
            return false
        }
    }

    return true
}

func PrintPrettyJson(input string) {

    // no content
    if len(input) == 0 {
        return
    }
    replaceUnicode := replaceUnicode(input)
    var prettyJson bytes.Buffer
    err := json.Indent(&prettyJson, []byte(replaceUnicode), nullString, twoSpace)
    if err != nil {
        Errorln(GetMessageWithOneParam(MSG_JSON_PARSE_FAIL_PRINT_ERROR, Language, err.Error()))
        return
    }

    fmt.Println(prettyJson.String())
}

// 把参数中的中文unicode编码转为中文显示
func replaceUnicode(input string) string {
    var bodyMap interface{}
    err := ConvertStrToMap(input, &bodyMap)
    if err != nil {
        CLIDebug(fmt.Sprintf("executor.ConvertStrToMap error:%v", err))
        return input
    }
    bodyStr, err := ConvertMapToJsonStr(bodyMap)
    if err != nil {
        CLIDebug(fmt.Sprintf("executor.ConvertMapToJsonStr error:%v", err))
        return input
    }
    return bodyStr
}

// obs response is xml, need to convert to json
func ConvertXMLtoJson(xmlStr string) (string, error) {

    xml := strings.NewReader(xmlStr)
    jsonStr, err := x2j.Convert(xml)
    if err != nil {
        return nullString, err
    }

    return jsonStr.String(), nil
}

// Recursive render (limit 5 times to avoid dead loop)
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

func IsHelp(commandStr []string) bool {
    for index := 0; index < len(commandStr); index++ {
        if strings.HasPrefix(commandStr[index], "--help") {
            return true
        }
    }

    return false
}

func GetChineseWordCount(str string) int {
    var count int
    for _, v := range str {
        if unicode.Is(unicode.Han, v) {
            count++
        }
    }

    return count
}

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

func ReadFileWithLock(filename string) ([]byte, error) {

    fd, err := os.Open(filename)
    if err != nil {
        return nil, err
    }
    defer fd.Close()

    err = GetFileLock(fd)
    if err != nil {
        return nil, fmt.Errorf(GetMessageWithOneParam(MSG_CACHE_READ_FAILED_ERROR, Language, err.Error()))
    }
    defer func() {
        if err := ReleaseFileLock(fd); err != nil {
            CLIDebug(GetMessageWithOneParam(MSG_RELEASE_FILE_LOCK_FAILED_ERROR, Language, err.Error()))
        }
    }()

    fileByte, err := ioutil.ReadAll(fd)
    if err != nil {

        return nil, fmt.Errorf(GetMessage(MSG_READ_FILE_FAILED, Language))
    }

    return fileByte, nil
}

func WriteFileWithLock(filename string, data []byte) error {

    fd, err := os.OpenFile(filename, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0666)
    if err != nil {
        return err
    }
    defer fd.Close()

    err = GetFileLock(fd)
    if err != nil {
        return fmt.Errorf(GetMessageWithOneParam(MSG_CACHE_WRITE_FAILED_ERROR, Language, err.Error()))
    }
    defer func() {
        if err := ReleaseFileLock(fd); err != nil {
            CLIDebug(GetMessageWithOneParam(MSG_RELEASE_FILE_LOCK_FAILED_ERROR, Language, err.Error()))
        }
    }()

    n, err := fd.Write(data)
    if err == nil && n < len(data) {
        err = fmt.Errorf(GetMessage(MSG_WRITE_CONTENT_TO_FILE_ERROR, Language))
    }

    return err
}

func IsContainParam(key string, param []string) bool {
    for index := 0; index < len(param); index++ {
        if strings.EqualFold(param[index], key) {
            return true
        }
    }

    return false
}

func IsContainAndIndex(key string, param []string) (bool, int) {
    for index := 0; index < len(param); index++ {
        if strings.EqualFold(param[index], key) {
            return true, index
        }
    }

    return false, -1
}

// 用于自定义参数输入判断paths.{*}.{*}.operationId
// param 输入参数
// alias 包含{*}的自定义参数项
// 判断对于参数param是否满足alias描述的自定义参数要求
func IsParameterMatchAlias(param, alias string) bool {
    paramArr := strings.Split(param, Separator)
    aliasArr := strings.Split(alias, Separator)
    if len(paramArr) != len(aliasArr) {
        return false
    }
    for index, value := range aliasArr {
        if (value != ParamObject && value != ParamArray) && value != paramArr[index] {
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

// 对私密信息进行脱敏处理
func Desensitized(s string) string {
    if len(s) > 4 {
        return s[0:len(s)/2-2] + "****" + s[len(s)/2+2:]
    } else {
        return strings.Repeat("*", len(s))
    }
}

// 删除文件/文件夹
func RemovePath(paths ...string) {
    for _, path := range paths {
        if _, err := os.Stat(path); !os.IsNotExist(err) {
            err := os.RemoveAll(path)
            if err != nil {
                CLIDebug("util.removePath delete file failed")
            }
        }
    }
}

// 重命名文件/文件夹
func RenamePath(oldPath, newPath string) {
    if _, err := os.Stat(oldPath); err == nil {
        err := os.Rename(oldPath, newPath)
        if err != nil {
            CLIDebug("util.renamePath rename file failed")
        }
    }
}
