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
        resultMap[TAG_PATHS] = pathMap
        resultMap["version"] = "3.0.1"
        pathValue := make(map[string]interface{})
        pathMap["/v1/{project_id}/git/repos/{namespace}/{project}/hooks"] = pathValue

        methodValue := make(map[string]interface{})
        pathValue["POST"] = methodValue

        paramArr := make([]interface{}, 4)
        methodValue[TAG_PARAMETERS] = paramArr
        paramMap := make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "授权名称"
        paramMap[TAG_IN] = "header"
        paramMap["name"] = "X-Repo-Auth"
        paramMap[TAG_REQUIRED] = true
        schemaMap := make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        paramArr[0] = paramMap

        paramMap = make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "租户的project ID"
        paramMap[TAG_IN] = "path"
        paramMap["name"] = "project_id"
        paramMap[TAG_REQUIRED] = true
        schemaMap = make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        paramArr[1] = paramMap

        paramMap = make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "组织ID"
        paramMap[TAG_IN] = "path"
        paramMap["name"] = "namespace"
        paramMap[TAG_REQUIRED] = true
        schemaMap = make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        paramArr[2] = paramMap

        paramMap = make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "仓库项目ID,如果含有“/”,需要将“/”替换为“:”。"
        paramMap[TAG_IN] = "path"
        paramMap["name"] = "project"
        paramMap[TAG_REQUIRED] = true
        schemaMap = make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        paramArr[3] = paramMap

        requestBodyMap := make(map[string]interface{})
        methodValue[TAG_REQUESTBODY] = requestBodyMap
        contentMap := make(map[string]interface{})
        requestBodyMap[TAG_CONTENT] = contentMap
        applicationMap := make(map[string]interface{})
        contentMap[TAG_APPLICATION_JSON] = applicationMap
        schemaMap = make(map[string]interface{})
        applicationMap[TAG_SCHEMA] = schemaMap
        schemaMap[TAG_REF] = "#/components/schemas/HookCreate"

        componentsMap := make(map[string]interface{})
        resultMap["components"] = componentsMap
        schemasMap := make(map[string]interface{})
        componentsMap["schemas"] = schemasMap
        hookCreateMap := make(map[string]interface{})
        schemasMap["HookCreate"] = hookCreateMap
        propertiesMap := make(map[string]interface{})
        hookCreateMap[TAG_PROPERTIES]=propertiesMap
        secretMap := make(map[string]interface{})
        secretMap[TAG_DESCRIPTION] = "无法猜测的随机字符串,用于验证接收到的payloads。"
        secretMap[TAG_TYPE] = "string"
        secretMap["maxLength"] = 256
        propertiesMap["secret"] = secretMap
        urlMap := make(map[string]interface{})
        propertiesMap["url"] = urlMap
        urlMap[TAG_DESCRIPTION] = "hook触发时的回调URL。"
        urlMap[TAG_TYPE] = "string"
        urlMap["maxLength"] = 512

        jsonByte, _ := json.Marshal(resultMap)
        util.PrintPrettyJson(string(jsonByte))

        apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
        assert.Nil(t, err)
        assert.NotNil(t, apiDefinition)
        assert.Equal(t, 6,len(apiDefinition.Params))

        jsonByte, _ = json.Marshal(apiDefinition)
        util.PrintPrettyJson(string(jsonByte))
}

func TestGetParamsters(t *testing.T) {
        resultMap := make(map[string]interface{})
        pathMap := make(map[string]interface{})
        resultMap[TAG_PATHS] = pathMap
        resultMap["version"] = "3.0.1"
        pathValue := make(map[string]interface{})
        pathMap["/v1/{project_id}/git/repos/{namespace}/{project}/hooks"] = pathValue

        comParamArr := make([]interface{}, 2)
        pathValue[TAG_PARAMETERS] = comParamArr
        paramMap := make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "授权名称"
        paramMap[TAG_IN] = "header"
        paramMap["name"] = "X-Repo-Auth"
        paramMap[TAG_REQUIRED] = true
        schemaMap := make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        comParamArr[0] = paramMap

        paramMap = make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "租户的project ID"
        paramMap[TAG_IN] = "path"
        paramMap["name"] = "project_id"
        paramMap[TAG_REQUIRED] = true
        schemaMap = make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        comParamArr[1] = paramMap

        methodValue := make(map[string]interface{})
        pathValue["POST"] = methodValue

        paramArr := make([]interface{}, 2)
        methodValue[TAG_PARAMETERS] = paramArr

        paramMap = make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "组织ID"
        paramMap[TAG_IN] = "path"
        paramMap["name"] = "namespace"
        paramMap[TAG_REQUIRED] = true
        schemaMap = make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        paramArr[0] = paramMap

        paramMap = make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "仓库项目ID,如果含有“/”,需要将“/”替换为“:”。"
        paramMap[TAG_IN] = "path"
        paramMap["name"] = "project"
        paramMap[TAG_REQUIRED] = true
        schemaMap = make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        paramArr[1] = paramMap

        requestBodyMap := make(map[string]interface{})
        methodValue[TAG_REQUESTBODY] = requestBodyMap
        contentMap := make(map[string]interface{})
        requestBodyMap[TAG_CONTENT] = contentMap
        applicationMap := make(map[string]interface{})
        contentMap[TAG_APPLICATION_JSON] = applicationMap
        schemaMap = make(map[string]interface{})
        applicationMap[TAG_SCHEMA] = schemaMap
        schemaMap[TAG_REF] = "#/components/schemas/HookCreate"

        componentsMap := make(map[string]interface{})
        resultMap["components"] = componentsMap
        schemasMap := make(map[string]interface{})
        componentsMap["schemas"] = schemasMap
        hookCreateMap := make(map[string]interface{})
        schemasMap["HookCreate"] = hookCreateMap
        propertiesMap := make(map[string]interface{})
        hookCreateMap[TAG_PROPERTIES]=propertiesMap
        secretMap := make(map[string]interface{})
        secretMap[TAG_DESCRIPTION] = "无法猜测的随机字符串,用于验证接收到的payloads。"
        secretMap[TAG_TYPE] = "string"
        secretMap["maxLength"] = 256
        propertiesMap["secret"] = secretMap
        urlMap := make(map[string]interface{})
        propertiesMap["url"] = urlMap
        urlMap[TAG_DESCRIPTION] = "hook触发时的回调URL。"
        urlMap[TAG_TYPE] = "string"
        urlMap["maxLength"] = 512

        jsonByte, _ := json.Marshal(resultMap)
        util.PrintPrettyJson(string(jsonByte))

        apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
        assert.Nil(t, err)
        assert.NotNil(t, apiDefinition)
        assert.Equal(t, 6,len(apiDefinition.Params))

        jsonByte, _ = json.Marshal(apiDefinition)
        util.PrintPrettyJson(string(jsonByte))
}

func TestGetParamstersNoParameters(t *testing.T) {
        resultMap := make(map[string]interface{})
        pathMap := make(map[string]interface{})
        resultMap[TAG_PATHS] = pathMap
        resultMap["version"] = "3.0.1"
        pathValue := make(map[string]interface{})
        pathMap["/v1/{project_id}/git/repos/{namespace}/{project}/hooks"] = pathValue

        comParamArr := make([]interface{}, 2)
        pathValue[TAG_PARAMETERS] = comParamArr
        paramMap := make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "授权名称"
        paramMap[TAG_IN] = "header"
        paramMap["name"] = "X-Repo-Auth"
        paramMap[TAG_REQUIRED] = true
        schemaMap := make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        comParamArr[0] = paramMap

        paramMap = make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "租户的project ID"
        paramMap[TAG_IN] = "path"
        paramMap["name"] = "project_id"
        paramMap[TAG_REQUIRED] = true
        schemaMap = make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        comParamArr[1] = paramMap

        methodValue := make(map[string]interface{})
        pathValue["POST"] = methodValue

        requestBodyMap := make(map[string]interface{})
        methodValue[TAG_REQUESTBODY] = requestBodyMap
        contentMap := make(map[string]interface{})
        requestBodyMap[TAG_CONTENT] = contentMap
        applicationMap := make(map[string]interface{})
        contentMap[TAG_APPLICATION_JSON] = applicationMap
        schemaMap = make(map[string]interface{})
        applicationMap[TAG_SCHEMA] = schemaMap
        schemaMap[TAG_REF] = "#/components/schemas/HookCreate"

        componentsMap := make(map[string]interface{})
        resultMap["components"] = componentsMap
        schemasMap := make(map[string]interface{})
        componentsMap["schemas"] = schemasMap
        hookCreateMap := make(map[string]interface{})
        schemasMap["HookCreate"] = hookCreateMap
        propertiesMap := make(map[string]interface{})
        hookCreateMap[TAG_PROPERTIES]=propertiesMap
        secretMap := make(map[string]interface{})
        secretMap[TAG_DESCRIPTION] = "无法猜测的随机字符串,用于验证接收到的payloads。"
        secretMap[TAG_TYPE] = "string"
        secretMap["maxLength"] = 256
        propertiesMap["secret"] = secretMap
        urlMap := make(map[string]interface{})
        propertiesMap["url"] = urlMap
        urlMap[TAG_DESCRIPTION] = "hook触发时的回调URL。"
        urlMap[TAG_TYPE] = "string"
        urlMap["maxLength"] = 512

        jsonByte, _ := json.Marshal(resultMap)
        util.PrintPrettyJson(string(jsonByte))

        apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
        assert.Nil(t, err)
        assert.NotNil(t, apiDefinition)
        assert.Equal(t, 4,len(apiDefinition.Params))

        jsonByte, _ = json.Marshal(apiDefinition)
        util.PrintPrettyJson(string(jsonByte))
}

func TestGetParamstersNoParaAndBody(t *testing.T) {
        resultMap := make(map[string]interface{})
        pathMap := make(map[string]interface{})
        resultMap[TAG_PATHS] = pathMap
        resultMap["version"] = "3.0.1"
        pathValue := make(map[string]interface{})
        pathMap["/v1/{project_id}/git/repos/{namespace}/{project}/hooks"] = pathValue

        comParamArr := make([]interface{}, 2)
        pathValue[TAG_PARAMETERS] = comParamArr
        paramMap := make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "授权名称"
        paramMap[TAG_IN] = "header"
        paramMap["name"] = "X-Repo-Auth"
        paramMap[TAG_REQUIRED] = true
        schemaMap := make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        comParamArr[0] = paramMap

        paramMap = make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "租户的project ID"
        paramMap[TAG_IN] = "path"
        paramMap["name"] = "project_id"
        paramMap[TAG_REQUIRED] = true
        schemaMap = make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        comParamArr[1] = paramMap

        methodValue := make(map[string]interface{})
        pathValue["POST"] = methodValue

        jsonByte, _ := json.Marshal(resultMap)
        util.PrintPrettyJson(string(jsonByte))

        apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
        assert.Nil(t, err)
        assert.NotNil(t, apiDefinition)
        assert.Equal(t, 2,len(apiDefinition.Params))

        jsonByte, _ = json.Marshal(apiDefinition)
        util.PrintPrettyJson(string(jsonByte))
}

func TestGetParamstersNoBody(t *testing.T) {
        resultMap := make(map[string]interface{})
        pathMap := make(map[string]interface{})
        resultMap[TAG_PATHS] = pathMap
        resultMap["version"] = "3.0.1"
        pathValue := make(map[string]interface{})
        pathMap["/v1/{project_id}/git/repos/{namespace}/{project}/hooks"] = pathValue

        comParamArr := make([]interface{}, 2)
        pathValue[TAG_PARAMETERS] = comParamArr
        paramMap := make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "授权名称"
        paramMap[TAG_IN] = "header"
        paramMap["name"] = "X-Repo-Auth"
        paramMap[TAG_REQUIRED] = true
        schemaMap := make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        comParamArr[0] = paramMap

        paramMap = make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "租户的project ID"
        paramMap[TAG_IN] = "path"
        paramMap["name"] = "project_id"
        paramMap[TAG_REQUIRED] = true
        schemaMap = make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        comParamArr[1] = paramMap

        methodValue := make(map[string]interface{})
        pathValue["POST"] = methodValue

        paramArr := make([]interface{}, 2)
        methodValue[TAG_PARAMETERS] = paramArr

        paramMap = make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "组织ID"
        paramMap[TAG_IN] = "path"
        paramMap["name"] = "namespace"
        paramMap[TAG_REQUIRED] = true
        schemaMap = make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        paramArr[0] = paramMap

        paramMap = make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "仓库项目ID,如果含有“/”,需要将“/”替换为“:”。"
        paramMap[TAG_IN] = "path"
        paramMap["name"] = "project"
        paramMap[TAG_REQUIRED] = true
        schemaMap = make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        paramArr[1] = paramMap
        jsonByte, _ := json.Marshal(resultMap)
        util.PrintPrettyJson(string(jsonByte))

        apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
        assert.Nil(t, err)
        assert.NotNil(t, apiDefinition)
        assert.Equal(t, 4,len(apiDefinition.Params))

        jsonByte, _ = json.Marshal(apiDefinition)
        util.PrintPrettyJson(string(jsonByte))
}

func TestGetParamstersDuplicate(t *testing.T) {
        resultMap := make(map[string]interface{})
        pathMap := make(map[string]interface{})
        resultMap[TAG_PATHS] = pathMap
        resultMap["version"] = "3.0.1"
        pathValue := make(map[string]interface{})
        pathMap["/v1/{project_id}/git/repos/{namespace}/{project}/hooks"] = pathValue

        comParamArr := make([]interface{}, 2)
        pathValue[TAG_PARAMETERS] = comParamArr
        paramMap := make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "授权名称"
        paramMap[TAG_IN] = "header"
        paramMap["name"] = "X-Repo-Auth"
        paramMap[TAG_REQUIRED] = true
        schemaMap := make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        comParamArr[0] = paramMap

        paramMap = make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "租户的project ID"
        paramMap[TAG_IN] = "path"
        paramMap["name"] = "project_id"
        paramMap[TAG_REQUIRED] = true
        schemaMap = make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        comParamArr[1] = paramMap

        methodValue := make(map[string]interface{})
        pathValue["POST"] = methodValue

        paramArr := make([]interface{}, 2)
        methodValue[TAG_PARAMETERS] = paramArr

        paramMap = make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "组织ID"
        paramMap[TAG_IN] = "path"
        paramMap["name"] = "namespace"
        paramMap[TAG_REQUIRED] = true
        schemaMap = make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        paramArr[0] = paramMap

        paramMap = make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "仓库项目ID,如果含有“/”,需要将“/”替换为“:”。"
        paramMap[TAG_IN] = "path"
        paramMap["name"] = "project"
        paramMap[TAG_REQUIRED] = true
        schemaMap = make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        paramArr[1] = paramMap

        //重复参数
        paramMap = make(map[string]interface{})
        paramMap[TAG_DESCRIPTION] = "租户的project ID-重复的"
        paramMap[TAG_IN] = "path"
        paramMap["name"] = "project_id"
        paramMap[TAG_REQUIRED] = true
        schemaMap = make(map[string]interface{})
        schemaMap[TAG_TYPE] = "string"
        paramMap[TAG_SCHEMA] = schemaMap
        paramArr[1] = paramMap


        requestBodyMap := make(map[string]interface{})
        methodValue[TAG_REQUESTBODY] = requestBodyMap
        contentMap := make(map[string]interface{})
        requestBodyMap[TAG_CONTENT] = contentMap
        applicationMap := make(map[string]interface{})
        contentMap[TAG_APPLICATION_JSON] = applicationMap
        schemaMap = make(map[string]interface{})
        applicationMap[TAG_SCHEMA] = schemaMap
        schemaMap[TAG_REF] = "#/components/schemas/HookCreate"

        componentsMap := make(map[string]interface{})
        resultMap["components"] = componentsMap
        schemasMap := make(map[string]interface{})
        componentsMap["schemas"] = schemasMap
        hookCreateMap := make(map[string]interface{})
        schemasMap["HookCreate"] = hookCreateMap
        propertiesMap := make(map[string]interface{})
        hookCreateMap[TAG_PROPERTIES]=propertiesMap
        secretMap := make(map[string]interface{})
        secretMap[TAG_DESCRIPTION] = "无法猜测的随机字符串,用于验证接收到的payloads。"
        secretMap[TAG_TYPE] = "string"
        secretMap["maxLength"] = 256
        propertiesMap["secret"] = secretMap
        urlMap := make(map[string]interface{})
        propertiesMap["url"] = urlMap
        urlMap[TAG_DESCRIPTION] = "hook触发时的回调URL。"
        urlMap[TAG_TYPE] = "string"
        urlMap["maxLength"] = 512

        jsonByte, _ := json.Marshal(resultMap)
        util.PrintPrettyJson(string(jsonByte))

        apiDefinition, err := parseAndReturnApiDefinitionV3(resultMap)
        assert.Nil(t, err)
        assert.NotNil(t, apiDefinition)
        assert.Equal(t, 5,len(apiDefinition.Params))

        jsonByte, _ = json.Marshal(apiDefinition)
        util.PrintPrettyJson(string(jsonByte))
}
