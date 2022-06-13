// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
    "bytes"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "sort"
    "strconv"
    "strings"
)

func optionHelp(write io.Writer, flag bool) {
    params := commonOptionsForHelp
    splitTag := util.Tabs
    if flag {
        util.WritePrint(write, "%s\n", util.GetMessage(util.MSG_OPTIONS_TIP))
        params = OptionsLibForHelp
        splitTag = util.NewlineSeparator
    } else {
        util.WritePrint(write, "%s\n", util.GetMessage(util.MSG_COMMON_OPTIONS_TIP))
    }
    reservedParamOptions := config.GetSysParamDescTip()
    for index := 0; index < len(params); index++ {
        param := params[index]
        if isNoValueParam(util.ParamPrefix + param) {
            util.WritePrint(write, "%s%s%s"+splitTag, util.SpaceStr, util.ParamPrefix, param)
        } else if param == config.SkipSecureVerify {
            util.WritePrint(write, "  --%v"+splitTag, param)
        } else {
            util.WritePrint(write, "  --%v"+splitTag, param)
        }
        if val, ok := reservedParamOptions[param]; ok {
            util.WritePrint(write, "%s%s\n", util.FourSpaceStr, val)
        } else {
            util.WritePrint(write, "%s%s\n", util.FourSpaceStr, param)
        }
    }
}

func serviceSupport(context *Context) {
    util.WritePrint(context.Write, "%s\n", util.GetMessage(util.MSG_AVAILABLE_SERVICES_TIP))
    // 校验入参中的timeout参数是否合法,并根据入参给timeout赋值
    if err := checkTimeoutParams(context); err != nil {
        util.Errorln(err.Error())
        return
    }
    serviceDefinitionList, err := getAllServices(context.command.isAutoComplete)
    if err != nil {
        util.Errorln(err.Error())
        return
    }
    services := removeDupService(serviceDefinitionList)
    sort.Strings(services)
    if err = sliceColumnPrint(services); err != nil {
        for index := 0; index < len(services); index++ {
            util.WritePrint(context.Write, "%s%s\n", util.SpaceStr, services[index])
        }
    }
}

// 系统级帮助信息
func SystemHelp(context *Context) {
    config.ShowCliInfo(context.Write)
    if !context.command.isHelp {
        if config.IsG42Environment() {
            printG42Logo(context.Write)
        } else {
            printCLILogo(context.Write)
        }
    }
    tip := util.GetMessage(util.MSG_USAGE_TIP)
    command := util.SpaceStr + util.CliShortName + " [options] <service> <operation> [--param1=paramValue1 --param2=paramValue2  ...]"
    simple := util.GetMessage(util.MSG_SIMPLE_TIP)
    simpleDetail := util.SpaceStr + util.CliShortName + " ECS NovaListServers --cli-region=xxx"
    util.WritePrint(context.Write, "%s\n%s\n\n%s\n%s\n\n", tip, command, simple, simpleDetail)
    sysCommands := getSysCommandByEnv()
    if context.command.isHelp {
        optionHelp(context.Write, context.command.isHelp)
        util.WritePrint(context.Write, "\n%s\n", util.GetMessage(util.MSG_SYSTEM_COMMAND_TIP))
        util.NoteWrite(context.Write, util.SpaceStr+strings.Join(sysCommands, util.NewlineSeparator+util.SpaceStr)+util.NewlineSeparator)
        serviceSupport(context)
    } else {
        util.WritePrint(context.Write, "%s\n", util.GetMessage(util.MSG_SYSTEM_COMMAND_TIP))
        util.NoteWrite(context.Write, util.SpaceStr+strings.Join(sysCommands, util.OneSpaceStr+util.VerticalLine+util.OneSpaceStr)+util.NewlineSeparator)
        optionHelp(context.Write, context.command.isHelp)
        util.WritePrint(context.Write, "%s", util.NewlineSeparator)
        serviceSupport(context)
        util.WritePrint(context.Write, "%s", util.NewlineSeparator)
        util.WarnWrite(context.Write, util.GetMessageWithOneParam(util.MSG_CONFIGURE_INIT_FIRST_TIP, util.CliShortName))
        util.WritePrint(context.Write, "%s", util.NewlineSeparator)
        util.WarnWrite(context.Write, util.GetMessageWithThreeParam(util.MSG_HCLOUD_HELP_TIP, util.CliShortName, util.CliName, util.CliShortName))
    }
    util.WarnWrite(context.Write, fmt.Sprintf("\n%s\n", util.GetMessageWithOneParam(util.MSG_GET_MORE_INFORMATION_TIP, supportHomeUrl)))
}

func getSysCommandByEnv() []string {
    if !config.IsInternational() {
        return systemCommand
    }
    // 若是国际化环境,不提示template命令
    var internalSysCommands []string
    for _, sysCommand := range systemCommand {
        if sysCommand != templateOperate {
            internalSysCommands = append(internalSysCommands, sysCommand)
        }
    }
    return internalSysCommands
}

func printCLILogo(write io.Writer) {
    util.WritePrint(write, "%s\n", " _   __             ___ _    _____")
    util.WritePrint(write, "%s\n", "| | / / ___   ___  / __| |  |_ _ _|")
    util.WritePrint(write, "%s\n", "| |/ / / _ \\ / _ \\| /  | |    | |")
    util.WritePrint(write, "%s\n", "| |\\ \\( (_) | (_) ) \\__| |__ _|_|_")
    util.WritePrint(write, "%s\n\n", "|_| \\_\\\\___/ \\___/ \\___|____|_____|")
    util.WritePrint(write, "%s\n\n", "Welcome to KooCLI!")
}

func printG42Logo(write io.Writer) {
    util.WritePrint(write, "%s\n", "  ____ _  _  ____   ____ _                 _    ____ _     ___ ")
    util.WritePrint(write, "%s\n", " / ___| || ||___ \\ / ___| | ___  _   _  __| |  / ___| |   |_ _|")
    util.WritePrint(write, "%s\n", "| |  _| || |_ __) | |   | |/ _ \\| | | |/ _` | | |   | |    | |")
    util.WritePrint(write, "%s\n", "| |_| |__   _/ __/| |___| | (_) | |_| | (_| | | |___| |___ | |")
    util.WritePrint(write, "%s\n\n", " \\____|  |_||_____|\\____|_|\\___/ \\__,_|\\__,_|  \\____|_____|___|")
    util.WritePrint(write, "%s\n\n", "Welcome to G42Cloud CLI!")

}

func getUsage(param *meta.InnerParam, serviceCategory, symbol string) string {
    usageArr := strings.Split(strings.Trim(param.Usage, util.NewlineSeparator), util.NewlineSeparator)
    var usage bytes.Buffer
    var buffer bytes.Buffer
    for index, desc := range usageArr {
        buffer.Reset()
        desc = strings.TrimSpace(desc)
        if desc == util.NullString || desc == ">" {
            continue
        }
        if index == 0 {
            buffer.WriteString(desc)
            if !strings.HasSuffix(desc, symbol) {
                buffer.WriteString(symbol)
            }
            buffer.WriteString(additionalInfoForUsage(param))
        } else {
            buffer.WriteString(util.FourSpaceStr)
            buffer.WriteString(desc)
        }
        usage.WriteString(buffer.String())
        if index < len(usageArr)-1 {
            usage.WriteString(util.NewlineSeparator)
        }
    }
    paramUsage := usage.String()
    if isNeedChangeDescription(param, serviceCategory) {
        if paramUsage != util.NullString && !strings.HasSuffix(paramUsage, symbol) {
            paramUsage += symbol
        }
        paramUsage += getRegionOrProjectUsage(config.SystemProjectIdWithCli)
    }
    return paramUsage
}

// 给参数的描述信息添加附加信息:以 [ax|bx|cx] 格式列举参数的枚举取值;当参数名称中有[N]或{*}时,提示参数的输入格式
func additionalInfoForUsage(param *meta.InnerParam) string {
    message := util.NullString
    if len(param.EnumValue) > 0 {
        message += util.LeftBracket
        for index, enum := range param.EnumValue {
            enum, err := util.InterfaceToString(param.ParamName, enum)
            if err != nil {
                continue
            }
            message += enum
            if index < len(param.EnumValue)-1 {
                message += util.VerticalLine
            }
        }
        message += util.RightBracket
    }
    if strings.Contains(param.ParamName, util.ParamObject) || strings.Contains(param.ParamName, util.ParamArray) {
        formatStr := util.NullString
        splits := strings.Split(param.ParamName, util.Separator)
        objectIndex := 1
        for index, split := range splits {
            if split == util.ParamObject {
                formatStr += "key" + strconv.Itoa(objectIndex)
                objectIndex++
            } else if split == util.ParamArray {
                formatStr += "1"
            } else {
                formatStr += split
            }
            if index < len(splits)-1 {
                formatStr += util.Separator
            }
        }
        if message != util.NullString {
            return message + util.OneSpaceStr + util.GetMessageWithOneParam(util.MSG_PARAM_OBJECT_FORMAT_TIP, formatStr)
        }
        return util.GetMessageWithOneParam(util.MSG_PARAM_OBJECT_FORMAT_TIP, formatStr)
    }
    return message
}

func getRequired(param *meta.InnerParam) (paramValue string) {
    if param.Required {
        paramValue = "required"
    } else {
        paramValue = "optional"
    }

    return paramValue
}

func getRegionOrProjectUsage(name string) string {
    if name == config.SystemProjectIdWithCli {
        return util.GetMessage(util.MSG_PROJECT_ID_TIP)
    }
    return util.GetMessage(util.MSG_REGION_ID_TIP)
}

func isHiddenParam(name string) bool {
    return util.IsElemInSliceIgnoreCase(name, hiddenParams)
}

// 当operation无效时给出关联性的提示
func AssociationService(write io.Writer, command *Command, operations *meta.OperationList) {
    if operations == nil || operations.ApiList == nil || len(operations.ApiList) == 0 {
        return
    }
    split := strings.Split(command.operation, util.RefSeparator)
    var serviceParamSlice []string
    for apiName, opeDef := range operations.ApiList {
        if !strings.Contains(apiName, strings.ToLower(split[0])) {
            continue
        }
        if !command.isMultiple {
            serviceParamSlice = append(serviceParamSlice, opeDef.Name)
            continue
        }
        if len(opeDef.Versions) <= 1 {
            serviceParamSlice = append(serviceParamSlice, opeDef.Name)
        } else {
            for _, version := range opeDef.Versions {
                serviceParamSlice = append(serviceParamSlice, combApiAndVersion(opeDef.Name, version))
            }
        }

    }
    if len(serviceParamSlice) > 0 {
        fmt.Printf("%s\n\n", util.GetMessage(util.MSG_ASSOCIATION_OPERATIONS_TIP))
        sort.Strings(serviceParamSlice)
        err := sliceColumnPrint(serviceParamSlice)
        if err != nil {
            for _, serviceParam := range serviceParamSlice {
                util.NoteWrite(write, util.SpaceStr+serviceParam)
            }
        }
        util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithTwoParam(util.MSG_OPERATION_HELP_TIP, util.CliShortName, command.service)))
        return
    }
    util.Warnln(util.GetMessageWithTwoParam(util.MSG_SERVICE_HELP_TIP, util.CliShortName, command.service))
}

type ParamSlice []meta.InnerParam

// 返回长度值
func (p ParamSlice) Len() int {
    return len(p)
}

// 重写交换方法
func (p ParamSlice) Swap(i, j int) {
    p[i], p[j] = p[j], p[i]
}

// 重写排序方法
func (p ParamSlice) Less(i, j int) bool {
    if p[i].Required && p[j].Required {
        return p[i].ParamName < p[j].ParamName
    }

    if p[i].Required {
        return true
    }

    if p[j].Required {
        return false
    }

    return p[i].ParamName < p[j].ParamName
}

type UserParamSlice []string

// 返回长度值
func (u UserParamSlice) Len() int {
    return len(u)
}

// 重写交换方法
func (u UserParamSlice) Swap(i, j int) {
    u[i], u[j] = u[j], u[i]
}

// 重写排序方法
func (u UserParamSlice) Less(i, j int) bool {
    iParamKey, _ := getParamDetail(u[i])
    jParamKey, _ := getParamDetail(u[j])
    iList := strings.Split(iParamKey, util.Separator)
    jList := strings.Split(jParamKey, util.Separator)
    length := getMinValue(len(iList), len(jList))
    for k := 0; k < length; k++ {
        iValue, err := strconv.Atoi(iList[k])
        if err != nil || iValue < 0 {
            if iList[k] == jList[k] {
                continue
            } else {
                return iList[k] < jList[k]
            }
        }
        jValue, err := strconv.Atoi(jList[k])
        if err != nil || jValue < 0 {
            if iList[k] == jList[k] {
                continue
            } else {
                return iList[k] < jList[k]
            }
        }

        if iValue == jValue {
            continue
        } else {
            return iValue < jValue
        }
    }

    return len(iList) < len(jList)
}

func getMinValue(a, b int) int {
    if a < b {
        return a
    }
    return b
}

// 输出meta命令的帮助信息
func metaCmdHelp(write io.Writer) {
    config.ShowCliInfo(write)
    completeTip := util.GetMessage(util.MSG_META_USAGE_TIP)
    completeCommand := util.CliShortName + " meta <operation>"
    fmt.Fprint(write, config.FormatPrint(config.FormatWithOperations, completeTip, completeCommand, config.AvailableOperation))
    for _, command := range config.MetaCmd {
        util.NoteWrite(write, util.SpaceStr+command)
    }
}

// meta命令级帮助信息
func metaOperationHelp(operation string, write io.Writer) {
    config.ShowCliInfo(write)
    util.WritePrint(write, "%s%s\n", config.Description, config.Colon)
    if operationFunc, ok := metaOperationHelpMap[operation]; ok {
        operationFunc(write)
        return
    }
}

// 打印meta clear命令的帮助信息
func metaClearHelp(write io.Writer) {
    metaClearTip := util.GetMessage(util.MSG_META_CLEAR_USAGE_TIP)
    metaClearCommand := util.CliShortName + " meta clear"
    fmt.Fprint(write, config.FormatPrintWithOutParam(metaClearTip, metaClearCommand))
}

// 打印meta download命令的帮助信息
func metaDownloadHelp(write io.Writer) {
    metaDownloadTip := util.GetMessage(util.MSG_META_DOWNLOAD_USAGE_TIP)
    metaDownloadCommand := util.CliShortName + " meta download [--cli-profile=profileName --cli-skip-secure-verify=false]"
    fmt.Fprint(write, config.FormatPrint(config.FormatWithParams, metaDownloadTip, metaDownloadCommand, config.Params))
    reservedParamOptions := config.GetSysParamDescTip()
    for _, param := range config.MetaDownloadParams {
        if standardParamWithCli, ok := config.ReservedParamLib[param]; ok {
            param = standardParamWithCli
        }
        config.PrintCliParamTipWhenHelp(write, param, reservedParamOptions)
    }
}

// 最新版本的API不带 version 标志,旧的API带上version标志 例如 createInstance 有三个版本
// 最新的为 createInstance， 旧版本分别为createInstanceV2, createInstanceV1
func getApiDefinition(apiDefMap map[string]interface{}) (*meta.ApiDefinition, error) {
    if isOpenApiV3(apiDefMap) {
        return parseAndReturnApiDefinitionV3(apiDefMap)
    }

    return parseAndReturnApiDefinitionV2(apiDefMap)
}

// 校验反序列化的apiDefinition数据是否可用
func apiDefinitionValid(fileCache *meta.FileCache) bool {
    if fileCache.IsExpired() {
        return false
    }
    return fileCache.Data.(*meta.ApiDefinition).CLIVersion >= util.NullString
}

// 根据接口名，语言拼接本地yaml文件的文件名
func getYamlName(operation []string, isMultiple, offlineFlag bool) (string, error) {
    if isMultiple {
        if len(operation) < MultiOperStandardLen {
            // 如果服务是多版本服务，则接口调用时必须传入版本信息
            return util.NullString, util.UseError.FormatError(util.GetMessage(util.MSG_NO_API_VERSION_ERROR))
        }
        // 只有"多版本服务"的文件名才需要拼接版本号；若给"非多版本服务"拼接了版本号,反而无法拿到对应文件
        // 入参的版本中可能存在“：”, 不能把“：”作为文件名的一部分，所以将版本信息的“：”全部替换为“@”
        if offlineFlag {
            return fmt.Sprintf("%s_%s_origin_%s.yaml", operation[0], strings.ReplaceAll(operation[1], config.Colon, atSign), getLangFormHeaderLang()), nil
        }
        return fmt.Sprintf("%s_%s_%s.yaml", operation[0], strings.ReplaceAll(operation[1], config.Colon, atSign), getLangFormHeaderLang()), nil
    }
    if offlineFlag {
        return fmt.Sprintf("%s_origin_%s.yaml", operation[0], getLangFormHeaderLang()), nil
    }
    return fmt.Sprintf("%s_%s.yaml", operation[0], getLangFormHeaderLang()), nil
}

func getLangFormHeaderLang() string {
    if util.RequestHeaderLang == util.RequestHeaderEn {
        return util.LangEn
    }
    return util.LangCn
}

func isOpenApiV3(resultMap map[string]interface{}) bool {
    if version, ok := resultMap[versionOperate].(string); ok && strings.Split(version, util.Separator)[0] == openApiV3 {
        return true
    }
    return false
}

func (c *Command) printHelpInfo(write io.Writer) {
    service := c.service
    if len(service) == 0 {
        config.ShowCliInfo(write)
        return
    }
    if len(c.operation) == 0 {
        // service帮助信息
        config.ShowCliInfo(write)
        printServiceUsage(service, write)
        printServiceInfo(service, write)
        err := printServiceOperations(c, write)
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
}
