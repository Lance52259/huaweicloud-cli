// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package cli

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
	"io"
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
		body = io.NopCloser(bytes.NewBuffer([]byte(util.NullString)))
	}

	return body, nil
}

func buildEndpointAndHostList(ctx *model.Context, cliRequest *model.CLIRequest) {
	endpointKey, endpointValue := config.GetReservedParamValue(ctx.Options, config.EndpointWithCli)
	if len(endpointKey) > 0 {
		cliRequest.Endpoint = endpointValue.Value
		cliRequest.HostList = []string{cliRequest.Endpoint}
		ctx.DebugRequest.HostList = []string{model.ValueForDebug(endpointValue)}
		return
	}
	ctx.DebugRequest.HostList = cliRequest.HostList
}

func buildPath(ctx *model.Context, cliRequest *model.CLIRequest, regionValue *common.InputParam) error {
	if !strings.Contains(cliRequest.Path, "{{") {
		ctx.DebugRequest.Path = cliRequest.Path
		return nil
	}
	pathParams := make(map[string]string, strings.Count(cliRequest.Path, "{{"))
	debugPathParams := make(map[string]string, strings.Count(cliRequest.Path, "{{"))
	if ctx.HaveParsedJsonInput() && ctx.Command.JsonInputInfo.Content.Path != nil {
		result, err := assembleJsonInputParams(ctx, ctx.Command.JsonInputInfo.Content.Path)
		if err != nil {
			return err
		}
		ctx.PathParams = result
	}
	if err := buildPathParams(ctx, pathParams, debugPathParams); err != nil {
		return err
	}

	// 使用用户输入的project-id或配置文件中的project_id处理路径中的{{project_id}}参数
	if strings.Contains(cliRequest.Path, "{{project_id}}") && config.IsKeyEmpty(pathParams, model.ApiParamProjectId) {
		if err := getProjectIdFromCtx(ctx, pathParams, debugPathParams, regionValue); err != nil {
			return err
		}
	}

	// 使用用户输入的domain-id或配置文件中的domain_id处理路径中的{{domain_id}}参数
	if strings.Contains(cliRequest.Path, "{{domain_id}}") && config.IsKeyEmpty(pathParams, apiParamDomainId) && config.IsGlobalService {
		if err := getDomainIdFromCtx(ctx, pathParams, debugPathParams); err != nil {
			return err
		}
	}
	ctx.DebugRequest.Path = assignToPath(cliRequest.Path, debugPathParams)
	cliRequest.Path = assignToPath(cliRequest.Path, pathParams)
	return isPathValid(cliRequest.Path)
}

func buildPathParams(ctx *model.Context, pathParams, debugPathParams map[string]string) error {
	var err error
	for _, p := range ctx.Command.Params {
		if p.Position != model.ParamPositionPath {
			continue
		}
		if model.IsArrayParamType(p.ParamType) {
			err = assignPathArrayParam(ctx, p, pathParams, debugPathParams)
		} else {
			err = assignPathBasicParam(ctx, p, pathParams, debugPathParams)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func assignPathArrayParam(ctx *model.Context, p common.InnerParam, pathParams, debugPathParams map[string]string) error {
	paths := make([]string, 0)
	debugPaths := make([]string, 0)
	for paramKey, paramValue := range ctx.PathParams {
		if isMatchedNonBodyParam(p, paramValue, paramKey) {
			paths = append(paths, paramValue.Value)
			debugPaths = append(debugPaths, model.ValueForDebug(paramValue))
		}
	}
	if len(paths) == 0 {
		if requiredParamMissed(p, ctx.Command.ServiceCategory) {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, p.ParamName))
		}
		return nil
	}
	name := strings.TrimSuffix(p.ParamName, util.Separator+util.ParamArray)
	if supportSwag3StyleArrayRender(p) {
		if pathStr := swag3StyleArrayRender(paths, name, p.Style, p.Explode); pathStr != util.NullString {
			pathParams[name] = pathStr
			debugPathParams[name] = swag3StyleArrayRender(debugPaths, name, p.Style, p.Explode)
			return nil
		}
	} else if supportSwag2CollectionFormatArrayRender(p) {
		if pathStr := swag2CollectionFormatArrayRender(paths, name, p.CollectionFormat); pathStr != util.NullString {
			pathParams[name] = pathStr
			debugPathParams[name] = swag2CollectionFormatArrayRender(debugPaths, name, p.CollectionFormat)
			return nil
		}
	}
	// 无格式要求或格式不正确时,Swag2默认:collectionFormat=csv,Swag3默认:style=simple,explode=false,故以"value1,value2,value3"的格式返回
	pathParams[name] = strings.Join(paths, util.Comma)
	debugPathParams[name] = strings.Join(debugPaths, util.Comma)
	return nil
}

func supportSwag3StyleArrayRender(p common.InnerParam) bool {
	// 参考:https://github.com/OAI/OpenAPI-Specification/blob/3.1.0/versions/3.1.0.md#fixed-fields-10
	switch p.Position {
	case model.ParamPositionHeader:
		return p.Style == util.Swag3StyleSimple
	case model.ParamPositionPath:
		return p.Style == util.Swag3StyleMatrix || p.Style == util.Swag3StyleLabel || p.Style == util.Swag3StyleSimple
	case model.ParamPositionQuery:
		return p.Style == util.Swag3StyleForm || p.Style == util.Swag3StyleSpaceDelimited || p.Style == util.Swag3StylePipeDelimited
	case model.ParamPositionCookie:
		return p.Style == util.Swag3StyleForm
	default:
		return false
	}
}

func supportSwag2CollectionFormatArrayRender(p common.InnerParam) bool {
	// 参考:https://github.com/OAI/OpenAPI-Specification/blob/main/versions/2.0.md#fixed-fields-7
	switch p.Position {
	case model.ParamPositionHeader, model.ParamPositionPath:
		return p.CollectionFormat == util.Swag2CollectionFormatCSV ||
			p.CollectionFormat == util.Swag2CollectionFormatSSV ||
			p.CollectionFormat == util.Swag2CollectionFormatTSV ||
			p.CollectionFormat == util.Swag2CollectionFormatPipes
	case model.ParamPositionQuery, model.ParamPositionFormData:
		return p.CollectionFormat == util.Swag2CollectionFormatCSV ||
			p.CollectionFormat == util.Swag2CollectionFormatSSV ||
			p.CollectionFormat == util.Swag2CollectionFormatTSV ||
			p.CollectionFormat == util.Swag2CollectionFormatPipes ||
			p.CollectionFormat == util.Swag2CollectionFormatMulti
	default:
		return false
	}
}

func assignPathBasicParam(ctx *model.Context, p common.InnerParam, pathParams, debugPathParams map[string]string) error {
	if paramValue, ok := ctx.PathParams[p.ParamName]; ok {
		pathParams[p.ParamName] = paramValue.Value
		debugPathParams[p.ParamName] = model.ValueForDebug(paramValue)
	} else if requiredParamMissed(p, ctx.Command.ServiceCategory) {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, p.ParamName))
	}
	return nil
}

// 从ctx的projectIdParam和profile中获取project_id参数
func getProjectIdFromCtx(ctx *model.Context, pathParams, debugPathParams map[string]string, regionValue *common.InputParam) error {
	if isSpecialCategory(ctx.Command.ServiceCategory) {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, model.ApiParamProjectId))
	}
	if ctx.ProjectIdParam != nil && ctx.ProjectIdParam.Value != util.NullString {
		pathParams[model.ApiParamProjectId] = ctx.ProjectIdParam.Value
		debugPathParams[model.ApiParamProjectId] = model.ValueForDebug(ctx.ProjectIdParam)
	} else {
		// token模式、用户名密码模式调用时，在生成token或切换token的过程中生成projectId，所以在此处获取
		if ctx.Command.Profile.ProjectId == util.NullString && ctx.Command.Profile.AuthMode == common.XAuthToken {
			setProjectIdByRemote(ctx, regionValue)
		}
		if len(ctx.Command.Profile.ProjectId) == 0 {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, model.ApiParamProjectId))
		}
		pathParams[model.ApiParamProjectId] = ctx.Command.Profile.ProjectId
		debugPathParams[model.ApiParamProjectId] = ctx.Command.Profile.ProjectId
	}
	return nil
}

// 从ctx的domainIdParam和profile中获取domain_id参数
func getDomainIdFromCtx(ctx *model.Context, pathParams, debugPathParams map[string]string) error {
	if ctx.DomainIdParam != nil && ctx.DomainIdParam.Value != util.NullString {
		pathParams[apiParamDomainId] = ctx.DomainIdParam.Value
		debugPathParams[apiParamDomainId] = model.ValueForDebug(ctx.DomainIdParam)
	} else {
		if len(ctx.Command.Profile.DomainId) == 0 {
			setDomainIdByRemote(ctx)
			if len(ctx.Command.Profile.DomainId) == 0 {
				return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, apiParamDomainId))
			}
		}
		pathParams[apiParamDomainId] = ctx.Command.Profile.DomainId
		debugPathParams[apiParamDomainId] = ctx.Command.Profile.DomainId
	}
	return nil
}

// 处理原jsonInput中的数据，若该数据为custom值，询问用户是否原样处理or退出
func assembleJsonInputParams(ctx *model.Context, jsonParams map[string]interface{}) (common.InputParams, error) {
	result := make(common.InputParams, len(jsonParams))
	for k, v := range jsonParams {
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
			result[k] = &common.InputParam{Value: val, IsCustom: false, IsEncrypt: false, HasParsed: true}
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

			result[fmt.Sprintf("%s.%v", k, i+1)] = &common.InputParam{Value: val, IsCustom: false, IsEncrypt: false, HasParsed: true}
		}
	}
	return result, nil
}

func buildQuery(ctx *model.Context, cliRequest *model.CLIRequest) error {
	if ctx.HaveParsedJsonInput() && ctx.Command.JsonInputInfo.Content.Query != nil {
		result, err := assembleJsonInputParams(ctx, ctx.Command.JsonInputInfo.Content.Query)
		if err != nil {
			return err
		}
		ctx.QueryParams = result
	}
	queryStr, debugQueryStr, err := buildQueryParams(ctx)
	if err != nil {
		return err
	}
	if len(queryStr) == 0 {
		return nil
	}
	cliRequest.Query = util.QuestionMark + queryStr[1:]
	ctx.DebugRequest.Query = util.QuestionMark + debugQueryStr[1:]
	return nil
}

func buildQueryParams(ctx *model.Context) (result string, debugResult string, err error) {
	var queryStr string
	var debugQueryStr string
	for _, p := range ctx.Command.Params {
		if p.Position != model.ParamPositionQuery {
			continue
		}
		if model.IsArrayParamType(p.ParamType) {
			queryStr, debugQueryStr, err = assignQueryArrayParam(ctx, p)
		} else {
			queryStr, debugQueryStr, err = assignQueryBasicParam(ctx, p)
		}
		if err != nil {
			return
		}
		result += queryStr
		debugResult += debugQueryStr
	}
	return
}

func assignQueryArrayParam(ctx *model.Context, p common.InnerParam) (queryStr string, debugQueryStr string, err error) {
	queries := make([]string, 0)
	debugQueries := make([]string, 0)
	for paramKey, paramValue := range ctx.QueryParams {
		if isMatchedNonBodyParam(p, paramValue, paramKey) {
			queries = append(queries, paramValue.Value)
			debugQueries = append(debugQueries, model.ValueForDebug(paramValue))
		}
	}
	if len(queries) == 0 {
		if requiredParamMissed(p, ctx.Command.ServiceCategory) {
			err = util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, p.ParamName))
		}
		return
	}
	name := strings.TrimSuffix(p.ParamName, util.Separator+util.ParamArray)
	if supportSwag3StyleArrayRender(p) {
		if queryStr = swag3QueryStyleArrayRender(queries, name, p.Style, p.Explode); queryStr != util.NullString {
			return queryStr, swag3QueryStyleArrayRender(debugQueries, name, p.Style, p.Explode), nil
		}
	} else if supportSwag2CollectionFormatArrayRender(p) {
		if queryStr = swag2QueryCollectionFormatArrayRender(queries, name, p.CollectionFormat); queryStr != util.NullString {
			return queryStr, swag2QueryCollectionFormatArrayRender(debugQueries, name, p.CollectionFormat), nil
		}
	}
	// 无格式要求或格式不正确时,Swag2默认:collectionFormat=csv(也支持multi),Swag3默认:style=form,explode=true,故以"&key=value1&key=value2&key=value3"的格式返回
	namePrefix := resource.AddSign + name + util.EqualSign
	return namePrefix + strings.Join(queries, namePrefix), namePrefix + strings.Join(debugQueries, namePrefix), nil
}

// swagger3根据Style渲染query的array类型的数据
func swag3QueryStyleArrayRender(values []string, name, style string, explode bool) string {
	// 参考:https://swagger.io/docs/specification/serialization/
	switch style {
	case util.Swag3StyleForm:
		if explode {
			// &name=value1&name=value2&name=value3
			return resource.AddSign + name + util.EqualSign + strings.Join(values, resource.AddSign+name+util.EqualSign)
		}
		// &name=value1,value2,value3
		return resource.AddSign + name + util.EqualSign + strings.Join(values, util.Comma)
	case util.Swag3StyleSpaceDelimited:
		if explode {
			// &name=value1&name=value2&name=value3
			return resource.AddSign + name + util.EqualSign + strings.Join(values, resource.AddSign+name+util.EqualSign)
		}
		// &name=value1%20value2%20value3
		return resource.AddSign + name + util.EqualSign + strings.Join(values, util.SpaceUrlEncodeStr)
	case util.Swag3StylePipeDelimited:
		if explode {
			// &name=value1&name=value2&name=value3
			return resource.AddSign + name + util.EqualSign + strings.Join(values, resource.AddSign+name+util.EqualSign)
		}
		// &name=value1|value2|value3
		return resource.AddSign + name + util.EqualSign + strings.Join(values, util.VerticalLine)
	}
	return util.NullString
}

// swagger2根据CollectionFormat渲染query的array类型的数据
func swag2QueryCollectionFormatArrayRender(values []string, name, collectionFormat string) string {
	// 参考:https://github.com/OAI/OpenAPI-Specification/blob/main/versions/2.0.md#fixed-fields-7
	switch collectionFormat {
	case util.Swag2CollectionFormatCSV:
		// &name=value1,value2
		return resource.AddSign + name + util.EqualSign + strings.Join(values, util.Comma)
	case util.Swag2CollectionFormatSSV:
		// &name=value1 value2
		return resource.AddSign + name + util.EqualSign + strings.Join(values, util.OneSpaceStr)
	case util.Swag2CollectionFormatTSV:
		// &name=value1\tvalue2
		return resource.AddSign + name + util.EqualSign + strings.Join(values, util.Tabs)
	case util.Swag2CollectionFormatPipes:
		// &name=value1|value2
		return resource.AddSign + name + util.EqualSign + strings.Join(values, util.VerticalLine)
	case util.Swag2CollectionFormatMulti:
		// &name=value1&name=value2
		return resource.AddSign + name + util.EqualSign + strings.Join(values, resource.AddSign+name+util.EqualSign)
	}
	return util.NullString
}

func assignQueryBasicParam(ctx *model.Context, p common.InnerParam) (queryStr string, debugQueryStr string, err error) {
	if paramValue, ok := ctx.QueryParams[p.ParamName]; ok {
		queryStr = resource.AddSign + p.ParamName + util.EqualSign + paramValue.Value
		debugQueryStr = resource.AddSign + p.ParamName + util.EqualSign + model.ValueForDebug(paramValue)
	} else if requiredParamMissed(p, ctx.Command.ServiceCategory) {
		err = util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, p.ParamName))
	}
	return
}

func buildReqCookies(cookies common.InputParams, request *http.Request) {
	for cKey, cValue := range cookies {
		request.AddCookie(&http.Cookie{Name: cKey, Value: strings.TrimPrefix(cValue.Value, cKey+util.EqualSign), HttpOnly: true})
	}
}

func buildReqContentType(preRequest *model.CLIRequest, request *http.Request) {
	if getContentTypeParam(preRequest.Headers) {
		return
	}
	if preRequest.ContentType == util.NullString {
		request.Header.Add(util.HeaderContentType, model.JsonContentType)
	} else {
		request.Header.Add(util.HeaderContentType, preRequest.ContentType)
	}
}

func buildBody(bodyParams common.InputParams, bodyTemplate map[string]interface{}) (map[string]interface{}, error) {
	if len(bodyParams) == 0 {
		return map[string]interface{}{}, nil
	}
	var sortBodyParams []string
	for paramKey := range bodyParams {
		sortBodyParams = append(sortBodyParams, paramKey)
	}
	// 排序
	sort.Sort(model.ParamNames(sortBodyParams))
	targetBody, err := buildBodyInner(bodyParams, sortBodyParams, bodyTemplate)
	if err != nil {
		return nil, err
	}
	if bodyMap, ok := targetBody.(map[string]interface{}); ok {
		return bodyMap, nil
	}
	util.CLIDebug("The target request body is not a map.")
	return nil, util.CliTagError(util.GetMessage(util.MSG_META_BODY_STR_PARSE_FAILED_ERROR))
}

// swagger3根据Style属性渲染array类型的数据
func swag3StyleArrayRender(values []string, name, style string, explode bool) string {
	// 参考:https://github.com/OAI/OpenAPI-Specification/blob/3.1.0/versions/3.1.0.md#styleValues
	switch style {
	case util.Swag3StyleMatrix:
		if explode {
			// ;name=value1;name=value2;name=value3
			return util.Semicolon + name + util.EqualSign + strings.Join(values, util.Semicolon+name+util.EqualSign)
		}
		// ;name=value1,value2,value3
		return util.Semicolon + name + util.EqualSign + strings.Join(values, util.Comma)
	case util.Swag3StyleLabel:
		if explode {
			// .value1.value2.value3
			return util.Separator + strings.Join(values, util.Separator)
		}
		// .value1,value2,value3
		return util.Separator + strings.Join(values, util.Comma)
	case util.Swag3StyleForm:
		if explode {
			// name=value1&name=value2&name=value3
			return name + util.EqualSign + strings.Join(values, resource.AddSign+name+util.EqualSign)
		}
		// name=value1,value2,value3
		return name + util.EqualSign + strings.Join(values, util.Comma)
	case util.Swag3StyleSimple:
		// value1,value2,value3
		return strings.Join(values, util.Comma)
	case util.Swag3StyleSpaceDelimited:
		if !explode {
			// value1%20value2%20value3
			return strings.Join(values, util.SpaceUrlEncodeStr)
		}
	case util.Swag3StylePipeDelimited:
		if !explode {
			// value1|value2|value3
			return strings.Join(values, util.VerticalLine)
		}
	}
	return util.NullString
}

// swagger2根据CollectionFormat属性渲染array类型的数据
func swag2CollectionFormatArrayRender(values []string, name, collectionFormat string) string {
	// 参考:https://github.com/OAI/OpenAPI-Specification/blob/main/versions/2.0.md#fixed-fields-7
	switch collectionFormat {
	case util.Swag2CollectionFormatCSV:
		// value1,value2
		return strings.Join(values, util.Comma)
	case util.Swag2CollectionFormatSSV:
		// value1 value2
		return strings.Join(values, util.OneSpaceStr)
	case util.Swag2CollectionFormatTSV:
		// value1\tvalue2
		return strings.Join(values, util.Tabs)
	case util.Swag2CollectionFormatPipes:
		// value1|value2
		return strings.Join(values, util.VerticalLine)
	case util.Swag2CollectionFormatMulti:
		// name=value1&name=value2
		return name + util.EqualSign + strings.Join(values, resource.AddSign+name+util.EqualSign)
	}
	return util.NullString
}

// 判断当前参数是否匹配目标参数,非body参数只允许完全匹配
func isMatchedNonBodyParam(targetParam common.InnerParam, paramValue *common.InputParam, paramKey string) bool {
	if model.IsTotalMatch(paramValue.MatchedApiType) {
		return paramValue.MatchedApiParam.ParamName == targetParam.ParamName
	}
	return model.IsTotalMatch(model.GetMatchTypeBySplits(targetParam, paramKey))
}

func buildRequestBody(ctx *model.Context, cliRequest *model.CLIRequest) error {
	if ctx.HaveParsedJsonInput() && ctx.Command.JsonInputInfo.Content.Body != nil {
		bodyStr, err := util.ConvertMapToJsonStr(ctx.Command.JsonInputInfo.Content.Body)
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

	requestBody, err := getRequestTemplateBody(ctx.Command.Request)
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_REQUEST_BODY_PARSE_ERROR, err.Error()))
	}

	if requestBody == nil {
		return err
	}

	cliRequest.BodyMap, err = buildBody(ctx.BodyParams, requestBody)
	if err != nil {
		return err
	}
	if strings.Contains(cliRequest.ContentType, resource.XmlContentType) {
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
	return nil
}

func getRequestTemplateBody(cliReq model.CLIRequest) (map[string]interface{}, error) {
	body, err := model.GetRequestTemplateBody(cliReq)
	if err != nil {
		return nil, err
	}
	if body == nil {
		return nil, nil
	}
	return map[string]interface{}{resource.TagBody: body}, nil
}

func buildFormData(ctx *model.Context, cliRequest *model.CLIRequest) error {
	// 解析jsonInput中的formData字段
	var err error
	if ctx.HaveParsedJsonInput() && ctx.Command.JsonInputInfo.Content.FormData != nil {
		result, err := assembleJsonInputParams(ctx, ctx.Command.JsonInputInfo.Content.FormData)
		if err != nil {
			return err
		}
		ctx.FormData = result
	}
	if len(ctx.FormData) == 0 {
		return nil
	}

	formDataBuff := &bytes.Buffer{}
	mpWriter := multipart.NewWriter(formDataBuff)
	if err = buildFormDataParams(ctx, mpWriter); err != nil {
		return err
	}
	if err = mpWriter.Close(); err != nil {
		return util.CliTagError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, util.NullString, err.Error()))
	}
	cliRequest.ContentType = mpWriter.FormDataContentType()
	cliRequest.Body = formDataBuff
	return nil
}

func buildFormDataParams(ctx *model.Context, mpWriter *multipart.Writer) error {
	var err error
	for _, p := range ctx.Command.Params {
		if p.Position != model.ParamPositionFormData {
			continue
		}
		if model.IsArrayParamType(p.ParamType) {
			err = assignFormDataArrayParam(ctx, mpWriter, p)
		} else {
			err = assignFormDataBasicParam(ctx, mpWriter, p)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func assignFormDataArrayParam(ctx *model.Context, mpWriter *multipart.Writer, p common.InnerParam) error {
	formData := make([]string, 0)
	for paramKey, paramValue := range ctx.FormData {
		if isMatchedNonBodyParam(p, paramValue, paramKey) {
			formData = append(formData, model.ValueForDebug(paramValue))
		}
	}
	if len(formData) == 0 {
		if requiredParamMissed(p, ctx.Command.ServiceCategory) {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, p.ParamName))
		}
		return nil
	}
	if model.GetArrayParamType(p.ParamType) == string(model.FileType) {
		// swagger2规范:array数组中不允许定义file类型的参数
		return nil
	}
	name := strings.TrimSuffix(p.ParamName, util.Separator+util.ParamArray)
	var formDataStr string
	// 仅Swagger2支持参数位置为formData
	if supportSwag2CollectionFormatArrayRender(p) {
		formDataStr = swag2CollectionFormatArrayRender(formData, name, p.CollectionFormat)
	}
	if formDataStr == util.NullString {
		// 无格式要求或格式不正确时,Swag2默认为csv,故要以"value1,value2,value3"的格式返回
		formDataStr = strings.Join(formData, util.Comma)
	}
	if err := mpWriter.WriteField(name, formDataStr); err != nil {
		return util.CliTagError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, name, err.Error()))
	}
	return nil
}

func assignFormDataBasicParam(ctx *model.Context, mpWriter *multipart.Writer, p common.InnerParam) error {
	if paramValue, ok := ctx.FormData[p.ParamName]; ok {
		if p.ParamType == string(model.FileType) {
			return buildFileFormDataParams(mpWriter, p.ParamName, paramValue)
		}
		if err := mpWriter.WriteField(p.ParamName, valueForDryRun(paramValue)); err != nil {
			return util.CliTagError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, p.ParamName, err.Error()))
		}
	} else if requiredParamMissed(p, ctx.Command.ServiceCategory) {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, p.ParamName))
	}
	return nil
}

func buildFileFormDataParams(mpWriter *multipart.Writer, fileParamKey string, paramValue *common.InputParam) error {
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
func buildRequestWhenDryRun(request *http.Request, preRequest *model.CLIRequest, url string, write io.Writer) {
	util.InfoWrite(write, util.GetMessage(util.MSG_SKIP_INVOKE_IN_DRYRUN_MODE_TIPS))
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
		util.UnicodeAndPrintPrettyJson(write, bodyStr)
	} else if bodyStr, ok := preRequest.Body.([]uint8); ok && len(bodyStr) > 0 && strings.Contains(preRequest.ContentType, resource.XmlContentType) {
		fmt.Println()
		fmt.Println(string(bodyStr))
	}
}

func buildHeader(ctx *model.Context, cliRequest *model.CLIRequest) error {
	if ctx.HaveParsedJsonInput() && ctx.Command.JsonInputInfo.Content.Header != nil {
		result, err := assembleJsonInputParams(ctx, ctx.Command.JsonInputInfo.Content.Header)
		if err != nil {
			return err
		}
		ctx.HeaderParams = result
	}
	return buildHeaderParams(ctx, cliRequest)
}

func buildHeaderParams(ctx *model.Context, cliReq *model.CLIRequest) error {
	var err error
	for _, p := range ctx.Command.Params {
		if p.Position != model.ParamPositionHeader {
			continue
		}
		if model.IsArrayParamType(p.ParamType) {
			err = assignHeaderArrayParam(ctx, p, cliReq)
		} else {
			err = assignHeaderBasicParam(ctx, p, cliReq)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func assignHeaderArrayParam(ctx *model.Context, p common.InnerParam, cliReq *model.CLIRequest) error {
	headers := make([]string, 0)
	for paramKey, paramValue := range ctx.HeaderParams {
		if isMatchedNonBodyParam(p, paramValue, paramKey) {
			headers = append(headers, valueForDryRun(paramValue))
		}
	}
	if len(headers) == 0 {
		if requiredParamMissed(p, ctx.Command.ServiceCategory) {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, p.ParamName))
		}
		return nil
	}
	name := strings.TrimSuffix(p.ParamName, util.Separator+util.ParamArray)
	var headerStr string
	if supportSwag3StyleArrayRender(p) {
		headerStr = swag3StyleArrayRender(headers, name, p.Style, p.Explode)
	} else if supportSwag2CollectionFormatArrayRender(p) {
		headerStr = swag2CollectionFormatArrayRender(headers, name, p.CollectionFormat)
	}
	if headerStr == util.NullString {
		// 无格式要求或格式不正确时,Swag2默认:collectionFormat=csv,Swag3默认:style=simple,故以"value1,value2,value3"的格式返回
		headerStr = strings.Join(headers, util.Comma)
	}
	cliReq.Headers[name] = &common.InputParam{Value: headerStr, IsCustom: false, IsEncrypt: false, HasParsed: true}
	return nil
}

func assignHeaderBasicParam(ctx *model.Context, p common.InnerParam, cliRequest *model.CLIRequest) error {
	if paramValue, ok := ctx.HeaderParams[p.ParamName]; ok {
		cliRequest.Headers[p.ParamName] = paramValue
	} else if requiredParamMissed(p, ctx.Command.ServiceCategory) {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, p.ParamName))
	}
	return nil
}

func buildCookie(ctx *model.Context, cliRequest *model.CLIRequest) error {
	if ctx.HaveParsedJsonInput() && ctx.Command.JsonInputInfo.Content.Cookie != nil {
		result, err := assembleJsonInputParams(ctx, ctx.Command.JsonInputInfo.Content.Cookie)
		if err != nil {
			return err
		}
		ctx.CookieParams = result
	}
	return buildCookieParams(ctx, cliRequest)
}

func buildCookieParams(ctx *model.Context, cliRequest *model.CLIRequest) error {
	var err error
	for _, p := range ctx.Command.Params {
		if p.Position != model.ParamPositionCookie {
			continue
		}
		if model.IsArrayParamType(p.ParamType) {
			err = assignCookieArrayParam(ctx, p, cliRequest)
		} else {
			err = assignCookieBasicParam(ctx, p, cliRequest)
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func assignCookieArrayParam(ctx *model.Context, p common.InnerParam, cliRequest *model.CLIRequest) error {
	cookies := make([]string, 0)
	for paramKey, paramValue := range ctx.CookieParams {
		if isMatchedNonBodyParam(p, paramValue, paramKey) {
			cookies = append(cookies, valueForDryRun(paramValue))
		}
	}
	if len(cookies) == 0 {
		if requiredParamMissed(p, ctx.Command.ServiceCategory) {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, p.ParamName))
		}
		return nil
	}
	name := strings.TrimSuffix(p.ParamName, util.Separator+util.ParamArray)
	// 仅Swagger3支持参数位置为cookie
	if supportSwag3StyleArrayRender(p) {
		if cookieStr := swag3StyleArrayRender(cookies, name, p.Style, p.Explode); cookieStr != util.NullString {
			cliRequest.Cookie[name] = &common.InputParam{Value: cookieStr, HasParsed: true}
			return nil
		}
	}
	// 无格式要求或格式不正确时,Swag3默认:style=form,故以"key=value1,value2,value3"的格式返回
	cliRequest.Cookie[name] = &common.InputParam{Value: name + util.EqualSign + strings.Join(cookies, util.Comma), HasParsed: true}
	return nil
}

func assignCookieBasicParam(ctx *model.Context, p common.InnerParam, cliRequest *model.CLIRequest) error {
	if paramValue, ok := ctx.CookieParams[p.ParamName]; ok {
		cliRequest.Cookie[p.ParamName] = &common.InputParam{Value: p.ParamName + util.EqualSign + valueForDryRun(paramValue), HasParsed: true}
	} else if requiredParamMissed(p, ctx.Command.ServiceCategory) {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, p.ParamName))
	}
	return nil
}

// 给path中的变量赋值
func assignToPath(source string, params map[string]string) string {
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
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARSE_PATH_FAILED_ERROR, path))
		}
		return nil
	}
	paramName := strings.Split(pathSplits[1], "}}")
	if len(paramName) > 1 {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, paramName[0]))
	}
	return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARSE_PATH_FAILED_ERROR, path))
}
