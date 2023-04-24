// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package cli

import (
	"fmt"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
	"strings"
)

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
	offlineFileBytes, err := system.GetOriginOfflineFile(meta.GetServicesMetaPath(true), false)
	if err != nil {
		return nil, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, err.Error()))
	}
	services, err := parseServicesDate(offlineFileBytes)
	if err == nil {
		meta.RefreshServiceLocalCache(fileName, services)
	}
	return services, err
}

// 离线模式下，获取服务的operation列表
func getOfflineOperations(command *model.Command) (*meta.OperationList, error) {
	fileCache := meta.NewFileCache(meta.OperationCacheType, meta.GetOperationsMetaPath(command.Service, false), &meta.OperationList{}, false)
	if fileCache.Load() == nil {
		if item, ok := fileCache.Data.(*meta.OperationList); ok && item.ApiList != nil {
			command.IsMultipleVersion = item.IsMultiple
			return item, nil
		}
	}
	versions, err := loadVersionsFromOriginOffline(command)
	if err != nil {
		return nil, err
	}
	if command.IsMultipleVersion {
		return loadMultiOperationsFromOriginOffline(command, versions)
	}
	return loadNonMultiOperationsFromOriginOffline(command)
}

// 离线模式下，从离线的Origin元数据文件中读取version列表
func loadVersionsFromOriginOffline(command *model.Command) ([]string, error) {
	originVersionsName := meta.VersionsOriginCnFile
	if util.RequestHeaderLang == util.RequestHeaderEn {
		originVersionsName = meta.VersionsOriginEnFile
	}
	offlineFileBytes, err := system.GetOriginOfflineFile(meta.GetFullFileName(command.Service, originVersionsName), false)
	if err != nil {
		return nil, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, err.Error()))
	}
	return parseOriginVersions(command, offlineFileBytes)
}

// 离线模式下，获取api详情信息
func getOfflineApiDetails(command *model.Command) (*meta.ApiDefinition, error) {
	operationSplits := strings.Split(command.Operation, util.RefSeparator)
	yamlName, err := getYamlName(operationSplits, command.IsMultipleVersion, false)
	if err != nil {
		return nil, err
	}
	apiDetailPath := meta.GetFullFileName(command.Service, yamlName)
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
	if util.MakeDirIfNotExist(meta.GetServicePath(command.Service)) == nil {
		newCache := meta.NewFileCache(meta.ParamCacheType, apiDetailPath, remoteApiDef, true)
		newCache.Write()
	}
	return remoteApiDef, nil
}

// 从离线的Origin元数据文件中获取"非多版本服务"的Operation列表
func loadNonMultiOperationsFromOriginOffline(command *model.Command) (*meta.OperationList, error) {
	operationList := &meta.OperationList{IsMultiple: command.IsMultipleVersion, ApiList: map[string]meta.OperationDefinition{}}
	offlineFileBytes, err := system.GetOriginOfflineFile(meta.GetOperationsMetaPath(command.Service, true), false)
	if err != nil {
		return operationList, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
	}
	err = parseOriginOperations(offlineFileBytes, operationList)
	if err == nil {
		meta.RefreshLocalCache(command.Service, meta.OperationCacheType, operationList)
	}
	return operationList, err
}

// 从离线的Origin元数据文件中获取"多版本服务"的Operation列表
func loadMultiOperationsFromOriginOffline(command *model.Command, versions []string) (*meta.OperationList, error) {
	operationList := &meta.OperationList{IsMultiple: command.IsMultipleVersion, ApiList: map[string]meta.OperationDefinition{}}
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
		offlineFileBytes, err = system.GetOriginOfflineFile(meta.GetFullFileName(command.Service, apiListName), false)
		if err != nil {
			return operationList, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
		}
		if err = parseOriginOperations(offlineFileBytes, operationList); err != nil {
			return operationList, err
		}
	}
	meta.RefreshLocalCache(command.Service, meta.OperationCacheType, operationList)
	return operationList, nil
}

// 离线模式，获取服务的endpoint列表信息
func getOfflineEndpoints(command *model.Command) (*meta.EndpointList, error) {
	fileCache := meta.NewFileCache(meta.EndpointCacheType, meta.GetEndpointsMetaPath(command.Service, false), &meta.EndpointList{}, false)
	if fileCache.Load() == nil {
		// 判断解析后的离线数据内容是否正确，确认正确后返回
		if item, flag := isEndpointListCorrect(fileCache); flag {
			return item, nil
		}
	}
	return loadEndpointsFromOriginOffline(command)
}

// 从离线的Origin元数据中获取endpoint列表
func loadEndpointsFromOriginOffline(command *model.Command) (*meta.EndpointList, error) {
	endpointList := &meta.EndpointList{Service: command.Service, GroupList: make([]meta.EndpointDefinition, 0)}
	offlineFileBytes, err := system.GetOriginOfflineFile(meta.GetEndpointsMetaPath(command.Service, true), false)
	if err != nil {
		return endpointList, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, err.Error()))
	}
	err = parseOriginEndpoints(offlineFileBytes, endpointList)
	if err == nil {
		meta.RefreshLocalCache(command.Service, meta.EndpointCacheType, endpointList)
	}
	return endpointList, err
}

// 离线模式下，读取并解析本地Origin离线文件，获取api详情信息
func loadApiDetailsFromOriginOffline(command *model.Command, operationSplits []string) (*meta.ApiDefinition, error) {
	yamlName, err := getYamlName(operationSplits, command.IsMultipleVersion, true)
	if err != nil {
		return nil, err
	}
	apiDetailPath := meta.GetFullFileName(command.Service, yamlName)
	offlineFileBytes, err := system.GetOriginOfflineFile(apiDetailPath, false)
	if err != nil {
		return nil, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, err.Error()))
	}
	return parseApiDetailsData(offlineFileBytes)
}

// 从OBS的Origin元数据文件中远程获取云服务列表
func getServicesFromOriginRemote() ([]meta.ServiceDefinition, error) {
	servicesName := meta.ServiceListOriginCnFile
	if util.RequestHeaderLang == util.RequestHeaderEn {
		servicesName = meta.ServiceListOriginEnFile
	}
	servicesUrl := fmt.Sprintf("%slatest/%s/%s", system.OriginRepoUrl, meta.OfflineMetaRepo, servicesName)
	responseBodyBytes, err := system.GetOriginFileAndCheckSha(servicesUrl)
	if err != nil {
		return nil, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, err.Error()))
	}
	return parseServicesDate(responseBodyBytes)
}

// 从OBS的Origin元数据文件中远程获取version列表
func getVersionsFromOriginRemote(command *model.Command) ([]string, error) {
	versionListName := meta.VersionsOriginCnFile
	if util.RequestHeaderLang == util.RequestHeaderEn {
		versionListName = meta.VersionsOriginEnFile
	}
	versionsUrl := fmt.Sprintf("%slatest/metaOrigin/template/%s/%s", system.OriginRepoUrl, util.EscapeQueryParam(strings.ToLower(command.Service)), versionListName)
	responseBodyBytes, err := system.GetOriginFileAndCheckSha(versionsUrl)
	if err != nil {
		return nil, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, err.Error()))
	}
	return parseOriginVersions(command, responseBodyBytes)
}

// 从OBS的Origin元数据文件中获取"非多版本服务"的Operation列表
func getNonMultipleOperationsFromOriginRemote(command *model.Command) (*meta.OperationList, error) {
	apiListName := meta.ApiListOriginCnFile
	if util.RequestHeaderLang == util.RequestHeaderEn {
		apiListName = meta.ApiListOriginEnFile
	}
	operationList := &meta.OperationList{IsMultiple: command.IsMultipleVersion, ApiList: map[string]meta.OperationDefinition{}}
	operationsUrl := fmt.Sprintf("%slatest/%s/template/%s/%s", system.OriginRepoUrl, meta.OfflineMetaRepo, util.EscapeQueryParam(strings.ToLower(command.Service)), apiListName)
	responseBodyBytes, err := system.GetOriginFileAndCheckSha(operationsUrl)
	if err != nil {
		return operationList, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
	}
	err = parseOriginOperations(responseBodyBytes, operationList)
	return operationList, err
}

// 从OBS的Origin元数据文件中获取"多版本服务"的Operation列表
func getMultipleOperationsFromOriginRemote(command *model.Command, versions []string) (*meta.OperationList, error) {
	operationList := &meta.OperationList{IsMultiple: command.IsMultipleVersion, ApiList: map[string]meta.OperationDefinition{}}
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
		operationsUrl = fmt.Sprintf("%slatest/%s/template/%s/%s", system.OriginRepoUrl, meta.OfflineMetaRepo, util.EscapeQueryParam(strings.ToLower(command.Service)), apiListName)
		responseBodyBytes, err = system.GetOriginFileAndCheckSha(operationsUrl)
		if err != nil {
			return operationList, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
		}
		if err = parseOriginOperations(responseBodyBytes, operationList); err != nil {
			return operationList, err
		}
	}
	return operationList, nil
}

// 从OBS的Origin元数据文件中获取endpoint列表
func getEndpointsFromOriginRemote(command *model.Command) (*meta.EndpointList, error) {
	var err error
	endpointList := &meta.EndpointList{Service: command.Service, GroupList: make([]meta.EndpointDefinition, 0)}
	endpointListName := meta.EndpointsOriginCnFile
	if util.RequestHeaderLang == util.RequestHeaderEn {
		endpointListName = meta.EndpointsOriginEnFile
	}
	endpointsUrl := fmt.Sprintf("%slatest/metaOrigin/template/%s/%s", system.OriginRepoUrl, util.EscapeQueryParam(strings.ToLower(command.Service)), endpointListName)
	responseBodyBytes, err := system.GetOriginFileAndCheckSha(endpointsUrl)
	if err != nil {
		return endpointList, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, err.Error()))
	}
	if err = parseOriginEndpoints(responseBodyBytes, endpointList); err != nil {
		return endpointList, err
	}
	return endpointList, nil
}

// 从OBS的Origin元数据文件中远程获取operation详情信息
func getApiDetailsFromOriginRemote(command *model.Command, operationSplits []string) (*meta.ApiDefinition, error) {
	apiDetailName, err := getYamlName(operationSplits, command.IsMultipleVersion, true)
	if err != nil {
		return nil, err
	}
	apiDetailUrl := fmt.Sprintf("%slatest/metaOrigin/template/%s/%s", system.OriginRepoUrl, util.EscapeQueryParam(strings.ToLower(command.Service)), apiDetailName)
	responseBodyBytes, err := system.GetOriginFileAndCheckSha(apiDetailUrl)
	if err != nil {
		return nil, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, err.Error()))
	}
	return parseApiDetailsData(responseBodyBytes)
}
