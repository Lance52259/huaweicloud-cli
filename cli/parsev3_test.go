// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "encoding/json"
    "encoding/xml"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "testing"
)

const (
    componentsKey = "components"
    versionKey    = "version"
    versionVal    = "3.0.1"
    pathKey       = "/v1/{project_id}/git/repos/{namespace}/{project}/hooks"
)

var tempParameter1InV3 = []interface{}{
    map[string]interface{}{
        "description": "授权名称",
        "in":          "header",
        "name":        "X-Repo-Auth",
        "required":    true,
        "schema": map[string]interface{}{
            "type": "string",
        },
    },
    map[string]interface{}{
        "description": "租户的project ID",
        "in":          "path",
        "name":        "project_id",
        "required":    true,
        "schema": map[string]interface{}{
            "type": "string",
        },
    },
}

var tempParameter2InV3 = []interface{}{
    map[string]interface{}{
        "description": "仓库项目ID,如果含有“/”,需要将“/”替换为“:”。",
        "in":          "path",
        "name":        "project",
        "required":    true,
        "schema": map[string]interface{}{
            "type": "string",
        },
    },
    map[string]interface{}{
        "description": "组织ID",
        "in":          "path",
        "name":        "namespace",
        "required":    true,
        "schema": map[string]interface{}{
            "type": "string",
        },
    },
}

var tempParameter3InV3 = map[string]interface{}{
    "content": map[string]interface{}{
        "application/json": map[string]interface{}{
            "schema": map[string]interface{}{
                "$ref": "#/components/schema/HookCreate",
            },
        },
    },
}

var tempParameter4InV3 = map[string]interface{}{
    "schema": map[string]interface{}{
        "HookCreate": map[string]interface{}{
            "properties": map[string]interface{}{
                "secret": map[string]interface{}{
                    "description": "无法猜测的随机字符串,用于验证接收到的payloads。",
                    "type":        "string",
                    "maxLength":   256,
                },
                "url": map[string]interface{}{
                    "description": "hook触发时的回调URL。",
                    "type":        "string",
                    "maxLength":   512,
                },
            },
        },
    },
}

func TestParseAndReturnApiDefinitionV3(t *testing.T) {
    pathMap := make(map[string]interface{})
    resultMap := map[string]interface{}{tagPaths: pathMap, versionKey: versionVal}
    pathValue := make(map[string]interface{})
    pathMap[pathKey] = pathValue
    methodValue := make(map[string]interface{})
    pathValue[postMethod] = methodValue
    methodValue[tagParameters] = append(tempParameter1InV3, tempParameter2InV3...)
    methodValue[tagRequestBody] = tempParameter3InV3
    resultMap[componentsKey] = tempParameter4InV3

    jsonByte, err := json.Marshal(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Len(t, apiDefinition.Params, 6)

    jsonByte, err = json.Marshal(apiDefinition)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)
}

func TestGetParameters(t *testing.T) {
    resultMap := make(map[string]interface{})
    pathMap := make(map[string]interface{})
    resultMap[tagPaths] = pathMap
    resultMap[versionKey] = versionVal
    pathValue := make(map[string]interface{})
    pathMap[pathKey] = pathValue
    pathValue[tagParameters] = tempParameter1InV3
    methodValue := make(map[string]interface{})
    pathValue[postMethod] = methodValue
    methodValue[tagParameters] = tempParameter2InV3
    methodValue[tagRequestBody] = tempParameter3InV3
    resultMap[componentsKey] = tempParameter4InV3

    jsonByte, err := json.Marshal(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Len(t, apiDefinition.Params, 6)

    jsonByte, err = json.Marshal(apiDefinition)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)
}

func TestGetParametersNoParameters(t *testing.T) {
    resultMap := make(map[string]interface{})
    pathMap := make(map[string]interface{})
    resultMap[tagPaths] = pathMap
    resultMap[versionKey] = versionVal
    pathValue := make(map[string]interface{})
    pathMap[pathKey] = pathValue
    pathValue[tagParameters] = tempParameter1InV3
    methodValue := make(map[string]interface{})
    pathValue[postMethod] = methodValue
    methodValue[tagRequestBody] = tempParameter3InV3
    resultMap[componentsKey] = tempParameter4InV3
    jsonByte, err := json.Marshal(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Len(t, apiDefinition.Params, 4)

    jsonByte, err = json.Marshal(apiDefinition)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)
}

func TestGetParametersNoParaAndBody(t *testing.T) {
    pathMap := make(map[string]interface{})
    resultMap := map[string]interface{}{tagPaths: pathMap, versionKey: versionVal}
    pathValue := make(map[string]interface{})
    pathMap[pathKey] = pathValue
    pathValue[tagParameters] = tempParameter1InV3
    methodValue := make(map[string]interface{})
    pathValue[postMethod] = methodValue

    jsonByte, err := json.Marshal(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Len(t, apiDefinition.Params, 2)

    jsonByte, err = json.Marshal(apiDefinition)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)
}

func TestGetParametersNoBody(t *testing.T) {
    pathMap := make(map[string]interface{})
    resultMap := map[string]interface{}{tagPaths: pathMap, versionKey: versionVal}
    pathValue := make(map[string]interface{})
    pathMap[pathKey] = pathValue
    pathValue[tagParameters] = tempParameter1InV3
    methodValue := make(map[string]interface{})
    pathValue[postMethod] = methodValue
    methodValue[tagParameters] = tempParameter2InV3

    jsonByte, err := json.Marshal(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Len(t, apiDefinition.Params, 4)

    jsonByte, err = json.Marshal(apiDefinition)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)
}

func TestGetParametersDuplicate(t *testing.T) {
    pathMap := make(map[string]interface{})
    resultMap := map[string]interface{}{tagPaths: pathMap, versionKey: versionVal}
    pathValue := make(map[string]interface{})
    pathMap[pathKey] = pathValue
    pathValue[tagParameters] = tempParameter1InV3

    methodValue := make(map[string]interface{})
    pathValue[postMethod] = methodValue

    paramArr := tempParameter2InV3
    methodValue[tagParameters] = paramArr

    // 重复参数
    paramArr[0] = map[string]interface{}{
        "description": "租户的project ID-重复的",
        "in":          "path",
        "name":        "project_id",
        "required":    true,
        "schema": map[string]interface{}{
            "type": "string",
        },
    }
    methodValue[tagParameters] = paramArr

    methodValue[tagRequestBody] = tempParameter3InV3

    resultMap[componentsKey] = tempParameter4InV3

    jsonByte, err := json.Marshal(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Len(t, apiDefinition.Params, 5)

    jsonByte, err = json.Marshal(apiDefinition)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)
}

func TestMarshalXML(t *testing.T) {
    if done := marshalArrayTypeXml(t); done {
        return
    }

    testMap := map[string]interface{}{
        "app_name": "app",
        "autumns": []interface{}{
            "2.2", "3.9",
        },
        "calm": []interface{}{
            "false", "true", "true",
        },
        "checkpoint_type": "LAST_READ",
        "indifferent_style": []interface{}{
            "1", "2",
        }, "spring_type": []interface{}{
            "spring01", "spring02",
        },
    }
    body, err := xml.MarshalIndent(ApiRequestBodyMap(testMap), util.NullString, util.Tabs)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, body, 499)
    assert.Contains(t, string(body), `	<autumns>
		<autumns>2.2</autumns>
		<autumns>3.9</autumns>
	</autumns>`)

    newTestMap := map[string]interface{}{paramPositionBody: testMap}
    body, err = xml.MarshalIndent(ApiRequestBodyMap(newTestMap), util.NullString, util.Tabs)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, body, 535)
    assert.Contains(t, string(body), "<body>")
    assert.Contains(t, string(body), "</body>")

    marshalComplexeXml(t)
}

func marshalComplexeXml(t *testing.T) {
    testMap := map[string]interface{}{
        "app_name": "app",
        "wintertime": []interface{}{
            "2.2", "3.9",
        },
        "zest_style": []interface{}{
            "false", "true", "false",
        },
        "checkpoint_type": "LAST_READ",
        "indifferent_style": []interface{}{
            "11", "12",
        }, "springtime": []interface{}{
            "test1", "test2",
        },
        "complexItem": []interface{}{
            []interface{}{
                "我是001", "我是002",
            },
        },
        "complexMap": map[string]interface{}{
            "xiaoxixi": map[string]interface{}{
                "size":  2,
                "total": 9,
            },
        },
    }
    body, err := xml.MarshalIndent(ApiRequestBodyMap(testMap), util.NullString, util.Tabs)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, body, 794)
    assert.Contains(t, string(body), "<complexMap>")
    assert.Contains(t, string(body), "<xiaoxixi>")
}

func marshalArrayTypeXml(t *testing.T) bool {
    testItem := []interface{}{
        []interface{}{
            []interface{}{
                "ss", "bb", "rr",
            },
        },
    }
    body, err := xml.MarshalIndent(ApiRequestBodyItem(testItem), util.NullString, util.Tabs)
    assert.Nil(t, err)
    if err != nil {
        return true
    }
    except := `<ApiRequestBodyItem>
	<ApiRequestBodyItem>
		<ApiRequestBodyItem>
			<ApiRequestBodyItem>ss</ApiRequestBodyItem>
			<ApiRequestBodyItem>bb</ApiRequestBodyItem>
			<ApiRequestBodyItem>rr</ApiRequestBodyItem>
		</ApiRequestBodyItem>
	</ApiRequestBodyItem>
</ApiRequestBodyItem>`
    assert.Equal(t, except, string(body))
    return false
}

func TestGetTypeFromRef(t *testing.T) {
    paramTmp := &meta.InnerParam{
        ParamType: "string",
    }
    schemaMap := map[string]interface{}{}

    getTypeFromRef(schemaMap, paramTmp)
    assert.Equal(t, "string", paramTmp.ParamType)

    paramTmp.ParamType = util.NullString
    getTypeFromRef(schemaMap, paramTmp)
    assert.Equal(t, util.NullString, paramTmp.ParamType)

    paramTmp.ParamType = util.NullString
    schemaMap[tagRef] = "#/components/schemas/UpdateSchemaBody"
    getTypeFromRef(schemaMap, paramTmp)
    assert.Equal(t, util.NullString, paramTmp.ParamType)

    paramTmp.ParamType = "string"
    getTypeFromRef(schemaMap, paramTmp)
    assert.Equal(t, "string", paramTmp.ParamType)

    schemaMap["UpdateSchemaBody"] = map[string]interface{}{
        typeStr: "int",
    }
    getTypeFromRef(schemaMap, paramTmp)
    assert.Equal(t, "int", paramTmp.ParamType)

    paramTmp.ParamType = util.NullString
    getTypeFromRef(schemaMap, paramTmp)
    assert.Equal(t, "int", paramTmp.ParamType)
}
