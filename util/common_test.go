// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
    "bytes"
    "errors"
    "fmt"
    "github.com/stretchr/testify/assert"
    "io/ioutil"
    "net/http"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestIsMacOS(t *testing.T) {
    assert.False(t, IsMacOS())
}

func TestGetChineseWordCount(t *testing.T) {
    assert.Equal(t, 2, GetChineseWordCount("test中国"))
    assert.Equal(t, 4, GetChineseWordCount("中国test中国"))
    assert.Equal(t, 2, GetChineseWordCount("中国"))
    assert.Equal(t, 0, GetChineseWordCount("ads"))
    assert.Equal(t, 0, GetChineseWordCount(NullString))
}

var (
    jsonPrefixStr = `"Address": {"City": "New York","Street": "Carlton Rd"},"Citizenship": ["China","USA","Canada"],"Name": "Barron Trump",`
    jsonSuffixStr = `"Parents": [{"first": "Melania","last": "Trump"},{"Fist": "Donald","Last": "Trump"}]`
    jsonStr       = `{` + jsonPrefixStr + `"Age": 12,` + jsonSuffixStr + `}`
    jsonEmptyStr  = `{"Address": {"City": "New York","Test": "","Street": "Carlton Rd"},"Citizenship": ["China","USA","","Canada"],"Name":
"Barron Trump","Age": "","Parents": [{"first": "Melania","": "Trump"},{"first": "","last": ""},{"Fist": "Donald","Last": "Trump"}]}`
    jsonFullStr = `{` + jsonPrefixStr + jsonSuffixStr + `}`
    text        = "hello world"
    path        = "test.txt"
    testPath    = "test"
)

func TestIsDigits(t *testing.T) {
    assert.True(t, IsDigits("123"))
    assert.False(t, IsDigits("s123"))
    assert.False(t, IsDigits("test"))
}

func TestIsDigit(t *testing.T) {
    var test1 byte
    flag := isDigit(test1)
    assert.False(t, flag)
    test1 = 'a'
    flag = isDigit(test1)
    assert.False(t, flag)
    test1 = '1'
    flag = isDigit(test1)
    assert.True(t, flag)

    var test2 string
    flag = IsDigits(test2)
    assert.True(t, flag)
    test2 = "1234"
    flag = IsDigits(test2)
    assert.True(t, flag)

    test2 = "123a4"
    flag = IsDigits(test2)
    assert.False(t, flag)

}

func TestIsSelfDefHost(t *testing.T) {
    assert.False(t, IsSelfDefHost("iam.myhuaweicloud.com"))
    assert.False(t, IsSelfDefHost("iam.myhwclouds.com"))
    assert.False(t, IsSelfDefHost("iam.huawei.com"))
    assert.True(t, IsSelfDefHost("iam.com"))
    assert.True(t, IsSelfDefHost("iam.cn"))
    assert.False(t, IsSelfDefHost("iam.test"))
}

func TestReadFileWithLock(t *testing.T) {
    textByte, err := ReadFileWithLock(path)
    assert.EqualError(t, err, GetMessageWithOneParam(MSG_READ_METADATA_FILE_NOT_EXIST_ERROR, path))
    assert.Nil(t, textByte)

    err = ioutil.WriteFile(path, []byte(text), 0600)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    textByte, err = ReadFileWithLock(path)
    assert.Nil(t, err)
    assert.Equal(t, text, string(textByte))
    RemovePath(path)
}

func TestHandleOsStatError(t *testing.T) {
    newError := handleOsStatError(os.ErrPermission, "filename")
    EqualError(t, newError, GetMessageWithOneParam(MSG_READ_METADATA_FILE_DIR_PERMISSION_ERROR, "filename"))
    newError = handleOsStatError(os.ErrNotExist, "filename")
    EqualError(t, newError, GetMessageWithOneParam(MSG_READ_METADATA_FILE_NOT_EXIST_ERROR, "filename"))
    newError = handleOsStatError(errors.New("error"), "filename")
    EqualError(t, newError, GetMessageWithTwoParam(MSG_READ_METADATA_FILE_ERROR, "filename", "error"))
}

func TestHandleOsOpenError(t *testing.T) {
    newError := handleOsOpenError(os.ErrPermission, "filename")
    EqualError(t, newError, GetMessageWithOneParam(MSG_OPEN_METADATA_FILE_BY_PERMISSION_ERROR, "filename"))
    newError = handleOsOpenError(errors.New("error"), "filename")
    EqualError(t, newError, GetMessageWithTwoParam(MSG_OPEN_METADATA_FILE_ERROR, "filename", "error"))
}

func TestHandleOsOpenForWriteError(t *testing.T) {
    newError := handleOsOpenForWriteError(os.ErrPermission, "filename")
    EqualError(t, newError, GetMessageWithOneParam(MSG_CACHE_WRITE_TO_LOCAL_PERMISSION_ERROR, "filename"))
    newError = handleOsOpenForWriteError(os.ErrNotExist, "filename")
    EqualError(t, newError, GetMessageWithOneParam(MSG_CACHE_WRITE_TO_LOCAL_DIR_NOT_EXIST_ERROR, "filename"))
    newError = handleOsOpenForWriteError(errors.New("error"), "filename")
    EqualError(t, newError, GetMessageWithTwoParam(MSG_CACHE_WRITE_TO_LOCAL_ERROR, "filename", "error"))
}

func TestHandleFdWriteError(t *testing.T) {
    newError := handleFdWriteError(errors.New("no space left on device"), "filename")
    EqualError(t, newError, GetMessageWithOneParam(MSG_CACHE_WRITE_TO_LOCAL_NO_SPACE_ERROR, "filename"))
    newError = handleFdWriteError(errors.New("error"), "filename")
    EqualError(t, newError, GetMessageWithTwoParam(MSG_CACHE_WRITE_TO_LOCAL_ERROR, "filename", "error"))
}

func TestWriteFileWithLock(t *testing.T) {
    if _, err := os.Stat(path); !os.IsNotExist(err) {
        err := os.RemoveAll(path)
        assert.Nil(t, err)
    }
    err := WriteFileWithLock(path, []byte(text))
    assert.Nil(t, err)
    defer RemovePath(path)
    textByte, err := ioutil.ReadFile(path)
    assert.Nil(t, err)
    assert.Equal(t, text, string(textByte))

    text = "hello cli"
    err = WriteFileWithLock(path, []byte(text))
    assert.Nil(t, err)
    textByte, err = ioutil.ReadFile(path)
    assert.Nil(t, err)
    assert.Equal(t, text, string(textByte))

    path = filepath.Join("test", path)
    err = WriteFileWithLock(path, []byte(text))
    assert.EqualError(t, err, GetMessageWithOneParam(MSG_CACHE_WRITE_TO_LOCAL_DIR_NOT_EXIST_ERROR, path))
}

func TestIsElemInSliceIgnoreCase(t *testing.T) {
    param := []string{"region", "project"}
    assert.True(t, IsElemInSliceIgnoreCase("region", param))
    assert.True(t, IsElemInSliceIgnoreCase("Region", param))
    assert.False(t, IsElemInSliceIgnoreCase("create", param))
}

func TestIsParameterMatchName(t *testing.T) {
    param := "paths.key1.key2.operationId"
    paramName := "paths.{*}.{*}.operationId"
    assert.True(t, IsParameterMatchName(param, paramName))

    param = "paths.key1.key2.operationId"
    paramName = "paths.{*}.operationId.{*}"
    assert.False(t, IsParameterMatchName(param, paramName))

    param = "paths.key1.operationId"
    paramName = "paths.{*}.{*}.operationId"
    assert.False(t, IsParameterMatchName(param, paramName))

    param = "paths.key1.name.operationId.1"
    paramName = "paths.{*}.{*}.operationId.[N]"
    assert.True(t, IsParameterMatchName(param, paramName))
}

func TestReplaceUnicode(t *testing.T) {
    input := `{"test": {"description": "laster\u5927\u53d1fd\u6253\u94b1sd","name": "\u5927哈哈\u53d1fd\u6253\u94b1100"}}`
    output := `{"test": {"description": "laster大发fd打钱sd","name": "大哈哈发fd打钱100"}}`
    outputInfo := &OutputInfo{FilterExpression: NullString}
    unicodeStr, _ := replaceUnicodeAndFilterResult(outputInfo, input, NullString)
    assert.Equal(t, output, unicodeStr)
    _, errorCenterStr := replaceUnicodeAndFilterResult(outputInfo, input, "HWCloudCliTest")
    assert.True(t, strings.Contains(errorCenterStr, "apierrorcenter"))

    input = `{"test": {"description":`
    outputInfo = &OutputInfo{FilterExpression: JsonFormat}
    _, errorCenterStr = replaceUnicodeAndFilterResult(outputInfo, input, NullString)
    assert.Equal(t, NullString, errorCenterStr)

    input = `{"list": [{"file_l ink": "https://testUrl?AWSAccessKeyId=TESTACCESSKEYIDNUM01&bbb=5655555&response-cache-control=
no-cache%2Cno-store&Signature=GL7c%2FPOySMxFhnFSiLtCoXtx3iY%3D",}],"status": "FINISH"}`
    output = `{"list": [{"file_l ink": "https://testUrl?AWSAccessKeyId=TESTACCESSKEYIDNUM01&bbb=5655555&response-cache-control=
no-cache%2Cno-store&Signature=GL7c%2FPOySMxFhnFSiLtCoXtx3iY%3D",}],"status": "FINISH"}`
    unicodeStr, _ = replaceUnicodeAndFilterResult(outputInfo, input, NullString)
    assert.Equal(t, output, unicodeStr)
}

func TestPrintPrettyJson(t *testing.T) {
    input := `{"test":{"description":"laster\u5927\u53d1fd\u6253\u94b1sd","item":"12345\u5927\u53d1fd\u6253\u94b1sd","name":"\u5927哈哈\u53d1fd\u6253\u94b1100"}}`
    write.Reset()
    outputInfo := &OutputInfo{FilterExpression: NullString}
    PrintPrettyJson(outputInfo, NullString, write)
    assert.Equal(t, NullString, write.String())

    PrintPrettyJson(outputInfo, input, write)
    expect := `{
  "test": {
    "description": "laster大发fd打钱sd",
    "item": "12345大发fd打钱sd",
    "name": "大哈哈发fd打钱100"
  }
}
`
    assert.Equal(t, expect, write.String())

    write.Reset()
    jsonStr, err := ToEscapeByte(nil)
    if err != nil {
        return
    }
    result := "{\"response_body\":" + string(jsonStr) + ",\"response_header\":" + string(jsonStr) + "}"
    PrintPrettyJson(outputInfo, result, write)
    expect = `{
  "response_body": null,
  "response_header": null
}
`
    assert.Equal(t, expect, write.String())
}

func TestRemovePath(t *testing.T) {
    err := os.Mkdir(testPath, 0777)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    _, err = os.Stat(testPath)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    RemovePath(testPath)
    _, err = os.Stat(testPath)
    assert.NotNil(t, err)
    if err == nil {
        return
    }
    assert.True(t, os.IsNotExist(err))
}

func TestRenamePath(t *testing.T) {
    newTestPath := "newTest"
    err := os.Mkdir(testPath, 0777)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    _, err = os.Stat(testPath)
    assert.Nil(t, err)
    if err != nil {
        RemovePath(testPath)
        return
    }
    _, err = os.Stat(newTestPath)
    assert.NotNil(t, err)
    if err == nil {
        RemovePath(testPath)
        return
    }
    assert.True(t, os.IsNotExist(err))
    RenamePath(testPath, newTestPath)
    _, err = os.Stat(testPath)
    assert.NotNil(t, err)
    if err == nil {
        RemovePath(testPath)
        return
    }
    assert.True(t, os.IsNotExist(err))
    _, err = os.Stat(newTestPath)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    RemovePath(newTestPath)
}

func TestCheckUploadFileSize(t *testing.T) {
    filePath, err := os.Getwd()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    fileName := "Test.json"
    _, err = CheckUploadFileSize(filepath.Join(filePath, fileName), "--objectName", MaxMetadataFileSize)
    assert.NotNil(t, err)
    err = ioutil.WriteFile(filepath.Join(filePath, fileName), []byte("HUA WEI CLOUD CLI"), 0600)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    _, err = CheckUploadFileSize(filepath.Join(filePath, fileName), "--objectName", MaxMetadataFileSize)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    _, err = CheckUploadFileSize(filepath.Join(filePath, fileName), "--objectName", 0)
    assert.NotNil(t, err)
    RemovePath(filepath.Join(filePath, fileName))
}

func TestIsHelp(t *testing.T) {
    serviceCmd := []string{CliShortName, "HWCloudCliTest", "AddResource"}
    assert.False(t, IsHelp(serviceCmd))

    serviceCmd = []string{CliShortName, "--help"}
    assert.True(t, IsHelp(serviceCmd))

    serviceCmd = []string{CliShortName}
    assert.False(t, IsHelp(serviceCmd))
}

func createFile(path, documentContent string) error {
    f, err := os.Create(path)
    if err != nil {
        return err
    }
    defer f.Close()
    _, err = f.WriteString(fmt.Sprintf("%s\n", documentContent))
    return err
}

func TestCopyFile(t *testing.T) {
    homePath, err := GetHomePath()
    assert.Nil(t, err)
    pathSrc := filepath.Join(homePath, "test3.txt")
    err = createFile(pathSrc, "test3")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    pathDst := filepath.Join(homePath, "test4.txt")
    err = createFile(pathDst, "test4")
    assert.Nil(t, err)
    if err != nil {
        RemovePath(pathSrc)
        return
    }
    err = CopyFile(pathSrc, pathDst)
    assert.Nil(t, err)
    if err != nil {
        RemovePath(pathSrc)
        return
    }
    result, err := ioutil.ReadFile(pathDst)
    assert.Nil(t, err)
    if err != nil {
        RemovePath(pathDst, pathSrc)
        return
    }
    assert.Equal(t, "test3\n", string(result))
    RemovePath(pathDst, pathSrc)
}

func TestAnonymize(t *testing.T) {
    assert.Equal(t, "", Anonymize([]byte(NullString)))
    assert.Equal(t, "*", Anonymize([]byte("1")))
    assert.Equal(t, "**", Anonymize([]byte("12")))
    assert.Equal(t, "1*3", Anonymize([]byte("123")))
    assert.Equal(t, "1**4", Anonymize([]byte("1234")))
    assert.Equal(t, "1***5", Anonymize([]byte("12345")))
    assert.Equal(t, "1****6", Anonymize([]byte("123456")))
    assert.Equal(t, "123****567", Anonymize([]byte("1234567")))
    assert.Equal(t, "123****678", Anonymize([]byte("12345678")))
}

func TestIsElemInSlice(t *testing.T) {
    regionListTemp := []string{"region01", "region02", "region03"}
    assert.True(t, IsElemInSlice("region01", regionListTemp))
    assert.False(t, IsElemInSlice("region04", regionListTemp))
}

func TestGetPrettyJson(t *testing.T) {
    outputInfo := &OutputInfo{OutputFormat: "raw", JsonFilterKey: "json-filter", FilterExpression: NullString}
    stringOutput, errorCenterStr := GetPrettyJson(outputInfo, "aa", "HWCloudCliTest")
    assert.Contains(t, stringOutput, "aa")
    assert.Contains(t, errorCenterStr, "HWCloudCliTest")

    inputStr := `{"aaa": {"aaaa": "HWCloudCliTest.0005","bbbb": "Requested resources not found."}}`
    stringOutput, errorCenterStr = GetPrettyJson(outputInfo, inputStr, "HWCloudCliTest")
    assert.Contains(t, stringOutput, "HWCloudCliTest.0005")
    assert.NotContains(t, errorCenterStr, "HWCloudCliTest.0005")

    inputStr = `{"error": {"error_code": "HWCloudCliTest.0005","error_msg": "Requested resources not found."}}`
    stringOutput, errorCenterStr = GetPrettyJson(outputInfo, inputStr, "HWCloudCliTest")
    assert.Contains(t, stringOutput, "HWCloudCliTest.0005")
    assert.Contains(t, stringOutput, "error_msg")
    assert.Contains(t, errorCenterStr, "HWCloudCliTest.0005")

    outputInfo.FilterExpression = "error.error_code"
    stringOutput, errorCenterStr = GetPrettyJson(outputInfo, inputStr, "HWCloudCliTest")
    assert.Equal(t, stringOutput, "\"HWCloudCliTest.0005\"")
    assert.Contains(t, errorCenterStr, "HWCloudCliTest.0005")
}

func TestContestErrorCenterLink(t *testing.T) {
    errorCenterLink := contestErrorCenterLink("test", NullString)
    assert.Empty(t, errorCenterLink)

    var bodyMap interface{}
    err := ConvertStrToMap(`{"error_msg": "Invalid instance ID format.","error_code": "DCS.4061", "error_ext_msg": null}`, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "DCS.4061")

    err = ConvertStrToMap(`{"errorCode": "DIS.4332","message": "app not found. "}`, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "DIS.4332")

    input := `{"request_id": "3324ce1d8e8f22e182f3908d0e8cb32b","code": "SMN.0005","message": "Parameter: TopicUrn is invalid."}`
    err = ConvertStrToMap(input, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "SMN.0005")

    err = ConvertStrToMap(`{"errorcode": ["1109"]}`, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "1109")

    input = `{"code": 400,"element": "Bad Request","message": "The system received a request which cannot be recognized",
             "details": {"details": "The request is invalid.","code": "ces.0011"}}`
    err = ConvertStrToMap(input, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "ces.0011")

    input = `{"result": null,"error": {"code": "DEV-31-50010","reason": "权限不足，请核对后再试。","url": null},"status": "error"}`
    err = ConvertStrToMap(input, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "DEV-31-50010")

    err = ConvertStrToMap(`{"error": {"error_code": "CDN.0105","error_msg": "The acceleration domain name does not exist."}}`, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "CDN.0105")

    err = ConvertStrToMap(`{"error": {"error_code": 1000,"error_msg": "The acceleration domain name does not exist."}}`, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "keyword=1000")
}

func TestContestErrorCenterLinkWhenReturnErrorCenterHomePage(t *testing.T) {
    errorCenterLink := contestErrorCenterLink("test", "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "errorcode")

    var bodyMap interface{}
    err := ConvertStrToMap(`{"errorcode": [1109]}`, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "errorcode")

    input := `{"timestamp": "2020-11-23T01:52:46.900+0000","status": 500,"error": "Internal Server Error","message": 
             "IOTDA.000021-Operation not allowed. User not found by IAM token or the authorized user has not subscribed IOTDA service.",
             "path": "/v5/iot/08e382873800f38b2f19c01d69d28228/amqp-queues/08e38287-3800-f38b-2f19-c01d69d28228"}`
    err = ConvertStrToMap(input, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "errorcode")

    err = ConvertStrToMap(`{"error": {"code": 400,"message": "Access Key is invalid","title": "Bad Request"}}`, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "errorcode")

    err = ConvertStrToMap(`{"errorcode": 1109}`, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "errorcode")
}

func TestUnicodeToChinese(t *testing.T) {
    input := `{"agency":{
"description1":"last33\u534e\u4e3a\u4e91\u547d\u4ee4\u884c\u5de5\u5177\u670d\u52a1fd\u662f\u4e3a\u53d1\u5e03s2ud",
"description2":"\u5728api explorer\u4e0a\u7684u7262\u534e\u4e3a\u4e91\u670d\u52a1api\u63d0\u4f9b\u7684\u547d\u4ee4\u884c&\u7ba1\u7406\u5de5\u5177",
"description3":"\u53ef\u4ee5\u901a\u8fc7\u6b64\u5de5\u5177\u7ba1\u7406\u548c\u4f7f\u7528\u60a8\u7684\u5404\u7c7b?\u4e91\u670d\u52a1\u8d44\u6e90"}}`
    chinese, err := unicodeToChinese(input)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    exception := `{"agency":{
"description1":"last33华为云命令行工具服务fd是为发布s2ud",
"description2":"在api explorer上的u7262华为云服务api提供的命令行&管理工具",
"description3":"可以通过此工具管理和使用您的各类?云服务资源"}}`
    assert.Equal(t, exception, chinese)

    input = `{"agency":{"description1":"last33\u8001\u677ffd\u6d88\u8d39\u5417s2\ud"}}`
    chinese, err = unicodeToChinese(input)
    EqualError(t, err, "invalid syntax")
    assert.Equal(t, NullString, chinese)
}

func TestCheckCloudShell(t *testing.T) {
    err := os.Setenv(specialEnvFlag, cloudShellValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    isCloudShell := CheckCloudShell()
    assert.True(t, isCloudShell)

    err = os.Unsetenv(specialEnvFlag)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    isCloudShell = CheckCloudShell()
    assert.False(t, isCloudShell)
}

func TestCheckHcloudToolkit(t *testing.T) {
    err := os.Setenv(specialEnvFlag, hcloudToolkitValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    isToolkit := CheckHcloudToolkit()
    assert.True(t, isToolkit)

    err = os.Unsetenv(specialEnvFlag)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    isToolkit = CheckHcloudToolkit()
    assert.False(t, isToolkit)
}

func TestSetFormatLang(t *testing.T) {
    tempLang := Language
    Language = LangEn
    SetRequestHeaderLang()
    assert.Equal(t, RequestHeaderEn, RequestHeaderLang)
    Language = LangCn
    SetRequestHeaderLang()
    assert.Equal(t, RequestHeaderCn, RequestHeaderLang)
    Language = tempLang
}

func TestIsSuccess(t *testing.T) {
    assert.False(t, IsSuccess(401))
    assert.True(t, IsSuccess(201))
}

func TestPrintJsonResult(t *testing.T) {
    write.Reset()
    jsonStr := `{"name":"test","mode":"modeTest","accessKeyId":"akTest","secretAccessKey":"skTest","securityToken":"","xAuthToken":"","expiresAt":"","region":"","projectId":"","domainId":"","readTimeout":0,"connectTimeout":0,"retryCount":0}`
    FormatPrintJsonResult(jsonStr, write)
    except := `{
  "name": "test",
  "mode": "modeTest",
  "accessKeyId": "akTest",
  "secretAccessKey": "skTest",
  "securityToken": "",
  "xAuthToken": "",
  "expiresAt": "",
  "region": "",
  "projectId": "",
  "domainId": "",
  "readTimeout": 0,
  "connectTimeout": 0,
  "retryCount": 0
}
`
    assert.Equal(t, except, write.String())

    write.Reset()
    FormatPrintJsonResult("test", write)
    assert.Equal(t, "test\n", write.String())
}

func TestGetFilteredJsonResult(t *testing.T) {
    originStr := `{"name":"test","mode":"modeTest","accessKeyId":"akTest","secretAccessKey":"skTest","readTimeout":0,"connectTimeout":0,"retryCount":0}`
    var dateMap interface{}
    err := ConvertStrToMap(originStr, &dateMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    outputInfo := &OutputInfo{OutputFormat: "raw", JsonFilterKey: "json-filter", FilterExpression: NullString}
    jsonResult := GetFilteredJsonResult(dateMap, originStr, outputInfo)
    assert.Equal(t, originStr, jsonResult)

    outputInfo.FilterExpression = "["
    jsonResult = GetFilteredJsonResult(dateMap, originStr, outputInfo)
    assert.Equal(t, originStr, jsonResult)

    outputInfo.FilterExpression = "test"
    jsonResult = GetFilteredJsonResult(dateMap, originStr, outputInfo)
    assert.Equal(t, originStr, jsonResult)

    outputInfo.FilterExpression = "name"
    jsonResult = GetFilteredJsonResult(dateMap, originStr, outputInfo)
    assert.Equal(t, "\"test\"", jsonResult)

    outputInfo.FilterExpression = "length(@)"
    jsonResult = GetFilteredJsonResult(dateMap, originStr, outputInfo)
    assert.Equal(t, "7", jsonResult)

    //outputInfo.FilterExpression = "name"
    //dateMapWrong := make(map[string]string)
    //dateMapWrong["name"] = "{test"
    //jsonResult = GetFilteredJsonResult(dateMapWrong, originStr, outputInfo)
    //assert.Equal(t, "7", jsonResult)
}

func TestCheckResponseBody(t *testing.T) {
    err := CheckResponseBody(nil)
    EqualError(t, err, "response is null")

    resp := http.Response{StatusCode: 403, Body: ioutil.NopCloser(bytes.NewBufferString("{\"Error\": {\"Code\": \"AccessDenied\", \"Message\": \"Access Denied\", \"RequestId\": \"38735671cxxxxxxxxxxxxxxxc7e81228\"}}"))}
    err = CheckResponseBody(&resp)
    EqualError(t, err, fmt.Sprintf("API response status code is %v", resp.Status))

    resp = http.Response{StatusCode: 200}
    err = CheckResponseBody(&resp)
    EqualError(t, err, "response body is empty")

    resp.Body = ioutil.NopCloser(bytes.NewBufferString("{\"Bucket\": {\"Name\": \"roma\"}}"))
    err = CheckResponseBody(&resp)
    assert.Nil(t, err)
}

func TestClearStringMemory(t *testing.T) {
    ClearStringMemory("test")
}

func TestClearByteMemory(t *testing.T) {
    ClearByteMemory([]byte("test"))
}
