/*
Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
*/
package util

import (
    "encoding/json"
    "github.com/stretchr/testify/assert"
    "testing"
)

var data []byte = []byte(`{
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
    ],
    "Address": {
        "City": "New York",
        "Street": "Carlton Rd"
    },
    "Citizenship": [
        "China",
        "USA",
        "Canada"
    ]
}`)
var dataArray = []byte(`["China","USA","Canada"]`)

func TestJsonObject(t *testing.T) {
    var omap interface{}
    err := json.Unmarshal(data, &omap)
    if err != nil {
        t.Fatal("Unmarshal failed.", err)
    }

    t.Log(omap)
    if !IsJsonObject(omap) {
        t.Fatal("It should be JsonObject")
    }

    Set(omap, "Address.ZipCode", "L3R 1Z5")
    Set(omap, "Address.StreetNum", 68)
    Set(omap, "Hometown", "Markham")
    t.Log(omap)

    if GetString(omap, "Hometown") != "Markham" {
        t.Fatal("Set String Failed.")
    }

    if v := GetInt(omap, "Address.StreetNum"); v != 68 {
        t.Fatal("Set/Get Int Failed.", v)
    }

}

func TestJsonArray(t *testing.T) {
    var da interface{}
    err := json.Unmarshal(dataArray, &da)
    if err != nil {
        t.Fatal("Unmarshal failed.", err)
    }

    t.Log(da)
    if IsJsonObject(da) {
        t.Fatal("It should not be JsonObject. (It should be an JsonArray.")
    }

}

func TestGetObject(t *testing.T) {
    resultMap := make(map[string]interface{})
    componentsMap := make(map[string]interface{})
    resultMap["components"] = componentsMap
    schemasMap := make(map[string]interface{})
    componentsMap["schemas"] = schemasMap
    hookCreateMap := make(map[string]interface{})
    schemasMap["HookCreate"] = hookCreateMap
    propertiesMap := make(map[string]interface{})
    hookCreateMap["properties"] = propertiesMap
    secretMap := make(map[string]interface{})
    secretMap["description"] = "无法猜测的随机字符串,用于验证接收到的payloads。"
    secretMap["type"] = "string"
    secretMap["maxLength"] = 256
    propertiesMap["secret"] = secretMap
    urlMap := make(map[string]interface{})
    propertiesMap["url"] = urlMap
    urlMap["description"] = "hook触发时的回调URL。"
    urlMap["type"] = "string"
    urlMap["maxLength"] = 512

    result := GetObject(resultMap, "components.schemas.HookCreate", ".")
    assert.NotNil(t, result)

    result = GetObject(resultMap, "components/schemas/HookCreate", "/")
    assert.NotNil(t, result)

    result = GetObject(resultMap, "components.schemas.HookCreate", ".")
    assert.NotNil(t, result)

    result = GetObject(resultMap, "components#schemas#HookCreate", "#")
    assert.NotNil(t, result)
    jsonByte, _ := json.Marshal(result)
    PrintPrettyJson(string(jsonByte))

    result = GetObject(resultMap, "components#schemas#HookCreate", ".")
    assert.Nil(t, result)

    result = GetObject(resultMap, "abc#schemas#HookCreate", ".")
    assert.Nil(t, result)

    result = GetObject(resultMap, "components.xxx.HookCreate", ".")
    assert.Nil(t, result)
}

func TestByteToObject(t *testing.T) {
    var buff []byte
    _, err := ByteToObject(buff)
    assert.NotNil(t, err)
    jsonStr := `{
    "ip_address": "",
    "aaa": "",
    "bbb": "",
    "ccc": ""
}`
    _, err = ByteToObject([]byte(jsonStr))
    assert.Nil(t, err)
}

func TestGetSliceValue(t *testing.T) {
    paramMap := []map[string]string{
        {"testA1": "aaa1", "testA2": "aaa2",},
        {"testB1": "bbb1", "testB2": "bbb2",},
        {"testC1": "ccc1", "testC2": "ccc2",},
    }
    value, err := getSliceValue(paramMap, "testA1")
    assert.Nil(t, err)
    testValue, ok := value.([]interface{})
    if ok {
        assert.Equal(t, "aaa1", testValue[0])
    }
}

func TestGetByKey(t *testing.T) {
    paramMapA := map[string]string{
        "testA1": "aaa1",
        "testA2": "aaa2",
    }
    paramMapB := map[string]string{
        "testB1": "bbb1",
        "testB2": "bbb2",
    }
    value, err := getByKey(paramMapA, "testA1")
    assert.Nil(t, err)
    assert.Equal(t, "aaa1", value)

    paramSlice := []map[string]string{paramMapA, paramMapB}
    value, err = getByKey(paramSlice, "testA1")
    assert.Nil(t, err)
    testValue, ok := value.([]interface{})
    if ok {
        assert.Equal(t, "aaa1", testValue[0])
    }
}

func TestGetByIdx(t *testing.T) {
    paramMap := []map[string]string{
        {"testA1": "aaa1", "testA2": "aaa2",},
        {"testB1": "bbb1", "testB2": "bbb2",},
        {"testC1": "ccc1", "testC2": "ccc2",},
    }
    value, err := getByIdx("paramMap", 1, nullString)
    assert.NotNil(t, err)
    assert.Nil(t, value)
    value, err = getByIdx(paramMap, 1, "testB1")
    assert.Nil(t, err)
    testValue, ok := value.(map[string]string)
    if ok {
        assert.Equal(t, "bbb1", testValue["testB1"])
    }
    value, err = getByIdx(paramMap, 0, "testA1")
    assert.Nil(t, err)
    testValue, ok = value.(map[string]string)
    if ok {
        assert.Equal(t, "aaa1", testValue["testA1"])
    }
}
