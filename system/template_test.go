// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package system

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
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
	response["response_body"] = map[string]interface{}{"HCloud CLI": []interface{}{"HCloud CLI"}, "huaweicloud-cli": []interface{}{"huaweicloud-cli"}}
	result, err = parseTemplateListBody(response)
	assert.Nil(t, err)
	assert.Contains(t, result, "HCloud CLI")
	assert.Contains(t, result, "huaweicloud-cli")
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
	if os.Getenv("codelabsDomain") == "" {
		t.Skip("skip: requires codelabsDomain env (codelabs service)")
	}
	testParams := common.InputParams{config.OutputRowsOldParam: &common.InputParam{Value: "templates", HasParsed: true},
		util.OutputNumParam: &common.InputParam{Value: util.FalseStr, HasParsed: true},
		util.QueryParam:     &common.InputParam{Value: "templates[].id", HasParsed: true}}
	err := templateList(testParams)
	assert.Nil(t, err)
	delete(testParams, util.QueryParam)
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
	if os.Getenv("codelabsDomain") == "" {
		t.Skip("skip: requires codelabsDomain env (codelabs service)")
	}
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
	if os.Getenv("codelabsDomain") == "" {
		t.Skip("skip: requires codelabsDomain env (codelabs service)")
	}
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
	return model.NewMiddleContext(conf, profile), nil
}

func TestDoTemplate(t *testing.T) {
	if os.Getenv("codelabsDomain") == "" {
		t.Skip("skip: requires codelabsDomain env (codelabs service)")
	}
	context, err := prepareContextTest(&config.Profile{AuthMode: common.AkSk, AccessKeyId: "testAK", SecretAccessKey: "testSK", Region: "cn-north-7"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	context.Write = os.Stdout
	context.Command = nil
	DoTemplate(context)
	context.Command = model.NewMiddleCommand(
		&config.Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, nil)
	DoTemplate(context)
	context.Command.Service = model.TemplateOperate
	context.Command.Operation = config.ListOperation
	context.Command.SetHelp(true)
	DoTemplate(context)
	context.Command.SetHelp(false)
	context.InputParams[config.ReadTimeoutParam] = &common.InputParam{Value: "xx", HasParsed: true}
	DoTemplate(context)
	context.InputParams["aa"] = &common.InputParam{Value: "xx", HasParsed: true}
	DoTemplate(context)
	delete(context.InputParams, "aa")
	delete(context.InputParams, config.ReadTimeoutParam)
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
			"detail_url": "https://codelabs.developer.huaweicloud.com/api/v1/tenant/code-samples/testTemplateId",
			"id": "testTemplateId",
			"title": "测试template"
		}
	]
}`
	assert.Equal(t, expect, res)
}

func TestCheckInputPath(t *testing.T) {
	currentPath, err := os.Getwd()
	assert.Nil(t, err)
	if err != nil {
		return
	}

	tempPath := filepath.Join(currentPath, "r>")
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

func TestTemplatesTableOutput(t *testing.T) {
	templatesJSON := `{"count":1,"templates":[{"id":"1","title":"test","description":"desc","detail_url":"url"}]}`
	paramMap := common.InputParams{}
	templatesTableOutput(paramMap, templatesJSON)

	paramMap = common.InputParams{
		config.OutputRowsOldParam: &common.InputParam{Value: "templates", HasParsed: true},
		util.OutputNumParam:       &common.InputParam{Value: util.FalseStr, HasParsed: true},
	}
	templatesTableOutput(paramMap, templatesJSON)

	paramMap = common.InputParams{
		util.QueryParam:           &common.InputParam{Value: "templates[].id", HasParsed: true},
		config.OutputRowsOldParam: &common.InputParam{Value: "templates", HasParsed: true},
	}
	templatesTableOutput(paramMap, templatesJSON)
}

func TestSendTemplateReqAndCheckResp_InvalidURL(t *testing.T) {
	req, err := http.NewRequest(util.GetMethod, "http://invalid.test.example.com.nonexistent/path", nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	result, err := sendTemplateReqAndCheckResp(req)
	assert.NotNil(t, err)
	assert.Nil(t, result)
}

func TestCheckInputPath_TrailingQuote(t *testing.T) {
	currentPath, err := os.Getwd()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	tempPath := filepath.Join(currentPath, "test_dir\"")
	path, err := checkInputPath(tempPath)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotContains(t, path, "\"")
	util.RemovePath(path)
}

func TestRemoteTemplateListError(t *testing.T) {
	originalUrl := codelabsListCodeSamples
	codelabsListCodeSamples = "http://invalid.test.example.com.nonexistent/path"
	defer func() { codelabsListCodeSamples = originalUrl }()

	_, err := getTemplateListFromRemote()
	assert.NotNil(t, err)
}

func TestExecTemplateDownloadErr(t *testing.T) {
	err := templateDownload(common.InputParams{})
	assert.NotNil(t, err)

	testParams := common.InputParams{
		config.TemplateId: &common.InputParam{Value: "testId", HasParsed: true},
	}
	err = templateDownload(testParams)
	assert.NotNil(t, err)
}

func TestLookupTemplateNameError(t *testing.T) {
	originalUrl := codelabsListCodeSamples
	codelabsListCodeSamples = "http://invalid.test.example.com.nonexistent/path"
	defer func() { codelabsListCodeSamples = originalUrl }()

	_, err := getTemplateName("testId")
	assert.NotNil(t, err)
}

func TestRunDoTemplate(t *testing.T) {
	context := model.NewContext()
	context.Write = os.Stdout
	context.Command = nil
	DoTemplate(context)

	context.Command = model.NewMiddleCommand(
		&config.Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, nil)
	DoTemplate(context)

	context.Command.Service = model.TemplateOperate
	context.Command.Operation = config.ListOperation
	context.Command.SetHelp(true)
	DoTemplate(context)

	context.Command.SetHelp(false)
	context.InputParams[config.ReadTimeoutParam] = &common.InputParam{Value: "xx", HasParsed: true}
	DoTemplate(context)

	delete(context.InputParams, config.ReadTimeoutParam)
	context.InputParams["test"] = &common.InputParam{Value: "xx", HasParsed: true}
	DoTemplate(context)
	delete(context.InputParams, "test")
	DoTemplate(context)
}

func TestGetTemplateZipFromRemote_PathTraversal(t *testing.T) {
	err := getTemplateZipFromRemote("../malicious", "test/path")
	assert.NotNil(t, err)
	if cliErr, ok := err.(util.CliErrorType); ok {
		assert.Contains(t, cliErr.GetErrorMessage(), util.CliError)
	}

	err = getTemplateZipFromRemote("/etc/passwd", "test/path")
	assert.NotNil(t, err)

	err = getTemplateZipFromRemote(`\windows\system32`, "test/path")
	assert.NotNil(t, err)
}
