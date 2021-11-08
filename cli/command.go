// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "fmt"
    "github.com/c-bata/go-prompt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "net/http"
    "sort"
    "strings"
)

type Command struct {
    commandType         CmdType                                      // 命令类型 系统命令 业务命令
    service             string                                       // 服务名称
    serviceCategory     string                                       // 服务类别
    isMultiple          bool                                         // 服务是否是多版本
    operation           string                                       // 具体操作
    hasProjectIdParam   bool                                         // 接口的project_id参数含义是否与系统参数project-id相同
    hasDomainIdParam    bool                                         // 接口的domain_id参数含义是否与系统参数domain-id相同
    definition          *meta.ApiDefinition                          // 命令模板
    isHelp              bool                                         // 是否是 帮助命令
    isAutoComplete      bool                                         // 是否是 自动补全
    operationDefinition meta.OperationDefinition                     // 目标接口的region和版本信息
    Output              *util.OutputInfo                             // 输出格式相关的信息
    customProfile       *config.Profile                              // 记录保存了custom参数的profile
    jsonInputInfo       *jsonInputInfo                               // jsonInput结构体
    HandleBeforeRequest func(*Context, *meta.CLIRequest) error       // context解析后接口调用前调用
    HandleAfterRequest  func(string, *http.Response, *Context) error // 接口调用后调用
}

func printServiceUsage(service string, write io.Writer) {
    util.WritePrint(write, "%s:\n  %s %s%s\n\n", config.Usage, util.HCloud, service, " <operation> --param1=value1 --param2=value2 ...")
}

func printServiceInfo(service string, write io.Writer) {
    util.WritePrint(write, "%s\n  %s\n\n", "Service:", service)
}

func printServiceOperations(service string, isAutoComplete bool, write io.Writer) error {
    util.WritePrint(write, "%s\n", "Available Operations:")
    operations, _, err := getServiceOperations(service, isAutoComplete)
    if err != nil {
        return err
    }

    operationList := getParamMessage(operations)
    if err = sliceColumnPrint(operationList); err != nil {
        for _, operation := range operationList {
            util.NoteWrite(write, util.SpaceStr+operation)
        }
    }

    fmt.Println()
    util.WarnWrite(write, util.GetMessageWithOneParam(util.MSG_OPERATION_HELP_TIP, service))
    return nil
}

func getParamMessage(operations *meta.OperationList) []string {
    var version string
    var operationList []string
    if !operations.IsMultiple {
        for _, opeDef := range operations.ApiList {
            operationList = append(operationList, opeDef.Name)
        }
    } else {
        for _, opeDef := range operations.ApiList {
            if len(opeDef.Versions) <= 1 {
                operationList = append(operationList, opeDef.Name)
                continue
            }
            for _, version = range opeDef.Versions {
                operationList = append(operationList, combApiAndVersion(opeDef.Name, version))
            }
        }
    }
    sort.Strings(operationList)
    return operationList
}

func getParamSuggests(operations *meta.OperationList) []prompt.Suggest {
    var version string
    var operationList []prompt.Suggest
    if !operations.IsMultiple {
        for _, opeDef := range operations.ApiList {
            operationList = append(operationList, prompt.Suggest{Text: opeDef.Name, Description: getParamDescription(opeDef)})
        }
        return operationList
    }
    for _, opeDef := range operations.ApiList {
        if len(opeDef.Versions) <= 1 {
            operationList = append(operationList, prompt.Suggest{Text: opeDef.Name, Description: getParamDescription(opeDef)})
            continue
        }
        for _, version = range opeDef.Versions {
            name := combApiAndVersion(opeDef.Name, version)
            if desc, ok := opeDef.Suggests[version]; ok {
                operationList = append(operationList, prompt.Suggest{Text: name, Description: desc})
            } else {
                operationList = append(operationList, prompt.Suggest{Text: name, Description: name})
            }

        }
    }
    return operationList
}

func getParamDescription(definition meta.OperationDefinition) string {
    if len(definition.Versions) == 0 {
        return definition.Name
    }
    if desc, ok := definition.Suggests[definition.Versions[0]]; ok {
        return desc
    }
    return definition.Name
}

func printOperationDescription(description string, write io.Writer) {
    util.WritePrint(write, "%s%s\n", config.Description, config.Colon)
    description = strings.Trim(description, util.OneSpaceStr)
    description = strings.Trim(description, util.NewlineSeparator)
    descriptionArr := strings.Split(description, util.NewlineSeparator)
    length := len(descriptionArr)
    for i := 0; i < length; i++ {
        util.WritePrint(write, "%s%s\n", util.SpaceStr, descriptionArr[i])
    }

    fmt.Println()
}

func printOperationMethod(method string, write io.Writer) {
    util.WritePrint(write, "%s%s\n", config.Method, config.Colon)
    method = strings.Trim(method, util.OneSpaceStr)
    method = strings.Trim(method, util.NewlineSeparator)
    util.WritePrint(write, "%s%s\n\n", util.SpaceStr, method)
}

func printOperationParams(service, serviceCategory string, paramsLib []meta.InnerParam, write io.Writer) {
    var params []string
    paramInfo := regionHelpStr + getRegionOrProjectUsage(config.RegionWithCli)
    params = append(params, paramInfo)

    sort.Sort(ParamSlice(paramsLib))
    printHiddenParams := hiddenParams
    if util.IsElemInSliceIgnoreCase(service, denyAkSkService) {
        printHiddenParams = denyAkSkHiddenParams
    }
    var paramType string
    var param meta.InnerParam
    for index := 0; index < len(paramsLib); index++ {
        param = paramsLib[index]
        // 若为不需要用户输入的参数，则help命令不显示该参数
        if util.IsElemInSliceIgnoreCase(param.ParamName, printHiddenParams) {
            continue
        }
        if strings.Contains(param.ParamType, util.ParamTypeNonFlag) {
            paramType = strings.ReplaceAll(param.ParamType, util.ParamTypeNonFlag, util.GetMessage(util.MSG_PARAM_TYPE_NOT_DECLARED_TIP))
        } else {
            paramType = param.ParamType
        }
        paramInfo = fmt.Sprintf("--%s\n    %s    %s    %s", param.ParamName, getRequired(&param), paramType, getUsage(&param, serviceCategory))
        params = append(params, paramInfo)
    }

    if len(params) != 0 {
        util.WritePrint(write, "%s%s\n", config.Params, config.Colon)
    }

    for i := 0; i < len(params); i++ {
        util.WritePrint(write, "%s%s\n", util.SpaceStr, params[i])
    }
}

func (c *Command) help(serviceCmd meta.UserParams, write io.Writer) {
    // 上报用户信息
    needReportInfo := isAlreadyTimeOut(reportInfoTag)
    if needReportInfo {
        wg.Add(1)
        go SendHelpReportInfo(c.service, c.operation, serviceCmd)
    }
    service := c.service
    operation := c.operation

    if len(service) == 0 {
        config.ShowCliInfo(write)
        return
    }

    if len(operation) == 0 {
        // service帮助信息
        config.ShowCliInfo(write)
        printServiceUsage(service, write)
        printServiceInfo(service, write)
        err := printServiceOperations(service, c.isAutoComplete, write)
        if err != nil {
            fmt.Println()
            util.Errorln(err)
        }
    } else {
        // operation帮助信息
        config.ShowCliInfo(write)
        printServiceInfo(service, write)
        printOperationDescription(c.definition.Description, write)
        printOperationMethod(c.definition.Request.Method, write)
        printOperationParams(service, c.serviceCategory, c.definition.Params, write)
    }
    if needReportInfo {
        wg.Wait()
    }
}

// 对obs服务和iam服务做特殊处理
func (c *Command) setServiceCustomOperation() {
    serviceName := strings.ToLower(c.service)
    switch serviceName {
    case iamServer:
        initIamOperation(c)
    case obsServer:
        initObsOperation(c)
    }
}

func (c *Command) execute(cliContext *Context, regionValue *meta.UserParamValue) {
    cliRequest, err := cliContext.constructCLIRequest(regionValue)
    if err != nil {
        util.Errorln(err)
        return
    }

    if c.HandleBeforeRequest != nil {
        err = c.HandleBeforeRequest(cliContext, &cliRequest)
        if err != nil {
            util.UseError.Errorln(err)
            return
        }
    }

    response, err := restInvoke(&cliRequest, &(cliContext.debugRequest), cliContext.profile, cliContext.Write)
    if err != nil {
        util.CliLogErrorAndErrorln(err)
        return
    }
    if response == nil {
        return
    }
    waitOpera := c.definition.Wait
    if waitOpera != nil && util.IsSuccess(response.StatusCode) {
        waitCtx, err := buildWaitContext(cliContext, response)
        if err != nil {
            fmt.Println(util.CliError.FormatError(err), " Check command status by job ID.")
            processResponse(response, cliContext)
            return
        }

        waitCtx.WaitOpera = waitOpera
        waitCtx.WaitRequest.Host = cliRequest.Host
        waitCtx.doWait(cliContext.Write)
        if waitCtx.Response != nil {
            _ = response.Body.Close()
            processResponse(waitCtx.Response, cliContext)
            return
        }
    }

    processResponse(response, cliContext)
}

func sliceColumnPrint(services []string) error {
    maxElemLen := getSliceElemMaxLen(services) + 2
    row, cols := getPrintRowAndCol(len(services), maxElemLen)
    if row == -1 && cols == -1 {
        return fmt.Errorf("failed to obtain terminal width, or the terminal width is too small")
    }

    result := make([][]string, row)
    for i := range result {
        result[i] = make([]string, cols)
    }
    k := 0
    for i := 0; i < cols; i++ {
        for j := 0; j < row; j++ {
            if k >= len(services) {
                break
            }
            result[j][i] = appendStrip(services[k], maxElemLen-len(services[k]))
            k++
        }
    }

    for i := 0; i < row; i++ {
        var rowString string
        for j := 0; j < cols; j++ {
            rowString += result[i][j]
        }
        util.Noteln(rowString)
    }
    return nil
}

func getPrintRowAndCol(paramLen, maxElemLen int) (int, int) {
    if maxElemLen == 0 {
        return -1, -1
    }
    wide, err := util.GetTermBoxWide()
    if err != nil {
        return -1, -1
    }
    cols := wide / maxElemLen
    if cols == 0 {
        return -1, -1
    }
    row := paramLen / cols
    if paramLen%cols != 0 {
        row++
    }
    return row, cols
}

func appendStrip(v string, i int) string {
    v = util.SpaceStr + v
    for k := 0; k < i-2; k++ {
        v += util.OneSpaceStr
    }
    return v
}

func getSliceElemMaxLen(services []string) (maxLen int) {
    for _, service := range services {
        if len(service) > maxLen {
            maxLen = len(service)
        }
    }
    return
}

func removeDupService(params []meta.ServiceDefinition) (result []string) {
    paramMap := map[string]struct{}{}
    for _, param := range params {
        if param.Service.Text == util.NullString {
            continue
        }
        if _, ok := paramMap[param.Service.Text]; !ok {
            paramMap[param.Service.Text] = struct{}{}
            result = append(result, param.Service.Text)
        }
    }
    return result
}

func removeDupServiceSuggest(params []meta.ServiceDefinition) (result []prompt.Suggest) {
    paramMap := map[string]struct{}{}
    for _, param := range params {
        if param.Service.Text == util.NullString {
            continue
        }
        if _, ok := paramMap[param.Service.Text]; !ok {
            paramMap[param.Service.Text] = struct{}{}
            result = append(result, param.Service)
        }
    }
    return result
}
