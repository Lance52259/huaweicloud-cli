// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
    "bytes"
    "encoding/json"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/devstar"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "io/ioutil"
    "net/http"
    "os"
    "path/filepath"
    "sort"
    "strconv"
    "strings"
)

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

func checkServiceValid(service string, serviceDefinitionList []meta.ServiceDefinition) (string, string, bool) {
    for _, serviceDefinition := range serviceDefinitionList {
        if strings.EqualFold(service, serviceDefinition.Service.Text) {
            config.IsGlobalService = serviceDefinition.IsGlobal
            return serviceDefinition.Service.Text, serviceDefinition.Category, true
        }
    }
    return util.NullString, util.NullString, false
}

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

// 获取文件目录和文件名
func getFileDirAndName(paramValue string) (string, string, error) {
    paramValue = filepath.FromSlash(paramValue)
    dir := filepath.Dir(paramValue)
    fileName := filepath.Base(paramValue)

    if dir == util.Separator {
        filePathTemp, err := os.Getwd()
        if err != nil {
            return dir, fileName, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_GET_CURRENT_FILE_PATH_ERROR, err.Error()))
        }
        return filePathTemp, fileName, nil
    }
    return dir, fileName, nil
}

func obsReadFile(cliContext *Context, cliRequest *meta.CLIRequest) error {
    paramValue, ok := cliContext.pathParams[objectName]
    if !ok {
        return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, objectName))
    }
    realPath, err := util.CheckUploadFileSize(paramValue.Value, objectName, util.MaxUploadFileSize)
    if err != nil {
        return err
    }
    _, filename, err := getFileDirAndName(realPath)
    if err != nil {
        return err
    }

    suffix := filename[strings.LastIndex(filename, util.Separator)+1:]
    cliRequest.ContentType = config.ContentType[strings.ToLower(suffix)]
    jsonBytes, err := ioutil.ReadFile(realPath)
    if err != nil {
        if os.IsPermission(err) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_PARAM_FILE_PERMISSION_ERROR, objectName))
        }
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, objectName, err.Error()))
    }
    cliRequest.Body = jsonBytes
    return nil
}

func obsSaveFile(result string, response *http.Response, cliContext *Context) error {
    processOutput(result, cliContext)

    paramValue, ok := cliContext.pathParams[objectName]
    if !ok {
        return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, objectName))
    }
    dir, objectName, err := getFileDirAndName(paramValue.Value)
    if err != nil {
        return util.UseError.FormatError(err)
    }

    if config.IsPathExist(filepath.Join(dir, objectName)) && !config.IsMutual {
        util.WarnWithOutLineWrap(util.GetMessage(util.MSG_DOWNLOAD_FILE_STATEMENT))
        inputStr, err := config.ReadUserConfirm()
        if err != nil {
            return util.UseError.FormatError(util.GetMessage(util.MSG_INVALID_PARAMETER))
        }
        if !inputStr {
            util.Warnln(util.GetMessage(util.MSG_FILE_DOWNLOAD_CANCEL_TIP))
            return nil
        }
    }
    config.IsMutual = false
    bodyByte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, err.Error()))
    }
    err = ioutil.WriteFile(filepath.Join(dir, objectName), bodyByte, 0600)
    if err != nil {
        if os.IsPermission(err) {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_FILE_DIR_PERMISSION_ERROR, dir))
        }
        if os.IsNotExist(err) {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_FILE_DIR_NOT_EXIST_ERROR, dir))
        }
        if strings.Contains(err.Error(), util.NoSpaceToWritStr) {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_FILE_DIR_NO_SPACE_ERROR, dir))
        }
        return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_SAVE_FILE_FAILED, err.Error()))
    }
    return nil
}

func initIamOperation(command *Command) {
    operations := []string{"KeystoneCreateUserTokenByPassword", "KeystoneCreateAgencyToken", "KeystoneCreateUserTokenByPasswordAndMFA"}
    if util.IsElemInSliceIgnoreCase(strings.Split(command.operation, util.RefSeparator)[0], operations) {
        command.HandleAfterRequest = iamPrintToken
    }
}

func initObsOperation(command *Command) {
    splits := strings.Split(command.operation, util.RefSeparator)
    if strings.EqualFold(splits[0], "GetObject") {
        command.HandleAfterRequest = obsSaveFile
    } else if strings.EqualFold(splits[0], "PutObject") {
        command.HandleBeforeRequest = obsReadFile
    }
}

func constructCommand(command *Command, region *meta.UserParamValue, regionIndex int) error {
    command.commandType = service
    var err error
    if err = checkRegion(command, region.Value, regionIndex); err != nil {
        return err
    }
    // 根据region信息添加接口版本信息
    addApiVersionInfo(command, region.Value)
    util.SetCliLoggerFormat(command.service, command.operation)
    if command.definition, err = getProductTemplate(command, region); err != nil {
        util.CliLogError(err)
        return err
    }
    command.setServiceCustomOperation()
    return nil
}

// 校验获取的region是否当前接口可用
func checkRegion(command *Command, region string, regionIndex int) error {
    if region == util.NullString {
        if command.isHelp {
            return nil
        }
        if regionIndex == config.CliRegionInCommandMark {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.RegionWithCli))
        }
        if regionIndex != config.IndexInitValue {
            return util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.Region))
        }
        return util.UseError.FormatError(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIP))
    }

    regionList, isLocal, err := getApiRegionList(command)
    if err != nil {
        util.CliLogError(err)
        return err
    }

    if util.IsElemInSlice(region, regionList.RegionList) {
        return nil
    }
    if !isLocal {
        return getRegionErrorMessage(regionList.RegionList, regionIndex)
    }
    remoteRegionList, err := getApiRegionListFromRemote(command, config.RegionListUrl, strings.Split(command.operation, util.RefSeparator))
    if err != nil {
        util.CliLogError(err)
        return err
    }

    regionListPath := filepath.Join(meta.GetServicePath(command.service), meta.RegionListDir)
    if err = util.MakeDirIfNotExist(regionListPath); err == nil {
        suffix := getTemplateNamePrefix(meta.RegionListFile, strings.Split(command.operation, util.RefSeparator))
        fileName := filepath.Join(meta.GetServicePath(command.service), meta.RegionListDir, suffix+meta.JsonSuffix)
        newCache := meta.NewFileCache(meta.RegionCacheType, fileName, remoteRegionList, true)
        newCache.Write()
    }
    if util.IsElemInSlice(region, remoteRegionList.RegionList) {
        return nil
    }
    return getRegionErrorMessage(remoteRegionList.RegionList, regionIndex)
}

// 根据用户输入的接口名和region，拼接接口的版本信息
func addApiVersionInfo(command *Command, region string) {
    split := strings.Split(command.operation, util.RefSeparator)
    if len(split) != 1 {
        return
    }
    var targetVersion string
    if region == util.NullString {
        if len(command.operationDefinition.Versions) == 0 {
            return
        }
        sort.Sort(sort.Reverse(sort.StringSlice(command.operationDefinition.Versions)))
        targetVersion = command.operationDefinition.Versions[0]
        // 用户未传入region时，拼接该接口的Versions中第一个版本号，即最新的版本号
        if !command.isAutoComplete && command.isMultiple {
            util.Warnln(util.GetMessageWithThreeParam(util.MSG_MULTIPLE_VERSION_OPERATION_TIP, split[0], targetVersion, split[0]))
        }
        command.operation += util.RefSeparator + targetVersion
    } else {
        if len(command.operationDefinition.RegionVersionMap) == 0 {
            return
        }
        if regions, ok := command.operationDefinition.RegionVersionMap[region]; ok && len(regions) > 0 {
            sort.Sort(sort.Reverse(sort.StringSlice(regions)))
            targetVersion = regions[0]
            // 用户未传入版本号时，拼接其第一个版本号，即最新的版本号
            if !command.isAutoComplete && command.isMultiple && len(regions) > 1 {
                util.Warnln(util.GetMessageWithThreeParam(util.MSG_MULTIPLE_VERSION_OPERATION_TIP, split[0], targetVersion, split[0]))
            }
            command.operation += util.RefSeparator + targetVersion
        }
    }
}

// 获取region报错信息
func getRegionErrorMessage(regionList []string, regionIndex int) error {
    var regionStr string
    for _, tempRegion := range regionList {
        regionStr = regionStr + util.NewlineSeparator + tempRegion
    }
    if regionIndex != config.RegionInCommandMark {
        // 如果有cli-region标识，提示cli-region参数不正确
        return util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.RegionWithCli, regionStr))
    }
    return util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_INPUT_VALID_REGION_FAILED, config.Region, regionStr))
}

// 获取region参数；cli-region优先；region次之；没有region相关参数时获取cli-profile参数值，profile次之；都没有的时候读取当前profile的region值
// int返回值：-2标识其来自于命令行中的--cli-region；-1标识其来自于配置项；0标识其来自于命令行中的--region
func getRegionForYaml(command *Command, params meta.UserParams) (*meta.UserParamValue, int, error) {
    regionKey, regionValue := config.GetReservedParamValueAndWarning(params, config.Region, command.isAutoComplete)

    if (regionKey == config.RegionWithCli && regionValue.Value != util.NullString) ||
        (regionKey == config.RegionWithCli && regionValue.Value == util.NullString && !command.isAutoComplete) {
        // 命令中有cli-region时,直接返回cli-region的值,并获得cli-region的标识值-2,方便校验region时的错误提示
        err := parseCustomParamValue(regionValue, command, params, regionKey)
        return regionValue, config.CliRegionInCommandMark, err
    }
    if regionKey == config.Region {
        if command.isAutoComplete || command.isHelp {
            // 自动补全时,无cli-region参数的情况下,直接返回当前接口中的region值
            err := parseCustomParamValue(regionValue, command, params, regionKey)
            return regionValue, config.RegionInCommandMark, err
        }
        regionConflictApi, customizeBodyApi := isSpecialServiceApi(command.service, command.operation)
        if !regionConflictApi {
            regionValue.ParamType = meta.SysAndApiTypeParam
            // 非特殊接口不需要询问用户参数位置归属,直接返回region的值,并标识region的标识值0,方便校验region时的错误提示
            err := parseCustomParamValue(regionValue, command, params, regionKey)
            return regionValue, config.RegionInCommandMark, err
        }
        systemParam, both, err := isInCustomizeBody(config.Region, regionValue.Value, customizeBodyApi)
        if err != nil {
            return regionValue, config.RegionInCommandMark, err
        }
        if systemParam {
            // 特殊接口,经用户确认将region作为系统参数,则返回当前region值及标识值0,同时标识当前region参数是系统参数,避免transformParam()时再次询问用户
            regionValue.ParamType = meta.SystemTypeParam
            err := parseCustomParamValue(regionValue, command, params, regionKey)
            return regionValue, config.RegionInCommandMark, err
        }
        if both {
            regionValue.ParamType = meta.SysAndApiTypeParam
            // 特殊接口,经用户确认将region同时作为系统参数和接口参数,则返回当前region,并标识region的标识值0,方便校验region时的错误提示
            err := parseCustomParamValue(regionValue, command, params, regionKey)
            return regionValue, config.RegionInCommandMark, err
        }
        regionValue.ParamType = meta.ApiTypeParam
    }
    // 参数中没有cli-region & region,或特殊接口时region经用户确认为接口参数,则需要从profile里获取region信息,并标识region的标识值-1,方便校验region时的错误提示
    if command.customProfile == nil {
        profile, err := getApiCommandCustomProfile(*command, params, config.Region)
        if err != nil {
            if command.isHelp {
                return &meta.UserParamValue{}, config.IndexInitValue, nil
            }
            return &meta.UserParamValue{}, config.IndexInitValue, util.UseError.FormatError(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIP))
        }
        command.customProfile = &profile
    }
    return &meta.UserParamValue{Value: command.customProfile.Region, IsEncrypt: false, IsCustom: false, HasParsed: true}, config.IndexInitValue, nil
}

func operatorMeta(ctx *Context) {
    if ctx.command == nil {
        return
    }
    if len(ctx.inputParams) == 0 || ctx.command.isHelp || !isMetaCmdValid(ctx.inputParams) {
        MetaCmdHelp(ctx.Write)
        return
    }
    if ctx.command.operation != util.NullString {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, ctx.command.operation))
        MetaCmdHelp(ctx.Write)
        return
    }

    meta.ClearMeta()
}

func doLogCmd(ctx *Context) {
    if ctx.command == nil {
        return
    }
    if !checkMultiCmdInput(ctx.command, config.LogCmd) {
        config.LogOperationHelp(ctx.Write)
        return
    }
    ctx.command.operation = strings.ToLower(ctx.command.operation)
    if ctx.command.isHelp {
        config.LogDetailOperationHelp(ctx.command.operation, ctx.Write)
        return
    }
    util.SetCliLoggerFormat(ctx.command.service, ctx.command.operation)
    if err := getParamMapAndCheck(ctx); err != nil {
        util.Errorln(err)
        util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithTwoParam(util.MSG_SYSTEM_HELP_TIP, ctx.command.service, ctx.command.operation)))
        return
    }
    if ctx.command.operation == config.ShowOperation {
        config.ShowLogConfig(ctx.Write)
        return
    }
    if err := config.SetLogConfig(ctx.inputParams); err != nil {
        util.Errorln(err)
    }
}

func doConfigureCmd(ctx *Context) {
    if ctx.command == nil {
        return
    }
    if !checkMultiCmdInput(ctx.command, config.ConfigureCmd) {
        config.ConfigureHelp(ctx.Write)
        return
    }
    ctx.command.operation = strings.ToLower(ctx.command.operation)
    if ctx.command.isHelp {
        config.ConfigureOperationHelp(strings.ToLower(ctx.command.operation), ctx.Write)
        return
    }

    util.SetCliLoggerFormat(ctx.command.service, ctx.command.operation)
    if err := getParamMapAndCheck(ctx); err != nil {
        util.Errorln(err)
        util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithTwoParam(util.MSG_SYSTEM_HELP_TIP, ctx.command.service, ctx.command.operation)))
        return
    }
    if operationFunc, ok := config.ConfigureOperations[ctx.command.operation]; ok {
        operationFunc(ctx.inputParams)
        return
    }
    util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_ERROR, ctx.command.operation))
    config.ConfigureHelp(ctx.Write)
}

func doAutoCompleteCmd(ctx *Context) {
    if ctx.command == nil {
        return
    }
    if !checkMultiCmdInput(ctx.command, config.CompleteCmd) {
        autoCompleteHelp(ctx.Write)
        return
    }
    ctx.command.operation = strings.ToLower(ctx.command.operation)
    if ctx.command.isHelp {
        autoCompleteOperationHelp(ctx.command.operation, ctx.Write)
        return
    }

    if len(ctx.inputParams) > 0 {
        util.UseError.Errorln(fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, buildInvalidParamMess(ctx.inputParams))))
        return
    }

    if strings.EqualFold(ctx.command.operation, config.On) {
        util.SetCliLoggerFormat(autoCompleteOperate, config.On)
        openAutoComplete()
        return
    }
    util.SetCliLoggerFormat(autoCompleteOperate, config.Off)
    closeAutoComplete()
}

func transformMap(mapInterface map[interface{}]interface{}) map[string]interface{} {
    if mapInterface == nil {
        return nil
    }

    mapString := make(map[string]interface{})
    for key, value := range mapInterface {
        strKey := fmt.Sprintf("%v", key)
        if next, ok := value.(map[interface{}]interface{}); ok {
            value = transformMap(next)
            mapString[strKey] = value
            continue
        }
        next, ok := value.([]interface{})
        if !ok {
            mapString[strKey] = value
            continue
        }
        tmpValue := make([]interface{}, 1)
        value = tmpValue
        for index := 0; index < len(next); index++ {
            if nextMap, ok := next[index].(map[interface{}]interface{}); ok {
                tmpValue[index] = transformMap(nextMap)
            }
        }
        mapString[strKey] = value
    }

    return mapString
}

// 获取API请求的模板body体， 部分API可能没有body体
func getRequestTemplateBody(apiDefinition *meta.ApiDefinition) (map[string]interface{}, error) {
    var templateBody = make(map[string]interface{})
    var err error

    if apiDefinition == nil || apiDefinition.Request.Body == nil {
        return nil, nil
    }

    if bodyStr, ok := apiDefinition.Request.Body.(string); ok {

        if bodyStr == util.NullString {
            return nil, nil
        }

        var body interface{}
        err = util.ConvertStrToMap(bodyStr, &body)
        if err == nil {
            templateBody[tagBody] = body
        }
        util.CLIDebug("Failed to obtain request template body.")
    } else if bodyMap, ok := apiDefinition.Request.Body.(map[string]interface{}); ok {
        templateBody[tagBody] = bodyMap
    } else if bodyMap, ok := apiDefinition.Request.Body.(map[interface{}]interface{}); ok {
        templateBody[tagBody] = transformMap(bodyMap)
    } else if bodyMap, ok := apiDefinition.Request.Body.([]interface{}); ok {
        templateBody[tagBody] = setArray(bodyMap)
    }
    return templateBody, err
}

func setArray(bodyMap []interface{}) interface{} {
    res := make([]interface{}, 0)
    for _, val := range bodyMap {
        if valMap, ok := val.(map[interface{}]interface{}); ok {
            res = append(res, transformMap(valMap))
        } else if valArray, ok := val.([]interface{}); ok {
            res = append(res, valArray)
        }
    }
    if len(res) == 0 {
        return bodyMap
    } else {
        return res
    }
}

func transArrayQueryParam(paramKey string, paramValue string, innerParam *meta.InnerParam) error {
    if !strings.Contains(innerParam.ParamName, util.ParamArray) || ParamPosition(innerParam.Position) != query {
        return nil
    }
    paramKeys := strings.Split(paramKey, util.Separator)
    num, err := strconv.Atoi(paramKeys[len(paramKeys)-1])
    if err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
    }

    // 数组元素校验
    if innerParam.ParamType == string(arrayStringType) {
        err = IsStringValueValid(innerParam, paramValue)
    } else if innerParam.ParamType == string(arrayIntegerType) {
        _, err = IsIntegerValueValid(innerParam, paramValue)
    } else if innerParam.ParamType == string(arrayBooleanType) {
        err = IsBoolValueValid(innerParam, paramValue)
    } else if innerParam.ParamType == string(arrayNumberType) || innerParam.ParamType == string(arrayFloatType) {
        _, err = IsFloatValueValid(innerParam, paramValue)
    }
    if err != nil {
        return err
    }

    // 数组元素个数校验
    if innerParam.MaxItems != 0 && float64(num) > (innerParam.MaxItems) {
        return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, paramKey, strconv.FormatFloat(innerParam.MinItems, 'f', -1, 64), strconv.FormatFloat(innerParam.MaxItems, 'f', -1, 64)))
    }

    return nil
}

// 交互，让用户判断当前参数是系统参数/接口参数/同时为系统参数&接口参数
func isInCustomizeBody(paramKey, paramValue string, isCustomize bool) (systemParam, both bool, err error) {
    var inputStr string
    if isCustomize {
        util.WarnWithOutLineWrap(util.GetMessageWithTwoParam(util.MSG_PARAMETER_POSITION_WITH_CUSTOMIZE_CONFIRM_TIP, paramKey, util.ParamPrefix+paramKey))
    } else {
        util.WarnWithOutLineWrap(util.GetMessageWithTwoParam(util.MSG_PARAMETER_POSITION_CONFIRM_TIP, paramKey, util.ParamPrefix+paramKey))
    }
    _, err = fmt.Scanln(&inputStr)
    if err == nil {
        inputStr = strings.TrimSpace(inputStr)
        if strings.EqualFold(inputStr, config.ATip) {
            util.Warnln(util.GetMessageWithTwoParam(util.MSG_AVOID_INTERACTION_CHANGE_PARAM_TIP, util.ParamPrefix+config.ReservedParamLib[paramKey], util.ParamPrefix+paramKey))
            return true, false, nil
        }
        if strings.EqualFold(inputStr, config.BTip) {
            if paramKey != config.JsonInput {
                util.Warnln(util.GetMessageWithOneParam(util.MSG_JSONINPUT_INVOKE_TIP, supportJsonInputUrl))
            }
            return false, false, nil
        }
        if strings.EqualFold(inputStr, config.CTip) {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_AVOID_INTERACTION_ADD_PARAM_TIP, util.ParamPrefix+config.ReservedParamLib[paramKey]+util.EqualSign+paramValue))
            return false, true, nil
        }
        return false, false, util.UseError.FormatError(util.GetMessage(util.MSG_INVALID_PARAMETER))
    }
    return false, false, util.UseError.FormatError(err)
}

func getCurrentProfile(options meta.UserParams) (config.Profile, error) {
    profileKey, profileName := config.GetReservedParamValue(options, config.ProfileField)
    if len(profileKey) > 0 {
        return config.GetCustomProfileByProfileName(profileKey, profileName)
    }
    return config.LoadCurrentProfile()
}

func setObjectParamValue(paramKey string, paramValue *meta.UserParamValue, upItem map[string]interface{}) {
    var paramMap = make(map[string]interface{})
    var strData = []byte(valueForDryRun(paramValue))
    // 如果不是json字符串，转换失败，直接作为字符串赋给对应key
    if json.Unmarshal(strData, &paramMap) != nil {
        upItem[paramKey] = valueForDryRun(paramValue)
    } else {
        upItem[paramKey] = paramMap
    }
}

func getKeyFromKeys(keys, paramKey []string) string {
    keysLen := len(keys)
    tempKey := keys[keysLen-1]
    if util.IsDigits(tempKey) && len(paramKey) >= keysLen && paramKey[keysLen-1] == util.ParamArray {
        tempKey = keys[keysLen-2]
    }
    return tempKey
}

// 遇到数值时 构造数组对象处理
func handleArrayWhenSetParam(item, upItem *interface{}, keys []string, idx int, previousItem *[]interface{}) (int, error) {
    // 遇到数字表示当前项目为数组
    param := strings.TrimPrefix(strings.Join(keys, util.Separator), "body.")
    itemSlice, ok := (*item).([]interface{})
    if !ok {
        return 0, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_META_PARAM_NOT_ARRAY_ERROR, param))
    }
    arrayLen := len(itemSlice)
    arrayIdx, err := getAndCheckArrayIdx(param, keys[idx])
    if err != nil {
        return 0, util.UseError.FormatError(err.Error())
    }

    if arrayIdx <= arrayLen {
        // array has been build
        *previousItem = itemSlice
        *item = itemSlice[arrayIdx-1]
    } else {
        if (arrayIdx - arrayLen) > 1 {
            // 如果当前索引与已有的数组长度差异大于1，说明入参不连续，索引位出现跳跃式增长，不允许
            return 0, util.UseError.FormatError(util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_NOCONTINUOUS_ERROR, param))
        }

        // 以数组中索引为为0的内容为模板，克隆一份其空内容（value值清空），作为待添加的新索引位的目标参数
        var newItem = util.DeepCopyObjItems(itemSlice[0])
        if itemMap, ok := (*upItem).(map[string]interface{}); ok {
            itemSlice = append(itemSlice, newItem)
            itemMap[keys[idx-1]] = itemSlice
            *item = itemSlice[arrayIdx-1]
        } else if _, ok := (*upItem).([]interface{}); ok {
            itemSlice = append(itemSlice, newItem)
            *upItem = itemSlice
            if preItemLen := len(*previousItem); preItemLen > 0 {
                (*previousItem)[preItemLen-1] = *upItem
            }
            *item = itemSlice[arrayIdx-1]
        } else {
            util.CLIDebug("Failed to set request body because upItem is neither map nor array.")
            return 0, util.CliError.FormatError(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR))
        }
    }
    return arrayIdx, nil
}

// 构建body值
func setParamValue(paramKey string, paramValue *meta.UserParamValue, bodyMap map[string]interface{}, innerParam meta.InnerParam) (err error) {
    objName := util.NullString
    var item, upItem interface{}
    var previousItem []interface{}
    var index int
    keys := strings.Split(paramKey, util.Separator)
    if bodyMap == nil {
        util.CLIDebug("BodyMap is null.")
        return util.CliError.FormatError(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR))
    }
    splitParamKey := strings.Split("body."+innerParam.ParamName, util.Separator)
    item = bodyMap
    upItem = bodyMap
    for i := 0; i < len(keys); i++ {
        objName += keys[i] + util.Separator
        if util.IsDigits(keys[i]) && len(splitParamKey) > i && splitParamKey[i] == util.ParamArray {
            if index, err = handleArrayWhenSetParam(&item, &upItem, keys, i, &previousItem); err != nil {
                return err
            }
            if i != len(keys)-1 {
                upItem = item
            }
            continue
        }
        upItem = item
        val, ok := item.(map[string]interface{})
        if !ok {
            if index, err = handleArrayWhenSetParam(&item, &upItem, keys, i, &previousItem); err != nil {
                return err
            }
            continue
        }
        if item = val[keys[i]]; item == nil {
            // 如果是自定义名字的对象 先通过空字符串获取到对象
            newItem := val[util.NullString]
            item = util.DeepCopyObjItems(newItem)
            if item == nil {
                return util.CliError.FormatError(util.GetMessageWithTwoParam(util.MSG_GET_OBJ_BY_META_FAILED_ERROR, strings.TrimPrefix(paramKey, "body."), strings.TrimPrefix(strings.TrimSuffix(objName, util.Separator), "body.")))
            }
            // 然后将对应的自定义名字设置上
            upItem.(map[string]interface{})[keys[i]] = item
        }
    }
    if err := checkAndSetParamValue(&upItem, index, getKeyFromKeys(keys, splitParamKey), paramValue, innerParam); err != nil {
        return util.UseError.FormatError(err)
    }
    return nil
}

func getInnerParam(paramKey string, paramLib []meta.InnerParam) (meta.InnerParam, error) {
    for _, innerParam := range paramLib {
        if paramMach, _ := checkIsParamObject(innerParam.ParamName, paramKey); paramMach {
            return innerParam, nil
        }
    }
    return meta.InnerParam{}, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
}

// 使用原始的body体， 通过cli层级关系 填充json，然后删除空白的参数
func buildBodyInner(userBodyParams meta.UserParams, bodyParams []string, bodyMap map[string]interface{}, paramLib []meta.InnerParam) (interface{}, error) {
    var validBody interface{}
    var param string
    var paramKey string
    for index := 0; index < len(bodyParams); index++ {
        param = bodyParams[index]
        // 获取参数的key值
        paramKey, _ = getParamDetail(param)
        innerParam, err := getInnerParam(paramKey, paramLib)
        if err != nil {
            return nil, util.UseError.FormatError(err)
        }
        value, ok := userBodyParams[paramKey]
        if !ok {
            continue
        }
        err = setParamValue(addBodyPrefix(paramKey), value, bodyMap, innerParam)
        if err != nil {
            return nil, err
        }
    }
    // 清理body中的因自定义参数key即{*}而添加的模板空值参数，这些参数在模板填充过程中并未被赋值，入参中的具体key及value被追加其后
    validBody = util.CopyValidObjItem(bodyMap)

    return restoringEmptyValue(validBody), nil
}

func restoringEmptyValue(value interface{}) interface{} {
    if valueMap, ok := value.(map[string]interface{}); ok {
        newMap := make(map[string]interface{})
        for k, v := range valueMap {
            var tmpVar = restoringEmptyValue(v)
            if tmpVar == util.ParamWithEmptyValue {
                tmpVar = util.NullString
            }
            newMap[k] = tmpVar
        }
        return newMap
    } else if valueSlice, ok := value.([]interface{}); ok {
        newSlice := make([]interface{}, 0)
        for _, v := range valueSlice {
            var tmpVar = restoringEmptyValue(v)
            if tmpVar == util.ParamWithEmptyValue {
                tmpVar = util.NullString
            }
            newSlice = append(newSlice, tmpVar)
        }
        return newSlice
    }
    // 普通类型
    return value
}

func addBodyPrefix(inParam string) string {
    return "body." + inParam
}

func constructUrl(scheme, host, path, query string) string {
    return scheme + "://" + host + path + query
}

func formatRequestData(data interface{}) (body io.Reader, err error) {
    if data != nil {
        if dataStr, ok := data.(string); ok {
            body = strings.NewReader(dataStr)
        } else if dataByte, ok := data.([]byte); ok {
            body = bytes.NewReader(dataByte)
        } else if dataReader, ok := data.(io.Reader); ok {
            body = dataReader
        } else {
            return nil, fmt.Errorf("invalid request data")
        }
    } else {
        body = ioutil.NopCloser(bytes.NewBuffer([]byte(util.NullString)))
    }

    return body, nil
}

func restInvoke(preRequest, debugPreRequest *meta.CLIRequest, profile *config.Profile, write io.Writer) (*http.Response, error) {
    url := constructUrl(preRequest.Scheme, preRequest.Host, preRequest.Path, preRequest.Query)
    debugUrl := constructUrl(preRequest.Scheme, debugPreRequest.Host, debugPreRequest.Path, debugPreRequest.Query)
    body, err := formatRequestData(preRequest.Body)
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, err.Error()))
    }

    request, err := http.NewRequest(strings.ToUpper(preRequest.Method), url, body)
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, err.Error()))
    }

    buildCookie(preRequest.Cookie, request)
    if !getContentTypeParam(preRequest.Headers) {
        if len(preRequest.ContentType) == 0 {
            request.Header.Add(contentTypeKey, tagApplicationJson)
        } else {
            request.Header.Add(contentTypeKey, preRequest.ContentType)
        }
    }
    for itemKey, itemValue := range preRequest.Headers {
        request.Header.Add(itemKey, valueForDryRun(itemValue))
    }
    if preRequest.XApiExplorerAuth {
        err = getCredential(request, profile, preRequest.AuthMode, debugPreRequest.Host)
        if err != nil {
            return nil, err
        }
    }
    if isDryRun() {
        buildRequestWhenDryRun(request, preRequest, debugUrl, write)
        return nil, nil
    }
    util.CliLogInfoAndDebug("URL: " + debugUrl)
    response, err := sendRequest(request, profile.RetryCount)
    if err != nil {
        return nil, err
    }
    return response, nil

}

func isServerError(statusCode int) bool {
    return statusCode >= 500 && statusCode < 600
}

func notNeedPrintBody(service, operation string) bool {
    splits := strings.Split(operation, util.RefSeparator)
    return strings.EqualFold(obsServer, service) && strings.EqualFold("GetObject", splits[0])
}

func getContentType(response *http.Response) string {
    if len(response.Header["Content-Type"]) > 0 {
        return response.Header["Content-Type"][0]
    }
    return util.NullString
}

func iamPrintToken(result string, response *http.Response, cliContext *Context) error {
    headerByte, err := util.ToEscapeByte(response.Header)
    if err != nil {
        util.CliError.Errorln(util.GetMessage(util.MSG_PARSE_RESPONSE_FAILED))
        for k, v := range response.Header {
            fmt.Println(k + config.Colon + util.OneSpaceStr + strings.Join(v, util.Semicolon))
        }
        util.PrintPrettyJson(cliContext.command.Output, result, nil)
    } else {
        result = "{\"response_body\":" + result + ",\"response_header\":" + string(headerByte) + "}"
        processOutput(result, cliContext)
    }

    return nil
}

func processResponse(response *http.Response, cliContext *Context) {
    if response == nil {
        util.CliLogErrorAndErrorln(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, "response is null"))
        return
    }
    bodyByte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        util.CliLogErrorAndErrorln(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, err.Error()))
        return
    }

    defer response.Body.Close()

    // body maybe read more than one times
    response.Body = ioutil.NopCloser(bytes.NewBuffer(bodyByte))

    bodyStr := string(bodyByte)

    contentType := getContentType(response)
    util.CLIDebug(fmt.Sprintf("API response status code is %s.", strconv.Itoa(response.StatusCode)))
    if strings.Contains(contentType, xmlContentType) {
        if bodyStr, err = util.ConvertXMLtoJson(bodyStr); err != nil {
            util.CliLogErrorAndErrorln(util.GetMessageWithTwoParam(util.MSG_JSON_OR_XML_PARSE_FAIL_PRINT_ERROR, tagXml, err.Error()))
            fmt.Println(bodyStr)
            return
        }
    }

    if util.IsSuccess(response.StatusCode) {
        doOutput(bodyStr, response, cliContext)
        return
    }

    if response.Header != nil {
        if requestId, ok := response.Header["X-Request-Id"]; ok && len(requestId) > 0 {
            util.CliLogError(fmt.Sprintf("API response X-Request-Id is %s.", requestId[0]))
            util.CLIDebug(fmt.Sprintf("API response X-Request-Id is %s.", requestId[0]))
        }
    }

    if isServerError(response.StatusCode) || strings.Contains(contentType, htmlContentType) {
        util.CliLogErrorAndErrorln(util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_RESPONSE_FAILED_AND_STATUS_CODE_TIPS, strconv.Itoa(response.StatusCode))))
        return
    }
    if bodyStr == util.NullString {
        return
    }
    if contentType == util.NullString {
        util.CliLogErrorAndPrintln(bodyStr)
    } else {
        result, errorCenterLink := util.GetPrettyJson(cliContext.command.Output, bodyStr, cliContext.command.service)
        util.CliLogErrorAndPrintln(result)
        if errorCenterLink != util.NullString {
            util.Warnln(errorCenterLink)
        }
    }
}

func setProfileFromConfig(cliContext *Context, tempProfile *config.Profile, regionValue *meta.UserParamValue) error {
    // 根据命令行输入的--profile字段的值加载profile信息
    if cliContext.command.customProfile == nil {
        tempProfile, err := getCurrentProfile(cliContext.options)
        if err != nil {
            agencyProfile, agencyErr := buildEcsAgencyProfile()
            if agencyErr != nil {
                return err
            }
            cliContext.command.customProfile = agencyProfile
        } else {
            cliContext.command.customProfile = &tempProfile
        }
    }
    modeKey, modeValue := config.GetReservedParamValue(cliContext.options, config.Mode)
    if err := cliContext.command.customProfile.SetAuthMode(modeKey, modeValue.Value); err != nil {
        return err
    }
    if tempProfile.Region != util.NullString {
        cliContext.command.customProfile.Region = tempProfile.Region
    }
    if tempProfile.ProjectId != util.NullString {
        cliContext.command.customProfile.ProjectId = tempProfile.ProjectId
    }
    if tempProfile.DomainId != util.NullString {
        cliContext.command.customProfile.DomainId = tempProfile.DomainId
    }
    if cliContext.command.customProfile.AuthMode == meta.EcsAgency {
        if err := getEcsAgencyTempAKSK(cliContext.command.customProfile); err != nil {
            return err
        }
    }
    if err := exchangeCurrentToken(cliContext.command.hasProjectIdParam, false, cliContext.command.customProfile, regionValue); err != nil {
        util.CliLogWarning("Failed to exchange token. Cause: " + err.Error())
        util.CLIDebug("Failed to exchange token. Cause: " + err.Error())
        util.Warnln(util.GetMessage(util.MSG_EXCHANGE_CURRENT_TOKEN_FAILED_TIP))
    }
    if cliContext.command.customProfile.AuthMode == meta.Agency {
        if err := changeAgencyProfileToTokenProfile(cliContext, regionValue); err != nil {
            return err
        }
    }
    if err := cliContext.command.customProfile.IsValid(); err != nil {
        return util.UseError.FormatError(err)
    }
    cliContext.profile = cliContext.command.customProfile
    return nil
}

func processServiceCommand(context *Context) {
    // 入参中移除某些参数(--dryrun)
    removeSystemParam(context.inputParams, util.ParamDryRun)
    // 校验入参中的timeout参数是否合法,并根据入参给timeout赋值
    if err := checkTimeoutParams(context); err != nil {
        util.Errorln(err)
        return
    }
    // 获取region的值
    regionValue, regionIndex, getRegionErr := getRegionForYaml(context.command, context.inputParams)
    // 备份customProfile值
    backProfile := context.command.customProfile

    if getRegionErr == nil {
        // 通过入参构造临时profile赋值给command对象的customProfile属性用于获取元数据
        buildTempProfile(context, regionValue)
    }

    if !checkServiceAndOperation(context) {
        return
    }

    if getRegionErr != nil {
        util.Errorln(getRegionErr)
        return
    }
    originOperation := context.command.operation

    if err := constructCommand(context.command, regionValue, regionIndex); err != nil {
        util.Errorln(err)
        return
    }

    if context.command.isHelp {
        context.command.help(context.inputParams, context.Write)
        return
    }
    context.command.customProfile = backProfile
    // 校验必填参数
    if err := checkRequiredParam(context.command, context.inputParams); err != nil {
        util.Errorln(err)
        // 根据用户命令行中传入的接口名中是否有版本号，判断提示中是否添加版本信息
        if len(context.command.operation) >= len(originOperation) {
            fmt.Println()
            util.Warnln(util.GetMessageWithTwoParam(util.MSG_API_HELP_TIP, context.command.service, context.command.operation[:len(originOperation)]))
        }
        return
    }

    if err := NewCLIContext(context, regionValue); err != nil {
        util.Errorln(err)
        return
    }
    context.command.execute(context, regionValue)
}

func buildTempProfile(context *Context, regionValue *meta.UserParamValue) {
    tempDebugMode := util.DebugMode
    util.DebugMode = false
    util.WarnMode = false
    defer func() {
        util.DebugMode = tempDebugMode
        util.WarnMode = true
    }()
    tempContext := initializeNewCLIContext()
    if err := buildCtxParam(context, tempContext); err != nil {
        return
    }
    err := buildTempProfileByParams(tempContext, &config.Profile{Region: regionValue.Value}, regionValue)
    if err != nil || tempContext.profile == nil && tempContext.profile.IsValid() != nil {
        return
    }
    // 是否跳过认证需要用到command.customProfile，此处赋值skip参数
    if config.AnyTargetParamExist(allAuthentication, tempContext.authParams) {
        skipSecureVerifyValue := config.FalseStr
        _, profileValue := config.GetReservedParamValue(tempContext.options, config.ProfileField)
        profile, err := config.GetProfile(profileValue.Value)
        if err == nil {
            skipSecureVerifyValue = profile.SkipSecureVerify
        } else {
            if util.InnerFlag {
                skipSecureVerifyValue = config.TrueStr
            }
        }
        tempContext.profile.SkipSecureVerify = skipSecureVerifyValue
    }
    context.command.customProfile = tempContext.profile
}

func ProcessCommand(inputCmd []string) {
    // 把非参数字段移动到参数前
    preProcessCommand(inputCmd)

    // 校验参数是否重复
    err := hasDuplicateParam(inputCmd)
    if err != nil {
        util.UseError.Errorln(err)
        return
    }

    write := io.Writer(os.Stdout)
    // 判断是否进入交互式模式
    if util.IsElemInSliceIgnoreCase(util.ParamInteractive, inputCmd) {
        util.InteractiveMode = true
        execPrompt(write)
        return
    }

    // 根据入参构造command对象，并将入参转为map类型
    command, userParams, err := buildInputParamMapAndCommand(inputCmd)
    if err != nil {
        util.Errorln(err)
        return
    }

    // 移除某些参数(--debug,-y,--help)
    removeSystemParam(userParams, util.ParamDebug, yes, paramHelp)

    // 构建ClientSkipSecureVerify便于后续处理
    if needSkipParam(command) {
        if err = buildSkipSecureVerify(userParams, command); err != nil {
            util.Errorln(err)
            return
        }
    }

    // 提示用户更新工具
    promptUpdate()

    if command.service == util.NullString {
        if !command.isHelp && len(userParams) > 0 {
            util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, buildInvalidParamMess(userParams)))
        } else {
            executeHCloudHelp(userParams, command, write)
        }
        return
    }

    if strings.ToLower(command.service) == initializeOperate {
        // 若是国际化环境,不提示initializr命令
        if internationalFlag == config.TrueStr {
            util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, initializeOperate))
        } else {
            devstar.ProcessInitializrCommand(inputCmd, write)
        }
        return
    }

    context := initializeCLIContext(command, write, userParams)
    if operationFunc, ok := CmdOperations[strings.ToLower(command.service)]; ok {
        context.command.service = strings.ToLower(command.service)
        util.SetCliLoggerFormat(context.command.service, util.NullString)
        operationFunc(context)
        return
    }
    processServiceCommand(context)
}

func needSkipParam(command *Command) bool {
    serviceName := command.service
    notNeedSkipParamOperateList := []string{configureOperate, metaOperate, versionOperate, autoCompleteOperate, logOperate}
    return !util.IsElemInSliceIgnoreCase(serviceName, notNeedSkipParamOperateList)
}

func buildSkipSecureVerify(inputCmd meta.UserParams, command *Command) error {
    ClientSkipSecureVerify = &SkipSecureVerify{command: command}
    if !command.isAutoComplete {
        if skipSecureVerifyValue, ok := inputCmd[config.SkipSecureVerify]; ok {
            ClientSkipSecureVerify.skipSecureVerifyParam = skipSecureVerifyValue
            delete(inputCmd, config.SkipSecureVerify)
        }
    }

    if profileValue, ok := inputCmd[config.ProfileField]; ok {
        ClientSkipSecureVerify.profileParam = profileValue
    }
    if cliProfileValue, ok := inputCmd[config.ProfileFieldWithCli]; ok {
        ClientSkipSecureVerify.cliProfileParam = cliProfileValue
    }

    if ClientSkipSecureVerify.skipSecureVerifyParam != nil {
        return setSkipSecureVerify(ClientSkipSecureVerify)
    }
    return nil
}

func setSkipSecureVerify(ClientSkipSecureVerify *SkipSecureVerify) error {
    skipParam := ClientSkipSecureVerify.skipSecureVerifyParam
    if skipParam.IsCustom && !skipParam.HasParsed {
        if ClientSkipSecureVerify.command.customProfile == nil {
            _, err := setProfileForCommandByParam()
            if err != nil {
                return config.InjectTwoMessageForExistError(err.Error(), util.MSG_CUSTOM_PARAM_PARSE_ERROR, config.SkipSecureVerify)
            }
        }
        command := ClientSkipSecureVerify.command
        err := config.GetCustomParamValue(*(command.customProfile), config.SkipSecureVerify, skipParam)
        if err != nil {
            return err
        }
        skipParam.HasParsed = true
    }
    if !util.IsElemInSlice(skipParam.Value, config.BoolValueList) {
        return util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, config.SkipSecureVerify, util.LeftBracket+strings.Join(config.BoolValueList, util.VerticalLine)+util.RightBracket))
    }
    return nil
}

// 根据入参构造command
func buildCommand(command *Command, inputCmd []string) []string {
    if len(inputCmd) <= 1 {
        return []string{}
    }
    if isParam(inputCmd[1]) || isNoValueParam(inputCmd[1]) {
        return inputCmd[1:]
    }
    command.service = inputCmd[1]
    if len(inputCmd) > 2 {
        if isParam(inputCmd[2]) || isNoValueParam(inputCmd[2]) {
            return inputCmd[2:]
        }
        command.operation = inputCmd[2]
        if len(inputCmd) > 3 {
            return inputCmd[3:]
        }
    }
    return []string{}
}

// 根据入参构建command对象，并将入参转为map类型
func buildInputParamMapAndCommand(inputCmd []string) (*Command, meta.UserParams, error) {
    command := &Command{}
    params := buildCommand(command, inputCmd)
    userParams, err := parseInputParamToUserParams(command, params)
    return command, userParams, err
}

// 初始化CliLog对象
func SetCliLogger() {
    logConfig, err := config.GetLogConfig()
    if err != nil {
        logConfig = util.NewDefaultLogger(meta.GetLogPath())
    } else {
        logConfig.Path = meta.GetLogPath()
    }

    util.NewCliLogger(logConfig)
}

func doTemplate(ctx *Context) {
    if ctx.command == nil {
        return
    }
    // 若是国际化环境,不提示template命令
    if internationalFlag == config.TrueStr {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, ctx.command.service))
        fmt.Println()
        util.Warnln(util.GetMessage(util.MSG_HCLOUD_HELP_TIP))
        return
    }
    if !checkMultiCmdInput(ctx.command, config.TemplateCmd) {
        templateHelp(ctx.Write)
        return
    }

    ctx.command.operation = strings.ToLower(ctx.command.operation)
    if ctx.command.isHelp {
        templateOperationHelp(ctx.command.operation, ctx.Write)
        return
    }

    util.SetCliLoggerFormat(ctx.command.service, ctx.command.operation)
    if err := getParamMapAndCheck(ctx); err != nil {
        util.Errorln(err)
        util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithTwoParam(util.MSG_SYSTEM_HELP_TIP, ctx.command.service, ctx.command.operation)))
        return
    }
    // 校验入参中的timeout参数是否合法,并根据入参给timeout赋值
    if err := checkTimeoutParams(ctx); err != nil {
        util.Errorln(err)
        return
    }
    if operationFunc, ok := templateOperations[ctx.command.operation]; ok {
        operationFunc(ctx.inputParams)
        return
    }
}
