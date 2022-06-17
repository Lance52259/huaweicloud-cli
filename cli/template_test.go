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
    templateId := "12345678901234567890123456789012"
    _, err := parseSamples([]interface{}{}, templateId)
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessage(util.MSG_NO_PUBLISHED_TEMPLATE_TIP)).Error())

    samples := []interface{}{"test"}
    _, err = parseSamples(samples, templateId)
    assert.EqualError(t, err, util.OpenApiError.FormatError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR)).Error())

    samples[0] = map[string]interface{}{
        "id": templateId,
    }
    _, err = parseSamples(samples, templateId)
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessage(util.MSG_TEMPLATE_NOT_EXIST_ERROR)).Error())

    samples[0] = map[string]interface{}{
        "codesamples_id": "12345678901234567890123456789234",
    }
    _, err = parseSamples(samples, templateId)
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessage(util.MSG_TEMPLATE_NOT_EXIST_ERROR)).Error())

    samples[0] = map[string]interface{}{
        "codesamples_id": templateId,
    }
    _, err = parseSamples(samples, templateId)
    assert.EqualError(t, err, util.OpenApiError.FormatError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR)).Error())

    samples[0] = map[string]interface{}{
        "codesamples_id":    templateId,
        "codesamples_title": 123,
    }
    _, err = parseSamples(samples, templateId)
    assert.EqualError(t, err, util.OpenApiError.FormatError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR)).Error())

    samples = []interface{}{
        map[string]interface{}{
            "codesamples_id":    templateId,
            "codesamples_title": "template1",
        },
        map[string]interface{}{
            "codesamples_id":    "12345678901234567890123456781235",
            "codesamples_title": "template2",
        },
    }
    result, err := parseSamples(samples, templateId)
    assert.Nil(t, err)
    assert.Equal(t, "template1", result)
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

func TestAssembleTemplateAttributet(t *testing.T) {
    templates := []interface{}{"test"}
    _, err := assembleTemplateAttribute(templates)
    assert.NotNil(t, err)

    templates = []interface{}{map[string]interface{}{
        "id": "12345678901234567890123456789012",
    }}
    _, err = assembleTemplateAttribute(templates)
    assert.NotNil(t, err)

    templates = []interface{}{map[string]interface{}{
        "codesamples_id": "12345678901234567890123456789012",
    }}
    _, err = assembleTemplateAttribute(templates)
    assert.NotNil(t, err)

    templates = []interface{}{
        map[string]interface{}{
            "codesamples_id":          "12345678901234567890123456789012",
            "codesamples_title":       "使用CLI便捷管理弹性负载均衡ELB",
            "codesamples_description": "test",
        },
    }
    res, err := assembleTemplateAttribute(templates)
    assert.Nil(t, err)
    expect := `{
	"count": 1,
	"templates": [
		{
			"description": "test",
			"detail_url": "12345678901234567890123456789012",
			"id": "12345678901234567890123456789012",
			"title": "使用CLI便捷管理弹性负载均衡ELB"
		}
	]
}`
    assert.Equal(t, expect, res)
}
