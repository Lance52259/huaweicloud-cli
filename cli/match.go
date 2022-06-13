// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package cli

import (
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "strings"
)

// 校验用户传入的服务名是否正确
func isServiceValid(command *Command) error {
    if util.Offline == util.TrueStr {
        return isServiceValidForOffline(command)
    }
    return isServiceValidForOnline(command)
}

// 校验离线模式下，用户传入的服务名是否正确
func isServiceValidForOffline(command *Command) error {
    serviceDefinitionList, err := getOfflineServices()
    if err != nil {
        util.CliLogError(err)
        return err
    }
    return matchService(command, serviceDefinitionList)
}

// 校验在线模式下，用户传入的服务名是否正确
func isServiceValidForOnline(command *Command) error {
    serviceDefinitionList, isLocalCache, err := getOnlineServices(command.isAutoComplete)
    if err != nil {
        util.CliLogError(err)
        return err
    }
    err = matchService(command, serviceDefinitionList)
    if err == nil || !isLocalCache {
        return err
    }
    serviceDefinitionList, err = getServicesFromRemote()
    if err != nil {
        util.CliLogError(err)
        return err
    }
    meta.RefreshServiceLocalCache(meta.GetServicesMetaPath(false), serviceDefinitionList)
    return matchService(command, serviceDefinitionList)
}

// 根据用户输入，匹配对应的服务名
func matchService(command *Command, serviceDefinitionList []meta.ServiceDefinition) error {
    for _, serviceDefinition := range serviceDefinitionList {
        if strings.EqualFold(command.service, serviceDefinition.Service.Text) {
            config.IsGlobalService = serviceDefinition.IsGlobal
            command.service = serviceDefinition.Service.Text
            command.serviceCategory = serviceDefinition.Category
            return nil
        }
    }
    return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, command.service))
}

// 校验用户传入的接口名是否正确
func isOperationValid(command *Command) (*meta.OperationList, error) {
    if util.Offline == util.TrueStr {
        return isOperationValidForOffline(command)
    }
    return isOperationValidForOnline(command)
}

// 校验离线模式下，用户传入的接口名是否正确
func isOperationValidForOffline(command *Command) (*meta.OperationList, error) {
    operations, err := getOfflineOperations(command)
    if err != nil {
        util.CliLogError(err)
        return nil, err
    }
    return operations, matchOperation(command, operations)
}

// 校验在线模式下，用户传入的接口名是否正确
func isOperationValidForOnline(command *Command) (*meta.OperationList, error) {
    operations, isLocalCache, err := getOnlineOperations(command)
    if err != nil {
        util.CliLogError(err)
        return nil, err
    }
    err = matchOperation(command, operations)
    if err == nil || !isLocalCache {
        return operations, err
    }
    operations, err = getVersionsAndOperationsFromRemote(command)
    if err != nil {
        util.CliLogError(err)
        return nil, err
    }
    meta.RefreshLocalCache(command.service, meta.OperationCacheType, operations)
    return operations, matchOperation(command, operations)
}

// 判断传入的api名称是否存在,存在时返回标准api名称(包含版本信息,版本号匹配不区分大小写);否则返回空字符串
func matchOperation(command *Command, operations *meta.OperationList) error {
    if operations == nil || operations.ApiList == nil || len(operations.ApiList) == 0 {
        return util.OpenApiError.FormatError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
    }
    split := strings.Split(command.operation, util.RefSeparator)
    if len(split) == 0 || len(split) > MultiOperStandardLen {
        return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, command.operation))
    }
    opeDef, ok := operations.ApiList[strings.ToLower(split[0])]
    if !ok {
        return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, command.operation))
    }
    if len(split) == 1 {
        if command.isMultiple {
            // 多版本服务时,无论用户是否输入版本号,都要在operation上拼接版本号,以便后续为获取接口详情时提供版本信息;此处提示用户默认选最新版本
            if !command.isAutoComplete && len(opeDef.Versions) > 1 {
                util.Warnln(util.GetMessageWithThreeParam(util.MSG_MULTIPLE_VERSION_OPERATION_TIP, command.operation, opeDef.Versions[0], opeDef.Name))
            }
            command.operation = combApiAndVersion(opeDef.Name, opeDef.Versions[0])
        } else {
            command.operation = opeDef.Name
        }
        return nil
    }
    // 输入接口名+版本号：接口名&版本号匹配，返回"接口名/版本号"
    for _, currentVersion := range opeDef.Versions {
        if strings.EqualFold(currentVersion, split[1]) {
            command.operation = combApiAndVersion(opeDef.Name, currentVersion)
            return nil
        }
    }
    return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, command.operation))
}

// 分别校验服务名和接口名是否正确
func checkServiceAndOperation(context *Context) bool {
    if context.command == nil {
        return false
    }
    if err := isServiceValid(context.command); err != nil {
        util.Errorln(err)
        fmt.Println()
        util.Warnln(util.GetMessageWithThreeParam(util.MSG_HCLOUD_HELP_TIP, util.CliShortName, util.CliName, util.CliShortName))
        return false
    }
    util.SetCliLoggerFormat(context.command.service, util.NullString)
    if context.command.operation == util.NullString {
        if len(context.inputParams) == 0 || context.command.isHelp {
            context.command.help(context.inputParams, context.Write)
            return false
        }
        util.UseError.Errorln(util.GetMessage(util.MSG_OPERATION_NOT_INPUTED_ERROR))
        fmt.Println()
        util.Warnln(util.GetMessageWithTwoParam(util.MSG_SERVICE_HELP_TIP, util.CliShortName, context.command.service))
        return false
    }
    if operations, err := isOperationValid(context.command); err != nil {
        util.Errorln(err)
        fmt.Println()
        AssociationService(context.Write, context.command, operations)
        return false
    }
    util.SetCliLoggerFormat(context.command.service, context.command.operation)
    return true
}

// 校验获取的region是否当前接口可用
func isRegionValid(command *Command, currentRegionValue, currentRegionKey string) error {
    if currentRegionValue == util.NullString {
        if command.isHelp {
            return nil
        }
        if currentRegionKey != util.NullString {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, currentRegionKey))
        }
        return util.UseError.FormatError(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIP))
    }
    if util.Offline == util.TrueStr {
        return isRegionValidForOffline(command, currentRegionValue, currentRegionKey)
    }
    return isRegionValidForOnline(command, currentRegionValue, currentRegionKey)
}

// 离线模式，校验获取的region值是否当前接口可用
func isRegionValidForOffline(command *Command, currentRegionValue, currentRegionKey string) error {
    endpointList, err := getOfflineEndpoints(command)
    if err != nil {
        util.CliLogError(err)
        return err
    }
    return checkRegionAndAssignHost(command, endpointList, currentRegionValue, currentRegionKey)
}

// 在线模式，校验获取的region是否当前接口可用
func isRegionValidForOnline(command *Command, currentRegionValue, currentRegionKey string) error {
    endpointList, isLocal, err := getOnlineEndpoints(command)
    if err != nil {
        util.CliLogError(err)
        return err
    }
    err = checkRegionAndAssignHost(command, endpointList, currentRegionValue, currentRegionKey)
    if err == nil || !isLocal {
        return err
    }
    remoteEndpointList, err := getEndpointsFromRemote(command)
    if err != nil {
        util.CliLogError(err)
        return err
    }
    meta.RefreshLocalCache(command.service, meta.EndpointCacheType, remoteEndpointList)
    return checkRegionAndAssignHost(command, remoteEndpointList, currentRegionValue, currentRegionKey)
}

// 判断当前region值是否包含在endpoint列表中;并给command.host赋值region对应的endpoint
func checkRegionAndAssignHost(command *Command, endpoints *meta.EndpointList, currentRegionValue, currentRegionKey string) error {
    if endpoints == nil || len(endpoints.GroupList) == 0 {
        return util.OpenApiError.FormatError(util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR))
    }
    // 若调用beta环境的是IAM服务,则region正常检验,但只能使用特定region对应的host;若非此情况,可正常校验并赋值
    if !meta.IsBetaEnv() || !strings.EqualFold(command.service, iamServer) {
        for _, definition := range endpoints.GroupList {
            if definition.Region == currentRegionValue {
                command.host = definition.Endpoint
                return nil
            }
        }
        return regionErrorMessage(endpoints, currentRegionKey)
    }
    // 若调用beta环境的是IAM服务,则region正常检验,但只能使用特定region对应的host
    var regionValid bool
    for _, definition := range endpoints.GroupList {
        if definition.Region == currentRegionValue {
            regionValid = true
        }
        if definition.Region == defaultRegionValue {
            command.host = definition.Endpoint
            if regionValid {
                return nil
            }
        }
    }
    if regionValid {
        return nil
    } else {
        return regionErrorMessage(endpoints, currentRegionKey)
    }
}

// 获取region报错信息
func regionErrorMessage(endpoints *meta.EndpointList, currentRegionKey string) error {
    regions := getRegionsFromEndpoints(endpoints)
    if currentRegionKey != util.NullString {
        // 如果有cli-region标识/region的值来自于配置项，提示cli-region参数不正确
        return util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED,
            currentRegionKey, util.NewlineSeparator+strings.Join(regions, util.NewlineSeparator)))
    }
    return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_CURRENT_PROFILE_VALID_REGION_FAILED,
        util.NewlineSeparator+strings.Join(regions, util.NewlineSeparator)))
}

// 根据region从endpoint列表中匹配获取服务的host
func getHostByRegion(region string, endpointList *meta.EndpointList) string {
    if endpointList == nil || len(endpointList.GroupList) == 0 {
        util.CliLogError(util.OpenApiError.FormatError(util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR)))
        util.CLIDebug("No endpoints available for IAM service, the default endpoint will be used.")
        return defaultIamHost
    }
    for _, endpoint := range endpointList.GroupList {
        if region == endpoint.Region {
            return endpoint.Endpoint
        }
    }
    util.CLIDebug("No endpoints available on " + region + ", the default endpoint will be used.")
    util.CliLogError(util.UseError.FormatError(util.GetMessage(util.MSG_UNABLE_GET_ENDPOINT_BY_REGION_ERROR)))
    return defaultIamHost
}

// 通过region获取目标host,并设置在command.definition.Request.Host中
func buildIAMServiceHost(command *Command, regionValue string) string {
    if config.IsG42Environment() {
        return defaultIamHost
    }
    endpointList, err := getServiceEndpoints(command)
    if err != nil {
        util.CliLogError(err)
        util.CLIDebug("Failed to obtain endpoints for IAM service, the default endpoint will be used.")
        return defaultIamHost
    }
    return getHostByRegion(regionValue, endpointList)
}
