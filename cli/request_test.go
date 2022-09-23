// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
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
	assert.EqualError(t, err, "invalid request data")
}

var headerParamCtx = &model.Context{
	Command: &model.Command{
		Service:    "HWCloudCliTest",
		Definition: &meta.ApiDefinition{},
		JsonInputInfo: &model.JsonInputInfo{Key: config.JsonInput, Value: "xxx", Content: &model.JsonInputMap{
			Header: map[string]interface{}{
				"csvMod":     []interface{}{111, 222},
				"tsvMod":     []interface{}{333, 444},
				"X-Language": "zh-cn",
			},
		}},
		Profile: &config.Profile{
			DomainId: "654321",
		},
	},
	PathParams: meta.UserParams{
		"level":      &meta.UserParamValue{Value: "create", HasParsed: true},
		"service_id": &meta.UserParamValue{Value: "112233", HasParsed: true},
	},
	InputParams:    make(meta.UserParams),
	Options:        make(meta.UserParams),
	QueryParams:    make(meta.UserParams),
	HeaderParams:   make(meta.UserParams),
	FormData:       make(meta.UserParams),
	CookieParams:   make(meta.UserParams),
	AuthParams:     make(meta.UserParams),
	BodyParams:     make(meta.UserParams),
	DebugRequest:   meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}},
	ProjectIdParam: &meta.UserParamValue{},
	DomainIdParam:  &meta.UserParamValue{},
}

func TestBuildQuery(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command = &model.Command{Service: "HWCloudCliTest", Definition: &meta.ApiDefinition{}}
	ctx.QueryParams = meta.UserParams{
		"test1":   &meta.UserParamValue{Value: "test11", HasParsed: true},
		"test2":   &meta.UserParamValue{Value: "test22", HasParsed: true},
		"test3.1": &meta.UserParamValue{Value: "aaaaa", HasParsed: true},
		"test3.2": &meta.UserParamValue{Value: "bbbbbb", HasParsed: true},
	}
	cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
	ctx.Command.Definition.Params = []meta.InnerParam{{
		ParamName:        "test3.[N]",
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
	assert.Len(t, cliRequest.Query, 32)
	assert.Contains(t, cliRequest.Query, "?")
	assert.Contains(t, cliRequest.Query, "&")
	assert.Contains(t, cliRequest.Query, "test1=test11")
	assert.Contains(t, cliRequest.Query, "test3=")
	assert.Contains(t, cliRequest.Query, "aaaaa")
	assert.Contains(t, cliRequest.Query, "bbbbbb")
	assert.Contains(t, cliRequest.Query, ",")

	if err := queryParamsInJsonInputForTest(ctx, t); err != nil {
		return
	}

	ctx.QueryParams = meta.UserParams{}
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{Key: config.JsonInput, Value: "xxx", Content: &model.JsonInputMap{
		Query: map[string]interface{}{
			"test1": "test",
			"test2": []interface{}{[]string{"Aa", "cc"}, []string{"ff", "kk"}},
		}}}
	cliRequest = &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
	err = buildQuery(ctx, cliRequest)
	assert.NotNil(t, err)
}

func queryParamsInJsonInputForTest(ctx *model.Context, t *testing.T) error {
	ctx.QueryParams = meta.UserParams{}
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{Key: config.JsonInput, Value: "xxx", Content: &model.JsonInputMap{
		Query: map[string]interface{}{
			"test1": "test",
			"test2": false,
			"test3": []interface{}{1.5, 1.6},
			"test4": []interface{}{false, true},
		}}}
	ctx.Command.Definition.Params = []meta.InnerParam{{
		ParamName: "test3.[N]",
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
		ParamName: "test4.[N]",
		Required:  true,
		Position:  "query",
		ParamType: "array",
		Style:     "form",
		Explode:   true,
	}}
	cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
	err := buildQuery(ctx, cliRequest)
	assert.Nil(t, err)
	if err != nil {
		return err
	}
	assert.Len(t, cliRequest.Query, 49)
	assert.Contains(t, cliRequest.Query, "1.5")
	assert.Contains(t, cliRequest.Query, ",")
	assert.Contains(t, cliRequest.Query, "1.6")
	assert.Contains(t, cliRequest.Query, "&")
	assert.Contains(t, cliRequest.Query, "test2=false")
	assert.Contains(t, cliRequest.Query, "test4=false")
	assert.Contains(t, cliRequest.Query, "test4=true")
	return nil
}

func TestBuildHost(t *testing.T) {
	ctx := &model.Context{Command: &model.Command{Service: "HWCloudCliTest"}, DebugRequest: meta.CLIRequest{Host: "cloud"}}
	ctx.HeaderParams = meta.UserParams{
		"test1": &meta.UserParamValue{Value: "test11", HasParsed: true},
		"test2": &meta.UserParamValue{Value: "test22", HasParsed: true},
		"Host":  &meta.UserParamValue{Value: "test22.huawei.com", HasParsed: true},
	}
	cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}, Host: "query"}
	buildHost(ctx, cliRequest)
	assert.Equal(t, "query", cliRequest.Host)
	assert.Equal(t, "cloud", ctx.DebugRequest.Host)

	ctx.Command.Service = model.ObsServer
	buildHost(ctx, cliRequest)
	assert.Equal(t, "test22.query", cliRequest.Host)
	assert.Equal(t, "test22.cloud", ctx.DebugRequest.Host)

	cliRequest.Host = "query"
	ctx.DebugRequest.Host = "cloud"
	ctx.HeaderParams[util.HeaderHost].IsEncrypt = true
	buildHost(ctx, cliRequest)
	assert.Equal(t, "test22.query", cliRequest.Host)
	assert.Equal(t, "****.cloud", ctx.DebugRequest.Host)

	ctx.HeaderParams = meta.UserParams{"Host": &meta.UserParamValue{Value: "test22.myself.com", HasParsed: true}}
	buildHost(ctx, cliRequest)
	assert.Equal(t, "test22", cliRequest.Host)
	assert.Equal(t, "test22", ctx.DebugRequest.Host)

	ctx.HeaderParams[util.HeaderHost].IsEncrypt = true
	buildHost(ctx, cliRequest)
	assert.Equal(t, "test22", cliRequest.Host)
	assert.Equal(t, util.AnonymousString, ctx.DebugRequest.Host)
}

func TestBuildPath(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command = &model.Command{Service: "HWCloudCliTest", Definition: &meta.ApiDefinition{}}
	// 无路径参数
	cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}, Path: "v1/path/"}
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	err := buildPath(ctx, cliRequest, regionValue)
	assert.Nil(t, err)

	ctx.Command.JsonInputInfo = &model.JsonInputInfo{Key: config.JsonInput, Value: "xxx", Content: &model.JsonInputMap{
		Path: map[string]interface{}{
			"project_id": "123xx456",
			"csvMod":     []interface{}{"black", "brown"},
			"tsvMod":     []interface{}{"blue", "red"},
		}}}
	// 路径参数以jsonInput形式输入
	if err = pathParamsInJsonInputForTest(cliRequest, ctx, regionValue, t); err != nil {
		return
	}

	ctx.Command.JsonInputInfo.Content.Path = nil
	ctx.PathParams = meta.UserParams{
		config.Level: &meta.UserParamValue{Value: "create", HasParsed: true},
		"service_id": &meta.UserParamValue{Value: "112233", HasParsed: true},
	}
	// 路径参数以普通形式输入
	if err = pathParamsNoInJsonInputForTest(cliRequest, ctx, regionValue, t); err != nil {
		return
	}
	// 缺少路径参数
	cliRequest.Path = "v1/path/{{level}}/{{service_id}}/{{is_multi}}"
	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, buildNewParamForTest("is_multi"))
	err = buildPath(ctx, cliRequest, regionValue)
	assert.NotNil(t, err)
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

func pathParamsInJsonInputForTest(cliRequest *meta.CLIRequest, ctx *model.Context, regionValue *meta.UserParamValue, t *testing.T) error {
	cliRequest.Path = "v1/path/{{project_id}}"
	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, buildNewParamForTest(model.UserProjectId))
	err := buildPath(ctx, cliRequest, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return err
	}
	assert.Equal(t, "v1/path/123xx456", cliRequest.Path)
	cliRequest.Path = "v1/path/{{tsvMod}}"
	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, meta.InnerParam{
		ParamName: "tsvMod.[N]",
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
		ParamName:        "csvMod.[N]",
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
	assert.Contains(t, cliRequest.Path, "v1/path/123xx456/")
	assert.Contains(t, cliRequest.Path, "black")
	assert.Contains(t, cliRequest.Path, "|")
	assert.Contains(t, cliRequest.Path, "brown")
	return nil
}

func TestBuildRequestWhenDryRun(t *testing.T) {
	headerMap := map[string][]string{
		"key1":            {"value1a", "value1b"},
		"key2":            {"value2"},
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
        "no_password_access": true,
        "security_group_id": "security_group_id"
    }`}
	write := new(bytes.Buffer)
	buildRequestWhenDryRun(request, preRequest, config.ApiExplorerDomain, write)
	assert.Contains(t, write.String(), "POST")
	assert.Contains(t, write.String(), "apiexplorer.cn-north-7.myhuaweicloud")
	assert.Contains(t, write.String(), "key1: value1a;value1b")
	assert.Contains(t, write.String(), "X-Auth-Token: ****")
	assert.Contains(t, write.String(), "Authorization: ****;****")
	assert.Contains(t, write.String(), "\"security_group_id\": \"security_group_id\"")
}

func TestAssemblePathBasicParam(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command = &model.Command{Service: "HWCloudCliTest", Definition: &meta.ApiDefinition{}}
	paramKey := "pathParam"
	paramValue := "test"
	ctx.PathParams = meta.UserParams{paramKey: &meta.UserParamValue{Value: paramValue, HasParsed: true}}
	apiParam := meta.InnerParam{ParamName: paramKey}
	pathParams := map[string]string{}
	debugPathParams := map[string]string{}
	assemblePathBasicParam(ctx, apiParam, pathParams, debugPathParams)
	assert.Equal(t, paramValue, pathParams[paramKey])
	assert.Equal(t, paramValue, debugPathParams[paramKey])
	ctx.Command.Service = model.ObsServer
	ctx.PathParams = meta.UserParams{paramKey: &meta.UserParamValue{Value: paramValue, HasParsed: true, IsEncrypt: true}}
	assemblePathBasicParam(ctx, apiParam, pathParams, debugPathParams)
	assert.Equal(t, paramValue, pathParams[paramKey])
	assert.Equal(t, util.AnonymousString, debugPathParams[paramKey])
}

func TestBuildHeader(t *testing.T) {
	cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
	headerParamCtx.Command.Definition.Params = append(headerParamCtx.Command.Definition.Params, meta.InnerParam{
		ParamName: "csvMod.[N]",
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
	cliRequest = &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
	headerParamCtx.HeaderParams = nil
	headerParamCtx.Command.Definition.Params = append(headerParamCtx.Command.Definition.Params, meta.InnerParam{
		ParamName:        "tsvMod.[N]",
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
	assert.Contains(t, cliRequest.Headers["tsvMod"].Value, "|")
	assert.Contains(t, cliRequest.Headers["tsvMod"].Value, "444")
}

func TestBuildCookieJsonInput(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{Key: config.JsonInput, Value: "xxx", Content: &model.JsonInputMap{
		Cookie: map[string]interface{}{
			"sidString":  "blue",
			"sidBoolean": false,
			"sidInt":     111111,
			"sidNumber":  2222.555,
		},
	}}
	cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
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
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{Key: config.JsonInput, Value: "xxx", Content: &model.JsonInputMap{
		Cookie: map[string]interface{}{
			"sidString": []string{"blue", "black"},
		},
	}}
	cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
	err := buildCookie(ctx, cliRequest)
	assert.NotNil(t, err)

	ctx = model.InitializeNewCLIContext()
	ctx.Command = &model.Command{Service: "HWCloudCliTestTriple", Definition: &meta.ApiDefinition{}}
	ctx.CookieParams = meta.UserParams{"sidString": &meta.UserParamValue{Value: "blue", HasParsed: true},
		"sidBoolean": &meta.UserParamValue{Value: "false", HasParsed: true},
		"sidInt":     &meta.UserParamValue{Value: "111111", HasParsed: true},
		"sidNumber":  &meta.UserParamValue{Value: "2222.555", HasParsed: true}}

	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, meta.InnerParam{
		ParamName: "sidInt",
		Required:  true,
		Position:  "cookie",
		ParamType: "array",
	})
	cliRequest = &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
	err = buildCookie(ctx, cliRequest)
	assert.NotNil(t, err)
}

func TestBuildCookieOrdinary(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command = &model.Command{Service: "HWCloudCliTestTriple", Definition: &meta.ApiDefinition{}}
	ctx.CookieParams = meta.UserParams{"sidString": &meta.UserParamValue{Value: "blue", HasParsed: true},
		"sidBoolean": &meta.UserParamValue{Value: "false", HasParsed: true},
		"sidInt":     &meta.UserParamValue{Value: "111111", HasParsed: true},
		"sidNumber":  &meta.UserParamValue{Value: "2222.555", HasParsed: true}}
	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, meta.InnerParam{
		ParamName: "sidInt",
		Required:  true,
		Position:  "cookie",
		ParamType: "integer",
	})
	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, meta.InnerParam{
		ParamName: "sidNumber",
		Required:  true,
		Position:  "cookie",
		ParamType: "number",
	})
	cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
	err := buildCookie(ctx, cliRequest)
	assert.Nil(t, err)
	if err == nil {
		assert.Len(t, cliRequest.Cookie, 2)
		assert.Equal(t, "2222.555", cliRequest.Cookie["sidNumber"].Value)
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
	assert.NotNil(t, err)
	if err != nil {
		assert.Equal(t, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, "project_id"), err.Error())
	}
	path = "/v3/projects/{{project_id"
	err = isPathValid(path)
	assert.NotNil(t, err)
	if err != nil {
		assert.Equal(t, util.GetMessageWithOneParam(util.MSG_PARSE_PATH_FAILED_ERROR, path), err.Error())
	}
	path = "/v3/projects/{project_id}"
	err = isPathValid(path)
	assert.NotNil(t, err)
	if err != nil {
		assert.Equal(t, util.GetMessageWithOneParam(util.MSG_PARSE_PATH_FAILED_ERROR, path), err.Error())
	}
	path = "/v3/projects/project/domain"
	err = isPathValid(path)
	assert.Nil(t, err)
}

func pathParamsNoInJsonInputForTest(cliRequest *meta.CLIRequest, ctx *model.Context, regionValue *meta.UserParamValue, t *testing.T) error {
	cliRequest.Path = "v1/path/{{level}}/{{service_id}}"
	ctx.Command.Definition.Params = []meta.InnerParam{buildNewParamForTest(config.Level)}
	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, buildNewParamForTest("service_id"))
	err := buildPath(ctx, cliRequest, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return err
	}
	assert.Equal(t, "v1/path/create/112233", cliRequest.Path)
	ctx.PathParams["domain_id"] = &meta.UserParamValue{Value: "654321", HasParsed: true}

	cliRequest.Path = "v1/path/{{level}}/{{service_id}}/{{domain_id}}"
	ctx.Command.Definition.Params = append(ctx.Command.Definition.Params, buildNewParamForTest("domain_id"))
	err = buildPath(ctx, cliRequest, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return err
	}
	assert.Equal(t, "v1/path/create/112233/654321", cliRequest.Path)
	return nil
}

func TestGetProjectIdFromCtx(t *testing.T) {
	context := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{Region: "cn-north-7"})
	context.ProjectIdParam = &meta.UserParamValue{Value: "xx", HasParsed: true}
	paramMap := map[string]string{}
	debugParamMap := map[string]string{}
	regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
	err := getProjectIdFromCtx(context, paramMap, debugParamMap, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "xx", paramMap[model.UserProjectId])
	context.Command.ServiceCategory = "DevCloud"
	err = getProjectIdFromCtx(context, paramMap, debugParamMap, regionValue)
	assert.NotNil(t, err)
	context.Command.ServiceCategory = util.NullString
	context.Command.Conf.CustomProfile = &config.Profile{ProjectId: "projectIdxxxxxxxxxxxxxxxxxxxx001"}
	context.Command.Profile.ProjectId = "ww"
	context.ProjectIdParam.Value = util.NullString
	err = getProjectIdFromCtx(context, paramMap, debugParamMap, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "ww", paramMap[model.UserProjectId])

	context.Command.Profile.ProjectId = util.NullString
	context.Command.Profile.AuthMode = meta.XAuthToken
	context.ProjectIdParam.Value = util.NullString
	err = getProjectIdFromCtx(context, paramMap, debugParamMap, regionValue)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "projectIdxxxxxxxxxxxxxxxxxxxx001", paramMap[model.UserProjectId])

	context.Command.Conf.CustomProfile.ProjectId = util.NullString
	context.Command.Profile.ProjectId = util.NullString
	err = getProjectIdFromCtx(context, paramMap, debugParamMap, regionValue)
	assert.NotNil(t, err)
}

func TestGetDomainIdFromCtx(t *testing.T) {
	context := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{Region: "cn-north-7"})
	context.DomainIdParam = &meta.UserParamValue{Value: "xx", HasParsed: true}
	templateCtx := map[string]string{}
	debugTemplateCtx := map[string]string{}
	err := getDomainIdFromCtx(context, templateCtx, debugTemplateCtx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "xx", templateCtx[userDomainId])

	context.Command.Conf.CustomProfile = &config.Profile{DomainId: "domainIdxxxxxxxxxxxxxxxxxxxxx001"}
	context.Command.Profile.DomainId = "ww"
	context.DomainIdParam.Value = util.NullString
	err = getDomainIdFromCtx(context, templateCtx, debugTemplateCtx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "ww", templateCtx[userDomainId])

	context.Command.Profile.DomainId = util.NullString
	context.DomainIdParam.Value = util.NullString
	itemGlobal := config.IsGlobalService
	config.IsGlobalService = true
	err = getDomainIdFromCtx(context, templateCtx, debugTemplateCtx)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	config.IsGlobalService = itemGlobal
	assert.Equal(t, "domainIdxxxxxxxxxxxxxxxxxxxxx001", templateCtx[userDomainId])

	context.Command.Conf.CustomProfile.DomainId = util.NullString
	context.Command.Profile.DomainId = util.NullString
	err = getDomainIdFromCtx(context, templateCtx, debugTemplateCtx)
	assert.NotNil(t, err)
}

func TestBuildFormDataParams(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Command.Definition = &meta.ApiDefinition{Params: []meta.InnerParam{
		{ParamName: "aaa", ParamType: string(model.StringType)},
		{ParamName: "bbb", ParamType: string(model.FileParamType)}}}
	formDataBuff := &bytes.Buffer{}
	mpWriter := multipart.NewWriter(formDataBuff)
	ctx.FormData = meta.UserParams{"test": &meta.UserParamValue{Value: "xxx", HasParsed: true}}
	err := buildFormDataParams(ctx, mpWriter)
	assert.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, "test"))

	ctx.FormData = meta.UserParams{"aaa": &meta.UserParamValue{Value: "xxx", HasParsed: true}}
	err = buildFormDataParams(ctx, mpWriter)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Contains(t, formDataBuff.String(), "xxx")
	assert.Contains(t, formDataBuff.String(), "Content-Disposition: form-data; name=\"aaa\"")

	ctx.FormData = meta.UserParams{"aaa": &meta.UserParamValue{Value: "xxx", HasParsed: true},
		"bbb": &meta.UserParamValue{Value: "xxx", HasParsed: true}}
	err = buildFormDataParams(ctx, mpWriter)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, "bbb", util.GetMessage(util.MSG_PARAM_FILE_CANNOT_FIND_ERROR))))
	err = mpWriter.Close()
	assert.Nil(t, err)
	if err != nil {
		return
	}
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
	ctx.FormData = meta.UserParams{"testFormDataFile": &meta.UserParamValue{Value: "formData.json", HasParsed: true}}
	err = buildFormDataParams(ctx, mpWriter)
	assert.Nil(t, err)
	err = mpWriter.Close()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	util.RemovePath(tempFile)
}

func TestBuildEndpoint(t *testing.T) {
	ctx := &model.Context{Command: &model.Command{Service: "HWCloudCliTest"}, DebugRequest: meta.CLIRequest{}}
	ctx.Options = meta.UserParams{
		config.EndpointWithCli: &meta.UserParamValue{Value: "test1", HasParsed: true, IsEncrypt: true},
	}
	cliRequest := &meta.CLIRequest{Endpoint: "test"}
	buildEndpoint(ctx, cliRequest)
	assert.Equal(t, "test1", cliRequest.Endpoint)
	assert.Equal(t, util.AnonymousString, ctx.DebugRequest.Endpoint)
	ctx.Options[config.EndpointWithCli].IsEncrypt = false
	ctx.Options[config.EndpointWithCli].Value = "test2"
	buildEndpoint(ctx, cliRequest)
	assert.Equal(t, "test2", cliRequest.Endpoint)
	assert.Equal(t, "test2", ctx.DebugRequest.Endpoint)
}

func TestBuildCookieParams(t *testing.T) {
	cookies := meta.UserParams{"test": &meta.UserParamValue{Value: "testValue", HasParsed: true}}
	request, err := http.NewRequest(util.GetMethod, "", bytes.NewBuffer([]byte(util.NullString)))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	buildCookieParams(cookies, request)
	assert.Contains(t, request.Header.Get("Cookie"), "testValue")
}

func TestBuildRequestBody_jsonInput(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{Region: "cn-north-7"})
	ctx.Command.Definition = &meta.ApiDefinition{Request: meta.CLIRequest{
		Scheme: model.TagHttps, Host: "xxx.xxxxx.com", XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8"}}
	ctx.Command.JsonInputInfo = &model.JsonInputInfo{Key: config.JsonInput, Value: "xxx", Content: &model.JsonInputMap{
		Body: map[string]interface{}{"test1": "test", "test2": []interface{}{[]string{"Aa", "cc"}, []string{"ff", "kk"}}}}}
	cliRequest := model.GetCliRequestFromCtx(ctx)
	err := buildRequestBody(ctx, &cliRequest)
	assert.Nil(t, err)
	assert.Equal(t, "{\"test1\":\"test\",\"test2\":[[\"Aa\",\"cc\"],[\"ff\",\"kk\"]]}", cliRequest.Body)
}

func TestBuildFormData_jsonInput(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn}, &config.Profile{Region: "cn-north-7"})
	ctx.Command.Definition = &meta.ApiDefinition{Request: meta.CLIRequest{
		Scheme: model.TagHttps, Host: "xxx.xxxxx.com", XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8"}, Params: []meta.InnerParam{
		{ParamName: "aaa", ParamType: string(model.StringType)}}}

	ctx.Command.JsonInputInfo = &model.JsonInputInfo{Key: config.JsonInput, Value: "xxx", Content: &model.JsonInputMap{
		FormData: map[string]string{"aaa": "test1Value"}}}
	cliRequest := model.GetCliRequestFromCtx(ctx)
	err := buildFormData(ctx, &cliRequest)
	assert.Nil(t, err)
	assert.Equal(t, "test1Value", ctx.FormData["aaa"].Value)

	err = createFileForTest("testBuildFormData.txt", "testBuildFormData.txt")
	assert.Nil(t, err)
	defer util.RemovePath("testBuildFormData.txt")
	ctx.Command.Definition.Params = []meta.InnerParam{
		{ParamName: "aaa", ParamType: string(model.StringType)},
		{ParamName: "bbb", ParamType: string(model.FileParamType)}}
	ctx.Command.JsonInputInfo.Content.FormData = map[string]string{"aaa": "test1Value", "bbb": "testBuildFormData.txt"}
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
