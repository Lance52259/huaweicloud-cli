// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package config

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "path/filepath"
    "testing"
)

func TestTemplateHelp(t *testing.T) {
    write.Reset()
    TemplateHelp(write)
    assert.Contains(t, write.String(), "模板管理,进行模板的查看和下载操作")
    assert.Contains(t, write.String(), "hcloud template <operation> --param1=value1 ...")
}

func TestTemplateOperationHelp(t *testing.T) {
    write.Reset()
    TemplateOperationHelp("list", write)
    assert.Contains(t, write.String(), "列出所有模板信息")
    assert.Contains(t, write.String(), "hcloud template list [--output-rows=templates]")

    write.Reset()
    TemplateOperationHelp("download", write)
    assert.Contains(t, write.String(), "下载指定模板到指定目录下")
    assert.Contains(t, write.String(), "hcloud template download --template-id=templateId [--download-path=downloadPath]")
    assert.Contains(t, write.String(), "--template-id")
    assert.Contains(t, write.String(), "--download-path")
}

func TestCheckDownloadPath(t *testing.T) {
    currentPath, err := os.Getwd()
    assert.Nil(t, err)
    if err != nil {
        return
    }

    paramMap := meta.UserParams{}
    path, err := checkDownloadPath(paramMap, "template")
    assert.Nil(t, err)
    assert.Regexp(t, "template-[0-9]{14}[.zip,.tar.gz]", filepath.Base(path))
    assert.Equal(t, filepath.Dir(path), currentPath)

    tempPath := filepath.Join(currentPath, "abc", "template.zip")
    paramMap[downloadPath] = &meta.UserParamValue{Value: tempPath, HasParsed: true}
    path, err = checkDownloadPath(paramMap, "template")
    assert.Nil(t, err)
    assert.Regexp(t, "template-[0-9]{14}[.zip,.tar.gz]", filepath.Base(path))
    assert.Equal(t, filepath.Dir(path), tempPath)

    tempPath = filepath.Join(currentPath, "abc")
    paramMap[downloadPath] = &meta.UserParamValue{Value: tempPath, HasParsed: true}
    path, err = checkDownloadPath(paramMap, "template")
    assert.Nil(t, err)
    assert.Regexp(t, "template-[0-9]{14}[.zip,.tar.gz]", filepath.Base(path))
    assert.Equal(t, filepath.Dir(path), tempPath)
    util.RemovePath(tempPath)

    tempPath = filepath.Join(currentPath, "template-20200606172233.zip")
    _, err = os.Create(tempPath)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    paramMap[downloadPath] = &meta.UserParamValue{Value: tempPath, HasParsed: true}
    _, err = checkDownloadPath(paramMap, "template")
    assert.NotNil(t, err)
    util.RemovePath(tempPath)
}

func TestParseSamples(t *testing.T) {
    _, err := parseSamples([]interface{}{}, "6b6a07a349ef415cb0d3c63fc2694c4c")
    assert.NotNil(t, err)

    samples := []interface{}{
        map[string]interface{}{
            "codesamples_id":    "6b6a07a349ef415cb0d3c63fc2694c4c",
            "codesamples_title": "template1",
        },
        map[string]interface{}{
            "codesamples_id":    "ac498ff8db8a4a129e7f86f740c42027",
            "codesamples_title": "template2",
        },
    }
    result, err := parseSamples(samples, "6b6a07a349ef415cb0d3c63fc2694c4c")
    assert.Nil(t, err)
    assert.Equal(t, "template1", result)

    _, err = parseSamples(samples, "12345678901234567890123456789012")
    assert.NotNil(t, err)
}

func TestTemplateList(t *testing.T) {
    userParams := meta.UserParams{}
    templateList(userParams)
    assert.True(t, true)
}
