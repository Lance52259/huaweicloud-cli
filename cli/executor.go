package cli

import (
    "bytes"
    "crypto/tls"
    "encoding/json"
    "fmt"
    "gopkg.in/yaml.v2"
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

func getTemplateSuffix(region string) (suffix string) {

    if len(config.APIVersion) != 0 {
        suffix += "_" + config.APIVersion
    }
    if region != config.NullString {
        suffix += "_" + region
    }
    suffix += "_" + config.Language
    return
}

func getProductTemplate(service string, operation string, region string) (*meta.ApiDefinition, error) {
    split := strings.Split(operation, REF_SEPARATOR)
    if len(split) == 2 {
        // 入参版本中可能存在“：”, 不能把“：”作为文件名的一部分，所以将版本信息的“：”全部替换为“@”
        // 将版本信息赋值给版本的全局变量
        config.APIVersion = strings.ReplaceAll(split[1], COLON, AITE)
    }
    suffix := getTemplateSuffix(region)
    fileName := meta.GetFullFileName(service, split[0]+suffix+".yaml")
    fileCache, err := meta.GetTemplateCache(fileName, meta.FC_API)
    if err == nil && !fileCache.IsExpired() {
        return fileCache.Data.(*meta.ApiDefinition), nil
    }

    remoteApiDef, err := getApiDetailFromRemote(service, split, region)
    if err == nil {
        servicePath := meta.GetServicePath(service)
        util.MakeDirIfNotExist(servicePath)

        newCache := meta.NewFileCache(meta.FC_API, fileName)
        newCache.SetCacheData(remoteApiDef)
        _ = newCache.UpdateTime()

        return remoteApiDef, nil
    }

    if fileCache != nil && fileCache.IsExpired() {
        _ = fileCache.UpdateTime()
        return fileCache.Data.(*meta.ApiDefinition), nil
    }

    return nil, err
}

func getProductCustom(fileName string) (*meta.ApiDefinition, error) {
    var apiDef meta.ApiDefinition

    serverData, err := ioutil.ReadFile(meta.GetCustomMetaPath() + fileName)
    if err != nil {
        return nil, err
    }

    if err := yaml.Unmarshal(serverData, &apiDef); err != nil {
        panic("Bad yaml: " + err.Error())
    }

    return &apiDef, nil
}

func getDefFileName(product, operation string) (fileName string) {

    fileName = product + string(os.PathSeparator) + operation + ".yaml"
    return fileName
}

func checkParamFormat(param string) bool {

    if isNoValueParam(param) {
        return true
    }

    if isParam(param) {
        idx := strings.Index(param, "=")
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

    for index := 0; index < len(params); index++ {
        if !checkParamFormat(params[index]) {
            return fmt.Errorf(util.GetMessage1(util.MSG_PARAM_FORMAT_ERROR, config.Language, params[index]))
        }
    }

    return nil
}

// 参数格式 --param
func isParam(input string) bool {
    return strings.HasPrefix(input, config.ParamPrefix)
}

func isHelpParam(input string) bool {
    return strings.EqualFold("--help", input)
}

func isNoValueParam(input string) bool {
    return isHelpParam(input) || strings.EqualFold("--debug", input) || strings.HasPrefix(strings.ToLower(input), "--output-num=")
}

func isAuthParam(input string) bool {
    authParam := []string{"access-key", "secret-key", "domain-id"}
    authParam = append(authParam, UserAuthentication...)
    return util.IsContainParam(input, authParam)
}

func getCommandParams(input []string) []string {

    product := input[1]
    if IsSingleSystemCommand(product) && (len(input) > 2) {
        return input[2:]
    }

    if len(input) > 3 {
        return input[3:]
    }

    return nil
}

func getParamDetail(param string) (paramKey, paramValue string) {

    if isParam(param) {

        if isNoValueParam(param) {
            return param[2:], ""
        }

        idx := strings.Index(param, "=")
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
        if inputKey == target {
            return inputValue
        }
    }

    return ""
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
func apiContainParamIgnoreCase(key string, operations map[string][]string) (contain bool, value string) {
    split := strings.Split(key, "/")
    if len(split) > 2 {
        return false, key
    }
    // 输入服务名 + 版本号 ：服务名 & 版本号匹配
    if len(split) == 2 {
        for apiName, apiVersions := range operations {
            lowerOperation := strings.ToLower(apiName)
            if strings.EqualFold(lowerOperation, split[0]) {
                for _, version := range apiVersions {
                    if strings.EqualFold(version, split[1]) {
                        return true, apiName + "/" + version
                    }
                }
                return false, key
            }

        }
    } else {
        // 输入服务名 ：服务名 & first版本号匹配↓ ? or 提示输入版本 ?
        for apiName, apiVersions := range operations {
            if strings.EqualFold(apiName, split[0]) {
                if len(apiVersions) == 0 {
                    return true, apiName
                }
                return true, apiName + "/" + apiVersions[0]
            }
        }
    }
    return false, key
}

func isServiceValid(service string) (valid bool, standardService string) {
    services, globalService, isLocalCache, err := getAllService()
    if err != nil {
        return false, service
    }
    valid, standardService = isContainParamIgnoreCase(service, services)
    if valid {
        config.IsGlobalService = util.IsContainParam(service, globalService)
        return true, standardService
    }

    if !isLocalCache {
        return false, service
    }

    remoteServices, globalRegion, err := getServicesFromRemote()
    if err != nil {
        return false, service
    }
    fileName := meta.GetMetadataPath() + meta.ServiceListFile
    writeLocalCache(fileName, meta.FC_HELP, remoteServices, globalRegion)
    config.IsGlobalService = util.IsContainParam(service, globalRegion)
    return isContainParamIgnoreCase(service, remoteServices)
}

func isOperationValid(service string, operation string) (valid bool, standardOperation string) {
    operations, isLocalCache, err := getServiceOperations(service)
    if err != nil {
        return false, operation
    }
    contain, standardOperation := apiContainParamIgnoreCase(operation, operations)
    if contain {
        return true, standardOperation
    }

    if !isLocalCache {
        return false, operation
    }

    remoteOperations, err := getOperationsFromRemote(service)
    if err != nil {
        return false, operation
    }
    fileName := meta.GetFullFileName(service, meta.ApiListFile)
    servicePath := meta.GetServicePath(service)
    util.MakeDirIfNotExist(servicePath)
    writeLocalCache(fileName, meta.FC_HELP, remoteOperations, nil)

    return apiContainParamIgnoreCase(operation, remoteOperations)
}

func checkServiceAndOperation(commandStr []string) error {

    service := commandStr[1]
    if isParam(service) {
        return fmt.Errorf(util.GetMessage(util.MSG_SERVICE_NO_ERROR, config.Language))
    }
    valid, standardService := isServiceValid(service)
    if !valid {
        return fmt.Errorf(util.GetMessage1(util.MSG_SERVICE_INVALID_ERROR, config.Language, service))
    }
    commandStr[1] = standardService
    // hcloud service
    if len(commandStr) == 2 {

        helpCmd := &Command{
            service: standardService,
        }

        helpCmd.help()
        return fmt.Errorf("")
    }

    operation := commandStr[2]
    if isParam(operation) && !isHelpParam(operation) {
        return fmt.Errorf(util.GetMessage(util.MSG_OPERATION_NO_ERROR, config.Language))
    }

    if isHelpParam(operation) {
        return nil
    }
    operationValid, standardOperation := isOperationValid(standardService, operation)
    if !operationValid {
        AssociationService(standardService, operation)
        return fmt.Errorf("")
    }
    commandStr[2] = standardOperation
    return nil
}

func GetFileDirAndName(paramValue string) (string, string, error) {
    paramValue = filepath.FromSlash(paramValue)
    dir := filepath.Dir(paramValue)
    fileName := filepath.Base(paramValue)

    if dir == "." {
        filePathTemp, err := os.Getwd()
        if err != nil {
            fmt.Println(util.GetMessage(util.MSG_GET_CURRENT_FILE_PATH_ERROR, config.Language))
            return dir, fileName, err
        }
        return filePathTemp, fileName, nil
    }
    return dir, fileName, nil
}

func obsReadFile(cliContext *Context, cliRequest *meta.CLIRequest) error {
    _, paramValue := getParamDetail(cliContext.pathParams[0])
    dir, filename, err := GetFileDirAndName(paramValue)
    if err != nil {
        return err
    }

    suffix := filename[strings.LastIndex(filename, ".")+1:]
    cliRequest.ContentType = config.ContentType[strings.ToLower(suffix)]
    jsonBytes, err := ioutil.ReadFile(dir + string(os.PathSeparator) + filename)
    if err != nil {
        fmt.Println(util.GetMessage(util.MSG_READ_OBJECT_FILE_ERROR, config.Language))
        return err
    }
    cliRequest.Body = jsonBytes
    return nil
}

func obsSaveFile(response *http.Response, cliContext *Context) error {
    bodyByte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        fmt.Println(util.GetMessage(util.MSG_READ_RESPONSE_FAILED, config.Language))
        return err
    }

    _, paramValue := getParamDetail(cliContext.pathParams[0])
    dir, objectName, err := GetFileDirAndName(paramValue)
    if err != nil {
        return err
    }

    if config.IsPathExist(dir + string(os.PathSeparator) + objectName) {
        var inputStr string
        fmt.Println(util.GetMessage(util.MSG_DOWNLOAD_FILE_STATEMENT, config.Language))
        _, err = fmt.Scanln(&inputStr)
        if err != nil {
            return err
        }

        if strings.EqualFold(inputStr, "Y") {
            err = ioutil.WriteFile(dir+string(os.PathSeparator)+objectName, bodyByte, 0600)
            if err != nil {
                fmt.Println(util.GetMessage(util.MSG_SAVE_FILE_FAILED, config.Language))
                return err
            }
        }
    } else {
        err = ioutil.WriteFile(dir+string(os.PathSeparator)+objectName, bodyByte, 0600)
        if err != nil {
            fmt.Println(util.GetMessage(util.MSG_SAVE_FILE_FAILED, config.Language))
            return err
        }
    }

    return nil
}

func initIamOperation(command *Command) {
    operations := []string{"KeystoneCreateUserTokenByPassword", "KeystoneCreateAgencyToken", "KeystoneCreateUserTokenByPasswordAndMFA"}
    if util.IsContainParam(command.operation, operations) {
        command.HandleAfterRequest = iamPrintToken
    }
}

func initObsOperation(command *Command) {
    splits := strings.Split(command.operation, REF_SEPARATOR)
    if strings.EqualFold(splits[0], "GetObject") {
        command.HandleAfterRequest = obsSaveFile
    } else if strings.EqualFold(splits[0], "PutObject") {
        command.HandleBeforeRequest = obsReadFile
    }
}

func constructCommand(commandStr []string) (command Command, err error) {

    command.service = commandStr[1]

    if IsHelp(commandStr) {
        command.isHelp = true
    }

    if isHelpParam(commandStr[2]) {
        // product help
        return
    }

    command.operation = commandStr[2]

    if IsSystemCommand(command.service) {
        command.commandType = SYSTEM
    } else {
        command.commandType = SERVICE
    }

    region := getRegionForYaml(commandStr, command.service)

    err = checkRegion(command, region)
    if err != nil {
        return
    }

    if command.commandType == SERVICE {
        command.defFile = getDefFileName(command.service, command.operation)
        if command.definition, err = getProductTemplate(command.service, command.operation, region); nil != err {

            if config.Language == config.LANG_CN {
                return
            }

            // operation does`nt support en, try get cn again
            config.Language = config.LANG_CN
            if command.definition, err = getProductTemplate(command.service, command.operation, region); nil != err {
                return
            }
        }
    }

    command.setServiceCustomOperation()
    ParamsLib = getParamsLib(command.definition)
    err = command.processCustomInfo()
    if err != nil {
        return
    }

    return
}

func checkRegion(command Command, region string) error {
    if !command.isHelp {
        if region == config.NullString {
            return fmt.Errorf(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIP, config.Language))
        }

        var isRegionTrue bool
        serviceEndpoint, err := getEndpointList(command)
        if err == nil && len(serviceEndpoint.GroupInfo) > 0 {
            for _, endpoints := range serviceEndpoint.GroupInfo {
                if region == endpoints.Region {
                    isRegionTrue = true
                    break
                }
            }
        } else {
            return fmt.Errorf(util.GetMessage(util.MSG_ENDPOINT_FAILED_ERROR, config.Language))
        }
        if (isNormalGlobalService(command.service) || isSpecialGlobalService(command.service)) && region == meta.GlobalRegion {
            isRegionTrue = true
        }

        if !isRegionTrue {
            return fmt.Errorf(util.GetMessage1(util.MSG_INPUT_VALID_REGION_FAILED, config.Language, region))
        }
    }
    return nil
}

// 获取endpoint信息
func getEndpointList(command Command) (serviceEndpoint *meta.ServiceEndpointInfo, err error) {
    serviceEndpointFile, err := meta.GetEndpointCache(command.service)
    if err == nil && !serviceEndpointFile.IsExpired() {
        if serviceEndpointInfo, ok := serviceEndpointFile.Data.(*meta.ServiceEndpointInfo); ok {
            serviceEndpoint = serviceEndpointInfo
        } else {
            serviceEndpoint, err = GetServiceEndpoint(command.service)
        }
    } else {
        serviceEndpoint, err = GetServiceEndpoint(command.service)
    }
    return
}

func getRegionForYaml(commandStr []string, service string) string {
    var region string
    var profileName string
    if !strings.EqualFold(meta.EnvType, "beta") && (isNormalGlobalService(service) || isSpecialGlobalService(service)) {
        region = meta.GlobalRegion
    }
    for _, v := range commandStr {
        strArr := strings.Split(v, "=")
        if len(strArr) > 1 {
            if strings.EqualFold(paramRegion, strArr[0]) {
                region = strArr[1]
            } else if strings.EqualFold(paramProfile, strArr[0]) {
                profileName = strArr[1]
            }
        }
    }

    if region == config.NullString {
        c, err := config.GetConfiguration()
        if err != nil {
            util.CLIDebug(fmt.Sprintf("cli.getRegionForYaml getConfiguration failed:%v", err))
            return region
        }
        if profileName == config.NullString {
            profileName = c.CurrentProfile
        }
        for _, profile := range c.Profiles {
            if profile.ProfileName == profileName {
                region = profile.Region
                break
            }
        }
    }
    return region
}

func setApiDefinitionOutputWhenTable(cliContext *Context, apiDef *meta.ApiDefinition) {
    flag := true
    for _, v := range cliContext.inputParams {
        if strings.HasPrefix(strings.ToLower(v), "--output-cols=") || strings.HasPrefix(strings.ToLower(v), "--output-rows=") || strings.EqualFold(v, "--output=table") {
            flag = false
            break
        }
    }
    if flag && !strings.EqualFold(cliContext.profile.OutputFormat, "table") {
        return
    }
    columns := make([]util.Column, 1)
    numColum := util.Column{
        Name:    "NO.",
        ColPath: "@index",
        Align:   util.ALIGN_CENTRE,
    }
    columns[0] = numColum
    var tablePath string
    var numFlag bool
    for _, val := range cliContext.inputParams {
        if strings.HasPrefix(strings.ToLower(val), "--output-cols=") {
            str := val[strings.Index(val, "=")+1:]
            varStr := strings.Split(str, ",")
            for _, v := range varStr {
                v = strings.Trim(v, " ")
                if len(v) > 0 {
                    column := util.Column{
                        Name:  v,
                        Align: util.ALIGN_CENTRE,
                    }
                    columns = append(columns, column)
                }
            }
        }
        if strings.HasPrefix(strings.ToLower(val), "--output-rows=") {
            tablePath = val[strings.Index(val, "=")+1:]
            tablePath = strings.ReplaceAll(tablePath, " ", "")
        }
        if strings.EqualFold(val, "--output-num=false") {
            numFlag = true
        }
    }
    if numFlag {
        columns = columns[1:]
    }
    tablePrintInfo := util.TablePrintInfo{
        TablePath: tablePath,
        Columns:   columns,
    }
    apiDef.Output = &util.OutputDefinition{
        PrettyJson:  "",
        TableFormat: &tablePrintInfo,
    }
}

func isMetaCmdValid(metaCommand []string) bool {

    if meta.MetaCommandArgc != len(metaCommand) {
        return false
    }

    option := metaCommand[2]
    for index := 0; index < len(meta.MetaOption); index++ {
        if meta.MetaOption[index] == option {
            return true
        }
    }

    return false
}

func operatorMeta(metaCommand []string) {

    if !isMetaCmdValid(metaCommand) || util.IsHelp(metaCommand) {
        MetaCmdHelp()
        return
    }

    if metaCommand[2] == "--clear" {
        meta.ClearMeta()
        _ = util.RecordCommand(metaCommand, "")
    }
}

func processSingleSystemCommand(singleCmd []string) {
    var command = singleCmd[1]

    for cmd, cmdFunc := range CommandMap {
        if strings.EqualFold(command, cmd) {
            cmdFunc(singleCmd)
            return
        }
    }
    SystemHelp(true)
}

func parseCliInputParam(commandStr []string) (paramMap map[string]string, err error) {
    var paramSlice []string

    if len(commandStr) <= 3 {
        return nil, nil
    }

    paramSlice = commandStr[3:]
    err = checkParamsFormat(paramSlice)
    if err != nil {
        return
    }

    paramMap = make(map[string]string)
    for index := 0; index < len(paramSlice); index++ {
        paramKey, paramValue := getParamDetail(paramSlice[index])
        paramMap[paramKey] = paramValue
    }

    return paramMap, nil
}

func getParamMapAndCheck(operation string, cmdStr []string) (map[string]string, error) {
    paramMap, err := parseCliInputParam(cmdStr)
    if err != nil {
        return nil, err
    }

    return paramMap, config.CheckConfigureParam(paramMap, operation)
}

func checkConfigureInput(multiLevelCmd []string) bool {
    if len(multiLevelCmd) < 3 { // hcloud configure
        fmt.Println(util.GetMessage(util.MSG_OPERATION_NO_ERROR, config.Language))
        return false
    }

    operation := multiLevelCmd[2]
    if isHelpParam(operation) {
        return false
    }

    if !util.IsContainParam(operation, config.ConfigureCmd) && !util.IsContainParam(operation, config.CompleteCmd) {
        fmt.Println(util.GetMessage1(util.MSG_OPERATION_INVALID_ERROR, config.Language, operation))
        return false
    }

    return true
}

func doConfigureCmd(multiLevelCmd []string) {

    if !checkConfigureInput(multiLevelCmd) {
        config.ConfigureHelp("configure")
        return
    }

    operation := multiLevelCmd[2]
    if IsHelp(multiLevelCmd) {
        config.OperationHelp(operation)
        return
    }

    paramMap, err := getParamMapAndCheck(operation, multiLevelCmd)
    if err != nil {
        fmt.Println(err)
        config.OperationHelp(operation)
        return
    }
    for cmd, operationFunc := range config.ConfigureOperations {
        if strings.EqualFold(operation, cmd) {
            operationFunc(paramMap)
            return
        }
    }
    fmt.Println(util.GetMessage1(util.MSG_OPERATION_INVALID_ERROR, config.Language, operation))
    config.ConfigureHelp("configure")
}

func processMultiLevelSystemCommand(multiLevelCmd []string) {
    command := multiLevelCmd[1]
    if strings.EqualFold(command, "configure") {
        doConfigureCmd(multiLevelCmd)
    } else if strings.EqualFold(command, "auto-complete") {
        doAutoCompleteCmd(multiLevelCmd)
    } else {
        fmt.Println(util.GetMessage1(util.MSG_UNKNOW_COMMAND_ERROR, config.Language, command))
        SystemHelp(true)
    }
}

func doAutoCompleteCmd(multiLevelCmd []string) {
    if !checkConfigureInput(multiLevelCmd) {
        config.ConfigureHelp("auto-complete")
        return
    }
    operation := strings.ToLower(multiLevelCmd[2])
    if IsHelp(multiLevelCmd) {
        config.OperationHelp(operation)
        return
    }
    switch operation {
    case config.ON:
        openAutoComplete(multiLevelCmd)
    case config.OFF:
        closeAutoComplete(multiLevelCmd)
    default:
        fmt.Println(util.GetMessage1(util.MSG_OPERATION_INVALID_ERROR, config.Language, operation))
        config.ConfigureHelp("configure")
    }
}

// 获取API所有命令参数集合，部分API可能没有参数
func getParamsLib(serverDefinition *meta.ApiDefinition) []meta.InnerParam {

    return serverDefinition.Params
}

func getRequiredParams() ([]meta.InnerParam, error) {
    var requiredParams []meta.InnerParam
    for index := 0; index < len(ParamsLib); index++ {
        innerParam := ParamsLib[index]
        if innerParam.Required {
            requiredParams = append(requiredParams, innerParam)
        }
    }

    return requiredParams, nil
}

// params in white list do not have to check
func isInParamWhitelist(param string) bool {
    whiteList := []string{PROJECT_ID, X_AUTH_TOKEN, AUTHORIZATION, DATE, CONTENT_TYPE}

    return util.IsContainParam(param, whiteList)
}

func isJsonInput(inputParams []string) bool {

    for jj := 0; jj < len(inputParams); jj++ {
        inputParam := inputParams[jj]
        paramKey, _ := getParamDetail(inputParam)
        if paramKey == "jsonInput" {
            return true
        }
    }

    return false
}

func checkRequiredParam(inputParams []string) error {

    requiredParams, err := getRequiredParams()
    if err != nil {
        return err
    }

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
            aliasParamKey := replaceDigits(paramKey)
            requireAlias := requireParam.Alias
            if (strings.Contains(requireAlias, config.ParamObject)) {
                if (util.IsParameterMatchAlias(aliasParamKey, requireAlias)) {
                    isMissRequire = false
                    break
                }
            } else {
                if aliasParamKey == requireAlias {
                    isMissRequire = false
                    break
                }
            }
        }

        if isMissRequire {
            return fmt.Errorf(util.GetMessage1(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.Language, requireParam.Alias))
        }
    }

    return nil
}

func getOutputFormat(cliContext *Context) string {

    input := cliContext.inputParams
    for _, v := range input {
        if strings.HasPrefix(strings.ToLower(v), "--output-cols") || strings.HasPrefix(strings.ToLower(v), "--output-rows") {
            return "table"
        }
    }

    value := getValueFromOptions(config.OUTPUT, cliContext.options)
    if len(value) != 0 {
        return value
    }

    if len(cliContext.profile.OutputFormat) > 0 {
        return cliContext.profile.OutputFormat
    }

    return "raw"
}

func transformMap(mapInterface map[interface{}]interface{}) map[string]interface{} {
    if nil == mapInterface {
        return nil
    }

    mapString := make(map[string]interface{})
    for key, value := range mapInterface {
        strKey := fmt.Sprintf("%v", key)
        if next, ok := value.(map[interface{}]interface{}); ok {
            value = transformMap(next)
        } else if next, ok := value.([]interface{}); ok {
            tmpValue := make([]interface{}, 1)
            value = tmpValue
            for index := 0; index < len(next); index++ {
                if nextMap, ok := next[index].(map[interface{}]interface{}); ok {
                    tmpValue[index] = transformMap(nextMap)
                }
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

        if bodyStr == "" {
            return nil, nil
        }

        var body interface{}
        err = util.ConvertStrToMap(bodyStr, &body)
        if err == nil {
            templateBody["body"] = body
        }
    } else if bodyMap, ok := apiDefinition.Request.Body.(map[string]interface{}); ok {
        templateBody["body"] = bodyMap
    } else if bodyMap, ok := apiDefinition.Request.Body.(map[interface{}]interface{}); ok {
        templateBody["body"] = transformMap(bodyMap)
    } else if bodyMap, ok := apiDefinition.Request.Body.([]interface{}); ok {
        templateBody["body"] = bodyMap
    }

    return templateBody, err
}

// 将参数中数组的索引转为模板中的N
func replaceDigits(srcString string) (dstString string) {

    keys := strings.Split(srcString, config.Separator)
    for index := 0; index < len(keys); index++ {
        if util.IsDigits(keys[index]) {
            dstString += config.Separator + config.ParamArray
        } else {
            dstString += config.Separator + keys[index]
        }
    }

    return dstString[1:]
}

// 还原参数中的数组索引
// srcString为带索引的参数
// templateString为待替换的模板参数
func resumeDigits(srcString string, templateString string) (dstString string) {

    srcKeys := strings.Split(srcString, config.Separator)
    templateKeys := strings.Split(templateString, config.Separator)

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

    var Ncounts = 0
    var digitsIdx = 0
    for index := 0; index < len(templateKeys); index++ {
        if config.ParamArray == templateKeys[index] {
            Ncounts++
            if len(digits) < Ncounts {
                fmt.Println(util.GetMessage2(util.MSG_PARAM_MISMATCH_ERROR, config.Language, srcString, templateString))
                return ""
            }
            dstString += config.Separator + digits[digitsIdx]
            digitsIdx++

        } else {
            dstString += config.Separator + templateKeys[index]
        }
    }

    return dstString[1:]
}

// 将cli输入参数转换为内部API可识别参数
// param为注入参数
// paramsLib 内存param集合
// optionLib 内部option集合
func transformParam(paramKey, paramValue string) (objParam string, paramPosition ParamPosition, err error) {

    // get alias template name
    aliasParamKey := replaceDigits(paramKey)

    // get param
    for index := 0; index < len(ParamsLib); index++ {

        innerParam := ParamsLib[index]
        requireAlias := innerParam.Alias
        if (strings.Contains(requireAlias, config.ParamObject)) {
            if (util.IsParameterMatchAlias(aliasParamKey, requireAlias)) {
                objParam = config.ParamPrefix + paramKey + "=" + paramValue
                return objParam, ParamPosition(innerParam.Position), nil
            }
        } else {
            if aliasParamKey == requireAlias {
                tmpParamKey := resumeDigits(paramKey, innerParam.ParamName)
                objParam = config.ParamPrefix + tmpParamKey + "=" + paramValue

                return objParam, ParamPosition(innerParam.Position), nil
            }
        }
    }

    // get options
    param := append(OptionsLib, UserAuthentication...)
    param = append(param, PROJECT_ID)
    for index := 0; index < len(param); index++ {
        if strings.EqualFold(paramKey, param[index]) {
            objParam = config.ParamPrefix + paramKey + "=" + paramValue
            return objParam, OPTION, nil
        }
    }

    err = fmt.Errorf(util.GetMessage1(util.MSG_PARAM_INVALID_ERROR, config.Language, paramKey))
    return
}

func getInputJsonFile(paramSlice []string) (map[string]interface{}, error) {

    InputFilePath := getItemValueByName(paramSlice, "jsonInput")
    if len(InputFilePath) == 0 {
        return nil, nil
    }

    var jsonInputFile string
    if filepath.IsAbs(InputFilePath) {
        jsonInputFile = InputFilePath
    } else {
        currentPath, err := os.Getwd()
        if err != nil {
            panic(util.GetMessage(util.MSG_PARAM_JSON_GETPATH_FAILED_ERROR, config.Language))
        }
        jsonInputFile = currentPath + string(os.PathSeparator) + InputFilePath
    }
    jsonInputMap, err := util.ReadJsonFile(jsonInputFile)
    if nil != err {
        return nil, err
    }

    return jsonInputMap, nil
}

func getCurrentProfile(options []string) (config.Profile, error) {

    profileName := getItemValueByName(options, "profile")
    if len(profileName) > 0 {
        profile, err := config.GetProfile(profileName)
        if err != nil {
            return profile, err
        }

        config.SetCurrentProfile(profile)
        return profile, nil
    }

    return config.LoadCurrentProfile()
}

func IsStringValueValid(paramStruct *meta.InnerParam, paramValue string) bool {

    for index := 0; index < len(paramStruct.EnumValue); index++ {
        if paramValue == paramStruct.EnumValue[index].(string) {
            return true
        }
    }

    if len(paramStruct.EnumValue) == 0 {
        if 0 == paramStruct.MinLength || 0 == paramStruct.MaxLength {
            return true
        }

        valueLen := len(paramValue)
        if float64(valueLen) < paramStruct.MinLength || float64(valueLen) > paramStruct.MaxLength {
            fmt.Println(util.GetMessage3(util.MSG_PARAM_INVALID_LENGTH_ERROR, config.Language, paramStruct.ParamName, fmt.Sprintf("%v", paramStruct.MinLength), fmt.Sprintf("%v", paramStruct.MaxLength)))
            return false
        }

        return true
    }

    return false
}

func IsIntegerValueValid(paramStruct *meta.InnerParam, paramValue string) (bool, int) {

    value, err := strconv.Atoi(paramValue)
    if err != nil || value < 0 {
        fmt.Println(util.GetMessage2(util.MSG_PARAM_INVALID_INTEGER_ERROR, config.Language, paramStruct.ParamName, paramValue))
        return false, 0
    }

    if paramStruct.Minimum == 0 || paramStruct.Maximum == 0 {
        return true, value
    }

    if float64(value) < paramStruct.Minimum || float64(value) > paramStruct.Maximum {
        errInfo := util.GetMessage4(util.MSG_PARAM_OUTOFRANGE_ERROR, config.Language, paramStruct.ParamName, paramValue, fmt.Sprintf("%v", paramStruct.Minimum), fmt.Sprintf("%v", paramStruct.Maximum))
        fmt.Println(errInfo)
        return false, 0
    }

    return true, value
}

func IsFloatValueValid(paramStruct *meta.InnerParam, paramValue string) (bool, float64) {

    value, err := strconv.ParseFloat(paramValue, FLOAT_COUNT)
    if err != nil || value < 0 {
        fmt.Println(util.GetMessage2(util.MSG_PARAM_INVALID_FLOAT_ERROR, config.Language, paramStruct.ParamName, paramValue))
        return false, 0
    }

    if paramStruct.Minimum == 0 || paramStruct.Maximum == 0 {
        return true, value
    }

    if float64(value) < paramStruct.Minimum || float64(value) > paramStruct.Maximum {
        errInfo := util.GetMessage4(util.MSG_PARAM_OUTOFRANGE_ERROR, config.Language, paramStruct.ParamName, paramValue, fmt.Sprintf("%v", paramStruct.Minimum), fmt.Sprintf("%v", paramStruct.Maximum))
        fmt.Println(errInfo)
        return false, 0
    }

    return true, value
}

func IsArrayValueValid(paramStruct *meta.InnerParam, paramValue []interface{}) bool {

    if paramStruct.MinItems == 0 || paramStruct.MaxItems == 0 {
        return true
    }

    itemLen := len(paramValue)
    if float64(itemLen) > paramStruct.MaxItems {
        errInfo := util.GetMessage3(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, config.Language, paramStruct.ParamName, fmt.Sprintf("%v", paramStruct.MinItems), fmt.Sprintf("%v", paramStruct.MaxItems))
        fmt.Println(errInfo)
        return false
    }

    return true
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

func parseStringAndFile(upItem map[string]interface{}, index int, paramKey, paramValue string, innerParam meta.InnerParam) error {
    if !IsStringValueValid(&innerParam, paramValue) {
        return fmt.Errorf(util.GetMessage3(util.MSG_PARAM_INVALID_VALUE_ERROR, config.Language, paramKey, paramValue, "string"))
    }

    upItem[paramKey] = paramValue
    return nil
}

func parseInteger(upItem map[string]interface{}, index int, paramKey, paramValue string, innerParam meta.InnerParam) error {

    ok, value := IsIntegerValueValid(&innerParam, paramValue)
    if !ok {
        return fmt.Errorf(util.GetMessage3(util.MSG_PARAM_INVALID_VALUE_ERROR, config.Language, paramKey, paramValue, "integer"))
    }

    upItem[paramKey] = value
    return nil
}

func parseNumberAndFloat(upItem map[string]interface{}, index int, paramKey, paramValue string, innerParam meta.InnerParam) error {
    ok, value := IsFloatValueValid(&innerParam, paramValue);
    if !ok {
        return fmt.Errorf(util.GetMessage3(util.MSG_PARAM_INVALID_VALUE_ERROR, config.Language, paramKey, paramValue, "float"))
    }

    upItem[paramKey] = value
    return nil
}

func parseBoolean(upItem map[string]interface{}, index int, paramKey, paramValue string, innerParam meta.InnerParam) error {
    boolValue, err := strconv.ParseBool(paramValue)
    if err != nil {
        return fmt.Errorf(util.GetMessage3(util.MSG_PARAM_INVALID_VALUE_ERROR, config.Language, paramKey, paramValue, "bool"))
    }

    upItem[paramKey] = boolValue
    return nil
}

func parseArrayLike(upItem map[string]interface{}, index int, paramKey, paramValue string, innerParam meta.InnerParam) error {
    if !IsArrayValueValid(&innerParam, upItem[paramKey].([]interface{})) {
        return fmt.Errorf(util.GetMessage3(util.MSG_PARAM_INVALID_ARRAYVALUE_ERROR, config.Language, strconv.Itoa(index), paramValue, innerParam.ParamType))
    }

    if index == 1 {
        tmpInterface := make([]interface{}, 1)
        tmpInterface[0] = paramValue
        upItem[paramKey] = tmpInterface
    } else {
        (upItem[paramKey].([]interface{}))[index-1] = paramValue
    }
    return nil
}

func checkAndSetParamValue(upItem map[string]interface{}, index int, paramKey, paramValue string, innerParam meta.InnerParam) error {
    for paramType, paramFunc := range parseParamKeyAndValue {
        if strings.EqualFold(innerParam.ParamType, paramType) {
            return paramFunc(upItem, index, paramKey, paramValue, innerParam)
        }
    }
    if strings.EqualFold(innerParam.ParamType, string(OBJECT)) {
        setObjectParamValue(paramKey, paramValue, upItem)
        return nil
    }
    return fmt.Errorf(util.GetMessage2(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR, config.Language, paramKey, innerParam.ParamType))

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
        return arrayIdx, fmt.Errorf(util.GetMessage1(util.MSG_PARAM_ARRAY_INDEX_INVALID_ERROR, config.Language, paraName))
    }

    if arrayIdx == 0 {
        return arrayIdx, fmt.Errorf(util.GetMessage1(util.MSG_PARAM_ARRAY_INDEX_0_ERROR, config.Language, paraName))
    }

    return arrayIdx, nil
}

// 遇到数值时 构造数组对象处理
func handleArrayWhenSetParam(item, upItem *interface{}, keys []string, idx int) (arrayIndex int, err error) {
    // encounter digit means current item is array
    param := keys[0]
    for i := 1; i <= idx; i++ {
        param += config.Separator + keys[i]
    }
    itemSlice, ok := (*item).([]interface{})
    if !ok {
        return 0, fmt.Errorf(util.GetMessage1(util.MSG_META_PARAM_NOT_ARRAY_ERROR, config.Language, param))
    }
    arrayLen := len(itemSlice)
    arrayIdx, err := getAndCheckArrayIdx(param, keys[idx])
    if err != nil {
        return 0, fmt.Errorf(err.Error(), param)
    }

    if arrayIdx <= arrayLen {
        // array has been build
        *item = itemSlice[arrayIdx-1]
    } else {
        if (arrayIdx - arrayLen) > 1 {
            // can not skip index
            return 0, fmt.Errorf(util.GetMessage1(util.MSG_PARAM_ARRAY_NOCONTINUOUS_ERROR, config.Language, param))
        }

        // build new array
        var newItem = util.DeepCopyObjItems(itemSlice[0])
        if _, ok := (*upItem).(map[string]interface{}); ok {
            itemSlice = append(itemSlice, newItem)
            (*upItem).(map[string]interface{})[keys[idx-1]] = itemSlice
            *item = itemSlice[arrayIdx-1]
        } else {
            return 0, fmt.Errorf(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR, config.Language))
        }
    }
    return arrayIdx, nil
}

// set body value by input param
func setParamValue(param string, bodyMap map[string]interface{}, innerParam meta.InnerParam) (err error) {
    objName := ""
    var item, upItem interface{}
    var index int
    paramKey, paramValue := getParamDetail(param)
    keys := strings.Split(paramKey, config.Separator)
    if bodyMap == nil {
        return fmt.Errorf(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR, config.Language))
    }
    item = bodyMap
    upItem = bodyMap
    for i := 0; i < len(keys); i++ {
        objName += keys[i] + config.Separator
        // normal item
        if !util.IsDigits(keys[i]) {
            upItem = item
            item = item.(map[string]interface{})[keys[i]]
            if item == nil {
                // 如果是自定义名字的对象 先通过空字符串获取到对象
                newItem := upItem.(map[string]interface{})[""]
                item = util.DeepCopyObjItems(newItem)
                if (item == nil) {
                    return fmt.Errorf(util.GetMessage1(util.MSG_GETOBJ_BY_META_FAILED_ERROR, config.Language, strings.TrimSuffix(objName, config.Separator)))
                }
                // 然后将对应的 自定义名字设置上
                upItem.(map[string]interface{})[keys[i]] = item
            }
            continue
        }
        index, err = handleArrayWhenSetParam(&item, &upItem, keys, i)
        if (err != nil) {
            return err
        }
    }
    return checkAndSetParamValue(upItem.(map[string]interface{}), index, getKeyFromKeys(keys), paramValue, innerParam)
}

func getInnerParam(param string) (meta.InnerParam, error) {

    // get param key and value
    paramKey, _ := getParamDetail(param)

    // get inner template param name
    paramName := replaceDigits(paramKey)

    // get paramType
    for index := 0; index < len(ParamsLib); index++ {

        innerParam := ParamsLib[index]
        paramNameTemp := paramName
        if strings.EqualFold(innerParam.Position, string(FORM_DATA)) {
            paramNameTemp = addBodyPrefix(paramName)
        }
        if (strings.Contains(innerParam.ParamName, config.ParamObject)) {
            if (util.IsParameterMatchAlias(paramNameTemp, addBodyPrefix(innerParam.ParamName))) {
                return innerParam, nil
            }
        } else {
            if paramNameTemp == addBodyPrefix(innerParam.ParamName) {
                return innerParam, nil
            }
        }
    }

    return meta.InnerParam{}, fmt.Errorf(util.GetMessage1(util.MSG_PARAM_INVALID_ERROR, config.Language, paramKey))
}

// 使用原始的body体， 通过cli层级关系 填充json，然后删除空白的参数
func buildBodyInner(bodyParams []string, bodyMap map[string]interface{}) (interface{}, error) {

    var validBody interface{}
    var param string

    for index := 0; index < len(bodyParams); index++ {

        param = bodyParams[index]
        innerParam, err := getInnerParam(param)
        if err != nil {
            return nil, err
        }

        err = setParamValue(param, bodyMap, innerParam)
        if err != nil {
            return nil, err
        }
    }

    validBody = util.CopyValidObjItem(bodyMap)

    return validBody, nil
}

func addBodyPrefix(inParam string) string {
    return "body." + inParam
}

func buildBody(bodyParams []string, bodyTemplate map[string]interface{}) (map[string]interface{}, error) {

    var tempParams []string
    for index := 0; index < len(bodyParams); index++ {
        tempParam := config.ParamPrefix + addBodyPrefix(bodyParams[index][2:])
        tempParams = append(tempParams, tempParam)
    }

    targetBody, err := buildBodyInner(tempParams, bodyTemplate)
    if err != nil {
        return nil, err
    }

    return targetBody.(map[string]interface{}), nil
}

// cdn only support global endpoint
func isNormalGlobalService(service string) bool {

    for index := 0; index < len(NormalGlobalService); index++ {
        if strings.EqualFold(service, NormalGlobalService[index]) {
            return true
        }
    }

    return false
}

// iam support both global endpoint and region endpoint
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
        token := currentProfile.GetEncryptToken()
        if len(token) == 0 {
            return fmt.Errorf("Invalid token")
        }

        request.Header.Add("X-Auth-Token", token)
    case meta.OBS_AKSK:
        err = util.GetCredentialOBSAKSK(request, currentProfile.GetEncryptAccessKeyId(), currentProfile.GetEncryptSecretAccessKey(), currentProfile.GetEncryptSecurityToken())
    case meta.AKSK:
        fallthrough
    default:
        err = util.GetCredentialAKSK(request, currentProfile.GetEncryptAccessKeyId(), currentProfile.GetEncryptSecretAccessKey())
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
        body = ioutil.NopCloser(bytes.NewBuffer([]byte("")))
    }

    return body, nil
}

func sendRequest(request *http.Request) (*http.Response, error) {
    client := &http.Client{
        Timeout: 60 * time.Second,
        Transport: &http.Transport{
            Proxy: http.ProxyFromEnvironment,
            DialContext: (&net.Dialer{
                Timeout:   30 * time.Second,
                KeepAlive: 30 * time.Second,
                DualStack: true,
            }).DialContext,
            ForceAttemptHTTP2:     true,
            MaxIdleConns:          100,
            IdleConnTimeout:       90 * time.Second,
            TLSHandshakeTimeout:   10 * time.Second,
            ExpectContinueTimeout: 1 * time.Second,
            TLSClientConfig:       &tls.Config{MinVersion: tls.VersionTLS12, MaxVersion: tls.VersionTLS13},
        },
    }

    if InnerRequestFlag {
        client = &http.Client{
            Timeout: 60 * time.Second,
            Transport: &http.Transport{
                TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
            },
        }
    }

    request.Header.Add("User-Agent", fmt.Sprintf("HCloud/%s ( %s, %s )", config.GetVersion(), runtime.GOOS, runtime.GOARCH))

    return client.Do(request)
}

func getContentTypeParam(headers []string) bool {
    headerLen := len(headers)
    for index := 0; index < headerLen; index++ {
        itemKey, _ := getParamDetail(headers[index])
        if strings.EqualFold("content-type", itemKey) {
            return true
        }
    }

    return false
}

func restInvoke(preRequest *meta.CLIRequest) (*http.Response, error) {

    url := constructUrl(preRequest.Scheme, preRequest.Host, preRequest.Path, preRequest.Query)
    util.CLIDebug("url: " + url)

    body, err := formatRequestData(preRequest.Body)
    if err != nil {
        return nil, err
    }

    request, err := http.NewRequest(strings.ToUpper(preRequest.Method), url, body)
    if err != nil {
        return nil, err
    }

    if !getContentTypeParam(preRequest.Headers) {
        if len(preRequest.ContentType) == 0 {
            request.Header.Add("content-type", "application/json")
        } else {
            request.Header.Add("content-type", preRequest.ContentType)
        }
    }

    buildHeader(preRequest.Headers, func(headerParam string) {
        itemKey, itemValue := getParamDetail(headerParam)
        request.Header.Add(itemKey, itemValue)
    })

    err = getCredential(request, preRequest.AuthMode)
    if err != nil {
        return nil, err
    }

    response, err := sendRequest(request)
    if err != nil {
        return nil, err
    }

    return response, err
}

func isSuccess(statusCode int) bool {
    if statusCode >= 200 && statusCode < 300 {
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
    splits := strings.Split(operation, REF_SEPARATOR)
    if strings.EqualFold(OBS_SERVER, service) && strings.EqualFold("GetObject", splits[0]) {
        return false
    }

    return true
}

func getContentType(response *http.Response) string {

    if len(response.Header["Content-Type"]) > 0 {
        return response.Header["Content-Type"][0]
    }

    return ""
}

func iamPrintToken(response *http.Response, cliContext *Context) error {
    headerByte, err := json.Marshal(response.Header)
    if err != nil {
        fmt.Println(util.GetMessage(util.MSG_PARSE_RESPONSE_FAILED, config.Language))
        return err
    }

    format := getOutputFormat(cliContext)
    processOutput(string(headerByte), format, cliContext.command.definition)
    return nil
}

func doOutput(result string, response *http.Response, cliContext *Context) {

    if !needPrintBody(cliContext.command.service, cliContext.command.operation) {
        result = ""
    }

    format := getOutputFormat(cliContext)

    processOutput(result, format, cliContext.command.definition)

    if cliContext.command.HandleAfterRequest != nil {
        err := cliContext.command.HandleAfterRequest(response, cliContext)
        if err != nil {
            fmt.Println(err)
            return
        }
    }
}

func processResponse(response *http.Response, cliContext *Context) {

    bodyByte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        panic(util.GetMessage(util.MSG_READ_RESPONSE_FAILED, config.Language))
    }

    defer func() {
        if response != nil {
            err = response.Body.Close()
        }
    }()

    // body maybe read more than one times
    response.Body = ioutil.NopCloser(bytes.NewBuffer(bodyByte))

    var commandResult = "failed"
    bodyStr := string(bodyByte)

    // xml
    contentType := getContentType(response)
    if strings.Contains(contentType, "application/xml") {
        bodyStr, err = util.ConvertXMLtoJson(bodyStr)
        if err != nil {
            panic(err)
        }
    }

    if isSuccess(response.StatusCode) {
        doOutput(bodyStr, response, cliContext)
        commandResult = "success"
    } else if isServerError(response.StatusCode) {
        fmt.Println(response.Status)
    } else {
        if contentType == "text/html" {
            fmt.Println(response.Status)
        } else if contentType == "" {
            fmt.Println(bodyStr)
        } else {
            util.PrintPrettyJson(bodyStr)
        }
    }

    _ = util.RecordCommand(os.Args, commandResult)
}

func buildWaitContext(cliContext *Context, response *http.Response) (*WaitContext, error) {

    waitCtx := new(WaitContext)
    waitCtx.Region = cliContext.region
    waitCtx.Project = cliContext.projectId

    bodyBytes, err := ioutil.ReadAll(response.Body)
    if err != nil {
        return waitCtx, fmt.Errorf(util.GetMessage1(util.MSG_WAIT_TIMEOUT_ERROR, config.Language, cliContext.command.operation))
    }

    var bodyMap = make(map[string]interface{})
    err = util.ConvertStrToMap(string(bodyBytes), &bodyMap)
    if nil != err {
        return waitCtx, fmt.Errorf(util.GetMessage1(util.MSG_WAIT_TIMEOUT_ERROR, config.Language, cliContext.command.operation))
    }

    response.Body = ioutil.NopCloser(bytes.NewBuffer(bodyBytes))
    waitCtx.JobId = util.GetString(bodyMap, "job_id")

    return waitCtx, nil
}

func replaceParamAlias(customParams []meta.InnerParam, paramName string, outParamMap *meta.InnerParam) {
    for index := 0; index < len(customParams); index++ {
        paramMap := customParams[index]
        if paramName == paramMap.ParamName {
            outParamMap.Alias = paramMap.Alias
            return
        }
    }
}

func getCustomAlias(customParams []meta.InnerParam) (str []string) {
    for index := 0; index < len(customParams); index++ {
        param := customParams[index]
        str = append(str, param.Alias)
    }
    return
}

func isAliasRepeat(customParams []meta.InnerParam) error {
    paramAlias := getCustomAlias(customParams)

    sort.Strings(paramAlias)
    for index := 0; index < len(paramAlias)-1; index++ {
        if paramAlias[index] == paramAlias[index+1] {
            return fmt.Errorf(util.GetMessage1(util.MSG_PARAM_DUPLICATE_ERROR, config.Language, paramAlias[index]))
        }
    }

    return nil
}

func replaceCustomInfo(customInfo *meta.ApiDefinition, command *Command) error {

    customParams := getParamsLib(customInfo)
    if err := isAliasRepeat(customParams); nil != err {
        return err
    }

    for index := 0; index < len(ParamsLib); index++ {
        paramMap := &ParamsLib[index]
        replaceParamAlias(customParams, paramMap.ParamName, paramMap)
    }

    command.definition.Wait = customInfo.Wait
    command.definition.Output = customInfo.Output

    return nil
}

func hasDuplicateParam(inputParams []string) error {

    sort.Strings(inputParams)
    for index := 0; index < len(inputParams)-1; index++ {
        paramKeyCur, _ := getParamDetail(inputParams[index])
        paramKeyPost, _ := getParamDetail(inputParams[index+1])
        if paramKeyCur == paramKeyPost {
            return fmt.Errorf(util.GetMessage1(util.MSG_PARAM_DUPLICATE_ERROR, config.Language, paramKeyCur))
        }
    }

    return nil
}

func checkInputParams(inputParams []string) error {

    if len(inputParams) == 0 {
        return nil
    }

    err := checkParamsFormat(inputParams)
    if err != nil {
        return err
    }

    if err := hasDuplicateParam(inputParams); nil != err {
        return err
    }

    return nil
}

func createAndSetAnonymousProfile(cliContext *Context) error {
    inputProfile := getItemValueByName(cliContext.options, "profile")
    if len(inputProfile) > 0 {
        return fmt.Errorf(util.GetMessage(util.MSG_PROFILE_FORBID_ERROR, config.Language))
    }

    anonymousProfile := config.Profile{
        AuthMode:     meta.AKSK,
        OutputFormat: "raw",
    }
    anonymousProfile.SetConfiguration(&config.Configuration{Crypter: util.GenerateCryptKey()})

    ak, sk, domainId := cliContext.getAnonymousAKSK()
    if config.IsGlobalService && len(domainId) == 0 {
        return fmt.Errorf(util.GetMessage(util.MSG_DOMAINId_REQUIRED_MISSING_ERROR, config.Language))
    }
    anonymousProfile.SetEncryptAccessKeyId(ak)
    anonymousProfile.SetEncryptSecretAccessKey(sk)
    anonymousProfile.SetDomainId(domainId)
    cliContext.profile = &anonymousProfile
    config.SetCurrentProfile(anonymousProfile)

    return nil
}

func createAndSetUserProfile(cliContext *Context) error {
    paramCheck := cliContext.useAnonymousParamCheck(UserAuthentication)
    if len(paramCheck) != 0 {
        return fmt.Errorf(util.GetMessage1(util.MSG_USERNAME_REQUIRED_MISSING_ERROR, config.Language, paramCheck[0]))
    }

    inputProfile := getItemValueByName(cliContext.options, "profile")
    if len(inputProfile) > 0 {
        return fmt.Errorf(util.GetMessage(util.MSG_PROFILE_FORBID_ERROR, config.Language))
    }

    anonymousProfile := config.Profile{
        AuthMode:     meta.XAuthToken,
        OutputFormat: "raw",
    }
    anonymousProfile.SetConfiguration(&config.Configuration{Crypter: util.GenerateCryptKey()})

    // ParamsLib is a global variable and it will be changed when doing getIamToken. then, it is needed to restore ParamsLib after doing getIamToken.
    // So use temporary variable apiParamsLib to store the value of paramsLib before doing getIamToken.

    apiParamsLib := ParamsLib
    token, err := getIamToken(cliContext.inputParams)
    if err != nil {
        return err
    }

    ParamsLib = apiParamsLib
    anonymousProfile.SetEncryptToken(token)
    cliContext.profile = &anonymousProfile
    config.SetCurrentProfile(anonymousProfile)
    return nil
}

func setProfileFromConfig(cliContext *Context) error {
    // load current profile according to input
    profile, err := getCurrentProfile(cliContext.options)
    if err != nil {
        return err
    }

    err = profile.IsValid()
    if err != nil {
        return err
    }

    cliContext.profile = &profile

    return nil
}

// there are three authentication ways.one is AK/SK input directly, the other is username/password,
// and the third is configuration profile
func (ctx *Context) setProfile() error {
    var err error

    // AK/SK can be entered using only anonymous profiles, and only AK/SK mode can be used
    if ctx.useAnonymousProfile(AkskAuthentication) {
        err = createAndSetAnonymousProfile(ctx)
    } else if ctx.useAnonymousProfile(UserAuthentication) {
        err = createAndSetUserProfile(ctx)
    } else {
        err = setProfileFromConfig(ctx)
    }

    return err
}

func NewCLIContext(command *Command, inputParams []string) (*Context, error) {

    cliContext := &Context{}
    cliContext.command = command

    err := cliContext.transformInputParams(inputParams)
    if err != nil {
        return nil, err
    }

    err = cliContext.setProfile()
    if err != nil {
        return nil, err
    }

    return cliContext, nil
}

func processServiceCommand(serviceCmd []string) {

    var inputParams []string

    err := checkServiceAndOperation(serviceCmd)
    if err != nil {
        fmt.Println(err)
        return
    }

    inputParams = getCommandParams(serviceCmd)
    err = checkInputParams(inputParams)
    if err != nil {
        fmt.Println(err)
        return
    }
    // construct command
    command, err := constructCommand(serviceCmd)
    if err != nil {
        fmt.Println(err)
        return
    }

    if command.isHelp {
        command.help()
        return
    }

    if err := checkRequiredParam(inputParams); nil != err {
        fmt.Println(err)
        command.help()
        return
    }

    cliContext, err := NewCLIContext(&command, inputParams)
    if err != nil {
        fmt.Println(err)
        command.help()
        return
    }

    setApiDefinitionOutputWhenTable(cliContext, command.definition)

    command.execute(cliContext)
}

func preProcessCommand(commandStr []string) []string {

    // move options to the back
    optionIdx := 0
    for index := 0; index < len(commandStr); index++ {
        if isParam(commandStr[index]) {
            optionIdx = index
            for ii := optionIdx + 1; ii < len(commandStr); ii++ {
                if !isParam(commandStr[ii]) {
                    commandStr[ii], commandStr[optionIdx] = commandStr[optionIdx], commandStr[ii]
                    break
                }
            }
        }
    }

    // 移除--debug选项
    for i := 0; i < len(commandStr); i++ {
        if commandStr[i] == "--debug" {
            commandStr = append(commandStr[:i], commandStr[i+1:]...)
            break
        }
    }

    return commandStr
}

func ProcessCommand(inputCmd []string) {

    command := preProcessCommand(inputCmd)
    if !PreCheckInput(command) {
        // hcloud
        if len(command) < 2 {
            SystemHelp(false)
        } else {
            SystemHelp(true)
        }
        return
    }
    if !preCheckTableParam(command) {
        return
    }

    product := command[1]
    for cmd, operationFunc := range CmdOperations {
        if strings.EqualFold(product, cmd) {
            operationFunc(command)
            return
        }
    }
    processServiceCommand(command)
}
