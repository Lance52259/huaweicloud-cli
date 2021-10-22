// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package cli

import (
    "bytes"
    "encoding/json"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "io/ioutil"
    "net/http"
    "os"
    "path/filepath"
    "strings"
    "time"
)

// 模板帮助信息
func templateHelp(write io.Writer) {
    config.ShowCliInfo(write)
    templateTip := util.GetMessage(util.MSG_TEMPLATE_HELP_TIP)
    templateCommand := "hcloud template <operation> --param1=value1 ..."
    fmt.Fprint(write, config.FormatPrint(config.FormatWithOperations, templateTip, templateCommand, config.AvailableOperation))
    for _, cmd := range config.TemplateCmd {
        util.NoteWrite(write, util.SpaceStr+cmd)
    }
}

// 模板子命令的帮助信息
func templateOperationHelp(operation string, write io.Writer) {
    config.ShowCliInfo(write)
    util.WritePrint(write, "%s%s\n", config.Description, config.Colon)
    if operationFunc, ok := templateOperationHelpMap[operation]; ok {
        operationFunc(write)
    }
}

func templateListHelp(write io.Writer) {
    templateListTip := util.GetMessage(util.MSG_TEMPLATE_LIST_USAGE_TIP)
    templateListCommand := "hcloud template list [--output-rows=templates]"
    fmt.Fprint(write, config.FormatPrint(config.FormatWithParams, templateListTip, templateListCommand, config.Params))
    for _, param := range config.TemplateListParamForCheck {
        if param == config.SkipSecureVerify {
            util.WritePrint(write, "  --%v \n    optional    bool      %v\n", param, util.GetMessage(config.ReservedParamOptions[param]))
        } else {
            util.WritePrint(write, "  --%v <%v>\n    optional    string    %v\n", param, config.ReservedParamLib[param], util.GetMessage(config.ReservedParamOptions[param]))
        }
    }
}

func templateDownloadHelp(write io.Writer) {
    templateDownloadTip := util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_USAGE_TIP)
    templateDownloadCommand := "hcloud template download --template-id=templateId [--download-path=downloadPath]"
    fmt.Fprint(write, config.FormatPrint(config.FormatWithParams, templateDownloadTip, templateDownloadCommand, config.Params))
    for _, param := range config.TemplateDownloadParamForCheck {
        if param == config.TemplateId {
            util.WritePrint(write, "  --%v \n    required    string    %v\n", param, util.GetMessage(config.ReservedParamOptions[param]))
        } else if param == config.SkipSecureVerify {
            util.WritePrint(write, "  --%v \n    optional    bool      %v\n", param, util.GetMessage(config.ReservedParamOptions[param]))
        } else if param == config.ProfileField {
            util.WritePrint(write, "  --%v <%v>\n    optional    string    %v\n", param, config.ReservedParamLib[param], util.GetMessage(config.ReservedParamOptions[param]))
        } else {
            util.WritePrint(write, "  --%v \n    optional    string    %v\n", param, util.GetMessage(config.ReservedParamOptions[param]))
        }
    }
}

// 列出所有模板的信息
func templateList(paramMap meta.UserParams) {
    samples, err := getTemplateListFromRemote()
    if err != nil {
        util.Errorln(err)
        return
    }
    templates, colField, err := assembleTemplateAttribute(samples)
    if err != nil {
        util.Errorln(err)
        return
    }
    templatesTableOutput(paramMap, templates, colField)
}

func getTemplateListFromRemote() ([]interface{}, error) {
    util.CLIDebug("List template URL is " + codelabsListCodeSamples)
    request, err := http.NewRequest(util.GetMethod, codelabsListCodeSamples, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_LIST_ERROR, err.Error()))
    }
    response, err := SendRequestAndCheckResponse(request)
    if err != nil {
        return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_LIST_ERROR, err.Error()))
    }
    responseBody, err := ResponseBodyToMap(response)
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_LIST_ERROR, err.Error()))
    }
    body, ok := responseBody["response_body"]
    if !ok {
        util.CLIDebug("Response body does not contain 'response_body'.")
        return nil, util.OpenApiError.FormatError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
    }
    bodyElement, ok := body.(map[string]interface{})
    if !ok {
        util.CLIDebug("The value of 'response_body' in the response is not a map.")
        return nil, util.OpenApiError.FormatError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
    }
    products, ok := bodyElement[config.CLIShortName]
    if !ok {
        util.CLIDebug("Response body does not contain 'HCloud CLI'.")
        return nil, util.OpenApiError.FormatError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
    }
    templates, ok := products.([]interface{})
    if !ok {
        util.CLIDebug("The value of 'HCloud CLI' in the response is not an array.")
        return nil, util.OpenApiError.FormatError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
    }
    if len(templates) <= 0 {
        return nil, util.UseError.FormatError(util.GetMessage(util.MSG_NO_PUBLISHED_TEMPLATE_TIP))
    }
    return templates, nil
}

func assembleTemplateAttribute(templates []interface{}) (string, string, error) {
    var colField string
    templatesArray := make([]interface{}, 0)
    for _, templateElement := range templates {
        template, ok := templateElement.(map[string]interface{})
        if !ok {
            util.CLIDebug("The value of 'HCloud CLI' element in the response is not a map.")
            return util.NullString, util.NullString, util.OpenApiError.FormatError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
        }
        id, ok := template["codesamples_id"]
        if !ok {
            util.CLIDebug("Response body does not contain 'codesamples_id'.")
            return util.NullString, util.NullString, util.OpenApiError.FormatError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
        }
        templateMap := make(map[string]interface{})
        templateMap["id"] = id
        templateMap["detail_url"] = codelabsTemplateDetailUrl + fmt.Sprint(id)
        for _, value := range []string{"codesamples_title", "codesamples_description"} {
            templateAttributeValue, ok := template[value]
            if !ok {
                util.CLIDebug(fmt.Sprintf("Response body does not contain '%s'.", value))
                return util.NullString, util.NullString, util.OpenApiError.FormatError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
            }
            templateField := strings.TrimPrefix(value, "codesamples_")
            templateMap[templateField] = templateAttributeValue
            if !strings.Contains(colField, templateField) {
                colField += templateField + util.Comma
            }
        }
        templatesArray = append(templatesArray, templateMap)
    }
    result := make(map[string]interface{})
    result["count"] = len(templatesArray)
    result["templates"] = templatesArray
    templateBytes, err := json.MarshalIndent(result, util.NullString, util.Tabs)
    if err != nil {
        return util.NullString, util.NullString, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_LIST_ERROR, err.Error()))
    }
    return string(templateBytes), colField, nil
}

func templatesTableOutput(paramMap meta.UserParams, result string, colField string) {
    outputInfo := config.BuildInitOutputInfo()
    tableParam := config.GetOutPutParamsFromMap(outputInfo, paramMap)
    if len(tableParam[0]) == 0 && len(tableParam[1]) == 0 {
        // 对json结果进行JMESPath查询过滤并输出
        outputInfo.FilterExpression = tableParam[3]
        config.JMESPathAndPrintln([]byte(result), outputInfo, nil)
        return
    }
    if len(tableParam[1]) == 0 && tableParam[0] == "templates" {
        tableParam[1] = "id,"
        fields := strings.Split(strings.TrimSuffix(colField, util.Comma), util.Comma)
        if len(fields) == 2 {
            tableParam[1] += "title,description,"
        } else {
            tableParam[1] += colField
        }
        tableParam[1] += "detail_url"
    }
    config.BuildTableParamAndOutPut(outputInfo, tableParam, result)
}

func SendRequestAndCheckResponse(request *http.Request) (*http.Response, error) {
    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    response, err := sendSimpleRequest(request, config.MaxReadTimeout*time.Second, config.MaxConnectTimeout*time.Second)
    if err != nil {
        return nil, err
    }
    return response, util.CheckResponseBody(response)
}

func ResponseBodyToMap(response *http.Response) (map[string]interface{}, error) {
    bodyByte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        return nil, err
    }
    defer response.Body.Close()
    var sample map[string]interface{}
    if err = util.ConvertStrToMap(string(bodyByte), &sample); err != nil {
        return nil, err
    }
    return sample, nil
}

// 下载指定模板到指定目录下
func templateDownload(paramMap meta.UserParams) {
    templateIdKey, templateIdValue := config.GetReservedParamValue(paramMap, config.TemplateId)
    if templateIdKey == util.NullString {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.TemplateId))
        return
    }
    templateName, err := getTemplateName(templateIdValue.Value)
    if err != nil {
        util.Errorln(err)
        return
    }
    dirPath, err := checkDownloadPath(paramMap, templateName)
    if err != nil {
        util.Errorln(err)
        return
    }
    if dirPath == util.NullString {
        util.Warnln(util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_CANCEL_TIP))
        return
    }
    if err := getTemplateZipFromRemote(templateIdValue.Value, dirPath); err != nil {
        util.Errorln(err)
        return
    }
    util.Infoln(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_SUCCESS_TIP, dirPath))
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
        return util.NullString, util.UseError.FormatError(util.GetMessage(util.MSG_NO_PUBLISHED_TEMPLATE_TIP))
    }
    for _, sampleElement := range samples {
        sampleMap, ok := sampleElement.(map[string]interface{})
        if !ok {
            util.CLIDebug("The value of 'HCloud CLI' element in the response is not a map.")
            return util.NullString, util.OpenApiError.FormatError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
        }
        if id, ok := sampleMap["codesamples_id"]; ok && id == templateId {
            title, ok := sampleMap["codesamples_title"]
            if !ok {
                util.CLIDebug("Response body does not contain 'codesamples_title'.")
                return util.NullString, util.OpenApiError.FormatError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
            }
            result, ok := title.(string)
            if !ok {
                util.CLIDebug("The value of 'codesamples_title' in the response is not a string.")
                return util.NullString, util.OpenApiError.FormatError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
            }
            return result, nil
        }
    }
    return util.NullString, util.UseError.FormatError(util.GetMessage(util.MSG_TEMPLATE_NOT_EXIST_ERROR))
}

func checkDownloadPath(paramMap meta.UserParams, templateName string) (string, error) {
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
            return util.NullString, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, err.Error()))
        }
        dirPath = dir
    }
    dirPath = joinDirAndFileName(dirPath, templateName)
    if _, err := os.Stat(dirPath); !os.IsNotExist(err) {
        util.WarnWithOutLineWrap(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_INTERACTIVE_TIP, filepath.Base(dirPath)))
        inputStr, err := config.ReadPlainTextInput()
        if err != nil {
            return util.NullString, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, err.Error()))
        }
        if !strings.EqualFold(inputStr, config.Yes) {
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
        return util.NullString, util.UseError.FormatError(util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_PATH_ERROR))
    }
    file, err := os.Stat(absPath)
    if err == nil {
        if file.IsDir() {
            return absPath, nil
        }
        util.CLIDebug(fmt.Sprintf("Input download path %s is not a directory.", templatePath))
        return util.NullString, util.UseError.FormatError(util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_PATH_ERROR))
    }
    if os.IsNotExist(err) {
        // 给当前用户读写执行权限，不给group和other任何权限
        if err = os.MkdirAll(absPath, os.ModePerm); err != nil {
            if os.IsPermission(err) {
                return util.NullString, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_CACHE_MAKE_DIR_PERMISSION_ERROR, absPath))
            }
            if strings.Contains(err.Error(), util.NoSpaceToWritStr) {
                return util.NullString, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_CACHE_MAKE_DIR_NO_SPACE_ERROR, absPath))
            }
            return util.NullString, util.CliError.FormatError(util.GetMessageWithTwoParam(util.MSG_CACHE_MAKE_DIR_NOT_EXIST_ERROR, absPath, err.Error()))
        }
        return absPath, nil
    }
    return util.NullString, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, err.Error()))
}

func joinDirAndFileName(dirPath string, templateName string) string {
    now := time.Now().Format("20060102150405")
    return filepath.Join(dirPath, templateName+"-"+now+".zip")
}

func getTemplateZipFromRemote(templateId, dirPath string) error {
    url := strings.ReplaceAll(codelabsDownloadTemplateUrl, "{template_id}", templateId)
    util.CLIDebug("Template download URL is " + url)
    request, err := http.NewRequest(util.GetMethod, url, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, err.Error()))
    }
    response, err := SendRequestAndCheckResponse(request)
    if err != nil {
        return util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, err.Error()))
    }
    defer response.Body.Close()
    byte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, err.Error()))
    }
    if err = ioutil.WriteFile(dirPath, byte, 0644); err != nil {
        if os.IsPermission(err) {
            return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_DOWNLOAD_TEMPLATE_PERMISSION_ERROR, filepath.Dir(dirPath)))
        }
        if strings.Contains(err.Error(), util.NoSpaceToWritStr) {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_DOWNLOAD_TEMPLATE_NO_SPACE_ERROR, filepath.Dir(dirPath)))
        }
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, err.Error()))
    }
    return nil
}
