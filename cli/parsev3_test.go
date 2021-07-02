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
        "description": "租户的project ID in parameter",
        "in":          "header",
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
    resultMap := map[string]interface{}{
        tagPaths: map[string]interface{}{
            pathKey: map[string]interface{}{
                postMethod: map[string]interface{}{
                    tagParameters:  append(tempParameter1InV3, tempParameter2InV3...),
                    tagRequestBody: tempParameter3InV3,
                },
            },
        },
        versionKey:    versionVal,
        componentsKey: tempParameter4InV3,
    }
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
    if err == nil {
        util.PrintPrettyJson(string(jsonByte), nil)
    }

}

func TestGetParameters(t *testing.T) {
    resultMap := map[string]interface{}{
        tagPaths: map[string]interface{}{
            pathKey: map[string]interface{}{
                tagParameters: tempParameter1InV3,
                postMethod: map[string]interface{}{
                    tagParameters:  tempParameter2InV3,
                    tagRequestBody: tempParameter3InV3,
                },
            },
        },
        versionKey:    versionVal,
        componentsKey: tempParameter4InV3,
    }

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
    resultMap := map[string]interface{}{
        tagPaths: map[string]interface{}{
            pathKey: map[string]interface{}{
                tagParameters: tempParameter1InV3,
                postMethod: map[string]interface{}{
                    tagRequestBody: tempParameter3InV3,
                },
            },
        },
        versionKey:    versionVal,
        componentsKey: tempParameter4InV3,
    }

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
    resultMap := map[string]interface{}{
        tagPaths: map[string]interface{}{
            pathKey: map[string]interface{}{
                tagParameters: tempParameter1InV3,
                postMethod:    make(map[string]interface{}),
            },
        },
        versionKey: versionVal,
    }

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
    resultMap := map[string]interface{}{
        tagPaths: map[string]interface{}{
            pathKey: map[string]interface{}{
                tagParameters: tempParameter1InV3,
                postMethod: map[string]interface{}{
                    tagParameters: tempParameter2InV3,
                },
            },
        },
        versionKey: versionVal,
    }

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
    paramArr := []interface{}{
        map[string]interface{}{
            "description": "租户的project ID-重复的",
            "in":          "path",
            "name":        "project_id",
            "required":    true,
            "schema": map[string]interface{}{
                "type": "string",
            },
        },
    }
    resultMap := map[string]interface{}{
        tagPaths: map[string]interface{}{
            pathKey: map[string]interface{}{
                tagParameters: tempParameter1InV3,
                postMethod: map[string]interface{}{
                    tagParameters:  paramArr,
                    tagRequestBody: tempParameter3InV3,
                },
            },
        },
        componentsKey: tempParameter4InV3,
        versionKey:    versionVal,
    }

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
    // path下的参数与method下的参数同名时(未考虑参数所处位置)，method下的参数优先级高
    assert.Equal(t, "租户的project ID-重复的", apiDefinition.Params[1].Usage)

    jsonByte, err = json.Marshal(apiDefinition)
    assert.Nil(t, err)
    if err == nil {
        util.PrintPrettyJson(string(jsonByte), nil)
    }
}

func TestMarshalXML(t *testing.T) {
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
    if err == nil {
        assert.Len(t, body, 535)
        assert.Contains(t, string(body), "<body>")
        assert.Contains(t, string(body), "</body>")
    }
}

func TestMarshalIndentComplex(t *testing.T) {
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
            "app_num": map[string]interface{}{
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
    assert.Len(t, body, 792)
    assert.Contains(t, string(body), "<complexMap>")
    assert.Contains(t, string(body), "<app_num>")
}

func TestMarshalIndentArray(t *testing.T) {
    testItem := []interface{}{
        []interface{}{
            []interface{}{
                "ss", "bb", "rr",
            },
        },
    }
    body, err := xml.MarshalIndent(ApiRequestBodyItem(testItem), util.NullString, util.Tabs)
    assert.Nil(t, err)
    if err == nil {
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
    }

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
