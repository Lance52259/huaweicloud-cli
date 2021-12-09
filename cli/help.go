// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "bytes"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "net/http"
    "path/filepath"
    "sort"
    "strconv"
    "strings"
    "time"
)

const groupsStr = "groups"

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
            printTip(util.FourSpaceStr, val, write)
        } else {
            util.WritePrint(write, "%s%s\n", util.FourSpaceStr, param)
        }
    }
}

func printTip(str, messageTip string, write io.Writer) {
    util.WritePrint(write, "%s%s\n", str, messageTip)
}

func serviceSupport(context *Context) {
    util.WritePrint(context.Write, "%s\n", util.GetMessage(util.MSG_AVAILABLE_SERVICES_TIP))
    // 校验入参中的timeout参数是否合法,并根据入参给timeout赋值
    if err := checkTimeoutParams(context); err != nil {
        util.Errorln(err.Error())
        return
    }
    serviceDefinitionList, _, err := getAllService(false)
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
        printCLILogo(context.Write)
    }
    tip := util.GetMessage(util.MSG_USAGE_TIP)
    command := util.SpaceStr + "hcloud [options] <service> <operation> [--param1=paramValue1 --param2=paramValue2  ...]"
    simple := util.GetMessage(util.MSG_SIMPLE_TIP)
    simpleDetail := util.SpaceStr + "hcloud Anti-DDoS ListDDosStatus --cli-region=xxx"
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
        util.WarnWrite(context.Write, util.GetMessage(util.MSG_CONFIGURE_INIT_FIRST_TIP))
        util.WritePrint(context.Write, "%s", util.NewlineSeparator)
        util.WarnWrite(context.Write, util.GetMessage(util.MSG_HCLOUD_HELP_TIP))
    }
    util.WarnWrite(context.Write, fmt.Sprintf("\n%s\n", util.GetMessageWithOneParam(util.MSG_GET_MORE_INFORMATION_TIP, supportHomeUrl)))
}

func getSysCommandByEnv() []string {
    if internationalFlag != config.TrueStr {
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
    util.WritePrint(write, "%s\n", " _   _  ___ _                   _     ___ _    _____")
    util.WritePrint(write, "%s\n", "| |_| |/ __| \\   ___  _   _  __| |   / __| |  |_ _ _|")
    util.WritePrint(write, "%s\n", "|  _  | /  | |  / _ \\| | | |/ _` |  | /  | |    | |")
    util.WritePrint(write, "%s\n", "| | | | \\__| |_( (_) ) |_| | (_| |  | \\__| |__ _|_|_")
    util.WritePrint(write, "%s\n\n", "|_| |_|\\___|___/\\___/\\___,_|\\___/|   \\___|____|_____|")
    util.WritePrint(write, "%s\n\n", "Welcome to HCloud CLI!")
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

func getRegionOrProjectUsage(key string) string {
    if key == config.SystemProjectIdWithCli {
        return util.GetMessageWithOneParam(util.MSG_PROJECT_ID_TIP, key)
    }
    return util.GetMessageWithOneParam(util.MSG_REGION_ID_TIP, key)
}

func isHiddenParam(name string) bool {
    return util.IsElemInSliceIgnoreCase(name, hiddenParams)
}

// 当operation无效时给出关联性的提示
func AssociationService(write io.Writer, operations *meta.OperationList, service, input string) {
    if operations == nil || operations.ApiList == nil {
        return
    }
    split := strings.Split(input, util.RefSeparator)
    var serviceParamSlice []string
    for apiName, opeDef := range operations.ApiList {
        if !strings.Contains(apiName, strings.ToLower(split[0])) {
            continue
        }
        if !operations.IsMultiple {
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
        util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithOneParam(util.MSG_OPERATION_HELP_TIP, service)))
        return
    }
    util.Warnln(util.GetMessageWithOneParam(util.MSG_SERVICE_HELP_TIP, service))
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
func MetaCmdHelp(write io.Writer) {
    config.ShowCliInfo(write)
    util.WritePrint(write, "%s%s\n", config.Operation, config.Colon)
    util.NoteWrite(write, util.SpaceStr+metaOperate)
    desc := config.Description + config.Colon
    tip := util.SpaceStr + util.GetMessage(util.MSG_META_USAGE_TIP)
    usage := config.Usage + config.Colon
    command := util.SpaceStr + "hcloud meta --clear"
    param := config.Params + config.Colon
    clear := util.SpaceStr + clear
    util.WritePrint(write, "\n%s\n%s\n\n%s\n%s\n\n%s\n%s\n", desc, tip, usage, command, param, clear)
}

func writeLocalCache(fileName string, items []meta.ServiceDefinition) {
    serviceList := &meta.ServiceList{}
    serviceList.UpdateTime = time.Now().Unix()
    serviceList.Items = items
    newCache := meta.NewFileCache(meta.ServiceCacheType, fileName, serviceList, true)
    newCache.Write()
}

func getServiceOperations(service string, isAutoComplete bool) (*meta.OperationList, bool, error) {
    apiListName := meta.ApiListCnFile
    if util.RequestHeaderLang == util.RequestHeaderEn {
        apiListName = meta.ApiListEnFile
    }
    fileName := meta.GetFullFileName(service, apiListName)
    isLocalCache := false
    fileCache := meta.NewFileCache(meta.OperationCacheType, fileName, &meta.OperationList{}, false)
    fileErr := fileCache.Load()
    if fileErr == nil && !fileCache.IsExpired() {
        if item, ok := fileCache.Data.(*meta.OperationList); ok && item.ApiList != nil {
            isLocalCache = true
            return item, isLocalCache, nil
        }
    }

    remoteOperations, err := getOperationsFromRemote(service, config.ApiListUrl)

    if err == nil {
        servicePath := meta.GetServicePath(service)
        err = util.MakeDirIfNotExist(servicePath)
        if err == nil {
            newCache := meta.NewFileCache(meta.OperationCacheType, fileName, remoteOperations, true)
            newCache.Write()
        }
        return remoteOperations, isLocalCache, nil
    }

    if fileErr == nil && fileCache.IsExpired() {
        fileCache.Write()
        if item, ok := fileCache.Data.(*meta.OperationList); ok && item.ApiList != nil {
            isLocalCache = true
            util.CLIDebug(err.Error())
            if !isAutoComplete {
                util.Warnln(util.GetMessage(util.MSG_GET_OPERATION_METADATA_FROM_REMOTE_FAILED_TIP))
            }
            return item, isLocalCache, nil
        }
    }

    return nil, isLocalCache, err
}

func getAllService(isAutoComplete bool) ([]meta.ServiceDefinition, bool, error) {
    isLocalCache := false
    fileName := filepath.Join(meta.GetMetadataPath(), meta.ServiceListCnFile)
    if util.RequestHeaderLang == util.RequestHeaderEn {
        fileName = filepath.Join(meta.GetMetadataPath(), meta.ServiceListEnFile)
    }

    fileCache := meta.NewFileCache(meta.ServiceCacheType, fileName, &meta.ServiceList{}, false)
    fileErr := fileCache.Load()
    if fileErr == nil && !fileCache.IsExpired() {
        item, ok := fileCache.Data.(*meta.ServiceList)
        if ok && item.Items != nil {
            isLocalCache = true
            return item.Items, isLocalCache, nil
        }
    }

    remoteServices, err := getServicesFromRemote(config.ServicesUrl)
    if err == nil {
        writeLocalCache(fileName, remoteServices)
        return remoteServices, isLocalCache, nil
    }

    if fileErr == nil && fileCache.IsExpired() {
        fileCache.Write()
        item, ok := fileCache.Data.(*meta.ServiceList)
        if ok && len(item.Items) > 0 {
            isLocalCache = true
            util.CLIDebug(err.Error())
            if !isAutoComplete {
                util.Warnln(util.GetMessage(util.MSG_GET_SERVER_METADATA_FROM_REMOTE_FAILED_TIP))
            }
            return item.Items, isLocalCache, nil
        }
    }

    return nil, isLocalCache, err
}

func getServicesFromRemote(requestUrl string) ([]meta.ServiceDefinition, error) {
    util.CLIDebug("ServicesUrl is " + requestUrl)
    request, err := http.NewRequest(util.GetMethod, requestUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, err.Error()))
    }

    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    response, err := sendRequest(request, -1)
    if err != nil {
        if requestUrl == config.ServicesUrl {
            requestUrl = config.ServicesUrlBackup
            return getServicesFromRemote(requestUrl)
        }
        util.CLIDebug(fmt.Sprintf("Failed to obtain service from [%v].", config.ServicesUrl))
        return nil, err
    }

    var services []meta.ServiceDefinition
    var dataMap map[string]interface{}
    bodyByte, err := parseResponseBody(response, meta.ServiceCacheType)
    if err != nil {
        if requestUrl == config.ServicesUrl {
            requestUrl = config.ServicesUrlBackup
            return getServicesFromRemote(requestUrl)
        }
        return nil, err
    }

    if err = util.ConvertStrToMap(string(bodyByte), &dataMap); err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, err.Error()))
    }
    servicesMap, ok := dataMap[groupsStr]
    if !ok {
        return nil, util.OpenApiError.FormatError(util.GetMessage(util.MSG_APIEXPLORE_HAS_NO_SERVICE_ERROR))
    }

    if dataArr, ok := servicesMap.([]interface{}); ok {
        for i := 0; i < len(dataArr); i++ {
            if resultMap, ok := dataArr[i].(map[string]interface{}); ok {
                services = append(services, parseServices(resultMap)...)
            }
        }
    }

    return services, nil
}

// 最新版本的API不带 version 标志,旧的API带上version标志 例如 createInstance 有三个版本
// 最新的为 createInstance， 旧版本分别为createInstanceV2, createInstanceV1
func getApiDefinition(apiDefMap map[string]interface{}) (*meta.ApiDefinition, error) {
    if isOpenApiV3(apiDefMap) {
        return parseAndReturnApiDefinitionV3(apiDefMap)
    }

    return parseAndReturnApiDefinitionV2(apiDefMap)
}

func getApiDetailFromRemote(command *Command, requestUrl string, operation []string, region *meta.UserParamValue) (*meta.ApiDefinition, error) {
    if command.isMultiple && len(operation) == 1 {
        // 如果服务是多版本服务，则接口调用时必须传入版本信息
        return nil, util.UseError.FormatError(util.GetMessage(util.MSG_NO_API_VERSION_ERROR))
    }
    var url string
    var debugUrl string
    if region.Value == util.NullString {
        url = fmt.Sprintf("%v?productshort=%v&name=%v", requestUrl, command.service, operation[0])
        debugUrl = url
    } else {
        url = fmt.Sprintf("%v?productshort=%v&name=%v&region_id=%v", requestUrl, command.service, operation[0], region.Value)
        debugUrl = fmt.Sprintf("%v?productshort=%v&name=%v&region_id=%v", requestUrl, command.service, operation[0], valueForDebug(region))
    }

    if len(operation) == 2 {
        url += "&info_version=" + operation[1]
        debugUrl += "&info_version=" + operation[1]
    }
    util.CLIDebug("ApiUrl is " + debugUrl)
    request, err := http.NewRequest(util.GetMethod, url, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, err.Error()))
    }
    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    response, err := sendRequest(request, -1)
    if err != nil {
        if requestUrl == config.ApiUrl {
            requestUrl = config.ApiUrlBackup
            return getApiDetailFromRemote(command, requestUrl, operation, region)
        }
        return nil, err
    }

    bodyByte, err := parseResponseBody(response, meta.ParamCacheType)
    if err != nil {
        if requestUrl == config.ApiUrl {
            requestUrl = config.ApiUrlBackup
            return getApiDetailFromRemote(command, requestUrl, operation, region)
        }
        return nil, err
    }

    var dataMap = make(map[string]interface{})
    err = util.ConvertStrToMap(string(bodyByte), &dataMap)
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, err.Error()))
    }

    return getApiDefinition(dataMap)
}

func getOperationsFromRemote(service, requestUrl string) (operationList *meta.OperationList, err error) {
    util.CLIDebug("ApiListUrl is " + requestUrl)

    offset := uint16(0)
    // offset不是pageNum是偏移量从多少开始
    // one page 100 api info, one request one page
    operationList = &meta.OperationList{ApiList: make(map[string]meta.OperationDefinition)}
    for {
        url := fmt.Sprintf("%v?productshort=%v&is_cli_used=true&offset=%v&limit=100", requestUrl, getServiceName(service), offset)
        request, err := http.NewRequest(util.GetMethod, url, bytes.NewBuffer([]byte(util.NullString)))
        if err != nil {
            return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
        }
        request.Header.Add(util.XLanguage, util.RequestHeaderLang)
        response, err := sendRequest(request, -1)
        if err != nil {
            if requestUrl == config.ApiListUrl {
                requestUrl = config.ApiListUrlBackup
                continue
            }
            return nil, err
        }

        apiCount, err := parseOperations(response, operationList)
        if err != nil {
            if requestUrl == config.ApiListUrl {
                requestUrl = config.ApiListUrlBackup
                continue
            }
            return nil, err
        }

        offset = offset + 100
        if apiCount <= offset {
            break
        }
    }
    return operationList, nil
}

// 获取接口region列表
func GetApiRegionList(command *Command) (*meta.ApiRegionList, bool, error) {
    split := strings.Split(command.operation, util.RefSeparator)
    isLocalCache := false
    suffix := getTemplateNamePrefix(meta.RegionListFile, split)
    fileName := filepath.Join(meta.GetServicePath(command.service), meta.RegionListDir, suffix+meta.JsonSuffix)
    fileCache := meta.NewFileCache(meta.RegionCacheType, fileName, &meta.ApiRegionList{}, false)
    fileErr := fileCache.Load()
    if fileErr == nil && !fileCache.IsExpired() {
        if item, ok := fileCache.Data.(*meta.ApiRegionList); ok && item.RegionList != nil {
            isLocalCache = true
            return item, isLocalCache, nil
        }
    }

    remoteRegionList, err := getApiRegionListFromRemote(command.service, config.RegionListUrl, split)
    if err == nil {
        regionListPath := filepath.Join(meta.GetServicePath(command.service), meta.RegionListDir)
        if err = util.MakeDirIfNotExist(regionListPath); err == nil {
            newCache := meta.NewFileCache(meta.RegionCacheType, fileName, remoteRegionList, true)
            newCache.Write()
        }
        return remoteRegionList, isLocalCache, nil
    }

    if fileErr == nil && fileCache.IsExpired() {
        fileCache.Write()
        if item, ok := fileCache.Data.(*meta.ApiRegionList); ok && item.RegionList != nil {
            isLocalCache = true
            util.CLIDebug(err.Error())
            if !command.isAutoComplete {
                util.Warnln(util.GetMessage(util.MSG_GET_REGION_METADATA_FROM_REMOTE_FAILED_TIP))
            }
            return item, isLocalCache, nil
        }
    }

    return nil, isLocalCache, err
}

func getApiRegionListFromRemote(service, requestUrl string, operation []string) (*meta.ApiRegionList, error) {
    regionListUrl := fmt.Sprintf("%s?product_short=%s&api_name=%s", requestUrl, getServiceName(service), operation[0])
    if len(operation) == 2 {
        regionListUrl += "&info_version=" + operation[1]
    }
    util.CLIDebug("RegionListUrl is " + regionListUrl)
    request, err := http.NewRequest(util.GetMethod, regionListUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_GET_API_REGION_LIST_ERROR, err.Error()))
    }

    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    response, err := sendRequest(request, -1)
    if err != nil {
        if requestUrl == config.RegionListUrl {
            requestUrl = config.RegionListUrlBackup
            return getApiRegionListFromRemote(service, requestUrl, operation)
        }
        return nil, err
    }

    bodyByte, err := parseResponseBody(response, meta.RegionCacheType)
    if err != nil {
        if requestUrl == config.RegionListUrl {
            requestUrl = config.RegionListUrlBackup
            return getApiRegionListFromRemote(service, requestUrl, operation)
        }
        return nil, err
    }

    regionList, err := parseRegionList(bodyByte)
    if err != nil {
        return nil, err
    }

    regionListInfo := meta.ApiRegionList{}
    regionListInfo.Service = service
    regionListInfo.ApiName = operation[0]
    regionListInfo.RegionList = regionList
    regionListInfo.UpdateTime = time.Now().Unix()

    return &regionListInfo, nil
}

// 校验反序列化的apiDefinition数据是否可用
func apiDefinitionValid(fileCache *meta.FileCache) bool {
    if fileCache.IsExpired() {
        return false
    }
    if fileCache.Data.(*meta.ApiDefinition).Request.Host == util.NullString {
        return false
    }
    for _, param := range fileCache.Data.(*meta.ApiDefinition).Params {
        if param.Format != util.NullString {
            return true
        }
    }
    return false
}

func getProductTemplate(command *Command, region *meta.UserParamValue) (*meta.ApiDefinition, error) {
    split := strings.Split(command.operation, util.RefSeparator)
    suffix := getTemplateNamePrefix(region.Value, split)
    fileName := meta.GetFullFileName(command.service, suffix+meta.YamlSuffix)
    fileCache := meta.NewFileCache(meta.ParamCacheType, fileName, &meta.ApiDefinition{}, false)
    fileErr := fileCache.Load()
    if fileErr == nil && apiDefinitionValid(fileCache) {
        return fileCache.Data.(*meta.ApiDefinition), nil
    }

    remoteApiDef, err := getApiDetailFromRemote(command, config.ApiUrl, split, region)
    if err == nil {
        servicePath := meta.GetServicePath(command.service)
        err = util.MakeDirIfNotExist(servicePath)
        if err == nil {
            newCache := meta.NewFileCache(meta.ParamCacheType, fileName, remoteApiDef, true)
            newCache.Write()
        }
        return remoteApiDef, nil
    }

    if fileErr == nil && fileCache.IsExpired() {
        fileCache.Write()
        util.CLIDebug(err.Error())
        if !command.isAutoComplete {
            util.Warnln(util.GetMessage(util.MSG_GET_API_DETAIL_METADATA_FROM_REMOTE_FAILED_TIP))
        }
        return fileCache.Data.(*meta.ApiDefinition), nil
    }

    return nil, err
}

// 根据region，接口名，语言拼接本地文件的文件名
func getTemplateNamePrefix(region string, operation []string) (suffix string) {
    suffix = operation[0]
    if len(operation) == 2 && operation[1] != util.NullString {
        // 入参版本中可能存在“：”, 不能把“：”作为文件名的一部分，所以将版本信息的“：”全部替换为“@”
        apiVersion := strings.ReplaceAll(operation[1], config.Colon, atSign)
        suffix += underLine + apiVersion
    }
    if region != util.NullString {
        suffix += underLine + region
    }
    suffix += underLine + getLangFormHeaderLang()
    return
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
}
