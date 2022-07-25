// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "bytes"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "net/http"
    "os"
    "strings"
)

// 获取服务列表
func getAllServices() ([]meta.ServiceDefinition, error) {
    if util.Offline == util.TrueStr {
        return getOfflineServices()
    }
    serviceDefinitions, _, err := getOnlineServices()
    return serviceDefinitions, err
}

// 在线模式下，获取服务列表
func getOnlineServices() ([]meta.ServiceDefinition, bool, error) {
    isLocalCache := false
    fileName := meta.GetServicesMetaPath(false)
    fileCache := meta.NewFileCache(meta.ServiceCacheType, fileName, &meta.ServiceList{}, false)
    fileErr := fileCache.Load()
    if fileErr == nil && !fileCache.IsExpired() {
        item, ok := fileCache.Data.(*meta.ServiceList)
        if ok && item.Items != nil {
            isLocalCache = true
            return item.Items, isLocalCache, nil
        }
    }
    remoteServices, err := getServicesFromRemote()
    if err == nil {
        meta.RefreshServiceLocalCache(fileName, remoteServices)
        return remoteServices, isLocalCache, nil
    }

    if fileErr == nil && fileCache.IsExpired() {
        fileCache.Write()
        item, ok := fileCache.Data.(*meta.ServiceList)
        if ok && len(item.Items) > 0 {
            isLocalCache = true
            util.CLIDebug(err.Error())
            util.Warnln(util.GetMessage(util.MSG_GET_SERVER_METADATA_FROM_REMOTE_FAILED_TIP))
            return item.Items, isLocalCache, nil
        }
    }

    return nil, isLocalCache, err
}

// 远程获取云服务列表
func getServicesFromRemote() ([]meta.ServiceDefinition, error) {
    // 先调用APIE接口,失败则从远程仓库获取
    apiEServiceDefinitions, err := getServicesFromAPIERemote(config.ServicesUrl)
    if err != nil {
        util.CLIDebug("Try to obtain service list from origin metadata…")
        if originServiceDefinitions, originErr := getServicesFromOriginRemote(); originErr == nil {
            return originServiceDefinitions, nil
        }
    }
    return apiEServiceDefinitions, err
}

// 离线模式下，获取服务列表
func getOfflineServices() ([]meta.ServiceDefinition, error) {
    serviceMetaPath := meta.GetServicesMetaPath(false)
    fileCache := meta.NewFileCache(meta.ServiceCacheType, serviceMetaPath, &meta.ServiceList{}, false)
    if fileCache.Load() == nil {
        item, ok := fileCache.Data.(*meta.ServiceList)
        if ok && item.Items != nil {
            return item.Items, nil
        }
    }
    return loadServicesFromOriginOffline(serviceMetaPath)
}

// 从离线的Origin元数据文件中获取云服务列表
func loadServicesFromOriginOffline(fileName string) ([]meta.ServiceDefinition, error) {
    offlineFileBytes, err := getOriginOfflineFile(meta.GetServicesMetaPath(true), meta.ServiceCacheType, false)
    if err != nil {
        return nil, err
    }
    services, err := parseServicesDate(offlineFileBytes)
    if err == nil {
        meta.RefreshServiceLocalCache(fileName, services)
    }
    return services, err
}

// 获取服务的operation列表
func getServiceOperations(command *Command) (*meta.OperationList, error) {
    if util.Offline == util.TrueStr {
        return getOfflineOperations(command)
    }
    operationList, _, err := getOnlineOperations(command)
    return operationList, err
}

// 在线模式下，获取服务的operation列表
func getOnlineOperations(command *Command) (*meta.OperationList, bool, error) {
    isLocalCache := false
    fileCache := meta.NewFileCache(meta.OperationCacheType, meta.GetOperationsMetaPath(command.service, false), &meta.OperationList{}, false)
    fileErr := fileCache.Load()
    if fileErr == nil && !fileCache.IsExpired() {
        if item, ok := fileCache.Data.(*meta.OperationList); ok && item.ApiList != nil {
            isLocalCache = true
            command.isMultiple = item.IsMultiple
            return item, isLocalCache, nil
        }
    }

    remoteOperations, err := getVersionsAndOperationsFromRemote(command)
    if err == nil {
        meta.RefreshLocalCache(command.service, meta.OperationCacheType, remoteOperations)
        return remoteOperations, isLocalCache, nil
    }

    if fileErr == nil && fileCache.IsExpired() {
        fileCache.Write()
        if item, ok := fileCache.Data.(*meta.OperationList); ok && item.ApiList != nil {
            isLocalCache = true
            util.CLIDebug(err.Error())
            util.Warnln(util.GetMessage(util.MSG_GET_OPERATION_METADATA_FROM_REMOTE_FAILED_TIP))
            return item, isLocalCache, nil
        }
    }
    return nil, isLocalCache, err
}

// 在线模式下，远程获取服务版本号
func getVersionsFromRemote(command *Command) ([]string, error) {
    apieVersionList, apieErr := getVersionsFromAPIERemote(command, config.VersionListUrl)
    if apieErr != nil {
        util.CLIDebug("Try to obtain version list from origin metadata…")
        if originVersionList, originErr := getVersionsFromOriginRemote(command); originErr == nil {
            return originVersionList, nil
        }
    }
    return apieVersionList, apieErr
}

// 远程获取operation列表
func getVersionsAndOperationsFromRemote(command *Command) (*meta.OperationList, error) {
    versionList, err := getVersionsFromRemote(command)
    if err != nil {
        return nil, err
    }
    return getOperationsFromRemote(command, versionList)
}

// 远程获取服务operation列表
func getOperationsFromRemote(command *Command, versions []string) (*meta.OperationList, error) {
    if command.isMultiple {
        apieOperations, apieErr := getMultipleOperationsFromAPIERemote(command, versions)
        if apieErr != nil {
            util.CLIDebug("Try to obtain operation list from origin metadata…")
            if originOperations, originErr := getMultipleOperationsFromOriginRemote(command, versions); originErr == nil {
                return originOperations, nil
            }
        }
        return apieOperations, apieErr
    }
    apieOperations, apieErr := getNonMultipleOperationsFromAPIERemote(command)
    if apieErr != nil {
        util.CLIDebug("Try to obtain operation list from origin metadata…")
        if originOperations, originErr := getNonMultipleOperationsFromOriginRemote(command); originErr == nil {
            return originOperations, nil
        }
    }
    return apieOperations, apieErr
}

// 离线模式下，获取服务的operation列表
func getOfflineOperations(command *Command) (*meta.OperationList, error) {
    fileCache := meta.NewFileCache(meta.OperationCacheType, meta.GetOperationsMetaPath(command.service, false), &meta.OperationList{}, false)
    if fileCache.Load() == nil {
        if item, ok := fileCache.Data.(*meta.OperationList); ok && item.ApiList != nil {
            command.isMultiple = item.IsMultiple
            return item, nil
        }
    }
    versions, err := loadVersionsFromOriginOffline(command)
    if err != nil {
        return nil, err
    }
    if command.isMultiple {
        return loadMultiOperationsFromOriginOffline(command, versions)
    }
    return loadNonMultiOperationsFromOriginOffline(command)
}

// 离线模式下，从离线的Origin元数据文件中读取version列表
func loadVersionsFromOriginOffline(command *Command) ([]string, error) {
    originVersionsName := meta.VersionsOriginCnFile
    if util.RequestHeaderLang == util.RequestHeaderEn {
        originVersionsName = meta.VersionsOriginEnFile
    }
    offlineFileBytes, err := getOriginOfflineFile(meta.GetFullFileName(command.service, originVersionsName), meta.VersionCacheType, false)
    if err != nil {
        return nil, err
    }
    return parseOriginVersions(command, offlineFileBytes)
}

// 从离线的Origin元数据文件中获取"非多版本服务"的Operation列表
func loadNonMultiOperationsFromOriginOffline(command *Command) (*meta.OperationList, error) {
    operationList := &meta.OperationList{IsMultiple: command.isMultiple, ApiList: map[string]meta.OperationDefinition{}}
    offlineFileBytes, err := getOriginOfflineFile(meta.GetOperationsMetaPath(command.service, true), meta.OperationCacheType, false)
    if err != nil {
        return operationList, err
    }
    err = parseOriginOperations(offlineFileBytes, operationList)
    if err == nil {
        meta.RefreshLocalCache(command.service, meta.OperationCacheType, operationList)
    }
    return operationList, err
}

// 从离线的Origin元数据文件中获取"多版本服务"的Operation列表
func loadMultiOperationsFromOriginOffline(command *Command, versions []string) (*meta.OperationList, error) {
    operationList := &meta.OperationList{IsMultiple: command.isMultiple, ApiList: map[string]meta.OperationDefinition{}}
    if len(versions) == 0 {
        return operationList, util.OpenApiTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_VERSIONS_ERROR))
    }
    var apiListName string
    var offlineFileBytes []byte
    var err error
    for _, currentVersion := range versions {
        apiListName = fmt.Sprintf("apis_%s_origin_cn.json", currentVersion)
        if util.RequestHeaderLang == util.RequestHeaderEn {
            apiListName = fmt.Sprintf("apis_%s_origin_en.json", currentVersion)
        }
        offlineFileBytes, err = getOriginOfflineFile(meta.GetFullFileName(command.service, apiListName), meta.OperationCacheType, false)
        if err != nil {
            return operationList, err
        }
        if err = parseOriginOperations(offlineFileBytes, operationList); err != nil {
            return operationList, err
        }
    }
    meta.RefreshLocalCache(command.service, meta.OperationCacheType, operationList)
    return operationList, nil
}

// 获取服务的endpoint列表信息
func getServiceEndpoints(command *Command) (*meta.EndpointList, error) {
    if util.Offline == util.TrueStr {
        return getOfflineEndpoints(command)
    } else {
        endpoints, _, err := getOnlineEndpoints(command)
        return endpoints, err
    }
}

// 在线模式，获取服务的endpoint列表信息
func getOnlineEndpoints(command *Command) (*meta.EndpointList, bool, error) {
    isLocalCache := false
    fileCache := meta.NewFileCache(meta.EndpointCacheType, meta.GetEndpointsMetaPath(command.service, false), &meta.EndpointList{}, false)
    fileErr := fileCache.Load()
    if fileErr == nil && !fileCache.IsExpired() {
        if item, ok := fileCache.Data.(*meta.EndpointList); ok && item.GroupList != nil {
            isLocalCache = true
            return item, isLocalCache, nil
        }
    }
    remoteEndpoints, err := getEndpointsFromRemote(command)
    if err == nil {
        meta.RefreshLocalCache(command.service, meta.EndpointCacheType, remoteEndpoints)
        return remoteEndpoints, isLocalCache, nil
    }

    if fileErr == nil && fileCache.IsExpired() {
        fileCache.Write()
        if item, ok := fileCache.Data.(*meta.EndpointList); ok && item.GroupList != nil {
            isLocalCache = true
            util.CLIDebug(err.Error())
            util.Warnln(util.GetMessage(util.MSG_GET_ENDPOINT_METADATA_FROM_REMOTE_FAILED_TIP))
            return item, isLocalCache, nil
        }
    }
    return nil, isLocalCache, err
}

// 远程获取服务的endpoint列表
func getEndpointsFromRemote(command *Command) (endpointList *meta.EndpointList, err error) {
    apieEndpointList, apieErr := getEndpointsFromAPIERemote(command)
    if apieErr != nil {
        util.CLIDebug("Try to obtain endpoint list from origin metadata…")
        if originEndpointList, originErr := getEndpointsFromOriginRemote(command); originErr == nil {
            return originEndpointList, nil
        }
    }
    return apieEndpointList, apieErr
}

// 离线模式，获取服务的endpoint列表信息
func getOfflineEndpoints(command *Command) (*meta.EndpointList, error) {
    fileCache := meta.NewFileCache(meta.EndpointCacheType, meta.GetEndpointsMetaPath(command.service, false), &meta.EndpointList{}, false)
    if fileCache.Load() == nil {
        if item, ok := fileCache.Data.(*meta.EndpointList); ok && item.GroupList != nil {
            return item, nil
        }
    }
    return loadEndpointsFromOriginOffline(command)
}

// 从离线的Origin元数据中获取endpoint列表
func loadEndpointsFromOriginOffline(command *Command) (*meta.EndpointList, error) {
    endpointList := &meta.EndpointList{Service: command.service, GroupList: make([]meta.EndpointDefinition, 0)}
    offlineFileBytes, err := getOriginOfflineFile(meta.GetEndpointsMetaPath(command.service, true), meta.EndpointCacheType, false)
    if err != nil {
        return endpointList, err
    }
    err = parseOriginEndpoints(offlineFileBytes, endpointList)
    if err == nil {
        meta.RefreshLocalCache(command.service, meta.EndpointCacheType, endpointList)
    }
    return endpointList, err
}

func getApiDetails(command *Command) (*meta.ApiDefinition, error) {
    if util.Offline == util.TrueStr {
        return getOfflineApiDetails(command)
    }
    return getOnlineApiDetails(command)
}

// 在线模式下，获取api详情信息
func getOnlineApiDetails(command *Command) (*meta.ApiDefinition, error) {
    operationSplits := strings.Split(command.operation, util.RefSeparator)
    yamlName, err := getYamlName(operationSplits, command.isMultiple, false)
    if err != nil {
        return nil, err
    }
    yamlPath := meta.GetFullFileName(command.service, yamlName)
    fileCache := meta.NewFileCache(meta.ParamCacheType, yamlPath, &meta.ApiDefinition{}, false)
    fileErr := fileCache.Load()
    if fileErr == nil && apiDefinitionValid(fileCache) {
        return fileCache.Data.(*meta.ApiDefinition), nil
    }

    remoteApiDef, err := getApiDetailsFromRemote(command, operationSplits)
    if err == nil {
        remoteApiDef.CLIVersion = util.CliVersion
        if util.MakeDirIfNotExist(meta.GetServicePath(command.service)) == nil {
            newCache := meta.NewFileCache(meta.ParamCacheType, yamlPath, remoteApiDef, true)
            newCache.Write()
        }
        return remoteApiDef, nil
    }

    if fileErr == nil && fileCache.IsExpired() {
        fileCache.Write()
        util.CLIDebug(err.Error())
        util.Warnln(util.GetMessage(util.MSG_GET_API_DETAIL_METADATA_FROM_REMOTE_FAILED_TIP))
        return fileCache.Data.(*meta.ApiDefinition), nil
    }

    return nil, err
}

// 在线模式下，远程获取api详情信息
func getApiDetailsFromRemote(command *Command, operationSplits []string) (*meta.ApiDefinition, error) {
    apieApiDefinition, apieErr := getApiDetailFromAPIERemote(command, operationSplits)
    if apieErr != nil {
        util.CLIDebug("Try to obtain API details from origin metadata…")
        if originApiDefinition, originErr := getApiDetailsFromOriginRemote(command, operationSplits); originErr == nil {
            return originApiDefinition, nil
        }
    }
    return apieApiDefinition, apieErr
}

// 离线模式下，获取api详情信息
func getOfflineApiDetails(command *Command) (*meta.ApiDefinition, error) {
    operationSplits := strings.Split(command.operation, util.RefSeparator)
    yamlName, err := getYamlName(operationSplits, command.isMultiple, false)
    if err != nil {
        return nil, err
    }
    apiDetailPath := meta.GetFullFileName(command.service, yamlName)
    fileCache := meta.NewFileCache(meta.ParamCacheType, apiDetailPath, &meta.ApiDefinition{}, false)
    fileErr := fileCache.Load()
    if fileErr == nil && fileCache.Data.(*meta.ApiDefinition).CLIVersion >= util.NullString {
        return fileCache.Data.(*meta.ApiDefinition), nil
    }

    remoteApiDef, err := loadApiDetailsFromOriginOffline(command, operationSplits)
    if err != nil {
        return nil, err
    }
    remoteApiDef.CLIVersion = util.CliVersion
    if util.MakeDirIfNotExist(meta.GetServicePath(command.service)) == nil {
        newCache := meta.NewFileCache(meta.ParamCacheType, apiDetailPath, remoteApiDef, true)
        newCache.Write()
    }
    return remoteApiDef, nil
}

// 离线模式下，读取并解析本地Origin离线文件，获取api详情信息
func loadApiDetailsFromOriginOffline(command *Command, operationSplits []string) (*meta.ApiDefinition, error) {
    yamlName, err := getYamlName(operationSplits, command.isMultiple, true)
    if err != nil {
        return nil, err
    }
    apiDetailPath := meta.GetFullFileName(command.service, yamlName)
    offlineFileBytes, err := getOriginOfflineFile(apiDetailPath, meta.ParamCacheType, false)
    if err != nil {
        return nil, err
    }
    return parseApiDetailsDate(offlineFileBytes)
}

func sendRequestAndParseForMetaData(request *http.Request, cacheType meta.CacheType) ([]byte, error) {
    response, err := sendRequest(request, -1)
    if err != nil {
        return nil, err
    }
    bodyByte, err := util.GetResponseBody(response, false)
    if err != nil {
        if len(request.Header[util.HeaderAuth]) == 0 && len(request.Header[config.XAuthToken]) == 0 {
            util.CLIDebug(fmt.Sprintf("API response status code is %v.", response.StatusCode))
        }
        return bodyByte, util.ApiExplorerTagError(util.GetMessageWithOneParam(responseBodyErrorPrefix[cacheType], err.Error()))
    }
    return bodyByte, nil
}

// 从endpoints中收集服务支持的region列表
func getServiceRegions(command *Command) ([]string, error) {
    endpointList, err := getServiceEndpoints(command)
    if err != nil {
        return nil, err
    }
    return getRegionsFromEndpoints(endpointList), nil
}

// 解析endpoint列表，从中获取region列表
func getRegionsFromEndpoints(endpoints *meta.EndpointList) []string {
    // endpoint列表中可能存在重复的region,故要对其去重
    regions := make(map[string]bool, len(endpoints.GroupList))
    var regionList []string
    for _, definition := range endpoints.GroupList {
        if _, ok := regions[definition.Region]; !ok {
            regions[definition.Region] = true
            regionList = append(regionList, definition.Region)
        }
    }
    return regionList
}

// 调用APIE,远程获取云服务列表
func getServicesFromAPIERemote(requestUrl string) ([]meta.ServiceDefinition, error) {
    util.CLIDebug("ServicesUrl: " + requestUrl)
    request, err := http.NewRequest(util.GetMethod, requestUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, err.Error()))
    }

    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    bodyByte, err := sendRequestAndParseForMetaData(request, meta.ServiceCacheType)
    if err != nil {
        if requestUrl == config.ServicesUrl && config.ServicesUrl != config.ServicesUrlBackup {
            util.DebugAndLog(err.Error())
            return getServicesFromAPIERemote(config.ServicesUrlBackup)
        }
        return nil, util.OpenApiTagError(err)
    }
    return parseServicesDate(bodyByte)
}

// 调用APIE接口，远程获取服务版本号
func getVersionsFromAPIERemote(command *Command, versionsUrl string) ([]string, error) {
    var responseBodyBytes []byte
    var err error
    var offset uint16
    util.CLIDebug("VersionListUrl: " + versionsUrl)
    definition := &meta.VersionDefinition{}
    for {
        responseBodyBytes, err = getVersionsFromAPIE(fmt.Sprintf("%s?productshort=%s&offset=%v&limit=100", versionsUrl, getServiceName(command.service), offset))
        if err != nil {
            return nil, err
        }
        count, err := parseAPIEVersions(responseBodyBytes, definition)
        if err != nil {
            return nil, err
        }
        offset = offset + 100
        if count <= offset {
            break
        }
    }
    command.isMultiple = definition.IsMultipleVersion
    return parseVersions(definition.Versions), nil
}

func getVersionsFromAPIE(requestUrl string) ([]byte, error) {
    request, err := http.NewRequest(util.GetMethod, requestUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, err.Error()))
    }
    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    responseBodyBytes, err := sendRequestAndParseForMetaData(request, meta.VersionCacheType)
    if err != nil {
        if requestUrl == config.VersionListUrl && config.VersionListUrl != config.VersionListUrlBackup {
            util.DebugAndLog(err.Error())
            return getVersionsFromAPIE(config.VersionListUrlBackup)
        }
        return nil, util.OpenApiTagError(err)
    }
    return responseBodyBytes, nil
}

// 调用APIE接口，获取"非多版本服务"的Operation列表
func getNonMultipleOperationsFromAPIERemote(command *Command) (*meta.OperationList, error) {
    var responseBodyBytes []byte
    var err error
    // offset不是pageNum是偏移量从多少开始
    var offset uint16
    var apiCount uint16
    var queryUrl string
    util.CLIDebug("ApiListUrl: " + config.ApiListUrl)
    operationList := &meta.OperationList{IsMultiple: command.isMultiple, ApiList: map[string]meta.OperationDefinition{}}
    for {
        queryUrl = fmt.Sprintf("product_short=%s&offset=%v&limit=100", getServiceName(command.service), offset)
        responseBodyBytes, err = getOperationsFromAPIE(command, config.ApiListUrl, queryUrl)
        if err != nil {
            return operationList, err
        }
        apiCount, err = parseAPIEOperations(responseBodyBytes, operationList)
        if err != nil {
            return operationList, err
        }
        if apiCount == 0 {
            // 非版本服务，遇到operation列表为空时，报错
            return operationList, util.OpenApiTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
        }
        offset = offset + 100
        if apiCount <= offset {
            break
        }
    }
    return operationList, nil
}

// 调用APIE接口，获取"多版本服务"的Operation列表
func getMultipleOperationsFromAPIERemote(command *Command, versions []string) (*meta.OperationList, error) {
    operationList := &meta.OperationList{IsMultiple: command.isMultiple, ApiList: map[string]meta.OperationDefinition{}}
    if len(versions) == 0 {
        return operationList, util.OpenApiTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_VERSIONS_ERROR))
    }
    var responseBodyBytes []byte
    var err error
    // offset不是pageNum是偏移量从多少开始
    var offset uint16
    var apiCount uint16
    var queryUrl string
    var hasOperations bool
    util.CLIDebug("ApiListUrl: " + config.ApiListUrl)
    for _, currentVersion := range versions {
        offset = 0
        apiCount = 0
        for {
            queryUrl = fmt.Sprintf("product_short=%s&info_version=%s&offset=%v&limit=100", getServiceName(command.service), currentVersion, offset)
            responseBodyBytes, err = getOperationsFromAPIE(command, config.ApiListUrl, queryUrl)
            if err != nil {
                return operationList, err
            }
            apiCount, err = parseAPIEOperations(responseBodyBytes, operationList)
            if err != nil {
                return operationList, err
            }
            if apiCount == 0 {
                // 多版本服务，若遇到某个版本的operation列表为空，则直接break当前版本
                break
            }
            hasOperations = true
            offset = offset + 100
            if apiCount <= offset {
                break
            }
        }
    }
    if !hasOperations {
        // 多版本服务，若所有版本都为空，提示错误
        return operationList, util.OpenApiTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
    }
    return operationList, nil
}

// 从APIE接口获取operation列表
func getOperationsFromAPIE(command *Command, hostUrl, queryUrl string) ([]byte, error) {
    operationsUrl := fmt.Sprintf("%s?%s", hostUrl, queryUrl)
    request, err := http.NewRequest(util.GetMethod, operationsUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
    }
    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    if command != nil && command.customProfile != nil && !config.IsInternational() {
        _ = getCredential(request, command.customProfile, command.customProfile.AuthMode, util.NullString)
    }
    bodyByte, err := sendRequestAndParseForMetaData(request, meta.OperationCacheType)
    if err != nil {
        if command != nil && command.customProfile != nil && !config.IsInternational() {
            command.customProfile = nil
            return getOperationsFromAPIE(command, config.ApiListUrl, queryUrl)
        }
        if hostUrl == config.ApiListUrl && config.ApiListUrl != config.ApiListUrlBackup {
            util.DebugAndLog(err.Error())
            return getOperationsFromAPIE(command, config.ApiListUrlBackup, queryUrl)
        }
        return nil, util.OpenApiTagError(err)
    }
    return bodyByte, nil
}

// 从APIE接口获取endpoint列表
func getEndpointsFromAPIERemote(command *Command) (*meta.EndpointList, error) {
    var responseBodyBytes []byte
    var err error
    // offset不是pageNum是偏移量从多少开始
    var offset uint16
    var queryUrl string
    util.CLIDebug("EndpointsUrl: " + config.EndPointsUrl)
    endpointList := &meta.EndpointList{Service: command.service, GroupList: make([]meta.EndpointDefinition, 0)}
    for {
        queryUrl = fmt.Sprintf("productshort=%s&limit=100&offset=%v", getServiceName(command.service), offset)
        responseBodyBytes, err = getEndpointsFromAPIE(command, config.EndPointsUrl, queryUrl)
        if err != nil {
            return endpointList, err
        }
        endpointCount, err := parseAPIEEndpoints(responseBodyBytes, endpointList)
        if err != nil {
            return endpointList, err
        }
        offset = offset + 100
        if endpointCount <= offset {
            break
        }
    }
    return endpointList, nil
}

// 调用APIE接口,远程获取endpoint列表
func getEndpointsFromAPIE(command *Command, hostUrl, queryUrl string) ([]byte, error) {
    url := fmt.Sprintf("%s?%s", hostUrl, queryUrl)
    request, err := http.NewRequest(util.GetMethod, url, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, err.Error()))
    }
    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    if command != nil && command.customProfile != nil && !config.IsInternational() {
        _ = getCredential(request, command.customProfile, command.customProfile.AuthMode, util.NullString)
    }
    bodyByte, err := sendRequestAndParseForMetaData(request, meta.EndpointCacheType)
    if err != nil {
        if command != nil && command.customProfile != nil && !config.IsInternational() {
            command.customProfile = nil
            return getEndpointsFromAPIE(command, config.EndPointsUrl, queryUrl)
        }
        if hostUrl == config.EndPointsUrl && config.EndPointsUrl != config.EndPointsUrlBackup {
            util.DebugAndLog(err.Error())
            return getEndpointsFromAPIE(command, config.EndPointsUrlBackup, queryUrl)
        }
        return nil, util.OpenApiTagError(err)
    }
    return bodyByte, nil
}

// 调用APIE接口,远程获取api参数列表
func getApiDetailFromAPIERemote(command *Command, operationSplits []string) (*meta.ApiDefinition, error) {
    queryUrl := fmt.Sprintf("product_short=%s&name=%s", command.service, operationSplits[0])
    if len(operationSplits) == 2 {
        queryUrl += "&info_version=" + operationSplits[1]
    }
    responseBodyBytes, err := getApiDetailFromAPIE(command, config.ApiUrl, queryUrl)
    if err != nil {
        return nil, err
    }
    return parseApiDetailsDate(responseBodyBytes)
}

// 从APIE接口operation详情信息
func getApiDetailFromAPIE(command *Command, hostUrl, queryUrl string) ([]byte, error) {
    apiUrl := fmt.Sprintf("%s?%s", hostUrl, queryUrl)
    util.CLIDebug("ApiUrl: " + apiUrl)
    request, err := http.NewRequest(util.GetMethod, apiUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, err.Error()))
    }
    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    if command != nil && command.customProfile != nil && !config.IsInternational() {
        _ = getCredential(request, command.customProfile, command.customProfile.AuthMode, util.NullString)
    }
    responseBodyBytes, err := sendRequestAndParseForMetaData(request, meta.ParamCacheType)
    if err != nil {
        if command != nil && command.customProfile != nil && !config.IsInternational() {
            command.customProfile = nil
            return getApiDetailFromAPIE(command, config.ApiUrl, queryUrl)
        }
        if hostUrl == config.ApiUrl && config.ApiUrl != config.ApiUrlBackup {
            util.DebugAndLog(err.Error())
            return getApiDetailFromAPIE(command, config.ApiUrlBackup, queryUrl)
        }
        return nil, util.ApiExplorerTagError(err)
    }
    return responseBodyBytes, nil
}

// 从OBS的Origin元数据文件中远程获取云服务列表
func getServicesFromOriginRemote() ([]meta.ServiceDefinition, error) {
    servicesName := meta.ServiceListOriginCnFile
    if util.RequestHeaderLang == util.RequestHeaderEn {
        servicesName = meta.ServiceListOriginEnFile
    }
    servicesUrl := fmt.Sprintf("%slatest/%s/%s", originRepoUrl, meta.OfflineMetaRepo, servicesName)
    responseBodyBytes, err := getOriginFileAndCheckSha(servicesUrl, meta.ServiceCacheType)
    if err != nil {
        return nil, err
    }
    return parseServicesDate(responseBodyBytes)
}

// 从OBS的Origin元数据文件中远程获取version列表
func getVersionsFromOriginRemote(command *Command) ([]string, error) {
    versionListName := meta.VersionsOriginCnFile
    if util.RequestHeaderLang == util.RequestHeaderEn {
        versionListName = meta.VersionsOriginEnFile
    }
    versionsUrl := fmt.Sprintf("%slatest/metaOrigin/template/%s/%s", originRepoUrl, getServiceName(strings.ToLower(command.service)), versionListName)
    responseBodyBytes, err := getOriginFileAndCheckSha(versionsUrl, meta.VersionCacheType)
    if err != nil {
        return nil, err
    }
    return parseOriginVersions(command, responseBodyBytes)
}

// 从OBS的Origin元数据文件中获取"非多版本服务"的Operation列表
func getNonMultipleOperationsFromOriginRemote(command *Command) (*meta.OperationList, error) {
    apiListName := meta.ApiListOriginCnFile
    if util.RequestHeaderLang == util.RequestHeaderEn {
        apiListName = meta.ApiListOriginEnFile
    }
    operationList := &meta.OperationList{IsMultiple: command.isMultiple, ApiList: map[string]meta.OperationDefinition{}}
    operationsUrl := fmt.Sprintf("%slatest/%s/template/%s/%s", originRepoUrl, meta.OfflineMetaRepo, getServiceName(strings.ToLower(command.service)), apiListName)
    responseBodyBytes, err := getOriginFileAndCheckSha(operationsUrl, meta.OperationCacheType)
    if err != nil {
        return operationList, err
    }
    err = parseOriginOperations(responseBodyBytes, operationList)
    return operationList, err
}

// 从OBS的Origin元数据文件中获取"多版本服务"的Operation列表
func getMultipleOperationsFromOriginRemote(command *Command, versions []string) (*meta.OperationList, error) {
    operationList := &meta.OperationList{IsMultiple: command.isMultiple, ApiList: map[string]meta.OperationDefinition{}}
    if len(versions) == 0 {
        return operationList, util.OpenApiTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_VERSIONS_ERROR))
    }
    var apiListName string
    var operationsUrl string
    var responseBodyBytes []byte
    var err error
    for _, currentVersion := range versions {
        apiListName = fmt.Sprintf("apis_%s_origin_cn.json", currentVersion)
        if util.RequestHeaderLang == util.RequestHeaderEn {
            apiListName = fmt.Sprintf("apis_%s_origin_en.json", currentVersion)
        }
        operationsUrl = fmt.Sprintf("%slatest/%s/template/%s/%s", originRepoUrl, meta.OfflineMetaRepo, getServiceName(strings.ToLower(command.service)), apiListName)
        responseBodyBytes, err = getOriginFileAndCheckSha(operationsUrl, meta.OperationCacheType)
        if err != nil {
            return operationList, err
        }
        if err = parseOriginOperations(responseBodyBytes, operationList); err != nil {
            return operationList, err
        }
    }
    return operationList, nil
}

// 从OBS的Origin元数据文件中获取endpoint列表
func getEndpointsFromOriginRemote(command *Command) (*meta.EndpointList, error) {
    var err error
    endpointList := &meta.EndpointList{Service: command.service, GroupList: make([]meta.EndpointDefinition, 0)}
    endpointListName := meta.EndpointsOriginCnFile
    if util.RequestHeaderLang == util.RequestHeaderEn {
        endpointListName = meta.EndpointsOriginEnFile
    }
    endpointsUrl := fmt.Sprintf("%slatest/metaOrigin/template/%s/%s", originRepoUrl, getServiceName(strings.ToLower(command.service)), endpointListName)
    responseBodyBytes, err := getOriginFileAndCheckSha(endpointsUrl, meta.EndpointCacheType)
    if err != nil {
        return endpointList, err
    }
    if err = parseOriginEndpoints(responseBodyBytes, endpointList); err != nil {
        return endpointList, err
    }
    return endpointList, nil
}

// 从OBS的Origin元数据文件中远程获取operation详情信息
func getApiDetailsFromOriginRemote(command *Command, operationSplits []string) (*meta.ApiDefinition, error) {
    apiDetailName, err := getYamlName(operationSplits, command.isMultiple, true)
    if err != nil {
        return nil, err
    }
    apiDetailUrl := fmt.Sprintf("%slatest/metaOrigin/template/%s/%s", originRepoUrl, getServiceName(strings.ToLower(command.service)), apiDetailName)
    responseBodyBytes, err := getOriginFileAndCheckSha(apiDetailUrl, meta.ParamCacheType)
    if err != nil {
        return nil, err
    }
    return parseApiDetailsDate(responseBodyBytes)
}

// 从OBS获取离线元数据并校验其完整性
func getOriginFileAndCheckSha(requestUrl string, cacheType meta.CacheType) ([]byte, error) {
    request, err := http.NewRequest(util.GetMethod, requestUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliTagError(util.GetMessageWithOneParam(responseBodyErrorPrefix[cacheType], err.Error()))
    }
    request.URL.Scheme = tagHttps
    request.Header.Add(contentTypeKey, tagApplicationJson)
    responseBodyBytes, err := sendRequestAndParseForMetaData(request, cacheType)
    if err != nil {
        return nil, util.UseTagError(err)
    }
    if err := checkOriginFileShaValue(responseBodyBytes, requestUrl+ShaSuffix, cacheType); err != nil {
        return nil, err
    }
    return responseBodyBytes, nil
}

// 元数据包下载前校验
func checkOfflinePackageShaValue(body []byte, url string) error {
    util.CLIDebug("Checking offline metadata package integrity…")
    shaValue, err := getShaValue(url, tagApplicationJson, checkOfflinePackageSha)
    if err != nil {
        return err
    }
    calValue, err := calShaValue(body)
    if err != nil {
        return util.CliTagError(util.GetMessageWithOneParam(util.MSG_OFFLINE_META_PACKAGE_GET_SHA_VALUE_ERROR, err.Error()))
    }
    if calValue != shaValue {
        return util.CliTagError(util.GetMessage(util.MSG_OFFLINE_META_PACKAGE_CHECK_SHA256_VALUE_ERROR))
    }
    return nil
}

// 读取离线元数据origin文件
func getOriginOfflineFile(filePath string, cacheType meta.CacheType, downloadFlag bool) ([]byte, error) {
    info, err := os.Stat(filePath)
    if err != nil {
        return handleOsStatErrForGetOfflineFile(filePath, cacheType, downloadFlag, err)
    }
    var result []byte
    if info.Size() > util.MaxMetadataFileSize {
        prefix, ok := responseBodyErrorPrefix[cacheType]
        if !ok {
            return result, util.UseTagError(util.GetMessageWithOneParam(util.MSG_READ_META_ORIGIN_FILE_OVERSIZE_ERROR, filePath))
        }
        return result, util.UseTagError(util.GetMessageWithOneParam(prefix, util.GetMessageWithOneParam(util.MSG_READ_META_ORIGIN_FILE_OVERSIZE_ERROR, filePath)))
    }
    result, err = ioutil.ReadFile(filePath)
    if err == nil {
        return result, nil
    }
    prefix, ok := responseBodyErrorPrefix[cacheType]
    if os.IsPermission(err) {
        if !ok {
            return result, util.UseTagError(util.GetMessageWithOneParam(util.MSG_READ_META_ORIGIN_FILE_PERMISSION_ERROR, filePath))
        }
        return result, util.UseTagError(util.GetMessageWithOneParam(prefix, util.GetMessageWithOneParam(util.MSG_READ_META_ORIGIN_FILE_PERMISSION_ERROR, filePath)))
    }
    if !ok {
        return result, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_READ_META_ORIGIN_FILE_ERROR, err.Error(), filePath))
    }
    return result, util.UseTagError(util.GetMessageWithOneParam(prefix, util.GetMessageWithTwoParam(util.MSG_READ_META_ORIGIN_FILE_ERROR, err.Error(), filePath)))
}

func handleOsStatErrForGetOfflineFile(filePath string, cacheType meta.CacheType, downloadFlag bool, err error) ([]byte, error) {
    var result []byte
    prefix, ok := responseBodyErrorPrefix[cacheType]
    if os.IsPermission(err) {
        if !ok {
            return result, util.UseTagError(util.GetMessageWithOneParam(util.MSG_READ_META_ORIGIN_DIR_PERMISSION_ERROR, filePath))
        }
        return result, util.UseTagError(util.GetMessageWithOneParam(prefix, util.GetMessageWithOneParam(util.MSG_READ_META_ORIGIN_DIR_PERMISSION_ERROR, filePath)))
    } else if os.IsNotExist(err) {
        if !ok {
            return result, util.UseTagError(util.GetMessageWithOneParam(util.MSG_META_ORIGIN_FILE_NOT_EXIST_ERROR, util.CliShortName))
        }
        if downloadFlag || meta.IsAnyFileExistInDir(meta.RootPath, meta.OfflineMetaRepo) {
            return result, util.UseTagError(util.GetMessageWithOneParam(prefix, util.GetMessageWithOneParam(util.MSG_META_ORIGIN_FILE_DESTROYED_ERROR, util.CliShortName)))
        }
        util.Warnln(util.GetMessageWithOneParam(prefix, util.GetMessage(util.MSG_META_ORIGIN_FILE_NOT_EXIST_TIP)))
        if err := doDownload(); err != nil {
            return result, err
        }
        return getOriginOfflineFile(filePath, cacheType, true)
    }
    if !ok {
        return result, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_READ_META_ORIGIN_FILE_ERROR, err.Error(), filePath))
    }
    return result, util.UseTagError(util.GetMessageWithOneParam(prefix, util.GetMessageWithTwoParam(util.MSG_READ_META_ORIGIN_FILE_ERROR, err.Error(), filePath)))
}

// 根据需要,询问用户是否重新下载离线元数据包
func askIfDownloadOfflinePackage() bool {
    if util.IsMutual {
        util.IsMutual = false
        return true
    }
    util.WarnWithOutLineWrap(util.GetMessage(util.MSG_OFFLINE_META_PACKAGE_INTERACTIVE_TIP))
    inputStr, err := util.ReadUserConfirm()
    if err != nil {
        util.Errorln(util.CliTagError(util.GetMessageWithOneParam(util.MSG_OFFLINE_META_PACKAGE_DOWNLOAD_ERROR, err.Error())))
        return false
    }
    if inputStr {
        return true
    }
    util.Warnln(util.GetMessage(util.MSG_FILE_DOWNLOAD_CANCEL_TIP))
    return false
}

// OBS离线元数据文件下载前校验
func checkOriginFileShaValue(body []byte, url string, cacheType meta.CacheType) error {
    util.CLIDebug("Checking origin metadata file integrity…")
    shaValue, err := getShaValue(url, tagApplicationJson, checkOriginFileSha)
    if err != nil {
        return err
    }
    calValue, err := calShaValue(body)
    if err != nil {
        return util.CliTagError(util.GetMessageWithOneParam(responseBodyErrorPrefix[cacheType],
            util.GetMessageWithOneParam(util.MSG_ORIGIN_META_FILE_GET_SHA_VALUE_ERROR, err.Error())))
    }
    if calValue != shaValue {
        return util.CliTagError(util.GetMessageWithOneParam(responseBodyErrorPrefix[cacheType],
            util.GetMessage(util.MSG_ORIGIN_META_FILE_CHECK_SHA256_VALUE_ERROR)))
    }
    return nil
}
