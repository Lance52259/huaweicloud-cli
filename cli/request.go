// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
	"io/ioutil"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

func formatRequestData(data interface{}) (io.Reader, error) {
	var body io.Reader
	if data != nil {
		if dataStr, ok := data.(string); ok {
			body = strings.NewReader(dataStr)
		} else if dataByte, ok := data.([]byte); ok {
			body = bytes.NewReader(dataByte)
		} else if dataReader, ok := data.(io.Reader); ok {
			body = dataReader
		} else {
			return body, errors.New("invalid request data")
		}
	} else {
		body = ioutil.NopCloser(bytes.NewBuffer([]byte(util.NullString)))
	}

	return body, nil
}

func buildEndpoint(ctx *model.Context, cliRequest *meta.CLIRequest) {
	endpointKey, endpointValue := config.GetReservedParamValue(ctx.Options, config.EndpointWithCli)
	if len(endpointKey) > 0 {
		cliRequest.Endpoint = endpointValue.Value
		ctx.DebugRequest.Endpoint = model.ValueForDebug(endpointValue)
	}
}

func buildHost(ctx *model.Context, cliRequest *meta.CLIRequest) {
	if !strings.EqualFold(model.ObsServer, ctx.Command.Service) {
		return
	}
	bucketKey, bucketValue := config.GetReservedParamValue(ctx.HeaderParams, util.HeaderHost)
	if len(bucketKey) > 0 {
		strArr := strings.Split(bucketValue.Value, util.Separator)
		if util.IsSelfDefHost(bucketValue.Value) {
			cliRequest.Host = strArr[0]
			if bucketValue.IsEncrypt {
				ctx.DebugRequest.Host = util.AnonymizeAll()
			} else {
				ctx.DebugRequest.Host = strArr[0]
			}
			return
		}
		cliRequest.Host = strArr[0] + util.Separator + cliRequest.Host
		if bucketValue.IsEncrypt {
			ctx.DebugRequest.Host = util.AnonymizeAll() + util.Separator + ctx.DebugRequest.Host
		} else {
			ctx.DebugRequest.Host = strArr[0] + util.Separator + ctx.DebugRequest.Host
		}
	}
}

func buildPath(ctx *model.Context, cliRequest *meta.CLIRequest, regionValue *meta.UserParamValue) error {
	if !strings.Contains(cliRequest.Path, "{{") {
		return nil
	}
	pathParams := make(map[string]string, 10)
	debugPathParams := make(map[string]string, 10)
	if ctx.HaveParsedJsonInput() && ctx.Command.JsonInputInfo.JsonContent.Path != nil {
		result, err := assembleJsonInputParams(ctx, ctx.Command.JsonInputInfo.JsonContent.Path)
		if err != nil {
			return err
		}
		ctx.PathParams = result
	}
	if err := buildPathParams(ctx, pathParams, debugPathParams); err != nil {
		return err
	}

	// 使用用户输入的project-id或配置文件中的project_id处理路径中的{{project_id}}参数
	if strings.Contains(cliRequest.Path, "{{project_id}}") && config.IsKeyEmpty(pathParams, model.UserProjectId) {
		err := getProjectIdFromCtx(ctx, pathParams, debugPathParams, regionValue)
		if err != nil {
			return err
		}
	}

	// 使用用户输入的domain-id或配置文件中的domain_id处理路径中的{{domain_id}}参数
	if strings.Contains(cliRequest.Path, "{{domain_id}}") && config.IsKeyEmpty(pathParams, pathDomainId) && config.IsGlobalService {
		err := getDomainIdFromCtx(ctx, pathParams, debugPathParams)
		if err != nil {
			return err
		}
	}

	cliRequest.Path = assignmentToPath(cliRequest.Path, pathParams)
	ctx.DebugRequest.Path = assignmentToPath(ctx.DebugRequest.Path, debugPathParams)

	return isPathValid(cliRequest.Path)
}

// 从ctx的projectIdParam和profile中获取project_id参数
func getProjectIdFromCtx(ctx *model.Context, pathParams, debugPathParams map[string]string, regionValue *meta.UserParamValue) error {
	if isSpecialCategory(ctx.Command.ServiceCategory) {
		return errors.New(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, model.UserProjectId))
	}
	if ctx.ProjectIdParam != nil && ctx.ProjectIdParam.Value != util.NullString {
		pathParams[model.UserProjectId] = ctx.ProjectIdParam.Value
		debugPathParams[model.UserProjectId] = model.ValueForDebug(ctx.ProjectIdParam)
	} else {
		// token模式、用户名密码模式调用时，在生成token或切换token的过程中生成projectId，所以在此处获取
		if ctx.Command.Profile.ProjectId == util.NullString && ctx.Command.Profile.AuthMode == meta.XAuthToken {
			setProjectIdByRemote(ctx, regionValue)
		}
		if len(ctx.Command.Profile.ProjectId) == 0 {
			return errors.New(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, model.UserProjectId))
		}
		pathParams[model.UserProjectId] = ctx.Command.Profile.ProjectId
		debugPathParams[model.UserProjectId] = ctx.Command.Profile.ProjectId
	}
	return nil
}

// 从ctx的domainIdParam和profile中获取domain_id参数
func getDomainIdFromCtx(ctx *model.Context, pathParams, debugPathParams map[string]string) error {
	if ctx.DomainIdParam != nil && ctx.DomainIdParam.Value != util.NullString {
		pathParams[pathDomainId] = ctx.DomainIdParam.Value
		debugPathParams[pathDomainId] = model.ValueForDebug(ctx.DomainIdParam)
	} else {
		if len(ctx.Command.Profile.DomainId) == 0 {
			setDomainIdByRemote(ctx)
			if len(ctx.Command.Profile.DomainId) == 0 {
				return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, pathDomainId))
			}
		}
		pathParams[pathDomainId] = ctx.Command.Profile.DomainId
		debugPathParams[pathDomainId] = ctx.Command.Profile.DomainId
	}
	return nil
}

// 处理原jsonInput中的数据，若该数据为custom值，询问用户是否原样处理or退出
func assembleJsonInputParams(ctx *model.Context, params map[string]interface{}) (meta.UserParams, error) {
	result := make(meta.UserParams, len(params))
	for k, v := range params {
		arrayParam, ok := v.([]interface{})
		if !ok {
			val, err := util.InterfaceToString(k, v)
			if err != nil {
				return nil, err
			}
			err = executionWhenCustomInJsonInput(ctx, val, false)
			if err != nil {
				return nil, err
			}
			result[k] = &meta.UserParamValue{Value: val, IsCustom: false, IsEncrypt: false, HasParsed: true}
			continue
		}
		for i, v := range arrayParam {
			val, err := util.InterfaceToString(k, v)
			if err != nil {
				return nil, err
			}
			err = executionWhenCustomInJsonInput(ctx, val, false)
			if err != nil {
				return nil, err
			}

			result[fmt.Sprintf("%s.%v", k, i+1)] = &meta.UserParamValue{Value: val, IsCustom: false, IsEncrypt: false, HasParsed: true}
		}
	}
	return result, nil
}

func buildQuery(ctx *model.Context, cliRequest *meta.CLIRequest) error {
	if ctx.HaveParsedJsonInput() && ctx.Command.JsonInputInfo.JsonContent.Query != nil {
		result, err := assembleJsonInputParams(ctx, ctx.Command.JsonInputInfo.JsonContent.Query)
		if err != nil {
			return err
		}
		ctx.QueryParams = result
	}
	queryStr, debugQueryStr, err := getRequestQuery(ctx)
	if err != nil {
		return err
	}

	if len(queryStr) == 0 {
		return nil
	}

	cliRequest.Query = "?" + queryStr[1:]
	ctx.DebugRequest.Query = "?" + debugQueryStr[1:]
	return nil
}

func buildCookieParams(cookies meta.UserParams, request *http.Request) {
	for cKey, cValue := range cookies {
		request.AddCookie(&http.Cookie{Name: cKey, Value: valueForDryRun(cValue), HttpOnly: true})
	}
}

func buildBody(bodyParams meta.UserParams, bodyTemplate map[string]interface{}, paramLib []meta.InnerParam) (map[string]interface{}, error) {
	var sortBodyParams []string
	for paramKey, paramValue := range bodyParams {
		sortBodyParams = append(sortBodyParams, fmt.Sprintf("--%s=%s", paramKey, paramValue.Value))
	}
	// 排序
	sort.Sort(UserParamSlice(sortBodyParams))

	targetBody, err := buildBodyInner(bodyParams, sortBodyParams, bodyTemplate, paramLib)
	if err != nil {
		return nil, err
	}
	if bodyMap, ok := targetBody.(map[string]interface{}); ok {
		return bodyMap, nil
	}
	util.CLIDebug("The target request body is not a map.")
	return nil, util.CliTagError(util.GetMessage(util.MSG_META_BODY_STR_PARSE_FAILED_ERROR))
}

func getRequestQuery(ctx *model.Context) (string, string, error) {
	var result string
	var queryStr string
	var debugResult string
	var debugQueryStr string
	for _, v := range ctx.Command.Definition.Params {
		if v.Position != model.ParamPositionQuery {
			continue
		}
		if len(ctx.QueryParams) <= 0 && v.Required && !isInParamWhitelist(v, ctx.Command.ServiceCategory) {
			return util.NullString, util.NullString, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, v.ParamName))
		}
		if model.ParamTypeIsItem(v.ParamType) {
			queryStr, debugQueryStr = assembleQueryArrayParam(ctx, v)
		} else {
			queryStr, debugQueryStr = assembleQueryBasicParam(ctx, v)
		}
		if len(queryStr) <= 0 && v.Required && !isInParamWhitelist(v, ctx.Command.ServiceCategory) {
			return util.NullString, util.NullString, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, v.ParamName))
		}
		result += queryStr
		debugResult += debugQueryStr
	}
	return result, debugResult, nil
}

func assembleQueryBasicParam(ctx *model.Context, v meta.InnerParam) (string, string) {
	var queryStr string
	var debugQueryStr string
	paramValue, ok := ctx.QueryParams[v.ParamName]
	if ok {
		queryStr += addSign + v.ParamName + util.EqualSign + paramValue.Value
		debugQueryStr += addSign + v.ParamName + util.EqualSign + model.ValueForDebug(paramValue)
	}
	return queryStr, debugQueryStr
}

func assembleQueryArrayParam(ctx *model.Context, v meta.InnerParam) (string, string) {
	var queryStr string
	var debugQueryStr string
	isSpecialArray := (v.Style == util.SwaggerThreeFormStyle && !v.Explode) || v.CollectionFormat == util.CollectionFormatCSV
	for paramKey, paramValue := range ctx.QueryParams {
		tempKey := model.ReplaceLastDigits(paramKey)
		if v.ParamName == tempKey {
			if isSpecialArray {
				queryStr += paramValue.Value + util.Comma
				debugQueryStr += model.ValueForDebug(paramValue) + util.Comma
				continue
			}
			queryStr += addSign + strings.TrimSuffix(v.ParamName, util.ArraySuffix) + util.EqualSign + paramValue.Value
			debugQueryStr += addSign + strings.TrimSuffix(v.ParamName, util.ArraySuffix) + util.EqualSign + model.ValueForDebug(paramValue)
		}
	}
	if isSpecialArray && len(queryStr) > 0 {
		queryStr = addSign + strings.TrimSuffix(v.ParamName, util.ArraySuffix) + util.EqualSign + strings.TrimSuffix(queryStr, util.Comma)
		debugQueryStr = addSign + strings.TrimSuffix(v.ParamName, util.ArraySuffix) + util.EqualSign + strings.TrimSuffix(debugQueryStr, util.Comma)
	}
	return queryStr, debugQueryStr
}

func buildRequestBody(ctx *model.Context, cliRequest *meta.CLIRequest) (err error) {
	if ctx.HaveParsedJsonInput() && ctx.Command.JsonInputInfo.JsonContent.Body != nil {
		bodyStr, err := util.ConvertMapToJsonStr(ctx.Command.JsonInputInfo.JsonContent.Body)
		if err != nil {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_JSON_PARSE_FAILED_ERROR, err.Error()))
		}
		err = executionWhenCustomInJsonInput(ctx, bodyStr, true)
		if err != nil {
			return util.UseTagError(err)
		}

		cliRequest.Body = bodyStr
		return nil
	}

	requestBody, err := getRequestTemplateBody(ctx.Command.Definition)
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_REQUEST_BODY_PARSE_ERROR, err.Error()))
	}

	if requestBody == nil {
		return
	}

	cliRequest.BodyMap, err = buildBody(ctx.BodyParams, requestBody, ctx.Command.Definition.Params)
	if err != nil {
		return err
	}
	if strings.Contains(cliRequest.ContentType, xmlContentType) {
		if bodyMap, ok := cliRequest.BodyMap[model.ParamPositionBody].(map[string]interface{}); ok {
			cliRequest.Body, err = xml.MarshalIndent(model.ApiRequestBodyMap(bodyMap), util.NullString, util.Tabs)
		} else if bodyMap, ok := cliRequest.BodyMap[model.ParamPositionBody].([]interface{}); ok {
			cliRequest.Body, err = xml.MarshalIndent(model.ApiRequestBodyItem(bodyMap), util.NullString, util.Tabs)
		} else {
			return util.CliTagError(util.GetMessage(util.MSG_XML_REQUEST_BODY_PARSE_UNKNOW_BODY_TYPE_ERROR))
		}
	} else {
		cliRequest.Body, err = util.ConvertMapToJsonStr(cliRequest.BodyMap[model.ParamPositionBody])
	}
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_REQUEST_BODY_PARSE_ERROR, err.Error()))
	}

	return
}

func buildFormData(ctx *model.Context, cliRequest *meta.CLIRequest) error {
	// 解析jsonInput中的formData字段
	if ctx.HaveParsedJsonInput() && ctx.Command.JsonInputInfo.JsonContent.FormData != nil {
		ctx.FormData = make(meta.UserParams, len(ctx.Command.JsonInputInfo.JsonContent.FormData))
		for formDataKey, formDataValue := range ctx.Command.JsonInputInfo.JsonContent.FormData {
			err := executionWhenCustomInJsonInput(ctx, formDataValue, false)
			if err != nil {
				return util.UseTagError(err)
			}
			ctx.FormData[formDataKey] = &meta.UserParamValue{Value: formDataValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
		}
	}
	if len(ctx.FormData) == 0 {
		return nil
	}

	formDataBuff := &bytes.Buffer{}
	mpWriter := multipart.NewWriter(formDataBuff)

	if err := buildFormDataParams(ctx, mpWriter); err != nil {
		return err
	}

	if err := mpWriter.Close(); err != nil {
		return util.CliTagError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, util.NullString, err.Error()))
	}
	cliRequest.ContentType = mpWriter.FormDataContentType()
	cliRequest.Body = formDataBuff
	return nil
}

func buildFormDataParams(ctx *model.Context, mpWriter *multipart.Writer) error {
	for paramKey, paramValue := range ctx.FormData {
		innerParam, err := getInnerParam(paramKey, ctx.Command.Definition.Params)
		if err != nil {
			return util.UseTagError(err)
		}

		if innerParam.ParamType != string(model.FileParamType) {
			if err = mpWriter.WriteField(paramKey, valueForDryRun(paramValue)); err != nil {
				return util.CliTagError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, paramKey, err.Error()))
			}
			continue
		}
		if err = buildFileFormDataParams(mpWriter, paramKey, paramValue); err != nil {
			return err
		}
	}
	return nil
}

func buildFileFormDataParams(mpWriter *multipart.Writer, fileParamKey string, paramValue *meta.UserParamValue) error {
	realPath, err := util.CheckInputFileExtAndSize(paramValue.Value, util.MaxUploadFileSize)
	if err != nil {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, fileParamKey, err.Error()))
	}
	formFile, formFileErr := mpWriter.CreateFormFile(fileParamKey, filepath.Base(realPath))
	if formFileErr != nil {
		return util.CliTagError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, fileParamKey, formFileErr.Error()))
	}
	file, fileErr := os.Open(realPath)
	if fileErr != nil {
		return util.UseTagError(util.GetMessage(util.MSG_PARAM_FILE_CANNOT_FIND_ERROR))
	}
	defer file.Close()
	if _, fileCopyErr := io.Copy(formFile, file); fileCopyErr != nil {
		return util.CliTagError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, fileParamKey, fileCopyErr.Error()))
	}
	return nil
}

// 以dry-run模式调用接口时打印当前request的信息
func buildRequestWhenDryRun(request *http.Request, preRequest *meta.CLIRequest, url string, write io.Writer) {
	util.WarnWrite(write, util.GetMessage(util.MSG_SKIP_INVOKE_IN_DRYRUN_MODE_TIP))
	util.WritePrint(write, "%s %s\n", request.Method, url)
	for k, v := range request.Header {
		if util.IsElemInSliceIgnoreCase(k, reqAuthHeader) {
			if len(v) == 1 {
				util.WritePrint(write, "%s%s %s\n", k, util.Colon, util.AnonymizeAll())
			} else {
				util.WritePrint(write, "%s%s %s\n", k, util.Colon, strings.TrimSuffix(strings.Repeat(util.AnonymizeAll()+util.Semicolon, len(v)), util.Semicolon))
			}
		} else {
			util.WritePrint(write, "%s%s %s\n", k, util.Colon, strings.Join(v, util.Semicolon))
		}
	}
	if bodyStr, ok := preRequest.Body.(string); ok && len(bodyStr) > 0 {
		fmt.Println()
		util.PrintPrettyJson(&util.OutputInfo{OutputFormat: util.RawFormat, FilterExpression: util.NullString}, bodyStr, write)
	} else if bodyStr, ok := preRequest.Body.([]uint8); ok && len(bodyStr) > 0 && strings.Contains(preRequest.ContentType, xmlContentType) {
		fmt.Println()
		fmt.Println(string(bodyStr))
	}
}

func buildHeader(ctx *model.Context, cliRequest *meta.CLIRequest) error {
	if ctx.HaveParsedJsonInput() && ctx.Command.JsonInputInfo.JsonContent.Header != nil {
		result, err := assembleJsonInputParams(ctx, ctx.Command.JsonInputInfo.JsonContent.Header)
		if err != nil {
			return err
		}
		ctx.HeaderParams = result
	}
	return getRequestHeader(ctx, cliRequest)
}

func getRequestHeader(ctx *model.Context, cliRequest *meta.CLIRequest) error {
	var err error
	for _, v := range ctx.Command.Definition.Params {
		if v.Position != model.ParamPositionHeader {
			continue
		}
		if model.ParamTypeIsItem(v.ParamType) {
			err = assembleHeaderArrayParam(ctx, v, cliRequest)
		} else {
			err = assembleHeaderBasicParam(ctx, v, cliRequest)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func assembleHeaderArrayParam(ctx *model.Context, v meta.InnerParam, cliRequest *meta.CLIRequest) error {
	if len(v.Style) > 0 && len(v.CollectionFormat) == 0 {
		return assembleHeader(ctx, v, cliRequest, util.Comma)
	}
	return assembleHeader(ctx, v, cliRequest, util.CollectionFormat[v.CollectionFormat])
}

func assembleHeader(ctx *model.Context, v meta.InnerParam, cliRequest *meta.CLIRequest, symbol string) error {
	var headerArrayValue string
	flag := false
	for paramKey, paramValue := range ctx.HeaderParams {
		tempKey := model.ReplaceLastDigits(paramKey)
		if tempKey == v.ParamName {
			headerArrayValue += valueForDryRun(paramValue) + symbol
			flag = true
		}
	}
	if flag {
		cliRequest.Headers[strings.TrimSuffix(v.ParamName, util.ArraySuffix)] = &meta.UserParamValue{Value: strings.TrimSuffix(headerArrayValue, symbol), IsCustom: false, IsEncrypt: false, HasParsed: true}
	}
	if !flag && v.Required && !isInParamWhitelist(v, ctx.Command.ServiceCategory) {
		return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, v.ParamName))
	}
	return nil
}

func assembleHeaderBasicParam(ctx *model.Context, v meta.InnerParam, cliRequest *meta.CLIRequest) error {
	paramValue, ok := ctx.HeaderParams[v.ParamName]
	if ok {
		cliRequest.Headers[v.ParamName] = paramValue
		ctx.DebugRequest.Headers[v.ParamName] = paramValue
	}
	if !ok && v.Required && !isInParamWhitelist(v, ctx.Command.ServiceCategory) {
		return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, v.ParamName))
	}
	return nil
}

func buildPathParams(ctx *model.Context, pathParams, debugPathParams map[string]string) error {
	for _, v := range ctx.Command.Definition.Params {
		if v.Position != model.ParamPositionPath {
			continue
		}
		if model.ParamTypeIsItem(v.ParamType) {
			assemblePathArrayParam(ctx, v, pathParams, debugPathParams)
		} else {
			assemblePathBasicParam(ctx, v, pathParams, debugPathParams)
		}
		if _, ok := pathParams[strings.TrimSuffix(v.ParamName, util.ArraySuffix)]; !ok && v.Required && !isInParamWhitelist(v, ctx.Command.ServiceCategory) {
			return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, v.ParamName))
		}
	}
	return nil
}

func assemblePathArrayParam(ctx *model.Context, v meta.InnerParam, pathParams, debugPathParams map[string]string) {
	if len(v.Style) > 0 && len(v.CollectionFormat) == 0 {
		assemblePathSwaggerThree(ctx, v, pathParams, debugPathParams)
	} else {
		assemblePathSwaggerTwo(ctx, v, pathParams, debugPathParams)
	}
}

func assemblePathBasicParam(ctx *model.Context, v meta.InnerParam, pathParams, debugPathParams map[string]string) {
	paramValue, ok := ctx.PathParams[v.ParamName]
	if ok {
		if strings.EqualFold(ctx.Command.Service, model.ObsServer) {
			pathParams[v.ParamName] = filepath.Base(paramValue.Value)
			debugPathParams[v.ParamName] = filepath.Base(paramValue.Value)
			if paramValue.IsEncrypt {
				debugPathParams[v.ParamName] = util.AnonymizeAll()
			}
		} else {
			pathParams[v.ParamName] = paramValue.Value
			debugPathParams[v.ParamName] = model.ValueForDebug(paramValue)
		}
	}
}

func assemblePathSwaggerTwo(ctx *model.Context, v meta.InnerParam, pathParams, debugPathParams map[string]string) {
	var headerArrayParam string
	var debugHeaderArrayParam string
	for paramKey, paramValue := range ctx.PathParams {
		tempKey := model.ReplaceLastDigits(paramKey)
		if tempKey == v.ParamName {
			headerArrayParam += paramValue.Value + util.CollectionFormat[v.CollectionFormat]
			debugHeaderArrayParam += model.ValueForDebug(paramValue) + util.CollectionFormat[v.CollectionFormat]
		}
	}
	if headerArrayParam != util.NullString {
		pathParams[strings.TrimSuffix(v.ParamName, util.ArraySuffix)] = strings.TrimSuffix(headerArrayParam, util.CollectionFormat[v.CollectionFormat])
		debugPathParams[strings.TrimSuffix(v.ParamName, util.ArraySuffix)] = strings.TrimSuffix(debugHeaderArrayParam, util.CollectionFormat[v.CollectionFormat])
	}
}

func assemblePathSwaggerThree(ctx *model.Context, innerParam meta.InnerParam, pathParams, debugPathParams map[string]string) {
	var headerArrayParam string
	var debugHeaderArrayParam string
	for paramKey, paramValue := range ctx.PathParams {
		tempKey := model.ReplaceLastDigits(paramKey)
		if tempKey != innerParam.ParamName {
			continue
		}
		for styleKey, styleValue := range util.StyleMap {
			if innerParam.Style == styleKey {
				headerArrayParam += paramValue.Value + styleValue
				debugHeaderArrayParam += model.ValueForDebug(paramValue) + styleValue
			}
		}
		if innerParam.Style == util.SwaggerThreeMatrixStyle && innerParam.Explode {
			headerArrayParam += strings.TrimSuffix(tempKey, util.ArraySuffix) + util.EqualSign + paramValue.Value + util.Semicolon
			debugHeaderArrayParam += strings.TrimSuffix(tempKey, util.ArraySuffix) + util.EqualSign + model.ValueForDebug(paramValue) + util.Semicolon
		} else if innerParam.Style == util.SwaggerThreeMatrixStyle && !innerParam.Explode {
			headerArrayParam += paramValue.Value + util.Comma
			debugHeaderArrayParam += model.ValueForDebug(paramValue) + util.Comma
		}
	}
	if headerArrayParam == util.NullString {
		return
	}
	for styleKey, styleVal := range util.StyleMap {
		if innerParam.Style == styleKey {
			pathParams[strings.TrimSuffix(innerParam.ParamName, util.ArraySuffix)] = strings.TrimSuffix(headerArrayParam, styleVal)
			debugPathParams[strings.TrimSuffix(innerParam.ParamName, util.ArraySuffix)] = strings.TrimSuffix(debugHeaderArrayParam, styleVal)
		}
	}

	if innerParam.Style == util.SwaggerThreeMatrixStyle {
		if innerParam.Explode {
			pathParams[strings.TrimSuffix(innerParam.ParamName, util.ArraySuffix)] = strings.TrimSuffix(headerArrayParam, util.Semicolon)
			debugPathParams[strings.TrimSuffix(innerParam.ParamName, util.ArraySuffix)] = strings.TrimSuffix(debugHeaderArrayParam, util.Semicolon)
		} else {
			pathParams[strings.TrimSuffix(innerParam.ParamName, util.ArraySuffix)] = strings.TrimSuffix(innerParam.ParamName, util.ArraySuffix) + util.EqualSign + strings.TrimSuffix(headerArrayParam, util.Comma)
			debugPathParams[strings.TrimSuffix(innerParam.ParamName, util.ArraySuffix)] = strings.TrimSuffix(innerParam.ParamName, util.ArraySuffix) + util.EqualSign + strings.TrimSuffix(debugHeaderArrayParam, util.Comma)
		}
	}
}

func buildCookie(ctx *model.Context, cliRequest *meta.CLIRequest) error {
	if ctx.HaveParsedJsonInput() && ctx.Command.JsonInputInfo.JsonContent.Cookie != nil {
		for cKey, cValue := range ctx.Command.JsonInputInfo.JsonContent.Cookie {
			val, err := util.InterfaceToString(cKey, cValue)
			if err != nil {
				return err
			}
			err = executionWhenCustomInJsonInput(ctx, val, false)
			if err != nil {
				return err
			}
			cliRequest.Cookie[cKey] = &meta.UserParamValue{Value: val, IsCustom: false, IsEncrypt: false, HasParsed: true}
		}
		return nil
	}
	return getRequestCookie(ctx, cliRequest)
}

func getRequestCookie(ctx *model.Context, cliRequest *meta.CLIRequest) error {
	if len(ctx.CookieParams) <= 0 {
		return nil
	}
	for _, v := range ctx.Command.Definition.Params {
		if v.Position != model.ParamPositionCookie {
			continue
		}
		if model.ParamTypeIsItem(v.ParamType) {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_UNKNOW_TYPE_ERROR, v.ParamName))
		}
		assembleCookieBasicParam(ctx, v, cliRequest)
	}
	return nil
}

func assembleCookieBasicParam(ctx *model.Context, v meta.InnerParam, cliRequest *meta.CLIRequest) {
	paramValue, ok := ctx.CookieParams[v.ParamName]
	if ok {
		cliRequest.Cookie[v.ParamName] = paramValue
	}
}

// 给path中的变量赋值
func assignmentToPath(source string, params map[string]string) string {
	for k, v := range params {
		if strings.Contains(source, "{{"+k+"}}") {
			source = strings.ReplaceAll(source, "{{"+k+"}}", v)
		}
	}
	return source
}

func isPathValid(path string) error {
	pathSplits := strings.Split(path, "{{")
	if len(pathSplits) <= 1 {
		if strings.Contains(path, "{") {
			return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARSE_PATH_FAILED_ERROR, path))
		}
		return nil
	}
	paramName := strings.Split(pathSplits[1], "}}")
	if len(paramName) > 1 {
		return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, paramName[0]))
	}
	return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARSE_PATH_FAILED_ERROR, path))
}
