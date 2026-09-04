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

// GetApiDetails 获取服务的接口详情
func GetApiDetails(command *model.Command) error {
	var apiDef *ApiDefinition
	var err error
	if IsOffline(command) {
		apiDef, err = getOfflineApiDetails(command)
	} else {
		apiDef, err = getOnlineApiDetails(command)
	}
	if err != nil {
		return err
	}
	command.Description = apiDef.Description
	command.Params = apiDef.Params
	command.Request = apiDef.Request
	return nil
}

// 离线模式下，获取api详情信息
func getOfflineApiDetails(command *model.Command) (*ApiDefinition, error) {
	operationSplits := strings.Split(command.Operation, util.RefSeparator)
	yamlName, err := getYamlName(operationSplits, command.IsMultipleVersion, false)
	if err != nil {
		return nil, err
	}
	apiDetailPath := common.GetFullFileName(command.Service, yamlName)
	fileCache := NewFileCache(ParamCacheType, apiDetailPath, &ApiDefinition{}, false)
	fileErr := fileCache.Load()
	if fileErr == nil && fileCache.Data.(*ApiDefinition).isNewEnough() {
		return fileCache.Data.(*ApiDefinition), nil
	}

	remoteApiDef, err := loadApiDetailsFromOriginOffline(command, operationSplits)
	if err != nil {
		return nil, err
	}
	remoteApiDef.CLIVersion = util.CliVersion
	if util.MakeDirIfNotExist(common.GetServicePath(command.Service)) == nil {
		newCache := NewFileCache(ParamCacheType, apiDetailPath, remoteApiDef, true)
		newCache.Write()
	}
	return remoteApiDef, nil
}

// 离线模式下，读取并解析本地Origin离线文件，获取api详情信息
func loadApiDetailsFromOriginOffline(command *model.Command, operationSplits []string) (*ApiDefinition, error) {
	yamlName, err := getYamlName(operationSplits, command.IsMultipleVersion, true)
	if err != nil {
		return nil, err
	}
	apiDetailPath := common.GetFullFileName(command.Service, yamlName)
	offlineFileBytes, err := system.GetOriginOfflineFile(apiDetailPath, false)
	if err != nil {
		return nil, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, err.Error()))
	}
	return parseApiDetailsData(offlineFileBytes)
}

// 根据接口名，语言拼接本地yaml文件的文件名
func getYamlName(operation []string, isMultiple, offlineFlag bool) (string, error) {
	if isMultiple {
		if len(operation) < MultiOpsStandardLen {
			// 如果服务是多版本服务，则接口调用时必须传入版本信息
			return util.NullString, util.UseTagError(util.GetMessage(util.MSG_NO_API_VERSION_ERROR))
		}
		// 只有"多版本服务"的文件名才需要拼接版本号；若给"非多版本服务"拼接了版本号,反而无法拿到对应文件
		// 入参的版本中可能存在“:”, 不能把“:”作为文件名的一部分，所以将版本信息的“:”全部替换
		if offlineFlag {
			return fmt.Sprintf("%s_%s_origin_%s.yaml", operation[0], strings.ReplaceAll(operation[1], util.Colon, util.AtSign), util.GetLangFormHeaderLang()), nil
		}
		return fmt.Sprintf("%s_%s_%s.yaml", operation[0], strings.ReplaceAll(operation[1], util.Colon, util.AtSign), util.GetLangFormHeaderLang()), nil
	}
	if offlineFlag {
		return fmt.Sprintf("%s_origin_%s.yaml", operation[0], util.GetLangFormHeaderLang()), nil
	}
	return fmt.Sprintf("%s_%s.yaml", operation[0], util.GetLangFormHeaderLang()), nil
}

// 在线模式下，获取api详情信息
func getOnlineApiDetails(command *model.Command) (*ApiDefinition, error) {
	operationSplits := strings.Split(command.Operation, util.RefSeparator)
	yamlName, err := getYamlName(operationSplits, command.IsMultipleVersion, false)
	if err != nil {
		return nil, err
	}
	yamlPath := common.GetFullFileName(command.Service, yamlName)
	fileCache := NewFileCache(ParamCacheType, yamlPath, &ApiDefinition{}, false)
	fileErr := fileCache.Load()
	if fileErr == nil && apiDefinitionValid(fileCache) {
		return fileCache.Data.(*ApiDefinition), nil
	}

	remoteApiDef, err := getApiDetailsFromRemote(command, operationSplits)
	if err == nil {
		remoteApiDef.CLIVersion = util.CliVersion
		if util.MakeDirIfNotExist(common.GetServicePath(command.Service)) == nil {
			newCache := NewFileCache(ParamCacheType, yamlPath, remoteApiDef, true)
			newCache.Write()
		}
		return remoteApiDef, nil
	}

	if fileErr == nil && fileCache.IsExpired() {
		fileCache.Write()
		util.CLIDebug(err.Error())
		util.Warnln(util.GetMessage(util.MSG_GET_API_DETAIL_METADATA_FROM_REMOTE_FAILED_TIPS))
		return fileCache.Data.(*ApiDefinition), nil
	}

	return nil, err
}

// 校验反序列化的apiDefinition数据是否可用
func apiDefinitionValid(fileCache *FileCache) bool {
	if fileCache.IsExpired() {
		return false
	}
	return fileCache.Data.(*ApiDefinition).isNewEnough()
}

// 在线模式下，远程获取api详情信息
func getApiDetailsFromRemote(command *model.Command, operationSplits []string) (*ApiDefinition, error) {
	apieApiDefinition, apieErr := getApiDetailFromAPIERemote(command, operationSplits)
	// 伙伴云环境暂不支持服务降级
	if apieErr != nil && util.IsElemInSlice(util.Station, util.SupportDowngradeStation) {
		util.CLIDebug("Try to obtain API details from origin metadata…")
		if originApiDefinition, originErr := getApiDetailsFromOriginRemote(command, operationSplits); originErr == nil {
			return originApiDefinition, nil
		}
	}
	return apieApiDefinition, apieErr
}

// 从OBS的Origin元数据文件中远程获取operation详情信息
func getApiDetailsFromOriginRemote(command *model.Command, operationSplits []string) (*ApiDefinition, error) {
	apiDetailName, err := getYamlName(operationSplits, command.IsMultipleVersion, true)
	if err != nil {
		return nil, err
	}
	if err := util.RejectPathTraversal(apiDetailName); err != nil {
		return nil, err
	}
	if err := util.RejectPathTraversal(strings.ToLower(command.Service)); err != nil {
		return nil, err
	}
	apiDetailUrl := fmt.Sprintf(
		"%slatest/metaOrigin/template/%s/%s",
		system.OriginRepoUrl,
		util.EscapeQueryParam(strings.ToLower(command.Service)),
		util.EscapeQueryParam(apiDetailName),
	)
	responseBodyBytes, err := system.GetOriginFileAndCheckSha(apiDetailUrl)
	if err != nil {
		return nil, util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, err.Error()))
	}
	return parseApiDetailsData(responseBodyBytes)
}

// 调用APIExplorer服务接口,远程获取api参数列表
func getApiDetailFromAPIERemote(command *model.Command, operationSplits []string) (*ApiDefinition, error) {
	detailUrl := fmt.Sprintf("%s?product_short=%s&name=%s", apiUrl,
		util.EscapeQueryParam(command.Service), operationSplits[0])
	if len(operationSplits) == 2 {
		detailUrl = detailUrl + AddSign + "info_version=" + operationSplits[1]
	}
	util.CLIDebug("ApiDetailUrl: " + detailUrl)
	responseBodyBytes, err := sendRequestAndParseForMetaData(detailUrl)
	if err != nil {
		return nil, util.ApiExplorerTagError(util.ResetErrorMessage(err, util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, err.Error())))
	}
	return parseApiDetailsData(responseBodyBytes)
}

// 解析接口详情信息的返回体
func parseApiDetailsData(responseBodyByte []byte) (*ApiDefinition, error) {
	dataMap := make(map[string]interface{})
	if err := util.ConvertStrToMap(string(responseBodyByte), &dataMap); err != nil {
		return nil, util.ApiExplorerTagError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, err.Error()))
	}
	return getApiDefinition(dataMap)
}

// 最新版本的API不带 version 标志,旧的API带上version标志 例如 createInstance 有三个版本
// 最新的为 createInstance,旧版本分别为createInstanceV2,createInstanceV1
func getApiDefinition(apiDefMap map[string]interface{}) (*ApiDefinition, error) {
	if isOpenApiV3(apiDefMap) {
		return parseAndReturnApiDefinitionV3(apiDefMap)
	}
	return parseAndReturnApiDefinitionV2(apiDefMap)
}

func isOpenApiV3(resultMap map[string]interface{}) bool {
	versionStr, ok := resultMap[model.VersionOperate].(string)
	if !ok {
		return false
	}
	return strings.Split(versionStr, util.Separator)[0] == openApiV3
}
