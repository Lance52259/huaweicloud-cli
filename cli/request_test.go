// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "mime/multipart"
    "net/http"
    "testing"
)

var contextToTestHeaderParam = &Context{
    command: &Command{
        service:    "HWCloudCliTest",
        definition: &meta.ApiDefinition{},
        jsonInputInfo: &jsonInputInfo{key: config.JsonInput, value: "xxx", content: &JsonInputMap{
            Header: map[string]interface{}{
                "csvMod":     []interface{}{111, 222},
                "tsvMod":     []interface{}{333, 444},
                "X-Language": "zh-cn",
            },
        }},
    },
    pathParams: meta.UserParams{
        "level":      &meta.UserParamValue{Value: "create", HasParsed: true},
        "service_id": &meta.UserParamValue{Value: "112233", HasParsed: true},
    },
    profile: &config.Profile{
        DomainId: "654321",
    },
    inputParams:    make(meta.UserParams),
    options:        make(meta.UserParams),
    queryParams:    make(meta.UserParams),
    headerParams:   make(meta.UserParams),
    formData:       make(meta.UserParams),
    cookieParams:   make(meta.UserParams),
    authParams:     make(meta.UserParams),
    bodyParams:     make(meta.UserParams),
    debugRequest:   meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}},
    projectIdParam: &meta.UserParamValue{},
    domainIdParam:  &meta.UserParamValue{},
}

func TestBuildQuery(t *testing.T) {
    ctx := initializeNewCLIContext()
    ctx.command = &Command{service: "HWCloudCliTest", definition: &meta.ApiDefinition{}}
    ctx.queryParams = meta.UserParams{
        "test1":   &meta.UserParamValue{Value: "test11", HasParsed: true},
        "test2":   &meta.UserParamValue{Value: "test22", HasParsed: true},
        "test3.1": &meta.UserParamValue{Value: "aaaaa", HasParsed: true},
        "test3.2": &meta.UserParamValue{Value: "bbbbbb", HasParsed: true},
    }
    cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
    ctx.command.definition.Params = []meta.InnerParam{{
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
    err := ctx.buildQuery(cliRequest)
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

    if err := queryParamsInJsonInput(ctx, t); err != nil {
        return
    }

    ctx.queryParams = meta.UserParams{}
    ctx.command.jsonInputInfo = &jsonInputInfo{key: config.JsonInput, value: "xxx", content: &JsonInputMap{
        Query: map[string]interface{}{
            "test1": "test",
            "test2": []interface{}{[]string{"Aa", "cc"}, []string{"ff", "kk"}},
        }}}
    cliRequest = &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
    err = ctx.buildQuery(cliRequest)
    assert.NotNil(t, err)
}

func queryParamsInJsonInput(ctx *Context, t *testing.T) error {
    ctx.queryParams = meta.UserParams{}
    ctx.command.jsonInputInfo = &jsonInputInfo{key: config.JsonInput, value: "xxx", content: &JsonInputMap{
        Query: map[string]interface{}{
            "test1": "test",
            "test2": false,
            "test3": []interface{}{1.5, 1.6},
            "test4": []interface{}{false, true},
        }}}
    ctx.command.definition.Params = []meta.InnerParam{{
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
    },}
    cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
    err := ctx.buildQuery(cliRequest)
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

func TestBuildEndpoint(t *testing.T) {
    ctx := &Context{command: &Command{service: "HWCloudCliTest"}, debugRequest: meta.CLIRequest{}}
    ctx.options = meta.UserParams{
        config.EndpointWithCli: &meta.UserParamValue{Value: "test1", HasParsed: true, IsEncrypt: true},
    }
    cliRequest := &meta.CLIRequest{Endpoint: "test"}
    ctx.buildEndpoint(cliRequest)
    assert.Equal(t, "test1", cliRequest.Endpoint)
    assert.Equal(t, util.AnonymousString, ctx.debugRequest.Endpoint)
    ctx.options[config.EndpointWithCli].IsEncrypt = false
    ctx.options[config.EndpointWithCli].Value = "test2"
    ctx.buildEndpoint(cliRequest)
    assert.Equal(t, "test2", cliRequest.Endpoint)
    assert.Equal(t, "test2", ctx.debugRequest.Endpoint)
}

func TestBuildHost(t *testing.T) {
    ctx := &Context{command: &Command{service: "HWCloudCliTest"}, debugRequest: meta.CLIRequest{Host: "cloud"}}
    ctx.headerParams = meta.UserParams{
        "test1": &meta.UserParamValue{Value: "test11", HasParsed: true},
        "test2": &meta.UserParamValue{Value: "test22", HasParsed: true},
        "Host":  &meta.UserParamValue{Value: "test22.huawei.com", HasParsed: true},
    }
    cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}, Host: "query"}
    ctx.buildHost(cliRequest)
    assert.Equal(t, "query", cliRequest.Host)
    assert.Equal(t, "cloud", ctx.debugRequest.Host)

    ctx.command.service = obsServer
    ctx.buildHost(cliRequest)
    assert.Equal(t, "test22.query", cliRequest.Host)
    assert.Equal(t, "test22.cloud", ctx.debugRequest.Host)

    cliRequest.Host = "query"
    ctx.debugRequest.Host = "cloud"
    ctx.headerParams[util.HeaderHost].IsEncrypt = true
    ctx.buildHost(cliRequest)
    assert.Equal(t, "test22.query", cliRequest.Host)
    assert.Equal(t, "****.cloud", ctx.debugRequest.Host)

    ctx.headerParams = meta.UserParams{"Host": &meta.UserParamValue{Value: "test22.myself.com", HasParsed: true}}
    ctx.buildHost(cliRequest)
    assert.Equal(t, "test22", cliRequest.Host)
    assert.Equal(t, "test22", ctx.debugRequest.Host)

    ctx.headerParams[util.HeaderHost].IsEncrypt = true
    ctx.buildHost(cliRequest)
    assert.Equal(t, "test22", cliRequest.Host)
    assert.Equal(t, util.AnonymousString, ctx.debugRequest.Host)
}

func TestBuildPath(t *testing.T) {
    ctx := initializeNewCLIContext()
    ctx.command = &Command{service: "HWCloudCliTest", definition: &meta.ApiDefinition{}}
    // 无路径参数
    cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}, Path: "v1/path/"}
    regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
    err := ctx.buildPath(cliRequest, regionValue)
    assert.Nil(t, err)

    ctx.command.jsonInputInfo = &jsonInputInfo{key: config.JsonInput, value: "xxx", content: &JsonInputMap{
        Path: map[string]interface{}{
            "project_id": "123xx456",
            "csvMod":     []interface{}{"black", "brown"},
            "tsvMod":     []interface{}{"blue", "red"},
        }}}
    // 路径参数以jsonInput形式输入
    if err = pathParamsInJsonInput(cliRequest, ctx, regionValue, t); err != nil {
        return
    }

    ctx.command.jsonInputInfo.content.Path = nil
    ctx.pathParams = meta.UserParams{
        config.Level: &meta.UserParamValue{Value: "create", HasParsed: true},
        "service_id": &meta.UserParamValue{Value: "112233", HasParsed: true},
    }
    // 路径参数以普通形式输入
    if err = pathParamsNoInJsonInput(cliRequest, ctx, regionValue, t); err != nil {
        return
    }
    // 缺少路径参数
    cliRequest.Path = "v1/path/{{level}}/{{service_id}}/{{is_multi}}"
    ctx.command.definition.Params = append(ctx.command.definition.Params, buildNewParamForTest("is_multi"))
    err = ctx.buildPath(cliRequest, regionValue)
    assert.NotNil(t, err)
}

func pathParamsNoInJsonInput(cliRequest *meta.CLIRequest, ctx *Context, regionValue *meta.UserParamValue, t *testing.T) error {
    cliRequest.Path = "v1/path/{{level}}/{{service_id}}"
    ctx.command.definition.Params = []meta.InnerParam{buildNewParamForTest(config.Level)}
    ctx.command.definition.Params = append(ctx.command.definition.Params, buildNewParamForTest("service_id"))
    err := ctx.buildPath(cliRequest, regionValue)
    assert.Nil(t, err)
    if err != nil {
        return err
    }
    assert.Equal(t, "v1/path/create/112233", cliRequest.Path)
    ctx.pathParams["domain_id"] = &meta.UserParamValue{Value: "654321", HasParsed: true}

    cliRequest.Path = "v1/path/{{level}}/{{service_id}}/{{domain_id}}"
    ctx.command.definition.Params = append(ctx.command.definition.Params, buildNewParamForTest("domain_id"))
    err = ctx.buildPath(cliRequest, regionValue)
    assert.Nil(t, err)
    if err != nil {
        return err
    }
    assert.Equal(t, "v1/path/create/112233/654321", cliRequest.Path)
    return nil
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

func pathParamsInJsonInput(cliRequest *meta.CLIRequest, ctx *Context, regionValue *meta.UserParamValue, t *testing.T) error {
    cliRequest.Path = "v1/path/{{project_id}}"
    ctx.command.definition.Params = append(ctx.command.definition.Params, buildNewParamForTest(userProjectId))
    err := ctx.buildPath(cliRequest, regionValue)
    assert.Nil(t, err)
    if err != nil {
        return err
    }
    assert.Equal(t, "v1/path/123xx456", cliRequest.Path)
    cliRequest.Path = "v1/path/{{tsvMod}}"
    ctx.command.definition.Params = append(ctx.command.definition.Params, meta.InnerParam{
        ParamName: "tsvMod.[N]",
        Required:  true,
        Position:  "path",
        ParamType: "array",
        Style:     "label",
    })
    err = ctx.buildPath(cliRequest, regionValue)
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
    ctx.command.definition.Params = append(ctx.command.definition.Params, meta.InnerParam{
        ParamName:        "csvMod.[N]",
        Required:         true,
        Position:         "path",
        ParamType:        "array",
        CollectionFormat: "pipes",
    })
    err = ctx.buildPath(cliRequest, regionValue)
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
    assert.Contains(t, write.String(), "apiexplorer."+"cn-north-7"+".myhuaweicloud")
    assert.Contains(t, write.String(), "key1: value1a;value1b")
    assert.Contains(t, write.String(), "X-Auth-Token: ****")
    assert.Contains(t, write.String(), "\"security_group_id\": \"security_group_id\"")
}

func TestBuildHeader(t *testing.T) {
    cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
    contextToTestHeaderParam.command.definition.Params = append(contextToTestHeaderParam.command.definition.Params, meta.InnerParam{
        ParamName: "csvMod.[N]",
        Required:  true,
        Position:  "header",
        ParamType: "array",
        Style:     "simple",
        Explode:   false,
    })
    err := contextToTestHeaderParam.buildHeader(cliRequest)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Contains(t, cliRequest.Headers["csvMod"].Value, "222")
    assert.Contains(t, cliRequest.Headers["csvMod"].Value, ",")
    assert.Contains(t, cliRequest.Headers["csvMod"].Value, "111")

    contextToTestHeaderParam.command.definition = &meta.ApiDefinition{}
    cliRequest = &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
    contextToTestHeaderParam.headerParams = nil
    contextToTestHeaderParam.command.definition.Params = append(contextToTestHeaderParam.command.definition.Params, meta.InnerParam{
        ParamName:        "tsvMod.[N]",
        Required:         true,
        Position:         "header",
        ParamType:        "array",
        CollectionFormat: "pipes",
    })
    contextToTestHeaderParam.command.definition.Params = append(contextToTestHeaderParam.command.definition.Params, meta.InnerParam{
        ParamName: "X-Language",
        Required:  true,
        Position:  "header",
        ParamType: "string",
    })
    err = contextToTestHeaderParam.buildHeader(cliRequest)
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
    ctx := initializeNewCLIContext()
    ctx.command.jsonInputInfo = &jsonInputInfo{key: config.JsonInput, value: "xxx", content: &JsonInputMap{
        Cookie: map[string]interface{}{
            "sidString":  "blue",
            "sidBoolean": false,
            "sidInt":     111111,
            "sidNumber":  2222.555,
        },
    }}
    cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
    err := ctx.buildCookie(cliRequest)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, cliRequest.Cookie, 4)
    assert.Equal(t, "blue", cliRequest.Cookie["sidString"].Value)
}

func TestBuildCookieNoSupport(t *testing.T) {
    ctx := initializeNewCLIContext()
    ctx.command.jsonInputInfo = &jsonInputInfo{key: config.JsonInput, value: "xxx", content: &JsonInputMap{
        Cookie: map[string]interface{}{
            "sidString": []string{"blue", "black"},
        },
    }}
    cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
    err := ctx.buildCookie(cliRequest)
    assert.NotNil(t, err)

    ctx = initializeNewCLIContext()
    ctx.command = &Command{service: "HWCloudCliTestTriple", definition: &meta.ApiDefinition{}}
    cookieParams := []string{"--sidString=blue", "--sidBoolean=false", "--sidInt=111111", "--sidNumber=2222.555"}
    ctx.cookieParams = parseInputUserParamToMap(cookieParams)

    ctx.command.definition.Params = append(ctx.command.definition.Params, meta.InnerParam{
        ParamName: "sidInt",
        Required:  true,
        Position:  "cookie",
        ParamType: "array",
    })
    cliRequest = &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
    err = ctx.buildCookie(cliRequest)
    assert.NotNil(t, err)
}

func TestBuildCookieOrdinary(t *testing.T) {
    ctx := initializeNewCLIContext()
    ctx.command = &Command{service: "HWCloudCliTestTriple", definition: &meta.ApiDefinition{}}
    cookieParams := []string{"--sidString=blue", "--sidBoolean=false", "--sidInt=111111", "--sidNumber=2222.555"}
    ctx.cookieParams = parseInputUserParamToMap(cookieParams)
    ctx.command.definition.Params = append(ctx.command.definition.Params, meta.InnerParam{
        ParamName: "sidInt",
        Required:  true,
        Position:  "cookie",
        ParamType: "integer",
    })
    ctx.command.definition.Params = append(ctx.command.definition.Params, meta.InnerParam{
        ParamName: "sidNumber",
        Required:  true,
        Position:  "cookie",
        ParamType: "number",
    })
    cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
    err := ctx.buildCookie(cliRequest)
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

func TestGetProjectIdFromCtx(t *testing.T) {
    context := initializeNewCLIContext()
    context.projectIdParam = &meta.UserParamValue{Value: "xx", HasParsed: true}
    context.profile = &config.Profile{}
    templateCtx := map[string]string{}
    debugTemplateCtx := map[string]string{}
    regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
    err := getProjectIdFromCtx(context, templateCtx, debugTemplateCtx, regionValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "xx", templateCtx[userProjectId])

    context.command.customProfile = &config.Profile{ProjectId: "projectIdxxxxxxxxxxxxxxxxxxxx001"}
    context.profile.ProjectId = "ww"
    context.projectIdParam.Value = util.NullString
    err = getProjectIdFromCtx(context, templateCtx, debugTemplateCtx, regionValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "ww", templateCtx[userProjectId])

    context.profile.ProjectId = util.NullString
    context.profile.AuthMode = meta.XAuthToken
    context.projectIdParam.Value = util.NullString
    err = getProjectIdFromCtx(context, templateCtx, debugTemplateCtx, regionValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "projectIdxxxxxxxxxxxxxxxxxxxx001", templateCtx[userProjectId])

    context.command.customProfile.ProjectId = util.NullString
    context.profile.ProjectId = util.NullString
    err = getProjectIdFromCtx(context, templateCtx, debugTemplateCtx, regionValue)
    assert.NotNil(t, err)
}

func TestGetDomainIdFromCtx(t *testing.T) {
    context := initializeNewCLIContext()
    context.domainIdParam = &meta.UserParamValue{Value: "xx", HasParsed: true}
    context.profile = &config.Profile{}
    templateCtx := map[string]string{}
    debugTemplateCtx := map[string]string{}
    regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
    err := getDomainIdFromCtx(context, templateCtx, debugTemplateCtx, regionValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "xx", templateCtx[userDomainId])

    context.command.customProfile = &config.Profile{DomainId: "domainIdxxxxxxxxxxxxxxxxxxxxx001"}
    context.profile.DomainId = "ww"
    context.domainIdParam.Value = util.NullString
    err = getDomainIdFromCtx(context, templateCtx, debugTemplateCtx, regionValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "ww", templateCtx[userDomainId])

    context.profile.DomainId = util.NullString
    context.domainIdParam.Value = util.NullString
    itemGlobal := config.IsGlobalService
    config.IsGlobalService = true
    err = getDomainIdFromCtx(context, templateCtx, debugTemplateCtx, regionValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    config.IsGlobalService = itemGlobal
    assert.Equal(t, "domainIdxxxxxxxxxxxxxxxxxxxxx001", templateCtx[userDomainId])

    context.command.customProfile.DomainId = util.NullString
    context.profile.DomainId = util.NullString
    err = getDomainIdFromCtx(context, templateCtx, debugTemplateCtx, regionValue)
    assert.NotNil(t, err)
}

func TestBuildFormDataParams(t *testing.T) {
    context := initializeNewCLIContext()
    context.command.definition = &meta.ApiDefinition{Params: []meta.InnerParam{
        {ParamName: "aaa", ParamType: string(stringType)},
        {ParamName: "bbb", ParamType: string(fileParamType)},
    }}
    formDataBuff := &bytes.Buffer{}
    mpWriter := multipart.NewWriter(formDataBuff)
    context.formData = meta.UserParams{
        "aaa": &meta.UserParamValue{Value: "xxx", HasParsed: true},
    }
    err := context.buildFormDataParams(mpWriter)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Contains(t, formDataBuff.String(), "xxx")
    assert.Contains(t, formDataBuff.String(), "Content-Disposition: form-data; name=\"aaa\"")

    context.formData = meta.UserParams{
        "aaa": &meta.UserParamValue{Value: "xxx", HasParsed: true},
        "bbb": &meta.UserParamValue{Value: "xxx", HasParsed: true},
    }
    err = context.buildFormDataParams(mpWriter)
    assert.NotNil(t, err)

    err = mpWriter.Close()
    assert.Nil(t, err)
    if err != nil {
        return
    }
}
