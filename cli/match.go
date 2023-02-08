// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package cli

import (
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"strings"
)

// 校验用户传入的服务名是否正确
func isServiceValid(command *model.Command) error {
	if command.Conf != nil && command.Conf.Configuration.Offline == util.TrueStr {
		return isServiceValidForOffline(command)
	}
	return isServiceValidForOnline(command)
}

// 校验离线模式下，用户传入的服务名是否正确
func isServiceValidForOffline(command *model.Command) error {
	serviceDefinitionList, err := getOfflineServices()
	if err != nil {
		return err
	}
	return matchService(command, serviceDefinitionList)
}

// 校验在线模式下，用户传入的服务名是否正确
func isServiceValidForOnline(command *model.Command) error {
	serviceDefinitionList, isLocalCache, err := getOnlineServices()
	if err != nil {
		return err
	}
	err = matchService(command, serviceDefinitionList)
	if err == nil || !isLocalCache {
		return err
	}
	serviceDefinitionList, err = getServicesFromRemote()
	if err != nil {
		return err
	}
	meta.RefreshServiceLocalCache(meta.GetServicesMetaPath(false), serviceDefinitionList)
	return matchService(command, serviceDefinitionList)
}

// 根据用户输入，匹配对应的服务名
func matchService(command *model.Command, serviceDefinitionList []meta.ServiceDefinition) error {
	for _, serviceDefinition := range serviceDefinitionList {
		if strings.EqualFold(command.Service, serviceDefinition.Service.Text) {
			config.IsGlobalService = serviceDefinition.IsGlobal
			command.Service = serviceDefinition.Service.Text
			command.ServiceCategory = serviceDefinition.Category
			return nil
		}
	}
	return util.UseTagError(util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, command.Service))
}

// 校验用户传入的接口名是否正确
func isOperationValid(command *model.Command) (*meta.OperationList, error) {
	if command.Conf != nil && command.Conf.Configuration.Offline == util.TrueStr {
		return isOperationValidForOffline(command)
	}
	return isOperationValidForOnline(command)
}

// 校验离线模式下，用户传入的接口名是否正确
func isOperationValidForOffline(command *model.Command) (*meta.OperationList, error) {
	operations, err := getOfflineOperations(command)
	if err != nil {
		return nil, err
	}
	return operations, matchOperation(command, operations)
}

// 校验在线模式下，用户传入的接口名是否正确
func isOperationValidForOnline(command *model.Command) (*meta.OperationList, error) {
	operations, isLocalCache, err := getOnlineOperations(command)
	if err != nil {
		return nil, err
	}
	err = matchOperation(command, operations)
	if err == nil || !isLocalCache {
		return operations, err
	}
	operations, err = getVersionsAndOperationsFromRemote(command)
	if err != nil {
		return nil, err
	}
	meta.RefreshLocalCache(command.Service, meta.OperationCacheType, operations)
	return operations, matchOperation(command, operations)
}

// 判断传入的api名称是否存在,存在时返回标准api名称(包含版本信息,版本号匹配不区分大小写);否则返回空字符串
func matchOperation(command *model.Command, operations *meta.OperationList) error {
	if operations == nil || operations.ApiList == nil || len(operations.ApiList) == 0 {
		return util.OpenApiTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
	}
	split := strings.Split(command.Operation, util.RefSeparator)
	if len(split) == 0 || len(split) > MultiOpsStandardLen {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, command.Operation))
	}
	opeDef, ok := operations.ApiList[strings.ToLower(split[0])]
	if !ok {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, command.Operation))
	}
	if len(split) == 1 {
		if command.IsMultipleVersion {
			// 多版本服务时,无论用户是否输入版本号,都要在operation上拼接版本号,以便后续为获取接口详情时提供版本信息;此处提示用户默认选最新版本
			if len(opeDef.Versions) > 1 {
				util.Warnln(util.GetMessageWithThreeParam(util.MSG_MULTIPLE_VERSION_OPERATION_TIP, command.Operation, opeDef.Versions[0], opeDef.Name))
			}
			command.Operation = combApiAndVersion(opeDef.Name, opeDef.Versions[0])
		} else {
			command.Operation = opeDef.Name
		}
		return nil
	}
	// 输入接口名+版本号：接口名&版本号匹配，返回"接口名/版本号"
	for _, currentVersion := range opeDef.Versions {
		if strings.EqualFold(currentVersion, split[1]) {
			command.Operation = combApiAndVersion(opeDef.Name, currentVersion)
			return nil
		}
	}
	return util.UseTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, command.Operation))
}

// 分别校验服务名和接口名是否正确
func checkServiceAndOperation(context *model.Context) bool {
	if context.Command == nil {
		return false
	}
	if err := isServiceValid(context.Command); err != nil {
		util.Errorln(err)
		fmt.Println()
		util.Warnln(util.GetMessageWithThreeParam(util.MSG_HCLOUD_HELP_TIP, util.CliShortName, util.CliName, util.CliShortName))
		return false
	}
	util.SetCliLoggerFormat(context.Command.Service, util.NullString)
	if context.Command.Operation == util.NullString {
		if len(context.InputParams) == 0 || context.Command.IsHelp {
			printHelpInfo(context.Command, context.Write)
			return false
		}
		util.Errorln(util.UseTagError(util.GetMessage(util.MSG_OPERATION_NOT_INPUTED_ERROR)))
		fmt.Println()
		util.Warnln(util.GetMessageWithTwoParam(util.MSG_SERVICE_HELP_TIP, util.CliShortName, context.Command.Service))
		return false
	}
	if operations, err := isOperationValid(context.Command); err != nil {
		util.Errorln(err)
		fmt.Println()
		AssociationService(context.Write, context.Command, operations)
		return false
	}
	util.SetCliLoggerFormat(context.Command.Service, context.Command.Operation)
	return true
}

// 校验获取的region是否当前接口可用
func isRegionValid(command *model.Command, currentRegionValue, currentRegionKey string) error {
	if currentRegionValue == util.NullString {
		if command.IsHelp {
			return nil
		}
		if currentRegionKey != util.NullString {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, currentRegionKey))
		}
		return util.UseTagError(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIP))
	}
	if command.Conf != nil && command.Conf.Configuration.Offline == util.TrueStr {
		return isRegionValidForOffline(command, currentRegionValue, currentRegionKey)
	}
	return isRegionValidForOnline(command, currentRegionValue, currentRegionKey)
}

// 离线模式，校验获取的region值是否当前接口可用
func isRegionValidForOffline(command *model.Command, currentRegionValue, currentRegionKey string) error {
	endpointList, err := getOfflineEndpoints(command)
	if err != nil {
		return err
	}
	return checkRegionAndAssignHost(command, endpointList, currentRegionValue, currentRegionKey)
}

// 在线模式，校验获取的region是否当前接口可用
func isRegionValidForOnline(command *model.Command, currentRegionValue, currentRegionKey string) error {
	endpointList, isLocal, err := getOnlineEndpoints(command)
	if err != nil {
		return err
	}
	err = checkRegionAndAssignHost(command, endpointList, currentRegionValue, currentRegionKey)
	if err == nil || !isLocal {
		return err
	}
	remoteEndpointList, err := getEndpointsFromRemote(command)
	if err != nil {
		return err
	}
	meta.RefreshLocalCache(command.Service, meta.EndpointCacheType, remoteEndpointList)
	return checkRegionAndAssignHost(command, remoteEndpointList, currentRegionValue, currentRegionKey)
}

// 判断当前region值是否包含在endpoint列表中;并给command.host赋值region对应的endpoint
func checkRegionAndAssignHost(command *model.Command, endpoints *meta.EndpointList, currentRegionValue, currentRegionKey string) error {
	if endpoints == nil || len(endpoints.GroupList) == 0 {
		return util.OpenApiTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR))
	}
	for _, definition := range endpoints.GroupList {
		if definition.Region == currentRegionValue {
			command.Host = definition.Endpoint
			return nil
		}
	}
	return regionErrorMessage(endpoints, currentRegionKey)
}

// 获取region报错信息
func regionErrorMessage(endpoints *meta.EndpointList, currentRegionKey string) error {
	regions := getRegionsFromEndpoints(endpoints)
	if currentRegionKey != util.NullString {
		// 如果有cli-region标识/region的值来自于配置项，提示cli-region参数不正确
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED,
			currentRegionKey, util.NewlineSeparator+strings.Join(regions, util.NewlineSeparator)))
	}
	return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED,
		util.NewlineSeparator+strings.Join(regions, util.NewlineSeparator)))
}
