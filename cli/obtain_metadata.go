// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "bytes"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net/http"
    "path/filepath"
    "strconv"
    "strings"
)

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

    remoteServices, err := getServicesFromRemote()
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

// 远程获取云服务列表
func getServicesFromRemote() ([]meta.ServiceDefinition, error) {
    // 先调用APIE接口,失败则从远程仓库获取
    apieServiceDefinitions, apieErr := getServicesFromAPIERemote(config.ServicesUrl)
    if apieErr != nil {
        util.CLIDebug("Try to obtain service list from origin metadata…")
        if originServiceDefinitions, originErr := getServicesFromOriginRemote(); originErr == nil {
            return originServiceDefinitions, nil
        }
    }
    return apieServiceDefinitions, apieErr
}

// 从OBS的Origin元数据文件中远程获取云服务列表
func getServicesFromOriginRemote() ([]meta.ServiceDefinition, error) {
    servicesName := meta.ServiceListOriginCnFile
    if util.RequestHeaderLang == util.RequestHeaderEn {
        servicesName = meta.ServiceListOriginEnFile
    }
    servicesUrl := fmt.Sprintf("%slatest/%s/%s", originRepoUrl, meta.OfflineMetaRepo, servicesName)
    request, err := http.NewRequest(util.GetMethod, servicesUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, err.Error()))
    }
    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    responseBodyBytes, err := sendRequestAndParse(request, meta.ServiceCacheType)
    if err != nil {
        return nil, err
    }
    if err = checkOriginFileShaValue(responseBodyBytes, servicesUrl+ShaSuffix); err != nil {
        util.CliLogError(err)
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, err.Error()))
    }
    return parseServicesDate(responseBodyBytes)
}

// OBS离线元数据文件下载前校验
func checkOriginFileShaValue(body []byte, url string) error {
    util.CLIDebug("Checking origin metadata file integrity…")
    shaValue, err := getShaValue(url, tagApplicationJson, checkOriginFileSha)
    if err != nil {
        return err
    }
    calValue, err := calShaValue(body)
    if err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_ORIGIN_META_FILE_GET_SHA_VALUE_ERROR, err.Error()))
    }
    if calValue != shaValue {
        return util.CliError.FormatError(util.GetMessage(util.MSG_ORIGIN_META_FILE_CHECK_SHA256_VALUE_ERROR))
    }
    return nil
}

// 调用APIE,远程获取云服务列表
func getServicesFromAPIERemote(requestUrl string) ([]meta.ServiceDefinition, error) {
    util.CLIDebug("ServicesUrl: " + requestUrl)
    request, err := http.NewRequest(util.GetMethod, requestUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, err.Error()))
    }

    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    bodyByte, err := sendRequestAndParse(request, meta.ServiceCacheType)
    if err != nil {
        if requestUrl == config.ServicesUrl {
            util.CLIDebug(err.Error())
            return getServicesFromAPIERemote(config.ServicesUrlBackup)
        }
        return nil, err
    }
    return parseServicesDate(bodyByte)
}

func getServiceOperations(command *Command) (*meta.OperationList, bool, error) {
    apiListName := meta.ApiListCnFile
    if util.RequestHeaderLang == util.RequestHeaderEn {
        apiListName = meta.ApiListEnFile
    }
    fileName := meta.GetFullFileName(command.service, apiListName)
    isLocalCache := false
    fileCache := meta.NewFileCache(meta.OperationCacheType, fileName, &meta.OperationList{}, false)
    fileErr := fileCache.Load()
    if fileErr == nil && !fileCache.IsExpired() {
        if item, ok := fileCache.Data.(*meta.OperationList); ok && item.ApiList != nil {
            isLocalCache = true
            return item, isLocalCache, nil
        }
    }

    remoteOperations, err := getOperationsFromRemote(command)
    if err == nil {
        servicePath := meta.GetServicePath(command.service)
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
            if !command.isAutoComplete {
                util.Warnln(util.GetMessage(util.MSG_GET_OPERATION_METADATA_FROM_REMOTE_FAILED_TIP))
            }
            return item, isLocalCache, nil
        }
    }
    return nil, isLocalCache, err
}

// 远程获取服务版本号
func getVersionsFromRemote(command *Command) (*meta.VersionList, error) {
    apieVersionList, apieErr := getVersionsFromAPIERemote(command, config.VersionListUrl)
    if apieErr != nil {
        util.CLIDebug("Try to obtain version list from origin metadata…")
        if originVersionList, originErr := getVersionsFromOriginRemote(command); originErr == nil {
            return originVersionList, nil
        }
    }
    return apieVersionList, apieErr
}

// 调用APIE接口，远程获取服务版本号
func getVersionsFromAPIERemote(command *Command, versionsUrl string) (*meta.VersionList, error) {
    util.CLIDebug("VersionListUrl: " + versionsUrl)
    requestUrl := fmt.Sprintf("%s?productshort=%s", versionsUrl, getServiceName(command.service))
    request, err := http.NewRequest(util.GetMethod, requestUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, err.Error()))
    }
    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    responseBodyBytes, err := sendRequestAndParse(request, meta.VersionCacheType)
    if err != nil {
        if versionsUrl == config.VersionListUrl {
            util.CLIDebug(err.Error())
            return getVersionsFromAPIERemote(command, config.VersionListUrlBackup)
        }
        return nil, err
    }
    return parseVersionsDate(responseBodyBytes)
}

// 从OBS的Origin元数据文件中远程获取version列表
func getVersionsFromOriginRemote(command *Command) (*meta.VersionList, error) {
    versionListName := meta.VersionsOriginCnFile
    if util.RequestHeaderLang == util.RequestHeaderEn {
        versionListName = meta.VersionsOriginEnFile
    }
    versionsUrl := fmt.Sprintf("%slatest/metaOrigin/template/%s/%s", originRepoUrl, getServiceName(strings.ToLower(command.service)), versionListName)
    request, err := http.NewRequest(util.GetMethod, versionsUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, err.Error()))
    }
    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    responseBodyBytes, err := sendRequestAndParse(request, meta.VersionCacheType)
    if err != nil {
        return nil, err
    }
    if err = checkOriginFileShaValue(responseBodyBytes, versionsUrl+ShaSuffix); err != nil {
        util.CliLogError(err)
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, err.Error()))
    }
    return parseVersionsDate(responseBodyBytes)
}

// 远程获取api列表
func getOperationsFromRemote(command *Command) (*meta.OperationList, error) {
    if command.isMultiple {
        ApieOperationList, ApieErr := getMultipleOperationsFromAPIERemote(command)
        if ApieErr != nil {
            util.CLIDebug("Try to obtain operation list from origin metadata…")
            if originOperationList, originErr := getMultipleOperationsFromOriginRemote(command); originErr == nil {
                return originOperationList, nil
            }
        }
        return ApieOperationList, ApieErr
    }
    ApieOperationList, ApieErr := getNonMultipleOperationsFromAPIERemote(command)
    if ApieErr != nil {
        util.CLIDebug("Try to obtain operation list from origin metadata…")
        if originOperationList, originErr := getNonMultipleOperationsFromOriginRemote(command); originErr == nil {
            return originOperationList, nil
        }
    }
    return ApieOperationList, ApieErr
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
    // offset不是pageNum是偏移量从多少开始
    operationList := &meta.OperationList{ApiList: make(map[string]meta.OperationDefinition)}
    for {
        queryUrl = fmt.Sprintf("productshort=%s&offset=%v&limit=100", getServiceName(command.service), offset)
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
            return operationList, util.OpenApiError.FormatError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
        }
        offset = offset + 100
        if apiCount <= offset {
            break
        }
    }
    return operationList, nil
}

// 调用APIE接口，获取"多版本服务"的Operation列表
func getMultipleOperationsFromAPIERemote(command *Command) (*meta.OperationList, error) {
    var responseBodyBytes []byte
    var err error
    // offset不是pageNum是偏移量从多少开始
    var offset uint16
    var apiCount uint16
    var queryUrl string
    var hasOperations bool
    util.CLIDebug("ApiListUrl: " + config.ApiListUrl)
    operationList := &meta.OperationList{ApiList: make(map[string]meta.OperationDefinition)}
    for _, currentVersion := range command.serviceVersions.VersionList {
        offset = 0
        apiCount = 0
        for {
            queryUrl = fmt.Sprintf("productshort=%s&info_version=%s&offset=%v&limit=100", getServiceName(command.service), currentVersion, offset)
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
        return operationList, util.OpenApiError.FormatError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
    }
    return operationList, nil
}

// 从APIE接口获取operation列表
func getOperationsFromAPIE(command *Command, hostUrl, queryUrl string) ([]byte, error) {
    operationsUrl := fmt.Sprintf("%s?%s", hostUrl, queryUrl)
    request, err := http.NewRequest(util.GetMethod, operationsUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
    }
    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    if command != nil && command.customProfile != nil {
        _ = getCredential(request, command.customProfile, command.customProfile.AuthMode, util.NullString)
    }
    bodyByte, err := sendRequestAndParse(request, meta.OperationCacheType)
    if err != nil {
        if command != nil && command.customProfile != nil {
            command.customProfile = nil
            return getOperationsFromAPIE(command, config.ApiListUrl, queryUrl)
        }
        if hostUrl == config.ApiListUrl {
            util.CLIDebug(err.Error())
            return getOperationsFromAPIE(command, config.ApiListUrlBackup, queryUrl)
        }
        return nil, err
    }
    return bodyByte, nil
}

// 从OBS的Origin元数据文件中获取"非多版本服务"的Operation列表
func getNonMultipleOperationsFromOriginRemote(command *Command) (*meta.OperationList, error) {
    operationList := &meta.OperationList{ApiList: make(map[string]meta.OperationDefinition)}
    apiListName := meta.ApiListOriginCnFile
    if util.RequestHeaderLang == util.RequestHeaderEn {
        apiListName = meta.ApiListOriginEnFile
    }
    responseBodyBytes, err := getOperationsFromOrigin(command.service, apiListName)
    if err != nil {
        return operationList, err
    }
    if err = parseOriginOperations(responseBodyBytes, operationList); err != nil {
        return nil, err
    }
    return operationList, nil
}

// 从OBS的Origin元数据文件中获取"多版本服务"的Operation列表
func getMultipleOperationsFromOriginRemote(command *Command) (*meta.OperationList, error) {
    var apiListName string
    var responseBodyBytes []byte
    var err error
    operationList := &meta.OperationList{ApiList: make(map[string]meta.OperationDefinition)}
    for _, currentVersion := range command.serviceVersions.VersionList {
        apiListName = fmt.Sprintf("apis_%s_origin_cn.json", currentVersion)
        if util.RequestHeaderLang == util.RequestHeaderEn {
            apiListName = fmt.Sprintf("apis_%s_origin_en.json", currentVersion)
        }
        responseBodyBytes, err = getOperationsFromOrigin(command.service, apiListName)
        if err != nil {
            return operationList, err
        }
        if err = parseOriginOperations(responseBodyBytes, operationList); err != nil {
            return operationList, err
        }
    }
    return operationList, nil
}

// 从OBS的Origin文件中获取operation列表
func getOperationsFromOrigin(service, apiListName string) ([]byte, error) {
    operationsUrl := fmt.Sprintf("%slatest/%s/template/%s/%s", originRepoUrl, meta.OfflineMetaRepo, getServiceName(strings.ToLower(service)), apiListName)
    request, err := http.NewRequest(util.GetMethod, operationsUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
    }
    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    responseBodyBytes, err := sendRequestAndParse(request, meta.OperationCacheType)
    if err != nil {
        return nil, err
    }
    if err = checkOriginFileShaValue(responseBodyBytes, operationsUrl+ShaSuffix); err != nil {
        util.CliLogError(err)
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
    }
    return responseBodyBytes, nil
}

func getProductTemplate(command *Command) (*meta.ApiDefinition, error) {
    operationSplits := strings.Split(command.operation, util.RefSeparator)
    yamlName, err := getYamlName(operationSplits, command.isMultiple, false)
    if err != nil {
        return nil, err
    }
    fileName := meta.GetFullFileName(command.service, yamlName)
    fileCache := meta.NewFileCache(meta.ParamCacheType, fileName, &meta.ApiDefinition{}, false)
    fileErr := fileCache.Load()
    if fileErr == nil && apiDefinitionValid(fileCache) {
        return fileCache.Data.(*meta.ApiDefinition), nil
    }

    remoteApiDef, err := getApiDetailsFromRemote(command, operationSplits)
    if err == nil {
        remoteApiDef.CLIVersion = config.GetVersion()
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

// 远程获取api参数列表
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

// 调用APIE接口,远程获取api参数列表
func getApiDetailFromAPIERemote(command *Command, operationSplits []string) (*meta.ApiDefinition, error) {
    queryUrl := fmt.Sprintf("productshort=%s&name=%s", command.service, operationSplits[0])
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
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, err.Error()))
    }
    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    if command != nil && command.customProfile != nil {
        _ = getCredential(request, command.customProfile, command.customProfile.AuthMode, util.NullString)
    }
    responseBodyBytes, err := sendRequestAndParse(request, meta.ParamCacheType)
    if err != nil {
        if command != nil && command.customProfile != nil {
            command.customProfile = nil
            return getApiDetailFromAPIE(command, config.ApiUrl, queryUrl)
        }
        if hostUrl == config.ApiUrl {
            util.CLIDebug(err.Error())
            return getApiDetailFromAPIE(command, config.ApiUrlBackup, queryUrl)
        }
        return nil, err
    }
    return responseBodyBytes, nil
}

// 从OBS的Origin元数据文件中远程获取operation详情信息
func getApiDetailsFromOriginRemote(command *Command, operationSplits []string) (*meta.ApiDefinition, error) {
    apiDetailName, err := getYamlName(operationSplits, command.isMultiple, true)
    if err != nil {
        return nil, err
    }
    apiDetailUrl := fmt.Sprintf("%slatest/metaOrigin/template/%s/%s", originRepoUrl, getServiceName(strings.ToLower(command.service)), apiDetailName)
    request, err := http.NewRequest(util.GetMethod, apiDetailUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, err.Error()))
    }
    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    responseBodyBytes, err := sendRequestAndParse(request, meta.ParamCacheType)
    if err != nil {
        return nil, err
    }
    if err = checkOriginFileShaValue(responseBodyBytes, apiDetailUrl+ShaSuffix); err != nil {
        util.CliLogError(err)
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, err.Error()))
    }
    return parseApiDetailsDate(responseBodyBytes)
}

func sendRequestAndParse(request *http.Request, cacheType meta.CacheType) ([]byte, error) {
    response, err := sendRequest(request, -1)
    if err != nil {
        return nil, err
    }
    bodyByte, err := parseResponseBody(response, cacheType)
    if err != nil {
        if len(request.Header[util.HeaderAuth]) == 0 && len(request.Header[config.XAuthToken]) == 0 {
            util.CLIDebug(fmt.Sprintf("API response status code is %s.", strconv.Itoa(response.StatusCode)))
        }
        return nil, err
    }
    return bodyByte, err
}

// 获取服务的endpoint列表信息
func getServiceEndpoints(command *Command) (*meta.EndpointList, bool, error) {
    isLocalCache := false
    endpointsName := meta.EndpointsCnFile
    if util.RequestHeaderLang == util.RequestHeaderEn {
        endpointsName = meta.EndpointsEnFile
    }
    fileName := meta.GetFullFileName(command.service, endpointsName)
    fileCache := meta.NewFileCache(meta.EndpointCacheType, fileName, &meta.EndpointList{}, false)
    fileErr := fileCache.Load()
    if fileErr == nil && !fileCache.IsExpired() {
        if item, ok := fileCache.Data.(*meta.EndpointList); ok && item.GroupList != nil {
            isLocalCache = true
            return item, isLocalCache, nil
        }
    }
    remoteEndpoints, err := getEndpointsFromRemote(command)
    if err == nil {
        servicePath := meta.GetServicePath(command.service)
        err = util.MakeDirIfNotExist(servicePath)
        if err == nil {
            newCache := meta.NewFileCache(meta.EndpointCacheType, fileName, remoteEndpoints, true)
            newCache.Write()
        }
        return remoteEndpoints, isLocalCache, nil
    }

    if fileErr == nil && fileCache.IsExpired() {
        fileCache.Write()
        if item, ok := fileCache.Data.(*meta.EndpointList); ok && item.GroupList != nil {
            isLocalCache = true
            util.CLIDebug(err.Error())
            if !command.isAutoComplete {
                util.Warnln(util.GetMessage(util.MSG_GET_ENDPOINT_METADATA_FROM_REMOTE_FAILED_TIP))
            }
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
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, err.Error()))
    }
    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    if command != nil && command.customProfile != nil {
        _ = getCredential(request, command.customProfile, command.customProfile.AuthMode, util.NullString)
    }
    bodyByte, err := sendRequestAndParse(request, meta.EndpointCacheType)
    if err != nil {
        if command != nil && command.customProfile != nil {
            command.customProfile = nil
            return getEndpointsFromAPIE(command, config.EndPointsUrl, queryUrl)
        }
        if hostUrl == config.EndPointsUrl {
            util.CLIDebug(err.Error())
            return getEndpointsFromAPIE(command, config.EndPointsUrlBackup, queryUrl)
        }
        return nil, err
    }
    return bodyByte, nil
}

// 从OBS的Origin元数据文件中获取endpoint列表
func getEndpointsFromOriginRemote(command *Command) (*meta.EndpointList, error) {
    var err error
    endpointList := &meta.EndpointList{Service: command.service, GroupList: make([]meta.EndpointDefinition, 0)}
    responseBodyBytes, err := getEndpointsFromOrigin(command.service)
    if err != nil {
        return endpointList, err
    }
    if err = parseOriginEndpoints(responseBodyBytes, endpointList); err != nil {
        return nil, err
    }
    return endpointList, nil
}

// 从OBS的Origin元数据文件获取endpoint列表
func getEndpointsFromOrigin(service string) ([]byte, error) {
    endpointListName := meta.EndpointsOriginCnFile
    if util.RequestHeaderLang == util.RequestHeaderEn {
        endpointListName = meta.EndpointsOriginEnFile
    }
    endpointsUrl := fmt.Sprintf("%slatest/metaOrigin/template/%s/%s", originRepoUrl, getServiceName(strings.ToLower(service)), endpointListName)
    request, err := http.NewRequest(util.GetMethod, endpointsUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, err.Error()))
    }
    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    responseBodyBytes, err := sendRequestAndParse(request, meta.EndpointCacheType)
    if err != nil {
        return nil, err
    }
    if err = checkOriginFileShaValue(responseBodyBytes, endpointsUrl+ShaSuffix); err != nil {
        util.CliLogError(err)
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, err.Error()))
    }
    return responseBodyBytes, nil
}

// 从endpoints中收集服务支持的region列表
func getServiceRegions(command *Command) ([]string, error) {
    endpointList, _, err := getServiceEndpoints(command)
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
