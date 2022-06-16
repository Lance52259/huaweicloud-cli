// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
    "github.com/stretchr/testify/assert"
    "testing"
)

func TestGetObject(t *testing.T) {
    urlMap := map[string]interface{}{
        "description": "hook触发时的回调URL。",
        "type":        "string",
        "maxLength":   512,
    }
    secretMap := map[string]interface{}{
        "description": "无法猜测的随机字符串,用于验证接收到的payloads。",
        "type":        "string",
        "maxLength":   256,
    }
    propertiesMap := map[string]interface{}{
        "secret": secretMap,
        "url":    urlMap,
    }
    resultMap := make(map[string]interface{})
    componentsMap := make(map[string]interface{})
    resultMap["components"] = componentsMap
    schemasMap := make(map[string]interface{})
    componentsMap["schemas"] = schemasMap
    hookCreateMap := make(map[string]interface{})
    schemasMap["HookCreate"] = hookCreateMap
    hookCreateMap["properties"] = propertiesMap

    result := GetObject(resultMap, "components.schemas.HookCreate", Separator)
    assert.NotNil(t, result)

    result = GetObject(resultMap, "components/schemas/HookCreate", RefSeparator)
    assert.NotNil(t, result)

    result = GetObject(resultMap, "components.schemas.HookCreate", Separator)
    assert.NotNil(t, result)

    result = GetObject(resultMap, "components#schemas#HookCreate", "#")
    assert.NotNil(t, result)
    jsonByte, err := ToEscapeByte(result)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    FormatPrintJsonResult(string(jsonByte), nil)

    result = GetObject(resultMap, "components#schemas#HookCreate", Separator)
    assert.Nil(t, result)

    result = GetObject(resultMap, "abc#schemas#HookCreate", Separator)
    assert.Nil(t, result)

    result = GetObject(resultMap, "components.xxx.HookCreate", Separator)
    assert.Nil(t, result)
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
    assert.True(t, ok)
    if ok {
        assert.True(t, len(testValue) > 0)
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
    assert.True(t, ok)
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
    value, err := getByIdx("paramMap", 1)
    assert.NotNil(t, err)
    assert.Nil(t, value)
    value, err = getByIdx(paramMap, 1)
    assert.Nil(t, err)
    testValue, ok := value.(map[string]string)
    assert.True(t, ok)
    if ok {
        assert.Equal(t, "bbb1", testValue["testB1"])
    }
    value, err = getByIdx(paramMap, 4)
    assert.NotNil(t, err)
    assert.Nil(t, value)

    value, err = getByIdx(paramMap, 0)
    assert.Nil(t, err)
    testValue, ok = value.(map[string]string)
    assert.True(t, ok)
    if ok {
        assert.Equal(t, "aaa1", testValue["testA1"])
    }
    value, err = getByIdx(paramMap, -1)
    assert.Nil(t, err)
    testValue, ok = value.(map[string]string)
    assert.True(t, ok)
    if ok {
        assert.Equal(t, "ccc1", testValue["testC1"])
    }
    value, err = getByIdx(paramMap, -4)
    assert.NotNil(t, err)
    assert.Nil(t, value)
}

func TestGetString(t *testing.T) {
    var param JsonData
    res := GetString(param, "vpcs")
    assert.Empty(t, res)
    param = map[string]interface{}{
        "count": 3,
        "vpcs": []interface{}{
            map[string]interface{}{
                "id":     "002d3ba2-xxxx-xxxx-xxxx-9391b3040e11",
                "name":   "vpc_1",
                "status": "ACTIVE",
            },
            map[string]interface{}{
                "id":     "069a2c22-xxxx-xxxx-xxxx-7e670effef0c",
                "name":   "vpc_2",
                "status": "STOP",
            },
            map[string]interface{}{
                "id":     "10c50137-xxxx-xxxx-xxxx-b5347ce78f2f",
                "name":   "vpc_20210818092140",
                "status": "STOP",
            },
        },
    }
    res = GetString(param, "vpcs[1].name")
    assert.Equal(t, "vpc_2", res)

    res = GetString(param, "count")
    assert.Equal(t, "3", res)
}
