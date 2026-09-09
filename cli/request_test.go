// Copyright (c) Huawei Technologies Co., Ltd. 2021-2024. All rights reserved.
package cli

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"testing"
)

func TestBuildEndpointAndHostList(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.Service = "HWCloudCliTest"
	cliReq := model.GetCliRequestFromCtx(ctx)
	cliReq.HostList = []string{"test.com", "test.cn"}
	buildEndpointAndHostList(ctx, &cliReq)
	assert.Equal(t, util.NullString, cliReq.Endpoint)
	assert.Len(t, cliReq.HostList, 2)
	if len(cliReq.HostList) == 2 {
		assert.Equal(t, "test.com", cliReq.HostList[0])
		assert.Equal(t, "test.cn", cliReq.HostList[1])
	}
	assert.Len(t, ctx.DebugRequest.HostList, 2)
	if len(ctx.DebugRequest.HostList) == 2 {
		assert.Equal(t, "test.com", ctx.DebugRequest.HostList[0])
		assert.Equal(t, "test.cn", ctx.DebugRequest.HostList[1])
	}

	ctx.Options = common.InputParams{config.EndpointParam: &common.InputParam{Value: "testEndpoint", HasParsed: true}}
	buildEndpointAndHostList(ctx, &cliReq)
	assert.Len(t, cliReq.HostList, 1)
	if len(cliReq.HostList) == 1 {
		assert.Equal(t, "testEndpoint", cliReq.HostList[0])
	}
	assert.Len(t, ctx.DebugRequest.HostList, 1)
	if len(ctx.DebugRequest.HostList) == 1 {
		assert.Equal(t, "testEndpoint", ctx.DebugRequest.HostList[0])
	}

	ctx.Options = common.InputParams{config.EndpointParam: &common.InputParam{Value: "testEndpoint", HasParsed: true, IsEncrypt: true}}
	buildEndpointAndHostList(ctx, &cliReq)
	assert.Len(t, cliReq.HostList, 1)
	if len(cliReq.HostList) == 1 {
		assert.Equal(t, "testEndpoint", cliReq.HostList[0])
	}
	assert.Len(t, ctx.DebugRequest.HostList, 1)
	if len(ctx.DebugRequest.HostList) == 1 {
		assert.Equal(t, util.AnonymousString, ctx.DebugRequest.HostList[0])
	}

}

func TestBuildPath(t *testing.T) {
	ctx := model.NewMiddleContext(&config.Conf{
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{DomainId: "testDomainIdValueForNormalLength"})
	// 无路径参数
	cliReq := model.GetCliRequestFromCtx(ctx)
	cliReq.Path = "v1/path/"
	regionValue := &common.InputParam{Value: "cn-north-7", HasParsed: true}
	err := buildPath(ctx, &cliReq, regionValue)
	assert.Nil(t, err)

	cliReq.Path = "v1/path/{{domain_id}}/{{test1}}/aa/{{test2}}"
	ctx.Command.Params = []common.InnerParam{
		{Name: []string{"test1"}, Required: true, Position: model.ParamPositionPath, ParamType: string(model.StringType)},
		{Name: []string{"test2", util.ParamArray}, Required: true, Position: model.ParamPositionPath,
			ParamType: string(model.ArrayStringType), CollectionFormat: util.Swag2CollectionFormatCSV},
	}
	ctx.PathParams = common.InputParams{
		"test2":   &common.InputParam{Value: "testValue2", HasParsed: true},
		"test2.1": &common.InputParam{Value: "testValue2.1", HasParsed: true, IsEncrypt: true},
		"test2.2": &common.InputParam{Value: "testValue2.2", HasParsed: true},
	}
	err = buildPath(ctx, &cliReq, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, "test1")))

	ctx.PathParams["test1"] = &common.InputParam{Value: "testValue1", HasParsed: true}
	config.IsGlobalService = true
	err = buildPath(ctx, &cliReq, regionValue)
	config.IsGlobalService = false
	assert.Nil(t, err)
	assert.True(t, cliReq.Path == "v1/path/testDomainIdValueForNormalLength/testValue1/aa/testValue2.1,testValue2.2" ||
		cliReq.Path == "v1/path/testDomainIdValueForNormalLength/testValue1/aa/testValue2.2,testValue2.1")
	assert.True(t, ctx.DebugRequest.Path == "v1/path/testDomainIdValueForNormalLength/testValue1/aa/****,testValue2.2" ||
		ctx.DebugRequest.Path == "v1/path/testDomainIdValueForNormalLength/testValue1/aa/testValue2.2,****")

	cliReq.Path = "v1/path/{{test1}}/{{project_id}}/{{test2}}"
	err = buildPath(ctx, &cliReq, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, model.ApiParamProjectId)))

	ctx.Command.Profile.ProjectId = "testProjectIdValueOfNormalLength"
	err = buildPath(ctx, &cliReq, regionValue)
	assert.Nil(t, err)
	assert.True(t, cliReq.Path == "v1/path/testValue1/testProjectIdValueOfNormalLength/testValue2.1,testValue2.2" ||
		cliReq.Path == "v1/path/testValue1/testProjectIdValueOfNormalLength/testValue2.2,testValue2.1")
	assert.True(t, ctx.DebugRequest.Path == "v1/path/testValue1/testProjectIdValueOfNormalLength/****,testValue2.2" ||
		ctx.DebugRequest.Path == "v1/path/testValue1/testProjectIdValueOfNormalLength/testValue2.2,****")
}

func TestBuildPath_JsonInput(t *testing.T) {
	ctx := model.NewMiddleContext(&config.Conf{
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))},
		&config.Profile{ProjectId: "testProjectIdValueOfNormalLength"})
	cliReq := model.GetCliRequestFromCtx(ctx)
	regionValue := &common.InputParam{Value: "cn-north-7", HasParsed: true}
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{
		JsonKey: config.JsonInputOldParam, JsonFile: "testJsonValue",
		Content: &model.Skeleton{
			Path: map[string]interface{}{
				model.ApiParamProjectId: "testProjectId",
				"csvMod":                []interface{}{"black", "brown"},
				"tsvMod":                []interface{}{"blue", "red"},
			}}}
	cliReq.Path = "v1/path/{{tsvMod}}"
	ctx.Command.Params = []common.InnerParam{{Name: []string{"tsvMod", util.ParamArray}, Required: true,
		Position: model.ParamPositionPath, ParamType: string(model.ArrayStringType), Style: util.Swag3StyleLabel, Explode: true}}
	err := buildPath(ctx, &cliReq, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, cliReq.Path == "v1/path/.blue.red" || cliReq.Path == "v1/path/.red.blue")
	assert.True(t, ctx.DebugRequest.Path == "v1/path/.blue.red" || ctx.DebugRequest.Path == "v1/path/.red.blue")

	cliReq.Path = "v1/path/{{project_id}}/{{csvMod}}"
	ctx.Command.Params = append(ctx.Command.Params,
		common.InnerParam{Name: []string{"csvMod", util.ParamArray}, Required: true,
			Position: model.ParamPositionPath, ParamType: string(model.ArrayStringType), CollectionFormat: util.Swag2CollectionFormatPipes})
	err = buildPath(ctx, &cliReq, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, cliReq.Path == "v1/path/testProjectIdValueOfNormalLength/black|brown" ||
		cliReq.Path == "v1/path/testProjectIdValueOfNormalLength/brown|black")
	assert.True(t, ctx.DebugRequest.Path == "v1/path/testProjectIdValueOfNormalLength/black|brown" ||
		ctx.DebugRequest.Path == "v1/path/testProjectIdValueOfNormalLength/brown|black")
}

func TestBuildPathParams_MissRequiredParam(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.Params = []common.InnerParam{
		{Name: []string{"test"}, Required: true, ParamType: string(model.StringType), Position: model.ParamPositionPath},
	}
	ctx.PathParams = common.InputParams{"test1": &common.InputParam{Value: "testValue1", HasParsed: true}}
	pathParams := make(map[string]string)
	debugPathParams := make(map[string]string)
	err := buildPathParams(ctx, pathParams, debugPathParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, "test")))
	assert.Len(t, pathParams, 0)
	assert.Len(t, debugPathParams, 0)
}

func TestBuildPathParams_NonPathParam(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.Params = []common.InnerParam{
		{Name: []string{"test"}, Required: true, ParamType: string(model.StringType), Position: model.ParamPositionQuery},
	}
	ctx.PathParams = common.InputParams{"test1": &common.InputParam{Value: "testValue1", HasParsed: true}}
	pathParams := make(map[string]string)
	debugPathParams := make(map[string]string)
	err := buildPathParams(ctx, pathParams, debugPathParams)
	assert.Nil(t, err)
	assert.Len(t, pathParams, 0)
	assert.Len(t, debugPathParams, 0)
}

func TestBuildPathParams_Success(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.Params = []common.InnerParam{
		{Name: []string{"test1", util.ParamArray}, Required: true,
			ParamType: string(model.ArrayStringType), Position: model.ParamPositionPath},
		{Name: []string{"test2"}, Required: true, ParamType: string(model.FileType), Position: model.ParamPositionPath},
	}
	ctx.PathParams = common.InputParams{
		"test1.1": &common.InputParam{Value: "testValue11", HasParsed: true},
		"test1.2": &common.InputParam{Value: "testValue12", HasParsed: true, IsEncrypt: true},
		"test2":   &common.InputParam{Value: "testValue2", HasParsed: true},
	}
	pathParams := make(map[string]string)
	debugPathParams := make(map[string]string)
	err := buildPathParams(ctx, pathParams, debugPathParams)
	assert.Nil(t, err)
	assert.True(t, pathParams["test2"] == "testValue2" && (pathParams["test1"] == "testValue11,testValue12" || pathParams["test1"] == "testValue12,testValue11"))
	assert.True(t, debugPathParams["test2"] == "testValue2" && (debugPathParams["test1"] == "testValue11,****" || debugPathParams["test1"] == "****,testValue11"))
}

func TestAssignPathArrayParam_MissRequiredParam(t *testing.T) {
	ctx := model.NewContext()
	apiParam := common.InnerParam{Name: []string{"test", util.ParamArray},
		ParamType: string(model.ArrayStringType), Position: model.ParamPositionPath}
	ctx.Command.Params = []common.InnerParam{apiParam}
	pathParams := make(map[string]string)
	debugPathParams := make(map[string]string)
	err := buildPathParams(ctx, pathParams, debugPathParams)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, pathParams, 0)
	assert.Len(t, debugPathParams, 0)

	apiParam.Required = true
	ctx.Command.Params = []common.InnerParam{apiParam}
	err = buildPathParams(ctx, pathParams, debugPathParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, apiParam.GetParamName())))
	assert.Len(t, pathParams, 0)
	assert.Len(t, debugPathParams, 0)
}

func TestAssignPathArrayParam_StyleOrCollectionFormat(t *testing.T) {
	ctx := model.NewContext()
	apiParam := common.InnerParam{Name: []string{"test", util.ParamArray},
		Required: true, ParamType: string(model.ArrayStringType), Position: model.ParamPositionPath}
	ctx.Command.Params = []common.InnerParam{apiParam}
	ctx.PathParams = common.InputParams{
		"test.1": &common.InputParam{Value: "testValue1", HasParsed: true, IsEncrypt: true},
		"test.2": &common.InputParam{Value: "testValue2", HasParsed: true},
	}
	pathParams := make(map[string]string)
	debugPathParams := make(map[string]string)
	err := buildPathParams(ctx, pathParams, debugPathParams)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, pathParams["test"] == "testValue1,testValue2" || pathParams["test"] == "testValue2,testValue1")
	assert.True(t, debugPathParams["test"] == "****,testValue2" || debugPathParams["test"] == "testValue2,****")

	apiParam.Style = util.Swag3StyleLabel
	ctx.Command.Params = []common.InnerParam{apiParam}
	err = buildPathParams(ctx, pathParams, debugPathParams)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, pathParams["test"] == ".testValue1,testValue2" || pathParams["test"] == ".testValue2,testValue1")
	assert.True(t, debugPathParams["test"] == ".testValue2,****" || debugPathParams["test"] == ".****,testValue2")

	apiParam.Style = util.Swag3StyleMatrix
	ctx.Command.Params = []common.InnerParam{apiParam}
	err = buildPathParams(ctx, pathParams, debugPathParams)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, pathParams["test"] == ";test=testValue1,testValue2" || pathParams["test"] == ";test=testValue2,testValue1")
	assert.True(t, debugPathParams["test"] == ";test=****,testValue2" || debugPathParams["test"] == ";test=testValue2,****")

	apiParam.Style = util.NullString
	apiParam.CollectionFormat = util.Swag2CollectionFormatCSV
	ctx.Command.Params = []common.InnerParam{apiParam}
	err = buildPathParams(ctx, pathParams, debugPathParams)
	assert.Nil(t, err)
	assert.True(t, pathParams["test"] == "testValue1,testValue2" || pathParams["test"] == "testValue2,testValue1")
	assert.True(t, debugPathParams["test"] == "****,testValue2" || debugPathParams["test"] == "testValue2,****")
}

func TestAssignPathBasicParam_MissRequiredParam(t *testing.T) {
	ctx := model.NewContext()
	apiParam := common.InnerParam{Name: []string{"test"}, ParamType: string(model.StringType), Position: model.ParamPositionPath}
	ctx.Command.Params = []common.InnerParam{apiParam}
	ctx.PathParams = common.InputParams{"testA": &common.InputParam{Value: "testValue", HasParsed: true}}
	pathParams := make(map[string]string)
	debugPathParams := make(map[string]string)
	err := assignPathBasicParam(ctx, apiParam, pathParams, debugPathParams)
	assert.Nil(t, err)
	assert.Len(t, pathParams, 0)
	assert.Len(t, debugPathParams, 0)

	apiParam.Required = true
	err = assignPathBasicParam(ctx, apiParam, pathParams, debugPathParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, apiParam.GetParamName())))
	assert.Len(t, pathParams, 0)
	assert.Len(t, debugPathParams, 0)
}

func TestAssignPathBasicParam_Success(t *testing.T) {
	ctx := model.NewContext()
	apiParam := common.InnerParam{Name: []string{"test"}, ParamType: string(model.StringType), Position: model.ParamPositionPath}
	ctx.Command.Params = []common.InnerParam{apiParam}
	ctx.PathParams = common.InputParams{"test": &common.InputParam{Value: "testValue", HasParsed: true, IsEncrypt: true}}
	pathParams := make(map[string]string)
	debugPathParams := make(map[string]string)
	err := assignPathBasicParam(ctx, apiParam, pathParams, debugPathParams)
	assert.Nil(t, err)
	assert.Equal(t, "testValue", pathParams["test"])
	assert.Equal(t, "****", debugPathParams["test"])
}

func TestBuildRequestWhenDryRun(t *testing.T) {
	headerMap := map[string][]string{
		"param1":                  {"value1a", "value1b"},
		"param2":                  {"value2"},
		config.XAuthTokenOldParam: {"value3"},
		util.HeaderAuth:           {"value4a", "value4b"},
	}
	request := &http.Request{Header: headerMap, Method: util.PostMethod}
	preRequest := &model.CLIRequest{Body: `{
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
	buildRequestWhenDryRun(request, preRequest, "test.com", write)
	result := write.String()
	assert.Contains(t, result, "POST test.com")
	assert.Contains(t, result, "X-Auth-Token: "+util.AnonymousString)
	assert.Contains(t, result, util.HeaderAuth+": "+util.AnonymousString+util.Semicolon+util.AnonymousString)
	assert.Contains(t, result, "param1: value1a;value1b")
	assert.Contains(t, result, "\"group_id\": \"group_id_01\"")
}

func TestBuildCookie(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.Params = []common.InnerParam{}
	cliReq := model.GetCliRequestFromCtx(ctx)
	err := buildCookie(ctx, &cliReq)
	assert.Nil(t, err)

	ctx.Command.Params = []common.InnerParam{
		{Name: []string{"test1"}, Required: true, Position: model.ParamPositionCookie, ParamType: string(model.StringType)},
		{Name: []string{"test2", util.ParamArray}, Required: true, Position: model.ParamPositionCookie,
			ParamType: string(model.ArrayStringType), Style: util.Swag3StyleForm},
	}
	ctx.CookieParams = common.InputParams{
		"test2":   &common.InputParam{Value: "testValue2", HasParsed: true},
		"test2.1": &common.InputParam{Value: "testValue2.1", HasParsed: true},
		"test2.2": &common.InputParam{Value: "testValue2.2", HasParsed: true},
	}
	err = buildCookie(ctx, &cliReq)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, "test1")))

	ctx.CookieParams["test1"] = &common.InputParam{Value: "testValue1", HasParsed: true}
	err = buildCookie(ctx, &cliReq)
	assert.Nil(t, err)
	assert.True(t, cliReq.Cookie["test2"].Value == "test2=testValue2.1,testValue2.2" ||
		cliReq.Cookie["test2"].Value == "test2=testValue2.2,testValue2.1")
	assert.True(t, cliReq.Cookie["test1"].Value == "test1=testValue1")
}

func TestBuildCookie_JsonInput(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.Params = []common.InnerParam{
		{Name: []string{"testString"}, Required: true, ParamType: string(model.StringType), Position: model.ParamPositionCookie},
		{Name: []string{"testBoolean"}, Required: true, ParamType: string(model.BooleanType), Position: model.ParamPositionCookie},
		{Name: []string{"testInt"}, Required: true, ParamType: string(model.IntegerType), Position: model.ParamPositionCookie},
		{Name: []string{"testNumber"}, Required: true, ParamType: string(model.NumberType), Position: model.ParamPositionCookie},
		{Name: []string{"testArray", util.ParamArray}, Required: true, ParamType: string(model.ArrayStringType), Position: model.ParamPositionCookie},
	}
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{
		JsonKey: config.JsonInputOldParam, JsonFile: "testJsonValue",
		Content: &model.Skeleton{
			Cookie: map[string]interface{}{
				"testString":  "blue",
				"testBoolean": false,
				"testInt":     11,
				"testNumber":  22.55,
				"testArray.1": "testValue1",
				"testArray.2": "testValue2",
			},
		}}
	cliReq := model.GetCliRequestFromCtx(ctx)
	err := buildCookie(ctx, &cliReq)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, cliReq.Cookie, 5)
	assert.Equal(t, "testString=blue", cliReq.Cookie["testString"].Value)
	assert.Equal(t, "testBoolean=false", cliReq.Cookie["testBoolean"].Value)
	assert.Equal(t, "testInt=11", cliReq.Cookie["testInt"].Value)
	assert.Equal(t, "testNumber=22.55", cliReq.Cookie["testNumber"].Value)
	assert.True(t, cliReq.Cookie["testArray"].Value == "testArray=testValue1&testArray=testValue2" ||
		cliReq.Cookie["testArray"].Value == "testArray=testValue2&testArray=testValue1")
}

func TestBuildCookieParams_MissRequiredParam(t *testing.T) {
	ctx := model.NewContext()
	apiParam := common.InnerParam{Name: []string{"test"}, Required: true, ParamType: string(model.StringType), Position: model.ParamPositionCookie}
	ctx.Command.Params = []common.InnerParam{apiParam}
	ctx.CookieParams = common.InputParams{"test1": &common.InputParam{Value: "testValue1", HasParsed: true}}
	cliReq := model.GetCliRequestFromCtx(ctx)
	err := buildCookieParams(ctx, &cliReq)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, apiParam.GetParamName())))
	assert.Len(t, cliReq.Cookie, 0)
}

func TestBuildCookieParams_NonCookieParam(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.Params = []common.InnerParam{
		{Name: []string{"test"}, Required: true, ParamType: string(model.StringType), Position: model.ParamPositionPath},
	}
	ctx.CookieParams = common.InputParams{"test1": &common.InputParam{Value: "testValue1", HasParsed: true}}
	cliReq := model.GetCliRequestFromCtx(ctx)
	err := buildCookieParams(ctx, &cliReq)
	assert.Nil(t, err)
	assert.Len(t, cliReq.Cookie, 0)
}

func TestBuildCookieParams_Success(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.Params = []common.InnerParam{
		{Name: []string{"test1", util.ParamArray}, Required: true,
			ParamType: string(model.ArrayStringType), Position: model.ParamPositionCookie},
		{Name: []string{"test2"}, Required: true, ParamType: string(model.FileType), Position: model.ParamPositionCookie},
	}
	ctx.CookieParams = common.InputParams{
		"test1.1": &common.InputParam{Value: "testValue11", HasParsed: true},
		"test1.2": &common.InputParam{Value: "testValue12", HasParsed: true, IsEncrypt: true},
		"test2":   &common.InputParam{Value: "testValue2", HasParsed: true},
	}
	util.DryRunMode = true
	cliReq := model.GetCliRequestFromCtx(ctx)
	err := buildCookieParams(ctx, &cliReq)
	assert.Nil(t, err)
	assert.True(t, cliReq.Cookie["test1"].Value == "test1=****&test1=testValue11" ||
		cliReq.Cookie["test1"].Value == "test1=testValue11&test1=****")
	assert.Equal(t, "test2=testValue2", cliReq.Cookie["test2"].Value)

	util.DryRunMode = false
	err = buildCookieParams(ctx, &cliReq)
	assert.Nil(t, err)
	assert.True(t, cliReq.Cookie["test1"].Value == "test1=testValue12&test1=testValue11" ||
		cliReq.Cookie["test1"].Value == "test1=testValue11&test1=testValue12")
	assert.Equal(t, "test2=testValue2", cliReq.Cookie["test2"].Value)
}

func TestAssignCookieArrayParam_MissRequiredParam(t *testing.T) {
	ctx := model.NewContext()
	apiParam := common.InnerParam{Name: []string{"test", util.ParamArray},
		ParamType: string(model.ArrayStringType), Position: model.ParamPositionCookie}
	ctx.Command.Params = []common.InnerParam{apiParam}
	cliReq := model.GetCliRequestFromCtx(ctx)
	err := buildCookieParams(ctx, &cliReq)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, cliReq.Cookie, 0)

	apiParam.Required = true
	ctx.Command.Params = []common.InnerParam{apiParam}
	err = buildCookieParams(ctx, &cliReq)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, apiParam.GetParamName())))
	assert.Len(t, cliReq.Cookie, 0)
}

func TestAssignCookieArrayParam_StyleOrCollectionFormat(t *testing.T) {
	ctx := model.NewContext()
	apiParam := common.InnerParam{Name: []string{"test", util.ParamArray},
		Required: true, ParamType: string(model.ArrayStringType), Position: model.ParamPositionCookie}
	ctx.Command.Params = []common.InnerParam{apiParam}
	ctx.CookieParams = common.InputParams{
		"test.1": &common.InputParam{Value: "testValue1", HasParsed: true, IsEncrypt: true},
		"test.2": &common.InputParam{Value: "testValue2", HasParsed: true},
	}
	cliReq := model.GetCliRequestFromCtx(ctx)
	util.DryRunMode = true
	err := buildCookieParams(ctx, &cliReq)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, cliReq.Cookie["test"].Value == "test=****&test=testValue2" || cliReq.Cookie["test"].Value == "test=testValue2&test=****")

	apiParam.Style = util.Swag3StyleForm
	apiParam.Explode = true
	ctx.Command.Params = []common.InnerParam{apiParam}
	err = buildCookieParams(ctx, &cliReq)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, cliReq.Cookie["test"].Value == "test=testValue2&test=****" || cliReq.Cookie["test"].Value == "test=****&test=testValue2")

	apiParam.Explode = false
	ctx.Command.Params = []common.InnerParam{apiParam}
	err = buildCookieParams(ctx, &cliReq)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, cliReq.Cookie["test"].Value == "test=****,testValue2" || cliReq.Cookie["test"].Value == "test=testValue2,****")

	apiParam.Style = util.NullString
	apiParam.CollectionFormat = util.Swag2CollectionFormatCSV
	ctx.Command.Params = []common.InnerParam{apiParam}
	err = buildCookieParams(ctx, &cliReq)
	assert.Nil(t, err)
	assert.True(t, cliReq.Cookie["test"].Value == "test=****&test=testValue2" || cliReq.Cookie["test"].Value == "test=testValue2&test=****")
	util.DryRunMode = false
}

func TestAssignCookieBasicParam_MissRequiredParam(t *testing.T) {
	ctx := model.NewContext()
	apiParam := common.InnerParam{Name: []string{"test"}, ParamType: string(model.StringType), Position: model.ParamPositionCookie}
	ctx.Command.Params = []common.InnerParam{apiParam}
	ctx.CookieParams = common.InputParams{"testA": &common.InputParam{Value: "testValue", HasParsed: true}}
	cliReq := model.GetCliRequestFromCtx(ctx)
	err := buildCookieParams(ctx, &cliReq)
	assert.Nil(t, err)
	assert.Len(t, cliReq.Cookie, 0)

	apiParam.Required = true
	ctx.Command.Params = []common.InnerParam{apiParam}
	err = buildCookieParams(ctx, &cliReq)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, apiParam.GetParamName())))
	assert.Len(t, cliReq.Cookie, 0)
}

func TestAssignCookieBasicParam_Success(t *testing.T) {
	ctx := model.NewContext()
	apiParam := common.InnerParam{Name: []string{"test"}, ParamType: string(model.StringType), Position: model.ParamPositionCookie}
	ctx.Command.Params = []common.InnerParam{apiParam}
	ctx.CookieParams = common.InputParams{"test": &common.InputParam{Value: "testValue", HasParsed: true, IsEncrypt: true}}
	util.DryRunMode = true
	cliReq := model.GetCliRequestFromCtx(ctx)
	err := buildCookieParams(ctx, &cliReq)
	assert.Nil(t, err)
	assert.Equal(t, "test=****", cliReq.Cookie["test"].Value)
	util.DryRunMode = false
}

func TestAssignToPath(t *testing.T) {
	srcTemplate := "/v3/projects/{{project_id}}/{{domain_id}}"
	ctx := make(map[string]string, 2)
	ctx[model.ApiParamProjectId] = "project"
	dstSrc := assignToPath(srcTemplate, ctx)
	assert.Equal(t, "/v3/projects/project/{{domain_id}}", dstSrc)
	ctx[apiParamDomainId] = "domain"
	dstSrc = assignToPath(srcTemplate, ctx)
	assert.Equal(t, "/v3/projects/project/domain", dstSrc)
	srcTemplate = "/v3/projects/{{project_id}}/{{domain_id}}/{{project_id}}"
	dstSrc = assignToPath(srcTemplate, ctx)
	assert.Equal(t, "/v3/projects/project/domain/project", dstSrc)
}

func TestIsPathValid(t *testing.T) {
	path := "/v3/projects/{{project_id}}/{{domain_id}}"
	err := isPathValid(path)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, model.ApiParamProjectId)))
	path = "/v3/projects/{{project_id"
	err = isPathValid(path)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARSE_PATH_FAILED_ERROR, path)))
	path = "/v3/projects/{project_id}"
	err = isPathValid(path)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARSE_PATH_FAILED_ERROR, path)))
	path = "/v3/projects/project/domain"
	err = isPathValid(path)
	assert.Nil(t, err)
}

func TestGetProjectIdFromCtx(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{Region: "cn-north-7"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.ProjectIdParam = &common.InputParam{Value: "testProjectId", HasParsed: true}
	paramMap := map[string]string{}
	debugParamMap := map[string]string{}
	regionValue := &common.InputParam{Value: "cn-north-7", HasParsed: true}
	err = getProjectIdFromCtx(ctx, paramMap, debugParamMap, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testProjectId", paramMap[model.ApiParamProjectId])
	ctx.Command.ServiceCategory = "CodeArts"
	err = getProjectIdFromCtx(ctx, paramMap, debugParamMap, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, model.ApiParamProjectId)))
	ctx.Command.ServiceCategory = util.NullString
	ctx.Command.Conf.CustomProfile = &config.Profile{ProjectId: "testProjectIdValueOfNormalLength"}
	ctx.Command.Profile.ProjectId = "testProjectIdValue"
	ctx.ProjectIdParam.Value = util.NullString
	err = getProjectIdFromCtx(ctx, paramMap, debugParamMap, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testProjectIdValue", paramMap[model.ApiParamProjectId])

	ctx.Command.Profile.ProjectId = util.NullString
	ctx.Command.Profile.AuthMode = common.XAuthToken
	ctx.ProjectIdParam.Value = util.NullString
	err = getProjectIdFromCtx(ctx, paramMap, debugParamMap, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testProjectIdValueOfNormalLength", paramMap[model.ApiParamProjectId])

	ctx.Command.Conf.CustomProfile.ProjectId = util.NullString
	ctx.Command.Profile.ProjectId = util.NullString
	err = getProjectIdFromCtx(ctx, paramMap, debugParamMap, regionValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, model.ApiParamProjectId)))
}

func TestGetDomainIdFromCtx(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{Region: "cn-north-7"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.DomainIdParam = &common.InputParam{Value: "testDomainId", HasParsed: true}
	templateCtx := map[string]string{}
	debugTemplateCtx := map[string]string{}
	err = getDomainIdFromCtx(ctx, templateCtx, debugTemplateCtx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testDomainId", templateCtx[apiParamDomainId])

	ctx.Command.Conf.CustomProfile = &config.Profile{DomainId: "testDomainIdValueForNormalLength"}
	ctx.Command.Profile.DomainId = "testDomainIdValue"
	ctx.DomainIdParam.Value = util.NullString
	err = getDomainIdFromCtx(ctx, templateCtx, debugTemplateCtx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testDomainIdValue", templateCtx[apiParamDomainId])

	ctx.Command.Profile.DomainId = util.NullString
	ctx.DomainIdParam.Value = util.NullString
	config.IsGlobalService = true
	err = getDomainIdFromCtx(ctx, templateCtx, debugTemplateCtx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	config.IsGlobalService = false
	assert.Equal(t, "testDomainIdValueForNormalLength", templateCtx[apiParamDomainId])

	ctx.Command.Conf.CustomProfile.DomainId = util.NullString
	ctx.Command.Profile.DomainId = util.NullString
	err = getDomainIdFromCtx(ctx, templateCtx, debugTemplateCtx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, apiParamDomainId)))
}

func TestBuildFormDataParams_MissRequiredParam(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.Params = []common.InnerParam{
		{Name: []string{"test"}, Required: true, ParamType: string(model.StringType), Position: model.ParamPositionFormData},
	}
	formDataBuff := &bytes.Buffer{}
	ctx.FormData = common.InputParams{"test1": &common.InputParam{Value: "testValue1", HasParsed: true}}
	err := buildFormDataParams(ctx, multipart.NewWriter(formDataBuff))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, "test")))
	assert.Equal(t, util.NullString, formDataBuff.String())
}

func TestBuildFormDataParams_NonFormDataParam(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.Params = []common.InnerParam{
		{Name: []string{"test"}, Required: true, ParamType: string(model.StringType), Position: model.ParamPositionPath},
	}
	formDataBuff := &bytes.Buffer{}
	ctx.FormData = common.InputParams{"test1": &common.InputParam{Value: "testValue1", HasParsed: true}}
	err := buildFormDataParams(ctx, multipart.NewWriter(formDataBuff))
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, formDataBuff.String())
}

func TestBuildFormDataParams_Success(t *testing.T) {
	ctx := model.NewContext()
	ctx.Command.Params = []common.InnerParam{
		{Name: []string{"test1", util.ParamArray}, Required: true, ParamType: string(model.ArrayStringType), Position: model.ParamPositionFormData},
		{Name: []string{"test2"}, Required: true, ParamType: string(model.FileType), Position: model.ParamPositionFormData},
	}
	formDataBuff := &bytes.Buffer{}
	mpWriter := multipart.NewWriter(formDataBuff)
	tempFile := "formData.json"
	ctx.FormData = common.InputParams{
		"test1.1": &common.InputParam{Value: "testValue11", HasParsed: true},
		"test1.2": &common.InputParam{Value: "testValue12", HasParsed: true},
		"test2":   &common.InputParam{Value: tempFile, HasParsed: true},
	}
	err := buildFormDataParams(ctx, mpWriter)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, "test2", util.GetMessage(util.MSG_PARAM_FILE_CANNOT_FIND_ERROR))))

	formDataBuff.Reset()
	err = createFileForTest(tempFile, "TestBuildFormDataParams")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = buildFormDataParams(ctx, mpWriter)
	assert.Nil(t, err)
	err = mpWriter.Close()
	assert.Nil(t, err)
	if err == nil {
		util.RemovePath(tempFile)
	}
	result := formDataBuff.String()
	assert.Contains(t, result, `Content-Disposition: form-data; name="test1"`)
	assert.True(t, strings.Contains(result, "testValue11,testValue12") || strings.Contains(result, "testValue12,testValue11"))
	assert.Contains(t, result, `Content-Disposition: form-data; name="test2"; filename="formData.json"`)
	assert.Contains(t, result, "Content-Type: application/octet-stream")
	assert.Contains(t, result, "TestBuildFormDataParams")
}

func TestAssignFormDataArrayParam_MissRequiredParam(t *testing.T) {
	ctx := model.NewContext()
	apiParam := common.InnerParam{Name: []string{"test", util.ParamArray}, ParamType: string(model.ArrayStringType), Position: model.ParamPositionFormData}
	ctx.Command.Params = []common.InnerParam{apiParam}
	formDataBuff := &bytes.Buffer{}
	mpWriter := multipart.NewWriter(formDataBuff)
	err := assignFormDataArrayParam(ctx, mpWriter, apiParam)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, util.NullString, formDataBuff.String())

	apiParam.Required = true
	err = assignFormDataArrayParam(ctx, mpWriter, apiParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, apiParam.GetParamName())))
	assert.Equal(t, util.NullString, formDataBuff.String())
}

func TestAssignFormDataArrayParam_StyleOrCollectionFormat(t *testing.T) {
	ctx := model.NewContext()
	apiParam := common.InnerParam{Name: []string{"test", util.ParamArray}, Required: true, ParamType: string(model.ArrayStringType), Position: model.ParamPositionFormData}
	ctx.Command.Params = []common.InnerParam{apiParam}
	formDataBuff := &bytes.Buffer{}
	mpWriter := multipart.NewWriter(formDataBuff)
	ctx.FormData = common.InputParams{"test.1": &common.InputParam{Value: "testValue1", HasParsed: true},
		"test.2": &common.InputParam{Value: "testValue2", HasParsed: true}}
	err := assignFormDataArrayParam(ctx, mpWriter, apiParam)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = mpWriter.Close()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	result := formDataBuff.String()
	assert.Contains(t, result, `Content-Disposition: form-data; name="test"`)
	assert.True(t, strings.Contains(result, "testValue1,testValue2") || strings.Contains(result, "testValue2,testValue1"))

	apiParam.Style = util.Swag3StyleLabel
	formDataBuff.Reset()
	err = assignFormDataArrayParam(ctx, mpWriter, apiParam)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = mpWriter.Close()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	result = formDataBuff.String()
	assert.Contains(t, result, `Content-Disposition: form-data; name="test"`)
	assert.True(t, strings.Contains(result, "testValue1,testValue2") || strings.Contains(result, "testValue2,testValue1"))

	apiParam.Style = util.NullString
	apiParam.CollectionFormat = util.Swag2CollectionFormatSSV
	formDataBuff.Reset()
	err = assignFormDataArrayParam(ctx, mpWriter, apiParam)
	assert.Nil(t, err)
	err = mpWriter.Close()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	result = formDataBuff.String()
	assert.Contains(t, result, `Content-Disposition: form-data; name="test"`)
	assert.True(t, strings.Contains(result, "testValue1 testValue2") || strings.Contains(result, "testValue2 testValue1"))
}

func TestAssignFormDataArrayParam_FileArray(t *testing.T) {
	ctx := model.NewContext()
	apiParam := common.InnerParam{Name: []string{"test", util.ParamArray}, Required: true, ParamType: "array<file>", Position: model.ParamPositionFormData}
	ctx.Command.Params = []common.InnerParam{apiParam}
	formDataBuff := &bytes.Buffer{}
	mpWriter := multipart.NewWriter(formDataBuff)
	ctx.FormData = common.InputParams{
		"test.1": &common.InputParam{Value: "testValue1.json", HasParsed: true},
		"test.2": &common.InputParam{Value: "testValue2.json", HasParsed: true},
	}
	err := assignFormDataArrayParam(ctx, mpWriter, apiParam)
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, formDataBuff.String())
}

func TestAssignFormDataBasicParam_MissRequiredParam(t *testing.T) {
	ctx := model.NewContext()
	apiParam := common.InnerParam{Name: []string{"test"}, ParamType: string(model.StringType), Position: model.ParamPositionFormData}
	ctx.Command.Params = []common.InnerParam{apiParam}
	formDataBuff := &bytes.Buffer{}
	mpWriter := multipart.NewWriter(formDataBuff)
	ctx.FormData = common.InputParams{"test1": &common.InputParam{Value: "testValue", HasParsed: true}}
	err := assignFormDataBasicParam(ctx, mpWriter, apiParam)
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, formDataBuff.String())

	apiParam.Required = true
	err = assignFormDataBasicParam(ctx, mpWriter, apiParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, apiParam.GetParamName())))
	assert.Equal(t, util.NullString, formDataBuff.String())
}

func TestAssignFormDataBasicParam_BaseParam(t *testing.T) {
	ctx := model.NewContext()
	apiParam := common.InnerParam{Name: []string{"test"}, ParamType: string(model.StringType), Position: model.ParamPositionFormData}
	ctx.Command.Params = []common.InnerParam{apiParam}
	formDataBuff := &bytes.Buffer{}
	mpWriter := multipart.NewWriter(formDataBuff)
	ctx.FormData = common.InputParams{"test": &common.InputParam{Value: "testValue", HasParsed: true}}
	err := assignFormDataBasicParam(ctx, mpWriter, apiParam)
	assert.Nil(t, err)
	err = mpWriter.Close()
	assert.Nil(t, err)
	result := formDataBuff.String()
	assert.Contains(t, result, `Content-Disposition: form-data; name="test"`)
	assert.Contains(t, result, "testValue")
}

func TestAssignFormDataBasicParam_FileParam(t *testing.T) {
	ctx := model.NewContext()
	apiParam := common.InnerParam{Name: []string{"test"}, ParamType: string(model.FileType), Position: model.ParamPositionFormData}
	ctx.Command.Params = []common.InnerParam{apiParam}
	formDataBuff := &bytes.Buffer{}
	mpWriter := multipart.NewWriter(formDataBuff)
	tempFile := "formData.json"
	ctx.FormData = common.InputParams{
		"test": &common.InputParam{Value: tempFile, HasParsed: true},
	}
	err := assignFormDataBasicParam(ctx, mpWriter, apiParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, "test", util.GetMessage(util.MSG_PARAM_FILE_CANNOT_FIND_ERROR))))

	err = createFileForTest(tempFile, "TestAssignFormDataBasicParam")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = assignFormDataBasicParam(ctx, mpWriter, apiParam)
	assert.Nil(t, err)
	err = mpWriter.Close()
	assert.Nil(t, err)
	if err == nil {
		util.RemovePath(tempFile)
	}
	result := formDataBuff.String()
	assert.Contains(t, result, `Content-Disposition: form-data; name="test"; filename="formData.json"`)
	assert.Contains(t, result, "Content-Type: application/octet-stream")
	assert.Contains(t, result, "TestAssignFormDataBasicParam")
}

func TestBuildReqCookies(t *testing.T) {
	params := common.InputParams{"test": &common.InputParam{Value: "test=testValue", HasParsed: true}}
	req, err := http.NewRequest(util.GetMethod, util.NullString, bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	buildReqCookies(params, req)
	result := req.Header.Get("Cookie")
	assert.Equal(t, "test=testValue", result)
	params["test"].Value = "test=test1&test=****&test=test3"
	req.Header.Del("Cookie")

	buildReqCookies(params, req)
	result = req.Header.Get("Cookie")
	assert.Equal(t, "test=test1&test=****&test=test3", result)
	req.Header.Del("Cookie")

	params["id"] = &common.InputParam{Value: "id=xx,yy,zz", HasParsed: true}
	buildReqCookies(params, req)
	result = req.Header.Get("Cookie")
	assert.True(t, result == `test=test1&test=****&test=test3; id="xx,yy,zz"` ||
		result == `id="xx,yy,zz"; test=test1&test=****&test=test3`)
	req.Header.Del("Cookie")

	delete(params, "test")
	params["id"] = &common.InputParam{Value: "id=xx|yy|zz", HasParsed: true}
	buildReqCookies(params, req)
	result = req.Header.Get("Cookie")
	assert.Equal(t, "id=xx|yy|zz", result)
}

func TestBuildRequestBody_jsonInput(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{Region: "cn-north-7"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Request = model.CLIRequest{
		Scheme:           model.HttpsScheme,
		HostList:         []string{"host.test.xx"},
		XApiExplorerAuth: true,
		ContentType:      "application/json;charset=UTF-8",
	}
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{
		JsonKey: config.JsonInputOldParam, JsonFile: "test",
		Content: &model.Skeleton{
			Body: map[string]interface{}{"test1": "test", "test2": []interface{}{[]string{"Aa", "cc"}, []string{"ff", "kk"}}}}}
	cliRequest := model.GetCliRequestFromCtx(ctx)
	err = buildRequestBody(ctx, &cliRequest)
	assert.Nil(t, err)
	assert.Equal(t, `{"test1":"test","test2":[["Aa","cc"],["ff","kk"]]}`, cliRequest.Body)
}

func TestBuildFormData_jsonInput(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{Region: "cn-north-7"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	apiParam := common.InnerParam{Name: []string{"test"}, Required: true, ParamType: string(model.StringType), Position: model.ParamPositionFormData}
	ctx.Command.Params = []common.InnerParam{apiParam}
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{
		JsonKey: config.JsonInputOldParam, JsonFile: "testFormData.json",
		Content: &model.Skeleton{FormData: map[string]interface{}{"test": "test1Value"}}}
	cliReq := model.GetCliRequestFromCtx(ctx)
	err = buildFormData(ctx, &cliReq)
	assert.Nil(t, err)
	assert.Equal(t, "test1Value", ctx.FormData["test"].Value)
	buffer, ok := cliReq.Body.(*bytes.Buffer)
	assert.True(t, ok)
	if ok {
		assert.Contains(t, buffer.String(), `Content-Disposition: form-data; name="test"`)
		buffer.Reset()
	}

	ctx.Command.JsonInputInfo.Content.FormData = map[string]interface{}{"test1": "test1Value", "test2": "testBuildFormData.txt"}
	err = buildFormData(ctx, &cliReq)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, apiParam.GetParamName())))

	err = createFileForTest("testBuildFormData.txt", "testBuildFormData")
	assert.Nil(t, err)
	defer util.RemovePath("testBuildFormData.txt")
	ctx.Command.Params = []common.InnerParam{
		{Name: []string{"test1"}, ParamType: string(model.StringType), Position: model.ParamPositionFormData},
		{Name: []string{"test2"}, ParamType: string(model.FileType), Position: model.ParamPositionFormData},
	}
	err = buildFormData(ctx, &cliReq)
	assert.Nil(t, err)
	buffer, ok = cliReq.Body.(*bytes.Buffer)
	assert.True(t, ok)
	if ok {
		assert.Contains(t, buffer.String(), `Content-Disposition: form-data; name="test2"; filename="testBuildFormData.txt"`)
		buffer.Reset()
	}

	ctx.Command.JsonInputInfo = nil
	ctx.FormData = make(common.InputParams)
	err = buildFormData(ctx, &cliReq)
	assert.Nil(t, err)
}

func createFileForTest(path, data string) error {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	if err != nil {
		return err
	}
	defer f.Close()
	_, err = f.WriteString(fmt.Sprintf("%s\n", data))
	return err
}

func TestSwag2CollectionFormatArrayRender(t *testing.T) {
	name := "test"
	value := []string{"testA", "testB"}
	assert.Equal(t, "testA,testB", swag2CollectionFormatArrayRender(value, name, util.Swag2CollectionFormatCSV))
	assert.Equal(t, "testA testB", swag2CollectionFormatArrayRender(value, name, util.Swag2CollectionFormatSSV))
	assert.Equal(t, "testA\ttestB", swag2CollectionFormatArrayRender(value, name, util.Swag2CollectionFormatTSV))
	assert.Equal(t, "testA|testB", swag2CollectionFormatArrayRender(value, name, util.Swag2CollectionFormatPipes))
	assert.Equal(t, "test=testA&test=testB", swag2CollectionFormatArrayRender(value, name, util.Swag2CollectionFormatMulti))
	assert.Equal(t, util.NullString, swag2CollectionFormatArrayRender(value, name, util.NullString))
}

func TestSwag3StyleArrayRender(t *testing.T) {
	name := "test"
	value := []string{"testA", "testB"}
	assert.Equal(t, ";test=testA;test=testB", swag3StyleArrayRender(value, name, util.Swag3StyleMatrix, true))
	assert.Equal(t, ";test=testA,testB", swag3StyleArrayRender(value, name, util.Swag3StyleMatrix, false))
	assert.Equal(t, ".testA.testB", swag3StyleArrayRender(value, name, util.Swag3StyleLabel, true))
	assert.Equal(t, ".testA,testB", swag3StyleArrayRender(value, name, util.Swag3StyleLabel, false))
	assert.Equal(t, "test=testA&test=testB", swag3StyleArrayRender(value, name, util.Swag3StyleForm, true))
	assert.Equal(t, "test=testA,testB", swag3StyleArrayRender(value, name, util.Swag3StyleForm, false))
	assert.Equal(t, "testA,testB", swag3StyleArrayRender(value, name, util.Swag3StyleSimple, true))
	assert.Equal(t, "testA,testB", swag3StyleArrayRender(value, name, util.Swag3StyleSimple, false))
	assert.Equal(t, util.NullString, swag3StyleArrayRender(value, name, util.Swag3StyleSpaceDelimited, true))
	assert.Equal(t, "testA%20testB", swag3StyleArrayRender(value, name, util.Swag3StyleSpaceDelimited, false))
	assert.Equal(t, util.NullString, swag3StyleArrayRender(value, name, util.Swag3StylePipeDelimited, true))
	assert.Equal(t, "testA|testB", swag3StyleArrayRender(value, name, util.Swag3StylePipeDelimited, false))
	assert.Equal(t, util.NullString, swag3StyleArrayRender(value, name, util.NullString, true))
}

func TestIsMatchedNonBodyParam(t *testing.T) {
	target := common.InnerParam{Name: []string{"testA", util.ParamArray}}
	paramKey := "testA.1"
	paramValue := &common.InputParam{
		Value:           "testValue",
		MatchedApiType:  common.TotalMatched,
		MatchedApiParam: target,
	}
	assert.True(t, isMatchedNonBodyParam(target, paramValue, paramKey))

	paramValue.MatchedApiParam = common.InnerParam{Name: []string{"testB", util.ParamArray}}
	assert.False(t, isMatchedNonBodyParam(target, paramValue, paramKey))

	paramKey = "testB.1"
	assert.False(t, isMatchedNonBodyParam(target, paramValue, paramKey))
}
