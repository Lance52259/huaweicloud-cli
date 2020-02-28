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
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

func getProductTemplate(fileName string) (*meta.ApiDefinition, error) {

	var apiDef meta.ApiDefinition
	var err error
	var serverData []byte
	if meta.UseLocalMeta {
		serverData, err = ioutil.ReadFile(meta.GetTemplateMetaPath() + fileName)
	} else {
		serverData, err = util.ReadTemplate(meta.TemplateMeta + string(os.PathSeparator) + fileName)
	}
	if err != nil {
		return nil, err
	}

	if err := yaml.Unmarshal(serverData, &apiDef); err != nil {
		panic("Bad yaml: " + err.Error())
	}

	return &apiDef, nil
}

func getProductCustom(fileName string) (*meta.ApiDefinition, error) {

	var apiDef meta.ApiDefinition
	var err error
	var serverData []byte
	if meta.UseLocalMeta {
		serverData, err = ioutil.ReadFile(meta.GetCustomMetaPath() + fileName)
	} else {
		serverData, err = util.ReadTemplate(meta.CustomMeta + string(os.PathSeparator) + fileName)
	}
	if err != nil {
		return nil, err
	}

	if err := yaml.Unmarshal(serverData, &apiDef); err != nil {
		panic("Bad yaml: " + err.Error())
	}

	return &apiDef, nil
}

func transformProductFormat(input string) string {
	var output string
	items := strings.Split(input, "-")
	for index := 0; index < len(items); index++ {
		item := items[index]
		output += strings.Title(item)
	}

	return output
}

func getDefFileName(product, operation string) (fileName string) {

	//fileName = product + string(os.PathSeparator) + transformProductFormat(operation) + ".yaml"
	fileName = product + string(os.PathSeparator) + operation + ".yaml"
	return fileName
}

/*
--region=cn-north-1
--region=
--region
region
--=cn-north-1
--  =

*/
func checkParamFormat(param string) bool {

	if isNoValueParam(param) {
		return true
	}

	if strings.HasPrefix(param, config.ParamPrefix) {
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
			return fmt.Errorf("bad format %s, correct farmat is --param=value", params[index])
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
	return "--help" == input || "--debug" == input
}

/*
   check command input params or not
*/
func isCommandInputParams(input []string) bool {

	product := input[1]
	if IsSingleSystemCommand(product) && (len(input) > 2) {
		return true
	}

	if len(input) > 3 {
		return true
	}

	return false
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

	if strings.HasPrefix(param, config.ParamPrefix) {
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

func getTokenExpireTime (response *http.Response, paramMap map[string]string) error {

	body, err := ioutil.ReadAll(response.Body)
	if nil != err {
		return err
	}

	var bodyMap = make(map[string]interface{})
	if err = json.Unmarshal(body, &bodyMap); nil != err {
		return err
	}

	if token, ok := bodyMap["token"].(map[string]interface{}); ok {
		if expireTime, isExist := token["expires_at"].(string); isExist {
			paramMap["expires_at"] = expireTime
		}
	}

	return nil
}

/* 当前只有get token的命令，在执行完请求后需要额外处理 */
func iamSaveToken(response *http.Response, cliContext *Context) {
	if response.Header[config.X_SUBJECT_TOKEN] != nil {
		paramMap := make(map[string]string)
		profileName := getItemValueByName(cliContext.options, config.PROFILE)
		if profileName == config.NullString {
			profileName = cliContext.profile.ProfileName
		}
		paramMap[config.PROFILE] = profileName
		paramMap[config.X_AUTH_TOKEN] = response.Header[config.X_SUBJECT_TOKEN][0]
		err := getTokenExpireTime(response, paramMap)
		if nil != err {
			fmt.Println(err)
			return
		}

		if cliContext.profile.IsAKSKValid() {
			paramMap[config.MODE] = string(meta.XAuthToken)
		}

		err = config.Set(paramMap)
		if nil != err {
			fmt.Println(err)
			return
		}

		if SYSTEM == cliContext.command.commandType {
			fmt.Println("login successfully")
		}
	}
}

func checkServiceCommand(commandStr []string) error {

	service := commandStr[1]
	if isParam(service) {
		return fmt.Errorf("please input service name")
	}

	services := getAllService()
	isValidService := false
	for index := 0; index < len(services); index++ {
		if service == services[index] {
			isValidService = true
			break
		}
	}

	if !isValidService {
		return fmt.Errorf("service is invalid")
	}

	/* hcloud service */
	if 2 == len(commandStr) {

		helpCmd := &Command{
			service: service,
		}

		helpCmd.help()
		return fmt.Errorf("")
	}

	operation := commandStr[2]
	if isParam(operation) && !isHelpParam(operation) {
		return fmt.Errorf("please input operation name")
	}

	return nil
}

func initIamOperation(command *Command) {

	if "CreateUserToken" == command.operation || "CreateAgencyToken" == command.operation {
		command.HandleAfterRequest = iamSaveToken
	}

}

//func obsReadFile(command *Command, cliRequest *config.CLIRequest) {
//
//	/* get content type */
//	filename := "test.png"
//	suffix := filename[strings.LastIndex(filename, ".")+1:]
//	cliRequest.ContentType= config.ContentType[strings.ToLower(suffix)]
//
//	filePath, _ := os.Getwd()
//
//	/* read file */
//	jsonBytes, _ := ioutil.ReadFile(filePath + string(os.PathSeparator) + filename)
//	cliRequest.Body = jsonBytes
//}

func obsSaveFile(response *http.Response, cliContext *Context) {

	bodyByte, err := ioutil.ReadAll(response.Body)
	if err != nil {
		panic("read response err")
	}

	/* get file path  */
	var filePath string
	filePath, err = os.Getwd()
	if nil != err {
		panic("save file error")
	}
	_, objectName := getParamDetail(cliContext.pathParams[0])

	/* save file */
	err = ioutil.WriteFile(filePath + string(os.PathSeparator) + objectName, bodyByte, 0600)
	if nil != err {
		panic("save file error")
	}
}

func initObsOperation(command *Command) {

	if "GetObject" == command.operation {
		command.HandleAfterRequest = obsSaveFile
	} else if "PutObject" == command.operation {
		//command.HandleBeforeRequest = obsReadFile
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
		if command.definition, err = getProductTemplate(command.defFile); nil != err {
			AssociationService(command.service, command.operation)
			/* 这个错误打印不抛出 */
			err = fmt.Errorf("")
			return
		}
	}

	/* custom service action */
	command.setServiceCustomOperation()

	/* get params lib from template */
	ParamsLib = getParamsLib(command.definition)

	/* process custom info */
	err = command.processCustomInfo()
	if nil != err {
		return
	}

	return
}

func processSingleSystemCommand(singleCmd []string) {
	var command = singleCmd[1]

	if "version" == command {
		fmt.Println(config.GetVersion())
	} else if "update" == command {
		checkUpdate(singleCmd)
	} else if "history" == command {
		GetHistoryCommand(singleCmd)
	} else if "login" == command {
		login(singleCmd)
	} else {
		SystemHelp()
	}
}

func parseCliInputParam(commandStr []string) (paramMap map[string]string, err error) {
	var paramSlice []string

	if len(commandStr) <= 3 {
		return nil, nil
	}

	/* 有参数 */
	paramSlice = commandStr[3:]
	err = checkParamsFormat(paramSlice)
	if nil != err {
		return
	}

	paramMap = make(map[string]string)
	/* get param key and value */
	for index := 0; index < len(paramSlice); index++ {
		paramKey, paramValue := getParamDetail(paramSlice[index])
		paramMap[paramKey] = paramValue
	}

	return paramMap, nil
}

func processSetResult(err error) {
	if nil == err {
		fmt.Print("set configuration profile successfully")
	}
}

func isConfigureOperation(command string) bool {
	configureOperation := config.ConfigureCmd
	for index := 0; index < len(configureOperation); index++ {
		if configureOperation[index] == command {
			return true
		}
	}

	return false
}

func getParamMapAndCheck(operation string, cmdStr []string) (map[string]string, error) {
	paramMap, err := parseCliInputParam(cmdStr)
	if nil != err {
		return nil, err
	}

	return paramMap, config.CheckConfigureParam(paramMap, operation)
}

func checkConfigureInput(multiLevelCmd []string) error {
	if len(multiLevelCmd) < 3 {
		return fmt.Errorf("operation must input")
	}

	operation := multiLevelCmd[2]
	isValidOperation := isConfigureOperation(operation)
	if !isValidOperation {
		return fmt.Errorf(operation + " is not a valid configure operation")
	}

	return nil

}

func doConfigureCmd(multiLevelCmd []string) {
	err := checkConfigureInput(multiLevelCmd)
	if nil != err {
		fmt.Println(err)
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
	case config.SHOW:
		config.Show(paramMap)
	case config.LIST:
		config.List(paramMap)
	case config.DELETE:
		config.Delete(paramMap)
	default:
		fmt.Println("invalid operation", operation)
		config.ConfigureHelp()
	}
}

func processMultiLevelSystemCommand(multiLevelCmd []string) {
	command := multiLevelCmd[1]
	if "configure" == command {
		doConfigureCmd(multiLevelCmd)
	} else {
		fmt.Print("unknown cmd ", command)
		SystemHelp()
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
	if (PROJECT_ID == strings.ToLower(param)) || (X_AUTH_TOKEN == strings.ToLower(param)) ||
		(AUTHORIZATION == strings.ToLower(param)) || (DATE == strings.ToLower(param)) || (CONTENT_TYPE == strings.ToLower(param)) {
		return true
	}

	return false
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
			if aliasParamKey == requireParam.Alias {
				isMissRequire = false
				break
			}
		}

		if isMissRequire {
			return fmt.Errorf("require %s", requireParam.Alias)
		}
	}

	return nil
}

func getOutputFormat(cliContext *Context) string {

	var format = "raw"
	for index := 0; index < len(cliContext.options); index++ {
		key, value := getParamDetail(cliContext.options[index])
		if "output" == key {
			format = value
			return format
		}
	}

	if len(cliContext.profile.OutputFormat) > 0 {
		format = cliContext.profile.OutputFormat
	}

	return format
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

	if bodyStr, ok := apiDefinition.Request.Body.(string);ok {

		if "" == bodyStr {
			return nil, nil
		}

		var body = make(map[string]interface{})
		err = util.ConvertStrToMap(bodyStr, &body)
		if nil == err {
			templateBody["body"] = body
	    }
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
			dstString += config.Separator + "N"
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
		dstString = templateString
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
		if "N" == templateKeys[index] {
			Ncounts++
			if len(digits) < Ncounts {
				fmt.Println("param mismatch", srcString, templateString)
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
func transformParam(param string, paramsLib []meta.InnerParam, optionsLib []string) (objParam string, paramPosition ParamPosition, err error) {

	/* get param key and value */
	paramKey, paramValue := getParamDetail(param)

	/* get alias template name */
	aliasParamKey := replaceDigits(paramKey)

	/* get param */
	for index := 0; index < len(paramsLib); index++ {

		innerParam := paramsLib[index]
		if aliasParamKey == innerParam.Alias {
			tmpParamKey := resumeDigits(paramKey, innerParam.ParamName)
			objParam = config.ParamPrefix + tmpParamKey + "=" + paramValue

			return objParam, ParamPosition(innerParam.Position), nil
		}
	}

	/* get options */
	for index := 0; index < len(optionsLib); index++ {
		if paramKey == optionsLib[index] {
			return param, OPTION, nil
		}
	}

	err = fmt.Errorf("invalid param %s", param)
	//help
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
		currentPath, err :=  os.Getwd()
		if nil != err {
			panic("get json path failed")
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

		config.SetCurrentProfile(profileName)
		return profile, nil
	}

	return config.LoadCurrentProfile()
}

func getObjectParamValue(srcValue string) map[string]string {
	var valueMap = make(map[string]string)

	items := strings.Split(srcValue, ",")
	for index := 0; index < len(items); index++ {
		item := items[index]
		idx := strings.Index(item, ":")
		if (idx > 1) && (idx < len(item)-1) {
			itemKey := item[0:idx]
			itemValue := item[idx+1:]
			valueMap[itemKey] = itemValue
		} else {
			fmt.Println("param err")
		}
	}

	return valueMap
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
			fmt.Println("param len invalid", paramStruct.MinLength, paramStruct.MaxLength)
			return false
		}

		return true
	}

	return false
}

func IsIntegerValueValid(paramStruct *meta.InnerParam, paramValue string) bool {

	value, err := strconv.Atoi(paramValue)
	if nil != err {
		fmt.Println("integer param value invalid", paramValue)
		return false
	}

	if value < 0 {
		return false
	}

	if 0 == paramStruct.Minimum || 0 == paramStruct.Maximum {
		return true
	}

	if float64(value) < paramStruct.Minimum || float64(value) > paramStruct.Maximum {
		fmt.Println("param value out of range. min: ", paramStruct.Minimum, "max: ", paramStruct.Maximum)
		return false
	}

	return true
}

func IsArrayValueValid(paramStruct *meta.InnerParam, paramValue []string) bool {

	if 0 == paramStruct.MinItems || 0 == paramStruct.MaxItems {
		return true
	}

	itemLen := len(paramValue)
	if float64(itemLen) < paramStruct.MinItems || float64(itemLen) > paramStruct.MaxItems {
		fmt.Println("array param len out of range min: ", paramStruct.MinItems, "max: ", paramStruct.MaxItems)
		return false
	}

	return false
}

func checkAndSetParamValue(upItem map[string]interface{}, paramKey, paramValue string, innerParam meta.InnerParam) error {

	switch innerParam.ParamType {
	case string(STRING), string(FILE):
		if !IsStringValueValid(&innerParam, paramValue) {
			return fmt.Errorf("invalid string value, paramKey %s param value %s", paramKey, paramValue)
		}

		upItem[paramKey] = paramValue
	case string(INTEGER):
		if !IsIntegerValueValid(&innerParam, paramValue) {
			return fmt.Errorf("invalid integer value, paramKey %s param value %s", paramKey, paramValue)
		}

		upItem[paramKey] = paramValue
	case string(BOOLEAN):
		if "true" != paramValue && "false" != paramValue {
			return fmt.Errorf("invalid bool value, paramKey %s param value %s", paramKey, paramValue)
		}

		upItem[paramKey] = paramValue
	case string(ARRAY):
		values := strings.Split(paramValue, ",")
		if !IsArrayValueValid(&innerParam, values) {
			return fmt.Errorf("invalid array value, paramKey %s param value %s", paramKey, values)
		}

		upItem[paramKey] = values
	case string(OBJECT):
		upItem[paramKey] = getObjectParamValue(paramValue)
	default:
		return fmt.Errorf("unknown param type %s, param : %s", innerParam.ParamType, paramKey)
	}

	return nil
}

/* set body value by input param */
func setParamValue(param string, bodyMap map[string]interface{}, innerParam meta.InnerParam) (err error) {

	var item, upItem interface{}
	paramKey, paramValue := getParamDetail(param)
	keys := strings.Split(paramKey, config.Separator)
	item = bodyMap
	upItem = bodyMap
	for i := 0; i < len(keys); i++ {
		/* normal item */
		if !util.IsDigits(keys[i]) {
			upItem = item
			item = item.(map[string]interface{})[keys[i]]
			if nil == item {
				return fmt.Errorf("invalid param %s", param)
			}
			continue
		}

		/* encounter digit means current item is array */
		itemSlice, ok := item.([]interface{})
		if !ok {
			return fmt.Errorf("param %s is not array", param)
		}
		arrayLen := len(itemSlice)
		arrayIdx, err := strconv.Atoi(keys[i])
		if nil != err {
			return fmt.Errorf("param %s format error ", param)
		}

		if arrayIdx <= arrayLen {
			/* array has been build */
			item = itemSlice[arrayIdx-1]
		} else {
			if (arrayIdx - arrayLen) > 1 {
				/* can not skip index */
				return fmt.Errorf("param index is not continuous %s", param)
			}

			/* build new array */
			var newItem = util.DeepCopyObjItems(itemSlice[0])
			itemSlice = append(itemSlice, newItem)
			upItem.(map[string]interface{})[keys[i-1 ]] = itemSlice
			item = itemSlice[arrayIdx-1]
		}
	}

	return checkAndSetParamValue(upItem.(map[string]interface{}), keys[len(keys)-1], paramValue, innerParam)
}

func getInnerParam(param string) (meta.InnerParam, error) {

	/* get param key and value */
	paramKey, _ := getParamDetail(param)

	/* get inner template param name */
	paramName := replaceDigits(paramKey)

	/* get paramType */
	for index := 0; index < len(ParamsLib); index++ {

		innerParam := ParamsLib[index]
		if paramName == innerParam.ParamName {
			return innerParam, nil
		}
	}

	return meta.InnerParam{}, fmt.Errorf("get param fialed")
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

func buildBody(bodyParams []string, bodyTemplate map[string]interface{}) (map[string]interface{}, error) {

	targetBody := make(map[string]interface{}, 1)
	var err error
	for key, value := range bodyTemplate {
		if valueMap, ok := value.(map[string]interface{});ok {
			targetBody[key], err = buildBodyInner(bodyParams, valueMap)
			if nil != err {
				return nil, err
			}
		}
	}

	return targetBody, nil
}

func buildRequestBody(cliContext *Context, cliRequest *meta.CLIRequest) (err error) {

	if nil != cliContext.jsonInput {
		if jsonBody, ok := cliContext.jsonInput["body"].(map[string]interface{}); ok {
			cliRequest.Body, err = util.ConvertMapToJsonStr(jsonBody)
			if err != nil {
				return fmt.Errorf("parse json input failed, check your file")
			}
		}

		return
	}

	requestBody, err := getRequestTemplateBody(cliContext.command.definition)
	if nil != err {
		return fmt.Errorf("parse body template failed")
	}

	if nil == requestBody {
		return
	}

	cliRequest.Bodymap, err = buildBody(cliContext.bodyParams, requestBody)
	if nil != err {
		return err
	}

	cliRequest.Body, err = util.ConvertMapToJsonStr(cliRequest.Bodymap["body"].(map[string]interface{}))
	if err != nil {
		return fmt.Errorf("parse body str failed")
	}

	if util.IsDebug() {
		fmt.Println("---------------------------debug info begin-----------------------------------")
		util.PrintPrettyJson(cliRequest.Body.(string))
		fmt.Println("---------------------------debug info end-----------------------------------")
	}

	return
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

func getRegion(cliContext *Context) (string, error) {

	var region string

	/* find option */
	for index := 0; index < len(cliContext.options); index++ {
		option := cliContext.options[index]
		optionKey, optionValue := getParamDetail(option)
		if "region" == optionKey {
			region = optionValue
			break
		}
	}

	/* only support global endpoint */
	if isNormalGlobalService(cliContext.command.service) {
		region = meta.GlobalRegion
	}

	/* find profile */
	if 0 == len(region) {
		region = cliContext.profile.Region
		if 0 == len(region) {
			/* support global endpoint */
			if isSpecialGlobalService(cliContext.command.service) {
				region = meta.GlobalRegion
			} else {
				return "", fmt.Errorf("please input valid region")
			}
		}
	}

	return region, nil
}

func buildHost(cliContext *Context, cliRequest *meta.CLIRequest) error {

	region, err := getRegion(cliContext)
	if nil != err {
		return err
	}
	cliContext.region = region

	endpoint, err := meta.GetEndPoint(cliContext.command.service, region)
	if nil != err {
		return err
	}

	if 0 == len(endpoint) {
		return fmt.Errorf("%s do not support the region %s", cliContext.command.service, region)
	}

	if OBS_SERVER == cliContext.command.service {
		bucket := getItemValueByName(cliContext.headerParams, "Host")
		if len(bucket) > 0 {
			/* self defined host */
			if util.IsSelfDefHost(bucket) {
				cliRequest.Host = bucket
				return nil
			}

			cliRequest.Host = bucket + "."
		}
	}

	cliRequest.Host += endpoint
	util.CLIDebug("endpoint: " + endpoint)

	return nil
}

/* build path filed */
func buildPath(cliContext *Context, cliRequest *meta.CLIRequest) error {

	/* nothing to do */
	if !strings.Contains(cliRequest.Path, "{{") {
		return nil
	}

	/* find path */
	var project string
	templateCtx := make(map[string]string, 10)
	for index := 0; index < len(cliContext.pathParams); index++ {
		param := cliContext.pathParams[index]
		paramKey, paramValue := getParamDetail(param)
		templateCtx[paramKey] = paramValue
	}

	/* find profile */
	if strings.Contains(cliRequest.Path, "{{project_id}}") && (0 == len(templateCtx[PROJECT_ID])) {
		project = cliContext.profile.Project
		templateCtx[PROJECT_ID] = project
		if 0 == len(project) {
			return fmt.Errorf("invalid project")
		}
	}

	/* fill other filed */
	cliContext.projectId = project
	if nil != cliContext.jsonInput {
		cliRequest.Path = util.Render(cliRequest.Path, cliContext.jsonInput["path"])
	} else {
		cliRequest.Path = util.Render(cliRequest.Path, templateCtx)
	}

	return nil
}

/* build query filed */
func buildQuery(cliContext *Context, cliRequest *meta.CLIRequest) {

	var queryStr string
	if nil != cliContext.jsonInput {
		queryInput := cliContext.jsonInput["query"]
		if queryParam, ok := queryInput.(map[string]interface{}); ok {
			for queryKey, queryValue := range queryParam {
				queryStr += "&" + queryKey + "=" + queryValue.(string)
			}
		}
	} else {
		for index := 0; index < len(cliContext.queryParams); index++ {
			param := cliContext.queryParams[index]
			paramKey, paramValue := getParamDetail(param)
			queryStr += "&" + paramKey + "=" + paramValue
		}
	}

	if 0 == len(queryStr) {
		//fmt.Println("query is empty")
		return
	}

	cliRequest.Query = "?" + queryStr[1:]
}

func buildFormData(cliContext *Context, cliRequest *meta.CLIRequest) (err error) {

	if 0 == len(cliContext.formData) {
		return
	}

	formDataBuff :=&bytes.Buffer{}
	mpWriter := multipart.NewWriter(formDataBuff)

	for index := 0; index < len(cliContext.formData); index++ {

		param := cliContext.formData[index]
		paramKey, paramValue := getParamDetail(param)
		innerParam, err := getInnerParam(param)
		if nil != err {
			return err
		}

		if string(FILE) != innerParam.ParamType {
			err = mpWriter.WriteField(paramKey, paramValue)
			if nil != err {
				return err
			}
			continue
		}

		formFile, formFileErr := mpWriter.CreateFormFile(paramKey, paramValue)
		if nil != formFileErr {
			return formFileErr
		}

		file, fileErr := os.Open(paramValue)
		if nil != fileErr {
			return fileErr
		}

		_, fileCopyErr := io.Copy(formFile, file)
		if nil != fileCopyErr {
			return fileCopyErr
		}
		_ = file.Close()
	}

	//Close writer
	_ = mpWriter.Close()
	cliRequest.ContentType = mpWriter.FormDataContentType()
	cliRequest.Body = formDataBuff

	return
}

func getRequestHeader(cliContext *Context, cliRequest *meta.CLIRequest) {

	if nil != cliContext.jsonInput {
		headerInput := cliContext.jsonInput["header"]
		if headerParam, ok := headerInput.(map[string]interface{}); ok {
			for headerKey, headerValue := range headerParam {
				//transformParam
				cliRequest.Headers = append(cliRequest.Headers, config.ParamPrefix + headerKey + "=" + headerValue.(string))
			}
		}
	} else {
		cliRequest.Headers = cliContext.headerParams
	}
}

func buildRequest(cliContext *Context, cliRequest *meta.CLIRequest) (err error) {

	err = buildHost(cliContext, cliRequest)
	if nil != err {
		return
	}

	err = buildPath(cliContext, cliRequest)
	if nil != err {
		return
	}

	buildQuery(cliContext, cliRequest)

	err = buildRequestBody(cliContext, cliRequest)
	if nil != err {
		return
	}

	err = buildFormData(cliContext, cliRequest)
	if nil != err {
		return
	}

	getRequestHeader(cliContext, cliRequest)

	cliRequest.Scheme = "https"

	cliRequest.AuthMode = getAuthMode(cliContext)

	return
}

func constructCLIRequest(cliContext *Context) (meta.CLIRequest, error) {

	var cliRequest meta.CLIRequest
	var err error
	cliRequest = cliContext.command.definition.Request

	err = buildRequest(cliContext, &cliRequest)

	return cliRequest, err
}

func constructUrl(scheme, host, path, query string) string {
	return scheme + "://" + host + path + query
}

func getAuthMode(cliContext *Context) meta.AuthMode {

	/* obs is special, only support ak/sk mode */
	if OBS_SERVER == cliContext.command.service {
		return meta.OBS_AKSK
	}

	/* input first */
	for index := 0; index < len(cliContext.options); index++ {
		option := cliContext.options[index]
		optionKey, optionValue := getParamDetail(option)
		if "mode" == optionKey {
			return meta.AuthMode(optionValue)
		}
	}

	/* profile next */
	return cliContext.profile.AuthMode
}

func getCredential(request *http.Request, authMode meta.AuthMode) (err error) {

	currentProfile, err := config.GetCurrentProfile()
	if nil != err {
		return err
	}

	switch authMode {
	case meta.XAuthToken:
		token := currentProfile.GetEncryptToken()
		if 0 == len(token) {
			return fmt.Errorf("invalid token")
		}

		if isTokenExpired(currentProfile.ExpiresAt) {
			return fmt.Errorf(config.GetCopyright() + "\nUnauthorized user, please login at first (hcloud iam login --username=<value> --password=<value> --domain=<value> --project-id=[value]).\n\n")
		}
		request.Header.Add("X-Auth-Token", token)
	case meta.OBS_AKSK:
		err = util.GetCredentialOBSAKSK(request, currentProfile.GetEncryptAccessKeyId(), currentProfile.GetEncryptSecretAccessKey(), currentProfile.GetEncryptStsToken())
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

func sendRequest(url string, request *http.Request) (*http.Response, error) {
	client := http.DefaultClient
	if strings.Contains(url, REGION_ODINL) {
		client = &http.Client{
			Transport: &http.Transport{
				TLSClientConfig: &tls.Config{InsecureSkipVerify: true},
			},
		}
	}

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

	request.Header.Add("User-Agent", fmt.Sprintf("HCloud/1.0 ( %s, %s )", runtime.GOOS, runtime.GOARCH))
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

	response, err := sendRequest(url, request)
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

func doWait(waitCtx *meta.WaitContext) {

	// build request
	waitMap := make(map[string]string)
	waitMap["region"] = waitCtx.Region
	waitMap["project_id"] = waitCtx.Project
	waitMap["job_id"] = waitCtx.JobId
	waitCtx.WaitRequest.Path = util.Render(waitCtx.WaitOpera.Path, waitMap)
	waitCtx.WaitRequest.Scheme = waitCtx.WaitOpera.Scheme
	waitCtx.WaitRequest.Method = waitCtx.WaitOpera.Method

	var leftLoopCount = MAX_WAIT_LOOP
	for ; leftLoopCount > 0; leftLoopCount-- {
		/* wait 5s */
		time.Sleep(5 * time.Second)

		response, err := restInvoke(&waitCtx.WaitRequest)
		if err != nil {
			fmt.Println(err)
			break
		}

		if !isSuccess(response.StatusCode) {
			log.Println(response.Status)
			break
		}

		bodyBytes, err := ioutil.ReadAll(response.Body)
		if err != nil {
			break
		}

		var bodyMap = make(map[string]interface{})
		err = util.ConvertStrToMap(string(bodyBytes), &bodyMap)
		if nil != err {
			fmt.Println(err)
			break
		}

		if isJobFinish(bodyMap, waitCtx.WaitOpera) {
			/* Restore the io.ReadCloser to its original state */
			response.Body = ioutil.NopCloser(bytes.NewBuffer(bodyBytes))
			waitCtx.Response = response
			return
		}

		err = response.Body.Close()
		if nil != err {
			fmt.Println(err)
		}
	}

	if leftLoopCount > 0 {
		fmt.Println("wait command complete timeout")
	}

	fmt.Println("please check the command status by job id")
}

func needPrintBody(product, operation string) bool {

	if OBS_SERVER == product && "GetObject" == operation {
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
		panic("read response err")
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
	} else {
		if "text/html" == contentType {
			fmt.Println(response.Status)
		} else {
			util.PrintPrettyJson(bodyStr)
		}
	}

	/* 保存操作 记录 */
	_ = util.RecordCommand(os.Args, commandResult)
}

func buildWaitContext(cliContext *Context, response *http.Response) (*meta.WaitContext, error) {

	waitCtx := new(meta.WaitContext)
	waitCtx.Region = cliContext.region
	waitCtx.Project = cliContext.projectId

	bodyBytes, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return waitCtx, fmt.Errorf("waiting for the %s to complete failed", cliContext.command.operation)
	}

	var bodyMap = make(map[string]interface{})
	err = util.ConvertStrToMap(string(bodyBytes), &bodyMap)
	if nil != err {
		return waitCtx, fmt.Errorf("waiting for the %s to complete failed", cliContext.command.operation)
	}

	response.Body = ioutil.NopCloser(bytes.NewBuffer(bodyBytes))

	waitCtx.JobId = util.GetString(bodyMap, "job_id")

	return waitCtx, nil
}

func replaceParamAlias(customParams []meta.InnerParam, paramName string, outParamMap *meta.InnerParam) {
     for index := 0; index < len(customParams); index ++ {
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
			return fmt.Errorf("duplicate param alias %s", paramAlias[index])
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
	for index := 0; index < len(inputParams) - 1; index++ {
		paramKeyCur, _ := getParamDetail(inputParams[index])
		paramKeyPost, _ := getParamDetail(inputParams[index + 1])
		if paramKeyCur == paramKeyPost {
			return fmt.Errorf("duplicate param %s", paramKeyCur)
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

	if err := hasDuplicateParam(inputParams); nil != err{
		return err
	}

	return nil
}

func processServiceCommand(serviceCmd []string) {

	var inputParams []string

	err := checkServiceCommand(serviceCmd)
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

	cliContext := &Context{
		command: &command,
	}

	err = cliContext.transformInputParams(inputParams)
	if nil != err {
		fmt.Println(err)
		command.help()
		return
	}

	/* load current profile according to input */
	profile, err := getCurrentProfile(cliContext.options)
	if nil != err {
		fmt.Print(err)
		return
	}

	err = profile.IsValid()
	if nil != err {
		fmt.Println(err)
		return
	}

	cliContext.profile = &profile
	command.execute(cliContext)
}

func preProcessCommand(commandStr []string) {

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
}

func ProcessCommand(commandStr []string) {

	preProcessCommand(commandStr)
	product := commandStr[1]

	if IsSingleSystemCommand(product) {
		processSingleSystemCommand(commandStr)
	} else if IsMultiLevelSystemCommand(product) {
		processMultiLevelSystemCommand(commandStr)
	} else {
		processServiceCommand(commandStr)
	}
}
