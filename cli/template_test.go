// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "errors"
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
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
    defer zipFile.Close()
    err = zipFile.Chmod(0755)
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
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NO_PUBLISHED_TEMPLATE_TIP)))

    samples := []interface{}{"test"}
    _, err = parseSamples(samples, templateId)
    util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR)))

    samples[0] = map[string]interface{}{
        "id": templateId,
    }
    _, err = parseSamples(samples, templateId)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_TEMPLATE_NOT_EXIST_ERROR)))

    samples[0] = map[string]interface{}{
        "codesamples_id": "12345678901234567890123456789234",
    }
    _, err = parseSamples(samples, templateId)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_TEMPLATE_NOT_EXIST_ERROR)))

    samples[0] = map[string]interface{}{
        "codesamples_id": templateId,
    }
    _, err = parseSamples(samples, templateId)
    util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR)))

    samples[0] = map[string]interface{}{
        "codesamples_id":    templateId,
        "codesamples_title": 123,
    }
    _, err = parseSamples(samples, templateId)
    util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR)))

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
    err := templateList(userParams)
    assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), "[OPENAPI_ERROR]查询模板列表失败")
}

func TestTemplateDownload(t *testing.T) {
    userParams := meta.UserParams{}
    err := templateDownload(userParams)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.TemplateId)))
    userParams[config.TemplateId] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = templateDownload(userParams)
    assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), "[OPENAPI_ERROR]查询模板列表失败")
}

func TestGetTemplateName(t *testing.T) {
    _, err := getTemplateName("test")
    assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), "[OPENAPI_ERROR]查询模板列表失败")
}

func TestParseTemplateListBody(t *testing.T) {
    response := make(map[string]interface{})
    _, err := parseTemplateListBody(response)
    util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR)))
    response["response_body"] = "test"
    _, err = parseTemplateListBody(response)
    util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR)))
    response["response_body"] = map[string]interface{}{"test": "test"}
    _, err = parseTemplateListBody(response)
    util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR)))
    response["response_body"] = map[string]interface{}{"HCloud CLI": "test"}
    _, err = parseTemplateListBody(response)
    util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR)))
    response["response_body"] = map[string]interface{}{}
    _, err = parseTemplateListBody(response)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NO_PUBLISHED_TEMPLATE_TIP)))
    response["response_body"] = map[string]interface{}{"HCloud CLI": []interface{}{}}
    _, err = parseTemplateListBody(response)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NO_PUBLISHED_TEMPLATE_TIP)))
    response["response_body"] = map[string]interface{}{"HCloud CLI": []interface{}{"HCloud CLI"}}
    result, err := parseTemplateListBody(response)
    assert.Nil(t, err)
    assert.Equal(t, []interface{}{"HCloud CLI"}, result)
    response["response_body"] = map[string]interface{}{"HCloud CLI": []interface{}{"HCloud CLI"}, "KooCLI": []interface{}{"KooCLI"}}
    result, err = parseTemplateListBody(response)
    assert.Nil(t, err)
    assert.Contains(t, result, "HCloud CLI")
    assert.Contains(t, result, "KooCLI")
}

func TestDoTemplate(t *testing.T) {
    context := initializeNewCLIContext()
    context.Write = io.Writer(os.Stdout)
    context.command = nil
    doTemplate(context)
    context.command = &Command{}
    meta.Environment = meta.InternationalEnvironment
    doTemplate(context)
    meta.Environment = meta.BetaEnvironment
    context.command.service = templateOperate
    context.command.operation = config.ListOperation
    context.command.isHelp = true
    doTemplate(context)
    context.command.isHelp = false
    context.inputParams[config.ReadTimeoutWithCli] = &meta.UserParamValue{Value: "xx", HasParsed: true}
    doTemplate(context)
    context.inputParams["aa"] = &meta.UserParamValue{Value: "xx", HasParsed: true}
    doTemplate(context)
    delete(context.inputParams, "aa")
    delete(context.inputParams, config.ReadTimeoutWithCli)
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

func TestGetTemplateZipFromRemote(t *testing.T) {
    err := getTemplateZipFromRemote("test", "test")
    assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), "[OPENAPI_ERROR]下载模板失败")
}

func TestHandleWriteTemplateFile(t *testing.T) {
    err := handleWriteTemplateFile(nil, "/test/")
    assert.Nil(t, err)
    err = handleWriteTemplateFile(os.ErrPermission, "/test/")
    if util.IsWindows() {
        util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_DOWNLOAD_TEMPLATE_PERMISSION_ERROR, "\\test")))
    } else {
        util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_DOWNLOAD_TEMPLATE_PERMISSION_ERROR, "/test")))
    }

    err = handleWriteTemplateFile(errors.New(util.NoSpaceToWritStr), "/test/")
    if util.IsWindows() {
        util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_DOWNLOAD_TEMPLATE_NO_SPACE_ERROR, "\\test")))
    } else {
        util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_DOWNLOAD_TEMPLATE_NO_SPACE_ERROR, "/test")))
    }
    err = handleWriteTemplateFile(errors.New("error"), "/test/")
    util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, "error")))
}
