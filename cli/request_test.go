// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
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

func TestBuildRequest(t *testing.T) {
    endpoint := "www.test.com"
    path := "/hello"
    mode := meta.AkSk
    expectCliRequest := &meta.CLIRequest{
        AuthMode: meta.AkSk,
        Method:   getMethod,
        Scheme:   tagHttps,
        Host:     endpoint,
        Path:     path,
    }

    cliRequest := buildRequest(endpoint, path, mode)

    assert.Equal(t, expectCliRequest.Host, cliRequest.Host)
    assert.Equal(t, expectCliRequest.Path, cliRequest.Path)
    assert.Equal(t, expectCliRequest.AuthMode, cliRequest.AuthMode)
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

func TestBuildCookie(t *testing.T) {
    // cookie参数以jsonInput形式传入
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
    // cookie参数以普通形式传入
    if err = paramsInCookie(t); err != nil {
        return
    }
    // 不支持的参数类型
    unsupportedParamTypeInCookie(t)
}

func unsupportedParamTypeInCookie(t *testing.T) {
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

func paramsInCookie(t *testing.T) error {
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
    if err != nil {
        return err
    }
    assert.Len(t, cliRequest.Cookie, 2)
    assert.Contains(t, cliRequest.Cookie, "--sidNumber=2222.555")
    return nil
}
