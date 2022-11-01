// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"math"
	"net/http"
	"strconv"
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
	refMap[tagRef] = refPrefix + "definitions/CreateServersReq"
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
	bodyMap := make(map[string]interface{})
	var apiDef meta.ApiDefinition

	apiDef.Request.Path = "/v1.1/{project_id}/cloudservers"
	setApiDefinitionRequest(bodyMap, &apiDef)
	assert.Equal(t, "/v1.1/{{project_id}}/cloudservers", apiDef.Request.Path)
	assert.Equal(t, "https", apiDef.Request.Scheme)

	testMap := make(map[string]interface{})
	testMap["test"] = "testValue"
	bodyMap[model.ParamPositionBody] = testMap
	apiDef.Request.Path = "/v1.1/{project_id}/cloudservers"
	setApiDefinitionRequest(bodyMap, &apiDef)
	assert.Equal(t, "/v1.1/{{project_id}}/cloudservers", apiDef.Request.Path)
	assert.Equal(t, "https", apiDef.Request.Scheme)
}

func TestGetKeyFromMap(t *testing.T) {
	tmpMap := make(map[string]interface{})

	_, err := getKeyFromMap(tmpMap)
	assert.NotNil(t, err)

	tmpMap["paramKey1"] = "value1"
	result, err := getKeyFromMap(tmpMap)
	assert.Nil(t, err)
	assert.Equal(t, "paramKey1", result)

	tmpMap["paramKey2"] = "value2"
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
	expect := []meta.InnerParam{{ParamName: "job_type." + util.ParamArray, Position: model.ParamPositionQuery, Default: "unavailable", MinLength: 0, MaxLength: 63, Required: true,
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
	expect = []meta.InnerParam{{ParamName: "job_type." + util.ParamArray, Position: model.ParamPositionQuery, Default: "unavailable", Minimum: 0, Maximum: 63, Required: true,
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
	expect := []meta.InnerParam{{ParamName: "job_type." + util.ParamArray, Position: model.ParamPositionQuery, Default: "unavailable", MinLength: 0, MaxLength: 63, Required: true,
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
	resultMap[model.VersionOperate] = "2.0.1"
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
	resultMap[model.VersionOperate] = "2.0.1"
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
	return model.SendRequest(request, -1)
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
	currentKey := "testKey"
	paramKey := "test.testKey"
	err := parseStringAndFile(upItem, currentKey, paramKey, &meta.InputParamValue{Value: "testValue", HasParsed: true}, tmpParam)
	assert.Nil(t, err)
	assert.Equal(t, "testValue", upItem[currentKey].(string))
	err = parseStringAndFile(upItem, currentKey, paramKey, &meta.InputParamValue{Value: "0.125", HasParsed: true}, tmpParam)
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, paramKey, util.BracketSliceToString([]string{"testKey", "testValue", "test"})))
}

func TestParseInteger(t *testing.T) {
	upItem := make(map[string]interface{}, 1)
	tmpParam := meta.InnerParam{ParamName: util.Separator + util.ParamObject + "integerParam", ParamType: string(model.IntegerType), Minimum: math.MinInt64, Maximum: math.MaxInt64}
	paramValue := &meta.InputParamValue{Value: "233", HasParsed: true}
	currentParam := "integerParam"
	paramKey := "test.integerParam"
	err := parseInteger(upItem, currentParam, paramKey, paramValue, tmpParam)
	assert.Nil(t, err)
	assert.Equal(t, 233, upItem[currentParam])
	util.DryRunMode = true
	paramValue.IsEncrypt = true
	err = parseInteger(upItem, currentParam, paramKey, paramValue, tmpParam)
	assert.Nil(t, err)
	assert.Equal(t, util.AnonymousString, upItem[currentParam])
	util.DryRunMode = false
	paramValue.IsEncrypt = false
	paramValue.Value = "0.25"
	err = parseInteger(upItem, currentParam, paramKey, paramValue, tmpParam)
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, tmpParam.ParamType, "test.integerParam"))
}

func TestParseNumberAndFloat(t *testing.T) {
	upItem := make(map[string]interface{}, 1)
	tmpParam := meta.InnerParam{ParamName: util.Separator + util.ParamObject + "numberParam", ParamType: string(model.FloatType), Minimum: math.MinInt64, Maximum: math.MaxInt64}
	paramValue := &meta.InputParamValue{Value: "0.125", HasParsed: true}
	currentParam := "numberParam"
	paramKey := "test.numberParam"
	err := parseNumberAndFloat(upItem, currentParam, paramKey, paramValue, tmpParam)
	assert.Nil(t, err)
	assert.Equal(t, 0.125, upItem[currentParam])
	util.DryRunMode = true
	paramValue.IsEncrypt = true
	err = parseNumberAndFloat(upItem, currentParam, paramKey, paramValue, tmpParam)
	assert.Nil(t, err)
	assert.Equal(t, util.AnonymousString, upItem[currentParam])
	paramValue.IsEncrypt = false
	paramValue.Value = "1"
	err = parseNumberAndFloat(upItem, currentParam, paramKey, paramValue, tmpParam)
	assert.Nil(t, err)
	assert.Equal(t, float64(1), upItem[currentParam])
	paramValue.Value = "test"
	err = parseNumberAndFloat(upItem, currentParam, paramKey, paramValue, tmpParam)
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, tmpParam.ParamType, paramKey))
	assert.Equal(t, float64(1), upItem[currentParam])
}

func TestParseBoolean(t *testing.T) {
	upItem := make(map[string]interface{}, 1)
	tmpParam := meta.InnerParam{ParamName: util.Separator + util.ParamObject + "booleanParam", ParamType: string(model.BooleanType)}
	paramValue := &meta.InputParamValue{Value: "false", HasParsed: true}
	currentParam := "booleanParam"
	paramKey := "test.booleanParam"
	err := parseBoolean(upItem, currentParam, paramKey, paramValue, tmpParam)
	assert.Nil(t, err)
	assert.Equal(t, false, upItem[currentParam])
	paramValue.IsEncrypt = true
	util.DryRunMode = true
	err = parseBoolean(upItem, currentParam, paramKey, paramValue, tmpParam)
	assert.Nil(t, err)
	assert.Equal(t, util.AnonymousString, upItem[currentParam])
	util.DryRunMode = false
	paramValue.Value = "test"
	err = parseBoolean(upItem, currentParam, paramKey, paramValue, tmpParam)
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, tmpParam.ParamType, "test.booleanParam"))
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
	p := &tMatchBodyParser{apiParam: meta.InnerParam{ParamName: "testKey" + util.Separator + util.ParamArray, MinItems: 1, MaxItems: 2, ParamType: "array<string>"},
		paramValue: &meta.InputParamValue{Value: "test", HasParsed: true}, paramKey: "testKey.1"}
	err := parseArrayLike(upItem, p, 2, "testKey")
	assert.Nil(t, err)
	assert.Equal(t, "test", upItem["testKey"].([]interface{})[1].(string))
	p.paramValue.Value = "testValue"
	err = parseArrayLike(upItem, p, 1, "testKey")
	assert.Nil(t, err)
	assert.Equal(t, "testValue", upItem["testKey"].([]interface{})[0].(string))
	upItem["testKey"] = []interface{}{"test1", "test2", util.NullString}
	p.paramValue.Value = "test3"
	err = parseArrayLike(upItem, p, 3, "testKey")
	assert.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, p.paramKey, strconv.FormatFloat(p.apiParam.MinItems, 'f', -1, 64), strconv.FormatFloat(p.apiParam.MaxItems, 'f', -1, 64)))

	p.apiParam = meta.InnerParam{MinItems: 1, MaxItems: 2, Minimum: 1, Maximum: 5, ParamType: "array<integer>"}
	upItem["testKey"] = []interface{}{1, 2}
	p.paramValue.Value = "3"
	err = parseArrayLike(upItem, p, 2, "testKey")
	assert.Nil(t, err)
	assert.Equal(t, 3, upItem["testKey"].([]interface{})[1].(int))

	p.paramValue.Value = "4.2"
	err = parseArrayLike(upItem, p, 2, "testKey")
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, p.apiParam.ParamType, p.paramKey))
}

func TestSetParamDefault(t *testing.T) {
	nextParam := map[string]interface{}{"default": nil}
	var paramTmp *meta.InnerParam
	setParamDefault(nextParam, paramTmp)
	assert.Nil(t, paramTmp)
}

func TestIsArrayValueValid(t *testing.T) {
	upItem := make(map[string]interface{}, 2)
	upItem["testKey"] = []interface{}{"test1", "test2"}
	tmpParam := meta.InnerParam{ParamType: "array<string>"}
	err := IsArrayValueValid(tmpParam, upItem["testKey"].([]interface{}), 1, "testKey")
	assert.Nil(t, err)
	tmpParam.MinItems = 1
	tmpParam.MaxItems = 2
	err = IsArrayValueValid(tmpParam, upItem["testKey"].([]interface{}), 1, "testKey")
	assert.Nil(t, err)
	upItem["testKey"] = []interface{}{"test1", "test2", "test3"}
	err = IsArrayValueValid(tmpParam, upItem["testKey"].([]interface{}), 3, "testKey")
	assert.NotNil(t, err)
}

func TestDoOutput(t *testing.T) {
	result := `{
        "token": {
            "expires_at": "2020-08-25T01:42:50.758000Z",
            "issued_at": "2020-08-24T01:42:50.758000Z",
            "methods": [
                "testMethod"
            ]
        }
    }`
	request, err := http.NewRequest(util.GetMethod, config.ServicesUrl, bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	response, err := model.SendRequest(request, -1)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	cliContext := model.InitializeNewCLIContext()
	outputInfo := config.BuildInitOutputInfo()
	command := &model.Command{HandleAfterRequest: model.IamPrintToken, Service: model.IamServer, Operation: "test", Output: outputInfo}
	cliContext.Command = command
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
	paramMap := map[string]interface{}{typeStr: string(model.ArrayType)}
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
	assert.Equal(t, util.ParamTypeNonFlag+"string", paramMap[typeStr])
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
	inParam.Position = model.ParamPositionPath
	swaggerStyle(paramMap, inParam)
	assert.Equal(t, util.SwaggerThreeSimpleStyle, inParam.Style)
	assert.False(t, inParam.Explode)

	inParam.Position = model.ParamPositionQuery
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
	paramMap := map[string]interface{}{tagDescription: "test String", typeStr: string(model.StringType)}
	inParam := meta.InnerParam{ParamName: "testParam", Required: true}
	var outParamArr []meta.InnerParam
	value, err := setOtherParamInBody(paramMap, true, inParam, &outParamArr)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.NullString, value.(string))
	assert.Len(t, outParamArr, 1)

	paramMap = map[string]interface{}{tagDescription: "test Enum", typeStr: string(model.StringType), tagEnum: []interface{}{"aaa", "bbb"}}
	inParam = meta.InnerParam{ParamName: "testParam2", Required: true}
	value, err = setOtherParamInBody(paramMap, true, inParam, &outParamArr)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.NullString, value.(string))
	assert.Len(t, outParamArr, 2)

	paramMap = map[string]interface{}{tagItems: map[string]interface{}{"testC": "string"}, typeStr: string(model.ArrayType)}
	inParam = meta.InnerParam{ParamName: "testParam3", Required: false, ParamType: string(model.ObjectType)}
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
	p := &tMatchBodyParser{apiParam: meta.InnerParam{ParamName: "test." + util.ParamArray, ParamType: "array<string>", MinItems: 1, MaxItems: 2},
		paramValue: &meta.InputParamValue{Value: "test1", HasParsed: true}, paramKey: "test.1"}
	err := parseSliceArrayLike(item, p, 1, "1")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, *item, 1)
	assert.Equal(t, "test1", (*item)[0])
	p.paramValue.Value = "test1"
	err = parseSliceArrayLike(item, p, 2, "1")
	assert.NotNil(t, err)
	*item = append(*item, util.NullString)
	p.paramValue.Value = "test2"
	err = parseSliceArrayLike(item, p, 2, "1")
	assert.Nil(t, err)
	if err == nil {
		assert.Len(t, *item, 2)
		assert.Equal(t, "test2", (*item)[1])
	}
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
		inStr:   "query",
		typeStr: "array",
	}
	setParamType = whetherSetParamType(paramMap)
	assert.True(t, setParamType)
	paramMap = map[string]interface{}{
		inStr: "query",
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
			tagRef: refPrefix + "components/schemas/CreateMeetingResourceItem",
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
			tagRef: refPrefix + "components/schemas/CreateMeetingResourceItem",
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
	assert.Equal(t, string(model.ArrayTempType), paramTmp.ParamType)
}

func TestReplaceReference(t *testing.T) {
	err := getTestDataForReplaceReference("HWCloudCliTestTriple", "StartInstance")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramMap := map[string]interface{}{
		tagItems: map[string]interface{}{
			tagRef:  refPrefix + "components/parameters/" + model.UserProjectId,
			typeStr: "object",
		},
		typeStr: "array",
	}
	replaceReference(paramMap)
	assert.Len(t, paramMap[tagItems].(map[string]interface{}), 3)
	assert.NotNil(t, paramMap[tagItems].(map[string]interface{})[model.UserProjectId])
	assert.Len(t, paramMap[tagItems].(map[string]interface{})[model.UserProjectId].(map[string]interface{}), 5)

	paramMap = map[string]interface{}{tagSchema: map[string]interface{}{tagRef: refPrefix + "components/schemas/instance_action"}}
	replaceReference(paramMap)
	assert.Len(t, paramMap[tagSchema].(map[string]interface{}), 2)
	assert.NotNil(t, paramMap[tagSchema].(map[string]interface{})["instance_action"])
	assert.Len(t, paramMap[tagSchema].(map[string]interface{})["instance_action"].(map[string]interface{}), 3)

	err = getTestDataForReplaceReference("HWCloudCliTestTriple", "CreateEnvironment")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramMap = map[string]interface{}{tagSchema: map[string]interface{}{tagRef: refPrefix + "components/schemas/release_policy_view"}}
	replaceReference(paramMap)
	assert.Len(t, paramMap[tagSchema].(map[string]interface{}), 2)
	assert.Len(t, paramMap[tagSchema].(map[string]interface{})["release_policy_view"].(map[string]interface{}), 3)

	err = getTestDataForReplaceReference("HWCloudCliTestTriple", "UpdateComponent")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	paramMap = map[string]interface{}{tagSchema: map[string]interface{}{tagRef: refPrefix + "components/schemas/component_modify"}}
	replaceReference(paramMap)
	assert.Len(t, paramMap[tagSchema].(map[string]interface{}), 2)
	assert.Len(t, paramMap[tagSchema].(map[string]interface{})["component_modify"].(map[string]interface{}), 2)
}

func getTestDataForReplaceReference(service, operation string) error {
	bodyByte, err := getApiDetailFromAPIE(&model.Command{Service: service, Operation: operation}, config.ApiUrl, fmt.Sprintf("product_short=%s&name=%s", service, operation))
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
	param := &meta.InnerParam{Required: false}
	setParamInfo(paramMap, param, false)
	assert.Equal(t, "test", param.ParamName)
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
	inParam := meta.InnerParam{ParamType: string(model.ArrayType)}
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
	setParamArrayType(&inParam, string(model.FileParamType))
	assert.Equal(t, string(model.ArrayType), inParam.ParamType)
}

func TestSortParams(t *testing.T) {
	inputParams := []meta.InnerParam{
		{Position: model.ParamPositionBody, ParamName: "testBody"},
		{Position: model.ParamPositionPath, ParamName: "testPath"},
		{Position: model.ParamPositionQuery, ParamName: "testQuery"},
		{Position: model.ParamPositionHeader, ParamName: "testHeader"},
		{Position: model.ParamPositionFormData, ParamName: "testFormData"},
		{Position: model.ParamPositionCookie, ParamName: "testCookie"}}
	definition, err := sortParams(inputParams)
	assert.Len(t, definition, 6)
	assert.Nil(t, err)
	inputParams = []meta.InnerParam{{Position: "wrongParamPosition", ParamName: "testWrong"}}
	definition, err = sortParams(inputParams)
	assert.Empty(t, definition)
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_API_DETAILS_GET_FAILED_PARAM_POSITION_ERROR, "testWrong", "wrongParamPosition"))
}
