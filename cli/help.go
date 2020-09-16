package cli

import (
    "bytes"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net/http"
    "sort"
    "strconv"
    "strings"
    "time"
)

var (
    options = map[string]string{
        config.ProfileField:    util.MSG_PROFILE_USAGE_TIP,
        config.Mode:            util.MSG_MODE_USAGE_TIP,
        config.Debug:           util.MSG_DEBUG_USAGE_TIP,
        config.Region:          util.MSG_REGION_USAGE_TIP,
        config.SystemProjectId: util.MSG_PROJECTID_USAGE_TIP,
        config.Help:            util.MSG_HELP_USAGE_TIP,
        jsonInput:              util.MSG_JSONINPUT_USAGE_TIP,
        config.OutputCols:      util.MSG_OUTPUT_COLS_USAGE_TIP,
        config.OutputRows:      util.MSG_OUTPUT_ROWS_USAGE_TIP,
        config.OutputNum:       util.MSG_OUTPUT_NUM_USAGE_TIP,
        config.AccessKey:       util.MSG_OUTPUT_ACCESSKEY_USAGE_TIP,
        config.SecretKey:       util.MSG_OUTPUT_SECRETKEY_USAGE_TIP,
        config.UserName:        util.MSG_OUTPUT_USERNAME_USAGE_TIP,
        config.Password:        util.MSG_OUTPUT_PASSWORD_USAGE_TIP,
        config.Domain:          util.MSG_OUTPUT_DOMAIN_USAGE_TIP,
        config.DomainId:        util.MSG_OUTPUT_DOMAINID_USAGE_TIP,
    }
)

// hcloud --help
// hcloud ecs --help
// hcloud ecs list --help
func IsHelp(commandStr []string) bool {
    for index := 0; index < len(commandStr); index++ {
        if strings.HasPrefix(commandStr[index], "--help") {
            return true
        }
    }

    return false
}

func optionHelp() {
    nextSpaceStr := config.SpaceStr + config.SpaceStr
    fmt.Println(util.GetMessage(util.MSG_OPTIONS_TIP, config.Language))
    params := OptionsLib
    for index := 0; index < len(params); index++ {
        param := params[index]
        fmt.Println(config.SpaceStr + config.ParamPrefix + param)
        if val, ok := options[param]; ok {
            printTip(nextSpaceStr, val)
        } else {
            fmt.Println(nextSpaceStr + param)
        }
    }
}

func printTip(str, messageTip string) {
    fmt.Println(str + util.GetMessage(messageTip, config.Language))
}

func serviceSupport() {
    fmt.Println(util.GetMessage(util.MSG_AVAILABLE_SERVICES_TIP, config.Language))
    services, _, _, err := getAllService()
    if err != nil {
        fmt.Println()
        util.Errorln(fmt.Errorf(util.GetMessage(util.MSG_SERVICE_GET_FAILED_ERROR, config.Language)))
        return
    }

    sort.Strings(services)
    services = removeDuplicateParams(services)
    err = sliceColumnPrint(services)
    if err != nil {
        for index := 0; index < len(services); index++ {
            fmt.Println(config.SpaceStr + services[index])
        }
    }
}

func SystemHelp(flag bool) {
    fmt.Println(config.GetCopyright())
    fmt.Println()
    fmt.Println(util.GetMessage(util.MSG_USAGE_TIP, config.Language))
    fmt.Println(config.SpaceStr + "hcloud [options] <service> <operation>  [--param1=paramValue1 --param2=paramValue2  ...]")
    fmt.Println()
    fmt.Println(util.GetMessage(util.MSG_SIMPLE_TIP, config.Language))
    fmt.Println(config.SpaceStr + "hcloud DCS ListAvailableZones --region=xxx")
    fmt.Println()
    optionHelp()
    fmt.Println()
    fmt.Println(util.GetMessage(util.MSG_SYSTEM_COMMAND_TIP, config.Language))
    util.Noteln(config.SpaceStr + configureOperate)
    util.Noteln(config.SpaceStr + autoCompleteOperate)
    util.Noteln(config.SpaceStr + updateOperate)
    util.Noteln(config.SpaceStr + metaOperate)
    util.Noteln(config.SpaceStr + versionOperate)
    util.Noteln(config.SpaceStr + historyOperate)
    fmt.Println()

    if flag {
        serviceSupport()
    } else {
        util.Warnln(util.GetMessage(util.MSG_GET_HELP_COMMAND_INFO_TIP, config.Language))
    }

    fmt.Println()
    util.Warnln(util.GetMessage(util.MSG_GET_MORE_INFORMATION_TIP, config.Language))
    fmt.Println()

}

func getUsage(param *meta.InnerParam) string {
    param.Usage = strings.Trim(param.Usage, config.OneSpaceStr)
    param.Usage = strings.Trim(param.Usage, util.NewlineSeparator)
    tmpArr := strings.Split(param.Usage, util.NewlineSeparator)
    // 枚举值不为空的，则把所有的描述信息都打印出来；枚举值为空的，默认只打印第一句描述信息，防止描述信息太长，凌乱
    if len(param.EnumValue) != 0 {
        var str string
        for index := 0; index < len(tmpArr); index++ {
            if index != 0 {
                str += config.SpaceStr + config.SpaceStr
            }
            str += tmpArr[index]
            if index != len(tmpArr)-1 {
                str += util.NewlineSeparator
            }
        }
        return str
    }

    usageArr := strings.Split(tmpArr[0], "。")
    str := usageArr[0]
    var prefix string
    if str != config.NullString {
        prefix = "。"
    }

    if (param.ParamName == userProjectId) || (param.ParamName == config.SystemProjectId) {
        str += prefix + getRegionOrProjectUsage(config.SystemProjectId)
    }

    if param.ParamType == string(objectType) {
        str += prefix + util.GetMessage(util.MSG_PARAM_OBJECT_FORMAT_TIP, config.Language)
    }

    return str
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
    return util.GetMessageWithTwoParam(util.MSG_REGION_OR_PROJECT_TIP, config.Language, key, key)
}

func isHiddenParam(name string) bool {
    return util.IsContainParam(name, hiddenParams)
}

func AssociationService(commandStr []string, service, input string) {
    helpCmd := &Command{
        service: service,
        isHelp:  true,
    }
    operations, _, err := getServiceOperations(service)
    if err != nil {
        fmt.Println(service, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, config.Language, input))
        helpCmd.help(commandStr)
        return
    }

    isValidInput := false

    split := strings.Split(input, refSeparator)
    if len(split) > 2 {
        util.Errorln(service, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_ERROR, config.Language, input))
        helpCmd.help(commandStr)
        return
    }

    var serviceParamSlice []string
    for apiName, apiVersions := range operations.ApiList {
        lowerOperation := strings.ToLower(apiName)
        if strings.Contains(lowerOperation, strings.ToLower(split[0])) {
            if !isValidInput {
                util.Errorln(service, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, config.Language, input))
                fmt.Println()
                fmt.Println(util.GetMessage(util.MSG_ASSOCIATION_OPERATIONS_TIP, config.Language))
                fmt.Println()
                isValidInput = true
            }
            if len(apiVersions) <= 1 || !operations.IsMultiple {
                serviceParamSlice = append(serviceParamSlice, apiName)
                continue
            }
            for _, version := range apiVersions {
                if version == config.NullString {
                    serviceParamSlice = append(serviceParamSlice, apiName)
                    continue
                }
                serviceParamSlice = append(serviceParamSlice, apiName+refSeparator+version)
            }
        }
    }

    sort.Strings(serviceParamSlice)
    err = sliceColumnPrint(serviceParamSlice)
    if err != nil {
        for _, serviceParam := range serviceParamSlice {
            util.Noteln(config.SpaceStr + serviceParam)
        }
    }

    if isValidInput {
        fmt.Println()
        util.Warnln(util.GetMessageWithOneParam(util.MSG_OPERATION_HELP_TIP, config.Language, service))
    } else {
        util.Errorln(service, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_ERROR, config.Language, input))
        helpCmd.help(commandStr)
    }
}

type ParamSlice []meta.InnerParam

func (p ParamSlice) Len() int {
    return len(p)
}

func (p ParamSlice) Swap(i, j int) {
    p[i], p[j] = p[j], p[i]
}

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

func (u UserParamSlice) Len() int {
    return len(u)
}

func (u UserParamSlice) Swap(i, j int) {
    u[i], u[j] = u[j], u[i]
}

func (u UserParamSlice) Less(i, j int) bool {
    iParamKey, _ := getParamDetail(u[i])
    jParamKey, _ := getParamDetail(u[j])
    iList := strings.Split(iParamKey, config.Separator)
    jList := strings.Split(jParamKey, config.Separator)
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

func MetaCmdHelp() {
    nextSpaceStr := config.SpaceStr + config.SpaceStr
    config.ShowCliInfo()
    fmt.Println("Usage:")
    fmt.Println(config.SpaceStr + "hcloud meta <option>")
    fmt.Println()
    fmt.Println(config.Description + config.Colon)
    fmt.Println(config.SpaceStr + meta.MetaCommandDesc)
    fmt.Println()
    fmt.Println("Options:")
    for index := 0; index < len(meta.MetaOption); index++ {
        fmt.Println(config.SpaceStr + meta.MetaOption[index])
        fmt.Println(nextSpaceStr + meta.MetaOptionDesc[index])
    }
}

func writeLocalCache(fileName string, fcType meta.CacheType, items []string, globalService []string) {
    newCache := meta.NewFileCache(fcType, fileName)
    serviceList := meta.ServiceList{}
    serviceList.UpdateTime = time.Now().Unix()

    serviceList.Items = items
    serviceList.GlobalServer = globalService
    newCache.SetCacheData(&serviceList)
    _ = newCache.UpdateTime()
}

func getServiceOperations(service string) (*meta.OperationList, bool, error) {
    fileName := meta.GetFullFileName(service, meta.ApiListFile)
    isLocalCache := false

    fileCache, err := meta.GetTemplateCache(fileName, meta.OperationCacheType)
    if err == nil && !fileCache.IsExpired() {
        item, ok := fileCache.Data.(*meta.OperationList)
        if ok && item.ApiList != nil {
            isLocalCache = true
            return item, isLocalCache, nil
        }
    }

    remoteOperations, err := getOperationsFromRemote(service)

    if err == nil {
        servicePath := meta.GetServicePath(service)
        err = util.MakeDirIfNotExist(servicePath)
        if err == nil {
            newCache := meta.NewFileCache(meta.OperationCacheType, fileName)
            newCache.SetCacheData(remoteOperations)
            _ = newCache.UpdateTime()
        }
        return remoteOperations, isLocalCache, nil
    }

    if fileCache != nil && fileCache.IsExpired() {
        _ = fileCache.UpdateTime()
        isLocalCache = true
        item, ok := fileCache.Data.(*meta.OperationList)
        if ok && item.ApiList != nil {
            return item, isLocalCache, nil
        }
    }

    return nil, isLocalCache, err
}

func getServicesFromRemote() ([]string, []string, error) {
    util.CLIDebug(fmt.Sprintf("ServicesUrl=%v", config.ServicesUrl))
    request, err := http.NewRequest(getMethod, config.ServicesUrl, bytes.NewBuffer([]byte("")))
    if err != nil {
        return nil, nil, err
    }

    response, err := sendRequest(request)
    if err != nil {
        if config.ServicesUrl == config.ApiExplorerDomain+"/v2/products?online_cli=1" {
            config.ServicesUrl = config.ApiExplorerBackup + "/v2/products?online_cli=1"
            return getServicesFromRemote()
        }
        config.ServicesUrl = config.ApiExplorerDomain + "/v2/products?online_cli=1"
        util.CLIDebug("get services from [" + config.ServicesUrl + "] failed.")

        return nil, nil, err
    }

    var services []string
    var globalServices []string
    var dataArr []interface{}
    bodyByte, err := parseResponseBody(response)
    if err != nil {
        if config.ServicesUrl == config.ApiExplorerDomain+"/v2/products?online_cli=1" {
            config.ServicesUrl = config.ApiExplorerBackup + "/v2/products?online_cli=1"
            return getServicesFromRemote()
        }
        config.ServicesUrl = config.ApiExplorerDomain + "/v2/products?online_cli=1"
        return nil, nil, err
    }

    err = util.ConvertStrToMap(string(bodyByte), &dataArr)
    if err != nil {
        return nil, nil, err
    }

    for i := 0; i < len(dataArr); i++ {
        if resultMap, ok := dataArr[i].(map[string]interface{}); ok {
            services, globalServices = parseServices(resultMap, services, globalServices)
        }
    }

    return services, globalServices, nil
}

func getAllService() ([]string, []string, bool, error) {
    isLocalCache := false
    fileName := meta.GetMetadataPath() + meta.ServiceListFile

    fileCache, err := meta.GetTemplateCache(fileName, meta.ServiceCacheType)
    if err == nil && !fileCache.IsExpired() {
        item, ok := fileCache.Data.(*meta.ServiceList)
        if ok && item.GlobalServer != nil && item.Items != nil {
            isLocalCache = true
            return item.Items, item.GlobalServer, isLocalCache, nil
        }
    }

    remoteServices, globalService, err := getServicesFromRemote()
    if err == nil {
        writeLocalCache(fileName, meta.ServiceCacheType, remoteServices, globalService)
        return remoteServices, globalService, isLocalCache, nil
    }

    if fileCache != nil && fileCache.IsExpired() {
        _ = fileCache.UpdateTime()
        isLocalCache = true
        item, ok := fileCache.Data.(*meta.ServiceList)
        if ok && item.GlobalServer != nil {
            return item.Items, item.GlobalServer, isLocalCache, nil
        }
    }

    return nil, nil, isLocalCache, err
}

// 最新版本的API不带 version 标志,旧的API带上version标志 例如 createInstance 有三个版本
// 最新的为 createInstance， 旧版本分别为createInstanceV2, createInstanceV1
func getApiDefinition(apiDefMap map[string]interface{}) (*meta.ApiDefinition, error) {

    if isOpenApiV3(apiDefMap) {
        return parseAndReturnApiDefinitionV3(apiDefMap)
    }

    return parseAndReturnApiDefinitionV2(apiDefMap)
}

func getApiDetailFromRemote(service string, operation []string, region string, isMultiple bool) (*meta.ApiDefinition, error) {
    if isMultiple && len(operation) == 1 {
        // 如果服务是多版本服务，则接口调用时必须传入版本信息
        return nil, fmt.Errorf(util.GetMessage(util.MSG_NO_API_VERSION_ERROR, config.Language))
    }

    url := config.ApiUrl + "?productshort=" + service + "&name=" + operation[0] + "&region_id=" + region
    if region == config.NullString {
        url = config.ApiUrl + "?productshort=" + service + "&name=" + operation[0]
    }

    if len(operation) == 2 {
        url += "&info_version=" + operation[1]
    }
    util.CLIDebug(fmt.Sprintf("ApiUrl=%v", url))
    request, err := http.NewRequest(getMethod, url, bytes.NewBuffer([]byte("")))
    if err != nil {
        return nil, err
    }

    request.Header.Add("X-language", setFormatLang(config.Language))
    response, err := sendRequest(request)
    if err != nil {
        if config.ApiUrl == config.ApiExplorerDomain+"/v3/apis/detail" {
            config.ApiUrl = config.ApiExplorerBackup + "/v3/apis/detail"
            return getApiDetailFromRemote(service, operation, region, isMultiple)
        }
        config.ApiUrl = config.ApiExplorerDomain + "/v3/apis/detail"
        return nil, err
    }

    bodyByte, err := parseResponseBody(response)
    if err != nil {
        if config.ApiUrl == config.ApiExplorerDomain+"/v3/apis/detail" {
            config.ApiUrl = config.ApiExplorerBackup + "/v3/apis/detail"
            return getApiDetailFromRemote(service, operation, region, isMultiple)
        }
        config.ApiUrl = config.ApiExplorerDomain + "/v3/apis/detail"
        return nil, err
    }

    var dataMap = make(map[string]interface{})
    err = util.ConvertStrToMap(string(bodyByte), &dataMap)
    if err != nil {
        return nil, err
    }

    return getApiDefinition(dataMap)
}

func getOperationsFromRemote(service string) (operationList *meta.OperationList, err error) {
    util.CLIDebug(fmt.Sprintf("ApiListUrl=%v", config.ApiListUrl))

    offset := uint16(0)
    // offset不是pageNum是偏移量从多少开始
    // one page 100 api info, one request one page
    operationList = &meta.OperationList{}
    apis := make(map[string][]string)
    operationList.ApiList = apis
    for {
        url := config.ApiListUrl + "?productshort=" + getServiceName(service) + "&is_cli_used=true&offset=" + fmt.Sprintf("%v", offset) + "&limit=100"
        request, err := http.NewRequest(getMethod, url, bytes.NewBuffer([]byte("")))
        if err != nil {
            return nil, err
        }

        response, err := sendRequest(request)
        if err != nil {
            if config.ApiListUrl == config.ApiExplorerDomain+"/v2/apis" {
                config.ApiListUrl = config.ApiExplorerBackup + "/v2/apis"
                continue
            }
            config.ApiListUrl = config.ApiExplorerDomain + "/v2/apis"
            return nil, fmt.Errorf(util.GetMessage(util.MSG_APIS_GET_FAILED_ERROR, config.Language))
        }

        apiCount, err := parseOperations(response, operationList)
        if err != nil {
            if config.ApiListUrl == config.ApiExplorerDomain+"/v2/apis" {
                config.ApiListUrl = config.ApiExplorerBackup + "/v2/apis"
                continue
            }
            config.ApiListUrl = config.ApiExplorerDomain + "/v2/apis"
            return nil, err
        }

        offset = offset + 100
        if apiCount <= offset {
            break
        }
    }
    return operationList, nil
}

func getProductTemplate(service string, operation string, region string, isMultiple bool) (*meta.ApiDefinition, error) {
    split := strings.Split(operation, refSeparator)
    apiVersion := config.NullString
    if len(split) == 2 {
        // 入参版本中可能存在“：”, 不能把“：”作为文件名的一部分，所以将版本信息的“：”全部替换为“@”
        // 将版本信息赋值给版本的全局变量
        apiVersion = strings.ReplaceAll(split[1], config.Colon, atSign)
    }
    suffix := getTemplateSuffix(region, apiVersion)
    fileName := meta.GetFullFileName(service, split[0]+suffix+".yaml")
    fileCache, err := meta.GetTemplateCache(fileName, meta.ParamCacheType)
    if err == nil && !fileCache.IsExpired() && (fileCache.Data.(*meta.ApiDefinition).Request.Host != config.NullString) {
        return fileCache.Data.(*meta.ApiDefinition), nil
    }

    remoteApiDef, err := getApiDetailFromRemote(service, split, region, isMultiple)
    if err == nil {
        servicePath := meta.GetServicePath(service)
        err = util.MakeDirIfNotExist(servicePath)
        if err == nil {
            newCache := meta.NewFileCache(meta.ParamCacheType, fileName)
            newCache.SetCacheData(remoteApiDef)
            _ = newCache.UpdateTime()
        }
        return remoteApiDef, nil
    }

    if fileCache != nil && fileCache.IsExpired() {
        _ = fileCache.UpdateTime()
        return fileCache.Data.(*meta.ApiDefinition), nil
    }

    return nil, err
}

func isOpenApiV3(resultMap map[string]interface{}) bool {
    if version, ok := resultMap[versionOperate].(string); ok && strings.Split(version, config.Separator)[0] == "3" {
        return true
    }

    return false
}

func setFormatLang(lang string) string {

    if lang == config.LangCn {
        return "zh-cn"
    }

    return "en-us"
}
