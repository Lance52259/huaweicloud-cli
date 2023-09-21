// Package resource
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package resource

import (
	"fmt"
	"github.com/c-bata/go-prompt"
	"hwcloudcli/meta"
	"hwcloudcli/system"
	"hwcloudcli/util"
)

// GetAllServices 获取服务列表
func GetAllServices(offlineMode string) ([]meta.ServiceDefinition, error) {
	if offlineMode == util.TrueStr {
		return GetOfflineServices()
	}
	serviceDefinitions, _, err := GetOnlineServices()
	return serviceDefinitions, err
}

// GetOfflineServices 离线模式下，获取服务列表
func GetOfflineServices() ([]meta.ServiceDefinition, error) {
	serviceMetaPath := meta.GetServicesMetaPath(false)
	fileCache := meta.NewFileCache(meta.ServiceCacheType, serviceMetaPath, &meta.ServiceList{}, false)
	if fileCache.Load() == nil {
		if item, ok := fileCache.Data.(*meta.ServiceList); ok && item.Items != nil {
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

// GetOnlineServices 在线模式下，获取服务列表
func GetOnlineServices() ([]meta.ServiceDefinition, bool, error) {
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
	remoteServices, err := GetServicesFromRemote()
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

// GetServicesFromRemote 远程获取云服务列表
func GetServicesFromRemote() ([]meta.ServiceDefinition, error) {
	// 先调用APIE接口,失败则从远程仓库获取
	apiEServiceDefinitions, err := getServicesFromAPIERemote()
	if err == nil {
		return apiEServiceDefinitions, nil
	}
	// 仅华为云中国站、国际站环境支持服务降级
	if !util.IsElemInSlice(util.Station, util.SupportDowngradeStation) {
		return nil, util.ApiExplorerTagError(util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, err.Error())))
	}
	// 从远程仓库获取服务列表
	util.CLIDebug("Try to obtain service list from origin metadata…")
	if originServiceDefinitions, originErr := getServicesFromOriginRemote(); originErr == nil {
		return originServiceDefinitions, nil
	}
	return nil, err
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

// 调用APIE,远程获取云服务列表
func getServicesFromAPIERemote() ([]meta.ServiceDefinition, error) {
	util.CLIDebug("ServiceListUrl: " + servicesUrl)
	bodyByte, err := sendRequestAndParseForMetaData(servicesUrl)
	if err != nil {
		return nil, util.ApiExplorerTagError(util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, err.Error())))
	}
	return parseServicesDate(bodyByte)
}

// 解析获取service列表的返回数据
func parseServicesDate(responseBodyBytes []byte) ([]meta.ServiceDefinition, error) {
	var services []meta.ServiceDefinition
	dataMap := make(map[string]interface{})
	if err := util.ConvertStrToMap(string(responseBodyBytes), &dataMap); err != nil {
		return nil, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, err.Error()))
	}
	servicesMap, ok := dataMap[groupsStr]
	if !ok {
		return services, util.ApiExplorerTagError(util.GetMessage(util.MSG_HAS_NO_SERVICE_ERROR))
	}
	if dataArr, ok := servicesMap.([]interface{}); ok {
		for _, data := range dataArr {
			if resultMap, ok := data.(map[string]interface{}); ok {
				services = append(services, parseServices(resultMap)...)
			}
		}
	}
	return services, nil
}

func parseServices(resultMap map[string]interface{}) []meta.ServiceDefinition {
	serviceArr, ok := resultMap["products"].([]interface{})
	if !ok {
		return nil
	}
	var serviceDefinition meta.ServiceDefinition
	if category, ok := resultMap["name"].(string); ok {
		serviceDefinition.Category = category
	}

	var serviceDefinitionList []meta.ServiceDefinition
	var suggest prompt.Suggest

	var hasData bool
	var count float64
	var isGlobal bool
	for _, service := range serviceArr {
		if serviceMap, ok := service.(map[string]interface{}); ok {
			if suggest.Text, ok = serviceMap["productshort"].(string); !ok || suggest.Text == util.NullString {
				continue
			}
			if hasData, ok = serviceMap["has_data"].(bool); !ok || !hasData {
				continue
			}
			if count, ok = serviceMap["api_count"].(float64); !ok || count == 0 {
				continue
			}
			if suggest.Description, ok = serviceMap["name"].(string); !ok || suggest.Description == util.NullString {
				suggest.Description = suggest.Text
			}
			serviceDefinition.Service = suggest
			if isGlobal, ok = serviceMap["is_global"].(bool); ok {
				serviceDefinition.IsGlobal = isGlobal
			}
			serviceDefinitionList = append(serviceDefinitionList, serviceDefinition)
		}
	}
	return serviceDefinitionList
}
