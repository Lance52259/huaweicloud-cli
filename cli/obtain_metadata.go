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
    "time"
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

// 远程获取云服务列表
func getServicesFromRemote(requestUrl string) ([]meta.ServiceDefinition, error) {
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
            requestUrl = config.ServicesUrlBackup
            return getServicesFromRemote(requestUrl)
        }
        return nil, err
    }
    var services []meta.ServiceDefinition
    var dataMap map[string]interface{}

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

    remoteOperations, err := getOperationsFromRemote(command, config.ApiListUrl)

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

// 远程获取api列表
func getOperationsFromRemote(command *Command, requestUrl string) (operationList *meta.OperationList, err error) {
    util.CLIDebug("ApiListUrl: " + requestUrl)
    offset := uint16(0)
    // offset不是pageNum是偏移量从多少开始
    operationList = &meta.OperationList{ApiList: make(map[string]meta.OperationDefinition)}
    for {
        url := fmt.Sprintf("%v?productshort=%v&is_cli_used=true&offset=%v&limit=100", requestUrl, getServiceName(command.service), offset)
        request, err := http.NewRequest(util.GetMethod, url, bytes.NewBuffer([]byte(util.NullString)))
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
                continue
            }
            if requestUrl == config.ApiListUrl {
                util.CLIDebug(err.Error())
                requestUrl = config.ApiListUrlBackup
                continue
            }
            return nil, err
        }

        apiCount, err := parseOperations(bodyByte, operationList)
        if err != nil {
            return nil, err
        }

        offset = offset + 100
        if apiCount <= offset {
            break
        }
    }
    return operationList, nil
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
    util.CLIDebug("ApiUrl: " + debugUrl)
    request, err := http.NewRequest(util.GetMethod, url, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, err.Error()))
    }
    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    if command != nil && command.customProfile != nil {
        _ = getCredential(request, command.customProfile, command.customProfile.AuthMode, util.NullString)
    }
    bodyByte, err := sendRequestAndParse(request, meta.ParamCacheType)
    if err != nil {
        if command != nil && command.customProfile != nil {
            command.customProfile = nil
            return getApiDetailFromRemote(command, requestUrl, operation, region)
        }
        if requestUrl == config.ApiUrl {
            requestUrl = config.ApiUrlBackup
            util.CLIDebug(err.Error())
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
func getEndpointList(command *Command) (*meta.EndpointList, bool, error) {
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
    remoteEndpoint, err := getEndpointsFromRemote(command, config.EndPointsUrl)

    if err == nil {
        servicePath := meta.GetServicePath(command.service)
        err = util.MakeDirIfNotExist(servicePath)
        if err == nil {
            newCache := meta.NewFileCache(meta.EndpointCacheType, fileName, remoteEndpoint, true)
            newCache.Write()
        }
        return remoteEndpoint, isLocalCache, nil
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
func getEndpointsFromRemote(command *Command, requestUrl string) (endpointList *meta.EndpointList, err error) {
    util.CLIDebug("EndpointsUrl: " + requestUrl)
    offset := uint16(0)
    // offset不是pageNum是偏移量从多少开始
    endpointList = &meta.EndpointList{Service: command.service, GroupList: make([]meta.EndpointDefinition, 0)}
    for {
        url := fmt.Sprintf("%v?productshort=%v&limit=100&offset=%v", requestUrl, getServiceName(command.service), offset)
        request, err := http.NewRequest(util.GetMethod, url, bytes.NewBuffer([]byte(util.NullString)))
        if err != nil {
            return endpointList, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, err.Error()))
        }
        request.Header.Add(util.XLanguage, util.RequestHeaderLang)
        if command != nil && command.customProfile != nil {
            _ = getCredential(request, command.customProfile, command.customProfile.AuthMode, util.NullString)
        }
        bodyByte, err := sendRequestAndParse(request, meta.EndpointCacheType)
        if err != nil {
            if command != nil && command.customProfile != nil {
                command.customProfile = nil
                continue
            }
            if requestUrl == config.EndPointsUrl {
                util.CLIDebug(err.Error())
                requestUrl = config.EndPointsUrlBackup
                continue
            }
            return endpointList, err
        }
        endpointCount, err := parseEndpoint(bodyByte, endpointList)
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

func getApiRegionList(command *Command) (*meta.ApiRegionList, bool, error) {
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

    remoteRegionList, err := getApiRegionListFromRemote(command, config.RegionListUrl, split)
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

// 远程获取api的region列表
func getApiRegionListFromRemote(command *Command, requestUrl string, operation []string) (*meta.ApiRegionList, error) {
    service := command.service
    regionListUrl := fmt.Sprintf("%s?product_short=%s&api_name=%s", requestUrl, getServiceName(service), operation[0])
    if len(operation) == 2 {
        regionListUrl += "&info_version=" + operation[1]
    }
    util.CLIDebug("RegionListUrl: " + regionListUrl)
    request, err := http.NewRequest(util.GetMethod, regionListUrl, bytes.NewBuffer([]byte(util.NullString)))
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_GET_API_REGION_LIST_ERROR, err.Error()))
    }

    request.Header.Add(util.XLanguage, util.RequestHeaderLang)
    if command != nil && command.customProfile != nil {
        _ = getCredential(request, command.customProfile, command.customProfile.AuthMode, util.NullString)
    }
    bodyByte, err := sendRequestAndParse(request, meta.RegionCacheType)
    if err != nil {
        if command != nil && command.customProfile != nil {
            command.customProfile = nil
            return getApiRegionListFromRemote(command, requestUrl, operation)
        }
        if requestUrl == config.RegionListUrl {
            requestUrl = config.RegionListUrlBackup
            return getApiRegionListFromRemote(command, requestUrl, operation)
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
