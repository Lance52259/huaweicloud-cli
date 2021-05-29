// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "bytes"
    "encoding/json"
    "fmt"
    "github.com/c-bata/go-prompt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net/http"
    "testing"
)

func TestGetServiceName(t *testing.T) {
    serviceName := "HWCloudCliTest"
    result := getServiceName(serviceName)
    assert.Equal(t, serviceName, result)

    serviceName = "X X"
    result = getServiceName(serviceName)
    assert.Equal(t, "X%20X", result)
}

func TestParseRegionList(t *testing.T) {
    var regionListStr = `{
        "regions": [
            {
                "name": "cn-south-1",
                "name_cn": "华南-广州",
                "region_id": "cn-south-1",
                "projects": null
            },
            {
                "name": "cn-north-4",
                "name_cn": "华北-北京四",
                "region_id": "cn-north-4",
                "projects": {
                    "project_id": "08d5d156b900f38a2f5cc0027f65952b",
                    "name": "cn-north-4",
                    "sub_projects": []
                }
            }
        ],
        "count": 2
    }`
    regionList, err := parseRegionList([]byte(regionListStr))
    assert.Nil(t, err)
    assert.True(t, len(regionList) > 0)
    if err != nil || len(regionList) == 0 {
        return
    }
    assert.Equal(t, "cn-south-1", regionList[0])
}

func TestParseAndReturnApiDefinition(t *testing.T) {
    resultMap := make(map[string]interface{})

    _, err := parseAndReturnApiDefinitionV2(resultMap)
    assert.NotNil(t, err)

    pathMap := make(map[string]interface{})
    resultMap[tagPaths] = pathMap
    _, err = parseAndReturnApiDefinitionV2(resultMap)
    assert.NotNil(t, err)

    pathValue := make(map[string]interface{})
    pathKey := "/v1.1/{project_id}/cloudservers"
    pathMap[pathKey] = pathValue
    _, err = parseAndReturnApiDefinitionV2(resultMap)
    assert.NotNil(t, err)

    methodMap := make(map[string]interface{})
    pathValue[postMethod] = methodMap
    apiDef, err := parseAndReturnApiDefinitionV2(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "/v1.1/{{project_id}}/cloudservers", apiDef.Request.Path)
    assert.Equal(t, postMethod, apiDef.Request.Method)
}

func TestGetParamArrayValue(t *testing.T) {
    var apiDef meta.ApiDefinition
    dataMap := make(map[string]interface{})

    _, err := getParamObject(dataMap, &apiDef)
    assert.NotNil(t, err)

    pathsMap := make(map[string]interface{})
    dataMap[tagPaths] = pathsMap

    pathValue := make(map[string]interface{})
    pathKey := "/v1.1/{project_id}/cloudservers"
    pathsMap[pathKey] = pathValue
    _, err = getParamObject(dataMap, &apiDef)
    assert.NotNil(t, err)

    pathValue[postMethod] = nil
    dataMap[tagBasePath] = "/test"
    apiDef.Request.Path = util.NullString
    _, err = getParamObject(dataMap, &apiDef)
    assert.NotNil(t, err)
    assert.Equal(t, "/test"+pathKey, apiDef.Request.Path)

    // no param array
    methodMap := make(map[string]interface{})
    pathValue[postMethod] = methodMap
    paramArrValue, err := getParamObject(dataMap, &apiDef)
    assert.Nil(t, err)
    assert.Equal(t, postMethod, apiDef.Request.Method)
    assert.Nil(t, paramArrValue)

    // param array
    paramArr := make([]interface{}, 1)
    methodMap[tagParameters] = paramArr
    paramMap := make(map[string]interface{})
    paramArr[0] = paramMap
    paramMap[tagName] = "test"
    paramMap[tagIn] = tagBody
    paramArrValue, err = getParamObject(dataMap, &apiDef)
    assert.Nil(t, err)
    assert.NotNil(t, paramArrValue)
}

func TestReplaceParamArrayReference(t *testing.T) {

    resultMap := make(map[string]interface{})
    pathMap := make(map[string]interface{})
    resultMap[tagPaths] = pathMap

    pathValue := make(map[string]interface{})
    pathMap["/v1.1/{project_id}/cloudservers"] = pathValue

    methodValue := make(map[string]interface{})
    pathValue[postMethod] = methodValue

    replaceParamArrayReference(nil)

    paramArr := make([]interface{}, 1)

    methodValue[tagParameters] = paramArr
    paramMap := make(map[string]interface{})
    paramMap[tagDescription] = "this is project_id description"
    paramMap[tagIn] = "path"
    paramMap[tagName] = "project_id"
    paramMap[tagRequired] = true
    paramMap[tagType] = "string"
    paramArr[0] = paramMap

    replaceParamArrayReference(paramArr)
}

func TestReplaceParamReference(t *testing.T) {
    resultMap := make(map[string]interface{})
    pathMap := make(map[string]interface{})
    resultMap[tagPaths] = pathMap

    pathValue := make(map[string]interface{})
    pathMap["/v1.1/{project_id}/cloudservers"] = pathValue

    methodValue := make(map[string]interface{})
    pathValue[postMethod] = methodValue

    paramArr := make([]interface{}, 2)
    methodValue[tagParameters] = paramArr
    paramMap := make(map[string]interface{})
    paramMap[tagDescription] = "this is project_id description"
    paramMap[tagIn] = "path"
    paramMap[tagName] = "project_id"
    paramMap[tagRequired] = true
    paramMap[tagType] = "string"
    paramArr[0] = paramMap

    replaceParamReference(paramMap)

    bodyParamMap := make(map[string]interface{})
    bodyParamMap[tagDescription] = "This is a auto create Body Object"
    bodyParamMap[tagIn] = "body"
    bodyParamMap[tagName] = "CreateServersReq"
    bodyParamMap[tagRequired] = true
    refMap := make(map[string]interface{})
    refMap[tagRef] = "#/definitions/CreateServersReq"
    bodyParamMap[tagSchema] = refMap

    paramArr[1] = bodyParamMap

    definitionsMap := make(map[string]interface{})
    resultMap["definitions"] = definitionsMap
    createServersReq := make(map[string]interface{})
    definitionsMap["CreateServersReq"] = createServersReq
    serverMap := make(map[string]interface{})
    createServersReq["properties"] = serverMap
    createServersReq[tagRequired] = "server"

    serverValue := make(map[string]interface{})
    serverMap["server"] = serverValue
    serverValue[tagRef] = "#/definitions/CreatePrePaidServersBody"

    prePaidServerBody := make(map[string]interface{})
    definitionsMap["CreatePrePaidServersBody"] = prePaidServerBody
    propertiesMap := make(map[string]interface{})
    prePaidServerBody["properties"] = propertiesMap
    prePaidServerBody[tagRequired] = []string{"availability_zone"}

    adminPassMap := make(map[string]interface{})
    adminPassMap[tagDescription] = "adminPass description"
    adminPassMap[maxLength] = 26
    adminPassMap[minLength] = 8
    adminPassMap[tagType] = "string"
    propertiesMap["adminPass"] = adminPassMap
    zoneMap := make(map[string]interface{})
    zoneMap[tagDescription] = "availability_zone description"
    zoneMap[tagType] = "string"
    propertiesMap["availability_zone"] = zoneMap

    jsonByte, err := json.Marshal(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)

    replaceParamReference(bodyParamMap)

    jsonByte, err = json.Marshal(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)
}

func TestSetApiDefinitionRequest(t *testing.T) {
    bodyMap := make(map[string]interface{})
    var apiDef meta.ApiDefinition

    apiDef.Request.Path = "/v1.1/{project_id}/cloudservers"
    setApiDefinitionRequest(bodyMap, &apiDef)
    assert.Equal(t, "/v1.1/{{project_id}}/cloudservers", apiDef.Request.Path)
    assert.Equal(t, "https", apiDef.Request.Scheme)

    testMap := make(map[string]interface{})
    testMap["test"] = "testValue"
    bodyMap[paramPositionBody] = testMap
    apiDef.Request.Path = "/v1.1/{project_id}/cloudservers"
    setApiDefinitionRequest(bodyMap, &apiDef)
    assert.Equal(t, "/v1.1/{{project_id}}/cloudservers", apiDef.Request.Path)
    assert.Equal(t, "https", apiDef.Request.Scheme)
}

func TestParseServices(t *testing.T) {
    resultMap := make(map[string]interface{})
    serviceList := make([]interface{}, 2)
    resultMap["products"] = serviceList
    cliTestMap := make(map[string]interface{})
    cliTestMap[tagName] = "xxx"
    cliTestMap["productshort"] = "HWCloudCliTest"
    cliTestMap["is_global"] = false
    cliTestMap["has_data"] = true
    serviceList[0] = cliTestMap
    cliTestMap = make(map[string]interface{})
    cliTestMap[tagName] = "yyy"
    cliTestMap["productshort"] = "IMS"
    cliTestMap["is_global"] = true
    cliTestMap["has_data"] = true
    serviceList[1] = cliTestMap

    expect := []meta.ServiceDefinition{
        {Service: prompt.Suggest{Text: "HWCloudCliTest", Description: "xxx"}, Category: "", IsGlobal: false},
        {Service: prompt.Suggest{Text: "IMS", Description: "yyy"}, Category: "", IsGlobal: true},
    }
    result := parseServices(resultMap)
    assert.ElementsMatch(t, expect, result)

    expect = []meta.ServiceDefinition{
        {Service: prompt.Suggest{Text: "IMS", Description: "yyy"}, Category: "test", IsGlobal: true},
        {Service: prompt.Suggest{Text: "HWCloudCliTest", Description: "xxx"}, Category: "test", IsGlobal: false},
    }
    resultMap["name"] = "test"
    result = parseServices(resultMap)
    assert.ElementsMatch(t, expect, result)
}

func TestGetKeyFromMap(t *testing.T) {
    tmpMap := make(map[string]interface{})

    _, err := getKeyFromMap(tmpMap)
    assert.NotNil(t, err)

    tmpMap["key1"] = "value1"
    result, err := getKeyFromMap(tmpMap)
    assert.Nil(t, err)
    assert.Equal(t, "key1", result)

    tmpMap["key2"] = "value2"
    _, err = getKeyFromMap(tmpMap)
    assert.NotNil(t, err)
}

func TestGetOperationObject(t *testing.T) {
    resultMap := make(map[string]interface{})
    pathMap := make(map[string]interface{})
    resultMap[tagPaths] = pathMap

    pathValue := make(map[string]interface{})
    pathMap["/v1.1/{project_id}/cloudservers"] = pathValue

    expect := make(map[string]interface{})
    expect["operationId"] = "CreateServers"
    pathValue[postMethod] = expect

    var apiDef meta.ApiDefinition
    methodValue, err := getOperationObject(resultMap, pathValue, &apiDef)
    assert.Nil(t, err)
    assert.Equal(t, expect, methodValue)
    delete(pathValue, postMethod)

    definitionsMap := make(map[string]interface{})
    resultMap["definitions"] = definitionsMap
    expect = make(map[string]interface{})
    expect["operationId"] = "CreateServers"
    definitionsMap[postMethod] = expect
    pathValue[tagRef] = "#/definitions/POST"

    methodValue, err = getOperationObject(resultMap, pathValue, &apiDef)
    assert.Nil(t, err)
    assert.Equal(t, expect, methodValue)
}

func TestParseQueryItem(t *testing.T) {
    paramMap := make(map[string]interface{})
    paramMap[tagIn] = "query"
    paramMap[tagName] = "job_type"
    paramMap[tagType] = "array"
    paramMap[tagRequired] = true
    itemsMap := make(map[string]interface{})
    paramMap[tagItems] = itemsMap
    itemsMap[config.DefaultProfile] = "unavailable"
    itemsMap[tagType] = "string"
    itemsMap[minLength] = float64(0)
    itemsMap[maxLength] = float64(63)

    var inParam meta.InnerParam
    inParam.ParamName = "job_type"
    inParam.Position = "query"
    inParam.Usage = "this is job_type description"
    inParam.ParamType = "object"
    inParam.Required = true

    var outParamsArr []meta.InnerParam
    err := parseQueryItem(paramMap, inParam, &outParamsArr)
    assert.Nil(t, err)
    expect := []meta.InnerParam{{ParamName: "job_type.[N]", Position: paramPositionQuery, Default: "unavailable", MinLength: 0, MaxLength: 63, Required: true,
        ParamType: "array<string>", Usage: "this is job_type description"}}
    assert.Equal(t, expect, outParamsArr)

    itemsMap = make(map[string]interface{})
    paramMap[tagItems] = itemsMap
    itemsMap[config.DefaultProfile] = "unavailable"
    itemsMap[tagType] = "float"
    itemsMap[minimum] = float64(0)
    itemsMap[maximum] = float64(63)
    err = parseQueryItem(paramMap, inParam, &outParamsArr)
    assert.Nil(t, err)
    expect = []meta.InnerParam{{ParamName: "job_type.[N]", Position: paramPositionQuery, Default: "unavailable", Minimum: 0, Maximum: 63, Required: true,
        ParamType: "array<float>", Usage: "this is job_type description"}}
    assert.Equal(t, expect, outParamsArr)
}

func TestSetSingleLevelParamValue(t *testing.T) {
    paramMap := make(map[string]interface{})
    paramMap[tagIn] = "query"
    paramMap[tagName] = "job_type"
    paramMap[tagType] = "array"
    paramMap[tagRequired] = true
    paramMap[tagDescription] = "this is job_type description"
    itemsMap := make(map[string]interface{})
    paramMap[tagItems] = itemsMap
    itemsMap[config.DefaultProfile] = "unavailable"
    itemsMap[tagType] = "string"
    itemsMap[minLength] = float64(0)
    itemsMap[maxLength] = float64(63)

    var outParamsArr []meta.InnerParam
    err := setSingleLevelParamValue(paramMap, &outParamsArr, false)
    assert.Nil(t, err)
    expect := []meta.InnerParam{{ParamName: "job_type.[N]", Position: paramPositionQuery, Default: "unavailable", MinLength: 0, MaxLength: 63, Required: true,
        ParamType: "array<string>", Usage: "this is job_type description", CollectionFormat: "csv", Explode: false}}
    assert.Equal(t, expect, outParamsArr)
}

func TestGetParamtersV2(t *testing.T) {
    resultMap := make(map[string]interface{})
    pathMap := make(map[string]interface{})
    resultMap[tagPaths] = pathMap
    resultMap[versionOperate] = "2.0.1"
    pathValue := make(map[string]interface{})
    pathMap["/v2.1/{project_id}/servers/{server_id}/action"] = pathValue

    comParamArr := make([]interface{}, 2)
    pathValue[tagParameters] = comParamArr
    paramMap := make(map[string]interface{})
    paramMap[tagDescription] = "项目ID"
    paramMap[tagIn] = "path"
    paramMap[tagName] = "project_id"
    paramMap[tagRequired] = true
    paramMap[tagType] = "string"
    comParamArr[0] = paramMap

    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "弹性云服务器ID"
    paramMap[tagIn] = "path"
    paramMap[tagName] = "server_id"
    paramMap[tagRequired] = true
    paramMap[tagType] = "string"
    comParamArr[1] = paramMap

    methodValue := make(map[string]interface{})
    pathValue[postMethod] = methodValue

    paramArr := make([]interface{}, 2)
    methodValue[tagParameters] = paramArr

    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "用户Token"
    paramMap[tagIn] = "header"
    paramMap[tagName] = "X-Auth-Token"
    paramMap[tagRequired] = true
    paramMap[tagType] = "string"
    paramArr[0] = paramMap

    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "This is a auto create Body Object"
    paramMap[tagIn] = "body"
    paramMap[tagName] = "NovaAddSecurityGroupReq"
    paramMap[tagRequired] = true
    schemaMap := make(map[string]interface{})
    schemaMap[tagRef] = "#/definitions/NovaAddSecurityGroupReq"
    paramMap[tagSchema] = schemaMap
    paramArr[1] = paramMap

    definitionsMap := make(map[string]interface{})
    resultMap["definitions"] = definitionsMap
    novaAddSecurityGroupReq := make(map[string]interface{})
    definitionsMap["NovaAddSecurityGroupReq"] = novaAddSecurityGroupReq
    propertiesMap := make(map[string]interface{})
    novaAddSecurityGroupReq[tagProperties] = propertiesMap
    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "安全组名称"
    paramMap[tagName] = "project_id"
    paramMap[tagType] = "string"
    propertiesMap[tagName] = paramMap

    jsonByte, err := json.Marshal(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV2(resultMap)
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

func TestGetParamtersNoParaV2(t *testing.T) {
    resultMap := make(map[string]interface{})
    pathMap := make(map[string]interface{})
    resultMap[tagPaths] = pathMap
    resultMap[versionOperate] = "2.0.1"
    pathValue := make(map[string]interface{})
    pathMap["/v2.1/{project_id}/servers/{server_id}/action"] = pathValue

    comParamArr := make([]interface{}, 2)
    pathValue[tagParameters] = comParamArr
    paramMap := make(map[string]interface{})
    paramMap[tagDescription] = "项目ID"
    paramMap[tagIn] = "path"
    paramMap[tagName] = "project_id"
    paramMap[tagRequired] = true
    paramMap[tagType] = "string"
    comParamArr[0] = paramMap

    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "弹性云服务器ID"
    paramMap[tagIn] = "path"
    paramMap[tagName] = "server_id"
    paramMap[tagRequired] = true
    paramMap[tagType] = "string"
    comParamArr[1] = paramMap

    methodValue := make(map[string]interface{})
    pathValue[postMethod] = methodValue

    jsonByte, err := json.Marshal(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV2(resultMap)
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

func TestGetParametersDuplicateV2(t *testing.T) {
    resultMap := make(map[string]interface{})
    pathMap := make(map[string]interface{})
    resultMap[tagPaths] = pathMap
    resultMap[versionOperate] = "2.0.1"
    pathValue := make(map[string]interface{})
    pathMap["/v2.1/{project_id}/servers/{server_id}/action"] = pathValue

    comParamArr := make([]interface{}, 3)
    pathValue[tagParameters] = comParamArr
    paramMap := make(map[string]interface{})
    paramMap[tagDescription] = "项目ID"
    paramMap[tagIn] = "path"
    paramMap[tagName] = "project_id"
    paramMap[tagRequired] = true
    paramMap[tagType] = "string"
    comParamArr[0] = paramMap

    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "弹性云服务器ID"
    paramMap[tagIn] = "path"
    paramMap[tagName] = "server_id"
    paramMap[tagRequired] = true
    paramMap[tagType] = "string"
    comParamArr[1] = paramMap

    // 重复参数
    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "用户Token"
    paramMap[tagIn] = "header"
    paramMap[tagName] = "X-Auth-Token"
    paramMap[tagRequired] = true
    paramMap[tagType] = "string"
    comParamArr[2] = paramMap

    methodValue := make(map[string]interface{})
    pathValue[postMethod] = methodValue

    paramArr := make([]interface{}, 2)
    methodValue[tagParameters] = paramArr

    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "用户Token"
    paramMap[tagIn] = "header"
    paramMap[tagName] = "X-Auth-Token"
    paramMap[tagRequired] = true
    paramMap[tagType] = "string"
    paramArr[0] = paramMap

    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "This is a auto create Body Object"
    paramMap[tagIn] = "body"
    paramMap[tagName] = "NovaAddSecurityGroupReq"
    paramMap[tagRequired] = true
    schemaMap := make(map[string]interface{})
    schemaMap[tagRef] = "#/definitions/NovaAddSecurityGroupReq"
    paramMap[tagSchema] = schemaMap
    paramArr[1] = paramMap

    definitionsMap := make(map[string]interface{})
    resultMap["definitions"] = definitionsMap
    novaAddSecurityGroupReq := make(map[string]interface{})
    definitionsMap["NovaAddSecurityGroupReq"] = novaAddSecurityGroupReq
    propertiesMap := make(map[string]interface{})
    novaAddSecurityGroupReq[tagProperties] = propertiesMap
    paramMap = make(map[string]interface{})
    paramMap[tagDescription] = "安全组名称"
    paramMap[tagName] = "project_id"
    paramMap[tagType] = "string"
    propertiesMap[tagName] = paramMap

    jsonByte, err := json.Marshal(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV2(resultMap)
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

func TestParseOperations(t *testing.T) {
    operationList := &meta.OperationList{ApiList: make(map[string]meta.OperationDefinition)}
    InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    url := config.ApiListUrl + "?productshort=" + getServiceName("HWCloudCliTest") + "&is_cli_used=true&offset=0&limit=100"
    request, err := http.NewRequest("GET", url, bytes.NewBuffer([]byte("")))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    response, err := sendRequest(request, -1)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    apiCount, err := parseOperations(response, operationList)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.True(t, apiCount > 0)
    assert.True(t, len(operationList.ApiList) > 0)
}

func TestParseApiArr(t *testing.T) {
    operationList := &meta.OperationList{ApiList: make(map[string]meta.OperationDefinition)}
    InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    services, _, err := getAllService(false)
    assert.NotNil(t, services)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    url := config.ApiListUrl + "?productshort=" + getServiceName(services[0].Service.Text) + "&is_cli_used=true&offset=0&limit=100"
    request, err := http.NewRequest("GET", url, bytes.NewBuffer([]byte("")))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    response, err := sendRequest(request, -1)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    var dataMap = make(map[string]interface{})
    bodyByte, err := parseResponseBody(response, meta.OperationCacheType)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = util.ConvertStrToMap(string(bodyByte), &dataMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    apiArr, ok := dataMap["apis"].([]interface{})
    assert.True(t, ok)
    parseApiArr(apiArr, operationList)
}

func TestAddApiVersion(t *testing.T) {
    operationList := &meta.OperationList{
        ApiList: map[string]meta.OperationDefinition{
            "testapi": {
                Name:             "testApi",
                RegionVersionMap: map[string][]string{"cn-xx-2": make([]string, 0)},
            },
        },
    }
    versionList := operationList.ApiList["testapi"].RegionVersionMap["cn-xx-2"]
    versionList = addApiVersion(versionList, "v1")
    assert.Len(t, versionList, 1)
    assert.Equal(t, "v1", versionList[0])
    versionList = addApiVersion(versionList, "v1")
    versionList = addApiVersion(versionList, "v2")
    assert.Equal(t, "v2", versionList[0])
    assert.Len(t, versionList, 2)

}

func TestParseStringAndFile(t *testing.T) {
    upItem := make(map[string]interface{}, 1)
    tmpParam := meta.InnerParam{
        EnumValue: []interface{}{"testKey", "testValue", "test"},
    }
    err := parseStringAndFile(upItem, "testKey", "testValue", tmpParam)
    assert.Nil(t, err)
    assert.Equal(t, "testValue", upItem["testKey"].(string))
    err = parseStringAndFile(upItem, "testKey", "0.125", tmpParam)
    assert.NotNil(t, err)
}

func TestParseInteger(t *testing.T) {
    upItem := make(map[string]interface{}, 1)
    tmpParam := meta.InnerParam{
        ParamName: "IntegerParam",}
    err := parseInteger(upItem, "testKey", "233", tmpParam)
    assert.Nil(t, err)
    assert.Equal(t, 233, upItem["testKey"])
    err = parseInteger(upItem, "testKey", "0.25", tmpParam)
    assert.NotNil(t, err)
}

func TestParseNumberAndFloat(t *testing.T) {
    upItem := make(map[string]interface{}, 1)
    var tmpParam meta.InnerParam
    err := parseNumberAndFloat(upItem, "testKey", "0.125", tmpParam)
    assert.Nil(t, err)
    assert.Equal(t, 0.125, upItem["testKey"])
    err = parseNumberAndFloat(upItem, "testKey", "1", tmpParam)
    assert.Nil(t, err)
    assert.Equal(t, float64(1), upItem["testKey"])
}

func TestParseBoolean(t *testing.T) {
    upItem := make(map[string]interface{}, 1)
    var tmpParam meta.InnerParam
    err := parseBoolean(upItem, "testKey", "false", tmpParam)
    assert.Nil(t, err)
    assert.Equal(t, false, upItem["testKey"])
    err = parseBoolean(upItem, "testKey", "test", tmpParam)
    assert.NotNil(t, err)
}

func TestParseArrayLike(t *testing.T) {
    upItem := make(map[string]interface{}, 2)
    upItem["testKey"] = []interface{}{"test1", "test2"}
    tmpParam := meta.InnerParam{MinItems: 1, MaxItems: 2, ParamType: "array<string>",}
    err := parseArrayLike(upItem, 2, "testKey", "test", tmpParam)
    assert.Nil(t, err)
    assert.Equal(t, "test", upItem["testKey"].([]interface{})[1].(string))
    err = parseArrayLike(upItem, 1, "testKey", "testValue", tmpParam)
    assert.Nil(t, err)
    assert.Equal(t, "testValue", upItem["testKey"].([]interface{})[0].(string))
    upItem["testKey"] = []interface{}{"test1", "test2", ""}
    err = parseArrayLike(upItem, 3, "testKey", "test3", tmpParam)
    assert.NotNil(t, err)
}

func TestSetParamDefault(t *testing.T) {
    nextParam := map[string]interface{}{"default": nil}
    var paramTmp *meta.InnerParam
    setParamDefault(nextParam, paramTmp)
    assert.Nil(t, paramTmp)
}

func TestIsStringValueValid(t *testing.T) {
    tmpParam := meta.InnerParam{
        ParamType: string(stringType),
        ParamName: "adminpass",
        EnumValue: []interface{}{"testKey", "testValue", "test"},
        MaxLength: 10,}
    valid := IsStringValueValid(&tmpParam, "testKey")
    assert.Nil(t, valid)
    valid = IsStringValueValid(&tmpParam, "testKey1")
    assert.NotNil(t, valid)
    tmpParam.EnumValue = nil
    valid = IsStringValueValid(&tmpParam, "testValueOne")
    assert.NotNil(t, valid)
}

func TestIsIntegerValueValid(t *testing.T) {
    tmpParam := meta.InnerParam{
        ParamType: string(integerType),}
    value, err := IsIntegerValueValid(&tmpParam, "22")
    assert.Nil(t, err)
    assert.Equal(t, 22, value)
    tmpParam = meta.InnerParam{
        ParamType: string(integerType),
        Minimum:   10,
        Maximum:   30,}
    value, err = IsIntegerValueValid(&tmpParam, "22")
    assert.Nil(t, err)
    assert.Equal(t, 22, value)
    value, err = IsIntegerValueValid(&tmpParam, "2")
    assert.NotNil(t, err)
    assert.Equal(t, 0, value)
}

func TestIsFloatValueValid(t *testing.T) {
    tmpParam := meta.InnerParam{
        ParamType: string(numberType),}
    value, err := IsFloatValueValid(&tmpParam, "22.2")
    assert.Nil(t, err)
    assert.Equal(t, 22.2, value)
    tmpParam = meta.InnerParam{
        ParamType: string(floatType),
        Minimum:   10.0,
        Maximum:   30.0,}
    value, err = IsFloatValueValid(&tmpParam, "22.2")
    assert.Nil(t, err)
    assert.Equal(t, 22.2, value)
    value, err = IsFloatValueValid(&tmpParam, "2.2")
    assert.NotNil(t, err)
    assert.Equal(t, float64(0), value)
}

func TestIsArrayValueValid(t *testing.T) {
    upItem := make(map[string]interface{}, 2)
    upItem["testKey"] = []interface{}{"test1", "test2"}
    tmpParam := meta.InnerParam{ParamType: "array<string>",}
    valid := IsArrayValueValid(&tmpParam, upItem["testKey"].([]interface{}))
    assert.True(t, valid)
    tmpParam.MinItems = 1
    tmpParam.MaxItems = 2
    valid = IsArrayValueValid(&tmpParam, upItem["testKey"].([]interface{}))
    assert.True(t, valid)
    upItem["testKey"] = []interface{}{"test1", "test2", "test3"}
    valid = IsArrayValueValid(&tmpParam, upItem["testKey"].([]interface{}))
    assert.False(t, valid)
}

func TestDoOutput(t *testing.T) {
    result := `{
        "token": {
            "expires_at": "2020-08-25T01:42:50.758000Z",
            "issued_at": "2020-08-24T01:42:50.758000Z",
            "methods": [
                "password"
            ]
        }
    }`
    InnerRequestFlag = true
    request, err := http.NewRequest(getMethod, config.ServicesUrl, bytes.NewBuffer([]byte("")))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    response, err := sendRequest(request, -1)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    cliContext := &Context{}
    cliContext.inputParams = []string{}
    command := Command{HandleAfterRequest: iamPrintToken, service: iamServer, operation: "xxx"}
    cliContext.command = &command
    optionsParam := []string{"--output=raw"}
    cliContext.options = optionsParam
    doOutput(result, response, cliContext)
    assert.True(t, true)

}

func TestGetOutputFormat(t *testing.T) {
    InnerRequestFlag = true
    cliContext := &Context{}
    cliContext.inputParams = []string{}
    command := Command{HandleAfterRequest: iamPrintToken, service: iamServer, operation: "xxx"}
    cliContext.command = &command
    optionsParam := []string{"--output=raw"}
    cliContext.options = optionsParam
    format := getOutputFormat(cliContext)
    assert.Equal(t, config.RawFormat, format)
    inputParam := []string{"--CLI-output-cols=xxx"}
    cliContext.options = inputParam
    format = getOutputFormat(cliContext)
    assert.Equal(t, config.RawFormat, format)
    inputParam = []string{"--cli-output-cols=xxx"}
    cliContext.options = inputParam
    format = getOutputFormat(cliContext)
    assert.Equal(t, config.TableFormat, format)
}

func TestCheckMapAllKeyIsEmpty(t *testing.T) {
    newMap := map[string]interface{}{"test1": "aaa", "": 12, "test3": false}
    isNotEmpty := mapAllKeyIsNullString(newMap)
    assert.False(t, isNotEmpty)
    newMap = map[string]interface{}{"": "aaa"}
    isNotEmpty = mapAllKeyIsNullString(newMap)
    assert.True(t, isNotEmpty)
}

func TestSetItemBody(t *testing.T) {
    paramMap := map[string]interface{}{typeStr: string(arrayType)}
    tmpValue := setItemBody(paramMap, tagItems, "value")
    assert.Equal(t, "value", tmpValue.([]interface{})[0])
    value := map[string]interface{}{"test1": "aaa", "test2": 22.2}
    tmpValue = setItemBody(paramMap, tagItems, value)
    assert.Len(t, tmpValue.([]interface{})[0].(map[string]interface{}), 2)
    value = map[string]interface{}{util.NullString: "aaa"}
    tmpValue = setItemBody(paramMap, tagItems, value)
    assert.Len(t, tmpValue.([]interface{}), 1)
}

func TestSetArrayParamValue(t *testing.T) {
    tmpValue := map[string]interface{}{"test1": "aaa", "test2": 22.2}
    value := map[string]interface{}{util.NullString: tmpValue}
    targetValue, err := setArrayParamValue(tmpValue, value, util.NullString)
    assert.Nil(t, err)
    assert.Len(t, targetValue.(map[string]interface{}), 3)
    tmpValue1 := []interface{}{map[string]interface{}{"test1a": "aaa", "test2a": 22.2}}
    value1 := []interface{}{map[string]interface{}{util.NullString: tmpValue}}
    targetValue1, err := setArrayParamValue(tmpValue1, value1, util.NullString)
    assert.Nil(t, err)
    assert.Len(t, targetValue1.([]interface{})[0].(map[string]interface{}), 3)
}

func TestSetOtherParamInBody(t *testing.T) {
    paramMap := map[string]interface{}{tagDescription: "test String", typeStr: string(stringType)}
    inParam := meta.InnerParam{ParamName: "testParam", Required: true}
    var outParamArr []meta.InnerParam
    value, err := setOtherParamInBody(paramMap, true, inParam, &outParamArr)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, util.NullString, value.(string))
    assert.Len(t, outParamArr, 1)
    paramMap = map[string]interface{}{tagDescription: "test Enum", typeStr: string(stringType), tagEnum: []interface{}{"aaa", "bbb"}}
    inParam = meta.InnerParam{ParamName: "testParam2", Required: true}
    value, err = setOtherParamInBody(paramMap, true, inParam, &outParamArr)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, util.NullString, value.(string))
    assert.Len(t, outParamArr, 2)
    paramMap = map[string]interface{}{tagItems: map[string]interface{}{"testC": "string"}, typeStr: string(arrayType)}
    inParam = meta.InnerParam{ParamName: "testParam3", Required: false, ParamType: string(objectType)}
    value, err = setOtherParamInBody(paramMap, false, inParam, &outParamArr)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, util.NullString, value.([]interface{})[0].(string))
    assert.Len(t, outParamArr, 3)
    paramMap = map[string]interface{}{
        tagOneOf: []interface{}{
            map[string]interface{}{
                tagRef: "#/components/schemas/code",
                "code": map[string]interface{}{
                    tagDescription: "test param three",
                    tagProperties: map[string]interface{}{
                        "aaa": map[string]interface{}{tagDescription: "test one", "type": "string"},
                        "bbb": map[string]interface{}{tagDescription: "test two", "type": "string"},},
                    tagRequired: []interface{}{"aaa"},
                    tagType:     tagObject}},
            map[string]interface{}{
                tagRef: "#/components/schemas/art",
                "art": map[string]interface{}{
                    tagAdditionalProperties: map[string]interface{}{
                        tagProperties: map[string]interface{}{
                            "ddd": map[string]interface{}{tagDescription: "test three", "type": "string"},
                            "eee": map[string]interface{}{tagDescription: "test four", "type": "string"},},
                        tagRequired: []interface{}{"ddd"},
                        tagType:     tagObject}},
            },},
        tagDescription: "test OneOf"}
    inParam = meta.InnerParam{ParamName: "testParam4", Required: true}
    value, err = setOtherParamInBody(paramMap, false, inParam, &outParamArr)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, value.(map[string]interface{}), 4)
    assert.Len(t, outParamArr, 7)
    paramMap = map[string]interface{}{
        tagAnyOf: []interface{}{
            map[string]interface{}{
                tagRef: "#/components/schemas/action",
                "action": map[string]interface{}{
                    tagDescription: "test param three",
                    tagProperties: map[string]interface{}{
                        "eee": map[string]interface{}{tagDescription: "test one", "type": "string"},
                        "fff": map[string]interface{}{tagDescription: "test two", "type": "string"},},
                    tagRequired: []interface{}{"eee"},
                    tagType:     tagObject}},
            map[string]interface{}{
                tagRef: "#/components/schemas/volume",
                "volume": map[string]interface{}{
                    tagAdditionalProperties: map[string]interface{}{
                        tagProperties: map[string]interface{}{
                            "ggg": map[string]interface{}{tagDescription: "test three", "type": "string"}},
                        tagRequired: []interface{}{"ggg"},
                        tagType:     tagObject}},
            },},
        tagDescription: "test AnyOf"}
    inParam = meta.InnerParam{ParamName: "testParam5", Required: true}
    value, err = setOtherParamInBody(paramMap, false, inParam, &outParamArr)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, value.(map[string]interface{}), 3)
    assert.Len(t, outParamArr, 10)
}

func TestCompOperationDefinition(t *testing.T) {
    opeDef := &meta.OperationDefinition{
        Name: "Test", Versions: []string{"v1"},
        Suggests:         map[string]string{"v1": "v1-version"},
        RegionVersionMap: map[string][]string{"cn-xx-1": {"v1"}},
    }
    compOperationDefinition(opeDef, "cn-xx-2", "v2", "v2-version")
    assert.Len(t, opeDef.Versions, 2)
    assert.Equal(t, "v2", opeDef.Versions[0])
    assert.Equal(t, "v2-version", opeDef.Suggests["v2"])
    assert.Equal(t, "v2", opeDef.RegionVersionMap["cn-xx-2"][0])
    compOperationDefinition(opeDef, "cn-xx-2", "v3", "v3-version")
    assert.Equal(t, "v3", opeDef.Versions[0])
    assert.Equal(t, "v3-version", opeDef.Suggests["v3"])
    assert.Equal(t, "v3", opeDef.RegionVersionMap["cn-xx-2"][0])
}

func TestParseSliceArrayLike(t *testing.T) {
    item := &[]interface{}{util.NullString}
    innerParam := meta.InnerParam{ParamName: "haha.[N]", ParamType: "array<string>", MinItems: 1, MaxItems: 2}
    err := parseSliceArrayLike(item, 1, "1", "test1", innerParam)
    assert.Nil(t, err)
    assert.Len(t, *item, 1)
    assert.Equal(t, "test1", (*item)[0])
    err = parseSliceArrayLike(item, 2, "1", "test1", innerParam)
    assert.NotNil(t, err)
    *item = append(*item, util.NullString)
    err = parseSliceArrayLike(item, 2, "1", "test2", innerParam)
    assert.Nil(t, err)
    assert.Len(t, *item, 2)
    assert.Equal(t, "test2", (*item)[1])
}

func TestParamTypeIsItem(t *testing.T) {
    isItem := paramTypeIsItem(util.NullString)
    assert.False(t, isItem)
    isItem = paramTypeIsItem("test")
    assert.False(t, isItem)
    isItem = paramTypeIsItem(string(arrayType))
    assert.True(t, isItem)
    isItem = paramTypeIsItem(string(arrayTempType))
    assert.True(t, isItem)
    isItem = paramTypeIsItem(string(arrayFloatType))
    assert.True(t, isItem)
    isItem = paramTypeIsItem(fmt.Sprintf(string(arrayTempType), stringType))
    assert.True(t, isItem)
}

func TestWhetherSetParamType(t *testing.T) {
    paramMap := map[string]interface{}{
        tagItems: map[string]interface{}{
            tagRef:  "#/components/schemas/CreateMeetingResourceItem",
            typeStr: "object",
        },
        typeStr: "array",
    }
    setParamType := whetherSetParamType(paramMap)
    assert.False(t, setParamType)
    paramMap = map[string]interface{}{
        inStr:   "query",
        typeStr: "array",
    }
    setParamType = whetherSetParamType(paramMap)
    assert.True(t, setParamType)
    paramMap = map[string]interface{}{
        inStr: "query",
        tagSchema: map[string]interface{}{
            tagItems: map[string]interface{}{
                tagRef:  "#/components/schemas/CreateMeetingResourceItem",
                typeStr: "object",
            },
            typeStr: "array",
        },
    }
    setParamType = whetherSetParamType(paramMap)
    assert.False(t, setParamType)
}

func TestSetParamType(t *testing.T) {
    paramTmp := &meta.InnerParam{}
    paramMap := map[string]interface{}{
        tagSchema: map[string]interface{}{
            typeStr: "object",
        },
    }
    setParamType(paramMap, paramTmp, true)
    assert.Equal(t, "object", paramTmp.ParamType)
    paramTmp.ParamType = util.NullString
    paramMap = map[string]interface{}{
        tagSchema: map[string]interface{}{
            tagRef: "#/components/schemas/CreateMeetingResourceItem",
            "CreateMeetingResourceItem": map[string]interface{}{
                typeStr: "string",
            },
        },
    }
    setParamType(paramMap, paramTmp, true)
    assert.Equal(t, "string", paramTmp.ParamType)

    paramTmp.ParamType = util.NullString
    paramMap = map[string]interface{}{
        tagSchema: map[string]interface{}{
            tagRef: "#/components/schemas/CreateMeetingResourceItem",
        },
    }
    setParamType(paramMap, paramTmp, true)
    assert.Equal(t, util.NullString, paramTmp.ParamType)

    paramTmp.ParamType = "array"
    setParamType(paramMap, paramTmp, true)
    assert.Equal(t, "array", paramTmp.ParamType)

    paramTmp.ParamType = "array"
    paramMap = map[string]interface{}{
        typeStr: util.NullString,
    }
    setParamType(paramMap, paramTmp, true)
    assert.Equal(t, "array", paramTmp.ParamType)

    paramTmp.ParamType = util.NullString
    paramMap = map[string]interface{}{
        typeStr: "array",
    }
    setParamType(paramMap, paramTmp, true)
    assert.Equal(t, "array<%v>", paramTmp.ParamType)
}

func TestReplaceReference(t *testing.T) {
    InnerRequestFlag = true
    _ = meta.SetDefaultPath()
    url := fmt.Sprintf("%v?productshort=%v&name=%v&region_id=%v", config.ApiUrl, "HWCloudCliTestTriple", "StartInstance", "br-iaas-odin1")
    request, err := http.NewRequest(getMethod, url, bytes.NewBuffer([]byte(util.NullString)))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    request.Header.Add(xLanguage, requestHeaderLang)
    response, err := sendRequest(request, -1)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    bodyByte, err := parseResponseBody(response, meta.ParamCacheType)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    var dataMap = make(map[string]interface{})
    err = util.ConvertStrToMap(string(bodyByte), &dataMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    ResultMap = dataMap
    paramMap := map[string]interface{}{
        tagItems: map[string]interface{}{
            tagRef:  "#/components/parameters/auth-token",
            typeStr: "object",
        },
        typeStr: "array",
    }
    replaceReference(paramMap)
    assert.Len(t, paramMap[tagItems].(map[string]interface{}), 3)
    assert.NotNil(t, paramMap[tagItems].(map[string]interface{})["auth-token"])
    assert.Len(t, paramMap[tagItems].(map[string]interface{})["auth-token"].(map[string]interface{}), 5)
    paramMap = map[string]interface{}{
        tagSchema: map[string]interface{}{
            tagRef: "#/components/schemas/instance_action",
        },
    }
    replaceReference(paramMap)
    assert.Len(t, paramMap[tagSchema].(map[string]interface{}), 2)
    assert.NotNil(t, paramMap[tagSchema].(map[string]interface{})["instance_action"])
    assert.Len(t, paramMap[tagSchema].(map[string]interface{})["instance_action"].(map[string]interface{}), 3)
}

func TestSetParamInfo(t *testing.T) {
    paramMap := map[string]interface{}{
        "in":               "header",
        "name":             "key",
        "description":      "本地专辑课程id",
        "required":         true,
        "collectionFormat": "csv",
        "schema": map[string]interface{}{
            "type": "array",
            "items": map[string]interface{}{
                "type":   "integer",
                "format": "int64",
            },
        },
    }
    param := &meta.InnerParam{Required: false}
    setParamInfo(paramMap, param, false)
    assert.Equal(t, "key", param.ParamName)
    assert.True(t, param.Required)
    assert.Equal(t, "csv", param.CollectionFormat)

    paramMap = map[string]interface{}{
        "in":          "path",
        "name":        "id",
        "description": "本地专辑课程id",
        "required":    true,
        "schema": map[string]interface{}{
            "type": "array",
            "items": map[string]interface{}{
                "type": "string",
            },
        },
        "style": "form",
    }
    setParamInfo(paramMap, param, true)
    assert.Equal(t, "id", param.ParamName)
    assert.Equal(t, "path", param.Position)
    assert.Equal(t, "form", param.Style)
    assert.True(t, param.Explode)
}
