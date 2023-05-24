// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package cli

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestFormatRequestData(t *testing.T) {
	_, err := formatRequestData(nil)
	assert.Nil(t, err)

	body, err := formatRequestData("test")
	assert.Equal(t, strings.NewReader("test"), body)
	assert.Nil(t, err)

	body, err = formatRequestData([]byte{'s'})
	assert.Equal(t, bytes.NewReader([]byte{'s'}), body)
	assert.Nil(t, err)

	body, err = formatRequestData(bytes.NewReader([]byte{'a', 'a'}))
	assert.Equal(t, bytes.NewReader([]byte{'a', 'a'}), body)
	assert.Nil(t, err)

	body, err = formatRequestData(1)
	assert.Nil(t, body)
	util.EqualError(t, err, "invalid request data")
}

var headerParamCtx = &model.Context{
	Command: &model.Command{
		Service:    "HWCloudCliTest",
		Definition: &meta.ApiDefinition{},
		JsonInputInfo: &model.JsonInputInfo{JsonKey: config.JsonInput, JsonValue: "testJsonValue", JsonContent: &model.JsonInputMap{
			Header: map[string]interface{}{
				"csvMod":     []interface{}{111, 222},
				"tsvMod":     []interface{}{333, 444},
				"X-Language": "zh-cn",
			},
		}},
		Profile: &config.Profile{
			DomainId: "testDomainId",
		},
	},
	PathParams: meta.InputParams{
		"level":      &meta.InputParam{Value: "create", HasParsed: true},
		"service_id": &meta.InputParam{Value: "testServiceId", HasParsed: true},
	},
	InputParams:    make(meta.InputParams),
	Options:        make(meta.InputParams),
	QueryParams:    make(meta.InputParams),
	HeaderParams:   make(meta.InputParams),
	FormData:       make(meta.InputParams),
	CookieParams:   make(meta.InputParams),
	AuthParams:     make(meta.InputParams),
	BodyParams:     make(meta.InputParams),
	DebugRequest:   meta.CLIDebugRequest{HostList: []string{}},
	ProjectIdParam: &meta.InputParam{},
	DomainIdParam:  &meta.InputParam{},
}

func TestBuildBody(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, nil)
	ctx.Command.Service = "HWCloudCliTest"
	ctx.Command.Operation = "ImportApiIntoApiGroup/v2"
	ctx.Command.IsMultipleVersion = true
	testParams, err := buildInputParams(ctx.Command, append(paramsForTestBuildBody, "--cli-region=br-iaas-odin1"))
	assert.Nil(t, err)
	ctx.InputParams = testParams
	region, regionKey, err := getRegionForYaml(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = constructCommand(ctx.Command, region, regionKey)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	bodyMap := make(map[string]interface{})
	err = util.ConvertStrToMap(buildBodyTemplateStr, &bodyMap)
	assert.Nil(t, err)

	templateMap := make(map[string]interface{})
	templateMap[model.ParamPositionBody] = bodyMap
	delete(testParams, config.RegionWithCli)
	err = ctx.TransformInputParams()
	if err != nil {
		return
	}
	objMap, _ := buildBody(testParams, templateMap)
	objBodyStr, _ := util.ConvertMapToJsonStr(objMap)

	buildBodyTargetBody = strings.ReplaceAll(buildBodyTargetBody, util.NewlineSeparator, util.NullString)
	buildBodyTargetBody = strings.ReplaceAll(buildBodyTargetBody, util.OneSpaceStr, util.NullString)
	assert.Equal(t, buildBodyTargetBody, objBodyStr)
}

func TestGetRequestQuery(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command.Definition = &meta.ApiDefinition{Params: []meta.InnerParam{
		{ParamName: "a." + util.ParamObject + ".b", Required: true, Position: model.ParamPositionBody, ParamType: string(model.StringType)},
	}}
	result, debugResult, err := getRequestQuery(ctx)
	assert.Empty(t, result)
	assert.Empty(t, debugResult)
	assert.Nil(t, err)

	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params,
		meta.InnerParam{ParamName: "test", Required: true, Position: model.ParamPositionQuery, ParamType: string(model.StringType)})

	result, debugResult, err = getRequestQuery(ctx)
	assert.Empty(t, result)
	assert.Empty(t, debugResult)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, "test"))

	ctx.QueryParams = meta.InputParams{config.XAuthTokenWithCli: &meta.InputParam{Value: "token", HasParsed: true}}
	result, debugResult, err = getRequestQuery(ctx)
	assert.Empty(t, result)
	assert.Empty(t, debugResult)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, "test"))

	ctx.QueryParams["test"] = &meta.InputParam{Value: "token", HasParsed: true, IsEncrypt: true}
	result, debugResult, err = getRequestQuery(ctx)
	assert.Equal(t, "&test=token", result)
	assert.Equal(t, "&test=****", debugResult)
	assert.Nil(t, err)
}

func TestAssembleHeader(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	param := meta.InnerParam{ParamName: config.XAuthToken, Required: true, Position: model.ParamPositionQuery, ParamType: string(model.StringType)}
	err := assembleHeader(ctx, param, nil, util.Comma)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.XAuthToken))
}

func TestAssembleHeaderBasicParam(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	param := meta.InnerParam{ParamName: config.XAuthToken, Required: true, Position: model.ParamPositionQuery, ParamType: string(model.StringType)}
	err := assembleHeaderBasicParam(ctx, param, nil)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.XAuthToken))
}

func TestBuildQuery(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command = &model.Command{Service: "HWCloudCliTest", Definition: &meta.ApiDefinition{}}
	ctx.QueryParams = meta.InputParams{
		"test1":   &meta.InputParam{Value: "testValue1", HasParsed: true},
		"test2":   &meta.InputParam{Value: "testValue2", HasParsed: true},
		"test3.1": &meta.InputParam{Value: "testValue3", HasParsed: true},
		"test3.2": &meta.InputParam{Value: "testValue4", HasParsed: true},
	}
	cliRequest := &meta.CLIRequest{Headers: meta.InputParams{}, Cookie: meta.InputParams{}}
	ctx.Command.Definition.Params = []meta.InnerParam{{
		ParamName:        "test3." + util.ParamArray,
		Required:         true,
		Position:         "query",
		ParamType:        "array",
		CollectionFormat: "csv",
	}, {
		ParamName: "test1",
		Required:  true,
		Position:  "query",
		ParamType: "string",
	}}
	err := buildQuery(ctx, cliRequest)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, cliRequest.Query, 45)
	assert.Contains(t, cliRequest.Query, "?")
	assert.Contains(t, cliRequest.Query, addSign)
	assert.Contains(t, cliRequest.Query, "test1=testValue1")
	assert.Contains(t, cliRequest.Query, "test3=")
	assert.Contains(t, cliRequest.Query, "testValue3")
	assert.Contains(t, cliRequest.Query, "testValue4")
	assert.Contains(t, cliRequest.Query, ",")

	if err := queryParamsInJsonInputForTest(ctx, t); err != nil {
		return
	}

	ctx.QueryParams = meta.InputParams{}
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{JsonKey: config.JsonInput, JsonValue: "testJsonValue", JsonContent: &model.JsonInputMap{
		Query: map[string]interface{}{
			"test1": "test",
			"test2": []interface{}{[]string{"Aa", "cc"}, []string{"ff", "kk"}},
		}}}
	cliRequest = &meta.CLIRequest{Headers: meta.InputParams{}, Cookie: meta.InputParams{}}
	err = buildQuery(ctx, cliRequest)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_UNKNOW_TYPE_ERROR, "test2")))
}

func queryParamsInJsonInputForTest(ctx *model.Context, t *testing.T) error {
	ctx.QueryParams = meta.InputParams{}
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{JsonKey: config.JsonInput, JsonValue: "testJsonValue", JsonContent: &model.JsonInputMap{
		Query: map[string]interface{}{
			"test1": "test",
			"test2": false,
			"test3": []interface{}{1.5, 1.6},
			"test4": []interface{}{false, true},
		}}}
	ctx.Command.Definition.Params = []meta.InnerParam{{
		ParamName: "test3." + util.ParamArray,
		Required:  true,
		Position:  "query",
		ParamType: "array",
		Style:     "form",
	}, {
		ParamName: "test2",
		Required:  true,
		Position:  "query",
		ParamType: "boolean",
	}, {
		ParamName: "test4." + util.ParamArray,
		Required:  true,
		Position:  "query",
		ParamType: "array",
		Style:     "form",
		Explode:   true,
	}}
	cliRequest := &meta.CLIRequest{Headers: meta.InputParams{}, Cookie: meta.InputParams{}}
	err := buildQuery(ctx, cliRequest)
	assert.Nil(t, err)
	if err != nil {
		return err
	}
	assert.Len(t, cliRequest.Query, 49)
	assert.Contains(t, cliRequest.Query, "1.5")
	assert.Contains(t, cliRequest.Query, ",")
	assert.Contains(t, cliRequest.Query, "1.6")
	assert.Contains(t, cliRequest.Query, addSign)
	assert.Contains(t, cliRequest.Query, "test2=false")
	assert.Contains(t, cliRequest.Query, "test4=false")
	assert.Contains(t, cliRequest.Query, "test4=true")
	return nil
}

func TestBuildEndpointAndHostList(t *testing.T) {
	ctx := &model.Context{Command: &model.Command{Service: "HWCloudCliTest"}, DebugRequest: meta.CLIDebugRequest{HostList: []string{}}}
	cliRequest := &meta.CLIRequest{Headers: meta.InputParams{}, Endpoint: util.NullString, HostList: []string{"test.com", "test.cn"}}
	buildEndpointAndHostList(ctx, cliRequest)
	assert.Empty(t, cliRequest.Endpoint)
	assert.Len(t, cliRequest.HostList, 2)
	if len(cliRequest.HostList) == 2 {
		assert.Equal(t, "test.com", cliRequest.HostList[0])
		assert.Equal(t, "test.cn", cliRequest.HostList[1])
	}
	assert.Len(t, ctx.DebugRequest.HostList, 2)
	if len(ctx.DebugRequest.HostList) == 2 {
		assert.Equal(t, "test.com", ctx.DebugRequest.HostList[0])
		assert.Equal(t, "test.cn", ctx.DebugRequest.HostList[1])
	}

	ctx.Options = meta.InputParams{config.EndpointWithCli: &meta.InputParam{Value: "testEndpoint", HasParsed: true}}
	buildEndpointAndHostList(ctx, cliRequest)
	assert.Len(t, cliRequest.HostList, 1)
	if len(cliRequest.HostList) == 1 {
		assert.Equal(t, "testEndpoint", cliRequest.HostList[0])
	}
	assert.Len(t, ctx.DebugRequest.HostList, 1)
	if len(ctx.DebugRequest.HostList) == 1 {
		assert.Equal(t, "testEndpoint", ctx.DebugRequest.HostList[0])
	}

	ctx.Options = meta.InputParams{config.EndpointWithCli: &meta.InputParam{Value: "testEndpoint", HasParsed: true, IsEncrypt: true}}
	buildEndpointAndHostList(ctx, cliRequest)
	assert.Len(t, cliRequest.HostList, 1)
	if len(cliRequest.HostList) == 1 {
		assert.Equal(t, "testEndpoint", cliRequest.HostList[0])
	}
	assert.Len(t, ctx.DebugRequest.HostList, 1)
	if len(ctx.DebugRequest.HostList) == 1 {
		assert.Equal(t, util.AnonymousString, ctx.DebugRequest.HostList[0])
	}

}

func TestBuildPath(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command = &model.Command{Service: "HWCloudCliTest", Definition: &meta.ApiDefinition{}}
	// 无路径参数
	cliRequest := &meta.CLIRequest{Headers: meta.InputParams{}, Cookie: meta.InputParams{}, Path: "v1/path/"}
	regionValue := &meta.InputParam{Value: "cn-north-7", HasParsed: true}
	err := buildPath(ctx, cliRequest, regionValue)
	assert.Nil(t, err)

	ctx.Command.JsonInputInfo = &model.JsonInputInfo{JsonKey: config.JsonInput, JsonValue: "testJsonValue", JsonContent: &model.JsonInputMap{
		Path: map[string]interface{}{
			"project_id": "testProjectId",
			"csvMod":     []interface{}{"black", "brown"},
			"tsvMod":     []interface{}{"blue", "red"},
		}}}
	// 路径参数以jsonInput形式输入
	if err = pathParamsInJsonInputForTest(cliRequest, ctx, regionValue, t); err != nil {
		return
	}

	ctx.Command.JsonInputInfo.JsonContent.Path = nil
	ctx.PathParams = meta.InputParams{
		config.Level: &meta.InputParam{Value: "create", HasParsed: true},
		"service_id": &meta.InputParam{Value: "testServiceId", HasParsed: true},
	}
	// 路径参数以普通形式输入
	if err = pathParamsNoInJsonInputForTest(cliRequest, ctx, regionValue, t); err != nil {
		return
	}
	// 缺少路径参数
	cliRequest.Path = "v1/path/{{level}}/{{service_id}}/{{is_multi}}"
	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, buildNewParamForTest("is_multi"))
	err = buildPath(ctx, cliRequest, regionValue)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, "is_multi"))
}

func buildNewParamForTest(name string) meta.InnerParam {
	return meta.InnerParam{
		ParamName:        name,
		Required:         true,
		Position:         "path",
		ParamType:        "string",
		CollectionFormat: "csv",
		Style:            "simple",
		Explode:          false,
	}
}

func pathParamsInJsonInputForTest(cliRequest *meta.CLIRequest, ctx *model.Context, regionValue *meta.InputParam, t *testing.T) error {
	cliRequest.Path = "v1/path/{{project_id}}"
	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, buildNewParamForTest(model.UserProjectId))
	err := buildPath(ctx, cliRequest, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return err
	}
	assert.Equal(t, "v1/path/testProjectId", cliRequest.Path)
	cliRequest.Path = "v1/path/{{tsvMod}}"
	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, meta.InnerParam{
		ParamName: "tsvMod." + util.ParamArray,
		Required:  true,
		Position:  "path",
		ParamType: "array",
		Style:     "label",
	})
	err = buildPath(ctx, cliRequest, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return err
	}
	assert.Len(t, cliRequest.Path, 16)
	assert.Contains(t, cliRequest.Path, "v1/path/")
	assert.Contains(t, cliRequest.Path, "blue")
	assert.Contains(t, cliRequest.Path, util.Separator)
	assert.Contains(t, cliRequest.Path, "red")
	cliRequest.Path = "v1/path/{{project_id}}/{{csvMod}}"
	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, meta.InnerParam{
		ParamName:        "csvMod." + util.ParamArray,
		Required:         true,
		Position:         "path",
		ParamType:        "array",
		CollectionFormat: "pipes",
	})
	err = buildPath(ctx, cliRequest, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return err
	}
	assert.Contains(t, cliRequest.Path, "v1/path/testProjectId/")
	assert.Contains(t, cliRequest.Path, "black")
	assert.Contains(t, cliRequest.Path, util.VerticalLine)
	assert.Contains(t, cliRequest.Path, "brown")
	return nil
}

func TestBuildRequestWhenDryRun(t *testing.T) {
	headerMap := map[string][]string{
		"param1":          {"value1a", "value1b"},
		"param2":          {"value2"},
		config.XAuthToken: {"value3"},
		util.HeaderAuth:   {"value4a", "value4b"},
	}
	request := &http.Request{Header: headerMap, Method: util.PostMethod}
	preRequest := &meta.CLIRequest{Body: `{
        "az_codes": [
            "cn-north-7a"
    ],
        "capacity": 0.125,
        "engine": "Redis",
        "engine_version": "4.0",
        "name": "abc-008",
        "no_access": true,
        "group_id": "group_id_01"
    }`}
	write := new(bytes.Buffer)
	buildRequestWhenDryRun(request, preRequest, apiExplorerDomain, write)
	assert.Contains(t, write.String(), "POST")
	assert.Contains(t, write.String(), "apiexplorer.cn-north-7.myhuaweicloud")
	assert.Contains(t, write.String(), "param1: value1a;value1b")
	assert.Contains(t, write.String(), "X-Auth-Token: "+util.AnonymousString)
	assert.Contains(t, write.String(), util.HeaderAuth+": "+util.AnonymousString+util.Semicolon+util.AnonymousString)
	assert.Contains(t, write.String(), "\"group_id\": \"group_id_01\"")
}

func TestAssemblePathBasicParam(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command = &model.Command{Service: "HWCloudCliTest", Definition: &meta.ApiDefinition{}}
	paramKey := "pathParam"
	paramValue := "test"
	ctx.PathParams = meta.InputParams{paramKey: &meta.InputParam{Value: paramValue, HasParsed: true}}
	apiParam := meta.InnerParam{ParamName: paramKey}
	pathParams := map[string]string{}
	debugPathParams := map[string]string{}
	assemblePathBasicParam(ctx, apiParam, pathParams, debugPathParams)
	assert.Equal(t, paramValue, pathParams[paramKey])
	assert.Equal(t, paramValue, debugPathParams[paramKey])
}

func TestBuildHeader(t *testing.T) {
	cliRequest := &meta.CLIRequest{Headers: meta.InputParams{}, Cookie: meta.InputParams{}}
	headerParamCtx.Command.Definition.Params = append(headerParamCtx.Command.Definition.Params, meta.InnerParam{
		ParamName: "csvMod." + util.ParamArray,
		Required:  true,
		Position:  "header",
		ParamType: "array",
		Style:     "simple",
		Explode:   false,
	})
	err := buildHeader(headerParamCtx, cliRequest)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Contains(t, cliRequest.Headers["csvMod"].Value, "222")
	assert.Contains(t, cliRequest.Headers["csvMod"].Value, ",")
	assert.Contains(t, cliRequest.Headers["csvMod"].Value, "111")

	headerParamCtx.Command.Definition = &meta.ApiDefinition{}
	cliRequest = &meta.CLIRequest{Headers: meta.InputParams{}, Cookie: meta.InputParams{}}
	headerParamCtx.HeaderParams = nil
	headerParamCtx.Command.Definition.Params = append(headerParamCtx.Command.Definition.Params, meta.InnerParam{
		ParamName:        "tsvMod." + util.ParamArray,
		Required:         true,
		Position:         "header",
		ParamType:        "array",
		CollectionFormat: "pipes",
	})
	headerParamCtx.Command.Definition.Params = append(headerParamCtx.Command.Definition.Params, meta.InnerParam{
		ParamName: "X-Language",
		Required:  true,
		Position:  "header",
		ParamType: "string",
	})
	err = buildHeader(headerParamCtx, cliRequest)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "zh-cn", cliRequest.Headers["X-Language"].Value)
	assert.Contains(t, cliRequest.Headers["tsvMod"].Value, "333")
	assert.Contains(t, cliRequest.Headers["tsvMod"].Value, util.VerticalLine)
	assert.Contains(t, cliRequest.Headers["tsvMod"].Value, "444")
}

func TestBuildCookieJsonInput(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{JsonKey: config.JsonInput, JsonValue: "testJsonValue", JsonContent: &model.JsonInputMap{
		Cookie: map[string]interface{}{
			"sidString":  "blue",
			"sidBoolean": false,
			"sidInt":     11,
			"sidNumber":  22.55,
		},
	}}
	cliRequest := &meta.CLIRequest{Headers: meta.InputParams{}, Cookie: meta.InputParams{}}
	err := buildCookie(ctx, cliRequest)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, cliRequest.Cookie, 4)
	assert.Equal(t, "blue", cliRequest.Cookie["sidString"].Value)
}

func TestBuildCookieNoSupport(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{JsonKey: config.JsonInput, JsonValue: "testJsonValue", JsonContent: &model.JsonInputMap{
		Cookie: map[string]interface{}{
			"sidString": []string{"blue", "black"},
		},
	}}
	cliRequest := &meta.CLIRequest{Headers: meta.InputParams{}, Cookie: meta.InputParams{}}
	err := buildCookie(ctx, cliRequest)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_UNKNOW_TYPE_ERROR, "sidString")))

	ctx = model.InitializeNewCLIContext()
	ctx.Command = &model.Command{Service: "HWCloudCliTestTriple", Definition: &meta.ApiDefinition{}}
	ctx.CookieParams = meta.InputParams{"sidString": &meta.InputParam{Value: "blue", HasParsed: true},
		"sidBoolean": &meta.InputParam{Value: util.FalseStr, HasParsed: true},
		"sidInt":     &meta.InputParam{Value: "11", HasParsed: true},
		"sidNumber":  &meta.InputParam{Value: "22.55", HasParsed: true}}

	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, meta.InnerParam{
		ParamName: "sidInt",
		Required:  true,
		Position:  model.ParamPositionCookie,
		ParamType: "array",
	})
	cliRequest = &meta.CLIRequest{Headers: meta.InputParams{}, Cookie: meta.InputParams{}}
	err = buildCookie(ctx, cliRequest)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_UNKNOW_TYPE_ERROR, "sidInt")))
}

func TestBuildCookieOrdinary(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command = &model.Command{Service: "HWCloudCliTestTriple", Definition: &meta.ApiDefinition{}}
	ctx.CookieParams = meta.InputParams{"sidString": &meta.InputParam{Value: "blue", HasParsed: true},
		"sidBoolean": &meta.InputParam{Value: util.FalseStr, HasParsed: true},
		"sidInt":     &meta.InputParam{Value: "11", HasParsed: true},
		"sidNumber":  &meta.InputParam{Value: "22.55", HasParsed: true}}
	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, meta.InnerParam{
		ParamName: "sidInt",
		Required:  true,
		Position:  model.ParamPositionCookie,
		ParamType: "integer",
	})
	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, meta.InnerParam{
		ParamName: "sidNumber",
		Required:  true,
		Position:  model.ParamPositionCookie,
		ParamType: "number",
	})
	cliRequest := &meta.CLIRequest{Headers: meta.InputParams{}, Cookie: meta.InputParams{}}
	err := buildCookie(ctx, cliRequest)
	assert.Nil(t, err)
	if err == nil {
		assert.Len(t, cliRequest.Cookie, 2)
		assert.Equal(t, "22.55", cliRequest.Cookie["sidNumber"].Value)
	}
}

func TestAssignmentToPath(t *testing.T) {
	srcTemplate := "/v3/projects/{{project_id}}/{{domain_id}}"
	ctx := make(map[string]string, 2)
	ctx["project_id"] = "project"
	dstSrc := assignmentToPath(srcTemplate, ctx)
	assert.Equal(t, "/v3/projects/project/{{domain_id}}", dstSrc)
	ctx["domain_id"] = "domain"
	dstSrc = assignmentToPath(srcTemplate, ctx)
	assert.Equal(t, "/v3/projects/project/domain", dstSrc)
	srcTemplate = "/v3/projects/{{project_id}}/{{domain_id}}/{{project_id}}"
	dstSrc = assignmentToPath(srcTemplate, ctx)
	assert.Equal(t, "/v3/projects/project/domain/project", dstSrc)
}

func TestIsPathValid(t *testing.T) {
	path := "/v3/projects/{{project_id}}/{{domain_id}}"
	err := isPathValid(path)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, "project_id"))
	path = "/v3/projects/{{project_id"
	err = isPathValid(path)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARSE_PATH_FAILED_ERROR, path))
	path = "/v3/projects/{project_id}"
	err = isPathValid(path)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARSE_PATH_FAILED_ERROR, path))
	path = "/v3/projects/project/domain"
	err = isPathValid(path)
	assert.Nil(t, err)
}

func pathParamsNoInJsonInputForTest(cliRequest *meta.CLIRequest, ctx *model.Context, regionValue *meta.InputParam, t *testing.T) error {
	cliRequest.Path = "v1/path/{{level}}/{{service_id}}"
	ctx.Command.Definition.Params = []meta.InnerParam{buildNewParamForTest(config.Level)}
	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, buildNewParamForTest("service_id"))
	err := buildPath(ctx, cliRequest, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return err
	}
	assert.Equal(t, "v1/path/create/testServiceId", cliRequest.Path)
	ctx.PathParams["domain_id"] = &meta.InputParam{Value: "testDomainId", HasParsed: true}

	cliRequest.Path = "v1/path/{{level}}/{{service_id}}/{{domain_id}}"
	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, buildNewParamForTest("domain_id"))
	err = buildPath(ctx, cliRequest, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return err
	}
	assert.Equal(t, "v1/path/create/testServiceId/testDomainId", cliRequest.Path)
	return nil
}

func TestGetProjectIdFromCtx(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}}, &config.Profile{Region: "cn-north-7"})
	ctx.ProjectIdParam = &meta.InputParam{Value: "testProjectId", HasParsed: true}
	paramMap := map[string]string{}
	debugParamMap := map[string]string{}
	regionValue := &meta.InputParam{Value: "cn-north-7", HasParsed: true}
	err := getProjectIdFromCtx(ctx, paramMap, debugParamMap, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testProjectId", paramMap[model.UserProjectId])
	ctx.Command.ServiceCategory = "CodeArts"
	err = getProjectIdFromCtx(ctx, paramMap, debugParamMap, regionValue)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, model.UserProjectId))
	ctx.Command.ServiceCategory = util.NullString
	ctx.Command.Conf.CustomProfile = &config.Profile{ProjectId: "testProjectIdValueOfNormalLength"}
	ctx.Command.Profile.ProjectId = "testProjectIdValue"
	ctx.ProjectIdParam.Value = util.NullString
	err = getProjectIdFromCtx(ctx, paramMap, debugParamMap, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testProjectIdValue", paramMap[model.UserProjectId])

	ctx.Command.Profile.ProjectId = util.NullString
	ctx.Command.Profile.AuthMode = meta.XAuthToken
	ctx.ProjectIdParam.Value = util.NullString
	err = getProjectIdFromCtx(ctx, paramMap, debugParamMap, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testProjectIdValueOfNormalLength", paramMap[model.UserProjectId])

	ctx.Command.Conf.CustomProfile.ProjectId = util.NullString
	ctx.Command.Profile.ProjectId = util.NullString
	err = getProjectIdFromCtx(ctx, paramMap, debugParamMap, regionValue)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, model.UserProjectId))
}

func TestGetDomainIdFromCtx(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}},
		&config.Profile{Region: "cn-north-7"})
	ctx.DomainIdParam = &meta.InputParam{Value: "testDomainId", HasParsed: true}
	templateCtx := map[string]string{}
	debugTemplateCtx := map[string]string{}
	err := getDomainIdFromCtx(ctx, templateCtx, debugTemplateCtx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testDomainId", templateCtx[pathDomainId])

	ctx.Command.Conf.CustomProfile = &config.Profile{DomainId: "testDomainIdValueForNormalLength"}
	ctx.Command.Profile.DomainId = "testDomainIdValue"
	ctx.DomainIdParam.Value = util.NullString
	err = getDomainIdFromCtx(ctx, templateCtx, debugTemplateCtx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testDomainIdValue", templateCtx[pathDomainId])

	ctx.Command.Profile.DomainId = util.NullString
	ctx.DomainIdParam.Value = util.NullString
	itemGlobal := config.IsGlobalService
	config.IsGlobalService = true
	err = getDomainIdFromCtx(ctx, templateCtx, debugTemplateCtx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	config.IsGlobalService = itemGlobal
	assert.Equal(t, "testDomainIdValueForNormalLength", templateCtx[pathDomainId])

	ctx.Command.Conf.CustomProfile.DomainId = util.NullString
	ctx.Command.Profile.DomainId = util.NullString
	err = getDomainIdFromCtx(ctx, templateCtx, debugTemplateCtx)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, pathDomainId))
}

func TestBuildFormDataParams(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command.Definition = &meta.ApiDefinition{Params: []meta.InnerParam{
		{ParamName: "test1", ParamType: string(model.FileParamType)},
		{ParamName: "test2", ParamType: string(model.StringType)}}}
	formDataBuff := &bytes.Buffer{}
	mpWriter := multipart.NewWriter(formDataBuff)
	ctx.FormData = meta.InputParams{"test3": &meta.InputParam{Value: "testValue1", HasParsed: true}}
	err := buildFormDataParams(ctx, mpWriter)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, "test3")))

	ctx.FormData = meta.InputParams{"test2": &meta.InputParam{Value: "testValue2", HasParsed: true}}
	err = buildFormDataParams(ctx, mpWriter)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Contains(t, formDataBuff.String(), "test2")
	assert.Contains(t, formDataBuff.String(), "Content-Disposition: form-data; name=\"test2\"")

	ctx.FormData = meta.InputParams{"test1": &meta.InputParam{Value: "testValue3", HasParsed: true},
		"test2": &meta.InputParam{Value: "testValue4", HasParsed: true}}
	err = buildFormDataParams(ctx, mpWriter)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, "test1", util.GetMessage(util.MSG_PARAM_FILE_CANNOT_FIND_ERROR))))
	err = mpWriter.Close()
	assert.Nil(t, err)
}

func TestBuildFileFormDataParams(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command.Definition = &meta.ApiDefinition{Params: []meta.InnerParam{
		{ParamName: "testFormDataFile", ParamType: string(model.FileParamType)}}}
	formDataBuff := &bytes.Buffer{}
	mpWriter := multipart.NewWriter(formDataBuff)
	tempFile := "formData.json"
	err := createFileForTest(tempFile, "formDataContent")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.FormData = meta.InputParams{"testFormDataFile": &meta.InputParam{Value: "formData.json", HasParsed: true}}
	err = buildFormDataParams(ctx, mpWriter)
	assert.Nil(t, err)
	err = mpWriter.Close()
	assert.Nil(t, err)
	if err == nil {
		util.RemovePath(tempFile)
	}
}

func TestBuildCookieParams(t *testing.T) {
	params := meta.InputParams{"test": &meta.InputParam{Value: "testValue", HasParsed: true}}
	request, err := http.NewRequest(util.GetMethod, util.NullString, bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	if err == nil {
		buildCookieParams(params, request)
		assert.Contains(t, request.Header.Get("Cookie"), "testValue")
	}
}

func TestBuildRequestBody_jsonInput(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}},
		&config.Profile{Region: "cn-north-7"})
	ctx.Command.Definition = &meta.ApiDefinition{Request: meta.CLIRequest{
		Scheme: model.TagHttps, HostList: []string{"host.test.xx"}, XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8"}}
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{JsonKey: config.JsonInput, JsonValue: "test", JsonContent: &model.JsonInputMap{
		Body: map[string]interface{}{"test1": "test", "test2": []interface{}{[]string{"Aa", "cc"}, []string{"ff", "kk"}}}}}
	cliRequest := model.GetCliRequestFromCtx(ctx)
	err := buildRequestBody(ctx, &cliRequest)
	assert.Nil(t, err)
	assert.Equal(t, "{\"test1\":\"test\",\"test2\":[[\"Aa\",\"cc\"],[\"ff\",\"kk\"]]}", cliRequest.Body)
}

func TestBuildFormData_jsonInput(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn}},
		&config.Profile{Region: "cn-north-7"})
	ctx.Command.Definition = &meta.ApiDefinition{Request: meta.CLIRequest{
		Scheme: model.TagHttps, HostList: []string{"host.test.xx"}, XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8"}, Params: []meta.InnerParam{
		{ParamName: "testParam", ParamType: string(model.StringType)}}}

	ctx.Command.JsonInputInfo = &model.JsonInputInfo{JsonKey: config.JsonInput, JsonValue: "test", JsonContent: &model.JsonInputMap{
		FormData: map[string]string{"testParam": "test1Value"}}}
	cliRequest := model.GetCliRequestFromCtx(ctx)
	err := buildFormData(ctx, &cliRequest)
	assert.Nil(t, err)
	assert.Equal(t, "test1Value", ctx.FormData["testParam"].Value)

	err = createFileForTest("testBuildFormData.txt", "testBuildFormData.txt")
	assert.Nil(t, err)
	defer util.RemovePath("testBuildFormData.txt")
	ctx.Command.Definition.Params = []meta.InnerParam{
		{ParamName: "test1", ParamType: string(model.StringType)},
		{ParamName: "test2", ParamType: string(model.FileParamType)}}
	ctx.Command.JsonInputInfo.JsonContent.FormData = map[string]string{"test1": "test1Value", "test2": "testBuildFormData.txt"}
	err = buildFormData(ctx, &cliRequest)
	assert.Nil(t, err)
	buffer, ok := cliRequest.Body.(*bytes.Buffer)
	assert.True(t, ok)
	if ok {
		assert.Contains(t, buffer.String(), "filename=\"testBuildFormData.txt\"")
	}
}

func createFileForTest(path, documentContent string) error {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(fmt.Sprintf("%s\n", documentContent))
	return err
}
