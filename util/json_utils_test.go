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
