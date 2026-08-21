// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package util

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var (
	jsonPrefixStr = `"Address": {"City": "New York","Street": "Carlton Rd"},"Citizenship": ["China","USA","Canada"],"Name": "Barron Trump",`
	jsonSuffixStr = `"Parents": [{"first": "Melania","last": "Trump"},{"Fist": "Donald","Last": "Trump"}]`
	jsonStr       = `{` + jsonPrefixStr + `"Age": 12,` + jsonSuffixStr + `}`
	text          = "hello world"
	path          = "test.txt"
	testPath      = "test"
)

func TestIsDigits(t *testing.T) {
	assert.True(t, IsDigits("123"))
	assert.False(t, IsDigits("s123"))
	assert.False(t, IsDigits("test"))
}

func TestIsDigit(t *testing.T) {
	var testByte byte
	assert.False(t, isDigit(testByte))
	testByte = 'a'
	assert.False(t, isDigit(testByte))
	testByte = '1'
	assert.True(t, isDigit(testByte))
}

func TestIsSelfDefHost(t *testing.T) {
	assert.False(t, IsSelfDefHost("iam.myhuaweicloud"+DotCom))
	assert.False(t, IsSelfDefHost("iam.myhwclouds"+DotCom))
	assert.False(t, IsSelfDefHost("iam.huawei"+DotCom))
	assert.True(t, IsSelfDefHost("iam"+DotCom))
	assert.True(t, IsSelfDefHost("iam"+dotCn))
	assert.False(t, IsSelfDefHost("iam.test"))
}

func TestIsElemInSliceIgnoreCase(t *testing.T) {
	param := []string{"region", "project"}
	assert.True(t, IsElemInSliceIgnoreCase("region", param))
	assert.True(t, IsElemInSliceIgnoreCase("Region", param))
	assert.False(t, IsElemInSliceIgnoreCase("create", param))
}

func TestJsonOutput(t *testing.T) {
	input := `{"test": {"description": "\u7b2c01\u4e2a\u6d4b\u8bd5de\u6570\u636e","name": "test\u503c\u5728\u6b64O"}}`
	outputStr := `{
  "test": {
    "description": "第01个测试de数据",
    "name": "test值在此O"
  }
}`
	opi := &OutputInfo{FilterExpression: NullString}
	result, err := JsonOutput(opi, input)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, outputStr, result)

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
	assert.Equal(t, NullString, write.String())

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

	str, err := ToEscapeByte(nil)
	if err != nil {
		return
	}
	result := `{"response_body":` + string(str) + `,"response_header":` + string(str) + "}"
	UnicodeAndPrintPrettyJson(write, result)
	expect = `{
  "response_body": null,
  "response_header": null
}
`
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
	err = os.WriteFile(fileName, []byte("HUA WEI CLOUD CLI"), 0600)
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

func createFileForTest(path, data string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	err = f.Chmod(0600)
	if err != nil {
		return err
	}
	_, err = f.WriteString(fmt.Sprintf("%s\n", data))
	return err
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
	assert.Equal(t, "测"+Asterisk+Asterisk+"文", AnonymizePartial([]byte("测试中文")))
}

func TestIsElemInSlice(t *testing.T) {
	regionListTemp := []string{"region01", "region02", "region03"}
	assert.True(t, IsElemInSlice("region01", regionListTemp))
	assert.False(t, IsElemInSlice("region04", regionListTemp))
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

	opi.FilterExpression = LeftBracket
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
	assert.Equal(t, `"test"`, filtered)

	opi.FilterExpression = "length(" + AtSign + ")"
	filtered, err = GetFilteredJsonResult(opi, originStr)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "7", filtered)
}

func TestClearByteMemory(t *testing.T) {
	// 验证单个切片清零
	data := []byte("sensitive-secret-data")
	originalLen := len(data)
	assert.True(t, originalLen > 0)
	ClearByteMemory(data)
	assert.Equal(t, originalLen, len(data))
	for _, b := range data {
		assert.Equal(t, byte(0), b)
	}

	// 验证多参数（变参）同时清零
	ak := []byte("access-key")
	sk := []byte("secret-key")
	akLen := len(ak)
	skLen := len(sk)
	ClearByteMemory(ak, sk)
	assert.Equal(t, akLen, len(ak))
	assert.Equal(t, skLen, len(sk))
	for _, b := range ak {
		assert.Equal(t, byte(0), b)
	}
	for _, b := range sk {
		assert.Equal(t, byte(0), b)
	}

	// 验证 nil 和空切片不 panic
	ClearByteMemory(nil)
	ClearByteMemory([]byte{})
}

func TestUnquoteValue(t *testing.T) {
	value := UnquoteValue("ss")
	assert.Equal(t, "ss", value)
	value = UnquoteValue(`"ss"`)
	assert.Equal(t, "ss", value)
	value = UnquoteValue(`"ss`)
	assert.Equal(t, `"ss`, value)
}

func TestBracketJoined(t *testing.T) {
	langListStr := BracketJoined([]string{LangCn, LangEn})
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

func TestCheckInputFileExtAndSize(t *testing.T) {
	testFilepath := "aLongFileNameForTestFileSize.txt"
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

	testFilepath = "checkInputFile.sh"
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

func TestSpinnerDuringBusy(t *testing.T) {
	sig := make(chan struct{})
	defer close(sig)
	go SpinnerDuringBusy(sig, GetMessage(MSG_OFFLINE_META_PACKAGE_DECOMPRESS_TIPS))
	time.Sleep(3 * time.Second)
	sig <- struct{}{}
	assert.True(t, true)
}

func TestGetLangFormHeaderLang(t *testing.T) {
	RequestHeaderLang = RequestHeaderEn
	result := GetLangFormHeaderLang()
	assert.Equal(t, LangEn, result)
	RequestHeaderLang = RequestHeaderCn
	result = GetLangFormHeaderLang()
	assert.Equal(t, LangCn, result)
}
