// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package cli

import (
	"fmt"
	"sort"
	"strings"

	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
)

// 校验用户传入的服务名是否正确
func isServiceValid(cmd *model.Command) error {
	serviceDefinitionList, err := resource.GetMetaReader().GetAllServices()
	if err != nil {
		return err
	}
	return matchService(cmd, serviceDefinitionList)
}

// 根据用户输入，匹配对应的服务名
func matchService(cmd *model.Command, serviceDefinitionList []model.ServiceDefinition) error {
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
func isOperationValid(cmd *model.Command) (*model.OperationList, error) {
	operations, err := resource.GetMetaReader().GetServiceOperations(cmd)
	if err != nil {
		return nil, err
	}
	return operations, matchOperation(cmd, operations)
}

// 判断传入的api名称是否存在,存在时返回标准api名称(包含版本信息,版本号匹配不区分大小写);否则返回空字符串
func matchOperation(cmd *model.Command, operations *model.OperationList) error {
	if operations == nil || operations.ApiList == nil || len(operations.ApiList) == 0 {
		return util.OpenApiTagError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
	}
	if cmd.Operation == util.NullString {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, cmd.Operation))
	}
	split := strings.Split(cmd.Operation, util.RefSeparator)
	if len(split) > model.MultiOpsStandardLen {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, cmd.Operation))
	}
	// 输入带版本号：直接用展示 key（name/version）匹配，精确匹配优先、大小写不敏感兜底
	if len(split) == model.MultiOpsStandardLen {
		if key := matchDisplayKey(cmd.Operation, operations.ApiList); key != "" {
			cmd.Operation = key
			return nil
		}
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, cmd.Operation))
	}
	// 输入不带版本号：按展示 key 的 name 部分匹配（精确匹配优先、大小写不敏感兜底）
	matchName := ""
	for key := range operations.ApiList {
		name := strings.Split(key, util.RefSeparator)[0]
		if name == split[0] {
			matchName = name
			break
		}
	}
	if matchName == "" {
		for key := range operations.ApiList {
			name := strings.Split(key, util.RefSeparator)[0]
			if strings.EqualFold(name, split[0]) {
				matchName = name
				break
			}
		}
	}
	if matchName == "" {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, cmd.Operation))
	}
	if cmd.IsMultipleVersion {
		// 多版本服务时,无论用户是否输入版本号,都要在operation上拼接版本号,以便后续为获取接口详情时提供版本信息;此处提示用户默认选最新版本
		versions := collectVersionsForName(matchName, operations.ApiList)
		if len(versions) > 1 {
			util.Warnln(util.GetMessageWithThreeParam(util.MSG_MULTIPLE_VERSION_OPERATION_TIPS, cmd.Operation, versions[0], matchName))
		}
		cmd.Operation = combApiAndVersion(matchName, versions[0])
	} else {
		cmd.Operation = matchName
	}
	return nil
}

// matchDisplayKey 用展示 key 匹配：精确匹配优先，大小写不敏感兜底
func matchDisplayKey(target string, apiList map[string]model.OperationDefinition) string {
	for key := range apiList {
		if key == target {
			return key
		}
	}
	for key := range apiList {
		if strings.EqualFold(key, target) {
			return key
		}
	}
	return ""
}

// collectVersionsForName 收集指定 OperationID 下的全部版本（按版本号倒序，最新在前）
func collectVersionsForName(name string, apiList map[string]model.OperationDefinition) []string {
	var versions []string
	for key := range apiList {
		parts := strings.Split(key, util.RefSeparator)
		if len(parts) == 2 && parts[0] == name {
			versions = append(versions, parts[1])
		}
	}
	sort.Sort(sort.Reverse(sort.StringSlice(versions)))
	return versions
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

// 校验获取的region值是否当前接口可用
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
	endpointList, err := resource.GetMetaReader().GetServiceEndpoints(cmd)
	if err != nil {
		return err
	}
	return checkRegionAndAssignHost(cmd, endpointList, currentRegionValue, currentRegionKey)
}

// 判断当前region值是否包含在endpoint列表中;并给command.host赋值region对应的endpoint
func checkRegionAndAssignHost(cmd *model.Command, endpoints *model.EndpointList, currentRegionValue, currentRegionKey string) error {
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
func regionErrorMessage(endpoints *model.EndpointList, currentRegionKey string) error {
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
func getRegionsFromEndpoints(endpoints *model.EndpointList) []string {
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
