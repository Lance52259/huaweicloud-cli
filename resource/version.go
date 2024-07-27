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

// 在线模式下，远程获取服务版本号
func getVersionsFromRemote(cmd *model.Command) ([]string, error) {
	apieVersionList, apieErr := getVersionsFromAPIERemote(cmd)
	// 伙伴云环境暂不支持服务降级
	if apieErr != nil && util.IsElemInSlice(util.Station, util.SupportDowngradeStation) {
		util.CLIDebug("Try to obtain version list from origin metadata…")
		if originVersionList, originErr := getVersionsFromOriginRemote(cmd); originErr == nil {
			return originVersionList, nil
		}
	}
	return apieVersionList, apieErr
}

// 从OBS的Origin元数据文件中远程获取version列表
func getVersionsFromOriginRemote(command *model.Command) ([]string, error) {
	versionListName := common.VersionsOriginCnFile
	if util.RequestHeaderLang == util.RequestHeaderEn {
		versionListName = common.VersionsOriginEnFile
	}
	versionsUrl := fmt.Sprintf("%slatest/metaOrigin/template/%s/%s", system.OriginRepoUrl, util.EscapeQueryParam(strings.ToLower(command.Service)), versionListName)
	responseBodyBytes, err := system.GetOriginFileAndCheckSha(versionsUrl)
	if err != nil {
		return nil, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, err.Error()))
	}
	return parseOriginVersions(command, responseBodyBytes)
}

// 调用APIExplorer服务接口，远程获取服务版本号
func getVersionsFromAPIERemote(command *model.Command) ([]string, error) {
	var responseBodyBytes []byte
	var err error
	var offset uint16 // 偏移量
	util.CLIDebug("VersionListUrl: " + versionListUrl)
	definition := &VersionDefinition{}
	for {
		responseBodyBytes, err = sendRequestAndParseForMetaData(fmt.Sprintf("%s?productshort=%s&offset=%v&limit=100",
			versionListUrl, util.EscapeQueryParam(command.Service), offset))
		if err != nil {
			return nil, util.ApiExplorerTagError(util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, err.Error())))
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

// 解析调用APIExplorer服务接口远程获取的version列表
func parseAPIEVersions(bodyByte []byte, versionList *VersionDefinition) (uint16, error) {
	dataMap := make(map[string]interface{})
	if err := util.ConvertStrToMap(string(bodyByte), &dataMap); err != nil {
		return 0, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, err.Error()))
	}
	if versionList.Count == 0 {
		count, isExist := dataMap["count"]
		if !isExist {
			return 0, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "Response body does not contain 'count' field."))
		}
		num, ok := count.(float64)
		if !ok {
			return 0, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "The value of 'count' in the response body is not float64 type."))
		}
		versionList.Count = uint16(num)

		isMultipleVersion, isExist := dataMap["is_multiple_version"]
		if !isExist {
			return 0, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "Response body does not contain 'is_multiple_version' field."))
		}
		isMultiple, ok := isMultipleVersion.(bool)
		if !ok {
			return 0, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "The value of 'is_multiple_version' in the response body is not bool type."))
		}
		versionList.IsMultipleVersion = isMultiple
	}
	versions, ok := dataMap["versions"]
	if !ok {
		return 0, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "Response body does not contain 'versions' field."))
	}
	versionsArr, ok := versions.([]interface{})
	if !ok {
		return 0, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "The value of 'versions' in the response body is not an array."))
	}
	versionList.Versions = append(versionList.Versions, versionsArr...)
	return versionList.Count, nil
}

// 离线模式下，从离线的Origin元数据文件中读取version列表
func loadVersionsFromOriginOffline(command *model.Command) ([]string, error) {
	originVersionsName := common.VersionsOriginCnFile
	if util.RequestHeaderLang == util.RequestHeaderEn {
		originVersionsName = common.VersionsOriginEnFile
	}
	offlineFileBytes, err := system.GetOriginOfflineFile(common.GetFullFileName(command.Service, originVersionsName), false)
	if err != nil {
		return nil, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, err.Error()))
	}
	return parseOriginVersions(command, offlineFileBytes)
}

// 解析从OBS的Origin文件获取的version列表
func parseOriginVersions(command *model.Command, responseBodyBytes []byte) ([]string, error) {
	var versionList []string
	dataMap := make(map[string]interface{})
	if err := util.ConvertStrToMap(string(responseBodyBytes), &dataMap); err != nil {
		return versionList, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, err.Error()))
	}
	if isMultipleVersion, ok := dataMap["is_multiple_version"]; ok {
		if multiple, ok := isMultipleVersion.(bool); ok {
			command.IsMultipleVersion = multiple
		}
	}
	if versions, ok := dataMap["versions"]; ok {
		if versionSlice, ok := versions.([]interface{}); ok {
			versionList = parseVersions(versionSlice)
		}
	}
	return versionList, nil
}

// 从获取version列表的返回体中取出version列表
func parseVersions(versions []interface{}) []string {
	var versionList []string
	for _, versionStruct := range versions {
		versionMap, ok := versionStruct.(map[string]interface{})
		if !ok {
			continue
		}
		version, ok := versionMap["name"]
		if !ok {
			continue
		}
		if versionStr, ok := version.(string); ok {
			versionList = append(versionList, versionStr)
		}
	}
	// 按字母顺序倒序保存
	sort.Sort(sort.Reverse(sort.StringSlice(versionList)))
	return versionList
}
