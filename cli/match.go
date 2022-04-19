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

// 根据service获取其version列表
func getServiceVersions(command *Command) (*meta.VersionList, bool, error) {
    versionListName := meta.VersionsCnFile
    if util.RequestHeaderLang == util.RequestHeaderEn {
        versionListName = meta.VersionsEnFile
    }
    fileName := meta.GetFullFileName(command.service, versionListName)
    isLocalCache := false
    fileCache := meta.NewFileCache(meta.VersionCacheType, fileName, &meta.VersionList{}, false)
    fileErr := fileCache.Load()
    if fileErr == nil && !fileCache.IsExpired() {
        if item, ok := fileCache.Data.(*meta.VersionList); ok {
            isLocalCache = true
            return item, isLocalCache, nil
        }
    }

    remoteVersions, err := getVersionsFromRemote(command)
    if err == nil {
        servicePath := meta.GetServicePath(command.service)
        err = util.MakeDirIfNotExist(servicePath)
        if err == nil {
            newCache := meta.NewFileCache(meta.VersionCacheType, fileName, remoteVersions, true)
            newCache.Write()
        }
        return remoteVersions, isLocalCache, nil
    }

    if fileErr == nil && fileCache.IsExpired() {
        fileCache.Write()
        if item, ok := fileCache.Data.(*meta.VersionList); ok {
            isLocalCache = true
            util.CLIDebug(err.Error())
            if !command.isAutoComplete {
                util.Warnln(util.GetMessage(util.MSG_GET_VERSION_LIST_FROM_REMOTE_FAILED_TIP))
            }
            return item, isLocalCache, nil
        }
    }
    return nil, isLocalCache, err
}

// 校验用户传入的接口名是否正确
func isOperationValid(command *Command) error {
    versionList, isLocalVersions, err := getServiceVersions(command)
    if err != nil {
        util.CliLogError(err)
        return err
    }
    command.serviceVersions = versionList
    command.isMultiple = versionList.IsMultiple
    operations, isLocalOperations, err := getServiceOperations(command)
    if err != nil {
        util.CliLogError(err)
        return err
    }
    err = setStandardOperationIfMatched(command, operations)
    if err == nil {
        return nil
    }
    // 若首次匹配未成功,则分情况处理
    if isLocalVersions {
        if isLocalOperations {
            // 若operation列表,version列表均为本地缓存
            return refreshVersionsAndOperationsAndMatch(command)
        }
        // 若version列表为本地缓存,operation列表为最新
        return refreshVersionsThenOperationsAndMatch(command, versionList, operations)
    }
    if isLocalOperations {
        // 若version列表为最新,operation列表本地缓存
        return refreshOperationsAndMatch(command)
    }
    // 若version列表与operation列表为最新，即直接返回匹配错误
    return err
}

// 校验当前operation是否合法,若合法则赋予原operation标准名称("多版本服务"时同时赋值版本号)
func setStandardOperationIfMatched(command *Command, operations *meta.OperationList) error {
    command.operationList = operations
    return matchOperation(command, operations)
}

// 当operation列表,version列表均为本地缓存：更新version列表,更新operation列表,重新确认当前operation是否合法
func refreshVersionsAndOperationsAndMatch(command *Command) error {
    versionList, err := getVersionsFromRemote(command)
    if err != nil {
        util.CliLogError(err)
        return err
    }
    meta.RefreshLocalCache(command.service, meta.VersionCacheType, versionList)
    command.serviceVersions = versionList
    command.isMultiple = versionList.IsMultiple
    return refreshOperationsAndMatch(command)
}

// 当version列表为本地缓存,operation列表为最新：更新version列表(若最新version列表内容与本地不同,则还需更新operation列表),重新确认当前operation是否合法
func refreshVersionsThenOperationsAndMatch(command *Command, originVersions *meta.VersionList, operations *meta.OperationList) error {
    versionList, err := getVersionsFromRemote(command)
    if err != nil {
        util.CliLogError(err)
        return err
    }
    meta.RefreshLocalCache(command.service, meta.VersionCacheType, versionList)
    if isSameVersionList(versionList, originVersions) {
        return setStandardOperationIfMatched(command, operations)
    }
    command.serviceVersions = versionList
    command.isMultiple = versionList.IsMultiple
    return refreshOperationsAndMatch(command)
}

// 当version列表为最新,operation列表本地缓存：更新operation列表,重新确认当前operation是否合法
func refreshOperationsAndMatch(command *Command) error {
    remoteOperations, err := getOperationsFromRemote(command)
    if err != nil {
        util.CliLogError(err)
        return err
    }
    meta.RefreshLocalCache(command.service, meta.OperationCacheType, remoteOperations)
    return setStandardOperationIfMatched(command, remoteOperations)
}

// 对比之前获取的version列表与最新的是否内容一致
func isSameVersionList(currentVersions, originVersions *meta.VersionList) bool {
    if currentVersions == nil || originVersions == nil {
        return false
    }
    if currentVersions.IsMultiple != originVersions.IsMultiple {
        return false
    }
    if len(currentVersions.VersionList) != len(originVersions.VersionList) {
        return false
    }
    for _, version := range currentVersions.VersionList {
        if !util.IsElemInSlice(version, originVersions.VersionList) {
            return false
        }
    }
    return true
}

// 判断传入的api名称是否存在,存在时返回标准api名称(包含版本信息,版本号匹配不区分大小写);否则返回空字符串
func matchOperation(command *Command, operations *meta.OperationList) error {
    if operations == nil || len(operations.ApiList) == 0 {
        return util.CliError.FormatError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
    }
    split := strings.Split(command.operation, util.RefSeparator)
    if len(split) == 0 || len(split) > 2 {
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
    for currentVersion := range opeDef.Suggests {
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
        util.Warnln(util.GetMessage(util.MSG_HCLOUD_HELP_TIP))
        return false
    }
    util.SetCliLoggerFormat(context.command.service, util.NullString)
    // hcloud service
    if context.command.operation == util.NullString {
        if len(context.inputParams) == 0 || context.command.isHelp {
            context.command.help(context.inputParams, context.Write)
            return false
        }
        util.UseError.Errorln(util.GetMessage(util.MSG_OPERATION_NOT_INPUTED_ERROR))
        util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithOneParam(util.MSG_SERVICE_HELP_TIP, context.command.service)))
        return false
    }
    if err := isOperationValid(context.command); err != nil {
        util.Errorln(err)
        fmt.Println()
        AssociationService(context.Write, context.command)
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

    serviceHost, endErr := getHostByRegion(regionValue.Value, endpointList)
    if endErr == nil {
        return serviceHost, nil
    }

    if !isLocalCache {
        return serviceHost, endErr
    }

    remoteEndpoints, err := getEndpointsFromRemote(command)
    if err != nil {
        util.CliLogError(err)
        return util.NullString, err
    }
    meta.RefreshLocalCache(command.service, meta.EndpointCacheType, remoteEndpoints)
    return getHostByRegion(regionValue.Value, remoteEndpoints)
}
