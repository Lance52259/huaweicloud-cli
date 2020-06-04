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

func getTemplateSuffix() (suffix string) {
        if 0 == len(config.APIVersion) {
                suffix = "_" + config.Language
        } else {
                suffix = "_" + config.APIVersion + "_" + config.Language
        }

        return
}

func getProductTemplate(service string, operation string) (*meta.ApiDefinition, error) {

        suffix := getTemplateSuffix()
        fileName := meta.GetFullFileName(service, operation+suffix+".yaml")
        fileCache, err := meta.GetTemplateCache(fileName, meta.FC_API)
        if nil == err && !fileCache.IsExpired() {
                return fileCache.Data.(*meta.ApiDefinition), nil
        }

        remoteApiDef, err := getApiDetailFromRemote(service, operation)
        if nil == err {
                servicePath := meta.GetServicePath(service)
                util.MakeDirIfNotExist(servicePath)

                newCache := meta.NewFileCache(meta.FC_API, fileName)
                newCache.SetCacheData(remoteApiDef)
                _ = newCache.UpdateTime()

                return remoteApiDef, nil
        }

        if nil != fileCache && fileCache.IsExpired() {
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
                        return fmt.Errorf(util.GetMessage1(util.MSG_PARAM_FORMAT_ERROR,config.Language, params[index]))
                }
        }

        return nil
}

/* 参数格式 --param */
func isParam(input string) bool {
        return strings.HasPrefix(input, config.ParamPrefix)
}

func isHelpParam(input string) bool {
        return "--help" == input
}

func isNoValueParam(input string) bool {
        return isHelpParam(input) || "--debug" == input
}

func isAuthParam(input string) bool {
        authParam := []string{"access-key", "secret-key"}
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

func isServiceValid(service string) (valid bool, standardService string) {
        services, isLocalCache, err := getAllService()
        if nil != err {
                return false, service
        }
        valid, standardService = util.IsContainParamIgnoreCase(service, services)
        if valid {
                return true, standardService
        }

        if !isLocalCache {
                return false, service
        }

        remoteServices, err := getServicesFromRemote()
        if nil != err {
                return false, service
        }
        fileName := meta.GetMetadataPath() + meta.ServiceListFile
        writeLocalCache(fileName, meta.FC_HELP, remoteServices)

        return util.IsContainParamIgnoreCase(service, remoteServices)
}

func isOperationValid(service string, operation string) (valid bool, standardOperation string) {
        operations, isLocalCache, err := getServiceOperations(service)
        if nil != err {
                return false, operation
        }
        contain, standardOperation := util.IsContainParamIgnoreCase(operation, operations)
        if contain {
                return true, standardOperation
        }

        if !isLocalCache {
                return false, operation
        }

        remoteOperations, err := getOperationsFromRemote(service)
        if nil != err {
                return false, operation
        }
        fileName := meta.GetFullFileName(service, meta.ApiListFile)
        servicePath := meta.GetServicePath(service)
        util.MakeDirIfNotExist(servicePath)
        writeLocalCache(fileName, meta.FC_HELP, remoteOperations)

        return util.IsContainParamIgnoreCase(operation, remoteOperations)
}

func checkServiceAndOperation(commandStr []string) error {

        service := commandStr[1]
        if isParam(service) {
                return fmt.Errorf(util.GetMessage(util.MSG_SERVICE_NO_ERROR,config.Language))
        }
        valid, standardService := isServiceValid(service)
        if !valid {
                return fmt.Errorf(util.GetMessage1(util.MSG_SERVICE_INVALID_ERROR,config.Language,service))
        }
        commandStr[1] = standardService
        /* hcloud service */
        if 2 == len(commandStr) {

                helpCmd := &Command{
                        service: standardService,
                }

                helpCmd.help()
                return fmt.Errorf("")
        }

        operation := commandStr[2]
        if isParam(operation) && !isHelpParam(operation) {
                return fmt.Errorf(util.GetMessage(util.MSG_OPERATION_NO_ERROR,config.Language))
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

func obsSaveFile(response *http.Response, cliContext *Context) {

        bodyByte, err := ioutil.ReadAll(response.Body)
        if err != nil {
                panic(util.GetMessage(util.MSG_READ_RESPONSE_FAILED,config.Language))
        }

        var filePath string
        filePath, err = os.Getwd()
        if nil != err {
                panic(util.GetMessage(util.MSG_SAVE_FILE_FAILED,config.Language))
        }
        _, objectName := getParamDetail(cliContext.pathParams[0])

        err = ioutil.WriteFile(filePath+string(os.PathSeparator)+objectName, bodyByte, 0600)
        if nil != err {
                panic(util.GetMessage(util.MSG_SAVE_FILE_FAILED,config.Language))
        }
}

func initIamOperation(command *Command) {
        operations := []string{"KeystoneCreateUserTokenByPassword", "KeystoneCreateAgencyToken", "KeystoneCreateUserTokenByPasswordAndMFA"}
        if util.IsContainParam(command.operation, operations) {
                command.HandleAfterRequest = iamPrintToken
        }
}

func initObsOperation(command *Command) {

        if "GetObject" == command.operation {
                command.HandleAfterRequest = obsSaveFile
        }
}

func constructCommand(commandStr []string) (command Command, err error) {

        command.service = commandStr[1]

        if IsHelp(commandStr) {
                command.isHelp = true
        }

        if isHelpParam(commandStr[2]) {
                /* product help */
                return
        }

        command.operation = commandStr[2]

        if IsSystemCommand(command.service) {
                command.commandType = SYSTEM
        } else {
                command.commandType = SERVICE
        }

        if SERVICE == command.commandType {
                command.defFile = getDefFileName(command.service, command.operation)
                if command.definition, err = getProductTemplate(command.service, command.operation); nil != err {

                        if config.LANG_CN == config.Language {
                                return
                        }

                        /* operation does`nt support en, try get cn again */
                        config.Language = config.LANG_CN
                        if command.definition, err = getProductTemplate(command.service, command.operation); nil != err {
                                return
                        }
                }
        }

        command.setServiceCustomOperation()
        ParamsLib = getParamsLib(command.definition)
        err = command.processCustomInfo()
        if nil != err {
                return
        }

        return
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

        if "--clear" == metaCommand[2] {
                meta.ClearMeta()
                _ = util.RecordCommand(metaCommand, "")
        }
}

func processSingleSystemCommand(singleCmd []string) {
        var command = singleCmd[1]

        if "version" == command {
                config.ShowVersion(singleCmd)
        } else if "update" == command {
                checkUpgrade(singleCmd)
        } else if "history" == command {
                GetHistoryCommand(singleCmd)
        } else if "meta" == command {
                operatorMeta(singleCmd)
        } else {
                SystemHelp(true)
        }
}

func parseCliInputParam(commandStr []string) (paramMap map[string]string, err error) {
        var paramSlice []string

        if len(commandStr) <= 3 {
                return nil, nil
        }

        paramSlice = commandStr[3:]
        err = checkParamsFormat(paramSlice)
        if nil != err {
                return
        }

        paramMap = make(map[string]string)
        for index := 0; index < len(paramSlice); index++ {
                paramKey, paramValue := getParamDetail(paramSlice[index])
                paramMap[paramKey] = paramValue
        }

        return paramMap, nil
}

func processSetResult(err error) {
        if nil == err {
                fmt.Println(util.GetMessage(util.MSG_CONFIG_SET_SUCCESS,config.Language))
        } else {
                fmt.Println(err)
        }
}

func getParamMapAndCheck(operation string, cmdStr []string) (map[string]string, error) {
        paramMap, err := parseCliInputParam(cmdStr)
        if nil != err {
                return nil, err
        }

        return paramMap, config.CheckConfigureParam(paramMap, operation)
}

func checkConfigureInput(multiLevelCmd []string) bool {
        if len(multiLevelCmd) < 3 { // hcloud configure
                fmt.Println(util.GetMessage(util.MSG_OPERATION_NO_ERROR,config.Language))
                return false
        }

        operation := multiLevelCmd[2]
        if isHelpParam(operation) {
                return false
        }

        if !util.IsContainParam(operation, config.ConfigureCmd) {
                fmt.Println(util.GetMessage1(util.MSG_OPERATION_INVALID_ERROR,config.Language, operation))
                return false
        }

        return true
}

func doConfigureCmd(multiLevelCmd []string) {

        if !checkConfigureInput(multiLevelCmd) {
                config.ConfigureHelp()
                return
        }

        operation := multiLevelCmd[2]
        if IsHelp(multiLevelCmd) {
                config.OperationHelp(operation)
                return
        }

        paramMap, err := getParamMapAndCheck(operation, multiLevelCmd)
        if nil != err {
                fmt.Println(err)
                config.OperationHelp(operation)
                return
        }

        switch operation {
        case config.INIT:
                config.InteractiveInitConfig()
        case config.SET:
                err := config.Set(paramMap)
                processSetResult(err)
                if err != nil {
                        config.OperationHelp(config.SET)
                }
        case config.SHOW:
                config.Show(paramMap)
        case config.LIST:
                config.List(paramMap)
        case config.DELETE:
                config.Delete(paramMap)
        default:
                fmt.Println(util.GetMessage1(util.MSG_OPERATION_INVALID_ERROR,config.Language, operation))
                config.ConfigureHelp()
        }
}

func processMultiLevelSystemCommand(multiLevelCmd []string) {
        command := multiLevelCmd[1]
        if "configure" == command {
                doConfigureCmd(multiLevelCmd)
        } else {
                fmt.Println(util.GetMessage1(util.MSG_UNKNOW_COMMAND_ERROR,config.Language,command))
                SystemHelp(true)
        }
}

/*
获取API所有命令参数集合，部分API可能没有参数
*/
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

/*
  params in white list do not have to check
*/
func isInParamWhitelist(param string) bool {
        whiteList := []string{PROJECT_ID, X_AUTH_TOKEN, AUTHORIZATION, DATE, CONTENT_TYPE}

        return util.IsContainParam(strings.ToLower(param), whiteList)
}

func isJsonInput(inputParams []string) bool {

        for jj := 0; jj < len(inputParams); jj++ {
                inputParam := inputParams[jj]
                paramKey, _ := getParamDetail(inputParam)
                if "jsonInput" == paramKey {
                        return true
                }
        }

        return false
}

func checkRequiredParam(inputParams []string) error {

        requiredParams, err := getRequiredParams()
        if nil != err {
                return err
        }

        if 0 == len(requiredParams) || isJsonInput(inputParams) {
                return nil
        }

        var isMissRequire bool
        for ii := 0; ii < len(requiredParams); ii++ {

                isMissRequire = true
                requireParam := requiredParams[ii]

                /* project id in profile */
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
                        return fmt.Errorf(util.GetMessage1(util.MSG_PARAM_REQUIRED_MISSING_ERROR,config.Language, requireParam.Alias))
                }
        }

        return nil
}

func getOutputFormat(cliContext *Context) string {

        value := getValueFromOptions(config.OUTPUT, cliContext.options)
        if 0 != len(value) {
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

/*
获取API请求的模板body体， 部分API可能没有body体
*/
func getRequestTemplateBody(apiDefinition *meta.ApiDefinition) (map[string]interface{}, error) {

        var templateBody = make(map[string]interface{})
        var err error

        if nil == apiDefinition.Request.Body {
                return nil, nil
        }

        if bodyStr, ok := apiDefinition.Request.Body.(string); ok {

                if "" == bodyStr {
                        return nil, nil
                }

                var body interface{}
                err = util.ConvertStrToMap(bodyStr, &body)
                if nil == err {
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

/*
将参数中数组的索引转为模板中的N
*/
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

/*
还原参数中的数组索引
srcString为带索引的参数
templateString为待替换的模板参数
*/
func resumeDigits(srcString string, templateString string) (dstString string) {

        srcKeys := strings.Split(srcString, config.Separator)
        templateKeys := strings.Split(templateString, config.Separator)

        /* 没有数字，说明没有数组，不用处理 */
        if 1 == len(srcKeys) {
                dstString = srcString
                return
        }

        /* 按顺序保存数组索引 */
        var digits []string
        for index := 0; index < len(srcKeys); index++ {
                if util.IsDigits(srcKeys[index]) {
                        digits = append(digits, srcKeys[index])
                }
        }

        /* 没有数组索引 */
        if 0 == len(digits) {
                dstString = templateString
                return
        }

        var Ncounts = 0
        var digitsIdx = 0
        for index := 0; index < len(templateKeys); index++ {
                if config.ParamArray == templateKeys[index] {
                        Ncounts++
                        if len(digits) < Ncounts {
                                fmt.Println(util.GetMessage2(util.MSG_PARAM_MISMATCH_ERROR,config.Language, srcString, templateString))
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

/*
将cli输入参数转换为内部API可识别参数
param为注入参数
paramsLib 内存param集合
optionLib 内部option集合
*/
func transformParam(paramKey, paramValue string) (objParam string, paramPosition ParamPosition, err error) {

        /* get alias template name */
        aliasParamKey := replaceDigits(paramKey)

        /* get param */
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

        /* get options */
        param := append(OptionsLib, UserAuthentication...)
        for index := 0; index < len(param); index++ {
                if paramKey == param[index] {
                        objParam = config.ParamPrefix + paramKey + "=" + paramValue
                        return objParam, OPTION, nil
                }
        }

        err = fmt.Errorf(util.GetMessage1(util.MSG_PARAM_INVALID_ERROR,config.Language, paramKey))
        return
}

func getInputJsonFile(paramSlice []string) (map[string]interface{}, error) {

        InputFilePath := getItemValueByName(paramSlice, "jsonInput")
        if 0 == len(InputFilePath) {
                return nil, nil
        }

        var jsonInputFile string
        if filepath.IsAbs(InputFilePath) {
                jsonInputFile = InputFilePath
        } else {
                currentPath, err := os.Getwd()
                if nil != err {
                        panic(util.GetMessage(util.MSG_PARAM_JSON_GETPATH_FAILED_ERROR,config.Language))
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
                if nil != err {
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

        if 0 == len(paramStruct.EnumValue) {
                if 0 == paramStruct.MinLength || 0 == paramStruct.MaxLength {
                        return true
                }

                valueLen := len(paramValue)
                if float64(valueLen) < paramStruct.MinLength || float64(valueLen) > paramStruct.MaxLength {
                        fmt.Println(util.GetMessage3(util.MSG_PARAM_INVALID_LENGTH_ERROR,config.Language,paramStruct.ParamName,fmt.Sprintf("%v",paramStruct.MinLength),fmt.Sprintf("%v", paramStruct.MaxLength)))
                        return false
                }

                return true
        }

        return false
}

func IsIntegerValueValid(paramStruct *meta.InnerParam, paramValue string) bool {

        value, err := strconv.Atoi(paramValue)
        if nil != err {
                fmt.Println(util.GetMessage2(util.MSG_PARAM_INVALID_INTEGER_ERROR,config.Language,paramStruct.ParamName,paramValue))
                return false
        }

        if value < 0 {
                return false
        }

        if 0 == paramStruct.Minimum || 0 == paramStruct.Maximum {
                return true
        }

        if float64(value) < paramStruct.Minimum || float64(value) > paramStruct.Maximum {
                errInfo :=util.GetMessage4(util.MSG_PARAM_OUTOFRANGE_ERROR,config.Language,paramStruct.ParamName,paramValue,fmt.Sprintf("%v",paramStruct.Minimum),fmt.Sprintf("%v",paramStruct.Maximum))
                fmt.Println(errInfo)
                return false
        }

        return true
}

func IsArrayValueValid(paramStruct *meta.InnerParam, paramValue []interface{}) bool {

        if 0 == paramStruct.MinItems || 0 == paramStruct.MaxItems {
                return true
        }

        itemLen := len(paramValue)
        if float64(itemLen) < paramStruct.MinItems || float64(itemLen) > paramStruct.MaxItems {
                errInfo:=util.GetMessage3(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR,config.Language,paramStruct.ParamName,fmt.Sprintf("%v",paramStruct.MinItems),fmt.Sprintf("%v",paramStruct.MaxItems))
                fmt.Println(errInfo)
                return false
        }

        return true
}

func setObjectParamValue(paramKey, paramValue string, upItem map[string]interface{}) {
        var paramMap = make(map[string]interface{})
        var strData = []byte(paramValue)
        err := json.Unmarshal(strData, &paramMap)
        /* 如果不是json字符串，转换失败，直接作为字符串赋给对应key */
        if err != nil {
                upItem[paramKey] = paramValue
        } else {
                upItem[paramKey] = paramMap
        }
}
func checkAndSetParamValue(upItem map[string]interface{}, index int, paramKey, paramValue string, innerParam meta.InnerParam) error {

        switch innerParam.ParamType {
        case string(STRING), string(FILE):
                if !IsStringValueValid(&innerParam, paramValue) {
                        return fmt.Errorf(util.GetMessage3(util.MSG_PARAM_INVALID_VALUE_ERROR,config.Language, paramKey, paramValue,"string"))
                }

                upItem[paramKey] = paramValue
        case string(INTEGER):
                if !IsIntegerValueValid(&innerParam, paramValue) {
                        return fmt.Errorf(util.GetMessage3(util.MSG_PARAM_INVALID_VALUE_ERROR,config.Language, paramKey, paramValue,"integer"))
                }

                upItem[paramKey] = paramValue
        case string(BOOLEAN):
                if "true" != paramValue && "false" != paramValue {
                        return fmt.Errorf(util.GetMessage3(util.MSG_PARAM_INVALID_VALUE_ERROR,config.Language, paramKey, paramValue,"bool"))
                }

                upItem[paramKey] = paramValue
        case string(ARRAY), string(ARRAY_STRING), string(ARRAY_INTERGER), string(ARRAY_OBJECT):
                if !IsArrayValueValid(&innerParam, upItem[paramKey].([]interface{})) {
                        return fmt.Errorf(util.GetMessage3(util.MSG_PARAM_INVALID_VALUE_ERROR,config.Language, paramKey, paramValue,"array"))
                }

                if index == 1 {
                        tmpInterface := make([]interface{}, 1)
                        tmpInterface[0] = paramValue
                        upItem[paramKey] = tmpInterface
                } else {
                        (upItem[paramKey].([]interface{}))[index-1] = paramValue
                }
        case string(OBJECT):

	     setObjectParamValue(paramKey, paramValue, upItem)


        default:
                return fmt.Errorf(util.GetMessage2(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR,config.Language,paramKey, innerParam.ParamType))
        }

        return nil
}

func getKeyFromKeys(keys []string) string {
        tempKey := keys[len(keys)-1]
        if util.IsDigits(tempKey) {
                tempKey = keys[len(keys)-2]
        }
        return tempKey
}

func getAndCheckArrayIdx(paraName,key string) (int, error) {
        arrayIdx, err := strconv.Atoi(key)
        if nil != err {
                return arrayIdx, fmt.Errorf(util.GetMessage1(util.MSG_PARAM_ARRAY_INDEX_INVALID_ERROR,config.Language,paraName))
        }

        if 0 == arrayIdx {
                return arrayIdx, fmt.Errorf(util.GetMessage1(util.MSG_PARAM_ARRAY_INDEX_0_ERROR,config.Language,paraName))
        }

        return arrayIdx, nil
}

//遇到数值时 构造数组对象处理
func handleArrayWhenSetParam(item, upItem *interface{}, keys []string, idx int) (arrayIndex int, err error) {
        /* encounter digit means current item is array */
        param := keys[0]
        for i := 1; i <= idx; i++ {
                param += config.Separator + keys[i]
        }
        itemSlice, ok := (*item).([]interface{})
        if !ok {
                return 0, fmt.Errorf(util.GetMessage1(util.MSG_META_PARAM_NOT_ARRAY_ERROR,config.Language,param))
        }
        arrayLen := len(itemSlice)
        arrayIdx, err := getAndCheckArrayIdx(param,keys[idx])
        if nil != err {
                return 0, fmt.Errorf(err.Error(), param)
        }

        if arrayIdx <= arrayLen {
                /* array has been build */
                *item = itemSlice[arrayIdx-1]
        } else {
                if (arrayIdx - arrayLen) > 1 {
                        /* can not skip index */
                        return 0, fmt.Errorf(util.GetMessage1(util.MSG_PARAM_ARRAY_NOCONTINUOUS_ERROR,config.Language,param))
                }

                /* build new array */
                var newItem = util.DeepCopyObjItems(itemSlice[0])
                if _, ok := (*upItem).(map[string]interface{}); ok {
                        itemSlice = append(itemSlice, newItem)
                        (*upItem).(map[string]interface{})[keys[idx-1]] = itemSlice
                        *item = itemSlice[arrayIdx-1]
                } else {
                        return 0, fmt.Errorf(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR,config.Language))
                }
        }
        return arrayIdx, nil
}

/* set body value by input param */
func setParamValue(param string, bodyMap map[string]interface{}, innerParam meta.InnerParam) (err error) {
        objName := ""
        var item, upItem interface{}
        var index int
        paramKey, paramValue := getParamDetail(param)
        keys := strings.Split(paramKey, config.Separator)
        if nil == bodyMap {
                return fmt.Errorf(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR,config.Language))
        }
        item = bodyMap
        upItem = bodyMap
        for i := 0; i < len(keys); i++ {
                objName += keys[i]+config.Separator
                /* normal item */
                if !util.IsDigits(keys[i]) {
                        upItem = item
                        item = item.(map[string]interface{})[keys[i]]
                        if nil == item {
                                //如果是自定义名字的对象 先通过空字符串获取到对象
                                newItem := upItem.(map[string]interface{})[""]
                                item = util.DeepCopyObjItems(newItem)
                                if (item == nil) {
                                        return fmt.Errorf(util.GetMessage1(util.MSG_GETOBJ_BY_META_FAILED_ERROR,config.Language, strings.TrimSuffix(objName,config.Separator)))
                                }
                                //然后将对应的 自定义名字设置上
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

        /* get param key and value */
        paramKey, _ := getParamDetail(param)

        /* get inner template param name */
        paramName := replaceDigits(paramKey)

        /* get paramType */
        for index := 0; index < len(ParamsLib); index++ {

                innerParam := ParamsLib[index]
                if (strings.Contains(innerParam.ParamName, config.ParamObject)) {
                        if (util.IsParameterMatchAlias(paramName, addBodyPrefix(innerParam.ParamName))) {
                                return innerParam, nil
                        }
                } else {
                        if paramName == addBodyPrefix(innerParam.ParamName) {
                                return innerParam, nil
                        }
                }
        }

        return meta.InnerParam{}, fmt.Errorf(util.GetMessage1(util.MSG_PARAM_INVALID_ERROR,config.Language,paramKey))
}

/* 使用原始的body体， 通过cli层级关系 填充json，然后删除空白的参数 */
func buildBodyInner(bodyParams []string, bodyMap map[string]interface{}) (interface{}, error) {

        var validBody interface{}
        var param string

        for index := 0; index < len(bodyParams); index++ {

                param = bodyParams[index]
                innerParam, err := getInnerParam(param)
                if nil != err {
                        return nil, err
                }

                err = setParamValue(param, bodyMap, innerParam)
                if nil != err {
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
        if nil != err {
                return nil, err
        }

        return targetBody.(map[string]interface{}), nil
}

/* cdn only support global endpoint */
func isNormalGlobalService(service string) bool {

        for index := 0; index < len(NormalGlobalService); index++ {
                if service == NormalGlobalService[index] {
                        return true
                }
        }

        return false
}

/* iam support both global endpoint and region endpoint */
func isSpecialGlobalService(service string) bool {

        for index := 0; index < len(SpecialGlobalService); index++ {
                if service == SpecialGlobalService[index] {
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
                if 0 == len(token) {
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

        if nil != data {
                if dataStr, ok := data.(string); ok {
                        body = strings.NewReader(dataStr)
                } else if dataByte, ok := data.([]byte); ok {
                        body = bytes.NewReader(dataByte)
                } else if dataReader, ok := data.(io.Reader); ok {
                        body = dataReader
                } else {
                        return nil, fmt.Errorf("request data is invalid io.Reader")
                }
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

func restInvoke(preRequest *meta.CLIRequest) (*http.Response, error) {

        url := constructUrl(preRequest.Scheme, preRequest.Host, preRequest.Path, preRequest.Query)
        util.CLIDebug("url: " + url)

        body, err := formatRequestData(preRequest.Body)
        if nil != err {
                return nil, err
        }

        request, err := http.NewRequest(strings.ToUpper(preRequest.Method), url, body)
        if nil != err {
                return nil, err
        }

        if 0 == len(preRequest.ContentType) {
                request.Header.Add("content-type", "application/json")
        } else {
                request.Header.Add("content-type", preRequest.ContentType)
        }
        buildHeader(preRequest.Headers, func(headerParam string) {
                itemKey, itemValue := getParamDetail(headerParam)
                request.Header.Add(itemKey, itemValue)
        })

        err = getCredential(request, preRequest.AuthMode)
        if nil != err {
                return nil, err
        }

        response, err := sendRequest(request)
        if nil != err {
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

        if strings.EqualFold(OBS_SERVER, service) && "GetObject" == operation {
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

func iamPrintToken(response *http.Response, cliContext *Context) {
        headerByte, err := json.Marshal(response.Header)
        if err != nil {
                fmt.Println(util.GetMessage(util.MSG_PARSE_RESPONSE_FAILED,config.Language), err)
        }

        format := getOutputFormat(cliContext)
        processOutput(string(headerByte), format, cliContext.command.definition)
}

func doOutput(result string, response *http.Response, cliContext *Context) {

        if !needPrintBody(cliContext.command.service, cliContext.command.operation) {
                result = ""
        }

        format := getOutputFormat(cliContext)
        processOutput(result, format, cliContext.command.definition)

        if nil != cliContext.command.HandleAfterRequest {
                cliContext.command.HandleAfterRequest(response, cliContext)
        }
}

func processResponse(response *http.Response, cliContext *Context) {

        bodyByte, err := ioutil.ReadAll(response.Body)
        if err != nil {
                panic(util.GetMessage(util.MSG_READ_RESPONSE_FAILED,config.Language))
        }

        defer func() {
                if nil != response {
                        err = response.Body.Close()
                }
        }()

        /* body maybe read more than one times */
        response.Body = ioutil.NopCloser(bytes.NewBuffer(bodyByte))

        var commandResult = "failed"
        bodyStr := string(bodyByte)

        /* xml */
        contentType := getContentType(response)
        if "application/xml" == contentType {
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
        } else if strings.EqualFold(OBS_SERVER, cliContext.command.service) {
                fmt.Println(bodyStr)
        } else {
                if "text/html" == contentType {
                        fmt.Println(response.Status)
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
                return waitCtx, fmt.Errorf(util.GetMessage1(util.MSG_WAIT_TIMEOUT_ERROR,config.Language, cliContext.command.operation))
        }

        var bodyMap = make(map[string]interface{})
        err = util.ConvertStrToMap(string(bodyBytes), &bodyMap)
        if nil != err {
                return waitCtx, fmt.Errorf(util.GetMessage1(util.MSG_WAIT_TIMEOUT_ERROR,config.Language, cliContext.command.operation))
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
                        return fmt.Errorf(util.GetMessage1(util.MSG_PARAM_DUPLICATE_ERROR,config.Language, paramAlias[index]))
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
                        return fmt.Errorf(util.GetMessage1(util.MSG_PARAM_DUPLICATE_ERROR,config.Language, paramKeyCur))
                }
        }

        return nil
}

func checkInputParams(inputParams []string) error {

        if 0 == len(inputParams) {
                return nil
        }

        err := checkParamsFormat(inputParams)
        if nil != err {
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
                return fmt.Errorf(util.GetMessage(util.MSG_PROFILE_FORBID_ERROR,config.Language))
        }

        anonymousProfile := config.Profile{
                AuthMode:     meta.AKSK,
                OutputFormat: "raw",
        }
        anonymousProfile.SetConfiguration(&config.Configuration{CryptKey: util.GenerateCryptKey()})

        ak, sk := cliContext.getAnonymousAKSK()
        anonymousProfile.SetEncryptAccessKeyId(ak)
        anonymousProfile.SetEncryptSecretAccessKey(sk)
        cliContext.profile = &anonymousProfile
        config.SetCurrentProfile(anonymousProfile)

        return nil
}

func createAndSetUserProfile(cliContext *Context) error {
        inputProfile := getItemValueByName(cliContext.options, "profile")
        if len(inputProfile) > 0 {
                return fmt.Errorf(util.GetMessage(util.MSG_PROFILE_FORBID_ERROR,config.Language))
        }

        anonymousProfile := config.Profile{
                AuthMode:     meta.XAuthToken,
                OutputFormat: "raw",
        }
        anonymousProfile.SetConfiguration(&config.Configuration{CryptKey: util.GenerateCryptKey()})

        /*
            ParamsLib is a global variable and it will be changed when doing getIamToken. then, it is needed to restore ParamsLib after doing getIamToken.
            So use temporary variable apiParamsLib to store the value of paramsLib before doing getIamToken.
        */
        apiParamsLib := ParamsLib
        token, err := getIamToken(cliContext.inputParams)
        if nil != err {
                return err
        }

        ParamsLib = apiParamsLib
        anonymousProfile.SetEncryptToken(token)
        cliContext.profile = &anonymousProfile
        config.SetCurrentProfile(anonymousProfile)
        return nil
}

func setProfileFromConfig(cliContext *Context) error {
        /* load current profile according to input */
        profile, err := getCurrentProfile(cliContext.options)
        if nil != err {
                return err
        }

        err = profile.IsValid()
        if nil != err {
                return err
        }

        cliContext.profile = &profile

        return nil
}

/*
  there are three authentication ways.one is AK/SK input directly, the other is username/password,
  and the third is configuration profile
*/
func (ctx *Context) setProfile() error {
        var err error

        /* AK/SK can be entered using only anonymous profiles, and only AK/SK mode can be used */
        if ctx.useAnonymousProfile([]string{config.ACCESS_KEY, config.SECRET_KEY}) {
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
        if nil != err {
                return nil, err
        }

        err = cliContext.setProfile()
        if nil != err {
                return nil, err
        }

        return cliContext, nil
}

func processServiceCommand(serviceCmd []string) {

        var inputParams []string

        err := checkServiceAndOperation(serviceCmd)
        if nil != err {
                fmt.Print(err)
                return
        }

        inputParams = getCommandParams(serviceCmd)
        err = checkInputParams(inputParams)
        if nil != err {
                fmt.Print(err)
                return
        }
        /* construct command */
        command, err := constructCommand(serviceCmd)
        if nil != err {
                fmt.Print(err)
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
        if nil != err {
                fmt.Println(err)
                command.help()
                return
        }

        command.execute(cliContext)
}

func preProcessCommand(commandStr []string) []string {

        /* move options to the back */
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

        /* 移除--debug选项 */
        for i := 0; i < len(commandStr); i++ {
                if "--debug" == commandStr[i] {
                        commandStr = append(commandStr[:i], commandStr[i+1:]...)
                        break
                }
        }

        return commandStr
}

func ProcessCommand(inputCmd []string) {

        command := preProcessCommand(inputCmd)
        if !PreCheckInput(command) {
                /* hcloud */
                if len(command) < 2 {
                        SystemHelp(false)
                } else {
                        SystemHelp(true)
                }
                return
        }

        product := command[1]
        if IsSingleSystemCommand(product) {
                processSingleSystemCommand(command)
        } else if IsMultiLevelSystemCommand(product) {
                processMultiLevelSystemCommand(command)
        } else {
                processServiceCommand(command)
        }
}
