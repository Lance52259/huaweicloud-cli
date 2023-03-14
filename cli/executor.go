// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"huaweicloud.com/obs/obs-util/src/obsutil"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
	"io"
	"io/ioutil"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

func constructCommand(command *model.Command, currentRegionValue *meta.InputParam, currentRegionKey string) error {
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
func getRegionForYaml(ctx *model.Context) (*meta.InputParam, string, error) {
	params := ctx.InputParams
	regionKey, regionValue := config.GetReservedParamValueAndWarning(params, config.Region)
	if (regionKey == config.RegionWithCli && regionValue.Value != util.NullString) ||
		(regionKey == config.RegionWithCli && regionValue.Value == util.NullString && !ctx.Command.IsAutoComplete) {
		// 命令中有cli-region时,直接返回cli-region的值,并返回region的paramKey(cli-region),方便校验region时的错误提示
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
			regionValue.ParamPosition = meta.SysAndApiPosParam
			// 非特殊接口则不询问用户参数位置归属,直接返回region的值,并返回region的paramKey(region),方便校验region时的错误提示
			err := ctx.ParseCustomParamValue(regionValue, regionKey)
			return regionValue, regionKey, err
		}
		if err := model.IsInCustomizeBody(regionValue, config.Region, customizeBodyApi); err != nil {
			return regionValue, regionKey, err
		}
		if regionValue.ParamPosition == meta.SystemPosParam || regionValue.ParamPosition == meta.SysAndApiPosParam {
			// 特殊接口,经用户确认将region同时作为系统参数 或 系统参数和接口参数,则返回当前region,并返回region的paramKey(region/cli-region),避免transformParam()时再次询问用户,方便校验region时的错误提示
			err := ctx.ParseCustomParamValue(regionValue, regionKey)
			return regionValue, regionKey, err
		}
	}
	// 参数中没有cli-region & region,或特殊接口时region经用户确认为接口参数,则需要从profile里获取region信息,并返回region的paramKey(空字符串）,方便校验region时的错误提示
	err := ctx.Command.SetApiCustomProfile(params, config.Region)
	if err != nil {
		if ctx.Command.IsHelp {
			return &meta.InputParam{}, regionKey, nil
		}
		return &meta.InputParam{}, regionKey, util.UseTagError(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIP))
	}
	return &meta.InputParam{Value: ctx.Command.Conf.CustomProfile.Region, IsEncrypt: false, IsCustom: false, HasParsed: true}, regionKey, nil
}

func transformMap(mapInterface map[interface{}]interface{}) map[string]interface{} {
	if mapInterface == nil {
		return nil
	}

	mapString := make(map[string]interface{})
	for paramKey, paramValue := range mapInterface {
		strKey := fmt.Sprintf("%v", paramKey)
		if next, ok := paramValue.(map[interface{}]interface{}); ok {
			paramValue = transformMap(next)
			mapString[strKey] = paramValue
			continue
		}
		next, ok := paramValue.([]interface{})
		if !ok {
			mapString[strKey] = paramValue
			continue
		}
		tmpValue := make([]interface{}, 1)
		paramValue = tmpValue
		for nextIndex, nextValue := range next {
			if nextMap, ok := nextValue.(map[interface{}]interface{}); ok {
				tmpValue[nextIndex] = transformMap(nextMap)
			}
		}
		mapString[strKey] = paramValue
	}

	return mapString
}

// 获取API请求的模板body体，部分API可能没有body体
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

func getInnerParam(paramLib []meta.InnerParam, paramKey string) (meta.InnerParam, error) {
	for _, innerParam := range paramLib {
		if model.IsTotalMatch(model.GetMatchType(innerParam, paramKey)) {
			return innerParam, nil
		}
	}
	return meta.InnerParam{}, errors.New(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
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
	if simplifyValue, ok := value.(simplifyValue); ok {
		return simplifyValue.transformedValue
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
		if preRequest.ContentType == util.NullString {
			request.Header.Add(util.HeaderContentType, model.TagApplicationJson)
		} else {
			request.Header.Add(util.HeaderContentType, preRequest.ContentType)
		}
	}
	for itemKey, itemValue := range preRequest.Headers {
		request.Header.Add(itemKey, valueForDryRun(itemValue))
	}
	if preRequest.XApiExplorerAuth {
		err = model.GetCred(request, profile, preRequest.AuthMode, debugPreRequest.Host)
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

func getContentType(response *http.Response) string {
	if len(response.Header["Content-Type"]) > 0 {
		return response.Header["Content-Type"][0]
	}
	return util.NullString
}

func processResponse(response *http.Response, cliCtx *model.Context) {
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
		doOutput(bodyStr, response, cliCtx)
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
		util.CliLogErrorAndPrintln(cliCtx.Write, bodyStr)
	} else {
		processFailedRespBodyAndErrInfo(cliCtx, bodyStr)
	}
}

// 把参数中的中文unicode编码转为中文显示,对结果进行JMESPath过滤,同时根据返回的errorCode构造提示信息
func processFailedRespBodyAndErrInfo(cliCtx *model.Context, originBody string) {
	result, err := util.GetOutputStr(cliCtx.Command.Output, originBody)
	if err != nil {
		util.Warnln(err.Error())
	}
	util.CliLogErrorAndPrintln(cliCtx.Write, result)
	errCode, _ := util.GetErrInfo(originBody)
	if errCode != util.NullString {
		warnSolutionsFromErrCenter(errCode, cliCtx.Command.Service)
	}
}

// 从error center获取解决方案并向用户提示
func warnSolutionsFromErrCenter(errCode, serviceName string) {
	if errCode == util.NullString {
		if serviceName != util.NullString {
			util.Warnln(util.GetMessageWithTwoParam(util.MSG_ERROR_CENTER_LINK_WITH_NO_CODE_TIPS, errorCenterNoteUrl, serviceName))
		}
		return
	}
	reqQuery := fmt.Sprintf("?keyword=%s", model.EscapeQueryParam(errCode))
	if serviceName != util.NullString && (errCodeBelongsToCurrentService(errCode, serviceName) || errCodeHasNoService(errCode)) {
		reqQuery += fmt.Sprintf("&product=%s", model.EscapeQueryParam(serviceName))
	}
	es, err := getSolutionsFromErrCenter(reqQuery, serviceName)
	if err != nil {
		util.Warnln(util.GetMessageWithTwoParam(util.MSG_ERROR_CENTER_LINK_WITH_CODE_TIPS, errorCenterNoteUrl, reqQuery))
		return
	}
	if len(es.filedSolutions) == 0 {
		if es.originSolutionsLen > 0 {
			// 有解决方案,但与不属于当前服务时,提示当前错误码的错误中心链接
			util.Warnln(util.GetMessageWithTwoParam(util.MSG_ERROR_CENTER_LINK_WITH_CODE_TIPS, errorCenterNoteUrl, reqQuery))
		} else {
			// 获取不到解决方案时,只提示当前服务的错误中心链接
			util.Warnln(util.GetMessageWithTwoParam(util.MSG_ERROR_CENTER_LINK_WITH_NO_CODE_TIPS, errorCenterNoteUrl, serviceName))
		}
		return
	}
	// 获取error solution相关信息时，不展示期间的debug信息
	util.DebugMode = false
	tableLines, err := util.GetTableLines(getOutputInfoForErrorSolution(), es.filedSolutions)
	if err != nil {
		util.Warnln(util.GetMessageWithTwoParam(util.MSG_ERROR_CENTER_LINK_WITH_CODE_TIPS, errorCenterNoteUrl, reqQuery))
		return
	}
	util.Warnln(util.GetMessage(util.MSG_REQUEST_DIAGNOSIS_TIP))
	util.Warnln(tableLines)
}

// 创建用于表格化输出error solution的结构体
func getOutputInfoForErrorSolution() *util.OutputInfo {
	productName := util.GetMessage(util.MSG_ERROR_CENTER_TABLE_PRODUCT_NAME_TIPS)
	code := util.GetMessage(util.MSG_ERROR_CENTER_TABLE_ERROR_CODE_TIPS)
	msg := util.GetMessage(util.MSG_ERROR_CENTER_TABLE_ERROR_MESSAGE_TIPS)
	desc := util.GetMessage(util.MSG_ERROR_CENTER_TABLE_ERROR_DESCRIPTION_TIPS)
	action := util.GetMessage(util.MSG_ERROR_CENTER_TABLE_ERROR_ACTION_TIPS)
	return &util.OutputInfo{
		OutputFormat:     util.TableFormat,
		FilterExpression: "[].{\"" + productName + "\":product_short_name,\"" + code + "\":error_code,\"" + msg + "\":error_message,\"" + desc + "\":error_description,\"" + action + "\":error_solution}",
		Fields:           []string{util.TableNum, productName, code, msg, desc, action},
	}
}

// 调用error center获取解决方案列表
func getSolutionsFromErrCenter(reqQuery, serviceName string) (*errorSolutions, error) {
	es := &errorSolutions{originSolutionsLen: 0, filedSolutions: make([]interface{}, 0)}
	request, err := http.NewRequest(util.GetMethod, errCenterSolUrl+reqQuery+"&offset=0&limit=10", bytes.NewBuffer([]byte(util.NullString)))
	if err != nil {
		return es, err
	}
	response, err := model.SendSimpleRequest(request, config.TimeoutMap[config.ReadTimeout], config.TimeoutMap[config.ConnectTimeout])
	if err != nil {
		return es, err
	}
	respBodyBytes, err := util.GetResponseBody(response, false)
	if err != nil {
		return es, err
	}
	var bodyValue interface{}
	if err := json.Unmarshal(respBodyBytes, &bodyValue); err != nil {
		return es, err
	}
	getErrorListsFromErrCenter(es, bodyValue, serviceName)
	return es, nil
}

// 从error center的返回体中获取解决方案列表: 只取与当前服务名一致的解决方案
func getErrorListsFromErrCenter(es *errorSolutions, bodyValue interface{}, serviceName string) {
	solMap, ok := bodyValue.(map[string]interface{})
	if !ok {
		util.CliLogError("Failed to obtain solutions from Error Center. Cause: Response body is not a map.")
		return
	}
	errListValue, ok := solMap["error_list"]
	if !ok {
		util.CliLogError("Failed to obtain solutions from Error Center. Cause: Response body does not contain 'error_list' field.")
		return
	}
	errSolutions, ok := errListValue.([]interface{})
	if !ok || len(errSolutions) == 0 {
		util.CliLogError("Failed to obtain solutions from Error Center. Cause: No solutions in response body.")
		return
	}
	var solutionMap map[string]interface{}
	var prodName interface{}
	var prodStr string
	es.originSolutionsLen = len(errSolutions)
	for _, solution := range errSolutions {
		solutionMap, ok = solution.(map[string]interface{})
		if !ok {
			continue
		}
		prodName, ok = solutionMap["product_short_name"]
		if !ok {
			continue
		}
		prodStr, ok = prodName.(string)
		if !ok {
			continue
		}
		if strings.EqualFold(prodStr, serviceName) {
			es.filedSolutions = append(es.filedSolutions, solution)
		}
	}
}

// 从名称上判断当前error code是否归属于当前服务
func errCodeBelongsToCurrentService(errCode, serviceName string) bool {
	return len(serviceName) <= len(errCode) && strings.EqualFold(serviceName, errCode[:len(serviceName)])
}

// 如果error code不包含“.”,则其未声明自己所属的服务
func errCodeHasNoService(errCode string) bool {
	return !strings.Contains(errCode, util.Separator)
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

	if getRegionErr == nil && util.IsElemInSlice(util.Station, util.NeedReportStation) {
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
		printHelpInfo(ctx.Command, ctx.Write)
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

func buildTempProfile(ctx *model.Context, regionValue *meta.InputParam) {
	if ctx.Command.Conf != nil && ctx.Command.Conf.Configuration.Offline == util.TrueStr && !meta.IsAnyFileExistInDir(meta.RootPath, meta.OfflineMetaRepo) {
		return
	}
	// 备份customProfile值
	backProfile := ctx.Command.Conf.CustomProfile
	tempDebugMode := util.DebugMode
	tempWarnMode := util.WarnMode
	util.DebugMode = false
	util.WarnMode = false
	defer func() {
		util.DebugMode = tempDebugMode
		util.WarnMode = tempWarnMode
		ctx.Command.Conf.CustomProfile = backProfile
	}()
	certCtx := model.InitializeMiddleContext(ctx.Command.Conf, &config.Profile{Region: regionValue.Value})
	if err := buildCtxParam(ctx, certCtx); err != nil {
		return
	}
	// 使用未经校验的参数构造profile用于apie（全局服务）接口调用，此处赋值为true
	config.IsGlobalService = true
	err := buildTempProfileByParams(certCtx, regionValue)
	if err != nil || certCtx.Command.Profile == nil || certCtx.Command.Profile.IsValid() != nil {
		return
	}
	// 是否跳过需要用到command.customProfile，此处赋值跳过SSL/TLS校验相关参数
	if config.AnyTargetParamExist(allAuthentication, certCtx.AuthParams) {
		ssvValue := util.FalseStr
		err = certCtx.Command.SetCustomProfile(certCtx.Options)
		if err == nil {
			ssvValue = certCtx.Command.Conf.CustomProfile.SkipSecureVerify
		} else {
			if util.IsBetaEnvironment() {
				ssvValue = util.TrueStr
			}
		}
		certCtx.Command.Profile.SkipSecureVerify = ssvValue
	}
	ctx.Command.Profile = certCtx.Command.Profile
}

func interactiveCommand(write io.Writer) {
	util.InteractiveMode = true
	execPrompt(write)
}

func ProcessCommand(ctx *model.Context, inputCmd []string) {
	// 处理obs组合命令
	if len(inputCmd) >= 2 && strings.EqualFold(inputCmd[1], model.ObsOperate) {
		handleObsCommand(inputCmd)
		return
	}

	// 校验参数是否重复
	if err := hasDuplicateParam(inputCmd); err != nil {
		util.Errorln(err)
		return
	}

	ctx.Write = os.Stdout
	// 判断是否进入交互式模式
	if util.IsElemInSliceIgnoreCase(util.ParamInteractive, inputCmd) {
		interactiveCommand(ctx.Write)
		return
	}

	// 根据入参构造command对象，并将入参转为map类型
	inputParams, err := buildInputParamMapAndCommand(ctx.Command, inputCmd)
	if err != nil {
		util.Errorln(err)
		return
	}

	// 移除某些参数(--debug,-y,--help)
	removeSystemParam(inputParams, util.ParamDebug, model.Yes, model.ParamHelp)
	ctx.InputParams = inputParams
	// 构建ClientSkpSecureVerify便于后续处理
	if needSkpParam(ctx.Command) {
		if err = model.BuildSkpSecureVerify(ctx.Command, ctx.InputParams); err != nil {
			util.Errorln(err)
			return
		}
	}
	// 提示用户更新工具
	promptUpdate()
	if ctx.Command.Service == util.NullString {
		if !ctx.Command.IsHelp && len(inputParams) > 0 {
			util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, model.BuildInvalidParamMess(inputParams))))
		} else {
			SystemHelp(ctx)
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

func promptUpdate() {
	if !util.InteractiveMode && config.IsAlreadyTimeOut() {
		tempReadTimeout := config.TimeoutMap[config.ReadTimeout]
		tempConnectTimeout := config.TimeoutMap[config.ConnectTimeout]
		config.TimeoutMap[config.ReadTimeout] = time.Second
		config.TimeoutMap[config.ConnectTimeout] = 500 * time.Millisecond
		if latestVersion, err := system.GetLatestVersion(); err == nil {
			if !strings.EqualFold(util.CliVersion, latestVersion) {
				util.Warnln(util.GetMessageWithThreeParam(util.MSG_CAN_UPDATE_TIP, util.CliShortName, util.CliName, latestVersion))
			}
			config.SaveTimeRecord()
		}
		config.TimeoutMap[config.ReadTimeout] = tempReadTimeout
		config.TimeoutMap[config.ConnectTimeout] = tempConnectTimeout
	}
}

func handleObsCommand(inputCmd []string) {
	// 校验此环境是否支持OBS命令,目前仅中国站、国际站、G42支持OBS命令,所有环境的交互模式下均不支持OBS命令
	if util.IsElemInSlice(util.Station, util.SupportObsStation) {
		if util.InteractiveMode {
			util.Warnln(util.GetMessage(util.MSG_INTER_COMMAND_CAN_NOT_EXECUTE_IN_INTER_MODE_ERROR))
		} else {
			// 不支持obs update命令
			if len(inputCmd) > 2 && inputCmd[2] == model.UpdateOperate {
				util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, model.UpdateOperate)))
			} else {
				obsutil.Run(inputCmd[2:])
			}
		}
	} else {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_SERVICE_INVALID_ERROR, model.ObsOperate)))
	}
}

func needSkpParam(command *model.Command) bool {
	notNeedSkpParamOperateList := []string{model.ConfigureOperate, model.VersionOperate, model.AutoCompleteOperate, model.LogOperate}
	if util.IsElemInSliceIgnoreCase(command.Service, notNeedSkpParamOperateList) {
		return false
	}
	// meta download且非help命令的时候，需要处理跳过SSL/TLS校验逻辑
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
func buildInputParamMapAndCommand(command *model.Command, inputCmd []string) (meta.InputParams, error) {
	params := buildCommand(command, inputCmd)
	inputParams, err := buildInputParams(command, params)
	return inputParams, err
}

// 初始化CliLog对象
func SetCliLogger() error {
	logConfig, err := config.GetLogConfig()
	if err != nil {
		if err.Error() != util.GetMessageWithOneParam(util.MSG_LOG_CONFIGURATION_NOTEXIST_ERROR, util.CliShortName) {
			return err
		}
		logConfig = util.NewDefaultLogger(meta.GetLogPath())
	} else {
		if logConfig.MaxFileSize > config.MaxFileSizeValue || logConfig.MaxFileSize < config.MinFileSizeValue {
			util.Warnln(util.GetMessageWithOneParam(util.MSG_LOG_MAX_FILE_SIZE_TOO_LARGE_ERROR, util.CliShortName))
		}
		logConfig.Path = meta.GetLogPath()
	}
	util.NewCliLogger(logConfig)
	return nil
}
