// Package resource
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package resource

import (
	"fmt"
	"hwcloudcli/common"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
	"sort"
	"strings"
)

// GetServiceOperations 获取服务的operation列表
func GetServiceOperations(cmd *model.Command) (*OperationList, error) {
	if IsOffline(cmd) {
		return GetOfflineOperations(cmd)
	}
	operationList, _, err := GetOnlineOperations(cmd)
	return operationList, err
}

// GetOfflineOperations 离线模式下，获取服务的operation列表
func GetOfflineOperations(command *model.Command) (*OperationList, error) {
	fileCache := NewFileCache(OperationCacheType, common.GetOperationsMetaPath(command.Service, false), &OperationList{}, false)
	if fileCache.Load() == nil {
		if item, ok := fileCache.Data.(*OperationList); ok && item.ApiList != nil {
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

// 从离线的Origin元数据文件中获取"非多版本服务"的Operation列表
func loadNonMultiOperationsFromOriginOffline(command *model.Command) (*OperationList, error) {
	operationList := &OperationList{IsMultiple: command.IsMultipleVersion, ApiList: map[string]OperationDefinition{}}
	offlineFileBytes, err := system.GetOriginOfflineFile(common.GetOperationsMetaPath(command.Service, true), false)
	if err != nil {
		return operationList, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
	}
	err = parseOriginOperations(offlineFileBytes, operationList)
	if err == nil {
		RefreshLocalCache(command.Service, OperationCacheType, operationList)
	}
	return operationList, err
}

// 从离线的Origin元数据文件中获取"多版本服务"的Operation列表
func loadMultiOperationsFromOriginOffline(command *model.Command, versions []string) (*OperationList, error) {
	operationList := &OperationList{IsMultiple: command.IsMultipleVersion, ApiList: map[string]OperationDefinition{}}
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
		offlineFileBytes, err = system.GetOriginOfflineFile(common.GetFullFileName(command.Service, apiListName), false)
		if err != nil {
			return operationList, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
		}
		if err = parseOriginOperations(offlineFileBytes, operationList); err != nil {
			return operationList, err
		}
	}
	RefreshLocalCache(command.Service, OperationCacheType, operationList)
	return operationList, nil
}

// 把从OBS的Origin元数据中拿到的Operation列表保存在入参operationList中
func parseOriginOperations(bodyByte []byte, operationList *OperationList) error {
	dataMap := make(map[string]interface{})
	if err := util.ConvertStrToMap(string(bodyByte), &dataMap); err != nil {
		return util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
	}
	apiArr, ok := dataMap["api_basic_infos"].([]interface{})
	if !ok {
		return util.ApiExplorerTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
	}
	parseOperations(apiArr, operationList)
	return nil
}

func parseOperations(OperationArr []interface{}, operationList *OperationList) {
	var opeDef OperationDefinition
	var opeToLow string
	var desc string
	var version string
	for _, operation := range OperationArr {
		// 接口版本切片
		apiMap, ok := operation.(map[string]interface{})
		if !ok {
			continue
		}
		operation, ok := apiMap["name"].(string)
		if !ok {
			continue
		}
		desc, ok = apiMap["summary"].(string)
		if !ok {
			desc = operation
		}
		version, ok = apiMap["info_version"].(string)
		if !ok {
			version = util.NullString
		}
		// 尚无api信息，就构造一个并赋值当前值
		opeToLow = strings.ToLower(operation)
		opeDef, ok = operationList.ApiList[opeToLow]
		if !ok {
			opeDef.Name = operation
			opeDef.Versions = []string{version}
			opeDef.Suggests = map[string]string{version: desc}
		} else {
			// 在接口opeDef结构体的Versions中添加接口所有版本;Suggests中添加{版本:描述}
			compOperationDefinition(&opeDef, version, desc)
		}
		operationList.ApiList[opeToLow] = opeDef
	}
}

func compOperationDefinition(opeDef *OperationDefinition, version, desc string) {
	opeDef.Versions = addApiVersion(opeDef.Versions, version)
	if _, ok := opeDef.Suggests[version]; !ok {
		opeDef.Suggests[version] = desc
	}
}

// 将接口的版本号信息保存在接口下的切片中
func addApiVersion(versionLists []string, version string) []string {
	if !util.IsElemInSlice(version, versionLists) {
		versionLists = append(versionLists, version)
		// 按字母顺序倒序保存
		sort.Sort(sort.Reverse(sort.StringSlice(versionLists)))
	}
	return versionLists
}

// GetOnlineOperations 在线模式下，获取服务的operation列表
func GetOnlineOperations(cmd *model.Command) (*OperationList, bool, error) {
	isLocalCache := false
	fileCache := NewFileCache(OperationCacheType, common.GetOperationsMetaPath(cmd.Service, false), &OperationList{}, false)
	fileErr := fileCache.Load()
	if fileErr == nil && !fileCache.IsExpired() {
		if item, ok := fileCache.Data.(*OperationList); ok && item.ApiList != nil {
			isLocalCache = true
			cmd.IsMultipleVersion = item.IsMultiple
			return item, isLocalCache, nil
		}
	}

	remoteOperations, err := GetVersionsAndOperationsFromRemote(cmd)
	if err == nil {
		RefreshLocalCache(cmd.Service, OperationCacheType, remoteOperations)
		return remoteOperations, isLocalCache, nil
	}

	if fileErr == nil && fileCache.IsExpired() {
		fileCache.Write()
		if item, ok := fileCache.Data.(*OperationList); ok && item.ApiList != nil {
			isLocalCache = true
			util.CLIDebug(err.Error())
			util.Warnln(util.GetMessage(util.MSG_GET_OPERATION_METADATA_FROM_REMOTE_FAILED_TIPS))
			return item, isLocalCache, nil
		}
	}
	return nil, isLocalCache, err
}

// GetVersionsAndOperationsFromRemote 远程获取operation列表
func GetVersionsAndOperationsFromRemote(cmd *model.Command) (*OperationList, error) {
	versionList, err := getVersionsFromRemote(cmd)
	if err != nil {
		return nil, err
	}
	return getOperationsFromRemote(cmd, versionList)
}

// 远程获取服务operation列表
func getOperationsFromRemote(cmd *model.Command, versions []string) (*OperationList, error) {
	if cmd.IsMultipleVersion {
		apieOperations, apieErr := getMultipleOperationsFromAPIERemote(cmd, versions)
		// 伙伴云环境暂不支持服务降级
		if apieErr != nil && util.IsElemInSlice(util.Station, util.SupportDowngradeStation) {
			util.CLIDebug("Try to obtain operation list from origin metadata…")
			if originOperations, originErr := getMultipleOperationsFromOriginRemote(cmd, versions); originErr == nil {
				return originOperations, nil
			}
		}
		return apieOperations, apieErr
	}
	apieOperations, apieErr := getNonMultipleOperationsFromAPIERemote(cmd)
	// 伙伴云环境暂不支持服务降级
	if apieErr != nil && util.IsElemInSlice(util.Station, util.SupportDowngradeStation) {
		util.CLIDebug("Try to obtain operation list from origin metadata…")
		if originOperations, originErr := getNonMultipleOperationsFromOriginRemote(cmd); originErr == nil {
			return originOperations, nil
		}
	}
	return apieOperations, apieErr
}

// 从OBS的Origin元数据文件中获取"多版本服务"的Operation列表
func getMultipleOperationsFromOriginRemote(command *model.Command, versions []string) (*OperationList, error) {
	operationList := &OperationList{IsMultiple: command.IsMultipleVersion, ApiList: map[string]OperationDefinition{}}
	if len(versions) == 0 {
		return operationList, util.OpenApiTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_VERSIONS_ERROR))
	}
	var apiListName string
	var operationsUrl string
	var responseBodyBytes []byte
	var err error
	if err := util.RejectPathTraversal(strings.ToLower(command.Service)); err != nil {
		return operationList, err
	}
	for _, currentVersion := range versions {
		apiListName = fmt.Sprintf("apis_%s_origin_cn.json", currentVersion)
		if util.RequestHeaderLang == util.RequestHeaderEn {
			apiListName = fmt.Sprintf("apis_%s_origin_en.json", currentVersion)
		}
		if err := util.RejectPathTraversal(apiListName); err != nil {
			return operationList, err
		}
		operationsUrl = fmt.Sprintf(
			"%slatest/%s/template/%s/%s",
			system.OriginRepoUrl,
			common.OfflineMetaRepo,
			util.EscapeQueryParam(strings.ToLower(command.Service)),
			util.EscapeQueryParam(apiListName),
		)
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

// 从OBS的Origin元数据文件中获取"非多版本服务"的Operation列表
func getNonMultipleOperationsFromOriginRemote(command *model.Command) (*OperationList, error) {
	apiListName := common.ApiListOriginCnFile
	if util.RequestHeaderLang == util.RequestHeaderEn {
		apiListName = common.ApiListOriginEnFile
	}
	operationList := &OperationList{IsMultiple: command.IsMultipleVersion, ApiList: map[string]OperationDefinition{}}
	operationsUrl := fmt.Sprintf("%slatest/%s/template/%s/%s", system.OriginRepoUrl, common.OfflineMetaRepo, util.EscapeQueryParam(strings.ToLower(command.Service)), apiListName)
	responseBodyBytes, err := system.GetOriginFileAndCheckSha(operationsUrl)
	if err != nil {
		return operationList, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
	}
	err = parseOriginOperations(responseBodyBytes, operationList)
	return operationList, err
}

// 调用APIExplorer服务接口，获取"非多版本服务"的Operation列表
func getNonMultipleOperationsFromAPIERemote(command *model.Command) (*OperationList, error) {
	var responseBodyBytes []byte
	var err error
	var offset uint16 // 偏移量
	var apiCount uint16
	util.CLIDebug("ApiListUrl: " + apiListUrl)
	operationList := &OperationList{IsMultiple: command.IsMultipleVersion, ApiList: map[string]OperationDefinition{}}
	for {
		responseBodyBytes, err = sendRequestAndParseForMetaData(fmt.Sprintf("%s?product_short=%s&offset=%v&limit=100",
			apiListUrl, util.EscapeQueryParam(command.Service), offset))
		if err != nil {
			return operationList, util.ApiExplorerTagError(util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error())))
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

// 调用APIExplorer服务接口，获取"多版本服务"的Operation列表
func getMultipleOperationsFromAPIERemote(command *model.Command, versions []string) (*OperationList, error) {
	operationList := &OperationList{IsMultiple: command.IsMultipleVersion, ApiList: map[string]OperationDefinition{}}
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
			responseBodyBytes, err = sendRequestAndParseForMetaData(fmt.Sprintf("%s?product_short=%s&info_version=%s&offset=%v&limit=100",
				apiListUrl, util.EscapeQueryParam(command.Service), currentVersion, offset))
			if err != nil {
				return operationList, util.ApiExplorerTagError(util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error())))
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

// 调用APIExplorer服务接口返回的operation列表信息保存在入参的operationList中
func parseAPIEOperations(bodyByte []byte, operationList *OperationList) (uint16, error) {
	var apiCount uint16
	dataMap := make(map[string]interface{})
	if err := util.ConvertStrToMap(string(bodyByte), &dataMap); err != nil {
		return apiCount, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
	}
	count, isExist := dataMap["count"].(float64)
	if !isExist {
		return apiCount, util.ApiExplorerTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
	}
	if count == 0 {
		return apiCount, nil
	}
	apiCount = uint16(count)
	apiArr, ok := dataMap["api_basic_infos"].([]interface{})
	if !ok {
		return apiCount, util.ApiExplorerTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
	}
	parseOperations(apiArr, operationList)
	return apiCount, nil
}
