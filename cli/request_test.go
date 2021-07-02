// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net/http"
    "testing"
)

var contextToTestHeaderParam = &Context{
    command: &Command{
        service:    "HWCloudCliTest",
        definition: &meta.ApiDefinition{},
    },
    jsonInput: &JsonInputMap{
        Header: map[string]interface{}{
            "csvMod":     []interface{}{111, 222},
            "tsvMod":     []interface{}{333, 444},
            "X-Language": "zh-cn",
        },
    },
    pathParams: []string{
        "--level=create",
        "--service_id=112233",
    },
    profile: &config.Profile{
        DomainId: "654321",
    },
}

func TestBuildQuery(t *testing.T) {
    ctx := &Context{
        command: &Command{
            service:    "HWCloudCliTest",
            definition: &meta.ApiDefinition{},
        },
        queryParams: []string{
            "--test1=test11",
            "--test2=test22",
            "--test3.1=aaaaa",
            "--test3.2=bbbbbb",
        },
    }
    cliRequest := &meta.CLIRequest{}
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
    },}
    err := ctx.buildQuery(cliRequest)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "?test3=aaaaa,bbbbbb&test1=test11", cliRequest.Query)

    if err := queryParamsInJsonInput(ctx, t); err != nil {
        return
    }

    ctx.queryParams = []string{}
    ctx.jsonInput = &JsonInputMap{
        Query: map[string]interface{}{
            "test1": "test",
            "test2": []interface{}{[]string{"Aa", "cc"}, []string{"ff", "kk"}},
        },
    }
    cliRequest = &meta.CLIRequest{}
    err = ctx.buildQuery(cliRequest)
    assert.NotNil(t, err)
}

func queryParamsInJsonInput(ctx *Context, t *testing.T) error {
    ctx.queryParams = []string{}
    ctx.jsonInput = &JsonInputMap{
        Query: map[string]interface{}{
            "test1": "test",
            "test2": false,
            "test3": []interface{}{1.5, 1.6},
            "test4": []interface{}{false, true},
        },
    }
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
    cliRequest := &meta.CLIRequest{}
    err := ctx.buildQuery(cliRequest)
    assert.Nil(t, err)
    if err != nil {
        return err
    }
    assert.Equal(t, "?test3=1.5,1.6&test2=false&test4=false&test4=true", cliRequest.Query)
    return nil
}

func TestBuildHost(t *testing.T) {
    ctx := &Context{
        headerParams: []string{
            "--test1=test11",
            "--test2=test22",
            "--Host=test22.huawei.com",
        },
        command: &Command{
            service: "HWCloudCliTest",
        },
    }

    cliRequest := &meta.CLIRequest{
        Host: "query",
    }
    ctx.buildHost(cliRequest)
    assert.Equal(t, "query", cliRequest.Host)

    ctx.command.service = obsServer
    ctx.buildHost(cliRequest)
    assert.Equal(t, "test22.query", cliRequest.Host)

    ctx.headerParams = []string{
        "--Host=test22.myself.com",
    }
    ctx.buildHost(cliRequest)
    assert.Equal(t, "test22", cliRequest.Host)
}

func TestBuildPath(t *testing.T) {
    ctx := &Context{
        command: &Command{
            service:    "HWCloudCliTest",
            definition: &meta.ApiDefinition{},
        },
    }
    // 无路径参数
    cliRequest := &meta.CLIRequest{
        Path: "v1/path/",
    }
    err := ctx.buildPath(cliRequest)
    assert.Nil(t, err)

    ctx.jsonInput = &JsonInputMap{
        Path: map[string]interface{}{
            "project_id": "123xx456",
            "csvMod":     []interface{}{"black", "brown"},
            "tsvMod":     []interface{}{"blue", "red"},
        },
    }
    // 路径参数以jsonInput形式输入
    if err = pathParamsInJsonInput(cliRequest, ctx, t); err != nil {
        return
    }

    ctx.jsonInput.Path = nil
    ctx.pathParams = []string{
        "--level=create",
        "--service_id=112233",
    }
    // 路径参数以普通形式输入
    if err = pathParamsNoInJsonInput(cliRequest, ctx, t); err != nil {
        return
    }
    // 缺少路径参数
    cliRequest.Path = "v1/path/{{level}}/{{service_id}}/{{is_multi}}"
    ctx.command.definition.Params = append(ctx.command.definition.Params, meta.InnerParam{
        ParamName:        "is_multi",
        Required:         true,
        Position:         "path",
        ParamType:        "string",
        CollectionFormat: "csv",
        Style:            "simple",
        Explode:          false,
    })
    err = ctx.buildPath(cliRequest)
    assert.NotNil(t, err)
}

func pathParamsNoInJsonInput(cliRequest *meta.CLIRequest, ctx *Context, t *testing.T) error {
    cliRequest.Path = "v1/path/{{level}}/{{service_id}}"
    ctx.command.definition.Params = []meta.InnerParam{{
        ParamName:        "level",
        Required:         true,
        Position:         "path",
        ParamType:        "string",
        CollectionFormat: "csv",
        Style:            "simple",
        Explode:          false,
    }}
    ctx.command.definition.Params = append(ctx.command.definition.Params, meta.InnerParam{
        ParamName:        "service_id",
        Required:         true,
        Position:         "path",
        ParamType:        "string",
        CollectionFormat: "csv",
        Style:            "simple",
        Explode:          false,
    })
    err := ctx.buildPath(cliRequest)
    assert.Nil(t, err)
    if err != nil {
        return err
    }
    assert.Equal(t, "v1/path/create/112233", cliRequest.Path)
    ctx.pathParams = append(ctx.pathParams, "--domain_id=654321")
    cliRequest.Path = "v1/path/{{level}}/{{service_id}}/{{domain_id}}"
    ctx.command.definition.Params = append(ctx.command.definition.Params, meta.InnerParam{
        ParamName:        "domain_id",
        Required:         true,
        Position:         "path",
        ParamType:        "string",
        CollectionFormat: "csv",
        Style:            "simple",
        Explode:          false,
    })
    err = ctx.buildPath(cliRequest)
    assert.Nil(t, err)
    if err != nil {
        return err
    }
    assert.Equal(t, "v1/path/create/112233/654321", cliRequest.Path)
    return nil
}

func pathParamsInJsonInput(cliRequest *meta.CLIRequest, ctx *Context, t *testing.T) error {
    cliRequest.Path = "v1/path/{{project_id}}"
    ctx.command.definition.Params = append(ctx.command.definition.Params, meta.InnerParam{
        ParamName:        "project_id",
        Required:         true,
        Position:         "path",
        ParamType:        "string",
        CollectionFormat: "csv",
        Style:            "simple",
        Explode:          false,
    })
    err := ctx.buildPath(cliRequest)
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
    err = ctx.buildPath(cliRequest)
    assert.Nil(t, err)
    if err != nil {
        return err
    }
    assert.Equal(t, "v1/path/blue.red", cliRequest.Path)
    cliRequest.Path = "v1/path/{{project_id}}/{{csvMod}}"
    ctx.command.definition.Params = append(ctx.command.definition.Params, meta.InnerParam{
        ParamName:        "csvMod.[N]",
        Required:         true,
        Position:         "path",
        ParamType:        "array",
        CollectionFormat: "pipes",
    })
    err = ctx.buildPath(cliRequest)
    assert.Nil(t, err)
    if err != nil {
        return err
    }
    assert.Equal(t, "v1/path/123xx456/black|brown", cliRequest.Path)
    return nil
}

func TestBuildRequestWhenDryRun(t *testing.T) {
    headerMap := map[string][]string{
        "key1":            {"value1a", "value1b"},
        "key2":            {"value2"},
        config.XAuthToken: {"value3"},
    }
    request := &http.Request{Header: headerMap, Method: postMethod}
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

    assert.Contains(t, write.String(), "POST https://apiexplorer.cn-north-7.myhuaweicloud.com")
    assert.Contains(t, write.String(), "key1: value1a;value1b")
    assert.Contains(t, write.String(), "X-Auth-Token: ****")
    assert.Contains(t, write.String(), "\"security_group_id\": \"security_group_id\"")
}

func TestBuildHeader(t *testing.T) {
    cliRequest := &meta.CLIRequest{}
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
    assert.Equal(t, []string{"--csvMod=111,222"}, cliRequest.Headers)

    contextToTestHeaderParam.command.definition = &meta.ApiDefinition{}
    cliRequest = &meta.CLIRequest{}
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
    assert.Equal(t, []string{"--tsvMod=333|444", "--X-Language=zh-cn"}, cliRequest.Headers)
}

func TestBuildCookieJsonInput(t *testing.T) {
    ctx := &Context{
        jsonInput: &JsonInputMap{
            Cookie: map[string]interface{}{
                "sidString":  "blue",
                "sidBoolean": false,
                "sidInt":     111111,
                "sidNumber":  2222.555,
            },
        },
    }
    cliRequest := &meta.CLIRequest{}
    err := ctx.buildCookie(cliRequest)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, cliRequest.Cookie, 4)
    assert.Contains(t, cliRequest.Cookie, "--sidString=blue")
}

func TestBuildCookieNoSupport(t *testing.T) {
    ctx := &Context{
        jsonInput: &JsonInputMap{
            Cookie: map[string]interface{}{
                "sidString": []string{"blue", "black"},
            },
        },
    }
    cliRequest := &meta.CLIRequest{}
    err := ctx.buildCookie(cliRequest)
    assert.NotNil(t, err)
    ctx = &Context{
        command: &Command{
            service:    "HWCloudCliTestTriple",
            definition: &meta.ApiDefinition{},
        },
        cookieParams: []string{"--sidString=blue", "--sidBoolean=false", "--sidInt=111111", "--sidNumber=2222.555"},
    }
    ctx.command.definition.Params = append(ctx.command.definition.Params, meta.InnerParam{
        ParamName: "sidInt",
        Required:  true,
        Position:  "cookie",
        ParamType: "array",
    })
    cliRequest = &meta.CLIRequest{}
    err = ctx.buildCookie(cliRequest)
    assert.NotNil(t, err)
}

func TestBuildCookieOrdinary(t *testing.T) {
    ctx := &Context{
        command: &Command{
            service: "HWCloudCliTestTriple",
            definition: &meta.ApiDefinition{

            },
        },
        cookieParams: []string{"--sidString=blue", "--sidBoolean=false", "--sidInt=111111", "--sidNumber=2222.555"},
    }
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
    cliRequest := &meta.CLIRequest{}
    err := ctx.buildCookie(cliRequest)
    assert.Nil(t, err)
    if err == nil {
        assert.Len(t, cliRequest.Cookie, 2)
        assert.Contains(t, cliRequest.Cookie, "--sidNumber=2222.555")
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
