// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package cli

import (
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "path/filepath"
    "strings"
)

// 校验用户传入的服务名是否正确
func isServiceValid(command *Command) error {
    service := command.service
    serviceDefinitionList, isLocalCache, err := getAllService(command.isAutoComplete)
    if err != nil {
        util.CliLogError(err)
        return err
    }
    standardService, category, valid := checkServiceValid(service, serviceDefinitionList)
    if valid {
        command.service = standardService
        command.serviceCategory = category
        return nil
    }
    if !isLocalCache {
        return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, service))
    }

    serviceDefinitionList, err = getServicesFromRemote()
    if err != nil {
        util.CliLogError(err)
        return err
    }

    fileName := filepath.Join(meta.GetMetadataPath(), meta.ServiceListCnFile)
    if util.RequestHeaderLang == util.RequestHeaderEn {
        fileName = filepath.Join(meta.GetMetadataPath(), meta.ServiceListEnFile)
    }
    writeLocalCache(fileName, serviceDefinitionList)
    standardService, category, valid = checkServiceValid(service, serviceDefinitionList)
    if valid {
        command.service = standardService
        command.serviceCategory = category
        return nil
    }
    return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, service))
}

// 根据用户输入，匹配对应的服务名
func checkServiceValid(service string, serviceDefinitionList []meta.ServiceDefinition) (string, string, bool) {
    for _, serviceDefinition := range serviceDefinitionList {
        if strings.EqualFold(service, serviceDefinition.Service.Text) {
            config.IsGlobalService = serviceDefinition.IsGlobal
            return serviceDefinition.Service.Text, serviceDefinition.Category, true
        }
    }
    return util.NullString, util.NullString, false
}

// 校验用户传入的接口名是否正确
func isOperationValid(command *Command) (*meta.OperationList, error) {
    operations, isLocalCache, err := getServiceOperations(command)
    if err != nil {
        util.CliLogError(err)
        return nil, err
    }
    err = matchOperation(command, operations)
    if err == nil {
        return operations, nil
    }
    if !isLocalCache {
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
        return util.CliError.FormatError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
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
        util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithTwoParam(util.MSG_SERVICE_HELP_TIP, util.CliShortName, context.command.service)))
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

// 根据region从endpoint列表中匹配获取服务的host
func getHostByRegion(region string, endpointList *meta.EndpointList) (string, error) {
    if endpointList == nil || len(endpointList.GroupList) == 0 {
        return util.NullString, util.CliError.FormatError(util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR))
    }
    for _, endpoint := range endpointList.GroupList {
        if region == endpoint.Region {
            return endpoint.Endpoint, nil
        }
    }
    return util.NullString, util.CliError.FormatError(util.GetMessage(util.MSG_UNABLE_GET_ENDPOINT_BY_REGION_ERROR))
}

// 通过region获取目标host,并设置在command.definition.Request.Host中
func buildIAMServiceHost(command *Command, regionValue *meta.UserParamValue) (string, error) {
    endpointList, isLocalCache, err := getServiceEndpoints(command)
    if err != nil {
        util.CliLogError(err)
        return util.NullString, err
    }

    serviceHost, err := getHostByRegion(regionValue.Value, endpointList)
    if err == nil {
        return serviceHost, nil
    }

    if !isLocalCache {
        return serviceHost, err
    }

    endpointList, err = getEndpointsFromRemote(command)
    if err != nil {
        util.CliLogError(err)
        return util.NullString, err
    }
    meta.RefreshLocalCache(command.service, meta.EndpointCacheType, endpointList)
    return getHostByRegion(regionValue.Value, endpointList)
}
