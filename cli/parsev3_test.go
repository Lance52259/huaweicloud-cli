// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "encoding/json"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/util"
    "testing"
)

func TestPrseAndReturnApiDefinitionV3(t *testing.T) {
    resultMap := make(map[string]interface{})
    pathMap := make(map[string]interface{})
    resultMap[tagPaths] = pathMap
    resultMap["version"] = "3.0.1"
    pathValue := make(map[string]interface{})
    pathMap["/v1/{project_id}/git/repos/{namespace}/{project}/hooks"] = pathValue

    methodValue := make(map[string]interface{})
    pathValue["POST"] = methodValue

    paramArr := make([]interface{}, 4)
    methodValue[tagParameters] = paramArr
    paramMap := make(map[string]interface{})
    paramMap[tagDescription] = "授权名称"
    paramMap[tagIn] = "header"
    paramMap["name"] = "X-Repo-Auth"
    paramMap[tagRequired] = true
    schemaMap := make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    paramArr[0] = paramMap

    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "租户的project ID"
    paramMap[tagIn] = "path"
    paramMap["name"] = "project_id"
    paramMap[tagRequired] = true
    schemaMap = make(map[string]interface{})
    schemaMap[tagType] = "string"
    paramMap[tagSchema] = schemaMap
    paramArr[1] = paramMap

    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "组织ID"
    paramMap[tagIn] = "path"
    paramMap["name"] = "namespace"
    paramMap[tagRequired] = true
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

    jsonByte, _ := json.Marshal(resultMap)
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Equal(t, 6, len(apiDefinition.Params))

    jsonByte, _ = json.Marshal(apiDefinition)
    util.PrintPrettyJson(string(jsonByte), nil)
}

func TestGetParamsters(t *testing.T) {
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

    jsonByte, _ := json.Marshal(resultMap)
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Equal(t, 6, len(apiDefinition.Params))

    jsonByte, _ = json.Marshal(apiDefinition)
    util.PrintPrettyJson(string(jsonByte), nil)
}

func TestGetParamstersNoParameters(t *testing.T) {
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

    jsonByte, _ := json.Marshal(resultMap)
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Equal(t, 4, len(apiDefinition.Params))

    jsonByte, _ = json.Marshal(apiDefinition)
    util.PrintPrettyJson(string(jsonByte), nil)
}

func TestGetParamstersNoParaAndBody(t *testing.T) {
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

    jsonByte, _ := json.Marshal(resultMap)
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Equal(t, 2, len(apiDefinition.Params))

    jsonByte, _ = json.Marshal(apiDefinition)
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
    jsonByte, _ := json.Marshal(resultMap)
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Equal(t, 4, len(apiDefinition.Params))

    jsonByte, _ = json.Marshal(apiDefinition)
    util.PrintPrettyJson(string(jsonByte), nil)
}

func TestGetParamstersDuplicate(t *testing.T) {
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

    // 重复参数
    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "租户的project ID-重复的"
    paramMap[tagIn] = "path"
    paramMap["name"] = "project_id"
    paramMap[tagRequired] = true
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

    jsonByte, _ := json.Marshal(resultMap)
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Equal(t, 5, len(apiDefinition.Params))

    jsonByte, _ = json.Marshal(apiDefinition)
    util.PrintPrettyJson(string(jsonByte), nil)
}
