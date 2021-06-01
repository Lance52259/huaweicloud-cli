// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package devstar

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    "net/http"
    "os"
    "testing"
)

func TestInitHttpClient(t *testing.T) {
    client := initHttpClient()
    assert.NotNil(t, client)
}

func TestRunJob(t *testing.T) {
    templates, _ := listTemplate("spring")
    assert.NotNil(t, templates)
    template := templates.Templates[0]
    t2, _ := detailTemplate(template.Id)
    assert.NotNil(t, t2)
    param := new(JobParam)
    // 先声明map
    properties := make(map[string]string)
    param.RepoType = 1
    param.ApplicationName = "app"
    param.TemplateId = template.Id
    param.Properties = properties
    id, _ := runJob(*param)
    assert.NotNil(t, id)
    status := getJobStatus(id)
    assert.NotNil(t, status)
    downloadApp(id)
    _ = os.Remove("app.zip")
}

func TestSetHeader(t *testing.T) {
    request, err := http.NewRequest("POST", "url", new(bytes.Buffer))
    assert.Nil(t, err)
    if err == nil {
        setHeader(request)
        assert.NotNil(t, request)
    }
}
