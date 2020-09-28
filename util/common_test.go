/*
Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
*/
package util

import (
    "encoding/json"
    "fmt"
    "github.com/stretchr/testify/assert"
    "io/ioutil"
    "os"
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

    str5 := nullString
    count = GetChineseWordCount(str5)
    assert.Equal(t, 0, count)
}

func TestRender(t *testing.T) {

    srcTemplate := "my name is {{name}}, form {{city}}"
    ctx := make(map[string]string, 2)
    ctx["name"] = "kangkang"
    ctx["city"] = "beijing"
    dstSrc := Render(srcTemplate, ctx)
    assert.Equal(t, "my name is kangkang, form beijing", dstSrc)
}

var jsonStr = `{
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
    "Age": 12,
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
}`

var jsonEmptyStr = `{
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
    "Age": "",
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
}`

var jsonFullStr = `{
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
}`

func TestJsonOperator(t *testing.T) {

    jsonMap := make(map[string]interface{})
    err := ConvertStrToMap(jsonStr, &jsonMap)
    assert.Nil(t, err)

    mapStr, err := ConvertMapToJsonStr(jsonMap)
    assert.Nil(t, err)

    PrintPrettyJson(mapStr)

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

type Movie struct {
    Title  string
    Year   int  `json:"released"`
    Color  bool `json:"color,omitempty"`
    Actors []string
}

func TestReadJsonFile(t *testing.T) {
    var movies = Movie{Title: "Casabanca", Year: 1942, Color: false,
        Actors: []string{"Humphrey Bogart", "Ingrid Bergman"}}

    configBytes, err := json.MarshalIndent(movies, nullString, "\t")

    assert.Nil(t, err)

    path := "test.json"
    err = ioutil.WriteFile(path, configBytes, 0600)
    assert.Nil(t, err)

    jsonMap, err := ReadJsonFile(path)
    assert.Nil(t, err)
    assert.NotNil(t, jsonMap)

    for k, v := range jsonMap {
        fmt.Printf("%s -> %s\n", k, v)
    }

    _ = os.Remove(path)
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

    textByte, err := ReadFileWithLock(path)
    assert.Nil(t, err)
    assert.Equal(t, "hello world", string(textByte))

    _ = os.Remove(path)
}

func TestWriteFileWithLock(t *testing.T) {
    text := "hello world"
    path := "test.txt"
    err := ioutil.WriteFile(path, []byte(text), 0600)
    assert.Nil(t, err)

    err = WriteFileWithLock(path, []byte("hello cli"))
    assert.Nil(t, err)

    textByte, err := ioutil.ReadFile(path)
    assert.Nil(t, err)
    assert.Equal(t, "hello cli", string(textByte))

    _ = os.Remove(path)
}

func TestIsContainParam(t *testing.T) {
    operation := "region"
    param := []string{"region", "project"}
    result := IsContainParam(operation, param)
    assert.True(t, result)

    operation = "create"
    result = IsContainParam(operation, param)
    assert.False(t, result)
}

func TestIsParameterMatchAlias(t *testing.T) {
    param := "paths.key1.key2.operationId"
    alias := "paths.{*}.{*}.operationId"
    valid := IsParameterMatchAlias(param, alias)
    assert.True(t, valid)

    param = "paths.key1.key2.operationId"
    alias = "paths.{*}.operationId.{*}"
    valid = IsParameterMatchAlias(param, alias)
    assert.False(t, valid)

    param = "paths.key1.operationId"
    alias = "paths.{*}.{*}.operationId"
    valid = IsParameterMatchAlias(param, alias)
    assert.False(t, valid)

    param = "paths.key1.name.operationId.1"
    alias = "paths.{*}.{*}.operationId.[N]"
    valid = IsParameterMatchAlias(param, alias)
    assert.True(t, valid)
}

func TestIsContainAndIndex(t *testing.T) {
    operation := "region"
    param := []string{"region", "project"}
    result, index := IsContainAndIndex(operation, param)
    assert.True(t, result)
    assert.Equal(t, 0, index)

    operation = "create"
    result, index = IsContainAndIndex(operation, param)
    assert.False(t, result)
    assert.Equal(t, -1, index)
}

func TestReplaceUnicode(t *testing.T) {
    input := `{
    "test": {
        "description": "laster\u5927\u53d1fd\u6253\u94b1sd",
        "name": "\u5927哈哈\u53d1fd\u6253\u94b1100"
    }
}`
    output := `{"test":{"description":"laster大发fd打钱sd","name":"大哈哈发fd打钱100"}}`
    unicodeStr := replaceUnicode(input)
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
    PrintPrettyJson(input)
    assert.True(t, true)
}

func TestDesensitized(t *testing.T) {
    s := "123"
    expected := "***"
    result := Desensitized(s)
    assert.Equal(t, expected, result)

    s = "12345"
    expected = "****5"
    result = Desensitized(s)
    assert.Equal(t, expected, result)

    s = "123456"
    expected = "1****6"
    result = Desensitized(s)
    assert.Equal(t, expected, result)
}

func TestRemovePath(t *testing.T) {
    testPath := "test"

    if err := os.Mkdir(testPath, 0777); err == nil {

        _, err = os.Stat(testPath)
        if err == nil {
            assert.False(t, os.IsNotExist(err))
        }

        RemovePath(testPath)
        _, err = os.Stat(testPath)
        if err != nil {
            assert.True(t, os.IsNotExist(err))
        }

    }

}

func TestRenamePath(t *testing.T) {
    testPath := "test"
    newTestPath := "newTest"

    if err := os.Mkdir(testPath, 0777); err == nil {
        _, err = os.Stat(testPath)
        assert.False(t, os.IsNotExist(err))
        _, err = os.Stat(newTestPath)
        assert.True(t, os.IsNotExist(err))
        RenamePath(testPath, newTestPath)
        _, err = os.Stat(testPath)
        if err != nil {
            assert.True(t, os.IsNotExist(err))
        }
        _, err = os.Stat(newTestPath)
        if err == nil {
            assert.False(t, os.IsNotExist(err))
        }
        RemovePath(newTestPath)

    }
}

func TestCheckUpdateFileSize(t *testing.T) {
    fileName := "Test.json"
    fileContent := "HUA WEI CLOUD CLI"
    bodyByte := []byte(fileContent)
    filePath, err := os.Getwd()
    if err == nil {
        err = ioutil.WriteFile(filePath+string(os.PathSeparator)+fileName, bodyByte, 0600)
        if err == nil {
            err = CheckUpdateFileSize(filePath+string(os.PathSeparator)+fileName, "--objectName")
            assert.Nil(t, err)
        }
        _ = os.Remove(filePath + string(os.PathSeparator) + fileName)
    }
}

func TestIsHelp(t *testing.T) {
    serviceCmd := []string{
        "hcloud",
        "HWCloudCliTest",
        "AddResource",
    }
    isHelp := IsHelp(serviceCmd)
    assert.False(t, isHelp)

    serviceCmd = []string{
        "hcloud",
        "--help",
    }
    isHelp = IsHelp(serviceCmd)
    assert.True(t, isHelp)

    serviceCmd = []string{
        "hcloud",
    }
    isHelp = IsHelp(serviceCmd)
    assert.False(t, isHelp)

}
