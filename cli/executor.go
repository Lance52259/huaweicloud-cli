package cli

import (
	"../clitemplate"
	"../config"
	"../util"
	"bytes"
	"crypto/tls"
	"encoding/json"
	"fmt"
	"github.com/goinggo/mapstructure"
	"gopkg.in/yaml.v2"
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

const MAX_WAIT_LOOP = 60 // 5 * 60,  300 seconds, almost 5 minutes.

const (
	helpStr = "--help"
	OBS_SERVER = "obs"
	IAM_SERVER = "iam"
	CDN_SERVER = "cdn"
	REGION_ODINL = "br-iaas-odin1"

	PROJECT_ID     = "project_id"
	X_AUTH_TOKEN   = "X-Auth-Token"
	AUTHORIZATION  = "Authorization"
	DATE           = "Date"
)

var NormalGlobalService = []string{CDN_SERVER}

var SpecialGlobalService = []string{IAM_SERVER}

func getProductTemplate(fileName string) (*apiDefinition, error) {

	var apiDef apiDefinition
	var err error
	var serverData []byte
	if UseLocalMeta {
		serverData, err = ioutil.ReadFile(config.GetTemplateMetaPath() + fileName)
	} else {
		serverData, err = util.ReadTemplate(config.TemplateMeta + string(os.PathSeparator) + fileName)
	}
	if err != nil {
		return nil, err
	}

	if err := yaml.Unmarshal(serverData, &apiDef); err != nil {
		panic("Bad yaml: " + err.Error())
	}

	return &apiDef, nil
}

func getProductCustom(fileName string) (*apiDefinition, error) {

	var apiDef apiDefinition
	var err error
	var serverData []byte
	if UseLocalMeta {
		serverData, err = ioutil.ReadFile(config.GetCustomMetaPath() + fileName)
	} else {
		serverData, err = util.ReadTemplate(config.CustomMeta + string(os.PathSeparator) + fileName)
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
func checkParamsFormat(param string) bool {

	if helpStr == param {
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

/* 参数格式 --param */
func isParam(input string) bool {
	return strings.HasPrefix(input, config.ParamPrefix)
}

func isHelpParam(input string) bool {
	return "--help" == input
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
		paramMap["expires_at"] = token["expires_at"].(string)
	}

	return nil
}

/* 当前只有get token的命令，在执行完请求后需要额外处理 */
func iamSaveToken(response *http.Response, command *Command) {
	if response.Header[config.X_SUBJECT_TOKEN] != nil {
		paramMap := make(map[string]string)
		profileName := getItemValueByName(command.options, config.PROFILE)
		if profileName == config.NullString {
			profileName = command.profile.ProfileName
		}
		paramMap[config.PROFILE] = profileName
		paramMap[config.X_AUTH_TOKEN] = response.Header[config.X_SUBJECT_TOKEN][0]
		getTokenExpireTime(response, paramMap)

		if config.IsAkskEmpty(command.profile.AccessKeyId, command.profile.SecretAccessKey) {
			paramMap[config.MODE] = string(config.XAuthToken)
		}
		err := config.Set(paramMap, false)
		if nil != err {
			fmt.Println(err)
			return
		}

		if SYSTEM == command.commandType {
			fmt.Println("login successfully")
		}
	}
}

func checkServiceCommand(commandStr []string) (err error) {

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
	if isParam(operation) && helpStr != operation {
		return fmt.Errorf("please input operation name")
	}

	return nil
}

func processCustomInfo(command *Command) error {

	customDefFile := getDefFileName(command.service, command.operation)
	customInfo, err := getProductCustom(customDefFile)
	if nil == err {
		return replaceCustomInfo(customInfo, command)
	}

	/* 这里指的是没有定制元数据，因此不返错 */
	util.LogError(err.Error())
	return nil
}

func initIamOperation(command *Command) {

	if "CreateUserToken" == command.operation || "CreateAgencyToken" == command.operation {
		command.HandleAfterRequest = iamSaveToken
	}

	return
}

//func obsReadFile(command *Command, apiRequest *config.ApiRequest) {
//
//	/* get content type */
//	filename := "test.png"
//	suffix := filename[strings.LastIndex(filename, ".")+1:]
//	apiRequest.ContentType= config.ContentType[strings.ToLower(suffix)]
//
//	filePath, _ := os.Getwd()
//
//	/* read file */
//	jsonBytes, _ := ioutil.ReadFile(filePath + string(os.PathSeparator) + filename)
//	apiRequest.Body = jsonBytes
//}

func obsSaveFile(response *http.Response, command *Command) {

	bodyByte, err := ioutil.ReadAll(response.Body)
	if err != nil {
		panic("read response err")
	}

	/* get file path  */
	var filePath string
	filePath, _ = os.Getwd()
	_, objectName := getParamDetail(command.pathParams[0])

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

	return
}

/*
 do special operator according to service
*/
func initProductAction(command *Command) {

	service := command.service

	switch service {
	case IAM_SERVER:
		initIamOperation(command)
	case OBS_SERVER:
		initObsOperation(command)
	}
}

func constructCommand(commandStr []string) (command Command, err error) {

	if err := checkServiceCommand(commandStr); nil != err {
		return command, err
	}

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

	/* 有参数 */
	if len(commandStr) > 3 {
		command.paramSlice = commandStr[3:]
		for index := 0; index < len(command.paramSlice); index++ {
			if !checkParamsFormat(command.paramSlice[index]) {
				err = fmt.Errorf("param format err %s", command.paramSlice[index])
				return
			}
		}
	}

	/* custom service action */
	initProductAction(&command)

	/* get params lib from template */
	ParamsLib = getParamsLib(command.definition)

	/* process custom info */
	err = processCustomInfo(&command)
	if nil != err {
		return
	}

	return
}

func processSingleSystemCommand(singleCmd []string) {
	var command = singleCmd[1]

	if "version" == command {
		fmt.Print(config.GetVersion())
	} else if "update" == command {
		checkUpdate()
	} else if "__generate__" == command {
		clitemplate.Generate()
	} else if "history" == command {
		GetHistoryCommand(singleCmd)
	} else if "login" == command {
		login(singleCmd)
	} else {
		SystemHelp()
	}
}

func parseCliInputParam(commandStr []string) (paramMap map[string]string) {
	var paramSlice []string

	if len(commandStr) <= 3 {
		return nil
	}

	/* 有参数 */
	paramSlice = commandStr[3:]
	for index := 0; index < len(paramSlice); index++ {
		if ! checkParamsFormat(paramSlice[index]) {
			return nil
		}
	}

	paramMap = make(map[string]string)
	/* get param key and value */
	for index := 0; index < len(paramSlice); index++ {
		paramKey, paramValue := getParamDetail(paramSlice[index])
		paramMap[paramKey] = paramValue
	}

	return paramMap
}

func dealSetResult(isHelp bool, err error) {
	if !isHelp && nil == err {
		fmt.Print("set configuration profile successfully")
	}
}

func getParamMapAndCheck(command string, cmdStr []string) (paramMap map[string]string, err error) {

	if (config.INIT == command) || (config.SET == command) || (config.SHOW == command) || (config.DELETE == command) {
		paramMap = parseCliInputParam(cmdStr)
		if nil == paramMap {
			fmt.Println("cannot get valid param")
			config.OperationHelp(command)
			return nil, fmt.Errorf(command + " has no valid params")
		}
		return paramMap, config.CheckConfigureParam(paramMap, command)
	}

	return nil, nil
}

func doConfigureCmd(cmdStr []string) {

	if len(cmdStr) < 3 {
		config.CmdHelp()
		return
	}

	command := cmdStr[2]
	var paramMap map[string]string
	var err error

	if (config.INIT == command) && (len(cmdStr) <= 3) {
		config.InteractiveInitConfig()
		return
	}

	isHelp := IsHelp(cmdStr)
	if !isHelp {
		paramMap, err = getParamMapAndCheck(command, cmdStr)
		if nil != err {
			fmt.Println(err)
			fmt.Println()
			config.OperationHelp(command)
			util.LogError(err.Error())
			return
		}
	}

	switch command {
	case config.INIT:
		config.NormalInit(paramMap, isHelp)
	case config.SET:
		err := config.Set(paramMap, isHelp)
		dealSetResult(isHelp, err)
	case config.SHOW:
		config.Show(paramMap, isHelp)
	case config.LIST:
		config.List(isHelp)
	case config.DELETE:
		config.Delete(paramMap, isHelp)
	case helpStr:
		config.CmdHelp()
	default:
		fmt.Println("invalid cmd", command)
		config.CmdHelp()
	}

	return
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
func getParamsLib(serverDefinition *apiDefinition) []config.InnerParam {

	return serverDefinition.Params
}

/* 获取API的描述信息 */
func getDescriptions(serverDefinition map[string]interface{}) interface{} {

	var paramsLib interface{}
	for key, value := range serverDefinition {
		if clitemplate.DescriptionStr == key {
			paramsLib = value.(interface{})
		}
	}

	return paramsLib
}

func getRequiredParams() ([]config.InnerParam, error) {
	var requiredParams []config.InnerParam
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
	if (PROJECT_ID == param) || (X_AUTH_TOKEN == param) ||
		(AUTHORIZATION == param) || (DATE == param) {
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
			isMissRequire = false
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

func getOutputFormat(command *Command) string {

	var format = "raw"
	for index := 0; index < len(command.options); index++ {
		key, value := getParamDetail(command.options[index])
		if "output" == key {
			format = value
			return format
		}
	}

	if len(command.profile.OutputFormat) > 0 {
		format = command.profile.OutputFormat
	}

	return format
}

/*
获取API请求的模板body体， 部分API可能没有body体
*/
func getRequestTemplateBody(apiDefinition *apiDefinition) (map[string]interface{}, error) {

	var bodyStr string
	var templateBody = make(map[string]interface{})

	if nil != apiDefinition.Request.Body {
		bodyStr = apiDefinition.Request.Body.(string)
	}

	/* body is empty */
	if "" == bodyStr {
		//fmt.Println("request has no body")
		return nil, nil
	}

	var body = make(map[string]interface{})
	err := util.ConvertStrToMap(bodyStr, &body)
	templateBody["body"] = body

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
func transformParam(param string, paramsLib []config.InnerParam, optionsLib []string) (objParam string, paramPosition ParamPosition, err error) {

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
		currentPath, _ :=  os.Getwd()
		jsonInputFile = currentPath + string(os.PathSeparator) + InputFilePath
	}
	jsonInputMap, err := util.ReadJsonFile(jsonInputFile)
	if nil != err {
		return nil, err
	}

	return jsonInputMap, nil
}

func getInnerParamsAndOptions(command *Command) (err error) {

	if err := checkRequiredParam(command.paramSlice); nil != err {
		return err
	}

	/* parse params and options */
	for index := 0; index < len(command.paramSlice); index++ {
		item, paramPosition, err := transformParam(command.paramSlice[index], ParamsLib, OptionsLib)
		if nil != err {
			return err
		}

		switch paramPosition {
		case BODY:
			command.bodyParams = append(command.bodyParams, item)
		case OPTION:
			command.options = append(command.options, item)
		case PATH:
			command.pathParams = append(command.pathParams, item)
		case QUERY:
			command.queryParams = append(command.queryParams, item)
		case HEADER:
			command.headerParams = append(command.headerParams, item)
		case FORM_DATA:
			command.formData = append(command.formData, item)
		default:
			return fmt.Errorf("invalid positon %s", item)
		}
	}

	/* sort body params */
	sort.Strings(command.bodyParams)

	jsonInputMap, err := getInputJsonFile(command.paramSlice)
	if nil != err {
		return err
	}

	command.jsonInput = jsonInputMap

	return
}

func getCurrentProfile(command *Command) (config.Profile, error) {

	profileName := getItemValueByName(command.options, "profile")
	if len(profileName) > 0 {
		profile, err := config.GetProfile(profileName)
		if nil != err {
			return profile, err
		}

		config.SetCurrentProfile(profileName)
		return profile, nil
	}

	return config.GetDefaultProfile()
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

func IsStringValueValid(paramStruct *config.InnerParam, paramValue string) bool {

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

func IsIntegerValueValid(paramStruct *config.InnerParam, paramValue string) bool {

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

func IsArrayValueValid(paramStruct *config.InnerParam, paramValue []string) bool {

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

func checkAndSetParamValue(upItem map[string]interface{}, paramKey, paramValue string, innerParam config.InnerParam) error {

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
		fmt.Println("unknown param type")
		return fmt.Errorf("unknown param type %s, param : %s", innerParam.ParamType, paramKey)
	}

	return nil
}

/* set body value by input param */
func setParamValue(param string, bodyMap map[string]interface{}, innerParam config.InnerParam) (err error) {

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
		arrayIdx, _ := strconv.Atoi(keys[i])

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

func getInnerParam(param string) (config.InnerParam, error) {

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

	return config.InnerParam{}, fmt.Errorf("get param fialed")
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
		targetBody[key], err = buildBodyInner(bodyParams, value.(map[string]interface{}))
		if nil != err {
			return nil, err
		}
	}

	return targetBody, nil
}

func buildRequestBody(command *Command, apiRequest *config.ApiRequest) (err error) {

	requestBody, err := getRequestTemplateBody(command.definition)
	if nil != err {
		fmt.Println("get template body failed", command.service, command.operation)
		return err
	}

	if nil == requestBody {
		//fmt.Println("command has no body", command.product, command.operation)
		return
	}

	apiRequest.Bodymap, err = buildBody(command.bodyParams, requestBody)
	if nil != err {
		fmt.Println("build body failed", err)
		return
	}

	apiRequest.Body, err = util.ConvertMapToJsonStr(apiRequest.Bodymap["body"].(map[string]interface{}))
	if err != nil {
		fmt.Println("get body failed", err)
		return
	}

	/*
	fmt.Println("---------------------------debug info begin-----------------------------------")
	util.PrintPrettyJson(apiRequest.Body.(string))
	fmt.Println("---------------------------debug info end-----------------------------------")
	*/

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

func getRegion(command *Command) (string, error) {

	var region string

	/* find option */
	for index := 0; index < len(command.options); index++ {
		option := command.options[index]
		optionKey, optionValue := getParamDetail(option)
		if "region" == optionKey {
			region = optionValue
			break
		}
	}

	/* only support global endpoint */
	if isNormalGlobalService(command.service) {
		region = config.GlobalRegion
	}

	/* find profile */
	if 0 == len(region) {
		region = command.profile.Region
		if 0 == len(region) {
			/* support global endpoint */
			if isSpecialGlobalService(command.service) {
				region = config.GlobalRegion
			} else {
				return "", fmt.Errorf("please input valid region")
			}
		}
	}

	return region, nil
}

func buildHost(command *Command, apiRequest *config.ApiRequest) error {

	region, err := getRegion(command)
	if nil != err {
		return err
	}
	command.region = region

	endpoint, err := GetEndPoint(command.service, region)
	if nil != err {
		return err
	}

	if 0 == len(endpoint) {
		return fmt.Errorf("%s do not support the region %s", command.service, region)
	}

	if OBS_SERVER == command.service {
		bucket := getItemValueByName(command.headerParams, "Host")
		if len(bucket) > 0 {
			/* self defined host */
			if strings.HasSuffix(bucket, ".com") || strings.HasSuffix(bucket, ".cn") {
				apiRequest.Host = bucket
				return nil
			}

			apiRequest.Host = bucket + "."
		}
	}

	apiRequest.Host += endpoint

	return nil
}

/* build path filed */
func buildPath(command *Command, apiRequest *config.ApiRequest) error {

	/* nothing to do */
	if !strings.Contains(apiRequest.Path, "{{") {
		return nil
	}

	/* find path */
	var project string
	templateCtx := make(map[string]string, 10)
	for index := 0; index < len(command.pathParams); index++ {
		param := command.pathParams[index]
		paramKey, paramValue := getParamDetail(param)
		templateCtx[paramKey] = paramValue
	}

	/* find profile */
	if strings.Contains(apiRequest.Path, "{{project_id}}") && (0 == len(templateCtx[PROJECT_ID])) {
		project = command.profile.Project
		templateCtx[PROJECT_ID] = project
		if 0 == len(project) {
			return fmt.Errorf("invalid project")
		}
	}

	/* fill other filed */
	command.projectId = project
	if nil != command.jsonInput {
		apiRequest.Path = util.Render(apiRequest.Path, command.jsonInput["path"])
	} else {
		apiRequest.Path = util.Render(apiRequest.Path, templateCtx)
	}

	return nil
}

/* build query filed */
func buildQuery(command *Command, apiRequest *config.ApiRequest) {

	var queryStr string
	for index := 0; index < len(command.queryParams); index++ {
		param := command.queryParams[index]
		paramKey, paramValue := getParamDetail(param)
		queryStr += "&" + paramKey + "=" + paramValue
	}

	if 0 == len(queryStr) {
		//fmt.Println("query is empty")
		return
	}

	apiRequest.Query = "?" + queryStr[1:]
}

func buildFormData(command *Command, apiRequest *config.ApiRequest) (err error) {

	if 0 == len(command.formData) {
		return
	}

	formDataBuff :=&bytes.Buffer{}
	mpWriter := multipart.NewWriter(formDataBuff)

	for index := 0; index < len(command.formData); index++ {

		param := command.formData[index]
		paramKey, paramValue := getParamDetail(param)
		innerParam, err := getInnerParam(param)
		if nil != err {
			return err
		}

		if string(FILE) != innerParam.ParamType {
			_ = mpWriter.WriteField(paramKey, paramValue)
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
	apiRequest.ContentType = mpWriter.FormDataContentType()
	apiRequest.Body = formDataBuff

	return
}

func buildRequest(command *Command, apiRequest *config.ApiRequest) (err error) {

	/* build host */
	err = buildHost(command, apiRequest)
	if nil != err {
		return
	}

	/* build path */
	err = buildPath(command, apiRequest)
	if nil != err {
		return
	}

	/* build query */
	buildQuery(command, apiRequest)

	/* build body */
	err = buildRequestBody(command, apiRequest)
	if nil != err {
		return
	}

	/* build formData */
	err = buildFormData(command, apiRequest)
	if nil != err {
		return
	}

	/* set default scheme */
	apiRequest.Scheme = "https"

	/* build header */
	apiRequest.Headers = command.headerParams

	/* get auth mode */
	apiRequest.AuthMode = getAuthMode(command)

	return
}

func buildQueryByJsonInput(command *Command, apiRequest *config.ApiRequest) {

	var queryStr string
	queryInput := command.jsonInput["query"]
	if nil != queryInput {
		queryParam := queryInput.(map[string]interface{})
		for queryKey, queryValue := range queryParam {

			queryStr += "&" + queryKey + "=" + queryValue.(string)
		}
	}

	if 0 == len(queryStr) {
		//fmt.Println("query is empty")
		return
	}

	apiRequest.Query = "?" + queryStr[1:]
}

func buildRequestByJsonInput(command *Command, apiRequest *config.ApiRequest) (err error) {

	/* build host */
	err = buildHost(command, apiRequest)
	if nil != err {
		return
	}

	/* build path */
	err = buildPath(command, apiRequest)
	if nil != err {
		return
	}

	/* build query */
	buildQueryByJsonInput(command, apiRequest)


	if jsonBody, ok := command.jsonInput["body"].(map[string]interface{}); ok {
		apiRequest.Body, err = util.ConvertMapToJsonStr(jsonBody)
		if err != nil {
			fmt.Println("get body failed", err)
			return
		}
	}

    /* set default scheme */
	apiRequest.Scheme = "https"

	/* build header */
	apiRequest.Headers = command.headerParams

	/* get auth mode */
	apiRequest.AuthMode = getAuthMode(command)

	return
}

func getRequest(apiDefinition map[string]interface{}) (config.ApiRequest, error) {

	var originRequest config.ApiRequest
	for key, value := range apiDefinition {
		if "request" == key {
			if err := mapstructure.Decode(value, &originRequest); err != nil {
				fmt.Println(err)
				return originRequest, err
			}
		}
	}

	return originRequest, nil
}

func constructAPIRequest(command *Command) (config.ApiRequest, error) {

	var apiRequest config.ApiRequest
	var err error
	apiRequest = command.definition.Request

	if nil != command.jsonInput {
		err = buildRequestByJsonInput(command, &apiRequest)
	} else {
		err = buildRequest(command, &apiRequest)
	}

	return apiRequest, err
}

func constructUrl(scheme, host, path, query string) string {
	return scheme + "://" + host + path + query
}

func getAuthMode(command *Command) config.AuthMode {

	/* obs is special, only support ak/sk mode */
	if OBS_SERVER == command.service {
		return config.OBS_AKSK
	}

	/* input first */
	for index := 0; index < len(command.options); index++ {
		option := command.options[index]
		optionKey, optionValue := getParamDetail(option)
		if "mode" == optionKey {
			return config.AuthMode(optionValue)
		}
	}

	/* profile next */
	return command.profile.AuthMode
}

func getCredential(request *http.Request, authMode config.AuthMode) (err error) {

	currentProfile, err := config.GetCurrentProfile()
	if nil != err {
		return err
	}

	switch authMode {
	case config.XAuthToken:
		token := currentProfile.GetEncryptToken()
		if 0 == len(token) {
			return fmt.Errorf("invalid token")
		}

		if isTokenExpired(currentProfile.ExpiresAt) {
			return fmt.Errorf(config.GetCopyright() + "\nUnauthorized user, please login at first (hcloud iam login --username=<value> --password=<value> --domain=<value> --project-id=[value]).\n\n")
		}
		request.Header.Add("X-Auth-Token", token)
	case config.OBS_AKSK:
		err = util.GetCredentialOBSAKSK(request, currentProfile.GetEncryptAccessKeyId(), currentProfile.GetEncryptSecretAccessKey())
	case config.AKSK:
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

func restInvoke(preRequest *config.ApiRequest) (*http.Response, error) {

	url := constructUrl(preRequest.Scheme, preRequest.Host, preRequest.Path, preRequest.Query)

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

func isJobFinish(statusMap map[string]interface{}, waitOpera *waitDefinition) bool {

	for index := 0; index < len(waitOpera.Status); index++ {
		if statusMap["status"] == waitOpera.Status[index] {
			return false
		}
	}

	return true
}

func doWait(waitCtx *WaitContext) {

	// build request
	waitMap := make(map[string]string)
	waitMap["region"] = waitCtx.region
	waitMap["project_id"] = waitCtx.project
	waitMap["job_id"] = waitCtx.jobId
	waitCtx.waitRequest.Path = util.Render(waitCtx.waitOpera.Path, waitMap)
	waitCtx.waitRequest.Scheme = waitCtx.waitOpera.Scheme
	waitCtx.waitRequest.Method = waitCtx.waitOpera.Method

	var leftLoopCount = MAX_WAIT_LOOP
	for ; leftLoopCount > 0; leftLoopCount-- {
		/* wait 5s */
		time.Sleep(5 * time.Second)

		response, err := restInvoke(&waitCtx.waitRequest)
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

		if isJobFinish(bodyMap, waitCtx.waitOpera) {
			/* Restore the io.ReadCloser to its original state */
			response.Body = ioutil.NopCloser(bytes.NewBuffer(bodyBytes))
			waitCtx.response = response
			return
		}

		_ = response.Body.Close()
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

func doOutput(result string, response *http.Response, command *Command) {

	if !needPrintBody(command.service, command.operation) {
		result = ""
	}

	format := getOutputFormat(command)
	processOutput(result, format, command.definition)

	if nil != command.HandleAfterRequest {
		command.HandleAfterRequest(response, command)
	}
}

func processResponse(response *http.Response, command *Command) {

	bodyByte, err := ioutil.ReadAll(response.Body)
	if err != nil {
		panic("read response err")
	}

	defer func() {
		if nil != response {
			_ = response.Body.Close()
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
		doOutput(bodyStr, response, command)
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

func buildWaitContext(command *Command, response *http.Response) (*WaitContext, error) {

	waitCtx := new(WaitContext)
	waitCtx.region = command.region
	waitCtx.project = command.projectId

	bodyBytes, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return waitCtx, fmt.Errorf("Waiting for the %s to complete failed", command.operation)
	}

	var bodyMap = make(map[string]interface{})
	err = util.ConvertStrToMap(string(bodyBytes), &bodyMap)
	if nil != err {
		return waitCtx, fmt.Errorf("Waiting for the %s to complete failed", command.operation)
	}

	response.Body = ioutil.NopCloser(bytes.NewBuffer(bodyBytes))

	waitCtx.jobId = util.GetString(bodyMap, "job_id")

	return waitCtx, nil
}

func replaceParamAlias(customParams []config.InnerParam, paramName string, outParamMap *config.InnerParam) {
     for index := 0; index < len(customParams); index ++ {
		 paramMap := customParams[index]
		 if paramName == paramMap.ParamName {
			 outParamMap.Alias = paramMap.Alias
			 return
		 }
	 }
}

func replaceOutput(customInfo *apiDefinition, command *Command) {

	command.definition.Output = customInfo.Output
}

func replaceWait(customInfo *apiDefinition, command *Command) {

	command.definition.Wait = customInfo.Wait
}

func getCustomAlias(customParams []config.InnerParam) (str []string) {
	for index := 0; index < len(customParams); index++ {
		param := customParams[index]
		str = append(str, param.Alias)
	}
	return
}

func isAliasRepeat(customParams []config.InnerParam) bool {
	str := getCustomAlias(customParams)

	sort.Strings(str)
	for index := 0; index < len(customParams)-1; index++ {
		if str[index] == str[index+1] {
			return true
		}
	}

	return false
}

func replaceCustomInfo(customInfo *apiDefinition, command *Command) error {
	customParams := getParamsLib(customInfo)

	/* 判断别名是否有重复 */
	if isAliasRepeat(customParams) {
		errStr := "alias repeat"
		util.LogError(errStr)
		return fmt.Errorf(errStr)
	}

	for index := 0; index < len(ParamsLib); index++ {
		paramMap := &ParamsLib[index]
		replaceParamAlias(customParams, paramMap.ParamName, paramMap)
	}


	command.definition.Wait = customInfo.Wait
	command.definition.Output = customInfo.Output

	return nil
}

func processServiceCommand(serviceCmd []string) {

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

	/* parse params and options if has params  */
	err = getInnerParamsAndOptions(&command)
	if nil != err {
		fmt.Println(err)
		command.help()
		return
	}

	/* load current profile according to input */
	profile, err := getCurrentProfile(&command)
	if nil != err {
		fmt.Print(err)
		return
	}
	command.profile = &profile

	/* construct api request */
	apiRequest, err := constructAPIRequest(&command)
	if nil != err {
		fmt.Println(err)
		return
	}

	/* something need to do before invoke */
	if nil != command.HandleBeforeRequest {
		command.HandleBeforeRequest(&command, &apiRequest)
	}

	/* invoke restful api */
	response, err := restInvoke(&apiRequest)
	if err != nil {
		fmt.Println(err)
		return
	}

	/* check wait */
	waitOpera := command.definition.Wait
	if nil != waitOpera && isSuccess(response.StatusCode) {
		waitCtx, err := buildWaitContext(&command, response)
		if nil != err {
			fmt.Println(err, " please check the command status by job id")
			/* process response */
			processResponse(response, &command)
			return
		}

		waitCtx.waitOpera = waitOpera
		waitCtx.waitRequest.Host = apiRequest.Host
		doWait(waitCtx)
		if nil != waitCtx.response {
			_ = response.Body.Close()
			processResponse(waitCtx.response, &command)
			return
		}
	}

	/* process response */
	processResponse(response, &command)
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
