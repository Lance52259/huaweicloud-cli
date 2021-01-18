// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "net/http"
    "sort"
    "strings"
)

type Command struct {
    commandType       CmdType             // 命令类型 系统命令 业务命令
    service           string              // 服务名称
    isMultiple        bool                // 服务是否是多版本
    operation         string              // 具体操作
    hasProjectIdParam bool                // 接口的project_id参数是否位于path位置
    definition        *meta.ApiDefinition // 命令模板
    isHelp            bool                // 是否是 帮助命令
    isAutoComplete bool                   // 是否是 自动补全
    operationMap   map[string][]string    // 目标接口的region和版本信息

    // context解析后接口调用前调用
    HandleBeforeRequest func(*Context, *meta.CLIRequest) error
    // 接口调用后调用
    HandleAfterRequest func(string, *http.Response, *Context) error
}

func printServiceUsage(service string, write io.Writer) {
    fmt.Fprintf(write, "%s\n  %s %s%s\n\n", config.Usage, hCloud, service, " <operation> --param1=value1 --param2=value2 ...")
}

func printServiceInfo(service string, write io.Writer) {
    fmt.Fprintf(write, "%s\n  %s\n\n", "Service:", service)
}

func printServiceOperations(service string, write io.Writer) error {
    fmt.Fprintf(write, "%s\n", "Available Operations:")
    operations, _, err := getServiceOperations(service)
    if err != nil {
        return err
    }

    serviceParamSlice := getParamMessage(operations)
    err = sliceColumnPrint(serviceParamSlice)
    if err != nil {
        for _, serviceParam := range serviceParamSlice {
            util.NoteWrite(write, util.SpaceStr+serviceParam)
        }
    }

    fmt.Println()
    util.WarnWrite(write, util.GetMessageWithOneParam(util.MSG_OPERATION_HELP_TIP, service))
    return nil
}

func getParamMessage(operations *meta.OperationList) []string {
    var serviceApiList []string
    if !operations.IsMultiple {
        for apiName := range operations.ApiList {
            serviceApiList = append(serviceApiList, apiName)
        }
        sort.Strings(serviceApiList)
        return serviceApiList
    }
    var apiVersionList []string
    for apiName, versionList := range operations.ApiList {
        apiVersionList = getApiVersionList(versionList, apiVersionList)
        if len(apiVersionList) <= 1 {
            serviceApiList = append(serviceApiList, apiName)
        } else {
            for _, version := range apiVersionList {
                targetApiNameAndVersion := spliceApiNameAndVersion(apiName, version)
                serviceApiList = append(serviceApiList, targetApiNameAndVersion)
            }
        }
        apiVersionList = apiVersionList[0:0]
    }
    sort.Strings(serviceApiList)
    return serviceApiList
}

// 获取api的所有version信息列表
func getApiVersionList(apiList map[string][]string, apiVersionList []string) []string {
    for _, versionList := range apiList {
        for _, version := range versionList {
            if !util.IsElemInSlice(version, apiVersionList) {
                apiVersionList = append(apiVersionList, version)
            }
        }
    }
    sort.Strings(apiVersionList)
    return apiVersionList
}

func printOperationDescription(description string, write io.Writer) {
    fmt.Fprintf(write, "%s%s\n", config.Description, config.Colon)
    description = strings.Trim(description, util.OneSpaceStr)
    description = strings.Trim(description, util.NewlineSeparator)
    descriptionArr := strings.Split(description, util.NewlineSeparator)
    length := len(descriptionArr)
    for i := 0; i < length; i++ {
        fmt.Fprintf(write, "%s%s\n", util.SpaceStr, descriptionArr[i])
    }

    fmt.Println()
}

func printOperationMethod(method string, write io.Writer) {
    fmt.Fprintf(write, "%s%s\n", config.Method, config.Colon)
    method = strings.Trim(method, util.OneSpaceStr)
    method = strings.Trim(method, util.NewlineSeparator)
    fmt.Fprintf(write, "%s%s\n\n", util.SpaceStr, method)
}

func printOperationParams(service string, paramsLib []meta.InnerParam, write io.Writer) {
    var params []string
    paramInfo := regionHelpStr + getRegionOrProjectUsage(config.Region)
    params = append(params, paramInfo)

    sort.Sort(ParamSlice(paramsLib))
    printHiddenParams := hiddenParams
    if util.IsContainParam(service, denyAkSkService) {
        printHiddenParams = denyAkSkHiddenParams
    }
    for index := 0; index < len(paramsLib); index++ {

        param := paramsLib[index]

        // 若为不需要用户输入的参数，则help命令不显示该参数
        if util.IsContainParam(param.ParamName, printHiddenParams) {
            continue
        }

        paramInfo = fmt.Sprintf("--%s\n    %s    %s    %s", param.ParamName, getRequired(&param), param.ParamType, getUsage(&param))
        params = append(params, paramInfo)
    }

    if len(params) != 0 {
        fmt.Fprintf(write, "%s%s\n", config.Params, config.Colon)
    }

    for i := 0; i < len(params); i++ {
        fmt.Fprintf(write, "%s%s\n", util.SpaceStr, params[i])
    }
}

func (c *Command) help(serviceCmd []string, write io.Writer) {
    // 上报用户信息
    wg.Add(1)
    go SendHelpReportInfo(c.operation, serviceCmd)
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
        err := printServiceOperations(service, write)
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
        printOperationParams(service, c.definition.Params, write)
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

func (c *Command) execute(cliContext *Context) {
    cliRequest, err := cliContext.constructCLIRequest()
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

    response, err := restInvoke(&cliRequest, cliContext.profile, cliContext.Write)
    if err != nil {
        util.CliLogErrorAndErrorln(err)
        return
    }
    if response == nil {
        return
    }
    waitOpera := c.definition.Wait
    if waitOpera != nil && isSuccess(response.StatusCode) {
        waitCtx, err := buildWaitContext(cliContext, response)
        if err != nil {
            fmt.Println(util.CliError.FomatError(err), " please check the command status by job id")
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
        return fmt.Errorf("sliceColumnPrint failed")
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

func removeDuplicateParams(params []string) (result []string) {
    paramMap := map[string]struct{}{}
    for _, param := range params {
        if _, ok := paramMap[param]; !ok {
            paramMap[param] = struct{}{}
            result = append(result, param)
        }
    }
    return result
}
