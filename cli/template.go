// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "bytes"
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
    templateCommand := util.CliShortName + " template <operation> --param1=value1 ..."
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
    templateListCommand := util.CliShortName + " template list [--cli-output=table --cli-query=templates]"
    fmt.Fprint(write, config.FormatPrint(config.FormatWithParams, templateListTip, templateListCommand, config.Params))
    printTemplateParamHelp(write, config.TemplateListParams)
}

// 打印template命令帮助信息中的参数
func printTemplateParamHelp(write io.Writer, templateParams []string) {
    reservedParamOptions := config.GetSysParamDescTip()
    for _, param := range templateParams {
        if util.IsElemInSlice(param, config.ExpiredParams) {
            continue
        }
        if paramWithCli, ok := config.ReservedParamLib[param]; ok {
            param = paramWithCli
        }
        if param == config.TemplateId {
            util.WritePrint(write, "  --%v\n    required    string    %v\n", param, reservedParamOptions[param])
        } else if util.IsElemInSlice(param, config.BoolTypeParams) {
            util.WritePrint(write, "  --%v\n    optional    bool      %v\n", param, reservedParamOptions[param])
        } else if util.IsElemInSlice(param, config.IntTypeParams) {
            util.WritePrint(write, "  --%v\n    optional    int       %v\n", param, reservedParamOptions[param])
        } else {
            util.WritePrint(write, "  --%v\n    optional    string    %v\n", param, reservedParamOptions[param])
        }
    }
}

func templateDownloadHelp(write io.Writer) {
    templateDownloadTip := util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_USAGE_TIP)
    templateDownloadCommand := util.CliShortName + " template download --template-id=templateId [--download-path=downloadPath]"
    fmt.Fprint(write, config.FormatPrint(config.FormatWithParams, templateDownloadTip, templateDownloadCommand, config.Params))
    printTemplateParamHelp(write, config.TemplateDownloadParams)
}

// 列出所有模板的信息
func templateList(paramMap meta.UserParams) {
    samples, err := getTemplateListFromRemote()
    if err != nil {
        util.Errorln(err)
        return
    }
    templates, err := assembleTemplateAttribute(samples)
    if err != nil {
        util.Errorln(err)
        return
    }
    templatesTableOutput(paramMap, templates)
}

func getTemplateListFromRemote() ([]interface{}, error) {
    util.CLIDebug("List template URL is " + codelabsListCodeSamples)
    request, err := http.NewRequest(util.GetMethod, codelabsListCodeSamples, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_LIST_ERROR, err.Error()))
    }
    response, err := sendTemplateReqAndCheckResp(request)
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
    products, ok := bodyElement["HCloud CLI"]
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

func assembleTemplateAttribute(templates []interface{}) (string, error) {
    templatesArray := make([]interface{}, 0)
    for _, templateElement := range templates {
        template, ok := templateElement.(map[string]interface{})
        if !ok {
            util.CLIDebug("The value of 'HCloud CLI' element in the response is not a map.")
            return util.NullString, util.OpenApiError.FormatError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
        }
        id, ok := template["codesamples_id"]
        if !ok {
            util.CLIDebug("Response body does not contain 'codesamples_id'.")
            return util.NullString, util.OpenApiError.FormatError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
        }
        templateMap := make(map[string]interface{})
        templateMap["id"] = id
        templateMap["detail_url"] = codelabsTemplateDetailUrl + fmt.Sprint(id)
        for _, value := range []string{"codesamples_title", "codesamples_description"} {
            templateAttributeValue, ok := template[value]
            if !ok {
                util.CLIDebug(fmt.Sprintf("Response body does not contain '%s'.", value))
                return util.NullString, util.OpenApiError.FormatError(util.GetMessage(util.MSG_TEMPLATE_LIST_OPENAPI_ERROR))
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
        return util.NullString, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_LIST_ERROR, err.Error()))
    }
    return string(templateBytes), nil
}

func templatesTableOutput(paramMap meta.UserParams, result string) {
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

func sendTemplateReqAndCheckResp(request *http.Request) (*http.Response, error) {
    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    response, err := sendSimpleRequest(request, config.TimeoutMap[config.ReadTimeout], config.TimeoutMap[config.ConnectTimeout], true)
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
        util.Warnln(util.GetMessage(util.MSG_FILE_DOWNLOAD_CANCEL_TIP))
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
        inputStr, err := config.ReadUserConfirm()
        if err != nil {
            return util.NullString, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, err.Error()))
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
    util.CLIDebug("Template download URL: " + url)
    request, err := http.NewRequest(util.GetMethod, url, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, err.Error()))
    }
    response, err := sendTemplateReqAndCheckResp(request)
    if err != nil {
        return util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, err.Error()))
    }
    defer response.Body.Close()
    fileByte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_TEMPLATE_DOWNLOAD_ERROR, err.Error()))
    }
    if err = ioutil.WriteFile(dirPath, fileByte, 0644); err != nil {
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

func doTemplate(ctx *Context) {
    if ctx.command == nil {
        return
    }
    // 若是国际化环境,不提示template命令
    if config.IsInternational() {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, ctx.command.service))
        fmt.Println()
        util.Warnln(util.GetMessageWithThreeParam(util.MSG_HCLOUD_HELP_TIP, util.CliShortName, util.CliName, util.CliShortName))
        return
    }
    if !checkMultiCmdInput(ctx.command, config.TemplateCmd) {
        templateHelp(ctx.Write)
        return
    }

    ctx.command.operation = strings.ToLower(ctx.command.operation)
    if ctx.command.isHelp {
        templateOperationHelp(ctx.command.operation, ctx.Write)
        return
    }

    util.SetCliLoggerFormat(ctx.command.service, ctx.command.operation)
    if err := getParamMapAndCheck(ctx); err != nil {
        util.Errorln(err)
        util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithThreeParam(util.MSG_SYSTEM_HELP_TIP, util.CliShortName, ctx.command.service, ctx.command.operation)))
        return
    }
    // 校验入参中的timeout参数是否合法,并根据入参给timeout赋值
    if err := checkTimeoutParams(ctx); err != nil {
        util.Errorln(err)
        return
    }
    if operationFunc, ok := templateOperations[ctx.command.operation]; ok {
        operationFunc(ctx.inputParams)
        return
    }
}