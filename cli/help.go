package cli

import (
    "bytes"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net/http"
    "strings"
    "time"
)

var (
    spaceStr = config.SpaceStr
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
    nextSpaceStr := spaceStr + spaceStr
    fmt.Println(util.GetMessage(util.MSG_OPTIONS_TIP, config.Language))

    params := OptionsLib
    for index := 0; index < len(params); index++ {
        param := params[index]
        fmt.Println(spaceStr + config.ParamPrefix + param)
        switch param {
        case config.PROFILE:
            fmt.Println(nextSpaceStr + util.GetMessage(util.MSG_PROFILE_USAGE_TIP, config.Language))
        case config.MODE:
            fmt.Println(nextSpaceStr + util.GetMessage(util.MSG_MODE_USAGE_TIP, config.Language))
        case config.DEBUG:
            fmt.Println(nextSpaceStr + util.GetMessage(util.MSG_DEBUG_USAGE_TIP, config.Language))
        case config.REGION:
            fmt.Println(nextSpaceStr + util.GetMessage(util.MSG_REGION_USAGE_TIP, config.Language))
        case config.PROJECT_ID:
            fmt.Println(nextSpaceStr + util.GetMessage(util.MSG_PROJECTID_USAGE_TIP, config.Language))
        case config.HELP:
            fmt.Println(nextSpaceStr + util.GetMessage(util.MSG_HELP_USAGE_TIP, config.Language))
        case config.JSON_INPUT:
            fmt.Println(nextSpaceStr + util.GetMessage(util.MSG_JSONINPUT_USAGE_TIP, config.Language))
        case config.OUTPUT_COLS:
            fmt.Println(nextSpaceStr + util.GetMessage(util.MSG_OUTPUT_COLS_USAGE_TIP, config.Language))
        case config.OUTPUT_ROWS:
            fmt.Println(nextSpaceStr + util.GetMessage(util.MSG_OUTPUT_ROWS_USAGE_TIP, config.Language))
        case config.OUTPUT_NUM:
            fmt.Println(nextSpaceStr + util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIP, config.Language))
        default:
            fmt.Println(nextSpaceStr + param)
        }
    }
}

func serviceSupport() {
    fmt.Println(util.GetMessage(util.MSG_AVAILABLE_SERVICES_TIP, config.Language))
    services, _, _, err := getAllService()
    if err != nil {
        fmt.Println()
        fmt.Println(err)
        return
    }

    for index := 0; index < len(services); index++ {
        fmt.Println(spaceStr + services[index])
    }
}

func SystemHelp(flag bool) {
    fmt.Println(config.GetCopyright())
    fmt.Println()
    fmt.Println(util.GetMessage(util.MSG_USAGE_TIP, config.Language))
    fmt.Println(spaceStr + "hcloud [options] <service> <operation>  [--param1=paramValue1 --param2=paramValue2  ...]")
    fmt.Println()
    fmt.Println(util.GetMessage(util.MSG_SIMPLE_TIP, config.Language))
    fmt.Println(spaceStr + "hcloud ECS NovaListAvailabilityZones")
    fmt.Println()
    optionHelp()
    fmt.Println()
    fmt.Println(util.GetMessage(util.MSG_SYSTEM_COMMAND_TIP, config.Language))
    fmt.Println(spaceStr + "configure")
    fmt.Println(spaceStr + "auto-complete")
    fmt.Println(spaceStr + "update")
    fmt.Println(spaceStr + "meta")
    fmt.Println(spaceStr + "version")
    fmt.Println(spaceStr + "history")
    fmt.Println()
    if flag {
        serviceSupport()
        fmt.Println()
    }

    fmt.Println(util.GetMessage(util.MSG_GET_HELP_COMMAND_INFO_TIP, config.Language))
}

func getUsage(param *meta.InnerParam) string {
    param.Usage = strings.Trim(param.Usage, " ")
    param.Usage = strings.Trim(param.Usage, "\n")
    tmpArr := strings.Split(param.Usage, "\n")
    // 枚举值不为空的，则把所有的描述信息都打印出来；枚举值为空的，默认只打印第一句描述信息，防止描述信息太长，凌乱
    if len(param.EnumValue) != 0 {
        var str string
        for index := 0; index < len(tmpArr); index++ {
            if index != 0 {
                str += spaceStr + spaceStr
            }
            str += tmpArr[index]
            if index != len(tmpArr)-1 {
                str += "\n"
            }
        }
        return str
    }

    usageArr := strings.Split(tmpArr[0], "。")
    str := usageArr[0]
    var prefix string
    if str != "" {
        prefix = "。"
    }

    if (param.ParamName == PROJECT_ID) || (param.ParamName == config.PROJECT_ID) {
        str += prefix + getRegionOrProjectUsage(config.PROJECT_ID)
    }

    if param.ParamType == string(OBJECT) {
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
    return util.GetMessage2(util.MSG_REGION_OR_PROJECT_TIP, config.Language, key, key)
}

func isHiddenParam(name string) bool {
    hiddenParams := []string{X_AUTH_TOKEN, AUTHORIZATION, DATE, CONTENT_TYPE}
    return util.IsContainParam(name, hiddenParams)
}

func AssociationService(service, input string) {

    operations, _, err := getServiceOperations(service)
    if err != nil {
        return
    }

    fmt.Println(util.GetMessage(util.MSG_ASSOCIATION_OPERATIONS_TIP, config.Language))
    fmt.Println()

    isValidInput := false
    split := strings.Split(input, REF_SEPARATOR)
    if len(split) > 2 {
        fmt.Println(service, util.GetMessage1(util.MSG_OPERATION_INVALID_ERROR, config.Language, input))
        return
    }

    for apiName, apiVersions := range operations {
        lowerOperation := strings.ToLower(apiName)
        if strings.Contains(lowerOperation, strings.ToLower(split[0])) {
            isValidInput = true
            if len(apiVersions) <= 1 || !IsMultipleService {
                fmt.Println(spaceStr + apiName)
                continue
            }
            for _, version := range apiVersions {
                if version == config.NullString {
                    fmt.Println(spaceStr + apiName)
                    continue
                }
                fmt.Println(spaceStr + apiName + REF_SEPARATOR + version)
            }
        }
    }

    if isValidInput {
        fmt.Println()
        fmt.Println(util.GetMessage1(util.MSG_OPERATION_HELP_TIP, config.Language, service))
    } else {
        fmt.Println(service, util.GetMessage1(util.MSG_OPERATION_INVALID_ERROR, config.Language, input))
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

func MetaCmdHelp() {
    nextSpaceStr := config.SpaceStr + config.SpaceStr
    config.ShowCliInfo()
    fmt.Println("Usage:")
    fmt.Println(config.SpaceStr + "hcloud meta <option>")
    fmt.Println()
    fmt.Println(config.DESCRIPTION + ":")
    fmt.Println(config.SpaceStr + meta.MetaCommandDesc)
    fmt.Println()
    fmt.Println("Options:")
    for index := 0; index < len(meta.MetaOption); index++ {
        fmt.Println(config.SpaceStr + meta.MetaOption[index])
        fmt.Println(nextSpaceStr + meta.MetaOptionDesc[index])
    }
}

func writeLocalCache(fileName string, fcType meta.CacheType, items interface{}, globalService []string) {
    newCache := meta.NewFileCache(fcType, fileName)
    operationList := meta.ItemList{}
    operationList.UpdateTime = time.Now().Unix()
    if item, ok := items.(map[string][]string); ok {
        operationList.ApiList = item
        operationList.IsMultiple = IsMultipleService
    }
    if item, ok := items.([]string); ok {
        operationList.Items = item
        operationList.GlobalServer = globalService
    }
    newCache.SetCacheData(&operationList)
    _ = newCache.UpdateTime()
}

func getServiceOperations(service string) (map[string][]string, bool, error) {
    fileName := meta.GetFullFileName(service, meta.ApiListFile)
    isLocalCache := false

    fileCache, err := meta.GetTemplateCache(fileName, meta.FC_HELP)
    if err == nil && !fileCache.IsExpired() {
        item, ok := fileCache.Data.(*meta.ItemList)
        if ok && item.ApiList != nil {
            isLocalCache = true
            IsMultipleService = item.IsMultiple
            return item.ApiList, isLocalCache, nil
        }
    }

    remoteOperations, err := getOperationsFromRemote(service)
    if err == nil {
        servicePath := meta.GetServicePath(service)
        util.MakeDirIfNotExist(servicePath)
        writeLocalCache(fileName, meta.FC_HELP, remoteOperations, nil)
        return remoteOperations, isLocalCache, nil
    }

    if fileCache != nil && fileCache.IsExpired() {
        _ = fileCache.UpdateTime()
        isLocalCache = true
        item, ok := fileCache.Data.(*meta.ItemList)
        if ok && item.ApiList != nil {
            IsMultipleService = item.IsMultiple
            return item.ApiList, isLocalCache, nil
        }
    }

    return nil, isLocalCache, err
}

func getServicesFromRemote() ([]string, []string, error) {
    util.CLIDebug(fmt.Sprintf("ServicesUrl=%v", config.ServicesUrl))
    request, err := http.NewRequest("GET", config.ServicesUrl, bytes.NewBuffer([]byte("")))
    if err != nil {
        return nil, nil, err
    }

    response, err := sendRequest(request)
    if err != nil {
        if config.ServicesUrl == config.ApiExplorerDomain + "/v2/products?online_cli=1" {
            config.ServicesUrl = config.ApiExplorerBackup + "/v2/products?online_cli=1"
            return getServicesFromRemote()
        }
        config.ServicesUrl = config.ApiExplorerDomain + "/v2/products?online_cli=1"
        util.CLIDebug("get services from [" + config.ServicesUrl + "] failed.")
        return nil, nil, fmt.Errorf(util.GetMessage(util.MSG_SERVICE_GET_FAILED_ERROR, config.Language), util.GetMessage1(util.MSG_ONLINE_HELP_TIP, config.Language, config.SupportUrl))
    }

    var services []string
    var globalServices []string
    var dataArr []interface{}
    bodyByte, err := parseResponseBody(response)
    if err != nil {
        if config.ServicesUrl == config.ApiExplorerDomain + "/v2/products?online_cli=1" {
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

    fileCache, err := meta.GetTemplateCache(fileName, meta.FC_HELP)
    if err == nil && !fileCache.IsExpired() {
        item, ok := fileCache.Data.(*meta.ItemList)
        if ok && item.GlobalServer != nil {
            isLocalCache = true
            return item.Items, item.GlobalServer, isLocalCache, nil
        }
    }

    remoteServices, globalService, err := getServicesFromRemote()
    if err == nil {
        writeLocalCache(fileName, meta.FC_HELP, remoteServices, globalService)
        return remoteServices, globalService, isLocalCache, nil
    }

    if fileCache != nil && fileCache.IsExpired() {
        _ = fileCache.UpdateTime()
        isLocalCache = true
        item, ok := fileCache.Data.(*meta.ItemList)
        if ok && item.GlobalServer != nil {
            return item.Items, item.GlobalServer, isLocalCache, nil
        }
    }

    return nil, nil, isLocalCache, err
}

func isOpenApiV3(resultMap map[string]interface{}) bool {
    if version, ok := resultMap["version"].(string); ok && strings.Split(version, ".")[0] == "3" {
        return true
    }

    return false
}

func setFormatLang(lang string) string {

    if lang == config.LANG_CN {
        return "zh-cn"
    }

    return "en-us"
}

// 最新版本的API不带 version 标志,旧的API带上version标志 例如 createInstance 有三个版本
// 最新的为 createInstance， 旧版本分别为createInstanceV2, createInstanceV1
func getApiDefinition(apiDefMap map[string]interface{}) (*meta.ApiDefinition, error) {

    if isOpenApiV3(apiDefMap) {
        return parseAndReturnApiDefinitionV3(apiDefMap)
    }

    return parseAndReturnApiDefinitionV2(apiDefMap)
}

func getApiDetailFromRemote(service string, operation []string) (*meta.ApiDefinition, error) {
    if IsMultipleService && len(operation) == 1 {
        // 如果服务是多版本服务，则接口调用时必须传入版本信息
        return nil, fmt.Errorf(util.GetMessage(util.MSG_NO_API_VERSION_ERROR, config.Language))
    }
    url := config.ApiUrl + "?productshort=" + service + "&name=" + operation[0]
    if len(operation) == 2 {
        url += "&info_version=" + operation[1]
    }
    util.CLIDebug(fmt.Sprintf("ApiUrl=%v", url))
    request, err := http.NewRequest("GET", url, bytes.NewBuffer([]byte("")))
    if err != nil {
        return nil, err
    }

    request.Header.Add("X-language", setFormatLang(config.Language))
    response, err := sendRequest(request)
    if err != nil {
        if config.ApiUrl == config.ApiExplorerDomain + "/v3/apis/detail" {
            config.ApiUrl = config.ApiExplorerBackup + "/v3/apis/detail"
            return getApiDetailFromRemote(service, operation)
        }
        config.ApiUrl = config.ApiExplorerDomain + "/v3/apis/detail"
        return nil, err
    }

    bodyByte, err := parseResponseBody(response)
    if err != nil {
        if config.ApiUrl == config.ApiExplorerDomain + "/v3/apis/detail" {
            config.ApiUrl = config.ApiExplorerBackup + "/v3/apis/detail"
            return getApiDetailFromRemote(service, operation)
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
