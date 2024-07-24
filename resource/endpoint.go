// Package resource
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package resource

import (
	"fmt"
	"hwcloudcli/common"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
	"strings"
)

// GetServiceEndpoints 获取服务的endpoint列表信息
func GetServiceEndpoints(cmd *model.Command) (*EndpointList, error) {
	if IsOffline(cmd) {
		return GetOfflineEndpoints(cmd)
	}
	endpoints, _, err := GetOnlineEndpoints(cmd)
	return endpoints, err
}

// GetOfflineEndpoints 离线模式，获取服务的endpoint列表信息
func GetOfflineEndpoints(command *model.Command) (*EndpointList, error) {
	fileCache := NewFileCache(EndpointCacheType, common.GetEndpointsMetaPath(command.Service, false), &EndpointList{}, false)
	if fileCache.Load() == nil {
		// 判断解析后的离线数据内容是否正确，确认正确后返回
		if item, flag := isEndpointListCorrect(fileCache); flag {
			return item, nil
		}
	}
	return loadEndpointsFromOriginOffline(command)
}

// 从离线的Origin元数据中获取endpoint列表
func loadEndpointsFromOriginOffline(command *model.Command) (*EndpointList, error) {
	endpointList := &EndpointList{Service: command.Service, GroupList: make([]EndpointDefinition, 0)}
	offlineFileBytes, err := system.GetOriginOfflineFile(common.GetEndpointsMetaPath(command.Service, true), false)
	if err != nil {
		return endpointList, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, err.Error()))
	}
	if err = parseOriginEndpoints(offlineFileBytes, endpointList); err == nil {
		RefreshLocalCache(command.Service, EndpointCacheType, endpointList)
	}
	return endpointList, err
}

// 解析从OBS的Origin文件获取的endpoints列表数据
func parseOriginEndpoints(endpointByte []byte, endpointList *EndpointList) error {
	endpointMap := make(map[string]interface{})
	if err := util.ConvertStrToMap(string(endpointByte), &endpointMap); err != nil {
		return util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, err.Error()))
	}
	endpointGroupSlice, ok := endpointMap[groupsStr].([]interface{})
	if !ok {
		return util.ApiExplorerTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR))
	}
	parseEndpoints(endpointGroupSlice, endpointList)
	return nil
}

// 解析获取的endpoints列表数据
func parseEndpoints(endpointGroupSlice []interface{}, endpointList *EndpointList) {
	var endpointDefinition EndpointDefinition
	for _, item := range endpointGroupSlice {
		itemMap, ok := item.(map[string]interface{})
		if !ok {
			continue
		}
		endpointDefinition.Region, ok = itemMap["region_id"].(string)
		if !ok {
			continue
		}
		endpoints, ok := itemMap["domain_urls"].([]interface{})
		if !ok {
			// 此处兼容v1版本的接口返回值或旧的离线数据包数据
			if domainUrl, ok := itemMap["domain_url"]; ok {
				endpoints = []interface{}{domainUrl}
			} else {
				continue
			}
		}
		endpointDefinition.Endpoints = []string{}
		for _, endpoint := range endpoints {
			if endpointStr, ok := endpoint.(string); ok {
				endpointDefinition.Endpoints = append(endpointDefinition.Endpoints, endpointStr)
			}
		}
		endpointDefinition.GroupId, _ = itemMap["group_id"].(string)
		endpointList.GroupList = append(endpointList.GroupList, endpointDefinition)
	}
}

func isEndpointListCorrect(fileCache *FileCache) (*EndpointList, bool) {
	endpointList, ok := fileCache.Data.(*EndpointList)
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

// GetOnlineEndpoints 在线模式，获取服务的endpoint列表信息
func GetOnlineEndpoints(cmd *model.Command) (*EndpointList, bool, error) {
	isLocalCache := false
	fileCache := NewFileCache(EndpointCacheType, common.GetEndpointsMetaPath(cmd.Service, false), &EndpointList{}, false)
	fileErr := fileCache.Load()
	if fileErr == nil && !fileCache.IsExpired() {
		// 判断本地数据内容是否正确，确认正确后返回
		if item, flag := isEndpointListCorrect(fileCache); flag {
			isLocalCache = true
			return item, isLocalCache, nil
		}
	}
	remoteEndpoints, err := GetEndpointsFromRemote(cmd)
	if err == nil {
		RefreshLocalCache(cmd.Service, EndpointCacheType, remoteEndpoints)
		return remoteEndpoints, isLocalCache, nil
	}

	if fileErr == nil && fileCache.IsExpired() {
		fileCache.Write()
		if item, ok := fileCache.Data.(*EndpointList); ok && item.GroupList != nil {
			isLocalCache = true
			util.CLIDebug(err.Error())
			util.Warnln(util.GetMessage(util.MSG_GET_ENDPOINT_METADATA_FROM_REMOTE_FAILED_TIPS))
			return item, isLocalCache, nil
		}
	}
	return nil, isLocalCache, err
}

// GetEndpointsFromRemote 远程获取服务的endpoint列表
func GetEndpointsFromRemote(command *model.Command) (endpointList *EndpointList, err error) {
	apieEndpointList, apieErr := getEndpointsFromAPIERemote(command)
	if apieErr != nil {
		util.CLIDebug("Try to obtain endpoint list from origin metadata…")
		if originEndpointList, originErr := getEndpointsFromOriginRemote(command); originErr == nil {
			return originEndpointList, nil
		}
	}
	return apieEndpointList, apieErr
}

// 从OBS的Origin元数据文件中获取endpoint列表
func getEndpointsFromOriginRemote(command *model.Command) (*EndpointList, error) {
	var err error
	endpointList := &EndpointList{Service: command.Service, GroupList: make([]EndpointDefinition, 0)}
	endpointListName := common.EndpointsOriginCnFile
	if util.RequestHeaderLang == util.RequestHeaderEn {
		endpointListName = common.EndpointsOriginEnFile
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

// 从APIExplorer服务接口获取endpoint列表
func getEndpointsFromAPIERemote(command *model.Command) (*EndpointList, error) {
	var responseBodyBytes []byte
	var err error
	var offset uint16 // 偏移量
	util.CLIDebug("EndpointListUrl: " + endPointsUrl)
	endpointList := &EndpointList{Service: command.Service, GroupList: make([]EndpointDefinition, 0)}
	psKey := "productshort"
	if util.IsElemInSlice(util.Station, util.SupportV2GroupsStation) {
		psKey = "product_short"
	}
	for {
		responseBodyBytes, err = sendRequestAndParseForMetaData(fmt.Sprintf("%s?%s=%s&limit=100&offset=%v",
			endPointsUrl, psKey, util.EscapeQueryParam(command.Service), offset))
		if err != nil {
			return endpointList, util.ApiExplorerTagError(util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, err.Error())))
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

// 解析调用APIExplorer服务接口获取的endpoints列表数据
func parseAPIEEndpoints(endpointByte []byte, endpointList *EndpointList) (uint16, error) {
	var endpointCount uint16
	endpointMap := make(map[string]interface{})
	if err := util.ConvertStrToMap(string(endpointByte), &endpointMap); err != nil {
		return endpointCount, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, err.Error()))
	}
	count, ok := endpointMap["count"].(float64)
	if !ok || count == 0 {
		return endpointCount, util.ApiExplorerTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR))
	}
	endpointCount = uint16(count)
	endpointGroupSlice, ok := endpointMap[groupsStr].([]interface{})
	if !ok {
		return endpointCount, util.ApiExplorerTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR))
	}
	parseEndpoints(endpointGroupSlice, endpointList)
	return endpointCount, nil
}
