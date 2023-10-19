// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package system

import (
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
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
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NO_PUBLISHED_TEMPLATE_TIPS)))
	response["response_body"] = map[string]interface{}{"HCloud CLI": []interface{}{}}
	_, err = parseTemplateListBody(response)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NO_PUBLISHED_TEMPLATE_TIPS)))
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

func TestParseSamples(t *testing.T) {
	templateId := "testTemplateId"
	_, err := parseSamples([]interface{}{}, templateId)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_NO_PUBLISHED_TEMPLATE_TIPS)))

	samples := []interface{}{"test"}
	_, err = parseSamples(samples, templateId)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR)))

	samples[0] = map[string]interface{}{
		"id": templateId,
	}
	_, err = parseSamples(samples, templateId)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_TEMPLATE_NOT_EXIST_ERROR)))

	samples[0] = map[string]interface{}{
		"codesamples_id": "notExistSampleId",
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
			"codesamples_title": "templateTitle1",
		},
		map[string]interface{}{
			"codesamples_id":    "templateId2",
			"codesamples_title": "templateTitle2",
		},
	}
	result, err := parseSamples(samples, templateId)
	assert.Nil(t, err)
	assert.Equal(t, "templateTitle1", result)
}

func TestTemplateList(t *testing.T) {
	testParams := common.InputParams{config.OutputRows: &common.InputParam{Value: "templates", HasParsed: true},
		util.OutputNumWithCli: &common.InputParam{Value: util.FalseStr, HasParsed: true},
		util.Query:            &common.InputParam{Value: "templates[].id", HasParsed: true}}
	err := templateList(testParams)
	assert.Nil(t, err)
	delete(testParams, util.Query)
	err = templateList(testParams)
	assert.Nil(t, err)
	tempCodelabsListUrl := codelabsListCodeSamples
	codelabsListCodeSamples = "test"
	err = templateList(testParams)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_TEMPLATE_LIST_ERROR,
		`Get "test": unsupported protocol scheme ""`)))
	codelabsListCodeSamples = tempCodelabsListUrl
}

func TestTemplateDownload(t *testing.T) {
	testParams := common.InputParams{}
	err := templateDownload(testParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.TemplateId)))
	testParams[config.TemplateId] = &common.InputParam{Value: "test", HasParsed: true}
	err = templateDownload(testParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_TEMPLATE_NOT_EXIST_ERROR)))
	tempCodelabsListUrl := codelabsListCodeSamples
	codelabsListCodeSamples = "test"
	err = templateDownload(testParams)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_TEMPLATE_LIST_ERROR,
		`Get "test": unsupported protocol scheme ""`)))
	codelabsListCodeSamples = tempCodelabsListUrl
}

func TestGetTemplatePath(t *testing.T) {
	paramMap := common.InputParams{}
	dirPath, err := getTemplatePath(paramMap)
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, dirPath)

	currentPath, err := os.Getwd()
	assert.Nil(t, err)
	if err != nil {
		return
	}

	tempPath := filepath.Join(currentPath, "/>")
	paramMap[config.DownloadPath] = &common.InputParam{Value: tempPath, IsCustom: false, HasParsed: true}
	dirPath, err = getTemplatePath(paramMap)
	if util.IsWindows() {
		assert.NotNil(t, err)
		if err != nil {
			assert.Contains(t, err.Error(), util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, util.NullString))
		}
	} else {
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Equal(t, tempPath, dirPath)
		util.RemovePath(tempPath)
	}
	tempPath = filepath.Join(currentPath, "abc", "template.zip")
	paramMap[config.DownloadPath] = &common.InputParam{Value: tempPath, HasParsed: true}
	dirPath, err = getTemplatePath(paramMap)
	assert.Nil(t, err)
	assert.Equal(t, "template.zip", filepath.Base(dirPath))
	util.RemovePath(filepath.Join(currentPath, "abc"))
}

func TestGetTemplateName(t *testing.T) {
	_, err := getTemplateName("test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_TEMPLATE_NOT_EXIST_ERROR)))
	tempCodelabsListUrl := codelabsListCodeSamples
	codelabsListCodeSamples = "test"
	_, err = getTemplateName("test")
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_TEMPLATE_LIST_ERROR,
		`Get "test": unsupported protocol scheme ""`)))
	codelabsListCodeSamples = tempCodelabsListUrl
}

func prepareContextTest(profile *config.Profile) (*model.Context, error) {
	conf := &config.Conf{}
	conf.CreateConfiguration()
	if conf.GetErr != nil {
		return nil, conf.GetErr
	}
	conf.Configuration.Language = util.LangCn
	conf.Configuration.Offline = util.FalseStr
	return model.NewMiddleContext(conf, profile), nil
}

func TestDoTemplate(t *testing.T) {
	context, err := prepareContextTest(&config.Profile{AuthMode: common.AkSk, AccessKeyId: "testAK", SecretAccessKey: "testSK", Region: "cn-north-7"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	context.Write = os.Stdout
	context.Command = nil
	DoTemplate(context)
	context.Command = model.NewMiddleCommand(&config.Conf{}, nil)
	context.Command.Conf.GetErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	util.Station = "intl"
	DoTemplate(context)
	util.Station = "cn"
	context.Command.Service = model.TemplateOperate
	context.Command.Operation = config.ListOperation
	context.Command.SetHelp(true)
	DoTemplate(context)
	context.Command.SetHelp(false)
	context.InputParams[config.ReadTimeoutWithCli] = &common.InputParam{Value: "xx", HasParsed: true}
	DoTemplate(context)
	context.InputParams["aa"] = &common.InputParam{Value: "xx", HasParsed: true}
	DoTemplate(context)
	delete(context.InputParams, "aa")
	delete(context.InputParams, config.ReadTimeoutWithCli)
	DoTemplate(context)
}

func TestAssembleTemplateAttribute(t *testing.T) {
	templates := []interface{}{"test"}
	_, err := assembleTemplateAttribute(templates)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR)))

	templates = []interface{}{map[string]interface{}{
		"id": "TemplateUrl",
	}}
	_, err = assembleTemplateAttribute(templates)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR)))

	templates = []interface{}{map[string]interface{}{
		"codesamples_id": "testTemplateId",
	}}
	_, err = assembleTemplateAttribute(templates)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR)))

	templates = []interface{}{
		map[string]interface{}{
			"codesamples_id":          "testTemplateId",
			"codesamples_title":       "测试template",
			"codesamples_description": "testDescription",
		},
	}
	res, err := assembleTemplateAttribute(templates)
	assert.Nil(t, err)
	expect := `{
	"count": 1,
	"templates": [
		{
			"description": "testDescription",
			"detail_url": "testTemplateId",
			"id": "testTemplateId",
			"title": "测试template"
		}
	]
}`
	assert.Equal(t, expect, res)
}

func TestGetTemplateZipFromRemote(t *testing.T) {
	err := getTemplateZipFromRemote("test", "test")
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR,
		`Get "/v1/templates/test/zip/download": unsupported protocol scheme ""`)))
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

func TestCheckInputPath(t *testing.T) {
	currentPath, err := os.Getwd()
	assert.Nil(t, err)
	if err != nil {
		return
	}

	tempPath := filepath.Join(currentPath, "r/>")
	path, err := checkInputPath(tempPath)
	if util.IsWindows() {
		assert.NotNil(t, err)
		if err != nil {
			assert.Contains(t, err.Error(), "The filename, directory name, or volume label syntax is incorrect.")
		}
		assert.Equal(t, util.NullString, path)
	} else {
		assert.Nil(t, err)
		if err != nil {
			return
		}
		assert.Equal(t, tempPath, path)
		util.RemovePath(tempPath)
	}

	tempPath = filepath.Join(currentPath, "template-abc.zip")
	path, err = checkInputPath(tempPath)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, tempPath, path)
	util.RemovePath(tempPath)

	zipFile, err := os.OpenFile(tempPath, os.O_RDWR|os.O_CREATE|os.O_TRUNC, 0600)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer func() {
		if err = zipFile.Close(); err != nil {
			return
		}
		util.RemovePath(tempPath)
	}()
	_, err = checkInputPath(tempPath)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_PATH_ERROR)))

}
