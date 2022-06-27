// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
    "bytes"
    "fmt"
    "github.com/c-bata/go-prompt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "math"
    "net/http"
    "strings"
    "testing"
)

var tempParameter1 = []interface{}{
    map[string]interface{}{
        "description": "用户Token",
        "in":          "header",
        "name":        "X-Auth-Token",
        "required":    true,
        "type":        "string",
    },
    map[string]interface{}{
        "description": "This is a auto create Body Object",
        "in":          "body",
        "name":        "NovaAddSecurityGroupReq",
        "required":    true,
        "schema": map[string]interface{}{
            "$ref": "#/definitions/NovaAddSecurityGroupReq",
        },
    },
}

var tempParameter2 = []interface{}{
    map[string]interface{}{
        "description": "项目ID",
        "in":          "path",
        "name":        "project_id",
        "required":    true,
        "type":        "string",
    },
    map[string]interface{}{
        "description": "弹性云服务器ID",
        "in":          "path",
        "name":        "server_id",
        "required":    true,
        "type":        "string",
    },
    map[string]interface{}{
        "description": "用户Token",
        "in":          "header",
        "name":        "X-Auth-Token",
        "required":    true,
        "type":        "string",
    },
}

var tempDefinitions = map[string]interface{}{
    "NovaAddSecurityGroupReq": map[string]interface{}{
        "properties": map[string]interface{}{
            "name": map[string]interface{}{
                "description": "安全组名称",
                "name":        "project_id",
                "type":        "string",
            },
        },
    },
}

func TestGetServiceName(t *testing.T) {
    serviceName := "HWCloudCliTest"
    result := getServiceName(serviceName)
    assert.Equal(t, serviceName, result)

    serviceName = "X X"
    result = getServiceName(serviceName)
    assert.Equal(t, "X%20X", result)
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
    pathValue[util.PostMethod] = methodMap
    apiDef, err := parseAndReturnApiDefinitionV2(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "/v1.1/{{project_id}}/cloudservers", apiDef.Request.Path)
    assert.Equal(t, util.PostMethod, apiDef.Request.Method)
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

    pathValue[util.PostMethod] = nil
    dataMap[tagBasePath] = "/test"
    apiDef.Request.Path = util.NullString
    _, err = getParamObject(dataMap, &apiDef)
    assert.NotNil(t, err)
    assert.Equal(t, "/test"+pathKey, apiDef.Request.Path)

    // no param array
    methodMap := make(map[string]interface{})
    pathValue[util.PostMethod] = methodMap
    paramArrValue, err := getParamObject(dataMap, &apiDef)
    assert.Nil(t, err)
    assert.Equal(t, util.PostMethod, apiDef.Request.Method)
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
    pathValue[util.PostMethod] = methodValue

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
    pathValue[util.PostMethod] = methodValue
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
    assembleDefinitions(resultMap)

    jsonByte, err := util.ToEscapeByte(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    outputInfo := config.BuildInitOutputInfo()
    util.PrintPrettyJson(outputInfo, string(jsonByte), nil)

    replaceParamReference(bodyParamMap)

    jsonByte, err = util.ToEscapeByte(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.PrintPrettyJson(outputInfo, string(jsonByte), nil)
}

func assembleDefinitions(resultMap map[string]interface{}) {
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
    result := parseServices(map[string]interface{}{"products": "test"})
    assert.Nil(t, result)

    resultMap := map[string]interface{}{
        "products": []interface{}{
            map[string]interface{}{
                tagName:        "test01",
                "productshort": "service01",
                "is_global":    false,
                "has_data":     true,
            },
            map[string]interface{}{
                tagName:        "test02",
                "productshort": "service02",
                "is_global":    true,
                "has_data":     true,
            },
        },
    }
    expect := []meta.ServiceDefinition{
        {Service: prompt.Suggest{Text: "service01", Description: "test01"}, Category: "", IsGlobal: false},
        {Service: prompt.Suggest{Text: "service02", Description: "test02"}, Category: "", IsGlobal: true},
    }
    result = parseServices(resultMap)
    assert.ElementsMatch(t, expect, result)

    resultMap = map[string]interface{}{
        "products": []interface{}{
            map[string]interface{}{
                tagName: "test03",
            },
            map[string]interface{}{
                tagName:        "test04",
                "productshort": "service03",
                "has_data":     false,
            },
            map[string]interface{}{
                "productshort": "service04",
                "has_data":     true,
            },
        },
        "name": "test",
    }
    expect = []meta.ServiceDefinition{
        {Service: prompt.Suggest{Text: "service04", Description: "service04",}, Category: "test", IsGlobal: false},
    }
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
    pathValue[util.PostMethod] = expect

    var apiDef meta.ApiDefinition
    methodValue, err := getOperationObject(resultMap, pathValue, &apiDef)
    assert.Nil(t, err)
    assert.Equal(t, expect, methodValue)
    delete(pathValue, util.PostMethod)

    definitionsMap := make(map[string]interface{})
    resultMap["definitions"] = definitionsMap
    expect = make(map[string]interface{})
    expect["operationId"] = "CreateServers"
    definitionsMap[util.PostMethod] = expect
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
        ParamType: "array<string>", Format: "common", Usage: "this is job_type description"}}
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
        ParamType: "array<float>", Format: "common", Usage: "this is job_type description"}}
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
        ParamType: "array<string>", Usage: "this is job_type description", CollectionFormat: "csv", Format: "common", Explode: false}}
    assert.Equal(t, expect, outParamsArr)
}

func TestGetParametersV2(t *testing.T) {
    jsonMap := map[string]interface{}{
        "definitions": tempDefinitions,
        "paths": map[string]interface{}{
            "/v2.1/{project_id}/servers/{server_id}/action": map[string]interface{}{
                "POST": map[string]interface{}{
                    "parameters": tempParameter1,
                },
                "parameters": tempParameter2[:2],
            },
        },
        "version": "2.0.1",
    }
    jsonByte, err := util.ToEscapeByte(jsonMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    outputInfo := config.BuildInitOutputInfo()
    util.PrintPrettyJson(outputInfo, string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV2(jsonMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Len(t, apiDefinition.Params, 4)

    jsonByte, err = util.ToEscapeByte(apiDefinition)
    assert.Nil(t, err)
    if err == nil {
        util.PrintPrettyJson(outputInfo, string(jsonByte), nil)
    }
}

func TestGetParametersNoParaV2(t *testing.T) {
    resultMap := make(map[string]interface{})
    pathMap := make(map[string]interface{})
    resultMap[tagPaths] = pathMap
    resultMap[versionOperate] = "2.0.1"
    pathValue := make(map[string]interface{})
    pathMap["/v2.1/{project_id}/servers/{server_id}/action"] = pathValue

    pathValue[tagParameters] = tempParameter2[:2]

    methodValue := make(map[string]interface{})
    pathValue[util.PostMethod] = methodValue

    jsonByte, err := util.ToEscapeByte(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.FormatPrintJsonResult(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV2(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Len(t, apiDefinition.Params, 2)

    jsonByte, err = util.ToEscapeByte(apiDefinition)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.FormatPrintJsonResult(string(jsonByte), nil)
}

func TestGetParametersDuplicateV2(t *testing.T) {
    resultMap := make(map[string]interface{})
    pathMap := make(map[string]interface{})
    resultMap[tagPaths] = pathMap
    resultMap[versionOperate] = "2.0.1"
    pathValue := make(map[string]interface{})
    pathMap["/v2.1/{project_id}/servers/{server_id}/action"] = pathValue
    pathValue[tagParameters] = tempParameter2
    methodValue := make(map[string]interface{})
    pathValue[util.PostMethod] = methodValue
    methodValue[tagParameters] = tempParameter1
    resultMap["definitions"] = tempDefinitions

    jsonByte, err := util.ToEscapeByte(resultMap)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    util.FormatPrintJsonResult(string(jsonByte), nil)

    apiDefinition, err := parseAndReturnApiDefinitionV2(resultMap)
    assert.Nil(t, err)
    assert.NotNil(t, apiDefinition)
    assert.Len(t, apiDefinition.Params, 4)

    jsonByte, err = util.ToEscapeByte(apiDefinition)
    assert.Nil(t, err)
    if err == nil {
        util.FormatPrintJsonResult(string(jsonByte), nil)
    }
}

func prepareResponseForTest(url string) (*http.Response, error) {
    request, err := http.NewRequest("GET", url, bytes.NewBuffer([]byte("")))
    if err != nil {
        return nil, err
    }
    return sendRequest(request, -1)
}

func TestParseAPIEOperations(t *testing.T) {
    operationList := &meta.OperationList{ApiList: map[string]meta.OperationDefinition{}}
    _, err := parseAPIEOperations([]byte("\"id\":12"), operationList)
    assert.Contains(t, err.Error(), "获取API列表失败")

    _, err = parseAPIEOperations([]byte("{\"id\":12}"), operationList)
    util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR)))

    _, err = parseAPIEOperations([]byte("{\"count\":12,\"api_basic_infos\":12}"), operationList)
    util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR)))

    response, err := prepareResponseForTest(config.ApiListUrl + "?product_short=" +
        getServiceName("HWCloudCliTest") + "&offset=0&limit=100")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    bodyByte, err := parseApiEResponseBody(response, meta.ParamCacheType)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    apiCount, err := parseAPIEOperations(bodyByte, operationList)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.True(t, apiCount > 0)
    assert.True(t, len(operationList.ApiList) > 0)
}

func TestParseOriginOperations(t *testing.T) {
    operationList := &meta.OperationList{ApiList: map[string]meta.OperationDefinition{}}
    err := parseOriginOperations([]byte("\"id\":12"), operationList)
    assert.Contains(t, err.Error(), "获取API列表失败")

    err = parseOriginOperations([]byte("{\"id\":12}"), operationList)
    util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR)))

    operationsUrl := fmt.Sprintf("%slatest/%s/template/%s/%s", originRepoUrl, meta.OfflineMetaRepo, getServiceName(strings.ToLower("HWCloudCliTest")), "apis_v2_origin_cn.json")
    responseBodyBytes, err := getOriginFileAndCheckSha(operationsUrl, meta.OperationCacheType)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = parseOriginOperations(responseBodyBytes, operationList)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.True(t, len(operationList.ApiList) > 0)
}

func TestParseOperations(t *testing.T) {
    operationList := &meta.OperationList{ApiList: map[string]meta.OperationDefinition{}}
    apiArr := []interface{}{
        "test",
        map[string]interface{}{
            "summary": "test",
        },
        map[string]interface{}{
            "name": "test01",
        },
        map[string]interface{}{
            "name":    "test02",
            "summary": "summary02",
        },
        map[string]interface{}{
            "name":         "test03",
            "summary":      "summary03",
            "info_version": "v1",
        },
        map[string]interface{}{
            "name":         "test03",
            "summary":      "summary03",
            "info_version": "v2",
        },
    }
    parseOperations(apiArr, operationList)
    assert.Len(t, operationList.ApiList, 3)
    assert.ElementsMatch(t, []string{"v1", "v2"}, operationList.ApiList["test03"].Versions)
}

func TestAddApiVersion(t *testing.T) {
    operationList := &meta.OperationList{
        ApiList: map[string]meta.OperationDefinition{
            "testapi": {
                Name:     "testApi",
                Versions: []string{},
            }}}
    versionList := operationList.ApiList["testapi"].Versions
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
    err := parseStringAndFile(upItem, "testKey", &meta.UserParamValue{Value: "testValue", HasParsed: true}, tmpParam)
    assert.Nil(t, err)
    assert.Equal(t, "testValue", upItem["testKey"].(string))
    err = parseStringAndFile(upItem, "testKey", &meta.UserParamValue{Value: "0.125", HasParsed: true}, tmpParam)
    assert.NotNil(t, err)
}

func TestParseInteger(t *testing.T) {
    upItem := make(map[string]interface{}, 1)
    tmpParam := meta.InnerParam{ParamName: "IntegerParam", Minimum: math.MinInt64, Maximum: math.MaxInt64}
    err := parseInteger(upItem, "testKey", &meta.UserParamValue{Value: "233", HasParsed: true}, tmpParam)
    assert.Nil(t, err)
    assert.Equal(t, 233, upItem["testKey"])
    err = parseInteger(upItem, "testKey", &meta.UserParamValue{Value: "0.25", HasParsed: true}, tmpParam)
    assert.NotNil(t, err)
}

func TestParseNumberAndFloat(t *testing.T) {
    upItem := make(map[string]interface{}, 1)
    tmpParam := meta.InnerParam{Minimum: math.MinInt64, Maximum: math.MaxInt64}
    err := parseNumberAndFloat(upItem, "testKey", &meta.UserParamValue{Value: "0.125", HasParsed: true}, tmpParam)
    assert.Nil(t, err)
    assert.Equal(t, 0.125, upItem["testKey"])
    err = parseNumberAndFloat(upItem, "testKey", &meta.UserParamValue{Value: "1", HasParsed: true}, tmpParam)
    assert.Nil(t, err)
    assert.Equal(t, float64(1), upItem["testKey"])
}

func TestParseBoolean(t *testing.T) {
    upItem := make(map[string]interface{}, 1)
    var tmpParam meta.InnerParam
    err := parseBoolean(upItem, "testKey", &meta.UserParamValue{Value: "false", HasParsed: true}, tmpParam)
    assert.Nil(t, err)
    assert.Equal(t, false, upItem["testKey"])
    err = parseBoolean(upItem, "testKey", &meta.UserParamValue{Value: "test", HasParsed: true}, tmpParam)
    assert.NotNil(t, err)
}

func TestIsDryRun(t *testing.T) {
    util.DryRunMode = true
    result := isDryRun()
    assert.True(t, result)
    util.DryRunMode = false
    result = isDryRun()
    assert.False(t, result)
}

func TestParseArrayLike(t *testing.T) {
    upItem := make(map[string]interface{}, 2)
    upItem["testKey"] = []interface{}{"test1", "test2"}
    tmpParam := meta.InnerParam{MinItems: 1, MaxItems: 2, ParamType: "array<string>"}
    err := parseArrayLike(upItem, 2, "testKey", &meta.UserParamValue{Value: "test", HasParsed: true}, tmpParam)
    assert.Nil(t, err)
    assert.Equal(t, "test", upItem["testKey"].([]interface{})[1].(string))
    err = parseArrayLike(upItem, 1, "testKey", &meta.UserParamValue{Value: "testValue", HasParsed: true}, tmpParam)
    assert.Nil(t, err)
    assert.Equal(t, "testValue", upItem["testKey"].([]interface{})[0].(string))
    upItem["testKey"] = []interface{}{"test1", "test2", util.NullString}
    err = parseArrayLike(upItem, 3, "testKey", &meta.UserParamValue{Value: "test3", HasParsed: true}, tmpParam)
    assert.NotNil(t, err)

    tmpParam = meta.InnerParam{MinItems: 1, MaxItems: 2, Minimum: 1, Maximum: 5, ParamType: "array<integer>"}
    upItem["testKey"] = []interface{}{1, 2}
    err = parseArrayLike(upItem, 2, "testKey", &meta.UserParamValue{Value: "3", HasParsed: true}, tmpParam)
    assert.Nil(t, err)
    assert.Equal(t, 3, upItem["testKey"].([]interface{})[1].(int))

    err = parseArrayLike(upItem, 2, "testKey", &meta.UserParamValue{Value: "4.2", HasParsed: true}, tmpParam)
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
    tmpParam := meta.InnerParam{ParamName: "test", ParamType: string(integerType)}
    _, err := IsIntegerValueValid(&tmpParam, "22")
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))

    tmpParam.EnumValue = []interface{}{1, 2, 3}
    value, err := IsIntegerValueValid(&tmpParam, "2")
    assert.Nil(t, err)
    assert.Equal(t, 2, value)
    _, err = IsIntegerValueValid(&tmpParam, "21")
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, tmpParam.ParamName, config.BracketSliceToString([]string{"1", "2", "3"})))

    tmpParam.EnumValue = nil
    tmpParam.Minimum = math.MinInt64
    tmpParam.Maximum = math.MaxInt64
    value, err = IsIntegerValueValid(&tmpParam, "22")
    assert.Nil(t, err)
    assert.Equal(t, 22, value)

    tmpParam.Minimum = 10
    tmpParam.Maximum = math.MaxInt64
    _, err = IsIntegerValueValid(&tmpParam, "-2")
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMinValue(tmpParam.Minimum)))

    tmpParam.Minimum = math.MinInt64
    tmpParam.Maximum = 30
    _, err = IsIntegerValueValid(&tmpParam, "32")
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMaxValue(tmpParam.Maximum)))

    tmpParam.Minimum = 10
    value, err = IsIntegerValueValid(&tmpParam, "22")
    assert.Nil(t, err)
    assert.Equal(t, 22, value)
    _, err = IsIntegerValueValid(&tmpParam, "33")
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))
    _, err = IsIntegerValueValid(&tmpParam, "-2")
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))
}

func TestIsFloatValueValid(t *testing.T) {
    tmpParam := meta.InnerParam{ParamName: "test", ParamType: string(floatType)}
    _, err := IsFloatValueValid(&tmpParam, "aa")
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, tmpParam.ParamType, tmpParam.ParamName))

    _, err = IsFloatValueValid(&tmpParam, "22.2")
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))

    tmpParam.EnumValue = []interface{}{1.1, 2.2, 3.3}
    value, err := IsFloatValueValid(&tmpParam, "2.2")
    assert.Nil(t, err)
    assert.Equal(t, 2.2, value)
    _, err = IsFloatValueValid(&tmpParam, "21.2")
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, tmpParam.ParamName, config.BracketSliceToString([]string{"1.1", "2.2", "3.3"})))

    tmpParam.EnumValue = nil
    tmpParam.Minimum = math.MinInt64
    tmpParam.Maximum = math.MaxInt64
    value, err = IsFloatValueValid(&tmpParam, "22.2")
    assert.Nil(t, err)
    assert.Equal(t, 22.2, value)

    tmpParam.Minimum = 10.0
    _, err = IsFloatValueValid(&tmpParam, "2.2")
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMinValue(tmpParam.Minimum)))

    tmpParam.Minimum = math.MinInt64
    tmpParam.Maximum = 30.0
    _, err = IsFloatValueValid(&tmpParam, "32")
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMaxValue(tmpParam.Maximum)))

    tmpParam.Minimum = 10.0
    value, err = IsFloatValueValid(&tmpParam, "22.2")
    assert.Nil(t, err)
    assert.Equal(t, 22.2, value)
    _, err = IsFloatValueValid(&tmpParam, "33.3")
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))
    _, err = IsFloatValueValid(&tmpParam, "-2.2")
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, tmpParam.ParamName, convertMinAndMaxValue(tmpParam.Minimum, tmpParam.Maximum)))
}

func TestIsArrayValueValid(t *testing.T) {
    upItem := make(map[string]interface{}, 2)
    upItem["testKey"] = []interface{}{"test1", "test2"}
    tmpParam := meta.InnerParam{ParamType: "array<string>",}
    err := IsArrayValueValid(&tmpParam, upItem["testKey"].([]interface{}), "testKey")
    assert.Nil(t, err)
    tmpParam.MinItems = 1
    tmpParam.MaxItems = 2
    err = IsArrayValueValid(&tmpParam, upItem["testKey"].([]interface{}), "testKey")
    assert.Nil(t, err)
    upItem["testKey"] = []interface{}{"test1", "test2", "test3"}
    err = IsArrayValueValid(&tmpParam, upItem["testKey"].([]interface{}), "testKey")
    assert.NotNil(t, err)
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
    request, err := http.NewRequest(util.GetMethod, config.ServicesUrl, bytes.NewBuffer([]byte(util.NullString)))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    response, err := sendRequest(request, -1)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    cliContext := initializeNewCLIContext()
    outputInfo := config.BuildInitOutputInfo()
    command := &Command{HandleAfterRequest: iamPrintToken, service: iamServer, operation: "xxx", Output: outputInfo}
    cliContext.command = command
    doOutput(result, response, cliContext)
    assert.True(t, true)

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
    mapValue := map[string]interface{}{"test1": "aaa", "test2": 22.2}
    tmpValue = setItemBody(paramMap, tagItems, mapValue)
    assert.Len(t, tmpValue.([]interface{})[0].(map[string]interface{}), 2)
    mapValue = map[string]interface{}{util.NullString: "aaa"}
    tmpValue = setItemBody(paramMap, tagItems, mapValue)
    assert.Len(t, tmpValue.([]interface{}), 1)
    value := []interface{}{"aaa", "bbb"}
    tmpValue = setItemBody(paramMap, tagItems, value)
    assert.Equal(t, []interface{}{[]interface{}{"aaa", "bbb"}}, tmpValue)
}

func TestChangeParamType(t *testing.T) {
    paramMap := map[string]interface{}{typeStr: "string"}
    changeParamType(tagNot, paramMap)
    assert.Equal(t, "!string", paramMap[typeStr])
}

func TestChangeParamName(t *testing.T) {
    paramMap := map[string]interface{}{}
    paramName := changeParamName(paramMap, "test")
    assert.Equal(t, "test", paramName)
    paramMap[tagXml] = map[string]interface{}{tagName: "paramName"}
    paramName = changeParamName(paramMap, "test")
    assert.Equal(t, "paramName", paramName)
}

func TestSwaggerStyle(t *testing.T) {
    paramMap := map[string]interface{}{tagStyle: "test"}
    inParam := &meta.InnerParam{}
    swaggerStyle(paramMap, inParam)
    assert.Equal(t, "test", inParam.Style)

    delete(paramMap, tagStyle)
    inParam.Position = paramPositionPath
    swaggerStyle(paramMap, inParam)
    assert.Equal(t, util.SwaggerThreeSimpleStyle, inParam.Style)
    assert.False(t, inParam.Explode)

    inParam.Position = paramPositionQuery
    swaggerStyle(paramMap, inParam)
    assert.Equal(t, util.SwaggerThreeFormStyle, inParam.Style)
    assert.True(t, inParam.Explode)

    paramMap[tagExplode] = false
    swaggerStyle(paramMap, inParam)
    assert.Equal(t, util.SwaggerThreeFormStyle, inParam.Style)
    assert.False(t, inParam.Explode)
}

func TestGetBodyParamMap(t *testing.T) {
    paramMap := []interface{}{"test"}
    bodyParamMap, err := getBodyParamMap(paramMap)
    assert.Nil(t, bodyParamMap)
    util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, tagParameters)))

    paramMap = []interface{}{map[string]interface{}{tagRef: "test"}}
    bodyParamMap, err = getBodyParamMap(paramMap)
    assert.Nil(t, bodyParamMap)
    util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_PARAM_VALUE_MISSING_ERROR, tagRef)))

    paramMap = []interface{}{map[string]interface{}{"tagRef": "test"}}
    bodyParamMap, err = getBodyParamMap(paramMap)
    assert.Nil(t, bodyParamMap)
    util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_PARAM_VALUE_MISSING_ERROR, "position")))

    paramMap = []interface{}{map[string]interface{}{tagIn: "body"}}
    bodyParamMap, err = getBodyParamMap(paramMap)
    assert.Nil(t, bodyParamMap)
    assert.Nil(t, err)
}

func TestCheckParamExists(t *testing.T) {
    paramMap := []interface{}{"test"}
    flag, err := checkParamExists("aa", "bb", paramMap)
    assert.False(t, flag)
    util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, tagParameters)))

    paramMap = []interface{}{map[string]interface{}{"test": "bb"}}
    flag, err = checkParamExists("aa", "bb", paramMap)
    assert.False(t, flag)
    assert.Nil(t, err)

    paramMap = []interface{}{map[string]interface{}{"aa": "bb"}}
    flag, err = checkParamExists("aa", "bb", paramMap)
    assert.True(t, flag)
    assert.Nil(t, err)
}

func TestSetArrayParamValue(t *testing.T) {
    targetValue, err := setArrayParamValue("test", "test", util.NullString)
    assert.Nil(t, err)
    assert.Equal(t, "test", targetValue)

    tmpValue := map[string]interface{}{"test1": "aaa", "test2": 22.2}
    targetValue, err = setArrayParamValue(tmpValue, map[string]interface{}{}, util.NullString)
    assert.Nil(t, err)
    assert.Equal(t, tmpValue, targetValue)

    _, err = setArrayParamValue(tmpValue, []interface{}{}, util.NullString)
    util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_API_DETAILS_GET_FAILED_PARAM_MERGE_ERROR)))

    _, err = setArrayParamValue([]interface{}{}, map[string]interface{}{}, util.NullString)
    util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_API_DETAILS_GET_FAILED_PARAM_MERGE_ERROR)))

    targetValue1, err := setArrayParamValue([]interface{}{}, []interface{}{}, util.NullString)
    assert.Nil(t, err)
    assert.Len(t, targetValue1, 0)

    _, err = setArrayParamValue([]interface{}{"test"}, []interface{}{}, util.NullString)
    util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_API_DETAILS_GET_FAILED_PARAM_MERGE_ERROR)))

    tmpValue1 := []interface{}{map[string]interface{}{"test1a": "aaa", "test2a": 22.2}}
    _, err = setArrayParamValue(tmpValue1, []interface{}{"test"}, util.NullString)
    util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_API_DETAILS_GET_FAILED_PARAM_MERGE_ERROR)))

    value1 := []interface{}{map[string]interface{}{util.NullString: tmpValue}}
    targetValue1, err = setArrayParamValue(tmpValue1, value1, util.NullString)
    assert.Nil(t, err)
    if err != nil {
        return
    }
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
}

func TestSetOtherParamInBodyOneOf(t *testing.T) {
    paramMap := map[string]interface{}{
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
    inParam := meta.InnerParam{ParamName: "testParam4", Required: true}
    var oneOfOutParamArr []meta.InnerParam
    value, err := setOtherParamInBody(paramMap, false, inParam, &oneOfOutParamArr)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, value.(map[string]interface{}), 4)
    assert.Len(t, oneOfOutParamArr, 4)
}

func TestSetOtherParamInBodyAnyOf(t *testing.T) {
    paramMap := map[string]interface{}{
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
    inParam := meta.InnerParam{ParamName: "testParam5", Required: true}
    var allOfOutParamArr []meta.InnerParam
    value, err := setOtherParamInBody(paramMap, false, inParam, &allOfOutParamArr)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, value.(map[string]interface{}), 3)
    assert.Len(t, allOfOutParamArr, 3)
}

func TestCompOperationDefinition(t *testing.T) {
    opeDef := &meta.OperationDefinition{
        Name: "Test", Versions: []string{"v1"},
        Suggests: map[string]string{"v1": "v1-version"},
    }
    compOperationDefinition(opeDef, "v2", "v2-version")
    assert.Len(t, opeDef.Versions, 2)
    assert.Equal(t, "v2", opeDef.Versions[0])
    assert.Equal(t, "v2-version", opeDef.Suggests["v2"])

    compOperationDefinition(opeDef, "v3", "v3-version")
    assert.Equal(t, "v3", opeDef.Versions[0])
    assert.Equal(t, "v3-version", opeDef.Suggests["v3"])
}

func TestParseSliceArrayLike(t *testing.T) {
    item := &[]interface{}{util.NullString}
    innerParam := meta.InnerParam{ParamName: "haha.[N]", ParamType: "array<string>", MinItems: 1, MaxItems: 2}
    err := parseSliceArrayLike(item, 1, "1", &meta.UserParamValue{Value: "test1", HasParsed: true}, innerParam)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, *item, 1)
    assert.Equal(t, "test1", (*item)[0])
    err = parseSliceArrayLike(item, 2, "1", &meta.UserParamValue{Value: "test1", HasParsed: true}, innerParam)
    assert.NotNil(t, err)
    *item = append(*item, util.NullString)
    err = parseSliceArrayLike(item, 2, "1", &meta.UserParamValue{Value: "test2", HasParsed: true}, innerParam)
    assert.Nil(t, err)
    if err == nil {
        assert.Len(t, *item, 2)
        assert.Equal(t, "test2", (*item)[1])
    }
}

func TestParamTypeIsItem(t *testing.T) {
    assert.False(t, paramTypeIsItem(util.NullString))
    assert.False(t, paramTypeIsItem("test"))
    assert.True(t, paramTypeIsItem(string(arrayType)))
    assert.True(t, paramTypeIsItem(string(arrayTempType)))
    assert.True(t, paramTypeIsItem(string(arrayFloatType)))
    assert.True(t, paramTypeIsItem(fmt.Sprintf(string(arrayTempType), stringType)))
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
    err := getTestDataForReplaceReference("HWCloudCliTestTriple", "StartInstance")
    assert.Nil(t, err)
    if err != nil {
        return
    }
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

    paramMap = map[string]interface{}{tagSchema: map[string]interface{}{tagRef: "#/components/schemas/instance_action"}}
    replaceReference(paramMap)
    assert.Len(t, paramMap[tagSchema].(map[string]interface{}), 2)
    assert.NotNil(t, paramMap[tagSchema].(map[string]interface{})["instance_action"])
    assert.Len(t, paramMap[tagSchema].(map[string]interface{})["instance_action"].(map[string]interface{}), 3)

    err = getTestDataForReplaceReference("HWCloudCliTestTriple", "CreateEnvironment")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    paramMap = map[string]interface{}{tagSchema: map[string]interface{}{tagRef: "#/components/schemas/release_policy_view"}}
    replaceReference(paramMap)
    assert.Len(t, paramMap[tagSchema].(map[string]interface{}), 2)
    assert.Len(t, paramMap[tagSchema].(map[string]interface{})["release_policy_view"].(map[string]interface{}), 3)

    err = getTestDataForReplaceReference("HWCloudCliTestTriple", "UpdateComponent")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    paramMap = map[string]interface{}{tagSchema: map[string]interface{}{tagRef: "#/components/schemas/component_modify"}}
    replaceReference(paramMap)
    assert.Len(t, paramMap[tagSchema].(map[string]interface{}), 2)
    assert.Len(t, paramMap[tagSchema].(map[string]interface{})["component_modify"].(map[string]interface{}), 2)
}

func getTestDataForReplaceReference(service, operation string) error {
    bodyByte, err := getApiDetailFromAPIE(&Command{}, config.ApiUrl, fmt.Sprintf("product_short=%s&name=%s", service, operation))
    if err != nil {
        return err
    }
    var dataMap = make(map[string]interface{})
    err = util.ConvertStrToMap(string(bodyByte), &dataMap)
    if err == nil {
        ResultMap = dataMap
    }
    return err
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

func TestGetArrayParamType(t *testing.T) {
    paramType := getArrayParamType("string")
    assert.Equal(t, "string", paramType)

    paramType = getArrayParamType("array")
    assert.Equal(t, "array", paramType)

    paramType = getArrayParamType("array<string>")
    assert.Equal(t, "string", paramType)

    paramType = getArrayParamType("array<array<string>>")
    assert.Equal(t, "string", paramType)
}

func TestSetParamFormat(t *testing.T) {
    nextParam := map[string]interface{}{
        tagFormat: meta.PasswordFormat,
    }
    paramTmp := &meta.InnerParam{}
    setParamFormat(nextParam, paramTmp)
    assert.Equal(t, meta.PasswordFormat, paramTmp.Format)

    paramTmp.Format = meta.CommonFormat
    nextParam = map[string]interface{}{
        tagXObfuscated: false,
    }
    setParamFormat(nextParam, paramTmp)
    assert.Equal(t, meta.CommonFormat, paramTmp.Format)

    paramTmp.Format = meta.CommonFormat
    nextParam = map[string]interface{}{
        tagXObfuscated: true,
    }
    setParamFormat(nextParam, paramTmp)
    assert.Equal(t, meta.PasswordFormat, paramTmp.Format)
}

func
TestParseAPIEEndpoints(t *testing.T) {
    endpointList := &meta.EndpointList{}
    _, err := parseAPIEEndpoints([]byte("\"id\":\"123\""), endpointList)
    assert.Contains(t, err.Error(), "获取服务endpoint列表失败")

    _, err = parseAPIEEndpoints([]byte("{\"id\":\"123\"}"), endpointList)
    util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))

    _, err = parseAPIEEndpoints([]byte("{\"count\":120}"), endpointList)
    util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))

    groupInfoStr := `{"groups": [{"region_id": "cn-xxxxx-1", "group_id": "test", "domain_url": "cli.cn-xxxxx-1.xxxxx.xxx"},
        {"region_id": "xx-xxxx-2", "group_id": "test", "domain_url": "cli.xx-xxxx-2.xxxxx.xxx"}],"count": 120}`
    groupLen, err := parseAPIEEndpoints([]byte(groupInfoStr), endpointList)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, uint16(0x78), groupLen)
    assert.Len(t, endpointList.GroupList, 2)
    assert.Equal(t, "cli.cn-xxxxx-1.xxxxx.xxx", endpointList.GroupList[0].Endpoint)
}

func TestParseServicesDate(t *testing.T) {
    _, err := parseServicesDate([]byte("\"id\":\"123\""))
    assert.Contains(t, err.Error(), "获取服务列表失败")

    _, err = parseServicesDate([]byte("{\"id\":\"123\"}"))
    util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_APIEXPLORE_HAS_NO_SERVICE_ERROR)))

    responseBody := `{"groups":[{"id":"123","name":"Compute","products":[
{"name":"Elastic Cloud Server","productshort":"ECS","has_data":true,"api_count":0,"is_global":false},
{"name":"test product","productshort":"TP","has_data":false,"api_count":0,"is_global":true},
{"name":"GPU-accelerated Cloud Server ","productshort":"GACS","has_data":true,"api_count":0,"is_global":false}]},
{"id":"abc","name":"Storage","products":[
{"name":"Object Storage Service","productshort":"IAM","has_data":true,"api_count":0,"is_global":true},
{"name":"Elastic Volume Service","productshort":"ECS","has_data":true,"api_count":0,"is_global":false}]}]}`
    serviceDefinitions, err := parseServicesDate([]byte(responseBody))
    assert.Nil(t, err)
    assert.Len(t, serviceDefinitions, 4)
}

func TestParseOriginVersions(t *testing.T) {
    command := &Command{}
    versions := `{"count":0,"versions":[],"is_multiple_version":false}`
    versionList, err := parseOriginVersions(command, []byte(versions))
    assert.Nil(t, err)
    assert.False(t, command.isMultiple)
    assert.Len(t, versionList, 0)

    versions = `{"count": 2,"versions": [{"name": "v2","description": null},{"name": "v3","description": null}],"is_multiple_version": true}`
    versionList, err = parseOriginVersions(command, []byte(versions))
    assert.Nil(t, err)
    assert.True(t, command.isMultiple)
    assert.Len(t, versionList, 2)
}

func TestParseOriginEndpoints(t *testing.T) {
    endpointList := &meta.EndpointList{}
    err := parseOriginEndpoints([]byte("\"id\":\"123\""), endpointList)
    assert.Contains(t, err.Error(), "获取服务endpoint列表失败")

    _, err = parseAPIEEndpoints([]byte("{\"groups\":120}"), endpointList)
    util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))

    groupInfoStr := `{"groups": [{"region_id": "cn-xxxxx-1", "group_id": "test", "domain_url": "cli.cn-xxxxx-1.xxxxx.xxx"},
        {"region_id": "xx-xxxx-2", "group_id": "test", "domain_url": "cli.xx-xxxx-2.xxxxx.xxx"}],"count": 120}`
    err = parseOriginEndpoints([]byte(groupInfoStr), endpointList)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, endpointList.GroupList, 2)
    assert.Equal(t, "cli.cn-xxxxx-1.xxxxx.xxx", endpointList.GroupList[0].Endpoint)
}

func TestParseEndpoints(t *testing.T) {
    endpointGroupSlice := []interface{}{
        map[string]interface{}{
            "region_id":  "cn-xxxxx-1",
            "group_id":   "test",
            "domain_url": "cli.cn-xxxxx-1.xxxxx.xxx",
        },
        map[string]interface{}{
            "region_id":  "cn-xxxxx-2",
            "group_id":   12,
            "domain_url": "cli.cn-xxxxx-2.xxxxx.xxx",
        },
    }
    endpointList := &meta.EndpointList{}
    parseEndpoints(endpointGroupSlice, endpointList)
    assert.Len(t, endpointList.GroupList, 2)
    assert.Equal(t, "test", endpointList.GroupList[0].GroupId)
    assert.Equal(t, util.NullString, endpointList.GroupList[1].GroupId)

    endpointGroupSlice = []interface{}{
        map[string]interface{}{
            "group_id":   "test",
            "domain_url": "cli.cn-xxxxx-1.xxxxx.xxx",
        },
        map[string]interface{}{
            "region_id": "cn-xxxxx-2",
            "group_id":  "test",
        },
    }
    endpointList = &meta.EndpointList{}
    parseEndpoints(endpointGroupSlice, endpointList)
    assert.Len(t, endpointList.GroupList, 0)
}

func TestParseAPIEVersions(t *testing.T) {
    versions := &meta.VersionDefinition{}
    _, err := parseAPIEVersions([]byte("test"), versions)
    assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), "[APIE_ERROR]获取服务version列表")

    data := `{"testKey":"testValue"}`
    _, err = parseAPIEVersions([]byte(data), versions)
    util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "the response body does not contain 'count' field.")))

    data = `{"count":false}`
    _, err = parseAPIEVersions([]byte(data), versions)
    util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "The value of 'count' in the response body is not float64 type.")))

    data = `{"count":2}`
    _, err = parseAPIEVersions([]byte(data), versions)
    util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "the response body does not contain 'is_multiple_version' field.")))

    data = `{"count":2, "is_multiple_version":123}`
    _, err = parseAPIEVersions([]byte(data), &meta.VersionDefinition{})
    util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "The value of 'is_multiple_version' in the response body is not bool type.")))

    data = `{"count":2, "is_multiple_version":false}`
    _, err = parseAPIEVersions([]byte(data), &meta.VersionDefinition{})
    util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "the response body does not contain 'versions' field.")))

    data = `{"count":2, "is_multiple_version":false,"versions":123}`
    _, err = parseAPIEVersions([]byte(data), &meta.VersionDefinition{})
    util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "The value of 'versions' in the response body is not an array.")))

    versions = &meta.VersionDefinition{}
    data = `{"count": 0,"versions": [],"is_multiple_version": false}`
    count, err := parseAPIEVersions([]byte(data), versions)
    assert.Nil(t, err)
    assert.Equal(t, uint16(0), count)
    assert.False(t, versions.IsMultipleVersion)

    data = `{"count": 2,"versions": [ { "name": "v2","description": "共享型"},{"name": "v3","description": "独享型"}],"is_multiple_version": true}`
    count, err = parseAPIEVersions([]byte(data), versions)
    assert.Nil(t, err)
    assert.Equal(t, uint16(2), versions.Count)
    assert.True(t, versions.IsMultipleVersion)
    assert.Len(t, versions.Versions, 2)
}

func TestParseApiEResponseBody(t *testing.T) {
    _, err := parseApiEResponseBody(nil, meta.ServiceCacheType)
    util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(responseBodyErrorPrefix[meta.ServiceCacheType], "response is null")))

    _, err = parseApiEResponseBody(&http.Response{Body: ioutil.NopCloser(bytes.NewBufferString(util.NullString))}, meta.ServiceCacheType)
    util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(responseBodyErrorPrefix[meta.ServiceCacheType], util.GetMessage(util.MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR))))

    body := "{\"error\": {\"error_code\": \"HWCloudCliTest.0005\",\"error_msg\": \"Requested resources not found.\"}}"
    resp := &http.Response{StatusCode: 403, Body: ioutil.NopCloser(bytes.NewBufferString(body))}
    _, err = parseApiEResponseBody(resp, meta.ServiceCacheType)
    util.EqualError(t, err, fmt.Sprint(util.ApiExplorerError, util.GetMessageWithOneParam(responseBodyErrorPrefix[meta.ServiceCacheType], strings.TrimSuffix(body, util.NewlineSeparator))))

    bodyByte, err := parseApiEResponseBody(&http.Response{StatusCode: 200, Body: ioutil.NopCloser(bytes.NewBufferString("test"))}, meta.ServiceCacheType)
    assert.Nil(t, err)
    assert.Equal(t, "test", string(bodyByte))
}

func TestSetParamNumRange(t *testing.T) {
    var paramTmp meta.InnerParam
    param := map[string]interface{}{minimum: float64(300)}
    setParamNumRange(param, &paramTmp)
    assert.Equal(t, float64(300), paramTmp.Minimum)
    assert.Equal(t, float64(math.MaxInt64), paramTmp.Maximum)

    paramTmp = meta.InnerParam{}
    param = map[string]interface{}{maximum: float64(300)}
    setParamNumRange(param, &paramTmp)
    assert.Equal(t, float64(300), paramTmp.Maximum)
    assert.Equal(t, float64(math.MinInt64), paramTmp.Minimum)

    paramTmp = meta.InnerParam{}
    param = map[string]interface{}{maximum: float64(300), minimum: float64(0)}
    setParamNumRange(param, &paramTmp)
    assert.Equal(t, float64(300), paramTmp.Maximum)
    assert.Equal(t, float64(0), paramTmp.Minimum)

    paramTmp = meta.InnerParam{}
    param = map[string]interface{}{maximum: 300, minimum: 0}
    setParamNumRange(param, &paramTmp)
    assert.Equal(t, float64(math.MaxInt64), paramTmp.Maximum)
    assert.Equal(t, float64(math.MinInt64), paramTmp.Minimum)
}

func TestSetParamArrayType(t *testing.T) {
    inParam := meta.InnerParam{ParamType: string(arrayType)}
    setParamArrayType(&inParam, string(integerType))
    assert.Equal(t, string(arrayType), inParam.ParamType)

    inParam.ParamType = string(arrayTempType)
    setParamArrayType(&inParam, string(arrayType))
    assert.Equal(t, fmt.Sprintf(string(arrayTempType), arrayTempType), inParam.ParamType)

    inParam.ParamType = string(arrayTempType)
    setParamArrayType(&inParam, string(stringType))
    assert.Equal(t, fmt.Sprintf(string(arrayTempType), string(stringType)), inParam.ParamType)

    inParam.ParamType = string(arrayTempType)
    setParamArrayType(&inParam, util.ParamTypeNonFlag+string(integerType))
    assert.Equal(t, fmt.Sprintf(string(arrayTempType), util.ParamTypeNonFlag+string(integerType)), inParam.ParamType)

    inParam.ParamType = string(stringType)
    setParamArrayType(&inParam, string(fileParamType))
    assert.Equal(t, string(arrayType), inParam.ParamType)
}

func
TestParseApiDetailsDate(t *testing.T) {
    definition, err := parseApiDetailsDate([]byte{'r'})
    assert.Nil(t, definition)
    assert.Contains(t, err.Error(), "获取API详情信息失败:invalid character")
}

func
TestSortParams(t *testing.T) {
    inputParams := []meta.InnerParam{
        {Position: paramPositionBody, ParamName: "testBody"},
        {Position: paramPositionPath, ParamName: "testPath"},
        {Position: paramPositionQuery, ParamName: "testQuery"},
        {Position: paramPositionHeader, ParamName: "testHeader"},
        {Position: paramPositionFormData, ParamName: "testFormData"},
        {Position: paramPositionCookie, ParamName: "testCookie"}}
    definition, err := sortParams(inputParams)
    assert.Len(t, definition, 6)
    assert.Nil(t, err)
    inputParams = []meta.InnerParam{{Position: "wrongParamPosition", ParamName: "testWrong"}}
    definition, err = sortParams(inputParams)
    assert.Empty(t, definition)
    util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_API_DETAILS_GET_FAILED_PARAM_POSITION_ERROR, "testWrong", "wrongParamPosition"))
}
