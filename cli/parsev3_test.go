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

func TestParseAndReturnApiDefinitionV3(t *testing.T) {
    pathMap := make(map[string]interface{})
    resultMap := map[string]interface{}{tagPaths: pathMap, "version": "3.0.1"}
    pathValue := make(map[string]interface{})
    pathMap["/v1/{project_id}/git/repos/{namespace}/{project}/hooks"] = pathValue

    methodValue := make(map[string]interface{})
    pathValue["POST"] = methodValue

    paramArr := make([]interface{}, 4)
    methodValue[tagParameters] = paramArr
    paramMap := map[string]interface{}{tagDescription: "授权名称", tagIn: "header", "name": "X-Repo-Auth", tagRequired: true}
    schemaMap := make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    paramArr[0] = paramMap

    paramMap = map[string]interface{}{tagDescription: "租户的project ID", tagIn: "path", "name": "project_id", tagRequired: true}
    schemaMap = make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    paramArr[1] = paramMap

    paramMap = map[string]interface{}{tagDescription: "组织ID", tagIn: "path", "name": "namespace", tagRequired: true}
    schemaMap = make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    paramArr[2] = paramMap

    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "仓库项目ID,如果含有“/”,需要将“/”替换为“:”。"
    paramMap[tagIn] = "path"
    paramMap["name"] = "project"
    paramMap[tagRequired] = true
    schemaMap = make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    paramArr[3] = paramMap

    requestBodyMap := make(map[string]interface{})
    methodValue[tagRequestBody] = requestBodyMap
    contentMap := make(map[string]interface{})
    requestBodyMap[tagContent] = contentMap
    applicationMap := make(map[string]interface{})
    contentMap[tagApplicationJson] = applicationMap
    schemaMap = make(map[string]interface{})
    applicationMap[tagSchema] = schemaMap
    schemaMap[tagRef] = "#/components/schemas/HookCreate"

    componentsMap := make(map[string]interface{})
    resultMap["components"] = componentsMap
    schemasMap := make(map[string]interface{})
    componentsMap["schemas"] = schemasMap
    hookCreateMap := make(map[string]interface{})
    schemasMap["HookCreate"] = hookCreateMap
    propertiesMap := make(map[string]interface{})
    hookCreateMap[tagProperties] = propertiesMap
    secretMap := make(map[string]interface{})
    secretMap[tagDescription] = "无法猜测的随机字符串,用于验证接收到的payloads。"
    secretMap[tagType] = "string"
    secretMap["maxLength"] = 256
    propertiesMap["secret"] = secretMap
    urlMap := make(map[string]interface{})
    propertiesMap["url"] = urlMap
    urlMap[tagDescription] = "hook触发时的回调URL。"
    urlMap[tagType] = "string"
    urlMap["maxLength"] = 512

    jsonByte, err := json.Marshal(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Equal(t, 6, len(apiDefinition.Params))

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
    resultMap["version"] = "3.0.1"
    pathValue := make(map[string]interface{})
    pathMap["/v1/{project_id}/git/repos/{namespace}/{project}/hooks"] = pathValue

    comParamArr := make([]interface{}, 2)
    pathValue[tagParameters] = comParamArr
    paramMap := map[string]interface{}{tagDescription: "授权名称", tagIn: "header", "name": "X-Repo-Auth", tagRequired: true}
    schemaMap := make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    comParamArr[0] = paramMap

    paramMap = map[string]interface{}{tagDescription: "租户的project ID", tagIn: "path", "name": "project_id", tagRequired: true}
    schemaMap = make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    comParamArr[1] = paramMap

    methodValue := make(map[string]interface{})
    pathValue["POST"] = methodValue

    paramArr := make([]interface{}, 2)
    methodValue[tagParameters] = paramArr

    paramMap = map[string]interface{}{tagDescription: "组织ID", tagIn: "path", "name": "namespace", tagRequired: true}
    schemaMap = make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    paramArr[0] = paramMap

    paramMap = map[string]interface{}{tagDescription: "仓库项目ID,如果含有“/”,需要将“/”替换为“:”。", tagIn: "path", "name": "project", tagRequired: true}
    schemaMap = make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    paramArr[1] = paramMap

    requestBodyMap := make(map[string]interface{})
    methodValue[tagRequestBody] = requestBodyMap
    contentMap := make(map[string]interface{})
    requestBodyMap[tagContent] = contentMap
    applicationMap := make(map[string]interface{})
    contentMap[tagApplicationJson] = applicationMap
    schemaMap = make(map[string]interface{})
    applicationMap[tagSchema] = schemaMap
    schemaMap[tagRef] = "#/components/schemas/HookCreate"

    componentsMap := make(map[string]interface{})
    resultMap["components"] = componentsMap
    schemasMap := make(map[string]interface{})
    componentsMap["schemas"] = schemasMap
    hookCreateMap := make(map[string]interface{})
    schemasMap["HookCreate"] = hookCreateMap
    propertiesMap := make(map[string]interface{})
    hookCreateMap[tagProperties] = propertiesMap
    secretMap := make(map[string]interface{})
    secretMap[tagDescription] = "无法猜测的随机字符串,用于验证接收到的payloads。"
    secretMap[tagType] = "string"
    secretMap["maxLength"] = 256
    propertiesMap["secret"] = secretMap
    urlMap := make(map[string]interface{})
    propertiesMap["url"] = urlMap
    urlMap[tagDescription] = "hook触发时的回调URL。"
    urlMap[tagType] = "string"
    urlMap["maxLength"] = 512

    jsonByte, err := json.Marshal(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Equal(t, 6, len(apiDefinition.Params))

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
    resultMap["version"] = "3.0.1"
    pathValue := make(map[string]interface{})
    pathMap["/v1/{project_id}/git/repos/{namespace}/{project}/hooks"] = pathValue

    comParamArr := make([]interface{}, 2)
    pathValue[tagParameters] = comParamArr
    paramMap := make(map[string]interface{})
    paramMap[tagDescription] = "授权名称"
    paramMap[tagIn] = "header"
    paramMap["name"] = "X-Repo-Auth"
    paramMap[tagRequired] = true
    schemaMap := make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    comParamArr[0] = paramMap

    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "租户的project ID"
    paramMap[tagIn] = "path"
    paramMap["name"] = "project_id"
    paramMap[tagRequired] = true
    schemaMap = make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    comParamArr[1] = paramMap

    methodValue := make(map[string]interface{})
    pathValue["POST"] = methodValue

    requestBodyMap := make(map[string]interface{})
    methodValue[tagRequestBody] = requestBodyMap
    contentMap := make(map[string]interface{})
    requestBodyMap[tagContent] = contentMap
    applicationMap := make(map[string]interface{})
    contentMap[tagApplicationJson] = applicationMap
    schemaMap = make(map[string]interface{})
    applicationMap[tagSchema] = schemaMap
    schemaMap[tagRef] = "#/components/schemas/HookCreate"

    componentsMap := make(map[string]interface{})
    resultMap["components"] = componentsMap
    schemasMap := make(map[string]interface{})
    componentsMap["schemas"] = schemasMap
    hookCreateMap := make(map[string]interface{})
    schemasMap["HookCreate"] = hookCreateMap
    propertiesMap := make(map[string]interface{})
    hookCreateMap[tagProperties] = propertiesMap
    secretMap := make(map[string]interface{})
    secretMap[tagDescription] = "无法猜测的随机字符串,用于验证接收到的payloads。"
    secretMap[tagType] = "string"
    secretMap["maxLength"] = 256
    propertiesMap["secret"] = secretMap
    urlMap := make(map[string]interface{})
    propertiesMap["url"] = urlMap
    urlMap[tagDescription] = "hook触发时的回调URL。"
    urlMap[tagType] = "string"
    urlMap["maxLength"] = 512

    jsonByte, err := json.Marshal(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Equal(t, 4, len(apiDefinition.Params))

    jsonByte, err = json.Marshal(apiDefinition)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)
}

func TestGetParametersNoParaAndBody(t *testing.T) {
    resultMap := make(map[string]interface{})
    pathMap := make(map[string]interface{})
    resultMap[tagPaths] = pathMap
    resultMap["version"] = "3.0.1"
    pathValue := make(map[string]interface{})
    pathMap["/v1/{project_id}/git/repos/{namespace}/{project}/hooks"] = pathValue

    comParamArr := make([]interface{}, 2)
    pathValue[tagParameters] = comParamArr
    paramMap := make(map[string]interface{})
    paramMap[tagDescription] = "授权名称"
    paramMap[tagIn] = "header"
    paramMap["name"] = "X-Repo-Auth"
    paramMap[tagRequired] = true
    schemaMap := make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    comParamArr[0] = paramMap

    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "租户的project ID"
    paramMap[tagIn] = "path"
    paramMap["name"] = "project_id"
    paramMap[tagRequired] = true
    schemaMap = make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    comParamArr[1] = paramMap

    methodValue := make(map[string]interface{})
    pathValue["POST"] = methodValue

    jsonByte, err := json.Marshal(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Equal(t, 2, len(apiDefinition.Params))

    jsonByte, err = json.Marshal(apiDefinition)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)
}

func TestGetParamstersNoBody(t *testing.T) {
    resultMap := make(map[string]interface{})
    pathMap := make(map[string]interface{})
    resultMap[tagPaths] = pathMap
    resultMap["version"] = "3.0.1"
    pathValue := make(map[string]interface{})
    pathMap["/v1/{project_id}/git/repos/{namespace}/{project}/hooks"] = pathValue

    comParamArr := make([]interface{}, 2)
    pathValue[tagParameters] = comParamArr
    paramMap := make(map[string]interface{})
    paramMap[tagDescription] = "授权名称"
    paramMap[tagIn] = "header"
    paramMap["name"] = "X-Repo-Auth"
    paramMap[tagRequired] = true
    schemaMap := make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    comParamArr[0] = paramMap

    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "租户的project ID"
    paramMap[tagIn] = "path"
    paramMap["name"] = "project_id"
    paramMap[tagRequired] = true
    schemaMap = make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    comParamArr[1] = paramMap

    methodValue := make(map[string]interface{})
    pathValue["POST"] = methodValue

    paramArr := make([]interface{}, 2)
    methodValue[tagParameters] = paramArr

    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "组织ID"
    paramMap[tagIn] = "path"
    paramMap["name"] = "namespace"
    paramMap[tagRequired] = true
    schemaMap = make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    paramArr[0] = paramMap

    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "仓库项目ID,如果含有“/”,需要将“/”替换为“:”。"
    paramMap[tagIn] = "path"
    paramMap["name"] = "project"
    paramMap[tagRequired] = true
    schemaMap = make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    paramArr[1] = paramMap
    jsonByte, err := json.Marshal(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Equal(t, 4, len(apiDefinition.Params))

    jsonByte, err = json.Marshal(apiDefinition)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)
}

func TestGetParametersDuplicate(t *testing.T) {
    resultMap := make(map[string]interface{})
    pathMap := make(map[string]interface{})
    resultMap[tagPaths] = pathMap
    resultMap["version"] = "3.0.1"
    pathValue := make(map[string]interface{})
    pathMap["/v1/{project_id}/git/repos/{namespace}/{project}/hooks"] = pathValue

    comParamArr := make([]interface{}, 2)
    pathValue[tagParameters] = comParamArr
    paramMap := map[string]interface{}{tagDescription: "授权名称", tagIn: "header", "name": "X-Repo-Auth", tagRequired: true}
    schemaMap := make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    comParamArr[0] = paramMap

    paramMap = map[string]interface{}{tagDescription: "租户的project ID", tagIn: "path", "name": "project_id", tagRequired: true}
    schemaMap = make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    comParamArr[1] = paramMap

    methodValue := make(map[string]interface{})
    pathValue["POST"] = methodValue

    paramArr := make([]interface{}, 2)
    methodValue[tagParameters] = paramArr

    paramMap = map[string]interface{}{tagDescription: "组织ID", tagIn: "path", "name": "namespace", tagRequired: true}
    schemaMap = make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    paramArr[0] = paramMap

    paramMap = map[string]interface{}{tagDescription: "仓库项目ID,如果含有“/”,需要将“/”替换为“:”。", tagIn: "path", "name": "project", tagRequired: true}
    schemaMap = make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    paramArr[1] = paramMap

    // 重复参数
    paramMap = map[string]interface{}{tagDescription: "租户的project ID-重复的", tagIn: "path", "name": "project_id", tagRequired: true}
    schemaMap = make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    paramArr[1] = paramMap

    requestBodyMap := make(map[string]interface{})
    methodValue[tagRequestBody] = requestBodyMap
    contentMap := make(map[string]interface{})
    requestBodyMap[tagContent] = contentMap
    applicationMap := make(map[string]interface{})
    contentMap[tagApplicationJson] = applicationMap
    schemaMap = make(map[string]interface{})
    applicationMap[tagSchema] = schemaMap
    schemaMap[tagRef] = "#/components/schemas/HookCreate"

    componentsMap := make(map[string]interface{})
    resultMap["components"] = componentsMap
    schemasMap := make(map[string]interface{})
    componentsMap["schemas"] = schemasMap
    hookCreateMap := make(map[string]interface{})
    schemasMap["HookCreate"] = hookCreateMap
    propertiesMap := make(map[string]interface{})
    hookCreateMap[tagProperties] = propertiesMap
    secretMap := map[string]interface{}{tagDescription: "无法猜测的随机字符串,用于验证接收到的payloads。", tagType: "string", "maxLength": 256}
    propertiesMap["secret"] = secretMap
    urlMap := make(map[string]interface{})
    propertiesMap["url"] = urlMap
    urlMap[tagDescription] = "hook触发时的回调URL。"
    urlMap[tagType] = "string"
    urlMap["maxLength"] = 512

    jsonByte, err := json.Marshal(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Equal(t, 5, len(apiDefinition.Params))

    jsonByte, err = json.Marshal(apiDefinition)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)
}

func TestMarshalXML(t *testing.T) {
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
        return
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
    body, err = xml.MarshalIndent(ApiRequestBodyMap(testMap), util.NullString, util.Tabs)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, 499, len(string(body)))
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
    assert.Equal(t, 535, len(string(body)))
    assert.Contains(t, string(body), "<body>")
    assert.Contains(t, string(body), "</body>")

    testMap = map[string]interface{}{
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
    body, err = xml.MarshalIndent(ApiRequestBodyMap(testMap), util.NullString, util.Tabs)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, 794, len(string(body)))
    assert.Contains(t, string(body), "<complexMap>")
    assert.Contains(t, string(body), "<xiaoxixi>")
}

func TestGetTypeFromRefV3(t *testing.T) {
    paramTmp := &meta.InnerParam{
        ParamType: "string",
    }
    schemaMap := map[string]interface{}{}

    getTypeFromRefV3(schemaMap, paramTmp, util.NullString)
    assert.Equal(t, "string", paramTmp.ParamType)

    paramTmp.ParamType = util.NullString
    getTypeFromRefV3(schemaMap, paramTmp, util.NullString)
    assert.Equal(t, util.NullString, paramTmp.ParamType)

    getTypeFromRefV3(schemaMap, paramTmp, "string")
    assert.Equal(t, "string", paramTmp.ParamType)

    paramTmp.ParamType = util.NullString
    schemaMap[tagRef] = "#/components/schemas/UpdateSchemaBody"
    getTypeFromRefV3(schemaMap, paramTmp, util.NullString)
    assert.Equal(t, util.NullString, paramTmp.ParamType)

    paramTmp.ParamType = "string"
    getTypeFromRefV3(schemaMap, paramTmp, util.NullString)
    assert.Equal(t, "string", paramTmp.ParamType)

    schemaMap["UpdateSchemaBody"] = map[string]interface{}{
        typeStr: "int",
    }
    paramTmp.ParamType = "string"
    getTypeFromRefV3(schemaMap, paramTmp, util.NullString)
    assert.Equal(t, "int", paramTmp.ParamType)

    delete(schemaMap, "UpdateSchemaBody")
    paramTmp.ParamType = "string"
    getTypeFromRefV3(schemaMap, paramTmp, "float")
    assert.Equal(t, "string", paramTmp.ParamType)

    paramTmp.ParamType = util.NullString
    getTypeFromRefV3(schemaMap, paramTmp, "float")
    assert.Equal(t, "float", paramTmp.ParamType)
}
