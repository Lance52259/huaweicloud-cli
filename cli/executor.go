// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"hwcloudcli/config"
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

func constructCommand(command *model.Command, currentRegionValue *meta.InputParamValue, currentRegionKey string) error {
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
func getRegionForYaml(ctx *model.Context) (*meta.InputParamValue, string, error) {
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
			regionValue.ParamType = meta.SysAndApiTypeParam
			// 非特殊接口则不询问用户参数位置归属,直接返回region的值,并返回region的paramKey(region),方便校验region时的错误提示
			err := ctx.ParseCustomParamValue(regionValue, regionKey)
			return regionValue, regionKey, err
		}
		if err := model.IsInCustomizeBody(regionValue, config.Region, customizeBodyApi); err != nil {
			return regionValue, regionKey, err
		}
		if regionValue.ParamType == meta.SystemTypeParam || regionValue.ParamType == meta.SysAndApiTypeParam {
			// 特殊接口,经用户确认将region同时作为系统参数 或 系统参数和接口参数,则返回当前region,并返回region的paramKey(region/cli-region),避免transformParam()时再次询问用户,方便校验region时的错误提示
			err := ctx.ParseCustomParamValue(regionValue, regionKey)
			return regionValue, regionKey, err
		}
	}
	// 参数中没有cli-region & region,或特殊接口时region经用户确认为接口参数,则需要从profile里获取region信息,并返回region的paramKey(空字符串）,方便校验region时的错误提示
	err := ctx.Command.SetApiCustomProfile(params, config.Region)
	if err != nil {
		if ctx.Command.IsHelp {
			return &meta.InputParamValue{}, regionKey, nil
		}
		return &meta.InputParamValue{}, regionKey, util.UseTagError(util.GetMessage(util.MSG_INPUT_VALID_REGION_TIP))
	}
	return &meta.InputParamValue{Value: ctx.Command.Conf.CustomProfile.Region, IsEncrypt: false, IsCustom: false, HasParsed: true}, regionKey, nil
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

func setObjectParamValue(paramKey string, paramValue *meta.InputParamValue, upItem map[string]interface{}) {
	var paramMap interface{}
	var strData = []byte(valueForDryRun(paramValue))
	// 如果不是json字符串，转换失败，直接作为字符串赋给对应paramKey
	if json.Unmarshal(strData, &paramMap) != nil {
		upItem[paramKey] = valueForDryRun(paramValue)
	} else {
		upItem[paramKey] = paramMap
	}
}

func getTotalMatchKeyFromKeys(sliceKeys, paramKey []string) string {
	sliceLen := len(sliceKeys)
	tempKey := sliceKeys[sliceLen-1]
	if util.IsDigits(tempKey) && len(paramKey) >= sliceLen && paramKey[sliceLen-1] == util.ParamArray {
		tempKey = sliceKeys[sliceLen-2]
	}
	return tempKey
}

// 遇到数字表示当前项目为数组,构造数组对象处理;bridgeItem用于关联父子数组的关系,不可删除
func handleArrayWhenSetParam(childItem, parentItem *interface{}, bridgeItem *[]interface{}, splitKeys []string, idx int) (int, error) {
	paramName := strings.TrimPrefix(strings.Join(splitKeys, util.Separator), "body.")
	childArr, ok := (*childItem).([]interface{})
	if !ok {
		return 0, util.CliTagError(util.GetMessageWithOneParam(util.MSG_META_PARAM_NOT_ARRAY_ERROR, paramName))
	}
	childSliceLen := len(childArr)
	currentIdx, err := getAndCheckArrayIdx(paramName, splitKeys[idx])
	if err != nil {
		return 0, err
	}
	if currentIdx > childSliceLen {
		// 如果当前索引与已有的数组长度差异大于1，说明入参不连续，索引位出现跳跃式增长，不允许
		return 0, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_ARRAY_NOCONTINUOUS_ERROR, paramName))
	}
	if currentIdx == childSliceLen {
		// 以数组中上一个索引位的内容为模板，克隆一份其空内容（value值清空），作为待添加的新索引位的目标参数
		var newItem = util.DeepCopyObjItems(childArr[childSliceLen-1])
		if parentMap, ok := (*parentItem).(map[string]interface{}); ok {
			childArr = append(childArr, newItem)
			parentMap[splitKeys[idx-1]] = childArr
		} else if _, ok := (*parentItem).([]interface{}); ok {
			childArr = append(childArr, newItem)
			*parentItem = childArr
			if preItemLen := len(*bridgeItem); preItemLen > 0 {
				(*bridgeItem)[preItemLen-1] = *parentItem
			}
		} else {
			return 0, util.CliTagError(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR))
		}
	}
	*bridgeItem = childArr[:len(childArr)-1]
	*childItem = childArr[currentIdx-1]
	return currentIdx, nil
}

type bodyParse interface {
	resetIndex(i int) int
	setSplit()
	getParamName() string
	getInputSplit() []string
	currentIsDigits(i int) bool
	checkAndSetValue(*interface{}, int) error
}

type tMatchBodyParser struct {
	paramValue  *meta.InputParamValue
	apiParam    meta.InnerParam
	paramKey    string
	apiParamSpt []string
	inputSpt    []string
}

type pMatchBodyParser struct {
	paramValue *meta.InputParamValue
	paramKey   string
	inputSpt   []string
}

func (p *tMatchBodyParser) getParamName() string {
	return strings.TrimPrefix(p.paramKey, "body.")
}

func (p *pMatchBodyParser) getParamName() string {
	return strings.TrimPrefix(p.paramKey, "body.")
}

func (p *tMatchBodyParser) resetIndex(i int) int {
	return i
}

func (p *pMatchBodyParser) resetIndex(i int) int {
	return 0
}

func (p *tMatchBodyParser) setSplit() {
	p.apiParamSpt = strings.Split("body."+p.apiParam.ParamName, util.Separator)
	p.inputSpt = strings.Split(p.paramKey, util.Separator)
}

func (p *pMatchBodyParser) setSplit() {
	p.inputSpt = strings.Split(p.paramKey, util.Separator)
}

func (p *tMatchBodyParser) getInputSplit() []string {
	return p.inputSpt
}

func (p *pMatchBodyParser) getInputSplit() []string {
	return p.inputSpt
}

func (p *tMatchBodyParser) currentIsDigits(i int) bool {
	return util.IsDigits(p.inputSpt[i]) && len(p.apiParamSpt) > i && p.apiParamSpt[i] == util.ParamArray
}

func (p *pMatchBodyParser) currentIsDigits(i int) bool {
	return util.IsDigits(p.inputSpt[i])
}

func (p *tMatchBodyParser) checkAndSetValue(parentItem *interface{}, index int) error {
	currentKey := getTotalMatchKeyFromKeys(p.inputSpt, p.apiParamSpt)
	if parentMap, ok := (*parentItem).(map[string]interface{}); ok {
		if strings.HasPrefix(p.apiParam.ParamType, util.ParamTypeNonFlag) {
			// 此处为处理“not”下的参数类型赋值，包括“!array”和“!object”；参数类型有“not”标记，即不确定其类型时，直接赋值，不必类型转换
			parentMap[currentKey] = valueForDryRun(p.paramValue)
			return nil
		}
		if paramFunc, ok := parseParamKeyAndValue[p.apiParam.ParamType]; ok {
			return paramFunc(parentMap, currentKey, p.getParamName(), p.paramValue, p.apiParam)
		} else if model.ParamTypeIsItem(p.apiParam.ParamType) {
			return parseArrayLike(parentMap, p, index, currentKey)
		} else if strings.EqualFold(p.apiParam.ParamType, string(model.ObjectType)) {
			setObjectParamValue(currentKey, p.paramValue, parentMap)
			return nil
		}
	} else if parentArr, ok := (*parentItem).([]interface{}); ok && model.ParamTypeIsItem(p.apiParam.ParamType) {
		return parseSliceArrayLike(&parentArr, p, index, currentKey)
	}
	return errors.New(util.GetMessageWithTwoParam(util.MSG_PARAM_UNSUPPORT_TYPE_ERROR, p.getParamName(), p.apiParam.ParamType))
}

func (p *pMatchBodyParser) checkAndSetValue(parentItem *interface{}, index int) error {
	sliceLen := len(p.inputSpt)
	currentKey := p.inputSpt[sliceLen-1]
	isDigit := util.IsDigits(currentKey)
	if isDigit {
		currentKey = p.inputSpt[sliceLen-2]
	}
	value := buildBlankValue(p.paramValue)
	if parentMap, ok := (*parentItem).(map[string]interface{}); ok {
		if isDigit {
			if parentArr, ok := parentMap[currentKey].([]interface{}); ok {
				return checkAndSetArrBlankValue(&parentArr, value, index, p.paramKey)
			}
		}
		return checkAndSetMapBlankValue(parentMap, currentKey, value, index, p.paramKey)
	} else if parentArr, ok := (*parentItem).([]interface{}); ok {
		if index > len(parentArr) {
			return fmt.Errorf(util.GetMessage(util.MSG_PARAM_FAILED_INDEX_OUT_RANGE_ERROR))
		}
		return checkAndSetArrBlankValue(&parentArr, value, index, p.paramKey)
	}
	return errors.New(util.GetMessageWithOneParam(util.MSG_PARAM_UNKNOW_TYPE_ERROR, p.getParamName()))
}

// 构建“部分匹配”参数的body值
func setBodyParamValue(bp bodyParse, bodyMap map[string]interface{}) (err error) {
	objName := util.NullString
	var parentItem interface{}
	var childItem interface{}
	var bridgeItem []interface{}
	var index int
	if bodyMap == nil {
		util.CLIDebug("BodyMap is null.")
		return util.CliTagError(util.GetMessage(util.MSG_META_BODY_PARSE_FAILED_ERROR))
	}
	bp.setSplit()
	childItem = bodyMap
	parentItem = bodyMap
	inputSplit := bp.getInputSplit()
	inputSplitLen := len(inputSplit)
	for i := 0; i < inputSplitLen; i++ {
		objName += inputSplit[i] + util.Separator
		if bp.currentIsDigits(i) {
			if index, err = handleArrayWhenSetParam(&childItem, &parentItem, &bridgeItem, inputSplit, i); err != nil {
				return err
			}
			if i != inputSplitLen-1 {
				parentItem = childItem
			}
			continue
		}
		parentItem = childItem
		val, ok := childItem.(map[string]interface{})
		if !ok {
			if index, err = handleArrayWhenSetParam(&childItem, &parentItem, &bridgeItem, inputSplit, i); err != nil {
				return err
			}
			continue
		}
		if childItem = val[inputSplit[i]]; childItem == nil {
			index = bp.resetIndex(index)
			// 如果是自定义名字的对象 先通过空字符串获取到对象
			childItem = util.DeepCopyObjItems(val[util.NullString])
			if childItem == nil {
				return util.CliTagError(util.GetMessageWithTwoParam(util.MSG_GET_OBJ_BY_META_FAILED_ERROR, bp.getParamName(), strings.TrimPrefix(strings.TrimSuffix(objName, util.Separator), "body.")))
			}
			// 然后将对应的自定义名字设置上
			parentItem.(map[string]interface{})[inputSplit[i]] = childItem
		}
	}
	if err := bp.checkAndSetValue(&parentItem, index); err != nil {
		return util.UseTagError(err)
	}
	return nil
}

func getInnerParam(paramLib []meta.InnerParam, paramKey string) (meta.InnerParam, error) {
	for _, innerParam := range paramLib {
		if model.IsTotalMatch(model.GetMatchType(innerParam, paramKey)) {
			return innerParam, nil
		}
	}
	return meta.InnerParam{}, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
}

// 使用原始的body体，通过cli层级关系 填充json，然后删除空白的参数
func buildBodyInner(bodyParams meta.InputParams, sortedBodyParams []string, bodyMap map[string]interface{}, paramLib []meta.InnerParam) (interface{}, error) {
	var validBody interface{}
	var match meta.InnerParam
	var err error
	for _, name := range sortedBodyParams {
		// 获取参数的参数名
		value, ok := bodyParams[name]
		if !ok {
			continue
		}
		if model.IsPartialMatch(value.MatchType) {
			bp := &pMatchBodyParser{paramKey: addBodyPrefix(name), paramValue: value}
			if err = setBodyParamValue(bp, bodyMap); err != nil {
				return nil, err
			}
			continue
		}
		match, err = getInnerParam(paramLib, name)
		if err != nil {
			return nil, util.UseTagError(err)
		}
		bp := &tMatchBodyParser{paramKey: addBodyPrefix(name), paramValue: value, apiParam: match}
		if err = setBodyParamValue(bp, bodyMap); err != nil {
			return nil, err
		}
	}
	// 清理body中的因自定义参数的占位符而添加的模板空值参数，这些参数在模板填充过程中并未被赋值，入参中的具体参数名及参数值被追加其后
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

func buildTempProfile(ctx *model.Context, regionValue *meta.InputParamValue) {
	if ctx.Command.Conf != nil && ctx.Command.Conf.Offline == util.TrueStr && !meta.IsAnyFileExistInDir(meta.RootPath, meta.OfflineMetaRepo) {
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
	// 把非参数字段移动到参数前，并校验参数是否重复
	if err := preProcessCommand(inputCmd); err != nil {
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
