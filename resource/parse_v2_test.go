// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package resource

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"math"
	"net/http"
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
			tagRef: refPrefix + "definitions/NovaAddSecurityGroupReq",
		},
	},
}

var tempParameter2 = []interface{}{
	map[string]interface{}{
		"description": "项目ID",
		"in":          "path",
		"name":        model.ApiParamProjectId,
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
				"name":        model.ApiParamProjectId,
				"type":        "string",
			},
		},
	},
}

func TestParseAndReturnApiDefinition(t *testing.T) {
	resultMap := make(map[string]interface{})

	_, err := parseAndReturnApiDefinitionV2(resultMap)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_EMPTY_KEY_ERROR, "paths")))

	pathMap := make(map[string]interface{})
	resultMap[tagPaths] = pathMap
	_, err = parseAndReturnApiDefinitionV2(resultMap)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, "paths")))

	pathValue := make(map[string]interface{})
	pathKey := "/v1.1/{project_id}/cloudservers"
	pathMap[pathKey] = pathValue
	_, err = parseAndReturnApiDefinitionV2(resultMap)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_EMPTY_KEY_ERROR, "method")))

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
	var apiDef ApiDefinition
	dataMap := make(map[string]interface{})

	_, err := getParamObject(dataMap, &apiDef)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_EMPTY_KEY_ERROR, "paths")))

	pathsMap := make(map[string]interface{})
	dataMap[tagPaths] = pathsMap

	pathValue := make(map[string]interface{})
	pathKey := "/v1.1/{project_id}/cloudservers"
	pathsMap[pathKey] = pathValue
	_, err = getParamObject(dataMap, &apiDef)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_EMPTY_KEY_ERROR, "method")))

	pathValue[util.PostMethod] = nil
	dataMap[tagBasePath] = "/test"
	apiDef.Request.Path = util.NullString
	_, err = getParamObject(dataMap, &apiDef)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, "method")))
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
	paramMap[tagIn] = TagBody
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
	paramMap[tagName] = model.ApiParamProjectId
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
	paramMap[tagName] = model.ApiParamProjectId
	paramMap[tagRequired] = true
	paramMap[tagType] = "string"
	paramArr[0] = paramMap
	bodyParamMap := make(map[string]interface{})
	bodyParamMap[tagDescription] = "This is a auto create Body Object"
	bodyParamMap[tagIn] = "body"
	bodyParamMap[tagName] = "CreateServersReq"
	bodyParamMap[tagRequired] = true
	refMap := make(map[string]interface{})
	refMap[tagRef] = refPrefix + "definitions/CreateServersReq"
	bodyParamMap[tagSchema] = refMap
	paramArr[1] = bodyParamMap
	assembleDefinitions(resultMap)
	replaceParamReference(bodyParamMap)
	_, ok := refMap["CreateServersReq"]
	assert.True(t, ok)
	assert.Len(t, apiParamRefChain, 1)
	if len(apiParamRefChain) == 1 {
		assert.Equal(t, "#/definitions/CreateServersReq", apiParamRefChain[0])
	}
	apiParamRefChain = []string{}
}

func assembleDefinitions(resultMap map[string]interface{}) {
	definitionsMap := make(map[string]interface{})
	if resultMap == nil {
		resultMap = make(map[string]interface{})
	}
	resultMap["definitions"] = definitionsMap
	createServersReq := make(map[string]interface{})
	definitionsMap["CreateServersReq"] = createServersReq
	serverMap := make(map[string]interface{})
	createServersReq["properties"] = serverMap
	createServersReq[tagRequired] = "server"
	serverValue := make(map[string]interface{})
	serverMap["server"] = serverValue
	serverValue[tagRef] = refPrefix + "definitions/CreatePrePaidServersBody"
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
	var apiDef ApiDefinition
	apiDef.Request.Path = "/v1.1/{project_id}/cloudservers"
	setApiDefinitionRequest(&apiDef)
	assert.Equal(t, "/v1.1/{{project_id}}/cloudservers", apiDef.Request.Path)
	assert.Equal(t, "https", apiDef.Request.Scheme)

	apiDef.Request.Path = "/v1.1/{project_id}/cloudservers"
	setApiDefinitionRequest(&apiDef)
	assert.Equal(t, "/v1.1/{{project_id}}/cloudservers", apiDef.Request.Path)
	assert.Equal(t, "https", apiDef.Request.Scheme)
}

func TestGetKeyFromMap(t *testing.T) {
	tmpMap := make(map[string]interface{})

	_, err := getKeyFromMap(tmpMap)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, "paths")))

	tmpMap["paramKey1"] = "value1"
	result, err := getKeyFromMap(tmpMap)
	assert.Nil(t, err)
	assert.Equal(t, "paramKey1", result)

	tmpMap["paramKey2"] = "value2"
	_, err = getKeyFromMap(tmpMap)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, "paths")))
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

	var apiDef ApiDefinition
	methodValue, err := getOperationObject(resultMap, pathValue, &apiDef)
	assert.Nil(t, err)
	assert.Equal(t, expect, methodValue)
	delete(pathValue, util.PostMethod)

	definitionsMap := make(map[string]interface{})
	resultMap["definitions"] = definitionsMap
	expect = make(map[string]interface{})
	expect["operationId"] = "CreateServers"
	definitionsMap[util.PostMethod] = expect
	pathValue[tagRef] = refPrefix + "definitions/POST"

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
	itemsMap[config.DefaultStr] = "unavailable"
	itemsMap[tagType] = "string"
	itemsMap[minLength] = float64(0)
	itemsMap[maxLength] = float64(63)

	var inParam common.InnerParam
	inParam.Name = []string{"job_type"}
	inParam.Position = "query"
	inParam.Usage = "this is job_type description"
	inParam.ParamType = "object"
	inParam.Required = true

	var outParamsArr []common.InnerParam
	err := parseQueryItem(paramMap, inParam, &outParamsArr)
	assert.Nil(t, err)
	expect := []common.InnerParam{{Name: []string{"job_type", util.ParamArray}, Position: model.ParamPositionQuery, Default: "unavailable", MinLength: 0, MaxLength: 63, Required: true,
		ParamType: string(model.ArrayStringType), Format: "common", Usage: "this is job_type description"}}
	assert.Equal(t, expect, outParamsArr)

	itemsMap = make(map[string]interface{})
	paramMap[tagItems] = itemsMap
	itemsMap[config.DefaultStr] = "unavailable"
	itemsMap[tagType] = "float"
	itemsMap[minimum] = float64(0)
	itemsMap[maximum] = float64(63)
	err = parseQueryItem(paramMap, inParam, &outParamsArr)
	assert.Nil(t, err)
	expect = []common.InnerParam{{Name: []string{"job_type", util.ParamArray}, Position: model.ParamPositionQuery, Default: "unavailable", Minimum: 0, Maximum: 63, Required: true,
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
	itemsMap[config.DefaultStr] = "unavailable"
	itemsMap[tagType] = "string"
	itemsMap[minLength] = float64(0)
	itemsMap[maxLength] = float64(63)

	var outParamsArr []common.InnerParam
	err := setSingleLevelParamValue(paramMap, &outParamsArr, false)
	assert.Nil(t, err)
	expect := []common.InnerParam{{Name: []string{"job_type", util.ParamArray}, Position: model.ParamPositionQuery, Default: "unavailable", MinLength: 0, MaxLength: 63, Required: true,
		ParamType: string(model.ArrayStringType), Usage: "this is job_type description", CollectionFormat: "csv", Format: "common", Explode: false}}
	assert.Equal(t, expect, outParamsArr)
}

func TestParseAndReturnApiDefinitionV2(t *testing.T) {
	jsonMap := map[string]interface{}{
		"definitions": tempDefinitions,
		"paths": map[string]interface{}{
			"/v2.1/{project_id}/servers/{server_id}/action": map[string]interface{}{
				util.PostMethod: map[string]interface{}{
					"parameters": tempParameter1,
				},
				"parameters": tempParameter2[:1],
			},
		},
		"version": "2.0.1",
	}
	apiDefinition, err := parseAndReturnApiDefinitionV2(jsonMap)
	assert.Nil(t, err)
	assert.NotNil(t, apiDefinition)
	assert.Len(t, apiDefinition.Params, 3)

	jsonByte, err := util.ToEscapeByte(apiDefinition)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	except := `{"Params":[{"Name":["X-Auth-Token"],"Required":true,"Position":"header","ParamType":"string","Usage":"用户Token","Format":"common"},{"Name":["project_id"],"Required":true,"Position":"path","ParamType":"string","Usage":"项目ID","Format":"common"},{"Name":["name"],"Required":false,"Position":"body","ParamType":"string","Usage":"安全组名称","Format":"common"}],"Description":"","Request":{"Scheme":"https","Path":"/v2.1/{{project_id}}/servers/{{server_id}}/action","Method":"POST","Query":"","Body":null,"HasBodyParams":true,"XApiExplorerAuth":true,"ContentType":""},"GroupId":"","UpdateTime":0,"CLIVersion":""}`
	assert.Equal(t, except, string(jsonByte))
}

func TestParseAndReturnApiDefinitionV2_emptyPathMap(t *testing.T) {
	resultMap := make(map[string]interface{})
	pathMap := make(map[string]interface{})
	resultMap[tagPaths] = pathMap
	resultMap[model.VersionOperate] = "2.0.1"
	pathValue := make(map[string]interface{})
	pathMap["/v2.1/{project_id}/servers/{server_id}/action"] = pathValue
	pathValue[tagParameters] = tempParameter2[:2]

	methodValue := make(map[string]interface{})
	pathValue[util.PostMethod] = methodValue
	apiDefinition, err := parseAndReturnApiDefinitionV2(resultMap)
	assert.Nil(t, err)
	assert.NotNil(t, apiDefinition)
	assert.Len(t, apiDefinition.Params, 2)

	jsonByte, err := util.ToEscapeByte(apiDefinition)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	except := `{"Params":[{"Name":["project_id"],"Required":true,"Position":"path","ParamType":"string","Usage":"项目ID","Format":"common"},{"Name":["server_id"],"Required":true,"Position":"path","ParamType":"string","Usage":"弹性云服务器ID","Format":"common"}],"Description":"","Request":{"Scheme":"https","Path":"/v2.1/{{project_id}}/servers/{{server_id}}/action","Method":"POST","Query":"","Body":null,"HasBodyParams":false,"XApiExplorerAuth":true,"ContentType":""},"GroupId":"","UpdateTime":0,"CLIVersion":""}`
	assert.Equal(t, except, string(jsonByte))
}

func TestParseAndReturnApiDefinitionV2_DuplicateParameters(t *testing.T) {
	resultMap := make(map[string]interface{})
	pathMap := make(map[string]interface{})
	resultMap[tagPaths] = pathMap
	resultMap[model.VersionOperate] = "2.0.1"
	pathValue := make(map[string]interface{})
	pathMap["/v2.1/{project_id}/servers/{server_id}/action"] = pathValue
	pathValue[tagParameters] = tempParameter2
	methodValue := make(map[string]interface{})
	pathValue[util.PostMethod] = methodValue
	methodValue[tagParameters] = tempParameter1
	resultMap["definitions"] = tempDefinitions

	apiDefinition, err := parseAndReturnApiDefinitionV2(resultMap)
	assert.Nil(t, err)
	assert.NotNil(t, apiDefinition)
	assert.Len(t, apiDefinition.Params, 4)

	jsonByte, err := util.ToEscapeByte(apiDefinition)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	except := `{"Params":[{"Name":["X-Auth-Token"],"Required":true,"Position":"header","ParamType":"string","Usage":"用户Token","Format":"common"},{"Name":["project_id"],"Required":true,"Position":"path","ParamType":"string","Usage":"项目ID","Format":"common"},{"Name":["server_id"],"Required":true,"Position":"path","ParamType":"string","Usage":"弹性云服务器ID","Format":"common"},{"Name":["name"],"Required":false,"Position":"body","ParamType":"string","Usage":"安全组名称","Format":"common"}],"Description":"","Request":{"Scheme":"https","Path":"/v2.1/{{project_id}}/servers/{{server_id}}/action","Method":"POST","Query":"","Body":null,"HasBodyParams":true,"XApiExplorerAuth":true,"ContentType":""},"GroupId":"","UpdateTime":0,"CLIVersion":""}`
	assert.Equal(t, except, string(jsonByte))
}

func prepareResponseForTest(url string) (*http.Response, error) {
	request, err := http.NewRequest("GET", url, bytes.NewBuffer([]byte(util.NullString)))
	if err != nil {
		return nil, err
	}
	return model.SendRequest(request, 0, false)
}

func TestSetParamDefault(t *testing.T) {
	nextParam := map[string]interface{}{"default": nil}
	var paramTmp *common.InnerParam
	setParamDefault(nextParam, paramTmp)
	assert.Nil(t, paramTmp)
}

func TestCheckMapAllKeyIsEmpty(t *testing.T) {
	newMap := map[string]interface{}{"test1": "aaa", util.NullString: 12, "test3": false}
	isNotEmpty := mapAllKeyIsNullString(newMap)
	assert.False(t, isNotEmpty)
	newMap = map[string]interface{}{util.NullString: "aaa"}
	isNotEmpty = mapAllKeyIsNullString(newMap)
	assert.True(t, isNotEmpty)
}

func TestChangeParamType(t *testing.T) {
	paramMap := map[string]interface{}{typeStr: "string"}
	changeParamType(tagNot, paramMap)
	assert.Equal(t, util.ParamTypeNonFlag+"string", paramMap[typeStr])
}

func TestChangeParamName(t *testing.T) {
	paramMap := map[string]interface{}{}
	paramName := changeParamName(paramMap, "test")
	assert.Equal(t, "test", paramName)
	paramMap[TagXml] = map[string]interface{}{tagName: "paramName"}
	paramName = changeParamName(paramMap, "test")
	assert.Equal(t, "paramName", paramName)
}

func TestSwaggerStyle(t *testing.T) {
	paramMap := map[string]interface{}{tagStyle: "test"}
	inParam := &common.InnerParam{}
	swaggerStyle(paramMap, inParam)
	assert.Equal(t, "test", inParam.Style)

	delete(paramMap, tagStyle)
	inParam.Position = model.ParamPositionPath
	swaggerStyle(paramMap, inParam)
	assert.Equal(t, util.Swag3StyleSimple, inParam.Style)
	assert.False(t, inParam.Explode)

	inParam.Position = model.ParamPositionQuery
	swaggerStyle(paramMap, inParam)
	assert.Equal(t, util.Swag3StyleForm, inParam.Style)
	assert.True(t, inParam.Explode)

	paramMap[tagExplode] = false
	swaggerStyle(paramMap, inParam)
	assert.Equal(t, util.Swag3StyleForm, inParam.Style)
	assert.False(t, inParam.Explode)
}

func TestGetBodyParam(t *testing.T) {
	paramArr := []interface{}{"test"}
	bodyParams, err := getBodyParam(paramArr)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, tagParameters)))
	assert.Len(t, bodyParams, 0)

	paramArr = []interface{}{map[string]interface{}{tagIn: model.ParamPositionPath}, map[string]interface{}{tagIn: model.ParamPositionHeader}}
	bodyParams, err = getBodyParam(paramArr)
	assert.Nil(t, err)
	assert.Len(t, bodyParams, 0)

	paramArr = []interface{}{map[string]interface{}{tagIn: model.ParamPositionPath}, map[string]interface{}{tagIn: model.ParamPositionHeader}}
	bodyParams, err = getBodyParam(paramArr)
	assert.Nil(t, err)
	assert.Len(t, bodyParams, 0)

	paramArr = []interface{}{map[string]interface{}{tagRef: "#/parameters/test", "test": map[string]interface{}{
		tagIn: model.ParamPositionBody, tagSchema: map[string]interface{}{tagType: string(model.ObjectType)}}}}
	bodyParams, err = getBodyParam(paramArr)
	assert.Nil(t, err)
	assert.Len(t, bodyParams, 1)
	except := []common.InnerParam{{Name: []string{"test"}, Required: true, Position: TagBody, Format: common.CommonFormat, IsPlaceholder: true, ParamType: string(model.ObjectType)}}
	assert.Equal(t, except, bodyParams)
}

func TestGetBodyParamMap(t *testing.T) {
	paramArr := []interface{}{"test"}
	bodyParam := common.InnerParam{Required: true}
	bodyParamMap, err := getBodyParamMap(paramArr, &bodyParam)
	assert.Nil(t, bodyParamMap)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, tagParameters)))

	paramArr = []interface{}{map[string]interface{}{tagRef: "test"}}
	bodyParamMap, err = getBodyParamMap(paramArr, &bodyParam)
	assert.Nil(t, bodyParamMap)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_PARAM_VALUE_MISSING_ERROR, tagRef)))

	paramArr = []interface{}{map[string]interface{}{"tagRef": "test"}}
	bodyParamMap, err = getBodyParamMap(paramArr, &bodyParam)
	assert.Nil(t, bodyParamMap)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_PARAM_VALUE_MISSING_ERROR, "position")))

	paramArr = []interface{}{map[string]interface{}{tagIn: model.ParamPositionBody}, map[string]interface{}{tagIn: model.ParamPositionHeader}}
	bodyParamMap, err = getBodyParamMap(paramArr, &bodyParam)
	assert.Nil(t, bodyParamMap)
	assert.Nil(t, err)

	schemaMap := map[string]interface{}{tagType: string(model.ObjectType)}
	refMap := map[string]interface{}{tagIn: model.ParamPositionBody, tagSchema: schemaMap}
	paramArr = []interface{}{map[string]interface{}{tagRef: "#/parameters/test", "test": refMap}}
	bodyParamMap, err = getBodyParamMap(paramArr, &bodyParam)
	assert.Nil(t, err)
	assert.Equal(t, schemaMap, bodyParamMap)
	assert.Equal(t, "test", bodyParam.GetParamName())
	assert.True(t, bodyParam.IsPlaceholder)

	refMap[tagName] = "testA"
	paramArr = []interface{}{map[string]interface{}{tagRef: "#/parameters/test", "test": refMap}}
	bodyParamMap, err = getBodyParamMap(paramArr, &bodyParam)
	assert.Nil(t, err)
	assert.Equal(t, schemaMap, bodyParamMap)
	assert.Equal(t, "testA", bodyParam.GetParamName())
	assert.True(t, bodyParam.IsPlaceholder)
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

func TestSetObjectBodyParamName(t *testing.T) {
	innerParam := common.InnerParam{Name: []string{"test"}, ParamType: string(model.StringType), Position: TagBody, IsPlaceholder: true}
	setParamPlaceholder(&innerParam, "testA")
	assert.Equal(t, "testA", innerParam.GetParamName())
	assert.True(t, innerParam.IsPlaceholder)
	innerParam.IsPlaceholder = false
	setParamPlaceholder(&innerParam, "testB")
	assert.Equal(t, "testA", innerParam.GetParamName())
	assert.False(t, innerParam.IsPlaceholder)
}

func TestSetOtherParamInBody(t *testing.T) {
	paramMap := map[string]interface{}{tagDescription: "test String", typeStr: string(model.StringType)}
	inParam := common.InnerParam{Name: []string{"testParam"}, Required: true}
	var outParamArr []common.InnerParam
	err := setOtherParamInBody(paramMap, true, inParam, &outParamArr)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, outParamArr, 1)

	paramMap = map[string]interface{}{tagDescription: "test Enum", typeStr: string(model.StringType), tagEnum: []interface{}{"aaa", "bbb"}}
	inParam = common.InnerParam{Name: []string{"testParam2"}, Required: true}
	err = setOtherParamInBody(paramMap, true, inParam, &outParamArr)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, outParamArr, 2)

	paramMap = map[string]interface{}{tagItems: map[string]interface{}{"testC": "string"}, typeStr: string(model.ArrayType)}
	inParam = common.InnerParam{Name: []string{"testParam3"}, Required: false, ParamType: string(model.ObjectType)}
	err = setOtherParamInBody(paramMap, false, inParam, &outParamArr)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, outParamArr, 3)
}

func TestSetOtherParamInBodyOneOf(t *testing.T) {
	paramMap := map[string]interface{}{
		TagOneOf: []interface{}{
			map[string]interface{}{
				tagRef: refPrefix + "components/schemas/code",
				"code": map[string]interface{}{
					tagDescription: "test param three",
					tagProperties: map[string]interface{}{
						"aaa": map[string]interface{}{tagDescription: "test one", "type": "string"},
						"bbb": map[string]interface{}{tagDescription: "test two", "type": "string"}},
					tagRequired: []interface{}{"aaa"},
					tagType:     tagObject}},
			map[string]interface{}{
				tagRef: refPrefix + "components/schemas/art",
				"art": map[string]interface{}{
					tagAdditionalProperties: map[string]interface{}{
						tagProperties: map[string]interface{}{
							"ddd": map[string]interface{}{tagDescription: "test three", "type": "string"},
							"eee": map[string]interface{}{tagDescription: "test four", "type": "string"}},
						tagRequired: []interface{}{"ddd"},
						tagType:     tagObject}},
			}},
		tagDescription: "test OneOf"}
	inParam := common.InnerParam{Name: []string{"testParam4"}, Required: true}
	var oneOfOutParamArr []common.InnerParam
	err := setOtherParamInBody(paramMap, false, inParam, &oneOfOutParamArr)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, oneOfOutParamArr, 4)
}

func TestSetOtherParamInBodyAnyOf(t *testing.T) {
	paramMap := map[string]interface{}{
		TagAnyOf: []interface{}{
			map[string]interface{}{
				tagRef: refPrefix + "components/schemas/action",
				"action": map[string]interface{}{
					tagDescription: "test param three",
					tagProperties: map[string]interface{}{
						"eee": map[string]interface{}{tagDescription: "test one", "type": "string"},
						"fff": map[string]interface{}{tagDescription: "test two", "type": "string"}},
					tagRequired: []interface{}{"eee"},
					tagType:     tagObject}},
			map[string]interface{}{
				tagRef: refPrefix + "components/schemas/volume",
				"volume": map[string]interface{}{
					tagAdditionalProperties: map[string]interface{}{
						tagProperties: map[string]interface{}{
							"ggg": map[string]interface{}{tagDescription: "test three", "type": "string"}},
						tagRequired: []interface{}{"ggg"},
						tagType:     tagObject}},
			}},
		tagDescription: "test AnyOf"}
	inParam := common.InnerParam{Name: []string{"testParam5"}, Required: true}
	var allOfOutParamArr []common.InnerParam
	err := setOtherParamInBody(paramMap, false, inParam, &allOfOutParamArr)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, allOfOutParamArr, 3)
}

func TestWhetherSetParamType(t *testing.T) {
	paramMap := map[string]interface{}{
		tagItems: map[string]interface{}{
			tagRef:  refPrefix + "components/schemas/CreateMeetingResourceItem",
			typeStr: "object",
		},
		typeStr: "array",
	}
	setParamType := whetherSetParamType(paramMap)
	assert.False(t, setParamType)
	paramMap = map[string]interface{}{
		tagIn:   "query",
		typeStr: "array",
	}
	setParamType = whetherSetParamType(paramMap)
	assert.True(t, setParamType)
	paramMap = map[string]interface{}{
		tagIn: "query",
		tagSchema: map[string]interface{}{
			tagItems: map[string]interface{}{
				tagRef:  refPrefix + "components/schemas/CreateMeetingResourceItem",
				typeStr: "object",
			},
			typeStr: "array",
		},
	}
	setParamType = whetherSetParamType(paramMap)
	assert.False(t, setParamType)
}

func TestSetParamTypeAndRange_FromSchema(t *testing.T) {
	paramTmp := &common.InnerParam{}
	paramMap := map[string]interface{}{
		tagSchema: map[string]interface{}{
			typeStr: "object",
		},
	}
	setParamTypeAndRange(paramMap, paramTmp, true)
	assert.Equal(t, "object", paramTmp.ParamType)
}

func TestSetParamTypeAndRange_TagRef(t *testing.T) {
	paramTmp := &common.InnerParam{}
	paramMap := map[string]interface{}{
		tagSchema: map[string]interface{}{
			tagRef: refPrefix + "components/schemas/CreateMeetingResourceItem",
			"CreateMeetingResourceItem": map[string]interface{}{
				typeStr: "string",
			},
		},
	}
	setParamTypeAndRange(paramMap, paramTmp, true)
	assert.Equal(t, "string", paramTmp.ParamType)
}

func TestSetParamTypeAndRange_NoChangeType(t *testing.T) {
	paramTmp := &common.InnerParam{}
	paramMap := map[string]interface{}{
		tagSchema: map[string]interface{}{
			tagRef: refPrefix + "components/schemas/CreateMeetingResourceItem",
		},
	}
	setParamTypeAndRange(paramMap, paramTmp, true)
	assert.Equal(t, util.NullString, paramTmp.ParamType)
}

func TestSetParamTypeAndRange_TypeIsNuLL(t *testing.T) {
	paramTmp := &common.InnerParam{}
	paramMap := map[string]interface{}{
		typeStr: util.NullString,
	}
	setParamTypeAndRange(paramMap, paramTmp, true)
	assert.Equal(t, util.NullString, paramTmp.ParamType)
}

func TestSetParamTypeAndRange_SingleArray(t *testing.T) {
	paramTmp := &common.InnerParam{}
	paramMap := map[string]interface{}{typeStr: "array"}
	setParamTypeAndRange(paramMap, paramTmp, true)
	assert.Equal(t, string(model.ArrayTempType), paramTmp.ParamType)
}

func TestSetParamTypeAndRange_ComplexArray(t *testing.T) {
	paramTmp := &common.InnerParam{ParamType: "array<%s>"}
	paramMap := map[string]interface{}{typeStr: "array"}
	setParamTypeAndRange(paramMap, paramTmp, true)
	assert.Equal(t, "array<array<%v>>", paramTmp.ParamType)
}

func TestReplaceReference_AllOff(t *testing.T) {
	err := getCreateEnvironmentData()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramMap := map[string]interface{}{
		tagSchema: map[string]interface{}{
			tagRef: refPrefix + "components/schemas/release_policy_view",
		},
	}
	replaceReference(paramMap)
	assert.Len(t, paramMap[tagSchema].(map[string]interface{}), 2)
	assert.Len(t, paramMap[tagSchema].(map[string]interface{})["release_policy_view"].(map[string]interface{}), 3)
}

func getCreateEnvironmentData() error {
	bodyByte := "{\"name\":\"CreateEnvironment\",\"product_short\":\"HWCloudCliTestTriple\",\"paths\":{\"/v2/{project_id}/cas/environments\":" +
		"{\"post\":{\"description\":\"测试allOf\",\"operationId\":\"CreateEnvironment\",\"requestBody\":{\"content\":{\"application/json\"" +
		":{\"schema\":{\"$ref\":\"#/components/schemas/release_policy_view\"}}}},\"responses\":{\"200\":{\"description\":\"操作成功。\"," +
		"\"content\":{\"application/json\":{\"schema\":{\"$ref\":\"#/components/schemas/ResponseBody\"}}}}}}}},\"version\":\"3.0.1\",\"" +
		"components\":{\"schemas\":{\"ErrorInfo\":{\"properties\":{\"code\":{\"type\":\"string\"},\"reason\":{\"type\":\"string\"}}}," +
		"\"TagsForListVolumes\":{\"required\":[\"key\",\"values\"],\"type\":\"object\",\"properties\":{\"key\":{\"type\":\"string\"}," +
		"\"values\":{\"type\":\"array\",\"items\":{\"type\":\"string\"}}}},\"CreateSnapshotOption\":{\"required\":[\"volume_id\"]," +
		"\"type\":\"object\",\"properties\":{\"volume_id\":{\"type\":\"string\"},\"force\":{\"type\":\"boolean\"},\"metadata\":{\"type\":" +
		"\"object\",\"additionalProperties\":{\"type\":\"string\"}},\"description\":{\"maxLength\":255,\"minLength\":0,\"type\":\"string\"}," +
		"\"name\":{\"maxLength\":255,\"minLength\":0,\"type\":\"string\"}}},\"ListVolumesByTagsRequestBody\":{\"required\":[\"action\",\"tags\"]," +
		"\"type\":\"object\",\"properties\":{\"action\":{\"type\":\"string\",\"enum\":[\"filter\"],\"default\":\"filter\"},\"limit\":" +
		"{\"maximum\":1000,\"minimum\":1,\"type\":\"integer\",\"format\":\"int32\"},\"matches\":{\"type\":\"array\",\"items\":" +
		"{\"$ref\":\"#/components/schemas/Match\"}},\"offset\":{\"type\":\"integer\",\"format\":\"int32\",\"default\":0},\"tags\":" +
		"{\"type\":\"array\",\"items\":{\"$ref\":\"#/components/schemas/TagsForListVolumes\"}}}},\"Match\":{\"required\":[\"key\",\"value\"]," +
		"\"type\":\"object\",\"properties\":{\"key\":{\"type\":\"string\",\"enum\":[\"resource_name\",\"service_type\"]},\"value\":" +
		"{\"type\":\"string\"}}},\"BssParamForCreateVolume\":{\"type\":\"object\",\"required\":[\"chargingMode\",\"periodNum\"]," +
		"\"properties\":{\"chargingMode\":{\"type\":\"string\",\"enum\":[\"postPaid\",\"prePaid\"],\"default\":\"postPaid\"}," +
		"\"isAutoPay\":{\"type\":\"string\",\"enum\":[\"true\",\"false\"],\"default\":\"false\"},\"isAutoRenew\":{\"type\":\"string\"," +
		"\"enum\":[\"true\",\"false\"],\"default\":\"false\"},\"periodNum\":{\"type\":\"integer\",\"format\":\"int32\"},\"periodType\":" +
		"{\"type\":\"string\",\"enum\":[\"month\",\"year\"]}}},\"release_policy_view\":{\"type\":\"object\",\"properties\":{\"artifact\":" +
		"{\"$ref\":\"#/components/schemas/CreateSnapshotOption\"},\"policy\":{\"allOf\":[{\"$ref\":\"#/components/schemas/BssParamForCreateVolume\"}," +
		"{\"$ref\":\"#/components/schemas/ListVolumesByTagsRequestBody\"}]}},\"example\":{\"artifact\":{\"volume_id\":\"SourcePackageArtifact\"," +
		"\"force\":false,\"metadata\":{\"look\":\"what\",\"hear\":\"where\"},\"name\":\"package\"},\"policy\":" +
		"{\"0692919b-b236-4d3b-9627-72b1d5c3582a\":{\"releasing\":true},\"53e6672b-fca7-49ce-9e06-b93f80fc3798\":{\"releasing\":false}," +
		"\"53e6672b-fca7-49ce-9e06-b93f80fc3799\":{\"weight\":60}}}},\"ResponseBody\":{\"type\":\"object\",\"properties\":{\"error\":" +
		"{\"$ref\":\"#/components/schemas/ErrorInfo\"},\"result\":{\"type\":\"object\"},\"status\":{\"type\":\"string\"}}}}},\"consumes\":" +
		"\"\",\"parameters\":null,\"schemes\":[\"HTTPS\"],\"info_version\":\"v1\",\"method\":\"\"}"
	var dataMap = make(map[string]interface{})
	if err := util.ConvertStrToMap(bodyByte, &dataMap); err != nil {
		return err
	}
	apiParamMap = dataMap
	return nil
}

func TestReplaceReference_OneOff(t *testing.T) {
	err := getUpdateComponentData()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramMap := map[string]interface{}{
		tagSchema: map[string]interface{}{
			tagRef: refPrefix + "components/schemas/component_modify",
		},
	}
	replaceReference(paramMap)
	assert.Len(t, paramMap[tagSchema].(map[string]interface{}), 2)
	assert.Len(t, paramMap[tagSchema].(map[string]interface{})["component_modify"].(map[string]interface{}), 2)
}

func getUpdateComponentData() error {
	bodyByte := "{\"name\":\"UpdateComponent\",\"product_short\":\"HWCloudCliTestTriple\",\"paths\":{\"/v2/{project_id}/cas" +
		"/applications/{application_id}/components/{component_id}\":{\"put\":{\"operationId\":\"UpdateComponent\",\"parameters\":" +
		"[{\"$ref\":\"#/components/parameters/application_id\"},{\"$ref\":\"#/components/parameters/component_id\"}],\"requestBody\":" +
		"{\"content\":{\"application/json\":{\"schema\":{\"$ref\":\"#/components/schemas/component_modify\"}}}},\"responses\":{\"200\":" +
		"{\"content\":{\"application/json\":{\"schema\":{\"$ref\":\"#/components/schemas/ResponseBody\"}}}}}}}},\"definitions\":null," +
		"\"security_definitions\":null,\"version\":\"3.0.1\",\"components\":{\"schemas\":{\"source_code\":{\"type\":\"object\",\"required\":" +
		"[\"repo_url\",\"repo_type\",\"repo_auth\",\"name\"],\"properties\":{\"name\":{\"type\":\"string\",\"maxLength\":256},\"repo_type\":" +
		"{\"$ref\":\"#/components/schemas/source_repo_type\"},\"repo_url\":{\"type\":\"string\",\"maxLength\":256},\"repo_ref\":{\"type\":\"string\"," +
		"\"maxLength\":32},\"repo_auth\":{\"type\":\"string\",\"maxLength\":32}}},\"error_response\":{\"type\":\"object\",\"properties\":" +
		"{\"error_code\":{\"type\":\"string\"},\"error_message\":{\"type\":\"string\"}}},\"source_kind\":{\"type\":\"string\",\"enum\":" +
		"[\"code\",\"artifact\"]},\"ErrorInfo\":{\"properties\":{\"code\":{\"type\":\"string\"},\"reason\":{\"type\":\"string\"}}}," +
		"\"source_object\":{\"type\":\"object\",\"properties\":{\"kind\":{\"$ref\":\"#/components/schemas/source_kind\"},\"spec\":" +
		"{\"oneOf\":[{\"$ref\":\"#/components/schemas/source_package_artifact\"},{\"$ref\":\"#/components/schemas/source_code\"}]}}," +
		"\"example\":{\"kind\":\"artifact\",\"spec\":{\"storage\":\"swr\",\"type\":\"pacakge\",\"url\":\"xxx.jar\",\"auth\":\"iam\"}}}," +
		"\"source_package_artifact\":{\"type\":\"object\",\"required\":[\"storage\",\"type\",\"url\",\"name\"],\"properties\":{\"name\":" +
		"{\"type\":\"string\",\"maxLength\":256},\"storage\":{\"type\":\"string\",\"enum\":[\"swr\",\"obs\"]},\"type\":{\"type\":\"string\"," +
		"\"enum\":[\"package\"]},\"url\":{\"type\":\"string\"},\"auth\":{\"type\":\"string\"}}},\"component_modify\":{\"type\":\"object\"," +
		"\"properties\":{\"name\":{\"type\":\"string\",\"maxLength\":64},\"description\":{\"type\":\"string\",\"maxLength\":128},\"source\":" +
		"{\"$ref\":\"#/components/schemas/source_object\"},\"build\":{\"$ref\":\"#/components/schemas/build\"}}},\"source_repo_type\":" +
		"{\"type\":\"string\"},\"build\":{\"type\":\"object\",\"properties\":{\"parameters\":{\"type\":\"object\",\"properties\":" +
		"{\"build_cmd\":{\"type\":\"string\"},\"dockerfile_path\":{\"type\":\"string\"},\"artifact_namespace\":{\"type\":\"string\",\"maxLength\":64}}}}}," +
		"\"ResponseBody\":{\"type\":\"object\",\"properties\":{\"error\":{\"$ref\":\"#/components/schemas/ErrorInfo\"},\"result\":" +
		"{\"type\":\"object\"},\"status\":{\"type\":\"string\"}}}}},\"consumes\":\"\",\"parameters\":null,\"schemes\":[\"HTTPS\"]," +
		"\"info_version\":\"v1\",\"method\":\"\"}"
	var dataMap = make(map[string]interface{})
	if err := util.ConvertStrToMap(bodyByte, &dataMap); err != nil {
		return err
	}
	apiParamMap = dataMap
	return nil
}

func TestReplaceReference_AnyOf(t *testing.T) {
	err := getStartInstanceData()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramMap := map[string]interface{}{
		tagItems: map[string]interface{}{
			tagRef:  refPrefix + "components/parameters/" + model.ApiParamProjectId,
			typeStr: "object",
		},
		typeStr: "array",
	}
	replaceReference(paramMap)
	assert.Len(t, paramMap[tagItems].(map[string]interface{}), 3)
	assert.NotNil(t, paramMap[tagItems].(map[string]interface{})[model.ApiParamProjectId])
	assert.Len(t, paramMap[tagItems].(map[string]interface{})[model.ApiParamProjectId].(map[string]interface{}), 5)

	paramMap = map[string]interface{}{tagSchema: map[string]interface{}{tagRef: refPrefix + "components/schemas/instance_action"}}
	replaceReference(paramMap)
	assert.Len(t, paramMap[tagSchema].(map[string]interface{}), 2)
	assert.NotNil(t, paramMap[tagSchema].(map[string]interface{})["instance_action"])
	assert.Len(t, paramMap[tagSchema].(map[string]interface{})["instance_action"].(map[string]interface{}), 3)
}

func getStartInstanceData() error {
	bodyByte := "{\"name\":\"StartInstance\",\"summary\":\"对组件实例的操作\",\"product_short\":\"HWCloudCliTestTriple\"," +
		"\"paths\":{\"/v2/{project_id}/cas/applications/components/instances/action\":{\"post\":{\"tags\":[\"实例\"],\"summary\":\"对组件实例的操作\"," +
		"\"description\":\"测试anyOf\",\"operationId\":\"StartInstance\",\"parameters\":[{\"$ref\":\"#/components/parameters/auth-token\"}," +
		"{\"$ref\":\"#/components/parameters/project_id\"}],\"requestBody\":{\"content\":{\"application/json\":{\"schema\":" +
		"{\"$ref\":\"#/components/schemas/instance_action\"}}}},\"responses\":{\"200\":{\"description\":\"操作成功。\",\"content\":{\"application/json\":" +
		"{\"schema\":{\"$ref\":\"#/components/schemas/ResponseBody\"}}}}},\"x-apiexplorer-hide\":\"false\",\"x-is-registered\":\"Y\"}}},\"definitions\":null," +
		"\"security_definitions\":null,\"version\":\"3.0.1\",\"components\":{\"schemas\":{\"ErrorInfo\":{\"properties\":{\"code\":{\"type\":\"string\"}," +
		"\"reason\":{\"type\":\"string\"}}},\"TagsForListVolumes\":{\"required\":[\"key\",\"values\"],\"type\":\"object\",\"properties\":" +
		"{\"key\":{\"type\":\"string\",\"description\":\"标签键。\"},\"values\":{\"type\":\"array\",\"items\":{\"type\":\"string\"}}}}," +
		"\"CreateSnapshotOption\":{\"required\":[\"volume_id\"],\"type\":\"object\",\"properties\":{\"volume_id\":{\"type\":\"string\"}," +
		"\"force\":{\"type\":\"boolean\"},\"metadata\":{\"type\":\"object\",\"additionalProperties\":{\"type\":\"string\"}}}}," +
		"\"ListVolumesByTagsRequestBody\":{\"required\":[\"action\",\"tags\"],\"type\":\"object\",\"properties\":{\"action\":{\"type\":\"string\"}," +
		"\"limit\":{\"type\":\"integer\",\"format\":\"int32\",\"default\":1000},\"matches\":{\"type\":\"array\",\"items\":" +
		"{\"$ref\":\"#/components/schemas/Match\"}}}},\"Match\":{\"required\":[\"key\",\"value\"],\"type\":\"object\",\"properties\":" +
		"{\"key\":{\"type\":\"string\"},\"value\":{\"type\":\"string\"}}},\"BssParamForCreateVolume\":{\"type\":\"object\",\"required\":" +
		"[\"chargingMode\",\"periodNum\"],\"properties\":{\"chargingMode\":{\"type\":\"string\"},\"isAutoPay\":{\"type\":\"string\"}}}," +
		"\"ResponseBody\":{\"type\":\"object\",\"properties\":{\"error\":{\"$ref\":\"#/components/schemas/ErrorInfo\"},\"result\":{\"type\":\"object\"}," +
		"\"status\":{\"type\":\"string\"}}},\"instance_action\":{\"type\":\"object\",\"required\":[\"action\"],\"properties\":{\"action\":{\"anyOf\":" +
		"[{\"$ref\":\"#/components/schemas/CreateSnapshotOption\"},{\"$ref\":\"#/components/schemas/BssParamForCreateVolume\"}," +
		"{\"$ref\":\"#/components/schemas/ListVolumesByTagsRequestBody\"}]}}}},\"parameters\":{\"auth-token\":{\"name\":\"X-Auth-Token\"," +
		"\"in\":\"header\",\"required\":true,\"schema\":{\"type\":\"string\"}},\"project_id\":" +
		"{\"name\":\"project_id\",\"in\":\"path\",\"description\":\"ID。\",\"required\":true,\"schema\":{\"type\":\"string\"}}}}," +
		"\"consumes\":\"\",\"parameters\":null,\"schemes\":[\"HTTPS\"],\"host\":\"testHost\",\"info_version\":\"v1\",\"method\":\"\"}"
	var dataMap = make(map[string]interface{})
	err := util.ConvertStrToMap(bodyByte, &dataMap)
	if err == nil {
		apiParamMap = dataMap
	}

	return err
}

func TestSetParamInfo(t *testing.T) {
	paramMap := map[string]interface{}{
		"in":               "header",
		"name":             "test",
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
	param := &common.InnerParam{Required: false}
	setParamInfo(paramMap, param, false)
	assert.Equal(t, "test", param.GetParamName())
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
	param = &common.InnerParam{Required: false}
	setParamInfo(paramMap, param, true)
	assert.Equal(t, "id", param.GetParamName())
	assert.Equal(t, "path", param.Position)
	assert.Equal(t, "form", param.Style)
	assert.True(t, param.Explode)
}

func TestSetParamFormat(t *testing.T) {
	nextParam := map[string]interface{}{
		tagFormat: common.PasswordFormat,
	}
	paramTmp := &common.InnerParam{}
	setParamFormat(nextParam, paramTmp)
	assert.Equal(t, common.PasswordFormat, paramTmp.Format)

	paramTmp.Format = common.CommonFormat
	nextParam = map[string]interface{}{
		tagXObfuscated: false,
	}
	setParamFormat(nextParam, paramTmp)
	assert.Equal(t, common.CommonFormat, paramTmp.Format)

	paramTmp.Format = common.CommonFormat
	nextParam = map[string]interface{}{
		tagXObfuscated: true,
	}
	setParamFormat(nextParam, paramTmp)
	assert.Equal(t, common.PasswordFormat, paramTmp.Format)
}

func TestSetParamNumRange(t *testing.T) {
	var paramTmp common.InnerParam
	param := map[string]interface{}{minimum: float64(300)}
	setParamNumRange(param, &paramTmp)
	assert.Equal(t, float64(300), paramTmp.Minimum)
	assert.Equal(t, float64(math.MaxInt64), paramTmp.Maximum)

	paramTmp = common.InnerParam{}
	param = map[string]interface{}{maximum: float64(300)}
	setParamNumRange(param, &paramTmp)
	assert.Equal(t, float64(300), paramTmp.Maximum)
	assert.Equal(t, float64(math.MinInt64), paramTmp.Minimum)

	paramTmp = common.InnerParam{}
	param = map[string]interface{}{maximum: float64(300), minimum: float64(0)}
	setParamNumRange(param, &paramTmp)
	assert.Equal(t, float64(300), paramTmp.Maximum)
	assert.Equal(t, float64(0), paramTmp.Minimum)

	paramTmp = common.InnerParam{}
	param = map[string]interface{}{maximum: 300, minimum: 0}
	setParamNumRange(param, &paramTmp)
	assert.Equal(t, float64(math.MaxInt64), paramTmp.Maximum)
	assert.Equal(t, float64(math.MinInt64), paramTmp.Minimum)
}

func TestSetParamArrayType(t *testing.T) {
	inParam := common.InnerParam{ParamType: string(model.ArrayType)}
	setParamArrayType(&inParam, string(model.IntegerType))
	assert.Equal(t, string(model.ArrayType), inParam.ParamType)

	inParam.ParamType = string(model.ArrayTempType)
	setParamArrayType(&inParam, string(model.ArrayType))
	assert.Equal(t, fmt.Sprintf(string(model.ArrayTempType), model.ArrayTempType), inParam.ParamType)

	inParam.ParamType = string(model.ArrayTempType)
	setParamArrayType(&inParam, string(model.StringType))
	assert.Equal(t, fmt.Sprintf(string(model.ArrayTempType), string(model.StringType)), inParam.ParamType)

	inParam.ParamType = string(model.ArrayTempType)
	setParamArrayType(&inParam, util.ParamTypeNonFlag+string(model.IntegerType))
	assert.Equal(t, fmt.Sprintf(string(model.ArrayTempType), util.ParamTypeNonFlag+string(model.IntegerType)), inParam.ParamType)

	inParam.ParamType = string(model.StringType)
	setParamArrayType(&inParam, string(model.FileType))
	assert.Equal(t, string(model.ArrayType), inParam.ParamType)
}

func TestSortParams(t *testing.T) {
	inputParams := []common.InnerParam{
		{Position: model.ParamPositionBody, Name: []string{"testBody"}},
		{Position: model.ParamPositionPath, Name: []string{"testPath"}},
		{Position: model.ParamPositionQuery, Name: []string{"testQuery"}},
		{Position: model.ParamPositionHeader, Name: []string{"testHeader"}},
		{Position: model.ParamPositionFormData, Name: []string{"testFormData"}},
		{Position: model.ParamPositionCookie, Name: []string{"testCookie"}}}
	definition, err := sortParams(inputParams)
	assert.Len(t, definition, 6)
	assert.Nil(t, err)
	inputParams = []common.InnerParam{{Position: "wrongParamPosition", Name: []string{"testWrong"}}}
	definition, err = sortParams(inputParams)
	assert.Empty(t, definition)
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_API_DETAILS_GET_FAILED_PARAM_POSITION_ERROR, "testWrong", "wrongParamPosition"))
}

func TestIsEmptyParamName(t *testing.T) {
	param := common.InnerParam{Name: []string{}, IsPlaceholder: false}
	assert.True(t, isEmptyParamName(&param))
	param = common.InnerParam{Name: []string{"test"}, IsPlaceholder: true}
	assert.True(t, isEmptyParamName(&param))
}

func TestSetParamName(t *testing.T) {
	param := common.InnerParam{Name: []string{}, IsPlaceholder: false}
	setParamName(&param, "test")
	assert.Equal(t, "test", param.GetParamName())

	param = common.InnerParam{Name: []string{"testA"}, IsPlaceholder: true}
	setParamName(&param, "testB")
	assert.Equal(t, "testB", param.GetParamName())

	param = common.InnerParam{Name: []string{"testB"}, IsPlaceholder: false}
	setParamName(&param, "testC")
	assert.Equal(t, "testB.testC", param.GetParamName())
}
