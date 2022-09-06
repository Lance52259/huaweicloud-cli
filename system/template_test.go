// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package system

import (
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
	"os"
	"path/filepath"
	"testing"
)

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
	zipFile, err := os.OpenFile(tempPath, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer func() {
		if err := zipFile.Close(); err != nil {
			return
		}
		util.RemovePath(tempPath)
	}()
	paramMap[config.DownloadPath] = &meta.UserParamValue{Value: tempPath, HasParsed: true}
	_, err = checkDownloadPath(paramMap, "template")
	assert.NotNil(t, err)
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
	assert.Nil(t, err)
	tempCodelabsListUrl := codelabsListCodeSamples
	codelabsListCodeSamples = "test"
	err = templateList(userParams)
	assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), "[OPENAPI_ERROR]查询模板列表失败")
	codelabsListCodeSamples = tempCodelabsListUrl
}

func TestTemplateDownload(t *testing.T) {
	userParams := meta.UserParams{}
	err := templateDownload(userParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.TemplateId)))
	userParams[config.TemplateId] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err = templateDownload(userParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_TEMPLATE_NOT_EXIST_ERROR)))
	tempCodelabsListUrl := codelabsListCodeSamples
	codelabsListCodeSamples = "test"
	err = templateDownload(userParams)
	assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), "[OPENAPI_ERROR]查询模板列表失败")
	codelabsListCodeSamples = tempCodelabsListUrl
}

func TestGetTemplateName(t *testing.T) {
	_, err := getTemplateName("test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_TEMPLATE_NOT_EXIST_ERROR)))
	tempCodelabsListUrl := codelabsListCodeSamples
	codelabsListCodeSamples = "test"
	_, err = getTemplateName("test")
	assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), "[OPENAPI_ERROR]查询模板列表失败")
	codelabsListCodeSamples = tempCodelabsListUrl
}

func TestDoTemplate(t *testing.T) {
	context := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn, Configuration: &config.Configuration{}},
		&config.Profile{AuthMode: meta.AkSk, AccessKeyId: "x", SecretAccessKey: "xxx", Region: "cn-north-7"})
	context.Write = io.Writer(os.Stdout)
	context.Command = nil
	DoTemplate(context)
	context.Command = model.InitCommand()
	context.Command.Conf.ConfigureErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
	meta.Environment = meta.InternationalEnvironment
	DoTemplate(context)
	meta.Environment = meta.BetaEnvironment
	context.Command.Service = model.TemplateOperate
	context.Command.Operation = config.ListOperation
	context.Command.IsHelp = true
	DoTemplate(context)
	context.Command.IsHelp = false
	context.InputParams[config.ReadTimeoutWithCli] = &meta.UserParamValue{Value: "xx", HasParsed: true}
	DoTemplate(context)
	context.InputParams["aa"] = &meta.UserParamValue{Value: "xx", HasParsed: true}
	DoTemplate(context)
	delete(context.InputParams, "aa")
	delete(context.InputParams, config.ReadTimeoutWithCli)
	DoTemplate(context)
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
