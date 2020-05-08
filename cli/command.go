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
        commandType CmdType             /* 命令类型 系统命令 业务命令 */
        service     string              /* 服务名称 */
        operation   string              /* 具体操作 */
        definition  *meta.ApiDefinition /* 命令模板 */
        defFile     string              /* 定义模板文件 */
        isHelp      bool                /* 是否是 帮助命令 */

        // Event Handles
        HandleBeforeRequest func(*Context, *meta.CLIRequest) // Invoke after Context parsed, and before RESTful invoking
        HandleAfterRequest  func(*http.Response, *Context)
}

func printServiceUsage(service string) {
        fmt.Println("Usage:")
        fmt.Println(config.SpaceStr+"hcloud", service, "<operation> --param1=value1 --param2=value2 ...")
        fmt.Println()
}

func printServiceInfo(service string) {
        fmt.Println("Service:")
        Service := config.SpaceStr + service + "\n"
        fmt.Println(Service)
}

func printServiceOperations(service string) {

        fmt.Println("Available Operations:")
        operations, _, err := getServiceOperations(service)
        if nil != err {
                fmt.Println()
                fmt.Println(err)
                return
        }

        for index := 0; index < len(operations); index++ {
                fmt.Println(config.SpaceStr + operations[index])
        }

        fmt.Println()
        fmt.Println(util.GetMessage1(util.MSG_OPERATION_HELP_TIP,config.Language,service))
}

func printOperationDescription(description string) {
        fmt.Println(config.DESCRIPTION + ":")
        description = strings.Trim(description, " ")
        description = strings.Trim(description, "\n")
        descriptionArr := strings.Split(description, "\n")
        length := len(descriptionArr)
        for i := 0; i < length; i++ {
                fmt.Println(config.SpaceStr + descriptionArr[i])
        }

        fmt.Println()
}

func printOperationParams(paramsLib []meta.InnerParam) {

        var params []string

        /* region is default param */
        fourSpace := config.SpaceStr + config.SpaceStr
        defaultParamName := "region"
        paramInfo := config.ParamPrefix + defaultParamName + "\n" + fourSpace + "required" + fourSpace + "string" + fourSpace + getRegionOrProjectUsage(defaultParamName)
        params = append(params, paramInfo)

        sort.Sort(ParamSlice(paramsLib))

        /* get params */
        for index := 0; index < len(paramsLib); index++ {

                param := paramsLib[index]

                /* 若为不需要用户输入的参数，则help命令不显示该参数 */
                if isHiddenParam(param.ParamName) {
                        continue
                }

                paramInfo = config.ParamPrefix + param.Alias + "\n"
                paramInfo += fourSpace + getRequired(&param) + fourSpace + param.ParamType + fourSpace + getUsage(&param)
                params = append(params, paramInfo)
        }

        if 0 != len(params) {
                fmt.Println(config.PARAMS + ":")
        }

        for i := 0; i < len(params); i++ {
                fmt.Println(config.SpaceStr + params[i])
        }
}

func (c *Command) help() {

        service := c.service
        operation := c.operation

        if 0 == len(service) {
                config.ShowCliInfo()
                return
        }

        if 0 == len(operation) {
                /* service help */
                config.ShowCliInfo()
                printServiceUsage(service)
                printServiceInfo(service)
                printServiceOperations(service)
        } else {
                /* operation help */
                config.ShowCliInfo()
                printServiceInfo(service)
                printOperationDescription(c.definition.Description)
                printOperationParams(c.definition.Params)
        }
}

/*
 do special operation according to service
*/

func (c *Command) setServiceCustomOperation() {

        switch c.service {
        case IAM_SERVER:
                initIamOperation(c)
        case OBS_SERVER:
                initObsOperation(c)
        }
}

func (c *Command) processCustomInfo() error {

        customDefFile := getDefFileName(c.service, c.operation)
        customInfo, err := getProductCustom(customDefFile)
        if nil == err {
                return replaceCustomInfo(customInfo, c)
        }

        return nil
}

func (c *Command) execute(cliContext *Context) {

        cliRequest, err := cliContext.constructCLIRequest()
        if nil != err {
                fmt.Println(err)
                return
        }

        if nil != c.HandleBeforeRequest {
                c.HandleBeforeRequest(cliContext, &cliRequest)
        }

        response, err := restInvoke(&cliRequest)
        if err != nil {
                fmt.Println(err)
                return
        }

        /* check wait */
        waitOpera := c.definition.Wait
        if nil != waitOpera && isSuccess(response.StatusCode) {
                waitCtx, err := buildWaitContext(cliContext, response)
                if nil != err {
                        fmt.Println(err, " please check the command status by job id")
                        processResponse(response, cliContext)
                        return
                }

                waitCtx.WaitOpera = waitOpera
                waitCtx.WaitRequest.Host = cliRequest.Host
                waitCtx.doWait()
                if nil != waitCtx.Response {
                        _ = response.Body.Close()
                        processResponse(waitCtx.Response, cliContext)
                        return
                }
        }

        processResponse(response, cliContext)
}
