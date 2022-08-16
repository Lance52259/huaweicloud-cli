// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/devstar"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"strconv"
	"strings"
)

func constructCommand(command *model.Command, currentRegionValue *meta.UserParamValue, currentRegionKey string) error {
	command.CommandType = service
	var err error
	if err = isRegionValid(command, currentRegionValue.Value, currentRegionKey); err != nil {
		return err
	}
	if command.Definition, err = getApiDetails(command); err != nil {
		return err
	}
	// yaml不以region区分,则无法从中获取host,需要手动赋值来自于endpoints的command.host
	command.Definition.Request.Host = command.Host
	command.SetServiceCustomOperation()
	return nil
}

// 获取region参数；cli-region优先；region次之；没有region相关参数时获取cli-profile参数值，profile次之；都没有的时候读取当前profile的region值
// string返回值：cli-region标识其来自于命令行中的--cli-region；空字符串标识其来自于配置项；region标识其来自于命令行中的--region
func getRegionForYaml(ctx *model.Context) (*meta.UserParamValue, string, error) {
	params := ctx.InputParams
	regionKey, regionValue := config.GetReservedParamValueAndWarning(params, config.Region, ctx.Command.IsAutoComplete)
	if (regionKey == config.RegionWithCli && regionValue.Value != util.NullString) ||
		(regionKey == config.RegionWithCli && regionValue.Value == util.NullString && !ctx.Command.IsAutoComplete) {
		// 命令中有cli-region时,直接返回cli-region的值,并返回region参数的key(cli-region),方便校验region时的错误提示
		err := ctx.ParseCustomParamValue(regionValue, regionKey)
		return regionValue, regionKey, err
	}
	if regionKey == config.Region {
		if ctx.Command.IsAutoComplete || ctx.Command.IsHelp {
			// 自动补全时,无cli-region参数的情况下,直接返回当前接口中的region值
			err := ctx.ParseCustomParamValue(regionValue, regionKey)
			return regionValue, regionKey, err
		}
		regionConflictApi, customizeBodyApi := model.IsSpecialServiceApi(ctx.Command.Service, ctx.Command.Operation)
		if !regionConflictApi {
			regionValue.ParamType = meta.SysAndApiTypeParam
			// 非特殊接口不需要询问用户参数位置归属,直接返回region的值,并返回region参数的key(region),方便校验region时的错误提示
			err := ctx.ParseCustomParamValue(regionValue, regionKey)
			return regionValue, regionKey, err
		}
		systemParam, both, err := model.IsInCustomizeBody(config.Region, regionValue.Value, customizeBodyApi)
		if err != nil {
			return regionValue, regionKey, err
		}
		if systemParam {
			// 特殊接口,经用户确认将region作为系统参数,则返回当前region值及标识值0,同时标识当前region参数是系统参数,避免transformParam()时再次询问用户
			regionValue.ParamType = meta.SystemTypeParam
			err := ctx.ParseCustomParamValue(regionValue, regionKey)
			return regionValue, regionKey, err
		}
		if both {
			regionValue.ParamType = meta.SysAndApiTypeParam
			// 特殊接口,经用户确认将region同时作为系统参数和接口参数,则返回当前region,并返回region参数的key(region),方便校验region时的错误提示
			err := ctx.ParseCustomParamValue(regionValue, regionKey)
			return regionValue, regionKey, err
		}
		regionValue.ParamType = meta.ApiTypeParam
	}
	// 参数中没有cli-region & region,或特殊接口时region经用户确认为接口参数,则需要从profile里获取region信息,并返回region参数的key(空字符串）,方便校验region时的错误提示
	err := ctx.Command.SetApiCustomProfile(params, config.Region)
	if err != nil {
		if ctx.Command.IsHelp {
			return &meta.UserParamValue{}, regionKey, nil
		}
		return &meta.UserParamValue{}, regionKey, util.UseTagError(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIP))
	}
	return &meta.UserParamValue{Value: ctx.Command.Conf.CustomProfile.Region, IsEncrypt: false, IsCustom: false, HasParsed: true}, regionKey, nil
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

func setObjectParamValue(paramKey string, paramValue *meta.UserParamValue, upItem map[string]interface{}) {
	var paramMap interface{}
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
		return 0, util.CliTagError(util.GetMessageWithOneParam(util.MSG_META_PARAM_NOT_ARRAY_ERROR, param))
	}
	arrayLen := len(itemSlice)
	arrayIdx, err := getAndCheckArrayIdx(param, keys[idx])
	if err != nil {
		return 0, err
	}

	if arrayIdx <= arrayLen {
		// array has been build
		*previousItem = itemSlice
		*item = itemSlice[arrayIdx-1]
	} else {
		if (arrayIdx - arrayLen) > 1 {
			// 如果当前索引与已有的数组长度差异大于1，说明入参不连续，索引位出现跳跃式增长，不允许
			return 0, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_NOCONTINUOUS_ERROR, param))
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
			return 0, util.CliTagError(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR))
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
		return util.CliTagError(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR))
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
				return util.CliTagError(util.GetMessageWithTwoParam(util.MSG_GET_OBJ_BY_META_FAILED_ERROR, strings.TrimPrefix(paramKey, "body."), strings.TrimPrefix(strings.TrimSuffix(objName, util.Separator), "body.")))
			}
			// 然后将对应的自定义名字设置上
			upItem.(map[string]interface{})[keys[i]] = item
		}
	}
	if err := checkAndSetParamValue(&upItem, index, getKeyFromKeys(keys, splitParamKey), paramValue, innerParam); err != nil {
		return util.UseTagError(err)
	}
	return nil
}

func getInnerParam(paramKey string, paramLib []meta.InnerParam) (meta.InnerParam, error) {
	for _, innerParam := range paramLib {
		if paramMach, _ := model.CheckIsParamObject(innerParam.ParamName, paramKey); paramMach {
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
		paramKey, _ = model.GetParamDetail(param)
		innerParam, err := getInnerParam(paramKey, paramLib)
		if err != nil {
			return nil, util.UseTagError(err)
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

func restInvoke(preRequest, debugPreRequest *meta.CLIRequest, profile *config.Profile, write io.Writer) (*http.Response, error) {
	host := preRequest.Endpoint
	debugHost := debugPreRequest.Endpoint
	if host == util.NullString {
		host = preRequest.Host
	}
	if debugHost == util.NullString {
		debugHost = debugPreRequest.Host
	}
	url := model.ConstructUrl(preRequest.Scheme, host, preRequest.Path, preRequest.Query)
	debugUrl := model.ConstructUrl(preRequest.Scheme, debugHost, debugPreRequest.Path, debugPreRequest.Query)
	body, err := formatRequestData(preRequest.Body)
	if err != nil {
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, err.Error()))
	}

	request, err := http.NewRequest(strings.ToUpper(preRequest.Method), url, body)
	if err != nil {
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, err.Error()))
	}

	buildCookieParams(preRequest.Cookie, request)
	if !getContentTypeParam(preRequest.Headers) {
		if len(preRequest.ContentType) == 0 {
			request.Header.Add(util.HeaderContentType, model.TagApplicationJson)
		} else {
			request.Header.Add(util.HeaderContentType, preRequest.ContentType)
		}
	}
	for itemKey, itemValue := range preRequest.Headers {
		request.Header.Add(itemKey, valueForDryRun(itemValue))
	}
	if preRequest.XApiExplorerAuth {
		err = model.GetCredential(request, profile, preRequest.AuthMode, debugPreRequest.Host)
		if err != nil {
			return nil, err
		}
	}
	if isDryRun() {
		buildRequestWhenDryRun(request, preRequest, debugUrl, write)
		return nil, nil
	}
	util.CliLogInfoAndDebug("URL: " + debugUrl)
	response, err := model.SendRequest(request, profile.RetryCount)
	if err != nil {
		return nil, util.OpenApiTagError(err)
	}
	return response, nil

}

func isServerError(statusCode int) bool {
	return statusCode >= 500 && statusCode < 600
}

func notNeedPrintBody(service, operation string) bool {
	splits := strings.Split(operation, util.RefSeparator)
	return strings.EqualFold(model.ObsServer, service) && strings.EqualFold("GetObject", splits[0])
}

func getContentType(response *http.Response) string {
	if len(response.Header["Content-Type"]) > 0 {
		return response.Header["Content-Type"][0]
	}
	return util.NullString
}

func processResponse(response *http.Response, cliContext *model.Context) {
	if response == nil {
		util.Errorln(util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, "response is null")))
		return
	}
	bodyByte, err := ioutil.ReadAll(response.Body)
	if err != nil {
		util.Errorln(util.CliTagError(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, err.Error())))
		return
	}
	defer response.Body.Close()
	// 把response的body内容重新写入，供后续读取
	response.Body = ioutil.NopCloser(bytes.NewBuffer(bodyByte))
	bodyStr := string(bodyByte)
	contentType := getContentType(response)
	util.CLIDebug(fmt.Sprintf("API response status code is %v.", response.StatusCode))
	util.RecordRequestId(response, true)
	if strings.Contains(contentType, xmlContentType) {
		if bodyStr, err = util.ConvertXMLtoJson(bodyStr); err != nil {
			util.Errorln(util.CliTagError(util.GetMessageWithTwoParam(util.MSG_JSON_OR_XML_PARSE_FAIL_PRINT_ERROR, tagXml, err.Error())))
			fmt.Println(bodyStr)
			return
		}
	} else if util.IsFileContentType(contentType) {
		if err := util.HandleFileResponse(response); err != nil {
			util.Errorln(err)
		}
		return
	}
	if util.IsSuccess(response.StatusCode) {
		doOutput(bodyStr, response, cliContext)
		return
	}
	if isServerError(response.StatusCode) || strings.Contains(contentType, htmlContentType) {
		util.Errorln(util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_RESPONSE_FAILED_AND_STATUS_CODE_TIPS, strconv.Itoa(response.StatusCode))))
		return
	}
	if bodyStr == util.NullString {
		return
	}
	if contentType == util.NullString {
		util.CliLogErrorAndPrintln(bodyStr)
	} else {
		result, errorCenterLink := util.GetPrettyJson(cliContext.Command.Output, bodyStr, cliContext.Command.Service)
		util.CliLogErrorAndPrintln(result)
		if errorCenterLink != util.NullString {
			util.Warnln(errorCenterLink)
		}
	}
}

func processServiceCommand(ctx *model.Context) {
	// 入参中移除某些参数(--dryrun)
	removeSystemParam(ctx.InputParams, util.ParamDryRun)
	// 校验入参中的timeout参数是否合法,并根据入参给timeout赋值
	if err := model.CheckTimeoutParams(ctx); err != nil {
		util.Errorln(err)
		return
	}
	// 获取region的值
	regionValue, regionKey, getRegionErr := getRegionForYaml(ctx)

	if getRegionErr == nil && !config.IsInternational() {
		// 通过入参构造临时profile赋值给command对象的customProfile属性用于获取元数据
		buildTempProfile(ctx, regionValue)
	}
	originOperation := ctx.Command.Operation
	if !checkServiceAndOperation(ctx) {
		return
	}

	if getRegionErr != nil {
		util.Errorln(getRegionErr)
		return
	}
	if err := constructCommand(ctx.Command, regionValue, regionKey); err != nil {
		util.Errorln(err)
		return
	}

	if ctx.Command.IsHelp {
		help(ctx.Command, ctx.Write)
		return
	}
	// 校验必填参数
	if err := checkRequiredParam(ctx); err != nil {
		util.Errorln(err)
		// 根据用户命令行中传入的接口名中是否有版本号，判断提示中是否添加版本信息
		if len(ctx.Command.Operation) >= len(originOperation) {
			fmt.Println()
			util.Warnln(util.GetMessageWithThreeParam(util.MSG_API_HELP_TIP, util.CliShortName, ctx.Command.Service,
				ctx.Command.Operation[:len(originOperation)]))
		}
		return
	}

	if err := BuildCLIContext(ctx, regionValue); err != nil {
		util.Errorln(err)
		return
	}
	execute(ctx, regionValue)
}

func buildTempProfile(context *model.Context, regionValue *meta.UserParamValue) {
	if context.Command.Conf.Offline == util.TrueStr && !meta.IsAnyFileExistInDir(meta.RootPath, meta.OfflineMetaRepo) {
		return
	}
	// 备份customProfile值
	backProfile := context.Command.Conf.CustomProfile
	tempDebugMode := util.DebugMode
	tempWarnMode := util.WarnMode
	util.DebugMode = false
	util.WarnMode = false
	defer func() {
		util.DebugMode = tempDebugMode
		util.WarnMode = tempWarnMode
		context.Command.Conf.CustomProfile = backProfile
	}()
	authContext := model.InitializeMiddleContext(context.Command.Conf, &config.Profile{Region: regionValue.Value})
	if err := buildCtxParam(context, authContext); err != nil {
		return
	}
	// 使用未经校验的参数构造profile用于apie（全局服务）接口调用，此处赋值为true
	config.IsGlobalService = true
	err := buildTempProfileByParams(authContext, regionValue)
	if err != nil || authContext.Command.Profile == nil || authContext.Command.Profile.IsValid() != nil {
		return
	}
	// 是否跳过认证需要用到command.customProfile，此处赋值skip参数
	if config.AnyTargetParamExist(allAuthentication, authContext.AuthParams) {
		skipSecureVerifyValue := util.FalseStr
		_, profileValue := config.GetReservedParamValue(authContext.Options, config.ProfileField)
		err = config.GetProfile(authContext.Command.Conf, profileValue.Value)
		if err == nil {
			skipSecureVerifyValue = authContext.Command.Conf.CustomProfile.SkipSecureVerify
		} else {
			if meta.IsBetaEnv() {
				skipSecureVerifyValue = util.TrueStr
			}
		}
		authContext.Command.Profile.SkipSecureVerify = skipSecureVerifyValue
	}
	context.Command.Profile = authContext.Command.Profile
}

func interactiveCommand(offline string, write io.Writer) {
	if offline == util.TrueStr && !meta.IsAnyFileExistInDir(meta.RootPath, meta.OfflineMetaRepo) {
		util.Warnln(util.GetMessage(util.MSG_META_ORIGIN_FILE_NOT_EXIST_TIP))
		if err := model.DoDownload(); err != nil {
			util.Warnln(err)
		}
	}
	util.InteractiveMode = true
	execPrompt(write)
}

func ProcessCommand(ctx *model.Context, inputCmd []string) {
	// 把非参数字段移动到参数前，并校验参数是否重复
	if err := preProcessCommand(inputCmd); err != nil {
		util.Errorln(err)
		return
	}

	ctx.Write = os.Stdout
	// 判断是否进入交互式模式
	if util.IsElemInSliceIgnoreCase(util.ParamInteractive, inputCmd) {
		interactiveCommand(ctx.Command.Conf.Offline, ctx.Write)
		return
	}

	// 根据入参构造command对象，并将入参转为map类型
	userParams, err := buildInputParamMapAndCommand(ctx.Command, inputCmd)
	if err != nil {
		util.Errorln(err)
		return
	}

	// 移除某些参数(--debug,-y,--help)
	removeSystemParam(userParams, util.ParamDebug, model.Yes, model.ParamHelp)
	ctx.InputParams = userParams
	// 构建ClientSkipSecureVerify便于后续处理
	if needSkipParam(ctx.Command) {
		if err = model.BuildSkipSecureVerify(ctx.Command, ctx.InputParams); err != nil {
			util.Errorln(err)
			return
		}
	}
	// 提示用户更新工具
	promptUpdate()
	if ctx.Command.Service == util.NullString {
		if !ctx.Command.IsHelp && len(userParams) > 0 {
			util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, model.BuildInvalidParamMess(userParams))))
		} else {
			SystemHelp(ctx)
		}
		return
	}

	if strings.ToLower(ctx.Command.Service) == model.InitializeOperate {
		// 若是国际化环境,不提示initializr命令
		if config.IsInternational() {
			util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, model.InitializeOperate)))
		} else {
			devstar.ProcessInitializrCommand(inputCmd, ctx.Write)
		}
		return
	}

	if operationFunc, ok := cmdOperations[strings.ToLower(ctx.Command.Service)]; ok {
		ctx.Command.Service = strings.ToLower(ctx.Command.Service)
		util.SetCliLoggerFormat(ctx.Command.Service, util.NullString)
		operationFunc(ctx)
		return
	}
	processServiceCommand(ctx)
}

func needSkipParam(command *model.Command) bool {
	notNeedSkipParamOperateList := []string{model.ConfigureOperate, model.VersionOperate, model.AutoCompleteOperate, model.LogOperate}
	if util.IsElemInSliceIgnoreCase(command.Service, notNeedSkipParamOperateList) {
		return false
	}
	// meta download且非help命令的时候，需要处理跳过证书验证逻辑
	return !strings.EqualFold(command.Service, model.MetaOperate) || (!command.IsHelp && strings.EqualFold(command.Operation, config.DownloadOperation))
}

// 根据入参构造command
func buildCommand(command *model.Command, inputCmd []string) []string {
	if len(inputCmd) <= 1 {
		return []string{}
	}
	if model.IsParam(inputCmd[1]) || model.IsNoValueParam(inputCmd[1]) {
		return inputCmd[1:]
	}
	command.Service = inputCmd[1]
	if len(inputCmd) > 2 {
		if model.IsParam(inputCmd[2]) || model.IsNoValueParam(inputCmd[2]) {
			return inputCmd[2:]
		}
		command.Operation = inputCmd[2]
		if len(inputCmd) > 3 {
			return inputCmd[3:]
		}
	}
	return []string{}
}

// 根据入参构建command对象，并将入参转为map类型
func buildInputParamMapAndCommand(command *model.Command, inputCmd []string) (meta.UserParams, error) {
	params := buildCommand(command, inputCmd)
	userParams, err := parseInputParamToUserParams(command, params)
	return userParams, err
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
