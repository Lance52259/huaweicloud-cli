/*
Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
*/
package cli

import (
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net/http"
    "sort"
    "strings"
)

type Command struct {
    commandType CmdType             // 命令类型 系统命令 业务命令
    service     string              // 服务名称
    isMultiple  bool                // 服务是否是多版本
    operation   string              // 具体操作
    definition  *meta.ApiDefinition // 命令模板
    defFile     string              // 定义模板文件
    isHelp      bool                // 是否是 帮助命令

    // Event Handles
    HandleBeforeRequest func(*Context, *meta.CLIRequest) error // Invoke after Context parsed, and before RESTful invoking
    HandleAfterRequest  func(string, *http.Response, *Context) error
}

func printServiceUsage(service string) {
    fmt.Println("Usage:")
    fmt.Println(config.SpaceStr+hCloud, service, "<operation> --param1=value1 --param2=value2 ...")
    fmt.Println()
}

func printServiceInfo(service string) {
    fmt.Println("Service:")
    Service := config.SpaceStr + service + util.NewlineSeparator
    fmt.Println(Service)
}

func printServiceOperations(service string) error {

    fmt.Println("Available Operations:")
    operations, _, err := getServiceOperations(service)
    if err != nil {
        return err
    }

    serviceParamSlice := getParamMessage(operations)
    err = sliceColumnPrint(serviceParamSlice)
    if err != nil {
        for _, serviceParam := range serviceParamSlice {
            util.Noteln(config.SpaceStr + serviceParam)
        }
    }

    fmt.Println()
    util.Warnln(util.GetMessageWithOneParam(util.MSG_OPERATION_HELP_TIP, config.Language, service))
    return nil
}

func getParamMessage(operations *meta.OperationList) (serviceParamSlice []string) {

    for apiName, versionList := range operations.ApiList {
        if len(versionList) > 1 && operations.IsMultiple {
            for _, version := range versionList {
                if version != config.NullString {
                    serviceParamSlice = append(serviceParamSlice, apiName+refSeparator+version)
                    continue
                }
                serviceParamSlice = append(serviceParamSlice, apiName)
            }
            continue
        }
        serviceParamSlice = append(serviceParamSlice, apiName)
    }

    sort.Strings(serviceParamSlice)

    return
}

func printOperationDescription(description string) {
    fmt.Println(config.Description + config.Colon)
    description = strings.Trim(description, config.OneSpaceStr)
    description = strings.Trim(description, util.NewlineSeparator)
    descriptionArr := strings.Split(description, util.NewlineSeparator)
    length := len(descriptionArr)
    for i := 0; i < length; i++ {
        fmt.Println(config.SpaceStr + descriptionArr[i])
    }

    fmt.Println()
}

func printOperationMethod(method string) {
    fmt.Println(config.Method + config.Colon)
    method = strings.Trim(method, config.OneSpaceStr)
    method = strings.Trim(method, util.NewlineSeparator)
    fmt.Println(config.SpaceStr + method)
    fmt.Println()
}

func printOperationParams(service string, paramsLib []meta.InnerParam) {

    var params []string
    // region is default param
    paramInfo := regionHelpStr + getRegionOrProjectUsage(config.Region)
    params = append(params, paramInfo)

    sort.Sort(ParamSlice(paramsLib))
    printHiddenParams := hiddenParams
    if util.IsContainParam(service, denyAkSkService) {
        printHiddenParams = denyAkSkHiddenParams
    }
    // get params
    for index := 0; index < len(paramsLib); index++ {

        param := paramsLib[index]

        // 若为不需要用户输入的参数，则help命令不显示该参数
        if util.IsContainParam(param.ParamName, printHiddenParams) {
            continue
        }

        paramInfo = fmt.Sprintf("--%s\n    %s    %s    %s", param.Alias, getRequired(&param), param.ParamType, getUsage(&param))
        params = append(params, paramInfo)
    }

    if len(params) != 0 {
        fmt.Println(config.Params + config.Colon)
    }

    for i := 0; i < len(params); i++ {
        fmt.Println(config.SpaceStr + params[i])
    }
}

func (c *Command) help(serviceCmd []string) {
    // 上报用户信息
    defer SendHelpReportInfo(c.operation, serviceCmd)
    service := c.service
    operation := c.operation

    if len(service) == 0 {
        config.ShowCliInfo()
        return
    }

    if len(operation) == 0 {
        // service help
        config.ShowCliInfo()
        printServiceUsage(service)
        printServiceInfo(service)
        err := printServiceOperations(service)
        if err != nil {
            fmt.Println()
            util.Errorln(err)
        }
    } else {
        // operation help
        config.ShowCliInfo()
        printServiceInfo(service)
        printOperationDescription(c.definition.Description)
        printOperationMethod(c.definition.Request.Method)
        printOperationParams(service, c.definition.Params)
    }
}

// do special operation according to service
func (c *Command) setServiceCustomOperation() {
    serviceName := strings.ToLower(c.service)
    switch serviceName {
    case iamServer:
        initIamOperation(c)
    case obsServer:
        initObsOperation(c)
    }
}

func (c *Command) processCustomInfo() error {

    customDefFile := getDefFileName(c.service, c.operation)
    customInfo, err := getProductCustom(customDefFile)
    if err == nil {
        return replaceCustomInfo(customInfo, c)
    }

    return nil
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
            util.Errorln(err)
            return
        }
    }

    response, err := restInvoke(&cliRequest)
    if err != nil {
        util.Errorln(err)
        return
    }

    /* check wait */
    waitOpera := c.definition.Wait
    if waitOpera != nil && isSuccess(response.StatusCode) {
        waitCtx, err := buildWaitContext(cliContext, response)
        if err != nil {
            fmt.Println(err, " please check the command status by job id")
            processResponse(response, cliContext)
            return
        }

        waitCtx.WaitOpera = waitOpera
        waitCtx.WaitRequest.Host = cliRequest.Host
        waitCtx.doWait()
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
    wide := util.GetTermBoxWide()
    if wide == -1 {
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
    v = config.SpaceStr + v
    for k := 0; k < i-2; k++ {
        v += config.OneSpaceStr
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
