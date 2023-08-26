// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package cli

import (
	"bytes"
	"fmt"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
	"net/http"
	"strings"
)

// 获取服务列表
func getAllServices(offlineMode string) ([]meta.ServiceDefinition, error) {
	if offlineMode == util.TrueStr {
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
			util.Warnln(util.GetMessage(util.MSG_GET_SERVER_METADATA_FROM_REMOTE_FAILED_TIPS))
			return item.Items, isLocalCache, nil
		}
	}

	return nil, isLocalCache, err
}

// 远程获取云服务列表
func getServicesFromRemote() ([]meta.ServiceDefinition, error) {
	// 先调用APIE接口,失败则从远程仓库获取
	apiEServiceDefinitions, apieErr := getServicesFromAPIERemote()
	// 仅华为云中国站、国际站环境支持服务降级
	if apieErr != nil && util.IsElemInSlice(util.Station, util.SupportDowngradeStation) {
		util.CLIDebug("Try to obtain service list from origin metadata…")
		if originServiceDefinitions, originErr := getServicesFromOriginRemote(); originErr == nil {
			return originServiceDefinitions, nil
		}
	}
	return apiEServiceDefinitions, apieErr
}

// 获取服务的operation列表
func getServiceOperations(cmd *model.Command) (*meta.OperationList, error) {
	if isOffline(cmd) {
		return getOfflineOperations(cmd)
	}
	operationList, _, err := getOnlineOperations(cmd)
	return operationList, err
}

// 在线模式下，获取服务的operation列表
func getOnlineOperations(cmd *model.Command) (*meta.OperationList, bool, error) {
	isLocalCache := false
	fileCache := meta.NewFileCache(meta.OperationCacheType, meta.GetOperationsMetaPath(cmd.Service, false), &meta.OperationList{}, false)
	fileErr := fileCache.Load()
	if fileErr == nil && !fileCache.IsExpired() {
		if item, ok := fileCache.Data.(*meta.OperationList); ok && item.ApiList != nil {
			isLocalCache = true
			cmd.IsMultipleVersion = item.IsMultiple
			return item, isLocalCache, nil
		}
	}

	remoteOperations, err := getVersionsAndOperationsFromRemote(cmd)
	if err == nil {
		meta.RefreshLocalCache(cmd.Service, meta.OperationCacheType, remoteOperations)
		return remoteOperations, isLocalCache, nil
	}

	if fileErr == nil && fileCache.IsExpired() {
		fileCache.Write()
		if item, ok := fileCache.Data.(*meta.OperationList); ok && item.ApiList != nil {
			isLocalCache = true
			util.CLIDebug(err.Error())
			util.Warnln(util.GetMessage(util.MSG_GET_OPERATION_METADATA_FROM_REMOTE_FAILED_TIPS))
			return item, isLocalCache, nil
		}
	}
	return nil, isLocalCache, err
}

// 在线模式下，远程获取服务版本号
func getVersionsFromRemote(cmd *model.Command) ([]string, error) {
	apieVersionList, apieErr := getVersionsFromAPIERemote(cmd)
	// G42云、移动云环境暂不支持服务降级
	if apieErr != nil && util.IsElemInSlice(util.Station, util.SupportDowngradeStation) {
		util.CLIDebug("Try to obtain version list from origin metadata…")
		if originVersionList, originErr := getVersionsFromOriginRemote(cmd); originErr == nil {
			return originVersionList, nil
		}
	}
	return apieVersionList, apieErr
}

// 远程获取operation列表
func getVersionsAndOperationsFromRemote(cmd *model.Command) (*meta.OperationList, error) {
	versionList, err := getVersionsFromRemote(cmd)
	if err != nil {
		return nil, err
	}
	return getOperationsFromRemote(cmd, versionList)
}

// 远程获取服务operation列表
func getOperationsFromRemote(cmd *model.Command, versions []string) (*meta.OperationList, error) {
	if cmd.IsMultipleVersion {
		apieOperations, apieErr := getMultipleOperationsFromAPIERemote(cmd, versions)
		// G42云、移动云环境暂不支持服务降级
		if apieErr != nil && util.IsElemInSlice(util.Station, util.SupportDowngradeStation) {
			util.CLIDebug("Try to obtain operation list from origin metadata…")
			if originOperations, originErr := getMultipleOperationsFromOriginRemote(cmd, versions); originErr == nil {
				return originOperations, nil
			}
		}
		return apieOperations, apieErr
	}
	apieOperations, apieErr := getNonMultipleOperationsFromAPIERemote(cmd)
	// G42云、移动云环境暂不支持服务降级
	if apieErr != nil && util.IsElemInSlice(util.Station, util.SupportDowngradeStation) {
		util.CLIDebug("Try to obtain operation list from origin metadata…")
		if originOperations, originErr := getNonMultipleOperationsFromOriginRemote(cmd); originErr == nil {
			return originOperations, nil
		}
	}
	return apieOperations, apieErr
}

func isOffline(cmd *model.Command) bool {
	return cmd.Conf != nil && cmd.Conf.Configuration != nil && cmd.Conf.Configuration.Offline == util.TrueStr
}

// 获取服务的endpoint列表信息
func getServiceEndpoints(cmd *model.Command) (*meta.EndpointList, error) {
	if isOffline(cmd) {
		return getOfflineEndpoints(cmd)
	}
	endpoints, _, err := getOnlineEndpoints(cmd)
	return endpoints, err
}

// 在线模式，获取服务的endpoint列表信息
func getOnlineEndpoints(cmd *model.Command) (*meta.EndpointList, bool, error) {
	isLocalCache := false
	fileCache := meta.NewFileCache(meta.EndpointCacheType, meta.GetEndpointsMetaPath(cmd.Service, false), &meta.EndpointList{}, false)
	fileErr := fileCache.Load()
	if fileErr == nil && !fileCache.IsExpired() {
		// 判断本地数据内容是否正确，确认正确后返回
		if item, flag := isEndpointListCorrect(fileCache); flag {
			isLocalCache = true
			return item, isLocalCache, nil
		}
	}
	remoteEndpoints, err := getEndpointsFromRemote(cmd)
	if err == nil {
		meta.RefreshLocalCache(cmd.Service, meta.EndpointCacheType, remoteEndpoints)
		return remoteEndpoints, isLocalCache, nil
	}

	if fileErr == nil && fileCache.IsExpired() {
		fileCache.Write()
		if item, ok := fileCache.Data.(*meta.EndpointList); ok && item.GroupList != nil {
			isLocalCache = true
			util.CLIDebug(err.Error())
			util.Warnln(util.GetMessage(util.MSG_GET_ENDPOINT_METADATA_FROM_REMOTE_FAILED_TIPS))
			return item, isLocalCache, nil
		}
	}
	return nil, isLocalCache, err
}

func isEndpointListCorrect(fileCache *meta.FileCache) (*meta.EndpointList, bool) {
	endpointList, ok := fileCache.Data.(*meta.EndpointList)
	if !ok || endpointList.GroupList == nil {
		return endpointList, false
	}

	if len(endpointList.GroupList) == 0 {
		return endpointList, false
	}
	for _, endpoint := range endpointList.GroupList {
		if len(endpoint.Endpoints) == 0 {
			return endpointList, false
		}
	}
	return endpointList, true
}

// 远程获取服务的endpoint列表
func getEndpointsFromRemote(command *model.Command) (endpointList *meta.EndpointList, err error) {
	apieEndpointList, apieErr := getEndpointsFromAPIERemote(command)
	if apieErr != nil {
		util.CLIDebug("Try to obtain endpoint list from origin metadata…")
		if originEndpointList, originErr := getEndpointsFromOriginRemote(command); originErr == nil {
			return originEndpointList, nil
		}
	}
	return apieEndpointList, apieErr
}

func getApiDetails(command *model.Command) (*meta.ApiDefinition, error) {
	if isOffline(command) {
		return getOfflineApiDetails(command)
	}
	return getOnlineApiDetails(command)
}

// 在线模式下，获取api详情信息
func getOnlineApiDetails(command *model.Command) (*meta.ApiDefinition, error) {
	operationSplits := strings.Split(command.Operation, util.RefSeparator)
	yamlName, err := getYamlName(operationSplits, command.IsMultipleVersion, false)
	if err != nil {
		return nil, err
	}
	yamlPath := meta.GetFullFileName(command.Service, yamlName)
	fileCache := meta.NewFileCache(meta.ParamCacheType, yamlPath, &meta.ApiDefinition{}, false)
	fileErr := fileCache.Load()
	if fileErr == nil && apiDefinitionValid(fileCache) {
		return fileCache.Data.(*meta.ApiDefinition), nil
	}

	remoteApiDef, err := getApiDetailsFromRemote(command, operationSplits)
	if err == nil {
		remoteApiDef.CLIVersion = util.CliVersion
		if util.MakeDirIfNotExist(meta.GetServicePath(command.Service)) == nil {
			newCache := meta.NewFileCache(meta.ParamCacheType, yamlPath, remoteApiDef, true)
			newCache.Write()
		}
		return remoteApiDef, nil
	}

	if fileErr == nil && fileCache.IsExpired() {
		fileCache.Write()
		util.CLIDebug(err.Error())
		util.Warnln(util.GetMessage(util.MSG_GET_API_DETAIL_METADATA_FROM_REMOTE_FAILED_TIPS))
		return fileCache.Data.(*meta.ApiDefinition), nil
	}

	return nil, err
}

// 在线模式下，远程获取api详情信息
func getApiDetailsFromRemote(command *model.Command, operationSplits []string) (*meta.ApiDefinition, error) {
	apieApiDefinition, apieErr := getApiDetailFromAPIERemote(command, operationSplits)
	// G42云、移动云环境暂不支持服务降级
	if apieErr != nil && util.IsElemInSlice(util.Station, util.SupportDowngradeStation) {
		util.CLIDebug("Try to obtain API details from origin metadata…")
		if originApiDefinition, originErr := getApiDetailsFromOriginRemote(command, operationSplits); originErr == nil {
			return originApiDefinition, nil
		}
	}
	return apieApiDefinition, apieErr
}

// 从endpoints中收集服务支持的region列表
func getServiceRegions(command *model.Command) ([]string, error) {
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
func getServicesFromAPIERemote() ([]meta.ServiceDefinition, error) {
	util.CLIDebug("ServiceListUrl: " + servicesUrl)
	request, err := http.NewRequest(util.GetMethod, servicesUrl, bytes.NewBuffer([]byte(util.NullString)))
	if err != nil {
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, err.Error()))
	}

	request.Header.Add(util.XLanguage, util.RequestHeaderLang)
	bodyByte, err := system.SendRequestAndParseForMetaData(request)
	if err != nil {
		return nil, util.ApiExplorerTagError(util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, err.Error())))
	}
	return parseServicesDate(bodyByte)
}

// 调用APIE接口，远程获取服务版本号
func getVersionsFromAPIERemote(command *model.Command) ([]string, error) {
	var responseBodyBytes []byte
	var err error
	var offset uint16 // 偏移量
	util.CLIDebug("VersionListUrl: " + versionListUrl)
	definition := &meta.VersionDefinition{}
	for {
		responseBodyBytes, err = getVersionsFromAPIE(fmt.Sprintf("%s?productshort=%s&offset=%v&limit=100",
			versionListUrl, util.EscapeQueryParam(command.Service), offset))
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
	command.IsMultipleVersion = definition.IsMultipleVersion
	return parseVersions(definition.Versions), nil
}

func getVersionsFromAPIE(requestUrl string) ([]byte, error) {
	request, err := http.NewRequest(util.GetMethod, requestUrl, bytes.NewBuffer([]byte(util.NullString)))
	if err != nil {
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, err.Error()))
	}
	request.Header.Add(util.XLanguage, util.RequestHeaderLang)
	responseBodyBytes, err := system.SendRequestAndParseForMetaData(request)
	if err != nil {
		return nil, util.ApiExplorerTagError(util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, err.Error())))
	}
	return responseBodyBytes, nil
}

// 调用APIE接口，获取"非多版本服务"的Operation列表
func getNonMultipleOperationsFromAPIERemote(command *model.Command) (*meta.OperationList, error) {
	var responseBodyBytes []byte
	var err error
	var offset uint16 // 偏移量
	var apiCount uint16
	util.CLIDebug("ApiListUrl: " + apiListUrl)
	operationList := &meta.OperationList{IsMultiple: command.IsMultipleVersion, ApiList: map[string]meta.OperationDefinition{}}
	for {
		responseBodyBytes, err = getOperationsFromAPIE(command, fmt.Sprintf("%s?product_short=%s&offset=%v&limit=100",
			apiListUrl, util.EscapeQueryParam(command.Service), offset))
		if err != nil {
			return operationList, err
		}
		apiCount, err = parseAPIEOperations(responseBodyBytes, operationList)
		if err != nil {
			return operationList, err
		}
		if apiCount == 0 {
			// 非多版本服务，遇到operation列表为空时，报错
			return operationList, util.ApiExplorerTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
		}
		offset = offset + 100
		if apiCount <= offset {
			break
		}
	}
	return operationList, nil
}

// 调用APIE接口，获取"多版本服务"的Operation列表
func getMultipleOperationsFromAPIERemote(command *model.Command, versions []string) (*meta.OperationList, error) {
	operationList := &meta.OperationList{IsMultiple: command.IsMultipleVersion, ApiList: map[string]meta.OperationDefinition{}}
	if len(versions) == 0 {
		return operationList, util.ApiExplorerTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_VERSIONS_ERROR))
	}
	var responseBodyBytes []byte
	var err error
	var offset uint16 // 偏移量
	var apiCount uint16
	var hasOperations bool
	util.CLIDebug("ApiListUrl: " + apiListUrl)
	for _, currentVersion := range versions {
		offset = 0
		apiCount = 0
		for {
			responseBodyBytes, err = getOperationsFromAPIE(command, fmt.Sprintf("%s?product_short=%s&info_version=%s&offset=%v&limit=100",
				apiListUrl, util.EscapeQueryParam(command.Service), currentVersion, offset))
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
		return operationList, util.ApiExplorerTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
	}
	return operationList, nil
}

// 从APIE接口获取operation列表
func getOperationsFromAPIE(command *model.Command, operationsUrl string) ([]byte, error) {
	request, err := http.NewRequest(util.GetMethod, operationsUrl, bytes.NewBuffer([]byte(util.NullString)))
	if err != nil {
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
	}
	request.Header.Add(util.XLanguage, util.RequestHeaderLang)
	if command != nil && command.Profile != nil && util.IsElemInSlice(util.Station, util.NeedReportStation) {
		_ = model.GetCred(request, command.Profile, command.Profile.AuthMode)
	}
	bodyByte, err := system.SendRequestAndParseForMetaData(request)
	if err != nil {
		if command != nil && command.Profile != nil && util.IsElemInSlice(util.Station, util.NeedReportStation) {
			command.Profile = nil
			return getOperationsFromAPIE(command, operationsUrl)
		}
		return nil, util.ApiExplorerTagError(util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error())))
	}
	return bodyByte, nil
}

// 从APIE接口获取endpoint列表
func getEndpointsFromAPIERemote(command *model.Command) (*meta.EndpointList, error) {
	var responseBodyBytes []byte
	var err error
	var offset uint16 // 偏移量
	util.CLIDebug("EndpointListUrl: " + endPointsUrl)
	endpointList := &meta.EndpointList{Service: command.Service, GroupList: make([]meta.EndpointDefinition, 0)}
	psKey := "productshort"
	if util.IsElemInSlice(util.Station, util.SupportV2GroupsStation) {
		psKey = "product_short"
	}
	for {
		responseBodyBytes, err = getEndpointsFromAPIE(command, fmt.Sprintf("%s?%s=%s&limit=100&offset=%v",
			endPointsUrl, psKey, util.EscapeQueryParam(command.Service), offset))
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
func getEndpointsFromAPIE(command *model.Command, endpointsUrl string) ([]byte, error) {
	request, err := http.NewRequest(util.GetMethod, endpointsUrl, bytes.NewBuffer([]byte(util.NullString)))
	if err != nil {
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, err.Error()))
	}
	request.Header.Add(util.XLanguage, util.RequestHeaderLang)
	if command != nil && command.Profile != nil && util.IsElemInSlice(util.Station, util.NeedReportStation) {
		_ = model.GetCred(request, command.Profile, command.Profile.AuthMode)
	}
	bodyByte, err := system.SendRequestAndParseForMetaData(request)
	if err != nil {
		if command != nil && command.Profile != nil && util.IsElemInSlice(util.Station, util.NeedReportStation) {
			command.Profile = nil
			return getEndpointsFromAPIE(command, endpointsUrl)
		}
		return nil, util.ApiExplorerTagError(util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, err.Error())))
	}
	return bodyByte, nil
}

// 调用APIE接口,远程获取api参数列表
func getApiDetailFromAPIERemote(command *model.Command, operationSplits []string) (*meta.ApiDefinition, error) {
	detailUrl := fmt.Sprintf("%s?product_short=%s&name=%s", apiUrl,
		util.EscapeQueryParam(command.Service), operationSplits[0])
	if len(operationSplits) == 2 {
		detailUrl = detailUrl + addSign + "info_version=" + operationSplits[1]
	}
	util.CLIDebug("ApiDetailUrl: " + detailUrl)
	responseBodyBytes, err := getApiDetailFromAPIE(command, detailUrl)
	if err != nil {
		return nil, err
	}
	return parseApiDetailsData(responseBodyBytes)
}

// 从APIE接口operation详情信息
func getApiDetailFromAPIE(command *model.Command, detailUrl string) ([]byte, error) {
	request, err := http.NewRequest(util.GetMethod, detailUrl, bytes.NewBuffer([]byte(util.NullString)))
	if err != nil {
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, err.Error()))
	}
	request.Header.Add(util.XLanguage, util.RequestHeaderLang)
	if command != nil && command.Profile != nil && util.IsElemInSlice(util.Station, util.NeedReportStation) {
		_ = model.GetCred(request, command.Profile, command.Profile.AuthMode)
	}
	responseBodyBytes, err := system.SendRequestAndParseForMetaData(request)
	if err != nil {
		if command != nil && command.Profile != nil && util.IsElemInSlice(util.Station, util.NeedReportStation) {
			command.Profile = nil
			return getApiDetailFromAPIE(command, detailUrl)
		}
		return nil, util.ApiExplorerTagError(util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, err.Error())))
	}
	return responseBodyBytes, nil
}
