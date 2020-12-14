// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "bytes"
    "crypto/tls"
    "encoding/json"
    "fmt"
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

// 根据region，接口名，语言拼接本地文件的文件名
func getTemplateNamePrefix(region string, operation []string) (suffix string) {
    suffix = operation[0]
    var apiVersion string
    if len(operation) == 2 && operation[1] != util.NullString {
        // 入参版本中可能存在“：”, 不能把“：”作为文件名的一部分，所以将版本信息的“：”全部替换为“@”
        apiVersion = strings.ReplaceAll(operation[1], config.Colon, atSign)
        suffix += underLine + apiVersion
    }
    if region != util.NullString {
        suffix += underLine + region
    }
    suffix += underLine + util.Language
    return
}

func checkParamFormat(param string) bool {

    if isNoValueParam(param) {
        return true
    }

    if isParam(param) {
        idx := strings.Index(param, util.EqualSign)
        if (idx > 2) && (idx < len(param)-1) {
            key := param[2:idx]
            value := param[idx+1:]
            if len(key) > 0 && len(value) > 0 {
                return true
            }
        }
    }

    return false
}

func checkParamsFormat(params []string) error {
    if util.IsHelp(params) {
        return nil
    }
    for index := 0; index < len(params); index++ {
        if !checkParamFormat(params[index]) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_FORMAT_ERROR, params[index]))
        }
    }

    return nil
}

// 参数格式 --param
func isParam(input string) bool {
    return strings.HasPrefix(input, util.ParamPrefix)
}

func isHelpParam(input string) bool {
    return strings.EqualFold(input, paramHelp)
}

func isNoValueParam(input string) bool {
    return util.IsContainParam(input, cliNoValueParamList)
}

func getCommandParams(input []string) []string {
    if len(input) < 2 {
        return nil
    }
    product := input[1]

    if isParam(product) {
        return input[1:]
    }

    if IsSingleSystemCommand(product) && (len(input) > 2) {
        return input[2:]
    }

    if len(input) > 3 {
        return input[3:]
    }

    return nil
}

func getParamDetail(param string) (paramKey, paramValue string) {
    if isNoValueParam(param) {
        return param[2:], util.NullString
    }

    if isParam(param) {
        idx := strings.Index(param, util.EqualSign)
        if (idx > 2) && (idx < len(param)-1) {
            paramKey = param[2:idx]
            paramValue = param[idx+1:]
        }
    }

    return
}

func getItemValueByName(inputs []string, target string) string {
    for index := 0; index < len(inputs); index++ {
        input := inputs[index]
        inputKey, inputValue := getParamDetail(input)
        if strings.EqualFold(inputKey, target) {
            return inputValue
        }
    }

    return util.NullString
}

// 判断传入的service名称是否存在，存在时返回标准service名称 否则返回原数据
func isContainParamIgnoreCase(key string, param []string) (contain bool, value string) {
    for index := 0; index < len(param); index++ {
        if strings.EqualFold(param[index], key) {
            return true, param[index]
        }
    }
    return false, key
}

// 判断传入的api名称是否存在，存在时返回标准api名称(包含版本信息） 否则返回原数据
func apiContainParamIgnoreCase(key string, operations map[string][]string) (bool, string) {
    split := strings.Split(key, util.RefSeparator)
    if len(split) == 0 || len(split) > 2 {
        return false, key
    }
    for apiName, apiVersions := range operations {
        if !strings.EqualFold(apiName, split[0]) {
            continue
        }
        if len(split) == 1 {
            // 输入服务名 ：服务名 & first版本号匹配↓
            if len(apiVersions) == 0 {
                return true, apiName
            }
            return true, apiName + util.RefSeparator + apiVersions[0]
        }
        // 输入服务名 + 版本号 ：服务名 & 版本号匹配
        for _, version := range apiVersions {
            if strings.EqualFold(version, split[1]) {
                return true, apiName + util.RefSeparator + version
            }
        }
        return false, key
    }
    return false, key
}

func isServiceValid(service string) (string, error) {
    services, globalService, isLocalCache, err := getAllService()
    if err != nil {
        util.CliLogError(err)
        return service, err
    }
    valid, standardService := isContainParamIgnoreCase(service, services)
    if valid {
        config.IsGlobalService = util.IsContainParam(service, globalService)
        return standardService, nil
    }

    if !isLocalCache {
        return service, util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, service))
    }

    remoteServices, globalRegion, err := getServicesFromRemote(config.ServicesUrl)
    if err != nil {
        util.CliLogError(err)
        return service, err
    }

    // 写入文件前，对服务进行排序
    sort.Strings(remoteServices)
    sort.Strings(globalRegion)
    fileName := meta.GetMetadataPath() + meta.ServiceListCnFile
    if util.Language == util.LangEn {
        fileName = meta.GetMetadataPath() + meta.ServiceListEnFile
    }
    writeLocalCache(fileName, remoteServices, globalRegion)
    valid, standardService = isContainParamIgnoreCase(service, remoteServices)
    if valid {
        config.IsGlobalService = util.IsContainParam(service, globalService)
        return standardService, nil
    }
    return service, util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, service))
}

func isOperationValid(service string, operation string) (string, *meta.OperationList, error) {
    operations, isLocalCache, err := getServiceOperations(service)
    if err != nil {
        util.CliLogError(err)
        return operation, nil, err
    }

    contain, standardOperation := apiContainParamIgnoreCase(operation, operations.ApiList)
    if contain {
        return standardOperation, operations, nil
    }

    if !isLocalCache {
        return operation, operations, util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, operation))
    }

    remoteOperations, err := getOperationsFromRemote(service, config.ApiListUrl)
    if err != nil {
        util.CliLogError(err)
        return operation, nil, err
    }
    apiListName := meta.ApiListCnFile
    if util.Language == util.LangEn {
        apiListName = meta.ApiListEnFile
    }
    fileName := meta.GetFullFileName(service, apiListName)
    servicePath := meta.GetServicePath(service)
    err = util.MakeDirIfNotExist(servicePath)
    if err == nil {
        newCache := meta.NewFileCache(meta.OperationCacheType, fileName, remoteOperations, true)
        newCache.Write()
    }

    contain, standardOperation = apiContainParamIgnoreCase(operation, operations.ApiList)
    if contain {
        return standardOperation, remoteOperations, nil
    }
    return operation, remoteOperations, util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, operation))
}

func checkServiceAndOperation(commandStr []string, write io.Writer) (bool, bool) {
    service := commandStr[1]
    if isParam(service) {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_UNKNOW_COMMAND_ERROR, service))
        fmt.Println()
        util.Warnln(util.GetMessage(util.MSG_HCLOUD_HELP_TIP))
        return false, false
    }

    standardService, err := isServiceValid(service)
    if err != nil {
        util.Errorln(err)
        fmt.Println()
        util.Warnln(util.GetMessage(util.MSG_HCLOUD_HELP_TIP))
        return false, false
    }

    commandStr[1] = standardService

    helpCmd := &Command{
        service: standardService,
        isHelp:  true,
    }

    util.SetCliLoggerFormat(standardService, util.NullString)
    // hcloud service
    if len(commandStr) == 2 {
        helpCmd.help(commandStr, write)
        return false, false
    }

    operation := commandStr[2]

    // hcloud service --help
    if isParam(operation) {
        if !isHelpParam(operation) {
            util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, operation))
            util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithOneParam(util.MSG_SERVICE_HELP_TIP, standardService)))
            return false, false
        }
        helpCmd.help(commandStr, write)
        return false, false
    }

    standardOperation, operationList, err := isOperationValid(standardService, operation)
    if err != nil {
        util.Errorln(err)
        fmt.Println()
        AssociationService(write, operationList, standardService, operation)
        return false, false
    }

    commandStr[2] = standardOperation
    util.SetCliLoggerFormat(standardService, standardOperation)
    return true, operationList.IsMultiple
}

// 获取文件目录和文件名
func GetFileDirAndName(paramValue string) (string, string, error) {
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
    _, filename, err := GetFileDirAndName(realPath)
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
    dir, objectName, err := GetFileDirAndName(paramValue)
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

func constructCommand(commandStr []string, isMultiple bool) (command Command, region string, regionIndex int, err error) {
    regionIndex = config.IndexInitValue
    command.service = commandStr[1]
    command.operation = commandStr[2]
    command.isMultiple = isMultiple
    command.isHelp = util.IsHelp(commandStr)
    command.commandType = service

    region, regionIndex = getRegionForYaml(commandStr, command.service, command.operation, command.isHelp)

    if err = checkRegion(command, region, regionIndex); err != nil {
        return
    }

    if command.definition, err = getProductTemplate(command.service, command.operation, region, command.isMultiple); err != nil {
        util.CliLogError(err)
        return
    }

    command.setServiceCustomOperation()
    ParamsLib = getParamsLib(command.definition)
    return
}

// 校验获取的region是否当前接口可用
func checkRegion(command Command, region string, regionIndex int) error {

    if region == util.NullString {
        if !command.isHelp {
            return util.UseError.FomatError(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIP))
        }
        return nil
    }

    var isRegionTrue bool
    regionList, isLocal, err := GetApiRegionList(command.service, command.operation, command.isMultiple)
    if err != nil {
        util.CliLogError(err)
        return err
    }

    isRegionTrue = util.IsElemInSlice(region, regionList.RegionList)

    if (isNormalGlobalService(command.service) || isSpecialGlobalService(command.service)) && region == meta.GlobalRegion {
        isRegionTrue = true
    }
    if isRegionTrue {
        return nil
    }
    if !isLocal {
        return getRegionErrorMessage(regionList.RegionList, region, regionIndex)
    }

    split := strings.Split(command.operation, util.RefSeparator)
    remoteRegionList, err := getApiRegionListFromRemote(command.service, config.RegionListUrl, split, command.isMultiple)
    if err != nil {
        util.CliLogError(err)
        return err
    }

    regionListPath := meta.GetServicePath(command.service) + meta.RegionListDir
    if err = util.MakeDirIfNotExist(regionListPath); err == nil {
        suffix := getTemplateNamePrefix(meta.RegionListFile, split)
        fileName := filepath.Join(meta.GetServicePath(command.service), meta.RegionListDir, suffix+meta.JsonSuffix)
        newCache := meta.NewFileCache(meta.RegionCacheType, fileName, remoteRegionList, true)
        newCache.Write()
    }
    isRegionTrue = util.IsElemInSlice(region, remoteRegionList.RegionList)
    if isRegionTrue {
        return nil
    }
    return getRegionErrorMessage(remoteRegionList.RegionList, region, regionIndex)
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
    if !strings.EqualFold(meta.EnvType, meta.BetaEnvironment) && (isNormalGlobalService(service) || isSpecialGlobalService(service)) {
        region = meta.GlobalRegion
    }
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

func setTableParams(cliContext *Context, apiDef *meta.ApiDefinition) {

    tableParam := getOutPutParamsFromSlice(cliContext.options)
    // tableParam:0.output-rows的值; 1.output-cols的值; 2.output-num的值;
    if len(tableParam[0]) == 0 && len(tableParam[1]) == 0 {
        return
    }
    columns := make([]util.Column, 1)
    numColum := util.Column{
        Name:    "NO.",
        ColPath: "@index",
        Align:   util.AlignCentre,
    }
    columns[0] = numColum
    var tablePath string
    var numFlag bool
    if len(tableParam[1]) > 0 {
        varStr := strings.Split(tableParam[1], util.Comma)
        for _, v := range varStr {
            v = strings.Trim(v, util.OneSpaceStr)
            if len(v) > 0 {
                column := util.Column{
                    Name:  v,
                    Align: util.AlignCentre,
                }
                columns = append(columns, column)
            }
        }
    }
    if len(tableParam[0]) > 0 {
        tablePath = strings.ReplaceAll(tableParam[0], util.OneSpaceStr, util.NullString)
    }
    if strings.EqualFold(tableParam[2], config.FalseStr) {
        numFlag = true
    }
    if numFlag {
        columns = columns[1:]
    }
    tablePrintInfo := util.TablePrintInfo{
        TablePath: tablePath,
        Columns:   columns,
    }
    apiDef.Output = &util.OutputDefinition{
        PrettyJson:  util.NullString,
        TableFormat: &tablePrintInfo,
    }
}

func isMetaCmdValid(metaCommand []string) bool {
    metaParam := metaCommand[2:]
    for _, param := range metaParam {
        if !strings.EqualFold(param, clear) {
            util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, param))
            return false
        }
    }

    return true
}

func operatorMeta(metaCommand []string, write io.Writer) {
    if len(metaCommand) == 2 || util.IsHelp(metaCommand) || !isMetaCmdValid(metaCommand) {
        MetaCmdHelp(write)
        return
    }

    meta.ClearMeta()
}

func parseInputParamToMap(commandStr []string, isSystemCommand bool) (paramMap map[string]string) {
    paramSlice := commandStr[:]
    if isSystemCommand {
        if len(commandStr) <= 3 {
            return nil
        }
        paramSlice = commandStr[3:]
    }

    paramMap = make(map[string]string)
    for index := 0; index < len(paramSlice); index++ {
        paramKey, paramValue := getParamDetail(paramSlice[index])
        if paramKey != util.NullString {
            paramMap[paramKey] = paramValue
        }
    }

    return paramMap
}

func getParamMapAndCheck(operation string, cmdStr []string) (map[string]string, error) {
    paramMap := parseInputParamToMap(cmdStr, true)
    return paramMap, config.CheckConfigureParam(paramMap, operation)
}

func checkMultiCmdInput(multiLevelCmd, checkParamSlice []string) bool {
    if len(multiLevelCmd) < 3 {
        util.UseError.Errorln(util.GetMessage(util.MSG_OPERATION_NO_ERROR))
        return false
    }
    operation := multiLevelCmd[2]
    if isHelpParam(operation) {
        return false
    }
    if !util.IsContainParam(operation, checkParamSlice) {
        util.UseError.Errorln(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_ERROR, operation))
        return false
    }

    return true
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
            return
        }
        config.ShowLogConfig(write)
        return
    }
    paramMap := parseInputParamToMap(multiLevelCmd, true)

    err := config.SetLogConfig(paramMap)
    if err != nil {
        util.Errorln(err)
    }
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
        config.ConfigureOperationHelp(operation, write)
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

func getRequiredParams(command *Command) []meta.InnerParam {
    var requiredParams []meta.InnerParam
    for index := 0; index < len(ParamsLib); index++ {
        innerParam := ParamsLib[index]
        if strings.EqualFold(innerParam.ParamName, userProjectId) {
            command.definition.HasProjectIdParam = true
        }
        if innerParam.Required && innerParam.SpecType != tagOneOf {
            requiredParams = append(requiredParams, innerParam)
        }
    }

    return requiredParams
}

// 判断当前参数是否是白名单参数
func isInParamWhitelist(param string) bool {
    whiteList := []string{userProjectId, config.XAuthToken, authorization, date, contentTypeKey}

    return util.IsContainParam(param, whiteList)
}

func isJsonInput(inputParams []string) bool {
    for jj := 0; jj < len(inputParams); jj++ {
        inputParam := inputParams[jj]
        paramKey, _ := getParamDetail(inputParam)
        if paramKey == config.JsonInput || paramKey == config.JsonInputWithCli {
            return true
        }
    }

    return false
}

func checkRequiredParam(command *Command, inputParams []string) error {
    requiredParams := getRequiredParams(command)

    if len(requiredParams) == 0 || isJsonInput(inputParams) {
        return nil
    }

    var isMissRequire bool
    for ii := 0; ii < len(requiredParams); ii++ {

        isMissRequire = true
        requireParam := requiredParams[ii]

        // project id in profile
        if isInParamWhitelist(requireParam.ParamName) {
            continue
        }

        for jj := 0; jj < len(inputParams); jj++ {
            inputParam := inputParams[jj]
            paramKey, _ := getParamDetail(inputParam)
            originParamKey := replaceDigits(paramKey)
            requireParam := requireParam.ParamName
            if paramMach, _ := checkIsParamObject(requireParam, originParamKey); paramMach {
                isMissRequire = false
                break
            }
        }

        if isMissRequire {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, requireParam.ParamName))
        }
    }

    return nil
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

// 将参数中数组的索引转为模板中的N
func replaceDigits(srcString string) (dstString string) {

    keys := strings.Split(srcString, util.Separator)
    for index := 0; index < len(keys); index++ {
        if util.IsDigits(keys[index]) {
            dstString += util.Separator + util.ParamArray
        } else {
            dstString += util.Separator + keys[index]
        }
    }

    return dstString[1:]
}

func checkNotBodyParam(paramValue string, innerParam meta.InnerParam) (err error) {
    // 非body体参数校验
    if ParamPosition(innerParam.Position) != body {
        if innerParam.ParamType == string(stringType) {
            err = IsStringValueValid(&innerParam, paramValue)
        } else if innerParam.ParamType == string(integerType) {
            _, err = IsIntegerValueValid(&innerParam, paramValue)
        } else if innerParam.ParamType == string(floatType) || innerParam.ParamType == string(numberType) {
            _, err = IsFloatValueValid(&innerParam, paramValue)
        } else if innerParam.ParamType == string(booleanType) {
            err = IsBoolValueValid(&innerParam, paramValue)
        }
    }
    return
}

// 还原参数中的数组索引
// srcString为带索引的参数
// templateString为待替换的模板参数
func resumeDigits(srcString string, templateString string) (dstString string) {

    srcKeys := strings.Split(srcString, util.Separator)
    templateKeys := strings.Split(templateString, util.Separator)

    // 没有数字，说明没有数组，不用处理
    if len(srcKeys) == 1 {
        dstString = srcString
        return
    }

    // 按顺序保存数组索引
    var digits []string
    for index := 0; index < len(srcKeys); index++ {
        if util.IsDigits(srcKeys[index]) {
            digits = append(digits, srcKeys[index])
        }
    }

    // 没有数组索引
    if len(digits) == 0 {
        dstString = templateString
        return
    }

    var counts = 0
    var digitsIdx = 0
    for index := 0; index < len(templateKeys); index++ {
        if templateKeys[index] == util.ParamArray {
            counts++
            if len(digits) < counts {
                util.Errorln(util.GetMessageWithTwoParam(util.MSG_PARAM_MISMATCH_ERROR, srcString, templateString))
                return util.NullString
            }
            dstString += util.Separator + digits[digitsIdx]
            digitsIdx++

        } else {
            dstString += util.Separator + templateKeys[index]
        }
    }

    return dstString[1:]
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

// 将cli输入参数转换为内部API可识别参数
// param为注入参数
// paramsLib 内存param集合
// optionLib 内部option集合
func (ctx *Context) transformParam(paramKey, paramValue string, isReservedParam, isInterfaceParam bool) error {
    var err error
    asOptionParam := false
    // 将参数中数组的索引转为模板中的[N]
    originParamKey := replaceDigits(paramKey)
    // 将参数放到ctx的对应位置
    for index := 0; index < len(ParamsLib); index++ {
        innerParam := ParamsLib[index]
        requireParam := innerParam.ParamName
        paramMach, containsParamObject := checkIsParamObject(requireParam, originParamKey)
        if !paramMach {
            continue
        }
        predictResult := isReservedParam && !isInterfaceParam
        // 当前参数与无cli前缀的CLI系统参数重名，且无法确定为接口参数时，需询问用户参数位置归属
        if checkNeedAskUser(requireParam, predictResult, containsParamObject) {
            var systemParam bool
            systemParam, _, asOptionParam, err = isInCustomizeBody(paramKey, paramValue, containsParamObject)
            if err != nil {
                return err
            }
            if systemParam {
                return ctx.putParamToCtxByPosition(asOptionParam, option, paramKey, util.ParamPrefix+paramKey+util.EqualSign+paramValue)
            }
        }
        if err = checkNotBodyParam(paramValue, innerParam); err != nil {
            return util.UseError.FomatError(err)
        }
        if !containsParamObject {
            tmpParamKey := resumeDigits(paramKey, innerParam.ParamName)
            tmpParamKey, err = transArrayQueryParam(tmpParamKey, paramValue, &innerParam)
            if err != nil {
                return util.UseError.FomatError(err)
            }
            return ctx.putParamToCtxByPosition(asOptionParam, ParamPosition(innerParam.Position), paramKey, util.ParamPrefix+tmpParamKey+util.EqualSign+paramValue)
        } else {
            return ctx.putParamToCtxByPosition(asOptionParam, ParamPosition(innerParam.Position), paramKey, util.ParamPrefix+paramKey+util.EqualSign+paramValue)
        }

    }
    if isInterfaceParam {
        // 接口参数中不存在当前系统参数的同名参数，且入参中有cli-xx和xx时，忽略当前参数
        return nil
    }
    if isReservedParam || paramKey == userProjectId {
        return ctx.putParamToCtxByPosition(asOptionParam, option, paramKey, util.ParamPrefix+paramKey+util.EqualSign+paramValue)
    }
    return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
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
            util.Warnln(util.GetMessage(util.MSG_JSONINPUT_INVOKE_TIP))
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

func (ctx *Context) getInputJsonFile() error {
    inputFilePath, inputFileKey := getReservedItemValueByName(ctx.options, config.JsonInput)
    if inputFilePath == util.NullString {
        return nil
    }
    // 校验文件类型
    if !strings.HasSuffix(inputFilePath, meta.JsonSuffix) {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_INCORRECT_FILE_TYPE_ERROR, inputFileKey, meta.JsonSuffix))
    }
    realPath, err := util.CheckUploadFileSize(inputFilePath, inputFileKey, util.MaxMetadataFileSize)
    if err != nil {
        return err
    }
    jsonBytes, err := ioutil.ReadFile(realPath)
    if err != nil {
        if os.IsPermission(err) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_PARAM_FILE_PERMISSION_ERROR, inputFileKey))
        }
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, inputFileKey, err.Error()))
    }

    err = json.Unmarshal(jsonBytes, &ctx.jsonInput)
    if err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_JSONINPUT_FILE_PARSE_ERROR, inputFileKey))
    }
    // 校验jsonInput文件的格式是否正确
    if ctx.jsonInput.Query == nil && ctx.jsonInput.Header == nil && ctx.jsonInput.Body == nil && ctx.jsonInput.FormData == nil && ctx.jsonInput.Path == nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_JSONINPUT_FORMAT_ERROR, inputFileKey))
    }
    return nil
}

func getCurrentProfile(options []string) (config.Profile, error) {
    profileName, paramKey := getReservedItemValueByName(options, config.ProfileField)
    if len(profileName) > 0 {
        profile, err := config.GetProfile(profileName, paramKey)
        if err != nil {
            return profile, err
        }

        config.SetCurrentProfile(profile)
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

func checkAndSetParamValue(upItem map[string]interface{}, index int, paramKey, paramValue string, innerParam meta.InnerParam) error {
    if paramFunc, ok := parseParamKeyAndValue[innerParam.ParamType]; ok {
        return paramFunc(upItem, index, paramKey, paramValue, innerParam)
    }
    if strings.EqualFold(innerParam.ParamType, string(objectType)) {
        setObjectParamValue(paramKey, paramValue, upItem)
        return nil
    }
    return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR, paramKey, innerParam.ParamType))

}

func getKeyFromKeys(keys []string) string {
    tempKey := keys[len(keys)-1]
    if util.IsDigits(tempKey) {
        tempKey = keys[len(keys)-2]
    }
    return tempKey
}

func getAndCheckArrayIdx(paraName, key string) (int, error) {
    arrayIdx, err := strconv.Atoi(key)
    if err != nil {
        return arrayIdx, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_INDEX_INVALID_ERROR, paraName))
    }

    if arrayIdx == 0 {
        return arrayIdx, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_INDEX_0_ERROR, paraName))
    }

    return arrayIdx, nil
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
            util.CLIDebug("set request body err: upItem is not map.")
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
        util.CLIDebug("bodyMap is nil.")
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
                return util.CliError.FomatError(util.GetMessageWithTwoParam(util.MSG_GETOBJ_BY_META_FAILED_ERROR, strings.TrimPrefix(paramKey, "body."), strings.TrimPrefix(strings.TrimSuffix(objName, util.Separator), "body.")))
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
    util.CLIDebug("target request body is not a map.")
    return nil, util.CliError.FomatError(util.GetMessage(util.MSG_META_BODY_STR_PARSE_FAILED_ERROR))
}

// cdn服务仅支持全局局点
func isNormalGlobalService(service string) bool {
    for index := 0; index < len(NormalGlobalService); index++ {
        if strings.EqualFold(service, NormalGlobalService[index]) {
            return true
        }
    }

    return false
}

// iam服务既支持全局局点又支持region局点
func isSpecialGlobalService(service string) bool {
    for index := 0; index < len(SpecialGlobalService); index++ {
        if strings.EqualFold(service, SpecialGlobalService[index]) {
            return true
        }
    }

    return false
}

func constructUrl(scheme, host, path, query string) string {
    return scheme + "://" + host + path + query
}

func getCredential(request *http.Request, authMode meta.AuthMode) (err error) {
    currentProfile := config.GetCurrentProfile()

    switch authMode {
    case meta.XAuthToken:
        token, err := currentProfile.GetEncryptToken()
        if err != nil {
            return util.CliError.FomatError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.XAuthToken, err.Error()))
        }
        if token == util.NullString {
            return util.UseError.FomatError(util.GetMessageWithTwoParam(util.MSG_CONFIG_PARAM_EMPTY_ERROR, string(meta.XAuthToken), config.XAuthToken))
        }
        request.Header.Add(config.XAuthToken, token)
    case meta.ObAkSk:
        accessKeyId, secretAccessKey, securityToken, obsAkSkErr := currentProfile.GetProfileEncryptAKSKSecToken()
        if obsAkSkErr != nil {
            return obsAkSkErr
        }
        err = util.GetCredentialOBSAKSK(request, accessKeyId, secretAccessKey, securityToken)
    case meta.AkSk:
        fallthrough
    default:
        accessKeyId, secretAccessKey, AkSkErr := currentProfile.GetProfileEncryptAKSK()
        if AkSkErr != nil {
            return AkSkErr
        }
        err = util.GetCredentialAKSK(request, accessKeyId, secretAccessKey)
    }

    return err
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

func sendRequest(request *http.Request, isTargetApi bool) (*http.Response, error) {
    client := buildHttpClient(TimeoutMap[config.ReadTimeout], TimeoutMap[config.ConnectTimeout])
    request.Header.Add(userAgentKey, fmt.Sprintf(userAgentValue, config.GetVersion(), runtime.GOOS, runtime.GOARCH))

    currentProfile := config.GetCurrentProfile()
    var retryCountTemp int
    if isTargetApi {
        retryCountTemp = currentProfile.RetryCount
    }
    for i := 0; i < retryCountTemp+1; i++ {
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
            if i < retryCountTemp {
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
            strconv.Itoa(currentProfile.RetryCount+1), strconv.Itoa(currentProfile.RetryCount)))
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

func getContentTypeParam(headers []string) bool {
    headerLen := len(headers)
    for index := 0; index < headerLen; index++ {
        itemKey, _ := getParamDetail(headers[index])
        if strings.EqualFold(contentTypeKey, itemKey) {
            return true
        }
    }

    return false
}

func restInvoke(preRequest *meta.CLIRequest, write io.Writer) (*http.Response, error) {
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
        err = getCredential(request, preRequest.AuthMode)
        if err != nil {
            return nil, err
        }
    }
    if util.IsDryRun() {
        buildRequestWhenDryRun(request, preRequest, url, write)
        return nil, nil
    }
    util.CliLogInfoAndDebug("url: " + url)
    response, err := sendRequest(request, true)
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
    util.CLIDebug(fmt.Sprintf("Api response status code:%v", response.StatusCode))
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

func hasDuplicateParam(inputParams []string) error {
    sort.Strings(inputParams)
    for index := 0; index < len(inputParams)-1; index++ {
        if strings.EqualFold(inputParams[index], inputParams[index+1]) && isNoValueParam(inputParams[index]) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, inputParams[index]))
        }
        paramKeyCur, _ := getParamDetail(inputParams[index])
        paramKeyPost, _ := getParamDetail(inputParams[index+1])
        if paramKeyCur == paramKeyPost {
            cliReservedParam, nonCliReservedParam := checkIsReservedParam(paramKeyCur)
            if cliReservedParam {
                return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_RESERVED_PARAM_WITH_CLI_DUPLICATE_ERROR, paramKeyCur))
            }
            if nonCliReservedParam {
                return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_RESERVED_PARAM_DUPLICATE_ERROR, paramKeyCur, paramKeyCur, paramKeyCur))
            }
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_DUPLICATE_ERROR, paramKeyCur))
        }
    }

    return nil
}

// 当传入AKSK进行授权时，构建mode为AKSK的profile
func createAndSetAnonymousProfile(cliContext *Context) error {
    inputProfile, profileKey := getReservedItemValueByName(cliContext.options, config.ProfileField)
    if len(inputProfile) > 0 {
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_PROFILE_FORBID_ERROR, profileKey))
    }

    anonymousProfile := config.Profile{
        AuthMode: meta.AkSk,
    }
    key, err := util.GenerateRandomData(util.WorkCrypterLen)
    if err != nil {
        util.CLIDebug("Failed to generate key.")
        return util.CliError.FomatError(util.GetMessage(util.MSG_AUTH_FAILED_PARAM_SET_ERROR))
    }
    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
    if err != nil {
        util.CLIDebug("Failed to generate nonce.")
        return util.CliError.FomatError(util.GetMessage(util.MSG_AUTH_FAILED_ERROR))
    }
    anonymousProfile.SetConfiguration(&config.Configuration{Crypter: key, Nonce: nonceStr})
    ak, sk, domainId := cliContext.getAnonymousAKSK()
    if ak == util.NullString {
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_AKSK_REQUIRED_MISSING_ERROR, config.AccessKey))
    }
    if sk == util.NullString {
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_AKSK_REQUIRED_MISSING_ERROR, config.SecretKey))
    }
    if config.IsGlobalService && len(domainId) == 0 {
        return util.UseError.FomatError(util.GetMessage(util.MSG_DOMAINId_REQUIRED_MISSING_ERROR))
    }
    if err := anonymousProfile.SetEncryptAkAndSk(ak, sk); err != nil {
        return util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    if err := anonymousProfile.SetDomainId(domainId); err != nil {
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    cliContext.profile = &anonymousProfile
    config.SetCurrentProfile(anonymousProfile)

    return nil
}

// 当传入username,password,domain进行授权时，构建mode为token的profile
func createAndSetUserProfile(cliContext *Context) error {
    paramCheck := cliContext.useAnonymousParamCheck()
    if len(paramCheck) != 0 {
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_USERNAME_REQUIRED_MISSING_ERROR, strings.Join(paramCheck, util.Comma)))
    }

    inputProfile, profileKey := getReservedItemValueByName(cliContext.options, config.ProfileField)
    if len(inputProfile) > 0 {
        return util.UseError.FomatError(util.GetMessageWithOneParam(util.MSG_PROFILE_FORBID_WHEN_USERNAME_ERROR, profileKey))
    }

    anonymousProfile := config.Profile{
        AuthMode: meta.XAuthToken,
    }
    key, err := util.GenerateRandomData(util.WorkCrypterLen)
    if err != nil {
        util.CLIDebug("Failed to generate key.")
        return util.CliError.FomatError(util.GetMessage(util.MSG_AUTH_FAILED_PARAM_SET_ERROR))
    }
    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
    if err != nil {
        util.CLIDebug("Failed to generate nonce.")
        return util.CliError.FomatError(util.GetMessage(util.MSG_AUTH_FAILED_PARAM_SET_ERROR))
    }
    anonymousProfile.SetConfiguration(&config.Configuration{Crypter: key, Nonce: nonceStr})

    // ParamsLib为全局变量，在getIamToken时会被修改。然后执行getLamToken操作后，需要恢复ParamsLib。
    // 所以在做getIamToken之前，使用临时变量apiParamsLib保存paramsLib的值
    apiParamsLib := ParamsLib
    token, err := getIamToken(cliContext.authParams, cliContext.region)
    if err != nil {
        return err
    }

    ParamsLib = apiParamsLib
    if err := anonymousProfile.SetEncryptToken(token); err != nil {
        return util.CliError.FomatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, err.Error()))
    }
    cliContext.profile = &anonymousProfile
    config.SetCurrentProfile(anonymousProfile)
    return nil
}

func setProfileFromConfig(cliContext *Context) error {
    // 根据命令行输入的--profile字段的值加载profile信息
    profile, err := getCurrentProfile(cliContext.options)
    if err != nil {
        return err
    }
    profile, err = exchangeCurrentToken(profile, cliContext)
    if err != nil {
        util.CliLogWarning(fmt.Sprintf("cli.Exchange Current Token failed:%v", err))
        util.CLIDebug(fmt.Sprintf("cli.Exchange Current Token failed:%v", err))
    }

    err = profile.IsValid()
    if err != nil {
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

    flag, isMultiple := checkServiceAndOperation(serviceCmd, write)
    if !flag {
        return
    }

    command, regionValue, regionIndex, err := constructCommand(serviceCmd, isMultiple)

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
    inputParams := getCommandParams(serviceCmd)

    // 校验必填参数
    if err := checkRequiredParam(&command, inputParams); err != nil {
        util.UseError.Errorln(err)
        util.Warnln(fmt.Sprintf("\n%s", util.GetMessageWithTwoParam(util.MSG_API_HELP_TIP, command.service, command.operation)))
        return
    }

    cliContext, err := NewCLIContext(&command, inputParams, regionValue)
    if err != nil {
        util.Errorln(err)
        return
    }
    cliContext.Write = write
    setTableParams(cliContext, command.definition)
    // 构建上报用户信息
    wg.Add(1)
    go SendCmdReportInfo(command.operation, regionValue, serviceCmd)
    command.execute(cliContext)
}

func preProcessCommand(commandStr []string) []string {
    // 把非参数字段移动到参数前
    optionIdx := 0
    for index := 0; index < len(commandStr); index++ {
        if !isParam(commandStr[index]) {
            continue
        }
        optionIdx = index
        for ii := optionIdx + 1; ii < len(commandStr); ii++ {
            if !isParam(commandStr[ii]) {
                commandStr[ii], commandStr[optionIdx] = commandStr[optionIdx], commandStr[ii]
                break
            }
        }

    }
    return commandStr
}

func ProcessCommand(inputCmd []string) {
    command := preProcessCommand(inputCmd)
    // 校验参数是否合法
    inputParams := getCommandParams(command)
    if err := checkParamsFormat(inputParams); err != nil {
        util.UseError.Errorln(err)
        return
    }

    // 校验参数是否重复
    err := hasDuplicateParam(inputParams)
    if err != nil {
        util.UseError.Errorln(err)
        return
    }

    // 移除某些参数(--debug -y)
    command = removeSystemParam(command, util.ParamDebug, yes)
    write := io.Writer(os.Stdout)
    // 处理 hcloud 与 hcloud --help
    if !PreCheckInput(command) {
        // 上报用户信息
        wg.Add(1)
        go SendHelpReportInfo(util.NullString, command)
        if len(command) < 2 {
            SystemHelp(false, write)
        } else {
            SystemHelp(true, write)
        }
        wg.Wait()
        return
    }

    product := strings.ToLower(command[1])

    if operationFunc, ok := CmdOperations[product]; ok {
        operationFunc(command, write)
        return
    }
    processServiceCommand(command, write)
    wg.Wait()
}

func removeSystemParam(inputParams []string, targetParams ...string) []string {
    // 移除--debug, -y, --dryrun 选项
    for i := len(inputParams) - 1; i >= 0; i-- {
        for _, v := range targetParams {
            if strings.EqualFold(inputParams[i], v) {
                inputParams = append(inputParams[:i], inputParams[i+1:]...)
                break
            }
        }
    }
    return inputParams
}

// 判断是否为交互模式（默认为非交互模式）
func SetCliIsMutual(commandStr []string) {
    for i := 0; i < len(commandStr); i++ {
        if strings.EqualFold(commandStr[i], yes) {
            config.IsMutual = true
            break
        }
    }
}

// 判断是否为交互模式（默认为非交互模式）
func SetCliLogger() {
    logConfig, err := config.GetLogConfig()
    if err != nil {
        logConfig = util.NewDefaultLogger(meta.GetLogPath())
    } else {
        logConfig.Path = meta.GetLogPath()
    }

    util.NewCliLogger(logConfig)
}

// 预处理readTimeout和connectTimeout的值:默认cli-xxx优先处理
func checkTimeoutParams(commandStr []string) error {
    var paramsMap = make(map[string]string)
    for _, v := range commandStr {
        paramKey, paramValue := getParamDetail(v)
        if util.IsElemInSlice(paramKey, timeoutParamList) {
            paramsMap[paramKey] = paramValue
        }
    }

    // 设置readTimeout的值
    isReadTimeoutFromCommand, err := setTimeoutByCondition(paramsMap, config.ReadTimeout, config.ReadTimeoutWithCli, config.MaxReadTimeout)
    if err != nil {
        return err
    }
    // 设置connectTimeout的值
    isConnectTimeoutFromCommand, err := setTimeoutByCondition(paramsMap, config.ConnectTimeout, config.ConnectTimeoutWithCli, config.MaxConnectTimeout)
    if err != nil {
        return err
    }

    if isReadTimeoutFromCommand && isConnectTimeoutFromCommand {
        util.CLIDebug(fmt.Sprintf("ReadTimeout: %gs , ConnectTimeout: %gs", TimeoutMap[config.ReadTimeout].Seconds(), TimeoutMap[config.ConnectTimeout].Seconds()))
        return nil
    }

    var profileName string
    var paramKey = config.ProfileField
    if val, ok := paramsMap[config.ProfileFieldWithCli]; ok {
        profileName = val
        paramKey = config.ProfileFieldWithCli
    } else if val, ok := paramsMap[config.ProfileField]; ok {
        profileName = val
    }

    // 从配置文件中取值
    currentProfile, err := config.GetProfile(profileName, paramKey)
    if err == nil {
        if !isConnectTimeoutFromCommand && currentProfile.ConnectTimeout > 0 {
            TimeoutMap[config.ConnectTimeout] = time.Duration(currentProfile.ConnectTimeout) * time.Second
        }
        if !isReadTimeoutFromCommand && currentProfile.ReadTimeout > 0 {
            TimeoutMap[config.ReadTimeout] = time.Duration(currentProfile.ReadTimeout) * time.Second
        }
    }
    util.CLIDebug(fmt.Sprintf("ReadTimeout: %gs , ConnectTimeout: %gs", TimeoutMap[config.ReadTimeout].Seconds(), TimeoutMap[config.ConnectTimeout].Seconds()))
    return nil
}

// true代表timeout的值是从命令行输入的参数中获取
func setTimeoutByCondition(timeoutMap map[string]string, timeout, timeoutWithCli string, maxTimeout int) (bool, error) {
    if timeoutWithCliStr, ok := timeoutMap[timeoutWithCli]; ok {
        return true, setTimeout(timeoutWithCli, timeoutWithCliStr, maxTimeout)
    } else if timeoutStr, ok := timeoutMap[timeout]; ok {
        return true, setTimeout(timeout, timeoutStr, maxTimeout)
    }
    return false, nil
}

func setTimeout(key, value string, maxTimeout int) error {
    timeout, err := strconv.Atoi(value)
    if err != nil || timeout <= 0 || timeout > maxTimeout {
        return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, key, config.MinTimeout, strconv.Itoa(maxTimeout)))
    }
    key = strings.TrimPrefix(key, config.CLIParamSuffix)
    TimeoutMap[key] = time.Duration(timeout) * time.Second
    return nil
}
