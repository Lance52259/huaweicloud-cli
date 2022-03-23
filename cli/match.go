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
func isServiceValid(command *Command) (string, string, error) {
    service := command.service
    serviceDefinitionList, isLocalCache, err := getAllService(command.isAutoComplete)
    if err != nil {
        util.CliLogError(err)
        return service, util.NullString, err
    }
    standardService, category, valid := checkServiceValid(service, serviceDefinitionList)
    if valid {
        return standardService, category, nil
    }
    if !isLocalCache {
        return service, category, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, service))
    }

    serviceDefinitionList, err = getServicesFromRemote(config.ServicesUrl)
    if err != nil {
        util.CliLogError(err)
        return service, category, err
    }

    fileName := filepath.Join(meta.GetMetadataPath(), meta.ServiceListCnFile)
    if util.RequestHeaderLang == util.RequestHeaderEn {
        fileName = filepath.Join(meta.GetMetadataPath(), meta.ServiceListEnFile)
    }
    writeLocalCache(fileName, serviceDefinitionList)
    standardService, category, valid = checkServiceValid(service, serviceDefinitionList)
    if valid {
        return standardService, category, nil
    }
    return service, category, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, service))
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

    standardOperation, opeDef, opeErr := apiContainParamIgnoreCase(command.operation, operations)
    if opeErr == nil {
        command.operation = standardOperation
        command.operationDefinition = opeDef
        return operations, nil
    }

    if !isLocalCache {
        return operations, opeErr
    }

    remoteOperations, err := getOperationsFromRemote(command, config.ApiListUrl)
    if err != nil {
        util.CliLogError(err)
        return nil, err
    }
    apiListName := meta.ApiListCnFile
    if util.RequestHeaderLang == util.RequestHeaderEn {
        apiListName = meta.ApiListEnFile
    }
    fileName := meta.GetFullFileName(command.service, apiListName)
    servicePath := meta.GetServicePath(command.service)
    err = util.MakeDirIfNotExist(servicePath)
    if err == nil {
        newCache := meta.NewFileCache(meta.OperationCacheType, fileName, remoteOperations, true)
        newCache.Write()
    }

    standardOperation, opeDef, opeErr = apiContainParamIgnoreCase(command.operation, remoteOperations)
    if opeErr == nil {
        command.operation = standardOperation
        command.operationDefinition = opeDef
        return operations, nil
    }
    return remoteOperations, opeErr
}

// 判断传入的api名称是否存在，存在时返回标准api名称(包含版本信息） 否则返回空字符串
func apiContainParamIgnoreCase(operation string, operations *meta.OperationList) (string, meta.OperationDefinition, error) {
    var opeDef meta.OperationDefinition
    if operations == nil || len(operations.ApiList) == 0 {
        return util.NullString, opeDef, util.CliError.FormatError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
    }
    split := strings.Split(operation, util.RefSeparator)
    if len(split) == 0 || len(split) > 2 {
        return util.NullString, opeDef, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, operation))
    }
    var ok bool
    opeDef, ok = operations.ApiList[strings.ToLower(split[0])]
    if !ok {
        return util.NullString, opeDef, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, operation))
    }
    if len(split) == 1 {
        return opeDef.Name, opeDef, nil
    }
    // 输入接口名+版本号：接口名&版本号匹配，返回"接口名/版本号"
    for _, version := range opeDef.Versions {
        if strings.EqualFold(version, split[1]) {
            return combApiAndVersion(opeDef.Name, version), opeDef, nil
        }
    }
    return util.NullString, opeDef, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, operation))
}

// 分别校验服务名和接口名是否正确
func checkServiceAndOperation(context *Context) bool {
    if context.command == nil {
        return false
    }
    standardService, category, err := isServiceValid(context.command)
    if err != nil {
        util.Errorln(err)
        fmt.Println()
        util.Warnln(util.GetMessage(util.MSG_HCLOUD_HELP_TIP))
        return false
    }
    context.command.service = standardService
    context.command.serviceCategory = category
    util.SetCliLoggerFormat(standardService, util.NullString)
    // hcloud service
    if context.command.operation == util.NullString {
        if len(context.inputParams) == 0 || context.command.isHelp {
            context.command.help(context.inputParams, context.Write)
            return false
        }
        util.UseError.Errorln(util.GetMessage(util.MSG_OPERATION_NOT_INPUTED_ERROR))
        util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithOneParam(util.MSG_SERVICE_HELP_TIP, standardService)))
        return false
    }

    operationList, err := isOperationValid(context.command)
    if err != nil {
        util.Errorln(err)
        fmt.Println()
        AssociationService(context.Write, operationList, standardService, context.command.operation)
        return false
    }
    util.SetCliLoggerFormat(context.command.service, context.command.operation)
    context.command.isMultiple = operationList.IsMultiple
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
func buildCommandHost(command *Command, regionValue *meta.UserParamValue) (string, error) {
    endpointList, isLocalCache, err := getEndpointList(command)
    if err != nil {
        util.CliLogError(err)
        return util.NullString, err
    }

    serviceHost, endErr := getHostByRegion(regionValue.Value, endpointList)
    if endErr == nil {
        return serviceHost, nil
    }

    if !isLocalCache {
        return serviceHost, err
    }

    remoteEndpoints, err := getEndpointsFromRemote(command, config.EndPointsUrl)
    if err != nil {
        util.CliLogError(err)
        return util.NullString, err
    }
    endpointsName := meta.EndpointCnFile
    if util.RequestHeaderLang == util.RequestHeaderEn {
        endpointsName = meta.EndpointEnFile
    }
    fileName := meta.GetFullFileName(command.service, endpointsName)
    servicePath := meta.GetServicePath(command.service)
    err = util.MakeDirIfNotExist(servicePath)
    if err == nil {
        newCache := meta.NewFileCache(meta.EndpointCacheType, fileName, remoteEndpoints, true)
        newCache.Write()
    }

    serviceHost, endErr = getHostByRegion(regionValue.Value, remoteEndpoints)
    if endErr == nil {
        return serviceHost, nil
    }
    return util.NullString, endErr
}
