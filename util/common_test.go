// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestIsMacOS(t *testing.T) {
	assert.False(t, IsMacOS())
}

var (
	jsonPrefixStr = `"Address": {"City": "New York","Street": "Carlton Rd"},"Citizenship": ["China","USA","Canada"],"Name": "Barron Trump",`
	jsonSuffixStr = `"Parents": [{"first": "Melania","last": "Trump"},{"Fist": "Donald","Last": "Trump"}]`
	jsonStr       = `{` + jsonPrefixStr + `"Age": 12,` + jsonSuffixStr + `}`
	jsonEmptyStr  = `{"Address": {"City": "New York","Test": "","Street": "Carlton Rd"},"Citizenship": ["China","USA","","Canada"],"Name":
"Barron Trump","Age": "","Parents": [{"first": "Melania","": "Trump"},{"first": "","last": ""},{"Fist": "Donald","Last": "Trump"}]}`
	text     = "hello world"
	path     = "test.txt"
	testPath = "test"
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

func TestReadMetadataFileWithLock(t *testing.T) {
	textByte, err := ReadMetadataFileWithLock(path)
	EqualError(t, err, GetMessage(MSG_FILE_NOT_EXIST_ERROR))
	assert.Nil(t, textByte)

	err = ioutil.WriteFile(path, []byte(text), 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	textByte, err = ReadMetadataFileWithLock(path)
	assert.Nil(t, err)
	assert.Equal(t, text, string(textByte))
	RemovePath(path)
}

func TestHandleOsStatError(t *testing.T) {
	newError := HandleOsStatError(os.ErrPermission)
	EqualError(t, newError, GetMessage(MSG_FILE_DIR_PERMISSION_ERROR))
	newError = HandleOsStatError(os.ErrNotExist)
	EqualError(t, newError, GetMessage(MSG_FILE_NOT_EXIST_ERROR))
	newError = HandleOsStatError(errors.New("error"))
	EqualError(t, newError, "error")
}

func TestHandleOsStatParamFileError(t *testing.T) {
	newError := handleOsStatParamFileError(os.ErrPermission)
	EqualError(t, newError, GetMessage(MSG_FILE_DIR_PERMISSION_ERROR))
	newError = handleOsStatParamFileError(errors.New("error"))
	EqualError(t, newError, GetMessage(MSG_PARAM_FILE_CANNOT_FIND_ERROR))
}

func TestHandleOsOpenError(t *testing.T) {
	newError := handleOsOpenError(os.ErrPermission)
	EqualError(t, newError, GetMessage(MSG_FILE_PERMISSION_ERROR))
	newError = handleOsOpenError(errors.New("error"))
	EqualError(t, newError, "error")
}

func TestHandleOsOpenForWriteError(t *testing.T) {
	newError := HandleOsOpenForWriteError(os.ErrPermission)
	EqualError(t, newError, GetMessage(MSG_FILE_PERMISSION_ERROR))
	newError = HandleOsOpenForWriteError(os.ErrNotExist)
	EqualError(t, newError, GetMessage(MSG_FILE_DIR_NOT_EXIST_ERROR))
	newError = HandleOsOpenForWriteError(errors.New("error"))
	EqualError(t, newError, "error")
}

func TestHandleFdWriteError(t *testing.T) {
	newError := handleFdWriteError(errors.New(NoSpaceToWritStr))
	EqualError(t, newError, GetMessage(MSG_FILE_WRITE_TO_LOCAL_NO_SPACE_ERROR))
	newError = handleFdWriteError(errors.New("error"))
	EqualError(t, newError, "error")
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
	assert.EqualError(t, err, GetMessage(MSG_FILE_DIR_NOT_EXIST_ERROR))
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
	assert.True(t, strings.Contains(errorCenterStr, "errorcode"))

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

func TestCheckInputFileSize(t *testing.T) {
	filePath, err := os.Getwd()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	fileName := filepath.Join(filePath, "Test.json")
	_, err = CheckInputFileSize(fileName, MaxMetadataFileSize)
	assert.NotNil(t, err)
	err = ioutil.WriteFile(fileName, []byte("HUA WEI CLOUD CLI"), 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = CheckInputFileSize(fileName, MaxMetadataFileSize)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = CheckInputFileSize(fileName, 0)
	assert.NotNil(t, err)
	RemovePath(fileName)
}

func TestIsHelp(t *testing.T) {
	serviceCmd := []string{CliShortName, "HWCloudCliTest", "AddResource"}
	assert.False(t, IsHelp(serviceCmd))

	serviceCmd = []string{CliShortName, "--help"}
	assert.True(t, IsHelp(serviceCmd))

	serviceCmd = []string{CliShortName}
	assert.False(t, IsHelp(serviceCmd))
}

func createFileForTest(path, documentContent string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	err = f.Chmod(0600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(fmt.Sprintf("%s\n", documentContent))
	return err
}

func TestCopyFile(t *testing.T) {
	homePath, err := GetHomePath()
	assert.Nil(t, err)
	pathSrc := filepath.Join(homePath, "test3.txt")
	err = createFileForTest(pathSrc, "test3")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	pathDst := filepath.Join(homePath, "test4.txt")
	err = createFileForTest(pathDst, "test4")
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

func TestAnonymizePartial(t *testing.T) {
	assert.Equal(t, "", AnonymizePartial([]byte(NullString)))
	assert.Equal(t, "*", AnonymizePartial([]byte("1")))
	assert.Equal(t, "**", AnonymizePartial([]byte("12")))
	assert.Equal(t, "1*3", AnonymizePartial([]byte("123")))
	assert.Equal(t, "1**4", AnonymizePartial([]byte("1234")))
	assert.Equal(t, "1***5", AnonymizePartial([]byte("12345")))
	assert.Equal(t, "1****6", AnonymizePartial([]byte("123456")))
	assert.Equal(t, "123****567", AnonymizePartial([]byte("1234567")))
	assert.Equal(t, "123****678", AnonymizePartial([]byte("12345678")))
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
	SetRequestHeaderLang(LangEn)
	assert.Equal(t, RequestHeaderEn, RequestHeaderLang)
	SetRequestHeaderLang(LangCn)
	assert.Equal(t, RequestHeaderCn, RequestHeaderLang)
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
}

func TestClearByteMemory(t *testing.T) {
	ClearByteMemory([]byte("test"))
}

func TestClearStringMemory(t *testing.T) {
	value := NullString
	ClearStringMemory(value)
	value = os.Getenv("Depository")
	ClearStringMemory(value)
}

func TestUnquoteValue(t *testing.T) {
	value := UnquoteValue("ss")
	assert.Equal(t, "ss", value)
	value = UnquoteValue("\"ss\"")
	assert.Equal(t, "ss", value)
	value = UnquoteValue("\"ss")
	assert.Equal(t, "\"ss", value)
}

func TestBracketSliceToString(t *testing.T) {
	langListStr := BracketSliceToString(LangList)
	assert.Equal(t, "[cn|en]", langListStr)
}

func TestIsIntlEnvironment(t *testing.T) {
	assert.False(t, IsIntlEnvironment())
	Environment = intlEnv
	assert.True(t, IsIntlEnvironment())
	Environment = betaEnv
}

func TestIsCnEnvironment(t *testing.T) {
	assert.False(t, IsCnEnvironment())
	Environment = cnEnv
	assert.True(t, IsCnEnvironment())
	Environment = betaEnv
}

func TestIsGammaEnvironment(t *testing.T) {
	assert.False(t, IsGammaEnvironment())
	Environment = gammaEnv
	assert.True(t, IsGammaEnvironment())
	Environment = betaEnv
}

func TestIsG42Environment(t *testing.T) {
	assert.False(t, IsG42Environment())
	Environment = g42Env
	assert.True(t, IsG42Environment())
	Environment = betaEnv
}

func TestIsECloudEnvironment(t *testing.T) {
	assert.False(t, IsECloudEnvironment())
	Environment = eCloudEnv
	assert.True(t, IsECloudEnvironment())
	Environment = betaEnv
}

func TestIsBetaEnvironment(t *testing.T) {
	flag := IsBetaEnvironment()
	assert.True(t, flag)
	Environment = intlEnv
	flag = IsBetaEnvironment()
	assert.False(t, flag)
	Environment = betaEnv
}

func TestGetSupportUrl(t *testing.T) {
	assert.Contains(t, GetSupportUrl(DownloadSupport), "/qs-hcli/hcli_02_003.html")
	Environment = g42Env
	assert.Contains(t, GetSupportUrl(DownloadSupport), "/hcli_02_003.html")
	Environment = intlEnv
	assert.Contains(t, GetSupportUrl(DownloadSupport), "/qs-hcli/hcli_02_003.html")
	Environment = betaEnv
	assert.Equal(t, SupportBaseUrl, GetSupportUrl(supportDocUsage(-1)))
}

func TestSetCliName(t *testing.T) {
	Environment = g42Env
	SetCliName()
	assert.Equal(t, "g42", CliShortName)
	assert.Equal(t, "G42Cloud CLI", CliName)
	Environment = eCloudEnv
	SetCliName()
	assert.Equal(t, "ecloud", CliShortName)
	assert.Equal(t, "ECLI", CliName)
	Environment = betaEnv
	SetCliName()
	assert.Equal(t, "hcloud", CliShortName)
	assert.Equal(t, "KooCLI", CliName)
}

func TestCheckInputFileExtAndSize(t *testing.T) {
	testFilepath := "TestCheckInputFileExtAndSize.txt"
	err := createFileForTest(testFilepath, testFilepath)
	assert.Nil(t, err)
	testFilepath, err = CheckInputFileExtAndSize(testFilepath, MaxMetadataFileSize)
	assert.Nil(t, err)

	err = createFileForTest(testFilepath, strings.Repeat(strings.Repeat(testFilepath, maxInputCommandLen), 6))
	assert.Nil(t, err)
	testFilepath, err = CheckInputFileExtAndSize(testFilepath, MaxMetadataFileSize)
	EqualError(t, err, fmt.Sprint(UseError, GetMessage(MSG_READ_FILE_OVERSIZE_ERROR)))

	err = createFileForTest(testFilepath, strings.Repeat(strings.Repeat(testFilepath, maxInputCommandLen), 30))
	assert.Nil(t, err)
	testFilepath, err = CheckInputFileExtAndSize(testFilepath, MaxUploadFileSize)
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_CURRENT_UPLOAD_FILE_OVERSIZED_ERROR, CliName)))

	RemovePath(testFilepath)

	testFilepath = "TestCheckInputFileExtAndSize.sh"
	testFilepath, err = CheckInputFileExtAndSize(testFilepath, MaxMetadataFileSize)
	EqualError(t, err, fmt.Sprint(UseError, GetMessage(MSG_PARAM_FILE_CANNOT_FIND_ERROR)))
	err = createFileForTest(testFilepath, testFilepath)
	assert.Nil(t, err)
	testFilepath, err = CheckInputFileExtAndSize(testFilepath, MaxMetadataFileSize)
	EqualError(t, err, fmt.Sprint(UseError, GetMessage(MSG_FILE_INVALID_NAME_EXTENSION_ERROR)))
	RemovePath(testFilepath)
}
