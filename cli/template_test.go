// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "path/filepath"
    "testing"
)

func TestTemplateHelp(t *testing.T) {
    write.Reset()
    templateHelp(write)
    assert.Contains(t, write.String(), "模板管理,进行模板的查看和下载操作")
    assert.Contains(t, write.String(), util.CliShortName+" template <operation> --param1=value1 ...")
}

func TestTemplateOperationHelp(t *testing.T) {
    write.Reset()
    templateOperationHelp("list", write)
    assert.Contains(t, write.String(), "查询所有模板")
    assert.Contains(t, write.String(), util.CliShortName+" template list [--cli-output=table --cli-query=templates]")

    write.Reset()
    templateOperationHelp("download", write)
    assert.Contains(t, write.String(), "下载指定模板到指定目录下")
    assert.Contains(t, write.String(), util.CliShortName+" template download --template-id=templateId [--download-path=downloadPath]")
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
    paramMap[config.DownloadPath] = &meta.UserParamValue{Value: tempPath, HasParsed: true}
    path, err = checkDownloadPath(paramMap, "template")
    assert.Nil(t, err)
    assert.Regexp(t, "template-[0-9]{14}[.zip,.tar.gz]", filepath.Base(path))
    assert.Equal(t, filepath.Dir(path), tempPath)

    tempPath = filepath.Join(currentPath, "abc")
    paramMap[config.DownloadPath] = &meta.UserParamValue{Value: tempPath, HasParsed: true}
    path, err = checkDownloadPath(paramMap, "template")
    assert.Nil(t, err)
    assert.Regexp(t, "template-[0-9]{14}[.zip,.tar.gz]", filepath.Base(path))
    assert.Equal(t, filepath.Dir(path), tempPath)
    util.RemovePath(tempPath)

    tempPath = filepath.Join(currentPath, "template-20200606172233.zip")
    zipFile, err := os.Create(tempPath)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = zipFile.Close()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    paramMap[config.DownloadPath] = &meta.UserParamValue{Value: tempPath, HasParsed: true}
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

func TestDoTemplate(t *testing.T) {
    context := initializeNewCLIContext()
    context.command.service = templateOperate
    context.command.operation = config.ListOperation
    context.inputParams["aa"] = &meta.UserParamValue{Value: "xx", HasParsed: true}
    doTemplate(context)
}
