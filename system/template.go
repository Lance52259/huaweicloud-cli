// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package system

import (
	"bytes"
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// 列出所有模板的信息
func templateList(paramMap meta.InputParams) error {
	samples, err := getTemplateListFromRemote()
	if err != nil {
		return err
	}
	templates, err := assembleTemplateAttribute(samples)
	if err != nil {
		return err
	}
	templatesTableOutput(paramMap, templates)
	return nil
}

func getTemplateListFromRemote() ([]interface{}, error) {
	util.CLIDebug("List template URL is " + codelabsListCodeSamples)
	request, err := http.NewRequest(util.GetMethod, codelabsListCodeSamples, bytes.NewBuffer([]byte(util.NullString)))
	if err != nil {
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_LIST_ERROR, err.Error()))
	}
	response, err := model.SendSimpleRequest(request, config.TimeoutMap[config.ReadTimeout], config.TimeoutMap[config.ConnectTimeout])
	if err != nil {
		return nil, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_LIST_ERROR, err.Error()))
	}
	responseBody, err := model.GetResponseBodyMap(response)
	if err != nil {
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_LIST_ERROR, err.Error()))
	}
	return parseTemplateListBody(responseBody)
}

func parseTemplateListBody(responseBody map[string]interface{}) ([]interface{}, error) {
	body, ok := responseBody["response_body"]
	if !ok {
		util.CLIDebug("Response body does not contain 'response_body'.")
		return nil, util.OpenApiTagError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
	}
	bodyElements, ok := body.(map[string]interface{})
	if !ok {
		util.CLIDebug("The value of 'response_body' in the response is not a map.")
		return nil, util.OpenApiTagError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
	}
	allTemplateList := []interface{}{}
	for serviceName, templates := range bodyElements {
		templateList, ok := templates.([]interface{})
		if !ok {
			util.CLIDebug(fmt.Sprintf("The value of '%s' in the response is not an array.", serviceName))
			return nil, util.OpenApiTagError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
		}
		allTemplateList = append(allTemplateList, templateList...)
	}
	if len(allTemplateList) <= 0 {
		return nil, util.UseTagError(util.GetMessage(util.MSG_NO_PUBLISHED_TEMPLATE_TIP))
	}
	return allTemplateList, nil
}

func assembleTemplateAttribute(templates []interface{}) (string, error) {
	templatesArray := make([]interface{}, 0)
	for _, templateElement := range templates {
		template, ok := templateElement.(map[string]interface{})
		if !ok {
			util.CLIDebug("The value of 'HCloud CLI' element in the response is not a map.")
			return util.NullString, util.OpenApiTagError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
		}
		id, ok := template["codesamples_id"]
		if !ok {
			util.CLIDebug("Response body does not contain 'codesamples_id'.")
			return util.NullString, util.OpenApiTagError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
		}
		templateMap := make(map[string]interface{})
		templateMap["id"] = id
		templateMap["detail_url"] = codelabsTemplateDetailUrl + fmt.Sprint(id)
		for _, value := range []string{"codesamples_title", "codesamples_description"} {
			templateAttributeValue, ok := template[value]
			if !ok {
				util.CLIDebug(fmt.Sprintf("Response body does not contain '%s'.", value))
				return util.NullString, util.OpenApiTagError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
			}
			templateField := strings.TrimPrefix(value, "codesamples_")
			templateMap[templateField] = templateAttributeValue
		}
		templatesArray = append(templatesArray, templateMap)
	}
	result := make(map[string]interface{})
	result["count"] = len(templatesArray)
	result["templates"] = templatesArray
	templateBytes, err := util.ToEscapeByteWithIndent(result, util.NullString, util.Tabs)
	if err != nil {
		return util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_LIST_ERROR, err.Error()))
	}
	return string(templateBytes), nil
}

func templatesTableOutput(paramMap meta.InputParams, result string) {
	outputInfo := config.BuildInitOutputInfo()
	outputValues := config.GetOutPutParamsFromMap(outputInfo, paramMap)
	queryPath := []string{"templates", "templates[]"}
	// 表格输出仅传入--output-rows=templates或--output-rows=templates[]或--cli-output-rows=templates或--cli-output-rows=templates[]
	isTableOutputByRows := len(outputValues[config.OutputCols]) == 0 && util.IsElemInSlice(outputValues[config.OutputRows], queryPath)
	if len(outputValues[util.OutputWithCli]) == 0 && isTableOutputByRows {
		outputValues[config.OutputCols] = "id,title,description,detail_url"
	}
	config.OutputInFormat(outputValues, []byte(result), outputInfo, nil)
}

func sendTemplateReqAndCheckResp(request *http.Request) ([]byte, error) {
	response, err := model.SendSimpleRequest(request, config.TimeoutMap[config.ReadTimeout], config.TimeoutMap[config.ConnectTimeout])
	if err != nil {
		return nil, err
	}
	result, err := util.GetResponseBody(response, true)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// 下载指定模板到指定目录下
func templateDownload(paramMap meta.InputParams) error {
	templateIdKey, templateIdValue := config.GetReservedParamValue(paramMap, config.TemplateId)
	if templateIdKey == util.NullString {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.TemplateId))
	}
	templateName, err := getTemplateName(templateIdValue.Value)
	if err != nil {
		return err
	}
	dirPath, err := checkDownloadPath(paramMap, templateName)
	if err != nil {
		return err
	}
	if dirPath == util.NullString {
		util.Warnln(util.GetMessage(util.MSG_FILE_DOWNLOAD_CANCEL_TIP))
		return nil
	}
	if err := getTemplateZipFromRemote(templateIdValue.Value, dirPath); err != nil {
		return err
	}
	util.Infoln(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_SUCCESS_TIP, dirPath))
	return nil
}

func getTemplateName(templateId string) (string, error) {
	samples, err := getTemplateListFromRemote()
	if err != nil {
		return util.NullString, err
	}
	return parseSamples(samples, templateId)
}

func parseSamples(samples []interface{}, templateId string) (string, error) {
	if len(samples) <= 0 {
		return util.NullString, util.UseTagError(util.GetMessage(util.MSG_NO_PUBLISHED_TEMPLATE_TIP))
	}
	for _, sampleElement := range samples {
		sampleMap, ok := sampleElement.(map[string]interface{})
		if !ok {
			util.CLIDebug("The value of 'HCloud CLI' element in the response is not a map.")
			return util.NullString, util.OpenApiTagError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
		}
		if id, ok := sampleMap["codesamples_id"]; ok && id == templateId {
			title, ok := sampleMap["codesamples_title"]
			if !ok {
				util.CLIDebug("Response body does not contain 'codesamples_title'.")
				return util.NullString, util.OpenApiTagError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
			}
			result, ok := title.(string)
			if !ok {
				util.CLIDebug("The value of 'codesamples_title' in the response is not a string.")
				return util.NullString, util.OpenApiTagError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
			}
			return result, nil
		}
	}
	return util.NullString, util.UseTagError(util.GetMessage(util.MSG_TEMPLATE_NOT_EXIST_ERROR))
}

func checkDownloadPath(paramMap meta.InputParams, templateName string) (string, error) {
	var dirPath string
	downloadPathKey, downloadPathValue := config.GetReservedParamValue(paramMap, config.DownloadPath)
	if downloadPathKey != util.NullString {
		path, err := checkInputPath(downloadPathValue.Value)
		if err != nil {
			return util.NullString, err
		}
		dirPath = path
	} else {
		dir, err := os.Getwd()
		if err != nil {
			return util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, err.Error()))
		}
		dirPath = dir
	}
	dirPath = joinDirAndFileName(dirPath, templateName)
	if _, err := os.Stat(dirPath); !os.IsNotExist(err) {
		util.WarnWithOutLineWrap(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_INTERACTIVE_TIP, filepath.Base(dirPath)))
		inputStr, err := util.ReadUserConfirm()
		if err != nil {
			return util.NullString, util.UseTagError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, err.Error()))
		}
		if !inputStr {
			return util.NullString, nil
		}
	}
	return dirPath, nil
}

func checkInputPath(templatePath string) (string, error) {
	templatePath = strings.TrimSuffix(templatePath, "\"")
	absPath, err := filepath.Abs(templatePath)
	if err != nil {
		util.CLIDebug("Failed to get absolute path of " + templatePath)
		return util.NullString, util.UseTagError(util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_PATH_ERROR))
	}
	file, err := os.Stat(absPath)
	if err == nil {
		if file.IsDir() {
			return absPath, nil
		}
		util.CLIDebug(fmt.Sprintf("Input download path %s is not a directory.", templatePath))
		return util.NullString, util.UseTagError(util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_PATH_ERROR))
	}
	if os.IsNotExist(err) {
		// 给当前用户读写执行权限，不给group和other任何权限
		if err = os.MkdirAll(absPath, 0700); err != nil {
			if os.IsPermission(err) {
				return util.NullString, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CACHE_MAKE_DIR_PERMISSION_ERROR, absPath))
			}
			if strings.Contains(err.Error(), util.NoSpaceToWritStr) {
				return util.NullString, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CACHE_MAKE_DIR_NO_SPACE_ERROR, absPath))
			}
			return util.NullString, util.CliTagError(util.GetMessageWithTwoParam(util.MSG_CACHE_MAKE_DIR_NOT_EXIST_ERROR, absPath, err.Error()))
		}
		return absPath, nil
	}
	return util.NullString, util.UseTagError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, err.Error()))
}

func joinDirAndFileName(dirPath string, templateName string) string {
	now := time.Now().Format(util.BasicDateFormat)
	return filepath.Join(dirPath, templateName+"-"+now+".zip")
}

func getTemplateZipFromRemote(templateId, dirPath string) error {
	url := strings.ReplaceAll(codelabsDownloadTemplateUrl, "{template_id}", templateId)
	util.CLIDebug("Template download URL: " + url)
	request, err := http.NewRequest(util.GetMethod, url, bytes.NewBuffer([]byte(util.NullString)))
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, err.Error()))
	}
	fileByte, err := sendTemplateReqAndCheckResp(request)
	if err != nil {
		return util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, err.Error()))
	}
	return handleWriteTemplateFile(ioutil.WriteFile(dirPath, fileByte, 0600), dirPath)
}

func handleWriteTemplateFile(err error, dirPath string) error {
	if err == nil {
		return nil
	}
	if os.IsPermission(err) {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_DOWNLOAD_TEMPLATE_PERMISSION_ERROR, filepath.Dir(dirPath)))
	}
	if strings.Contains(err.Error(), util.NoSpaceToWritStr) {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_DOWNLOAD_TEMPLATE_NO_SPACE_ERROR, filepath.Dir(dirPath)))
	}
	return util.CliTagError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, err.Error()))
}

func DoTemplate(ctx *model.Context) {
	if ctx.Command == nil {
		return
	}
	// 若是国际化环境,不提示template命令
	if config.IsInternational() {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, ctx.Command.Service)))
		fmt.Println()
		util.Warnln(util.GetMessageWithThreeParam(util.MSG_HCLOUD_HELP_TIP, util.CliShortName, util.CliName, util.CliShortName))
		return
	}
	if !checkMultiCmdInput(ctx.Command, config.TemplateCmd) {
		templateHelp(ctx.Write)
		return
	}

	ctx.Command.Operation = strings.ToLower(ctx.Command.Operation)
	if ctx.Command.IsHelp {
		templateOperationHelp(ctx.Command.Operation, ctx.Write)
		return
	}

	util.SetCliLoggerFormat(ctx.Command.Service, ctx.Command.Operation)
	if err := getParamMapAndCheck(ctx); err != nil {
		util.Errorln(err)
		util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithThreeParam(util.MSG_SYSTEM_HELP_TIP, util.CliShortName, ctx.Command.Service, ctx.Command.Operation)))
		return
	}
	// 校验入参中的timeout参数是否合法,并根据入参给timeout赋值
	if err := model.CheckTimeoutParams(ctx); err != nil {
		util.Errorln(err)
		return
	}
	if operationFunc, ok := templateOperations[ctx.Command.Operation]; ok {
		if err := operationFunc(ctx.InputParams); err != nil {
			util.Errorln(err)
			return
		}
	}
}
