// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
    "bytes"
    "fmt"
    "github.com/stretchr/testify/assert"
    "io/ioutil"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

func TestGetChineseWordCount(t *testing.T) {
    str1 := "test中国"
    var count int
    count = GetChineseWordCount(str1)
    assert.Equal(t, 2, count)

    str2 := "中国test中国"
    count = GetChineseWordCount(str2)
    assert.Equal(t, 4, count)

    str3 := "中国"
    count = GetChineseWordCount(str3)
    assert.Equal(t, 2, count)

    str4 := "ads"
    count = GetChineseWordCount(str4)
    assert.Equal(t, 0, count)

    str5 := NullString
    count = GetChineseWordCount(str5)
    assert.Equal(t, 0, count)
}

var jsonPrefixStr = `
    "Address": {
        "City": "New York",
        "Street": "Carlton Rd"
    },
    "Citizenship": [
        "China",
        "USA",
        "Canada"
    ],
    "Name": "Barron Trump",
`

var jsonSuffixStr = `
    "Parents": [
        {
            "first": "Melania",
            "last": "Trump"
        },
        {
            "Fist": "Donald",
            "Last": "Trump"
        }
    ]
`
var jsonStr = `{` + jsonPrefixStr + `
    "Age": 12,` + jsonSuffixStr + `}`

var jsonEmptyStr = `{
    "Address": {
        "City": "New York",
        "Test": "",
        "Street": "Carlton Rd"
    },
    "Citizenship": [
        "China",
        "USA",
        "",
        "Canada"
    ],
    "Name": "Barron Trump",
    "Age": "",
    "Parents": [
        {
            "first": "Melania",
            "last": "Trump"
        },
        {
            "first": "",
            "last": ""
        },
        {
            "Fist": "Donald",
            "Last": "Trump"
        }
    ]
}`

var jsonFullStr = `{` + jsonPrefixStr + jsonSuffixStr + `}`

func TestJsonOperator(t *testing.T) {

    jsonMap := make(map[string]interface{})
    err := ConvertStrToMap(jsonStr, &jsonMap)
    assert.Nil(t, err)

    mapStr, err := ConvertMapToJsonStr(jsonMap)
    assert.Nil(t, err)
    FormatPrintJsonResult(mapStr, nil)

    emptyMap := DeepCopyObjItems(jsonMap)
    assert.True(t, isEmpty(emptyMap))

    jsonHasEmptyMap := make(map[string]interface{})
    err = ConvertStrToMap(jsonEmptyStr, &jsonHasEmptyMap)
    assert.Nil(t, err)

    jsonFullMap := make(map[string]interface{})
    err = ConvertStrToMap(jsonFullStr, &jsonFullMap)
    assert.Nil(t, err)

    validMap := CopyValidObjItem(jsonHasEmptyMap)
    assert.Equal(t, jsonFullMap, validMap)
}

func TestIsDigits(t *testing.T) {

    input := "123"
    assert.True(t, IsDigits(input))

    input = "s123"
    assert.False(t, IsDigits(input))

    input = "test"
    assert.False(t, IsDigits(input))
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
    hostStr := "iam.myhuaweicloud.com"
    flag := IsSelfDefHost(hostStr)
    assert.False(t, flag)

    hostStr = "iam.myhwclouds.com"
    flag = IsSelfDefHost(hostStr)
    assert.False(t, flag)

    hostStr = "iam.huawei.com"
    flag = IsSelfDefHost(hostStr)
    assert.False(t, flag)

    hostStr = "iam.com"
    flag = IsSelfDefHost(hostStr)
    assert.True(t, flag)

    hostStr = "iam.cn"
    flag = IsSelfDefHost(hostStr)
    assert.True(t, flag)

    hostStr = "iam.test"
    flag = IsSelfDefHost(hostStr)
    assert.False(t, flag)

}

func TestReadFileWithLock(t *testing.T) {
    text := "hello world"

    path := "test.txt"
    err := ioutil.WriteFile(path, []byte(text), 0600)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    textByte, err := ReadFileWithLock(path)
    assert.Nil(t, err)
    assert.Equal(t, "hello world", string(textByte))
    RemovePath(path)
}

func TestWriteFileWithLock(t *testing.T) {
    text := "hello world"
    path := "test.txt"
    err := ioutil.WriteFile(path, []byte(text), 0600)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    err = WriteFileWithLock(path, []byte("hello cli"))
    assert.Nil(t, err)

    textByte, err := ioutil.ReadFile(path)
    assert.Nil(t, err)
    if err != nil {
        RemovePath(path)
        return
    }
    assert.Equal(t, "hello cli", string(textByte))
    RemovePath(path)
}

func TestIsElemInSliceIgnoreCase(t *testing.T) {
    operation := "region"
    param := []string{"region", "project"}
    result := IsElemInSliceIgnoreCase(operation, param)
    assert.True(t, result)

    operation = "Region"
    result = IsElemInSliceIgnoreCase(operation, param)
    assert.True(t, result)

    operation = "create"
    result = IsElemInSliceIgnoreCase(operation, param)
    assert.False(t, result)
}

func TestIsParameterMatchName(t *testing.T) {
    param := "paths.key1.key2.operationId"
    paramName := "paths.{*}.{*}.operationId"
    valid := IsParameterMatchName(param, paramName)
    assert.True(t, valid)

    param = "paths.key1.key2.operationId"
    paramName = "paths.{*}.operationId.{*}"
    valid = IsParameterMatchName(param, paramName)
    assert.False(t, valid)

    param = "paths.key1.operationId"
    paramName = "paths.{*}.{*}.operationId"
    valid = IsParameterMatchName(param, paramName)
    assert.False(t, valid)

    param = "paths.key1.name.operationId.1"
    paramName = "paths.{*}.{*}.operationId.[N]"
    valid = IsParameterMatchName(param, paramName)
    assert.True(t, valid)
}

func TestReplaceUnicode(t *testing.T) {
    input := `{
    "test": {
        "description": "laster\u5927\u53d1fd\u6253\u94b1sd",
        "name": "\u5927哈哈\u53d1fd\u6253\u94b1100"
    }
}`
    output := `{
    "test": {
        "description": "laster大发fd打钱sd",
        "name": "大哈哈发fd打钱100"
    }
}`
    outputInfo := &OutputInfo{FilterExpression: NullString}
    unicodeStr, _ := replaceUnicodeAndFilterResult(outputInfo, input, NullString)
    assert.Equal(t, output, unicodeStr)
    _, errorCenterStr := replaceUnicodeAndFilterResult(outputInfo, input, "HWCloudCliTest")
    assert.True(t, strings.Contains(errorCenterStr, "apierrorcenter"))

    input = `{
    "list": [
        {
            "file_l ink": "https://testUrl?AWSAccessKeyId=TESTACCESSKEYIDNUM01&bbb=5655555&response-cache-control=no-cache%2Cno-store&Signature=GL7c%2FPOySMxFhnFSiLtCoXtx3iY%3D",
        }
    ],
    "status": "FINISH"
}`
    output = `{
    "list": [
        {
            "file_l ink": "https://testUrl?AWSAccessKeyId=TESTACCESSKEYIDNUM01&bbb=5655555&response-cache-control=no-cache%2Cno-store&Signature=GL7c%2FPOySMxFhnFSiLtCoXtx3iY%3D",
        }
    ],
    "status": "FINISH"
}`
    unicodeStr, _ = replaceUnicodeAndFilterResult(outputInfo, input, NullString)
    assert.Equal(t, output, unicodeStr)
}

func TestPrintPrettyJson(t *testing.T) {
    input := `{
    "test": {
        "description": "laster\u5927\u53d1fd\u6253\u94b1sd",
        "item": "12345\u5927\u53d1fd\u6253\u94b1sd",
        "name": "\u5927哈哈\u53d1fd\u6253\u94b1100"
    }
}`
    write := new(bytes.Buffer)
    outputInfo := &OutputInfo{FilterExpression: NullString}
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
    testPath := "test"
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
    testPath := "test"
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
    RemovePath(filepath.Join(filePath, fileName))
}

func TestIsHelp(t *testing.T) {
    serviceCmd := []string{
        CliShortName,
        "HWCloudCliTest",
        "AddResource",
    }
    isHelp := IsHelp(serviceCmd)
    assert.False(t, isHelp)

    serviceCmd = []string{
        CliShortName,
        "--help",
    }
    isHelp = IsHelp(serviceCmd)
    assert.True(t, isHelp)

    serviceCmd = []string{
        CliShortName,
    }
    isHelp = IsHelp(serviceCmd)
    assert.False(t, isHelp)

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
    regionTemp := "region01"
    flag := IsElemInSlice(regionTemp, regionListTemp)
    assert.True(t, flag)
    regionTemp = "region04"
    flag = IsElemInSlice(regionTemp, regionListTemp)
    assert.False(t, flag)
}

func TestGetPrettyJson(t *testing.T) {
    outputInfo := &OutputInfo{OutputFormat: "raw", JsonFilterKey: "json-filter", FilterExpression: NullString}
    inputStr := "aa"
    stringOutput, errorCenterStr := GetPrettyJson(outputInfo, inputStr, "HWCloudCliTest")
    assert.Contains(t, stringOutput, "aa")
    assert.Contains(t, errorCenterStr, "HWCloudCliTest")

    inputStr = `{"aaa": {"aaaa": "HWCloudCliTest.0005","bbbb": "Requested resources not found."}}`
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
    var bodyMap interface{}
    err := ConvertStrToMap(`{"error_msg": "Invalid instance ID format.","error_code": "DCS.4061", "error_ext_msg": null}`, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink := contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "DCS.4061")

    err = ConvertStrToMap(`{"error": {"code": 400,"message": "Access Key is invalid","title": "Bad Request"}}`, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "errorcode")

    input := `{"code": 400,"element": "Bad Request","message": "The system received a request which cannot be recognized",
             "details": {"details": "The request is invalid.","code": "ces.0011"}}`
    err = ConvertStrToMap(input, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "ces.0011")

    err = ConvertStrToMap(`{"errorCode": "DIS.4332","message": "app not found. "}`, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "DIS.4332")

    err = ConvertStrToMap(`{"errCode": "DWS.0001","externalMessage": "Parameter error!"}`, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "DWS.0001")

    input = `{"result": null,"error": {"code": "DEV-31-50010","reason": "权限不足，请核对后再试。","url": null},"status": "error"}`
    err = ConvertStrToMap(input, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "DEV-31-50010")

    err = ConvertStrToMap(`{"error": {"error_code": "CDN.0105","error_msg": "The acceleration domain name does not exist."}}`, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "CDN.0105")

    input = `{"request_id": "3324ce1d8e8f22e182f3908d0e8cb32b","code": "SMN.0005","message": "Parameter: TopicUrn is invalid."}`
    err = ConvertStrToMap(input, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "SMN.0005")

    err = ConvertStrToMap(`{"errorcode": ["1109"]}`, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "1109")

    input = `{"timestamp": "2020-11-23T01:52:46.900+0000","status": 500,"error": "Internal Server Error","message": 
             "IOTDA.000021-Operation not allowed. User not found by IAM token or the authorized user has not subscribed IOTDA service.",
             "path": "/v5/iot/08e382873800f38b2f19c01d69d28228/amqp-queues/08e38287-3800-f38b-2f19-c01d69d28228"}`
    err = ConvertStrToMap(input, &bodyMap)
    assert.Nil(t, err)
    errorCenterLink = contestErrorCenterLink(bodyMap, "HWCloudCliTest")
    assert.Contains(t, errorCenterLink, "errorcode")
}

func TestUnicodeToChinese(t *testing.T) {
    input := `{
  "agency": {
    "description1": "last33\u8001\u677ffd\u6d88\u8d39\u5417s2ud",
    "description2": "\u4e5f\u50cfu7262狱\u91cc\u671f\u671b\u6709\u6551\u4e16\u4e3b\u591a兴奋&\u96be\u5f97\u548c枷锁\u5408\u79f0",
    "description3": "\u6ce5\u5c18\u4e0b*\u5982\u877c\u8681\u5fc3\u96be\u85cf?\u65e0\u6cd5\u968f\u56de\u5fc6\u4e00\u8d77\u6b89\u846c\u0026\u9694\u4e16\u60c5\u7eea"
  }
}`

    chinese, err := unicodeToChinese(input)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    exception := `{
  "agency": {
    "description1": "last33老板fd消费吗s2ud",
    "description2": "也像u7262狱里期望有救世主多兴奋&难得和枷锁合称",
    "description3": "泥尘下*如蝼蚁心难藏?无法随回忆一起殉葬&隔世情绪"
  }
}`
    assert.Equal(t, exception, chinese)
    input = `{
  "agency": {
    "description1": "last33\u8001\u677ffd\u6d88\u8d39\u5417s2\ud"
}
}`

    chinese, err = unicodeToChinese(input)
    assert.NotNil(t, err)
    assert.Equal(t, NullString, chinese)
}

func TestCheckCloudShell(t *testing.T) {
    isCloudShell := CheckCloudShell()
    cloudShell := os.Getenv(specialEnvFlag)
    if cloudShell == cloudShellValue {
        assert.True(t, isCloudShell)
    } else {
        assert.False(t, isCloudShell)
    }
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
    statusCode := 401
    assert.False(t, IsSuccess(statusCode))

    statusCode = 201
    assert.True(t, IsSuccess(statusCode))
}

func TestPrintJsonResult(t *testing.T) {
    write := new(bytes.Buffer)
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
    jsonStr = "test"
    FormatPrintJsonResult(jsonStr, write)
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
}

var (
    dateMap = map[string]interface{}{
        "test1": map[string]interface{}{
            "testA": "\\naa", "testB": "\\\\naa", "testC": "naa", "testD": "null", "testE": "{}"},
        "test2": map[int]interface{}{
            1: true, 2: 33.5, 3: nil},
    }
)

func TestConvertMapToJsonStr(t *testing.T) {
    result, err := ConvertMapToJsonStr(dateMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    except := `{"test1":{"testA":"\naa","testB":"\\naa","testC":"naa","testD":"null","testE":"{}"},"test2":{"1":true,"2":33.5,"3":null}}`
    assert.Equal(t, except, result)

    result, err = ConvertMapToJsonStr(nil)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "{}", result)
}

func TestToEscapeByte(t *testing.T) {
    result, err := ToEscapeByte(dateMap["test1"])
    assert.Nil(t, err)
    if err != nil {
        return
    }
    except := `{"testA":"\naa","testB":"\\naa","testC":"naa","testD":"null","testE":"{}"}`
    assert.Equal(t, except, string(result))
}

func TestToEscapeByteWithIndent(t *testing.T) {
    result, err := ToEscapeByteWithIndent(dateMap["test1"], NullString, Tabs)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    except := `{
	"testA": "\naa",
	"testB": "\\naa",
	"testC": "naa",
	"testD": "null",
	"testE": "{}"
}`
    assert.Equal(t, except, string(result))
}

func TestToDefaultStyleByte(t *testing.T) {
    result, err := ToDefaultStyleByte(dateMap["test1"])
    assert.Nil(t, err)
    if err != nil {
        return
    }
    except := `{
	"testA": "\\naa",
	"testB": "\\\\naa",
	"testC": "naa",
	"testD": "null",
	"testE": "{}"
}`
    assert.Equal(t, except, string(result))
}
