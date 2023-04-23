// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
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
	assert.False(t, IsSelfDefHost("iam.myhuaweicloud"+DotCom))
	assert.False(t, IsSelfDefHost("iam.myhwclouds"+DotCom))
	assert.False(t, IsSelfDefHost("iam.huawei"+DotCom))
	assert.True(t, IsSelfDefHost("iam"+DotCom))
	assert.True(t, IsSelfDefHost("iam"+dotCn))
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
	errMsg := HandleStatErr(os.ErrPermission)
	assert.Equal(t, GetMessage(MSG_FILE_PERMISSION_ERROR), errMsg)
	errMsg = HandleStatErr(os.ErrNotExist)
	assert.Equal(t, GetMessage(MSG_FILE_NOT_EXIST_ERROR), errMsg)
	errMsg = HandleStatErr(errors.New("error"))
	assert.Equal(t, "error", errMsg)
}

func TestHandleOpenFileOrWriteFileByNoStatError(t *testing.T) {
	errMsg := HandleOpenFileOrWriteFileByNoStatError(os.ErrPermission)
	assert.Equal(t, GetMessage(MSG_FILE_PERMISSION_ERROR), errMsg)

	errMsg = HandleOpenFileOrWriteFileByNoStatError(os.ErrNotExist)
	assert.Equal(t, GetMessage(MSG_DIR_NOT_EXIST_ERROR), errMsg)

	errMsg = HandleOpenFileOrWriteFileByNoStatError(errors.New(NoSpaceToWritStr))
	assert.Equal(t, GetMessage(MSG_DIR_NO_SPACE_ERROR), errMsg)

	errMsg = HandleOpenFileOrWriteFileByNoStatError(errors.New("error"))
	assert.Equal(t, "error", errMsg)
}

func TestHandleWriteOrCopyToOpenFileByNoStatError(t *testing.T) {
	errMsg := HandleWriteOrCopyToOpenFileByNoStatError(os.ErrPermission)
	assert.Equal(t, GetMessage(MSG_FILE_PERMISSION_ERROR), errMsg)

	errMsg = HandleWriteOrCopyToOpenFileByNoStatError(os.ErrNotExist)
	assert.Equal(t, GetMessage(MSG_FILE_NOT_EXIST_ERROR), errMsg)

	errMsg = HandleWriteOrCopyToOpenFileByNoStatError(errors.New(NoSpaceToWritStr))
	assert.Equal(t, GetMessage(MSG_DIR_NO_SPACE_ERROR), errMsg)

	errMsg = HandleWriteOrCopyToOpenFileByNoStatError(errors.New("error"))
	assert.Equal(t, "error", errMsg)
}

func TestHandleOsStatParamFileError(t *testing.T) {
	errMsg := handleStatParamFileErr(os.ErrPermission)
	assert.Equal(t, GetMessage(MSG_FILE_PERMISSION_ERROR), errMsg)
	errMsg = handleStatParamFileErr(os.ErrNotExist)
	assert.Equal(t, GetMessage(MSG_PARAM_FILE_CANNOT_FIND_ERROR), errMsg)
}

func TestHandleOsOpenError(t *testing.T) {
	errMsg := HandleOpenOrReadAfterOsStatErr(os.ErrPermission)
	assert.Equal(t, GetMessage(MSG_FILE_PERMISSION_ERROR), errMsg)
	errMsg = HandleOpenOrReadAfterOsStatErr(errors.New("error"))
	assert.Equal(t, "error", errMsg)
}

func TestHandleRemoveAfterOsStatErr(t *testing.T) {
	errMsg := HandleRemoveAfterOsStatErr(os.ErrPermission)
	assert.Equal(t, GetMessage(MSG_FILE_PERMISSION_ERROR), errMsg)
	errMsg = HandleRemoveAfterOsStatErr(errors.New("error"))
	assert.Equal(t, "error", errMsg)
}

func TestHandleOpenOrReadByNoStatError(t *testing.T) {
	errMsg := HandleOpenOrReadByNoStatError(os.ErrPermission)
	assert.Equal(t, GetMessage(MSG_FILE_PERMISSION_ERROR), errMsg)

	errMsg = HandleOpenOrReadByNoStatError(os.ErrNotExist)
	assert.Equal(t, GetMessage(MSG_FILE_NOT_EXIST_ERROR), errMsg)

	errMsg = HandleOpenOrReadByNoStatError(errors.New("error"))
	assert.Equal(t, "error", errMsg)
}

func TestHandleRenameAfterSaveErr(t *testing.T) {
	errMsg := HandleRenameAfterSaveErr(os.ErrPermission)
	assert.Equal(t, GetMessage(MSG_FILE_PERMISSION_ERROR), errMsg)
	errMsg = HandleRenameAfterSaveErr(errors.New("error"))
	assert.Equal(t, "error", errMsg)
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
	assert.EqualError(t, err, GetMessage(MSG_DIR_NOT_EXIST_ERROR))
}

func TestIsElemInSliceIgnoreCase(t *testing.T) {
	param := []string{"region", "project"}
	assert.True(t, IsElemInSliceIgnoreCase("region", param))
	assert.True(t, IsElemInSliceIgnoreCase("Region", param))
	assert.False(t, IsElemInSliceIgnoreCase("create", param))
}

func TestJsonOutput(t *testing.T) {
	input := `{"test": {"description": "\u7b2c01\u4e2a\u6d4b\u8bd5de\u6570\u636e","name": "test\u503c\u5728\u6b64O"}}`
	output := "{\n  \"test\": {\n    \"description\": \"第01个测试de数据\",\n    \"name\": \"test值在此O\"\n  }\n}"
	opi := &OutputInfo{FilterExpression: NullString}
	result, err := JsonOutput(opi, input)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, output, result)

	input = `{"test": {"description":`
	opi = &OutputInfo{FilterExpression: JsonFormat}
	result, err = JsonOutput(opi, input)
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithTwoParam(MSG_OUTPUT_KNOWN_ERROR, "json", "unexpected end of JSON input")))
	assert.Equal(t, input, result)

	input = `{"list": [{"file_link": "requestSchema://testUrl?AWS=TEST&bbb=012&response-cache-control=no-cache%2Cno-store&Signature=GL7c%2Test%3D",}],"status": "FINISH"}`
	result, err = JsonOutput(opi, input)
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithTwoParam(MSG_OUTPUT_KNOWN_ERROR, "json", "invalid character '}' looking for beginning of object key string")))
	assert.Equal(t, input, result)
}

func TestPrettyJsonPrint(t *testing.T) {
	UnicodeAndPrintPrettyJson(write, NullString)
	assert.Empty(t, write.String())

	input := `{"test":{"description":"english+\u4e2d\u6587+chinese","item":"123+\u4e2d\u6587+chinese","name":"\u4e2d\u6587+english+\u4e2d\u6587+123"}}`
	write.Reset()
	UnicodeAndPrintPrettyJson(write, input)
	expect := `{
  "test": {
    "description": "english+中文+chinese",
    "item": "123+中文+chinese",
    "name": "中文+english+中文+123"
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
	UnicodeAndPrintPrettyJson(write, result)
	expect = "{\n  \"response_body\": null,\n  \"response_header\": null\n}\n"
	assert.Equal(t, expect, write.String())
	write.Reset()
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
	assert.Equal(t, NullString, AnonymizePartial([]byte(NullString)))
	assert.Equal(t, Asterisk, AnonymizePartial([]byte("t")))
	assert.Equal(t, Asterisk+Asterisk, AnonymizePartial([]byte("te")))
	assert.Equal(t, "t"+Asterisk+"s", AnonymizePartial([]byte("tes")))
	assert.Equal(t, "t"+Asterisk+Asterisk+"t", AnonymizePartial([]byte("test")))
	assert.Equal(t, "t"+Asterisk+Asterisk+Asterisk+"1", AnonymizePartial([]byte("test1")))
	assert.Equal(t, "r"+AnonymousString+"n", AnonymizePartial([]byte("region")))
	assert.Equal(t, "pro"+AnonymousString+"ect", AnonymizePartial([]byte("project")))
	assert.Equal(t, "dom"+AnonymousString+"nId", AnonymizePartial([]byte("domainId")))
}

func TestIsElemInSlice(t *testing.T) {
	regionListTemp := []string{"region01", "region02", "region03"}
	assert.True(t, IsElemInSlice("region01", regionListTemp))
	assert.False(t, IsElemInSlice("region04", regionListTemp))
}

func TestGetErrInfo(t *testing.T) {
	originStr := "test"
	errCode, errMsg := GetErrInfo(originStr)
	assert.Equal(t, NullString, errCode)
	assert.Equal(t, NullString, errMsg)

	originStr = `{"error_msg": "Invalid instance ID format.","error_code": "DCS.4061", "error_ext_msg": null}`
	errCode, errMsg = GetErrInfo(originStr)
	assert.Equal(t, "DCS.4061", errCode)
	assert.Equal(t, "Invalid instance ID format.", errMsg)

	originStr = `{"errorCode": "DIS.4332","message": "app not found. "}`
	errCode, errMsg = GetErrInfo(originStr)
	assert.Equal(t, "DIS.4332", errCode)
	assert.Equal(t, "app not found. ", errMsg)

	originStr = `{"request_id": "3324ce1d8e8f22e182f3908d0e8cb32b","code": "SMN.0005","message": "Parameter: TopicUrn is invalid."}`
	errCode, errMsg = GetErrInfo(originStr)
	assert.Equal(t, "SMN.0005", errCode)
	assert.Equal(t, "Parameter: TopicUrn is invalid.", errMsg)

	originStr = `{"errorcode": ["1109"]}`
	errCode, errMsg = GetErrInfo(originStr)
	assert.Equal(t, "1109", errCode)
	assert.Equal(t, NullString, errMsg)

	originStr = `{"code": 400,"element": "Bad Request","message": "The system received a request which cannot be recognized",
             "details": {"details": "The request is invalid.","code": "ces.0011"}}`
	errCode, errMsg = GetErrInfo(originStr)
	assert.Equal(t, "ces.0011", errCode)
	assert.Equal(t, "The system received a request which cannot be recognized", errMsg)

	originStr = `{"result": null,"error": {"code": "DEV-31-50010","reason": "权限不足，请核对后再试。","url": null},"status": "error"}`
	errCode, errMsg = GetErrInfo(originStr)
	assert.Equal(t, "DEV-31-50010", errCode)
	assert.Equal(t, NullString, errMsg)

	originStr = `{"error": {"error_code": "CDN.0105","error_msg": "The acceleration domain name does not exist."}}`
	errCode, errMsg = GetErrInfo(originStr)
	assert.Equal(t, "CDN.0105", errCode)
	assert.Equal(t, "The acceleration domain name does not exist.", errMsg)

	originStr = `{"error": {"error_code": 1000,"error_msg": "The acceleration domain name does not exist."}}`
	errCode, errMsg = GetErrInfo(originStr)
	assert.Contains(t, "1000", errCode)
	assert.Equal(t, "The acceleration domain name does not exist.", errMsg)
}

func TestUnicodeToChinese(t *testing.T) {
	input := `{"ag":{
"description1":"last33\u534e\u4e3a\u4e91\u547d\u4ee4\u884c\u5de5\u5177\u670d\u52a1fd\u662f\u4e3a\u53d1\u5e03s2ud",
"description2":"\u5728api explorer\u4e0a\u7684u7262\u534e\u4e3a\u4e91\u670d\u52a1api\u63d0\u4f9b\u7684\u547d\u4ee4\u884c&\u7ba1\u7406\u5de5\u5177",
"description3":"\u53ef\u4ee5\u901a\u8fc7\u6b64\u5de5\u5177\u7ba1\u7406\u548c\u4f7f\u7528\u60a8\u7684\u5404\u7c7b?\u4e91\u670d\u52a1\u8d44\u6e90"}}`
	chinese := unicodeToChinese(input)
	exception := `{"ag":{
"description1":"last33华为云命令行工具服务fd是为发布s2ud",
"description2":"在api explorer上的u7262华为云服务api提供的命令行&管理工具",
"description3":"可以通过此工具管理和使用您的各类?云服务资源"}}`
	assert.Equal(t, exception, chinese)

	input = `{"ag":{"description1":"last33\u8001\u677ffd\u6d88\u8d39\u5417s2\ud"}}`
	chinese = unicodeToChinese(input)
	assert.Equal(t, input, chinese)
}

func TestSetFormatLang(t *testing.T) {
	setRequestHeaderByLang(LangEn)
	assert.Equal(t, RequestHeaderEn, RequestHeaderLang)
	setRequestHeaderByLang(LangCn)
	assert.Equal(t, RequestHeaderCn, RequestHeaderLang)
}

func TestIsSuccess(t *testing.T) {
	assert.False(t, IsSuccess(401))
	assert.True(t, IsSuccess(201))
}

func TestPrintJsonResult(t *testing.T) {
	jsonStr := `{"name":"test","mode":"modeTest","AK":"testAK","SK":"testSK","ST":"","xAuthToken":"","expiresAt":"","region":"","projectId":"","domainId":"","readTimeout":0,"connectTimeout":0,"retryCount":0}`
	prettied := PrettyJsonStr(jsonStr)
	except := `{
  "name": "test",
  "mode": "modeTest",
  "AK": "testAK",
  "SK": "testSK",
  "ST": "",
  "xAuthToken": "",
  "expiresAt": "",
  "region": "",
  "projectId": "",
  "domainId": "",
  "readTimeout": 0,
  "connectTimeout": 0,
  "retryCount": 0
}`
	assert.Equal(t, except, prettied)
	prettied = PrettyJsonStr("test")
	assert.Equal(t, "test", prettied)
}

func TestGetFilteredJsonResult(t *testing.T) {
	originStr := `{"name":"test","mode":"modeTest","AK":"testAK","SK":"testSK","readTimeout":0,"connectTimeout":0,"retryCount":0}`
	opi := &OutputInfo{OutputFormat: "raw", JsonFilterKey: "json-filter", FilterExpression: NullString}
	filtered, err := GetFilteredJsonResult(opi, originStr)
	assert.Equal(t, originStr, filtered)

	opi.FilterExpression = "["
	filtered, err = GetFilteredJsonResult(opi, originStr)
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, GetMessageWithTwoParam(MSG_OUTPUT_PARAM_INVAILD_ERROR, opi.JsonFilterKey, "SyntaxError: Incomplete expression"))))
	assert.Equal(t, originStr, filtered)

	opi.FilterExpression = "test"
	filtered, err = GetFilteredJsonResult(opi, originStr)
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_JSON_JMESPATH_QUERY_PRINT_ERROR, GetMessageWithTwoParam(MSG_OUTPUT_ROWS_PARAM_INCORRECT_ERROR, opi.JsonFilterKey, opi.FilterExpression))))
	assert.Equal(t, originStr, filtered)

	opi.FilterExpression = "name"
	filtered, err = GetFilteredJsonResult(opi, originStr)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "\"test\"", filtered)

	opi.FilterExpression = "length(" + AtSign + ")"
	filtered, err = GetFilteredJsonResult(opi, originStr)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "7", filtered)
}

func TestClearByteMemory(t *testing.T) {
	ClearByteMemory([]byte("test"))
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

func TestGetSupportUrl(t *testing.T) {
	assert.Contains(t, GetSupportUrl(DownloadSupport), "/qs-hcli/hcli_02_003.html")
	Station = g42Station
	assert.Contains(t, GetSupportUrl(DownloadSupport), "/hcli_02_003.html")
	Station = intlStation
	assert.Contains(t, GetSupportUrl(DownloadSupport), "/qs-hcli/hcli_02_003.html")
	Station = cnStation
	assert.Equal(t, SupportBaseUrl, GetSupportUrl(supportDocUsage(-1)))
}

func TestSetCliName(t *testing.T) {
	Station = g42Station
	SetCliName()
	assert.Equal(t, "g42", CliShortName)
	assert.Equal(t, "G42Cloud CLI", CliName)
	Station = eCloudStation
	SetCliName()
	assert.Equal(t, "ecloud", CliShortName)
	assert.Equal(t, "ECLI", CliName)
	Station = caeStation
	SetCliName()
	assert.Equal(t, "cae", CliShortName)
	assert.Equal(t, "CaeCLI", CliName)
	Station = europeStation
	SetCliName()
	assert.Equal(t, "hcloud", CliShortName)
	assert.Equal(t, "KooCLI", CliName)
	Station = intlStation
	SetCliName()
	assert.Equal(t, "hcloud", CliShortName)
	assert.Equal(t, "KooCLI", CliName)
	Station = "test"
	SetCliName()
	assert.Equal(t, "hcloud", CliShortName)
	assert.Equal(t, "KooCLI", CliName)
	Station = cnStation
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
	EqualError(t, err, fmt.Sprint(UseError, GetMessage(MSG_FILE_OVERSIZE_ERROR)))

	err = createFileForTest(testFilepath, strings.Repeat(strings.Repeat(testFilepath, maxInputCommandLen), 30))
	assert.Nil(t, err)
	testFilepath, err = CheckInputFileExtAndSize(testFilepath, MaxUploadFileSize)
	EqualError(t, err, fmt.Sprint(UseError, GetMessageWithOneParam(MSG_UPLOAD_FILE_OVERSIZED_ERROR, CliName)))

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

func buildBodyMapForTest(originBody string) (map[string]interface{}, error) {
	var dateMap interface{}
	var bodyMap map[string]interface{}
	var err error
	var ok bool
	err = ConvertStrToMap(originBody, &dateMap)
	if err != nil {
		return bodyMap, err
	}
	bodyMap, ok = dateMap.(map[string]interface{})
	if !ok {
		err = UseTagError("body is not a map")
	}
	return bodyMap, err
}

func TestGetErrCodeAndMsgFromRespBody_MultiCodesAndMsgs(t *testing.T) {
	responseBody := `{"kind": "Status","apiVersion": "v1","metadata": {},"status": "Failure","code": 400,
 "errorCode": "CCE.02400001","errorMessage": "Invalid request.","message": "Wrong cluster id","reason": "BadRequest"}`
	bodyMap, err := buildBodyMapForTest(responseBody)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	code, msg := getErrCodeAndMsgFromRespBody(bodyMap)
	assert.Equal(t, "CCE.02400001", code)
	assert.Equal(t, NullString, msg)

	responseBody = `{"errCode": "CDM.0001",
 "externalMessage": "The resource does not exist or is illegal, Please contact technical support for assistance!",
"error_code": "CDM.0001","error_msg": "The resource does not exist or is illegal, Please contact technical support for assistance!"}`
	bodyMap, err = buildBodyMapForTest(responseBody)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	code, msg = getErrCodeAndMsgFromRespBody(bodyMap)
	assert.Equal(t, "CDM.0001", code)
	assert.Equal(t, "The resource does not exist or is illegal, Please contact technical support for assistance!", msg)
}

func TestGetErrCodeAndMsgFromRespBody_LongMsg(t *testing.T) {
	responseBody := `{"error": {"code": "AS.3045","message": "[{\"id\":\"rr\",\"errorCode\":\"AS.3020\",\"detail\":\"The AS policy does not exist.\"}]"}}`
	bodyMap, err := buildBodyMapForTest(responseBody)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	code, msg := getErrCodeAndMsgFromRespBody(bodyMap)
	assert.Equal(t, "AS.3045", code)
	assert.Equal(t, "[{\"id\":\"rr\",\"errorCode\":\"AS.3020\",\"detail\":\"The AS policy does not exist.\"}]", msg)
}

func TestGetErrCodeAndMsgFromRespBody_ChineseMsg(t *testing.T) {
	responseBody := `{"error": {"code": "CH.010202","message": "添加失败"},"status": "failed"}`
	bodyMap, err := buildBodyMapForTest(responseBody)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	code, msg := getErrCodeAndMsgFromRespBody(bodyMap)
	assert.Equal(t, "CH.010202", code)
	assert.Equal(t, "添加失败", msg)
}

func TestGetErrCodeAndMsgFromRespBody_NoCode(t *testing.T) {
	responseBody := `{"NeutronError": {"message": "Rules on create_group by xxx disallowed by policy","type": "PolicyNotAuthorized","detail": ""}}`
	bodyMap, err := buildBodyMapForTest(responseBody)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	code, msg := getErrCodeAndMsgFromRespBody(bodyMap)
	assert.Equal(t, NullString, code)
	assert.Equal(t, "Rules on create_group by xxx disallowed by policy", msg)
}

func TestGetErrCodeAndMsgFromRespBody_Slice(t *testing.T) {
	responseBody := `{"errors": [{"errorCode": "SVCSTG.SWR.4010000","errorMessage": "test Error","detail": ""}]}`
	bodyMap, err := buildBodyMapForTest(responseBody)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	code, msg := getErrCodeAndMsgFromRespBody(bodyMap)
	assert.Equal(t, "SVCSTG.SWR.4010000", code)
	assert.Equal(t, "test Error", msg)

	responseBody = `[{"errors": [{"errorCode": "SVCSTG.SWR.4010000","errorMessage": "Test Error","detail": ""}]}]`
	var dateMap interface{}
	err = ConvertStrToMap(responseBody, &dateMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	bodyArray, ok := dateMap.([]interface{})
	if !ok {
		return
	}
	code, msg = getErrCodeAndMsgFromRespBody(bodyArray)
	assert.Equal(t, "SVCSTG.SWR.4010000", code)
	assert.Equal(t, "Test Error", msg)
}

func TestGetErrCodeAndMsgFromRespBody_CodeNotStandard(t *testing.T) {
	responseBody := `{"error": {"code": 404,"message": "X-Subject-Test is invalid in the request","title": "Not Found"}}`
	bodyMap, err := buildBodyMapForTest(responseBody)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	code, msg := getErrCodeAndMsgFromRespBody(bodyMap)
	assert.Equal(t, "404", code)
	assert.Equal(t, "X-Subject-Test is invalid in the request", msg)
}

func TestGetMessageWithTwoParam(t *testing.T) {
	setMessageByLang(LangEn)
	msg := GetMessageWithTwoParam(MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, "default", "test")
	assert.Equal(t, "Profile default deleted. The default profile is test.", msg)
	setMessageByLang(LangCn)
	msg = GetMessageWithTwoParam(MSG_CONFIG_SPECIFIED_PROFILE_DELETE_SUCCESS, "default", "test")
	assert.Equal(t, "删除配置项default成功,默认配置项为test", msg)
}

func TestGetLangByZone(t *testing.T) {
	assert.Equal(t, LangCn, GetLangByZone())
}

func TestSetSupportAndPrivacyStatementByLang(t *testing.T) {
	tempPrivacyStatementUrl := PrivacyStatementUrl
	tempSupportBaseUrl := SupportBaseUrl
	setSupportAndPrivacyStatementByLang(LangCn)
	SupportBaseUrl = "intl/en-us"
	PrivacyStatementUrl = "intl/en-us"
	assert.Equal(t, "intl/en-us", SupportBaseUrl)
	assert.Equal(t, "intl/en-us", PrivacyStatementUrl)

	Station = "g42"
	setSupportAndPrivacyStatementByLang(LangCn)
	assert.Equal(t, "intl/zh-cn", SupportBaseUrl)
	assert.Equal(t, "intl/zh-cn", PrivacyStatementUrl)

	SupportBaseUrl = "intl/zh-cn"
	PrivacyStatementUrl = "intl/zh-cn"
	setSupportAndPrivacyStatementByLang(LangEn)
	assert.Equal(t, "intl/en-us", SupportBaseUrl)
	assert.Equal(t, "intl/en-us", PrivacyStatementUrl)
	Station = "cn"
	PrivacyStatementUrl = tempPrivacyStatementUrl
	SupportBaseUrl = tempSupportBaseUrl
}

func TestSetMessageByLang(t *testing.T) {
	setMessageByLang(LangCn)
	assert.Equal(t, LangCn, MsgLang)
}

func TestSetLanguageVars(t *testing.T) {
	Station = "g42"
	SetLanguageVars(LangCn)
	assert.Equal(t, LangCn, MsgLang)
	assert.Contains(t, RequestHeaderLang, RequestHeaderCn)
	Station = "cn"
}
