// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"bytes"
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

func constructCommand(cmd *model.Command, currentRegionValue *meta.InputParam, currentRegionKey string) error {
	cmd.CommandType = service
	var err error
	if err = isRegionValid(cmd, currentRegionValue.Value, currentRegionKey); err != nil {
		return err
	}
	if cmd.Definition, err = getApiDetails(cmd); err != nil {
		return err
	}
	// yaml不以region区分,则无法从中获取host,需要手动赋值来自于endpoints的command.host
	cmd.Definition.Request.HostList = cmd.HostList
	cmd.SetServiceCustomOperation()
	return nil
}

// 获取region参数；cli-region优先；region次之；没有region相关参数时获取cli-profile参数值，profile次之；都没有的时候读取当前profile的region值
// string返回值：cli-region标识其来自于命令行中的--cli-region；空字符串标识其来自于配置项；region标识其来自于命令行中的--region
func getRegionForYaml(ctx *model.Context) (*meta.InputParam, string, error) {
	params := ctx.InputParams
	regionKey, regionValue := config.GetReservedParamValueAndWarning(params, config.Region)
	if regionKey == config.RegionWithCli && (regionValue.Value != util.NullString || !ctx.Command.IsAutoComplete) {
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
	// 参数中没有cli-region & region,或特殊接口时region经用户确认为接口参数,则需要从profile里获取region信息,并返回空字符串,方便校验region时的错误提示
	err := ctx.Command.SetApiCustomProfile(params, config.Region)
	if err != nil {
		if ctx.Command.IsHelp {
			return &meta.InputParam{}, util.NullString, nil
		}
		return &meta.InputParam{}, util.NullString, util.UseTagError(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIPS))
	}
	return &meta.InputParam{Value: ctx.Command.Conf.CustomProfile.Region, IsEncrypt: false, IsCustom: false, HasParsed: true}, util.NullString, nil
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
	templateBody := make(map[string]interface{})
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

func restInvoke(preRequest *meta.CLIRequest, debugPreRequest *meta.CLIDebugRequest, profile *config.Profile, write io.Writer) (*http.Response, error) {
	if len(preRequest.HostList) != len(debugPreRequest.HostList) || len(preRequest.HostList) != len(preRequest.AuthMode) {
		return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, "host build error"))
	}
	var err error
	var body io.Reader
	var request *http.Request
	var response *http.Response
	var urlStr string
	var debugUrl string
	for i, host := range preRequest.HostList {
		body, err = formatRequestData(preRequest.Body)
		if err != nil {
			return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, err.Error()))
		}
		urlStr = model.ConstructUrl(preRequest.Scheme, host, preRequest.Path, preRequest.Query)
		debugUrl = model.ConstructUrl(preRequest.Scheme, debugPreRequest.HostList[i], debugPreRequest.Path, debugPreRequest.Query)
		request, err = http.NewRequest(strings.ToUpper(preRequest.Method), urlStr, body)
		if err != nil {
			return nil, util.CliTagError(util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, model.CutErrorUrl(err)))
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
			if err = model.GetCred(request, profile, preRequest.AuthMode[i]); err != nil {
				util.DebugAndLog(err.Error())
				err = util.CliTagError(util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR, err.Error()))
				continue
			}
		}

		if isDryRun() {
			buildRequestWhenDryRun(request, preRequest, debugUrl, write)
			return nil, nil
		}
		util.CliLogInfoAndDebug("URL: " + debugUrl)
		response, err = model.SendRequest(request, profile.RetryCount, true)
		if err != nil {
			util.DebugAndLog(err.Error())
			err = util.OpenApiTagError(err)
			continue
		}
		if response == nil {
			util.DebugAndLog(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR)))
			err = util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR)))
			continue
		}
		if !util.IsSuccess(response.StatusCode) && i < len(preRequest.HostList)-1 {
			recordNonEndingError(response)
			continue
		}
		return response, nil
	}
	return response, err
}

// 记录非最后一次发送请求获得的response信息
func recordNonEndingError(response *http.Response) {
	util.CLIDebug(fmt.Sprintf("API response status code is %v.", response.StatusCode))
	util.RecordRequestId(response, true)
	bodyByte, err := ioutil.ReadAll(response.Body)
	if err != nil {
		util.DebugAndLog(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, err.Error()))
		return
	}
	defer response.Body.Close()
	// 把response的body内容重新写入，供后续读取
	response.Body = ioutil.NopCloser(bytes.NewBuffer(bodyByte))
	contentType := util.GetContentType(response)
	bodyStr := string(bodyByte)
	if strings.Contains(contentType, xmlContentType) {
		var bodyJson string
		if bodyJson, err = util.ConvertXMLtoJson(bodyStr); err != nil {
			util.DebugAndLog(util.GetMessageWithTwoParam(util.MSG_JSON_OR_XML_PARSE_FAIL_PRINT_ERROR, tagXml, err.Error()))
			util.DebugAndLog(bodyStr)
			return
		}
		bodyStr = bodyJson
	} else if util.IsFileContentType(contentType) {
		if err = util.HandleFileResponse(response); err != nil {
			util.DebugAndLog(err.Error())
		}
		return
	}
	if strings.Contains(contentType, util.HtmlContentType) || bodyStr == util.NullString {
		return
	}
	util.DebugAndLog(bodyStr)
}

func isServerError(statusCode int) bool {
	return statusCode >= 500 && statusCode < 600
}

func processResponse(response *http.Response, cliCtx *model.Context) {
	if response == nil {
		util.Errorln(util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR))))
		return
	}
	util.CLIDebug(fmt.Sprintf("API response status code is %v.", response.StatusCode))
	util.RecordRequestId(response, true)
	bodyByte, err := ioutil.ReadAll(response.Body)
	if err != nil {
		util.Errorln(util.CliTagError(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, err.Error())))
		return
	}
	defer response.Body.Close()
	// 把response的body内容重新写入，供后续读取
	response.Body = ioutil.NopCloser(bytes.NewBuffer(bodyByte))
	bodyStr := string(bodyByte)
	contentType := util.GetContentType(response)
	if strings.Contains(contentType, xmlContentType) {
		var bodyJson string
		if bodyJson, err = util.ConvertXMLtoJson(bodyStr); err != nil {
			util.Warnln(util.CliTagError(util.GetMessageWithTwoParam(util.MSG_JSON_OR_XML_PARSE_FAIL_PRINT_ERROR, tagXml, err.Error())))
			fmt.Println(bodyStr)
			return
		}
		bodyStr = bodyJson
	} else if util.IsFileContentType(contentType) {
		if err = util.HandleFileResponse(response); err != nil {
			util.Errorln(err)
		}
		return
	}
	if util.IsSuccess(response.StatusCode) {
		doOutput(bodyStr, response, cliCtx)
		return
	}
	if isServerError(response.StatusCode) || strings.Contains(contentType, util.HtmlContentType) {
		util.Errorln(util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_RESPONSE_FAILED_AND_STATUS_CODE_TIPS, strconv.Itoa(response.StatusCode))))
		return
	}
	if bodyStr == util.NullString {
		return
	}
	if contentType == util.NullString {
		util.CliLogErrorAndPrintln(cliCtx.Write, bodyStr)
	} else {
		processFailedRespBodyAndErrInfo(cliCtx, bodyStr, util.GetReqId(response))
	}
}

func processServiceCommand(ctx *model.Context) {
	// 入参中移除某些参数(--dryrun)
	removeSystemParam(ctx.InputParams, util.ParamDryRun)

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
			util.Infoln(util.GetMessageWithThreeParam(util.MSG_API_HELP_TIPS, util.CliShortName, ctx.Command.Service,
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
	if isOffline(ctx.Command) && !meta.IsAnyFileExistInDir(meta.RootPath, meta.OfflineMetaRepo) {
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
	err := buildTempProfileByParams(certCtx)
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
	removeSystemParam(inputParams, util.ParamDebug, util.Yes, model.ParamHelp)
	ctx.InputParams = inputParams
	if cmdNeedSendReq(ctx.Command) {
		// 构建ClientSkpSecureVerify并删除参数--cli-skip-secure-verify便于后续处理
		if err = model.BuildSkpSecureVerify(ctx.Command, ctx.InputParams); err != nil {
			util.Errorln(err)
			return
		}
		// 校验入参中的timeout参数是否合法,并根据入参给timeout赋值
		if err = model.CheckTimeoutParams(ctx); err != nil {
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
				util.Warnln(util.GetMessageWithThreeParam(util.MSG_CAN_UPDATE_TIPS, util.CliShortName, util.CliName, latestVersion))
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
			util.Errorln(util.UseTagError(util.GetMessage(util.MSG_COMMAND_CAN_NOT_EXECUTE_IN_INTERACTIVE_MODE_ERROR)))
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

func cmdNeedSendReq(cmd *model.Command) bool {
	notNeedSkpParamOperateList := []string{model.VersionOperate, model.AutoCompleteOperate, model.LogOperate}
	if util.IsElemInSliceIgnoreCase(cmd.Service, notNeedSkpParamOperateList) {
		return false
	}
	// configure的sso且非help命令时，涉及发送请求
	if strings.EqualFold(cmd.Service, model.ConfigureOperate) {
		return !cmd.IsHelp && strings.EqualFold(cmd.Operation, config.SsoOperation)
	}
	// meta download且非help命令时，涉及发送请求
	if strings.EqualFold(cmd.Service, model.MetaOperate) {
		return !cmd.IsHelp && strings.EqualFold(cmd.Operation, config.DownloadOperation)
	}
	// template、update且非help命令时，涉及发送请求
	if strings.EqualFold(cmd.Service, model.TemplateOperate) || strings.EqualFold(cmd.Service, model.UpdateOperate) {
		return !cmd.IsHelp
	}
	return true
}

// 根据入参构造command
func buildCommand(cmd *model.Command, inputCmd []string) []string {
	if len(inputCmd) <= 1 {
		return []string{}
	}
	if model.IsParam(inputCmd[1]) || model.IsNoValueParam(inputCmd[1]) {
		return inputCmd[1:]
	}
	cmd.Service = inputCmd[1]
	if len(inputCmd) > 2 {
		if model.IsParam(inputCmd[2]) || model.IsNoValueParam(inputCmd[2]) {
			return inputCmd[2:]
		}
		cmd.Operation = inputCmd[2]
		if len(inputCmd) > 3 {
			return inputCmd[3:]
		}
	}
	return []string{}
}

// 根据入参构建command对象，并将入参转为map类型
func buildInputParamMapAndCommand(cmd *model.Command, inputCmd []string) (meta.InputParams, error) {
	params := buildCommand(cmd, inputCmd)
	inputParams, err := buildInputParams(cmd, params)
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
