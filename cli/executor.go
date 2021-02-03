// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "bytes"
    "crypto/tls"
    "encoding/json"
    "fmt"
    "github.com/c-bata/go-prompt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "io/ioutil"
    "net"
    "net/http"
    "os"
    "path/filepath"
    "runtime"
    "sort"
    "strconv"
    "strings"
    "time"
)

// 判断传入的api名称是否存在，存在时返回标准api名称(包含版本信息） 否则返回空字符串
func apiContainParamIgnoreCase(key string, operations *meta.OperationList) (string, meta.OperationDefinition) {
    var opeDef meta.OperationDefinition
    if operations == nil || len(operations.ApiList) == 0 {
        return util.NullString, opeDef
    }
    split := strings.Split(key, util.RefSeparator)
    if len(split) == 0 || len(split) > 2 {
        return util.NullString, opeDef
    }
    var ok bool
    opeDef, ok = operations.ApiList[strings.ToLower(split[0])]
    if !ok {
        return util.NullString, opeDef
    }
    if len(split) == 1 {
        return opeDef.Name, opeDef
    }
    // 输入服务名+版本号：服务名&版本号匹配，返回"服务名/最新版本号"
    for _, version := range opeDef.Versions {
        if strings.EqualFold(version, split[1]) {
            return combApiAndVersion(opeDef.Name, version), opeDef
        }
    }
    return util.NullString, opeDef
}

func isServiceValid(service string) (string, string, error) {
    serviceDefinitionList, isLocalCache, err := getAllService()
    if err != nil {
        util.CliLogError(err)
        return service, util.NullString, err
    }
    standardService, category, valid := checkServiceValid(service, serviceDefinitionList)
    if valid {
        return standardService, category, nil
    }
    if !isLocalCache {
        return service, category, util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, service))
    }

    serviceDefinitionList, err = getServicesFromRemote(config.ServicesUrl)
    if err != nil {
        util.CliLogError(err)
        return service, category, err
    }

    fileName := meta.GetMetadataPath() + meta.ServiceListCnFile
    if requestHeaderLang == requestHeaderEn {
        fileName = meta.GetMetadataPath() + meta.ServiceListEnFile
    }
    writeLocalCache(fileName, serviceDefinitionList)
    standardService, category, valid = checkServiceValid(service, serviceDefinitionList)
    if valid {
        return standardService, category, nil
    }
    return service, category, util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, service))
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

func isOperationValid(command *Command, operation string) (*meta.OperationList, error) {
    operations, isLocalCache, err := getServiceOperations(command.service)
    if err != nil {
        util.CliLogError(err)
        return nil, err
    }

    standardOperation, opeDef := apiContainParamIgnoreCase(operation, operations)
    if standardOperation != util.NullString {
        command.operation = standardOperation
        command.operationDefinition = opeDef
        return operations, nil
    }

    if !isLocalCache {
        return operations, util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, operation))
    }

    remoteOperations, err := getOperationsFromRemote(command.service, config.ApiListUrl)
    if err != nil {
        util.CliLogError(err)
        return nil, err
    }
    apiListName := meta.ApiListCnFile
    if requestHeaderLang == requestHeaderEn {
        apiListName = meta.ApiListEnFile
    }
    fileName := meta.GetFullFileName(command.service, apiListName)
    servicePath := meta.GetServicePath(command.service)
    err = util.MakeDirIfNotExist(servicePath)
    if err == nil {
        newCache := meta.NewFileCache(meta.OperationCacheType, fileName, remoteOperations, true)
        newCache.Write()
    }

    standardOperation, opeDef = apiContainParamIgnoreCase(operation, operations)
    if standardOperation != util.NullString {
        command.operation = standardOperation
        command.operationDefinition = opeDef
        return operations, nil
    }
    return remoteOperations, util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, operation))
}

func checkServiceAndOperation(commandStr []string, command *Command, write io.Writer) bool {
    service := commandStr[1]
    if isParam(service) {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_UNKNOW_COMMAND_ERROR, service))
        fmt.Println()
        util.Warnln(util.GetMessage(util.MSG_HCLOUD_HELP_TIP))
        return false
    }

    standardService, category, err := isServiceValid(service)
    if err != nil {
        util.Errorln(err)
        fmt.Println()
        util.Warnln(util.GetMessage(util.MSG_HCLOUD_HELP_TIP))
        return false
    }
    command.service = standardService
    command.serviceCategory = category
    util.SetCliLoggerFormat(standardService, util.NullString)
    // hcloud service
    if len(commandStr) == 2 {
        command.help(commandStr, write)
        return false
    }

    operation := commandStr[2]

    // hcloud service --help
    if isParam(operation) {
        if !isHelpParam(operation) {
            util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, operation))
            util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithOneParam(util.MSG_SERVICE_HELP_TIP, standardService)))
            return false
        }
        command.help(commandStr, write)
        return false
    }

    operationList, err := isOperationValid(command, operation)
    if err != nil {
        util.Errorln(err)
        fmt.Println()
        AssociationService(write, operationList, standardService, operation)
        return false
    }
    util.SetCliLoggerFormat(command.service, command.operation)
    command.isMultiple = operationList.IsMultiple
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
    paramKey, paramValue := getParamDetail(cliContext.pathParams[0])
    realPath, err := util.CheckUploadFileSize(paramValue, paramKey, util.MaxUploadFileSize)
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
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_PARAM_FILE_PERMISSION_ERROR, paramKey))
        }
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, paramKey, err.Error()))
    }
    cliRequest.Body = jsonBytes
    return nil
}

func obsSaveFile(result string, response *http.Response, cliContext *Context) error {
    format := getOutputFormat(cliContext)
    processOutput(result, format, cliContext.command.definition)

    _, paramValue := getParamDetail(cliContext.pathParams[0])
    dir, objectName, err := getFileDirAndName(paramValue)
    if err != nil {
        return util.UseError.FomatError(err)
    }

    if config.IsPathExist(dir+string(os.PathSeparator)+objectName) && !config.IsMutual {
        var inputStr string
        util.Warnln(util.GetMessage(util.MSG_DOWNLOAD_FILE_STATEMENT))
        _, err = fmt.Scanln(&inputStr)
        if err != nil {
            return util.UseError.FomatError(err)
        }
        if !strings.EqualFold(inputStr, config.Yes) {
            return nil
        }
    }
    config.IsMutual = false
    bodyByte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        return util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, err.Error()))
    }
    err = ioutil.WriteFile(dir+string(os.PathSeparator)+objectName, bodyByte, 0600)
    if err != nil {
        if os.IsPermission(err) {
            return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_SAVE_FILE_DIR_PERMISSION_ERROR, dir))
        }
        if os.IsNotExist(err) {
            return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_SAVE_FILE_DIR_NOT_EXIST_ERROR, dir))
        }
        if strings.Contains(err.Error(), util.NoSpaceToWritStr) {
            return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_SAVE_FILE_DIR_NO_SPACE_ERROR, dir))
        }
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_SAVE_FILE_FAILED, err.Error()))
    }
    return nil
}

func initIamOperation(command *Command) {
    operations := []string{"KeystoneCreateUserTokenByPassword", "KeystoneCreateAgencyToken", "KeystoneCreateUserTokenByPasswordAndMFA"}
    if util.IsContainParam(strings.Split(command.operation, util.RefSeparator)[0], operations) {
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

func constructCommand(commandStr []string, command *Command) (region string, regionIndex int, err error) {
    regionIndex = config.IndexInitValue
    command.isHelp = util.IsHelp(commandStr)
    command.commandType = service

    region, regionIndex = getRegionForYaml(commandStr, command.service, command.operation, command.isHelp)

    if err = checkRegion(command, region, regionIndex); err != nil {
        return
    }
    // 根据region信息添加接口版本信息
    addApiVersionInfo(command, region)
    util.SetCliLoggerFormat(command.service, command.operation)
    if command.definition, err = getProductTemplate(command, region); err != nil {
        util.CliLogError(err)
        return
    }

    command.setServiceCustomOperation()
    ParamsLib = getParamsLib(command.definition)
    return
}

// 校验获取的region是否当前接口可用
func checkRegion(command *Command, region string, regionIndex int) error {
    if region == util.NullString {
        if !command.isHelp {
            return util.UseError.FomatError(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIP))
        }
        return nil
    }

    operationSplit := strings.Split(command.operation, util.RefSeparator)
    regionList, isLocal, err := GetApiRegionList(command.service, operationSplit)
    if err != nil {
        util.CliLogError(err)
        return err
    }

    if util.IsElemInSlice(region, regionList.RegionList) {
        return nil
    }
    if !isLocal {
        return getRegionErrorMessage(regionList.RegionList, region, regionIndex)
    }
    remoteRegionList, err := getApiRegionListFromRemote(command.service, config.RegionListUrl, operationSplit)
    if err != nil {
        util.CliLogError(err)
        return err
    }

    regionListPath := meta.GetServicePath(command.service) + meta.RegionListDir
    if err = util.MakeDirIfNotExist(regionListPath); err == nil {
        suffix := getTemplateNamePrefix(meta.RegionListFile, operationSplit)
        fileName := filepath.Join(meta.GetServicePath(command.service), meta.RegionListDir, suffix+meta.JsonSuffix)
        newCache := meta.NewFileCache(meta.RegionCacheType, fileName, remoteRegionList, true)
        newCache.Write()
    }
    if util.IsElemInSlice(region, remoteRegionList.RegionList) {
        return nil
    }
    return getRegionErrorMessage(remoteRegionList.RegionList, region, regionIndex)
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
        if !command.isAutoComplete && command.isMultiple {
            util.Warnln(util.GetMessageWithThreeParam(util.MSG_MULTIPLE_VERSION_OPERATION_TIP, split[0], targetVersion, split[0]))
        }
        // 用户未传入region时，拼接该接口的Versions中第一个版本号，即最新的版本号
        command.operation += util.RefSeparator + targetVersion
        return
    } else {
        if len(command.operationDefinition.RegionVersionMap) == 0 {
            return
        }
        if regions, ok := command.operationDefinition.RegionVersionMap[region]; ok && len(regions) > 0 {
            sort.Sort(sort.Reverse(sort.StringSlice(regions)))
            targetVersion = regions[0]
            if !command.isAutoComplete && command.isMultiple && len(regions) > 1 {
                util.Warnln(util.GetMessageWithThreeParam(util.MSG_MULTIPLE_VERSION_OPERATION_TIP, split[0], targetVersion, split[0]))
            }
            // 用户未传入版本号时，拼接其第一个版本号，即最新的版本号
            command.operation += util.RefSeparator + targetVersion
        }
    }
}

// 获取region报错信息
func getRegionErrorMessage(regionList []string, region string, regionIndex int) error {
    var regionStr string
    for _, tempRegion := range regionList {
        regionStr = regionStr + util.NewlineSeparator + tempRegion
    }
    if regionIndex == config.CliRegionMark {
        // 如果有cli-region标识，提示cli-region参数不正确
        return util.UseError.FomatError(util.GetMessageWithThreeParam(util.MSG_INPUT_VALID_REGION_FAILED, config.RegionWithCli, region, regionStr))
    }
    return util.UseError.FomatError(util.GetMessageWithThreeParam(util.MSG_INPUT_VALID_REGION_FAILED, config.Region, region, regionStr))
}

// 获取region参数；cli-region优先；region次之；没有region相关参数时获取cli-profile参数值，profile次之；都没有的时候读取当前profile的region值
func getRegionForYaml(commandStr []string, service, operation string, isAutoComplete bool) (string, int) {
    var region string
    regionAndProfileValue, regionIndexTemp := getRegionAndProfileValue(commandStr)
    // regionAndProfileValue索引位与对应的值: 0.cli-region的值;1.region的值;2.cli-profile的值;3.profile的值
    if regionAndProfileValue[0] != util.NullString {
        // 命令中有cli-region时,直接返回cli-region的值,并获得cli-region的标识值-2,方便校验region时的错误提示
        return regionAndProfileValue[0], regionIndexTemp
    }
    if regionAndProfileValue[1] != util.NullString {
        if isAutoComplete {
            // 自动补全或--help时,无cli-region参数的情况下,直接返回当前接口中的region值
            return regionAndProfileValue[1], config.IndexInitValue
        }
        isSpecialServerApi, isCustomizeBodyApi := isSpecialServiceApi(service, operation)
        if !isSpecialServerApi {
            // 非特殊接口不需要询问用户参数位置归属,直接返回region的值
            return regionAndProfileValue[1], config.IndexInitValue
        }
        systemParam, _, both, err := isInCustomizeBody(config.Region, regionAndProfileValue[1], isCustomizeBodyApi)
        if err != nil {
            util.Errorln(err)
            return util.NullString, config.IndexInitValue
        }
        if systemParam {
            // 特殊接口,经用户确认将region作为系统参数,则返回当前region索引位,在获取yaml成功后移除当前命令行中的region,避免transformParam()时再次询问用户
            return regionAndProfileValue[1], regionIndexTemp
        }
        if both {
            // 特殊接口,经用户确认将region同时作为系统参数和接口参数,则返回当前region,索引位返回-1,表示不移除当前region
            return regionAndProfileValue[1], config.IndexInitValue
        }
    }
    if region == util.NullString {
        // 参数中没有cli-region & region,或特殊接口时region经用户确认为接口参数,本方法前文中也未能给region赋值,则需要从profile里获取region信息
        region = getRegionValueFromCmdProfile(regionAndProfileValue[2], regionAndProfileValue[3])
    }
    return region, config.IndexInitValue
}

// 从入参的profile和cli-profile参数中获取region信息
func getRegionValueFromCmdProfile(cliProfileValue, nonCliProfileValue string) (region string) {
    var profileName string
    c, err := config.GetConfiguration()
    if err != nil {
        util.CLIDebug(err.Error())
        return
    }
    profileName = c.CurrentProfile
    if cliProfileValue != util.NullString {
        profileName = cliProfileValue
    } else if cliProfileValue == util.NullString && nonCliProfileValue != util.NullString {
        profileName = nonCliProfileValue
    }
    for _, profile := range c.Profiles {
        if profile.ProfileName == profileName {
            return profile.Region
        }
    }
    return
}

func operatorMeta(metaCommand []string, write io.Writer) {
    if len(metaCommand) == 2 || util.IsHelp(metaCommand) || !isMetaCmdValid(metaCommand) {
        MetaCmdHelp(write)
        return
    }

    meta.ClearMeta()
}

func doLogCmd(multiLevelCmd []string, write io.Writer) {
    if !checkMultiCmdInput(multiLevelCmd, config.LogCmd) {
        config.LogOperationHelp(write)
        return
    }

    operation := strings.ToLower(multiLevelCmd[2])
    if util.IsHelp(multiLevelCmd) {
        config.LogDetailOperationHelp(operation, write)
        return
    }

    if strings.EqualFold(operation, config.ShowOperation) {
        if len(multiLevelCmd) > 3 {
            util.UseError.Errorln(fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, multiLevelCmd[3])))
            config.LogDetailOperationHelp(operation, write)
            return
        }
        config.ShowLogConfig(write)
        return
    }

    err := checkParamsFormat(multiLevelCmd[3:])
    if err != nil {
        util.UseError.Errorln(err)
        util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithTwoParam(util.MSG_SYSTEM_HELP_TIP, logOperate, operation)))
        return
    }

    paramMap, err := checkLogSetParam(parseInputParamToMap(multiLevelCmd[3:]))
    if err != nil {
        util.UseError.Errorln(err)
        util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithTwoParam(util.MSG_SYSTEM_HELP_TIP, logOperate, operation)))
        return
    }

    err = config.SetLogConfig(paramMap)
    if err != nil {
        util.Errorln(err)
    }
}

func checkLogSetParam(paramMap map[string]string) (map[string]int, error) {
    logMap := make(map[string]int, 4)
    if len(paramMap) == 0 {
        return logMap, fmt.Errorf(util.GetMessage(util.MSG_PARAM_NO_ERROR))
    }
    for k, v := range paramMap {
        operationFunc, ok := config.LogCheckOperations[k]
        if !ok {
            return logMap, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, k))
        }
        value, err := operationFunc(k, v)
        if err != nil {
            return logMap, err
        }
        logMap[k] = value
    }
    return logMap, nil
}

func doConfigureCmd(multiLevelCmd []string, write io.Writer) {
    if !checkMultiCmdInput(multiLevelCmd, config.ConfigureCmd) {
        config.ConfigureHelp(write)
        return
    }

    operation := strings.ToLower(multiLevelCmd[2])
    if util.IsHelp(multiLevelCmd) {
        config.ConfigureOperationHelp(operation, write)
        return
    }

    paramMap, err := getParamMapAndCheck(operation, multiLevelCmd)
    if err != nil {
        util.UseError.Errorln(err)
        util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithTwoParam(util.MSG_SYSTEM_HELP_TIP, configureOperate, operation)))
        return
    }
    if operationFunc, ok := config.ConfigureOperations[operation]; ok {
        operationFunc(paramMap)
        return
    }
    util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_ERROR, operation))
    config.ConfigureHelp(write)
}

func doAutoCompleteCmd(multiLevelCmd []string, write io.Writer) {
    if !checkMultiCmdInput(multiLevelCmd, config.CompleteCmd) {
        config.AutoCompleteHelp(write)
        return
    }

    operation := strings.ToLower(multiLevelCmd[2])
    if util.IsHelp(multiLevelCmd) {
        config.AutoCompleteOperationHelp(operation, write)
        return
    }

    if len(multiLevelCmd) > 3 {
        util.UseError.Errorln(fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, multiLevelCmd[3])))
        return
    }

    if strings.EqualFold(operation, config.On) {
        openAutoComplete()
        return
    }
    closeAutoComplete()
}

// 获取API所有命令参数集合，部分API可能没有参数
func getParamsLib(serverDefinition *meta.ApiDefinition) []meta.InnerParam {
    return serverDefinition.Params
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

    if apiDefinition.Request.Body == nil {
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
        util.CLIDebug("Failed to get request template body.")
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
        }
    }
    if len(res) == 0 {
        return bodyMap
    } else {
        return res
    }
}

func transArrayQueryParam(paramKey string, paramValue string, innerParam *meta.InnerParam) (string, error) {
    if !strings.Contains(innerParam.ParamName, util.ParamArray) || ParamPosition(innerParam.Position) != query {
        return paramKey, nil
    }
    paramKeys := strings.Split(paramKey, util.Separator)
    num, err := strconv.Atoi(paramKeys[len(paramKeys)-1])
    if err != nil {
        return paramKey, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
    }

    // 数组元素校验
    if innerParam.ParamType == string(arrayStringType) {
        err = IsStringValueValid(innerParam, paramValue)
    } else if innerParam.ParamType == string(arrayIntegerType) {
        _, err = IsIntegerValueValid(innerParam, paramValue)
    } else if innerParam.ParamType == string(arrayNumberType) || innerParam.ParamType == string(arrayFloatType) {
        _, err = IsFloatValueValid(innerParam, paramValue)
    }
    if err != nil {
        return paramKey, err
    }

    // 数组元素个数校验
    if innerParam.MaxItems != 0 && float64(num) > (innerParam.MaxItems) {
        return paramKey, fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, paramKey, fmt.Sprintf("%v", innerParam.MinItems), fmt.Sprintf("%v", innerParam.MaxItems)))
    }

    return paramKey[:strings.LastIndex(paramKey, util.Separator)], nil
}

// 交互，让用户判断当前参数是系统参数/接口参数/同时为系统参数&接口参数
func isInCustomizeBody(paramKey, paramValue string, isCustomize bool) (systemParam, interfaceParam, both bool, err error) {
    var inputStr string
    if isCustomize {
        util.Warnln(util.GetMessageWithTwoParam(util.MSG_PARAMETER_POSITION_WITH_CUSTOMIZE_CONFIRM_TIP, paramKey, util.ParamPrefix+paramKey))
    } else {
        util.Warnln(util.GetMessageWithTwoParam(util.MSG_PARAMETER_POSITION_CONFIRM_TIP, paramKey, util.ParamPrefix+paramKey))
    }
    _, err = fmt.Scanln(&inputStr)
    if err == nil {
        if strings.EqualFold(inputStr, config.ATip) {
            util.Warnln(util.GetMessageWithTwoParam(util.MSG_AVOID_INTERACTION_CHANGE_PARAM_TIP, util.ParamPrefix+config.ReservedParamLib[paramKey]+util.EqualSign+paramValue, util.ParamPrefix+paramKey+util.EqualSign+paramValue))
            return true, false, false, nil
        }
        if strings.EqualFold(inputStr, config.BTip) {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_JSONINPUT_INVOKE_TIP, supportJsonInputUrl))
            return false, true, false, nil
        }
        if strings.EqualFold(inputStr, config.CTip) {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_AVOID_INTERACTION_ADD_PARAM_TIP, util.ParamPrefix+config.ReservedParamLib[paramKey]+util.EqualSign+paramValue))
            return false, false, true, nil
        }
        return false, false, false, util.UseError.FomatError(util.GetMessage(util.MSG_INVALID_PARAMETER))
    }
    return false, false, false, util.CliError.FomatError(err)
}

func getCurrentProfile(options []string) (config.Profile, error) {
    profileName, paramKey := getReservedItemValueByName(options, config.ProfileField)
    if len(profileName) > 0 {
        profile, err := config.GetProfile(profileName, paramKey)
        if err != nil {
            return profile, err
        }
        return profile, nil
    }

    return config.LoadCurrentProfile()
}

func setObjectParamValue(paramKey, paramValue string, upItem map[string]interface{}) {
    var paramMap = make(map[string]interface{})
    var strData = []byte(paramValue)
    err := json.Unmarshal(strData, &paramMap)
    // 如果不是json字符串，转换失败，直接作为字符串赋给对应key
    if err != nil {
        upItem[paramKey] = paramValue
    } else {
        upItem[paramKey] = paramMap
    }
}

func getKeyFromKeys(keys []string) string {
    tempKey := keys[len(keys)-1]
    if util.IsDigits(tempKey) {
        tempKey = keys[len(keys)-2]
    }
    return tempKey
}

// 遇到数值时 构造数组对象处理
func handleArrayWhenSetParam(item, upItem *interface{}, keys []string, idx int) (arrayIndex int, err error) {
    // 遇到数字表示当前项目为数组
    param := keys[0]
    for i := 1; i <= idx; i++ {
        param += util.Separator + keys[i]
    }
    itemSlice, ok := (*item).([]interface{})
    if !ok {
        return 0, util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_META_PARAM_NOT_ARRAY_ERROR, param))
    }
    arrayLen := len(itemSlice)
    arrayIdx, err := getAndCheckArrayIdx(param, keys[idx])
    if err != nil {
        return 0, util.UseError.FomatError(err.Error())
    }

    if arrayIdx <= arrayLen {
        // array has been build
        *item = itemSlice[arrayIdx-1]
    } else {
        if (arrayIdx - arrayLen) > 1 {
            // 如果当前索引与已有的数组长度差异大于1，说明入参不连续，索引位出现跳跃式增长，不允许
            return 0, util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_NOCONTINUOUS_ERROR, param))
        }

        // 以数组中索引为为0的内容为模板，克隆一份其空内容（value值清空），作为待添加的新索引位的目标参数
        var newItem = util.DeepCopyObjItems(itemSlice[0])
        if itemMap, ok := (*upItem).(map[string]interface{}); ok {
            itemSlice = append(itemSlice, newItem)
            itemMap[keys[idx-1]] = itemSlice
            *item = itemSlice[arrayIdx-1]
        } else {
            util.CLIDebug("Set request body err: upItem is not a map.")
            return 0, util.CliError.FomatError(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR))
        }
    }
    return arrayIdx, nil
}

// 构建body值
func setParamValue(param string, bodyMap map[string]interface{}, innerParam meta.InnerParam) (err error) {
    objName := util.NullString
    var item, upItem interface{}
    var index int
    paramKey, paramValue := getParamDetail(param)
    keys := strings.Split(paramKey, util.Separator)
    if bodyMap == nil {
        util.CLIDebug("BodyMap is nil.")
        return util.CliError.FomatError(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR))
    }
    item = bodyMap
    upItem = bodyMap
    for i := 0; i < len(keys); i++ {
        objName += keys[i] + util.Separator
        if util.IsDigits(keys[i]) {
            if index, err = handleArrayWhenSetParam(&item, &upItem, keys, i); err != nil {
                return err
            }
            continue
        }
        upItem = item
        val, ok := item.(map[string]interface{})
        if !ok {
            if index, err = handleArrayWhenSetParam(&item, &upItem, keys, i); err != nil {
                return err
            }
            continue
        }
        if item = val[keys[i]]; item == nil {
            // 如果是自定义名字的对象 先通过空字符串获取到对象
            newItem := val[util.NullString]
            item = util.DeepCopyObjItems(newItem)
            if item == nil {
                return util.CliError.FomatError(util.GetMessageWithTwoParam(util.MSG_GET_OBJ_BY_META_FAILED_ERROR, strings.TrimPrefix(paramKey, "body."), strings.TrimPrefix(strings.TrimSuffix(objName, util.Separator), "body.")))
            }
            // 然后将对应的自定义名字设置上
            upItem.(map[string]interface{})[keys[i]] = item
        }
    }
    if err := checkAndSetParamValue(upItem.(map[string]interface{}), index, getKeyFromKeys(keys), paramValue, innerParam); err != nil {
        return util.UseError.FomatError(err)
    }
    return nil
}

func getInnerParam(param string) (meta.InnerParam, error) {
    // 获取参数的key值
    paramKey, _ := getParamDetail(param)

    // 将参数中数组的索引转为模板中的
    paramName := replaceDigits(paramKey)

    for index := 0; index < len(ParamsLib); index++ {

        innerParam := ParamsLib[index]
        paramNameTemp := paramName
        if strings.EqualFold(innerParam.Position, string(formData)) {
            paramNameTemp = addBodyPrefix(paramName)
        }
        if strings.Contains(innerParam.ParamName, util.ParamObject) {
            if util.IsParameterMatchName(paramNameTemp, addBodyPrefix(innerParam.ParamName)) {
                return innerParam, nil
            }
        } else {
            if paramNameTemp == addBodyPrefix(innerParam.ParamName) {
                return innerParam, nil
            }
        }
    }
    return meta.InnerParam{}, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
}

// 使用原始的body体， 通过cli层级关系 填充json，然后删除空白的参数
func buildBodyInner(bodyParams []string, bodyMap map[string]interface{}) (interface{}, error) {
    var validBody interface{}
    var param string

    for index := 0; index < len(bodyParams); index++ {

        param = bodyParams[index]
        innerParam, err := getInnerParam(param)
        if err != nil {
            return nil, util.UseError.FomatError(err)
        }

        err = setParamValue(param, bodyMap, innerParam)
        if err != nil {
            return nil, err
        }
    }
    // 清理body中的因自定义参数key即{*}而添加的模板空值参数，这些参数在模板填充过程中并未被赋值，入参中的具体key及value被追加其后
    validBody = util.CopyValidObjItem(bodyMap)

    return validBody, nil
}

func addBodyPrefix(inParam string) string {
    return "body." + inParam
}

func buildBody(bodyParams []string, bodyTemplate map[string]interface{}) (map[string]interface{}, error) {
    var tempParams []string
    for index := 0; index < len(bodyParams); index++ {
        tempParam := util.ParamPrefix + addBodyPrefix(bodyParams[index][2:])
        tempParams = append(tempParams, tempParam)
    }

    targetBody, err := buildBodyInner(tempParams, bodyTemplate)
    if err != nil {
        return nil, err
    }
    if bodyMap, ok := targetBody.(map[string]interface{}); ok {
        return bodyMap, nil
    }
    util.CLIDebug("Target request body is not a map.")
    return nil, util.CliError.FomatError(util.GetMessage(util.MSG_META_BODY_STR_PARSE_FAILED_ERROR))
}

func constructUrl(scheme, host, path, query string) string {
    return scheme + "://" + host + path + query
}

func buildHeader(headers []string, addHeader func(string)) {
    headerLen := len(headers)
    for index := 0; index < headerLen; index++ {
        addHeader(headers[index])
    }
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
            return nil, fmt.Errorf("request data is invalid io.Reader")
        }
    } else {
        body = ioutil.NopCloser(bytes.NewBuffer([]byte(util.NullString)))
    }

    return body, nil
}

func sendRequest(request *http.Request, retryCount int) (*http.Response, error) {
    var isTargetApi bool
    if retryCount != -1 {
        isTargetApi = true
    } else {
        retryCount = 0
    }

    client := buildHttpClient(TimeoutMap[config.ReadTimeout], TimeoutMap[config.ConnectTimeout])
    request.Header.Add(userAgentKey, fmt.Sprintf(userAgentValue, config.GetVersion(), runtime.GOOS, runtime.GOARCH))
    for i := 0; i < retryCount+1; i++ {
        response, err := client.Do(request)
        if err != nil {
            if strings.Contains(err.Error(), "No connection") || strings.Contains(err.Error(), "i/o timeout") {
                continue
            } else if strings.Contains(err.Error(), "Client.Timeout") {
                return response, util.UseError.FomatError(util.GetMessage(util.MSG_READ_TIMEOUT_TIP))
            } else {
                return response, util.OpenApiError.FomatError(err)
            }
        } else if response != nil && isConnectError(response.StatusCode) {
            if i < retryCount {
                continue
            }
            if isTargetApi {
                return nil, util.OpenApiError.FomatError(util.GetMessageWithThreeParam(util.MSG_SERVICE_RETRY_ERROR,
                    strconv.Itoa(i+1), strconv.Itoa(i), response.Status))
            }
        }
        return response, nil
    }
    if isTargetApi {
        return nil, util.OpenApiError.FomatError(util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_RETRY_ERROR,
            strconv.Itoa(retryCount+1), strconv.Itoa(retryCount)))
    }
    return nil, util.OpenApiError.FomatError(util.GetMessage(util.MSG_CONNECT_TIMEOUT_ERROR))
}

func buildHttpClient(readTimeout, connectTimeout time.Duration) *http.Client {
    client := &http.Client{
        // 指定此客户端请求的时间限制。超时包括连接时间、任何重定向和读取响应正文。零表示没有超时
        Timeout: readTimeout,
        Transport: &http.Transport{
            Proxy: http.ProxyFromEnvironment,
            DialContext: (&net.Dialer{
                // 拨号等待连接完成的最大时间，零表示没有超时
                Timeout: connectTimeout,
                // 指定活动网络连接的保活探测间隔。如果为零，则使用默认值（当前为15秒）发送保活探测（如果协议和操作系统支持）。
                KeepAlive: 30 * time.Second,
                DualStack: true,
            }).DialContext,
            ForceAttemptHTTP2: true,
            MaxIdleConns:      100,
            // 空闲（保持活动）连接在关闭它之前保持空闲的最长时间。
            IdleConnTimeout: 90 * time.Second,
            // 等待TLS握手的最大时长，零表示没有超时
            TLSHandshakeTimeout: 10 * time.Second,
            // 指定在请求具有“Expect: 100-continue”标头时，在完全写入请求标头后等待服务器的第一个响应标头的时间量。零表示没有超时，并导致立即发送正文，而无需等待服务器批准。此时间不包括发送请求头的时间。
            ExpectContinueTimeout: 1 * time.Second,
            TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12, MaxVersion: tls.VersionTLS13},
        },
    }

    if InnerRequestFlag {
        client = &http.Client{
            Timeout: readTimeout,
            Transport: &http.Transport{
                DialContext: (&net.Dialer{
                    // 拨号等待连接完成的最大时间，零表示没有超时
                    Timeout: connectTimeout,
                }).DialContext,
                TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
            },
        }
    }
    return client
}

func restInvoke(preRequest *meta.CLIRequest, profile *config.Profile, write io.Writer) (*http.Response, error) {
    url := constructUrl(preRequest.Scheme, preRequest.Host, preRequest.Path, preRequest.Query)
    body, err := formatRequestData(preRequest.Body)
    if err != nil {
        return nil, util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, err.Error()))
    }

    request, err := http.NewRequest(strings.ToUpper(preRequest.Method), url, body)
    if err != nil {
        return nil, util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, err.Error()))
    }

    if !getContentTypeParam(preRequest.Headers) {
        if len(preRequest.ContentType) == 0 {
            request.Header.Add(contentTypeKey, tagApplicationJson)
        } else {
            request.Header.Add(contentTypeKey, preRequest.ContentType)
        }
    }

    buildHeader(preRequest.Headers, func(headerParam string) {
        itemKey, itemValue := getParamDetail(headerParam)
        request.Header.Add(itemKey, itemValue)
    })
    if preRequest.XApiexplorerAuth {
        err = getCredential(request, profile, preRequest.AuthMode)
        if err != nil {
            return nil, err
        }
    }
    if util.IsDryRun() {
        buildRequestWhenDryRun(request, preRequest, url, write)
        return nil, nil
    }
    util.CliLogInfoAndDebug("url: " + url)
    response, err := sendRequest(request, profile.RetryCount)
    if err != nil {
        return nil, err
    }
    return response, nil

}

func isSuccess(statusCode int) bool {
    if statusCode >= 200 && statusCode < 300 {
        return true
    }

    return false
}

func isConnectError(statusCode int) bool {
    if statusCode == 503 {
        return true
    }
    return false
}

func isServerError(statusCode int) bool {
    if statusCode >= 500 && statusCode < 600 {
        return true
    }

    return false
}

func isJobFinish(statusMap map[string]interface{}, waitOpera *meta.WaitDefinition) bool {
    for index := 0; index < len(waitOpera.Status); index++ {
        if statusMap["status"] == waitOpera.Status[index] {
            return false
        }
    }

    return true
}

func needPrintBody(service, operation string) bool {
    splits := strings.Split(operation, util.RefSeparator)
    if strings.EqualFold(obsServer, service) && strings.EqualFold("GetObject", splits[0]) {
        return false
    }

    return true
}

func getContentType(response *http.Response) string {
    if len(response.Header["Content-Type"]) > 0 {
        return response.Header["Content-Type"][0]
    }

    return util.NullString
}

func iamPrintToken(result string, response *http.Response, cliContext *Context) error {
    headerByte, err := json.Marshal(response.Header)
    if err != nil {
        util.CliError.Errorln(util.GetMessage(util.MSG_PARSE_RESPONSE_FAILED))
        for k, v := range response.Header {
            fmt.Println(k + config.Colon + util.OneSpaceStr + strings.Join(v, config.Semicolon))
        }
        util.PrintPrettyJson(result, nil)
    } else {
        headerStr := string(headerByte)
        result = "{\"response_body\":" + result + ",\"response_header\":" + headerStr + "}"
        format := getOutputFormat(cliContext)
        processOutput(result, format, cliContext.command.definition)
    }

    return nil
}

func processResponse(response *http.Response, cliContext *Context) {
    bodyByte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        util.CliLogError(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, err.Error()))
        util.CliError.Errorln(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, err.Error()))
        return
    }

    defer func() {
        if response != nil {
            err = response.Body.Close()
        }
    }()

    // body maybe read more than one times
    response.Body = ioutil.NopCloser(bytes.NewBuffer(bodyByte))

    bodyStr := string(bodyByte)

    contentType := getContentType(response)
    util.CLIDebug(fmt.Sprintf("Api response status code: %v", response.StatusCode))
    if strings.Contains(contentType, xmlContentType) {
        bodyStr, err = util.ConvertXMLtoJson(bodyStr)
        if err != nil {
            util.CliError.Errorln(util.GetMessageWithTwoParam(util.MSG_JSON_OR_XML_PARSE_FAIL_PRINT_ERROR, "xml", err.Error()))
            util.CliLogError(util.GetMessageWithTwoParam(util.MSG_JSON_OR_XML_PARSE_FAIL_PRINT_ERROR, "xml", err.Error()))
            fmt.Println(bodyStr)
            return
        }
    }

    if isSuccess(response.StatusCode) {
        doOutput(bodyStr, response, cliContext)
        return
    }
    if isServerError(response.StatusCode) || strings.Contains(contentType, htmlContentType) {
        util.CliLogErrorAndPrintln(response.Status)
        return
    }
    if bodyStr == util.NullString {
        return
    }
    if contentType == util.NullString {
        util.CliLogErrorAndPrintln(bodyStr)
    } else {
        result, errorCenterLink := util.GetPrettyJson(bodyStr, cliContext.command.service)
        util.CliLogErrorAndPrintln(result)
        if errorCenterLink != util.NullString {
            fmt.Println(errorCenterLink)
        }
    }
}

func setProfileFromConfig(cliContext *Context, tempProfile *config.Profile) error {
    // 根据命令行输入的--profile字段的值加载profile信息
    profile, err := getCurrentProfile(cliContext.options)
    if err != nil {
        return err
    }

    modeValue, modeKey := getReservedItemValueByName(cliContext.options, config.Mode)
    if err = profile.SetAuthMode(modeValue, modeKey); err != nil {
        return err
    }
    if tempProfile.Region != util.NullString {
        profile.Region = tempProfile.Region
    }

    if tempProfile.ProjectId != util.NullString {
        profile.ProjectId = tempProfile.ProjectId
    }

    if profile.ProjectId == util.NullString && cliContext.command.hasProjectIdParam {
        setProjectIdByRemote(&profile)
    }

    if err = exchangeCurrentToken(cliContext.command.hasProjectIdParam, &profile); err != nil {
        util.CliLogWarning(fmt.Sprintf("exchange current Token failed: %v", err))
        util.CLIDebug(fmt.Sprintf("exchange current Token failed: %v", err))
    }

    if err = profile.IsValid(); err != nil {
        return util.UseError.FomatError(err)
    }

    cliContext.profile = &profile
    return nil
}

func processServiceCommand(serviceCmd []string, write io.Writer) {
    // 移除某些参数(--dryrun)
    serviceCmd = removeSystemParam(serviceCmd, util.ParamDryRun)
    if err := checkTimeoutParams(serviceCmd); err != nil {
        util.UseError.Errorln(err)
        return
    }
    command := &Command{}
    if !checkServiceAndOperation(serviceCmd, command, write) {
        return
    }
    originOperation := command.operation
    // 校验参数是否合法
    if err := checkParamsFormat(serviceCmd[3:]); err != nil {
        util.UseError.Errorln(err)
        return
    }

    regionValue, regionIndex, err := constructCommand(serviceCmd, command)

    if err != nil {
        util.Errorln(err)
        return
    }

    if command.isHelp {
        command.help(serviceCmd, write)
        return
    }

    // 如果是特殊服务且只存在region参数，且region被用户确认为系统参数，在此时删除region，避免后续处理时混淆
    if regionIndex >= 0 {
        serviceCmd = append(serviceCmd[:regionIndex], serviceCmd[regionIndex+1:]...)
    }
    // 校验必填参数
    if err := checkRequiredParam(command, serviceCmd[3:]); err != nil {
        util.UseError.Errorln(err)
        // 根据用户命令行中传入的接口名中是否有版本号，判断提示中是否添加版本信息
        if len(strings.Split(originOperation, util.RefSeparator)) == 1 {
            util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithTwoParam(util.MSG_API_HELP_TIP, command.service, strings.Split(command.operation, util.RefSeparator)[0])))
        } else {
            util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithTwoParam(util.MSG_API_HELP_TIP, command.service, command.operation)))
        }
        return
    }

    cliContext, err := NewCLIContext(command, serviceCmd[3:], regionValue)
    if err != nil {
        util.Errorln(err)
        return
    }
    cliContext.Write = write
    setTableParams(cliContext, command.definition)
    // 构建上报用户信息
    wg.Add(1)
    go SendCmdReportInfo(command.operation, cliContext.profile, serviceCmd)
    command.execute(cliContext)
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

    // 判断是否进入交互式模式
    if util.IsContainParam(ParamInteractive, inputCmd) {
        execPrompt()
        return
    }

    write := io.Writer(os.Stdout)

    // 移除某些参数(--debug -y)
    inputCmd = removeSystemParam(inputCmd, util.ParamDebug, yes)

    // 处理 hcloud(command长度小于2的情况) 与 hcloud --help
    isHelp, err := preCheckHelp(inputCmd)
    if err != nil {
        util.UseError.Errorln(err)
        return
    }
    if isHelp {
        // 上报用户信息
        wg.Add(1)
        go SendHelpReportInfo(util.NullString, inputCmd)
        if len(inputCmd) < 2 {
            SystemHelp(false, write)
        } else {
            SystemHelp(true, write)
        }
        wg.Wait()
        return
    }

    product := strings.ToLower(inputCmd[1])
    // 处理系统命令
    if operationFunc, ok := CmdOperations[product]; ok {
        operationFunc(inputCmd, write)
        return
    }

    processServiceCommand(inputCmd, write)
    wg.Wait()
}

// 进入交互式模式
func execPrompt() {
    p := prompt.New(Executor,
        PromptComplete,
        prompt.OptionPrefix("> hcloud "),
        prompt.OptionShowCompletionAtStart(),
        prompt.OptionCompletionOnDown(),
    )
    defer func() {
        if r := recover(); r != nil {
            fmt.Println(util.NewlineSeparator + util.GetMessage(util.MSG_INTERACTIVE_UNKNOWN_ERROR))
        }
    }()
    p.Run()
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
