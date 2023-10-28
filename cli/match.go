// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package cli

import (
	"fmt"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
	"strings"
)

// 校验用户传入的服务名是否正确
func isServiceValid(cmd *model.Command) error {
	if resource.IsOffline(cmd) {
		return isServiceValidForOffline(cmd)
	}
	return isServiceValidForOnline(cmd)
}

// 校验离线模式下，用户传入的服务名是否正确
func isServiceValidForOffline(cmd *model.Command) error {
	serviceDefinitionList, err := resource.GetOfflineServices()
	if err != nil {
		return err
	}
	return matchService(cmd, serviceDefinitionList)
}

// 校验在线模式下，用户传入的服务名是否正确
func isServiceValidForOnline(cmd *model.Command) error {
	serviceDefinitionList, isLocalCache, err := resource.GetOnlineServices()
	if err != nil {
		return err
	}
	err = matchService(cmd, serviceDefinitionList)
	if err == nil || !isLocalCache {
		return err
	}
	serviceDefinitionList, err = resource.GetServicesFromRemote()
	if err != nil {
		return err
	}
	resource.RefreshServiceLocalCache(common.GetServicesMetaPath(false), serviceDefinitionList)
	return matchService(cmd, serviceDefinitionList)
}

// 根据用户输入，匹配对应的服务名
func matchService(cmd *model.Command, serviceDefinitionList []resource.ServiceDefinition) error {
	for _, serviceDefinition := range serviceDefinitionList {
		if strings.EqualFold(cmd.Service, serviceDefinition.Service.Text) {
			config.IsGlobalService = serviceDefinition.IsGlobal
			cmd.Service = serviceDefinition.Service.Text
			cmd.ServiceCategory = serviceDefinition.Category
			return nil
		}
	}
	return util.UseTagError(util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, cmd.Service))
}

// 校验用户传入的接口名是否正确
func isOperationValid(cmd *model.Command) (*resource.OperationList, error) {
	if resource.IsOffline(cmd) {
		return isOperationValidForOffline(cmd)
	}
	return isOperationValidForOnline(cmd)
}

// 校验离线模式下，用户传入的接口名是否正确
func isOperationValidForOffline(cmd *model.Command) (*resource.OperationList, error) {
	operations, err := resource.GetOfflineOperations(cmd)
	if err != nil {
		return nil, err
	}
	return operations, matchOperation(cmd, operations)
}

// 校验在线模式下，用户传入的接口名是否正确
func isOperationValidForOnline(cmd *model.Command) (*resource.OperationList, error) {
	operations, isLocalCache, err := resource.GetOnlineOperations(cmd)
	if err != nil {
		return nil, err
	}
	err = matchOperation(cmd, operations)
	if err == nil || !isLocalCache {
		return operations, err
	}
	operations, err = resource.GetVersionsAndOperationsFromRemote(cmd)
	if err != nil {
		return nil, err
	}
	resource.RefreshLocalCache(cmd.Service, resource.OperationCacheType, operations)
	return operations, matchOperation(cmd, operations)
}

// 判断传入的api名称是否存在,存在时返回标准api名称(包含版本信息,版本号匹配不区分大小写);否则返回空字符串
func matchOperation(cmd *model.Command, operations *resource.OperationList) error {
	if operations == nil || operations.ApiList == nil || len(operations.ApiList) == 0 {
		return util.OpenApiTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
	}
	split := strings.Split(cmd.Operation, util.RefSeparator)
	if len(split) == 0 || len(split) > resource.MultiOpsStandardLen {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, cmd.Operation))
	}
	opeDef, ok := operations.ApiList[strings.ToLower(split[0])]
	if !ok {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, cmd.Operation))
	}
	if len(split) == 1 {
		if cmd.IsMultipleVersion {
			// 多版本服务时,无论用户是否输入版本号,都要在operation上拼接版本号,以便后续为获取接口详情时提供版本信息;此处提示用户默认选最新版本
			if len(opeDef.Versions) > 1 {
				util.Warnln(util.GetMessageWithThreeParam(util.MSG_MULTIPLE_VERSION_OPERATION_TIPS, cmd.Operation, opeDef.Versions[0], opeDef.Name))
			}
			cmd.Operation = combApiAndVersion(opeDef.Name, opeDef.Versions[0])
		} else {
			cmd.Operation = opeDef.Name
		}
		return nil
	}
	// 输入接口名+版本号：接口名&版本号匹配，返回"接口名/版本号"
	for _, currentVersion := range opeDef.Versions {
		if strings.EqualFold(currentVersion, split[1]) {
			cmd.Operation = combApiAndVersion(opeDef.Name, currentVersion)
			return nil
		}
	}
	return util.UseTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, cmd.Operation))
}

// 分别校验服务名和接口名是否正确
func checkServiceAndOperation(ctx *model.Context) bool {
	if ctx.Command == nil {
		return false
	}
	if err := isServiceValid(ctx.Command); err != nil {
		util.Errorln(err)
		fmt.Println()
		util.Infoln(util.GetMessageWithThreeParam(util.MSG_CLI_HELP_TIPS, util.CliShortName, util.CliName, util.CliShortName))
		return false
	}
	util.SetCliLoggerFormat(ctx.Command.Service, util.NullString)
	if ctx.Command.Operation == util.NullString {
		if len(ctx.InputParams) == 0 || ctx.Command.GetHelp() {
			printHelpInfo(ctx.Command, ctx.Write)
			return false
		}
		util.Errorln(util.UseTagError(util.GetMessage(util.MSG_OPERATION_NOT_INPUTED_ERROR)))
		fmt.Println()
		util.Infoln(util.GetMessageWithTwoParam(util.MSG_SERVICE_HELP_TIPS, util.CliShortName, ctx.Command.Service))
		return false
	}
	if operations, err := isOperationValid(ctx.Command); err != nil {
		util.Errorln(err)
		fmt.Println()
		AssociationService(ctx.Write, ctx.Command, operations)
		return false
	}
	util.SetCliLoggerFormat(ctx.Command.Service, ctx.Command.Operation)
	return true
}

// 校验获取的region是否当前接口可用
func isRegionValid(cmd *model.Command, currentRegionValue, currentRegionKey string) error {
	if currentRegionValue == util.NullString {
		if cmd.GetHelp() || cmd.GetSkeleton() {
			return nil
		}
		if currentRegionKey != util.NullString {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, currentRegionKey))
		}
		return util.UseTagError(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIPS))
	}
	if resource.IsOffline(cmd) {
		return isRegionValidForOffline(cmd, currentRegionValue, currentRegionKey)
	}
	return isRegionValidForOnline(cmd, currentRegionValue, currentRegionKey)
}

// 离线模式，校验获取的region值是否当前接口可用
func isRegionValidForOffline(cmd *model.Command, currentRegionValue, currentRegionKey string) error {
	endpointList, err := resource.GetOfflineEndpoints(cmd)
	if err != nil {
		return err
	}
	return checkRegionAndAssignHost(cmd, endpointList, currentRegionValue, currentRegionKey)
}

// 在线模式，校验获取的region是否当前接口可用
func isRegionValidForOnline(cmd *model.Command, currentRegionValue, currentRegionKey string) error {
	endpointList, isLocal, err := resource.GetOnlineEndpoints(cmd)
	if err != nil {
		return err
	}
	err = checkRegionAndAssignHost(cmd, endpointList, currentRegionValue, currentRegionKey)
	if err == nil || !isLocal {
		return err
	}
	remoteEndpointList, err := resource.GetEndpointsFromRemote(cmd)
	if err != nil {
		return err
	}
	resource.RefreshLocalCache(cmd.Service, resource.EndpointCacheType, remoteEndpointList)
	return checkRegionAndAssignHost(cmd, remoteEndpointList, currentRegionValue, currentRegionKey)
}

// 判断当前region值是否包含在endpoint列表中;并给command.host赋值region对应的endpoint
func checkRegionAndAssignHost(cmd *model.Command, endpoints *resource.EndpointList, currentRegionValue, currentRegionKey string) error {
	if endpoints == nil || len(endpoints.GroupList) == 0 {
		return util.OpenApiTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR))
	}
	for _, definition := range endpoints.GroupList {
		if definition.Region == currentRegionValue {
			cmd.HostList = definition.Endpoints
			return nil
		}
	}
	return regionErrorMessage(endpoints, currentRegionKey)
}

// 获取region报错信息
func regionErrorMessage(endpoints *resource.EndpointList, currentRegionKey string) error {
	regions := getRegionsFromEndpoints(endpoints)
	if currentRegionKey != util.NullString {
		// 如果有cli-region标识/region的值来自于配置项，提示cli-region参数不正确
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED,
			currentRegionKey, util.NewlineSeparator+strings.Join(regions, util.NewlineSeparator)))
	}
	return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED,
		util.NewlineSeparator+strings.Join(regions, util.NewlineSeparator)))
}

// 解析endpoint列表，从中获取region列表
func getRegionsFromEndpoints(endpoints *resource.EndpointList) []string {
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
