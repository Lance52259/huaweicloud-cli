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
        queryParams: []string{
            "--test1=test11",
            "--test2=test22",
        },
    }
    cliRequest := meta.CLIRequest{
        Query: "query",
    }
    err := ctx.buildQuery(&cliRequest)
    assert.Nil(t, err)
    assert.True(t, len(cliRequest.Query) > 0)
    ctx.jsonInput = &JsonInputMap{
        Query: map[string]interface{}{
            "test1": "test",
            "test2": false,
            "test3": 1.5,
            "test4": []interface{}{
                "testAA", true, 2.2,
            },
        },
    }
    err = ctx.buildQuery(&cliRequest)
    assert.Nil(t, err)
    assert.True(t, len(cliRequest.Query) > 0)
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
            service: "HWCloudCliTest",
        },
        jsonInput: &JsonInputMap{
            Path: map[string]string{
                "project_id": "123xx456",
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

    cliRequest := &meta.CLIRequest{
        Path: "v1/path/",
    }
    err := ctx.buildPath(cliRequest)
    assert.Nil(t, err)

    cliRequest.Path = "v1/path/{{project_id}}"
    err = ctx.buildPath(cliRequest)
    assert.Nil(t, err)
    assert.Equal(t, "v1/path/123xx456", cliRequest.Path)

    ctx.jsonInput.Path = nil
    cliRequest.Path = "v1/path/{{level}}/{{service_id}}"
    err = ctx.buildPath(cliRequest)
    assert.Nil(t, err)
    assert.Equal(t, "v1/path/create/112233", cliRequest.Path)

    cliRequest.Path = "v1/path/{{level}}/{{service_id}}/{{is_multi}}"
    err = ctx.buildPath(cliRequest)
    assert.NotNil(t, err)
    assert.Equal(t, "v1/path/create/112233/{{is_multi}}", cliRequest.Path)

    cliRequest.Path = "v1/path/{{level}}/{{service_id}}/{{domain_id}}"
    err = ctx.buildPath(cliRequest)
    assert.Nil(t, err)
    assert.Equal(t, "v1/path/create/112233/654321", cliRequest.Path)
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

    assert.Contains(t, write.String(), "POST https://self.wlcb1api.inhuawei.com/APIExplorerServer")
    assert.Contains(t, write.String(), "key1: value1a;value1b")
    assert.Contains(t, write.String(), "X-Auth-Token: ****")
    assert.Contains(t, write.String(), "\"security_group_id\": \"security_group_id\"")
}
