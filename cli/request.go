// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "bytes"
    "encoding/xml"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "mime/multipart"
    "net/http"
    "os"
    "path/filepath"
    "sort"
    "strings"
)

func (ctx *Context) buildEndpoint(cliRequest *meta.CLIRequest) {
    endpointKey, endpointValue := config.GetReservedParamValue(ctx.options, config.EndpointWithCli)
    if len(endpointKey) > 0 {
        cliRequest.Endpoint = endpointValue.Value
        if endpointValue.IsEncrypt {
            ctx.debugRequest.Endpoint = util.AnonymousString
        } else {
            ctx.debugRequest.Endpoint = endpointValue.Value
        }
    }
}

func (ctx *Context) buildHost(cliRequest *meta.CLIRequest) {
    if !strings.EqualFold(obsServer, ctx.command.service) {
        return
    }
    bucketKey, bucketValue := config.GetReservedParamValue(ctx.headerParams, util.HeaderHost)
    if len(bucketKey) > 0 {
        strArr := strings.Split(bucketValue.Value, util.Separator)
        if util.IsSelfDefHost(bucketValue.Value) {
            cliRequest.Host = strArr[0]
            if bucketValue.IsEncrypt {
                ctx.debugRequest.Host = util.AnonymousString
            } else {
                ctx.debugRequest.Host = strArr[0]
            }
            return
        }
        cliRequest.Host = strArr[0] + util.Separator + cliRequest.Host
        if bucketValue.IsEncrypt {
            ctx.debugRequest.Host = util.AnonymousString + util.Separator + ctx.debugRequest.Host
        } else {
            ctx.debugRequest.Host = strArr[0] + util.Separator + ctx.debugRequest.Host
        }
    }
}

func (ctx *Context) buildPath(cliRequest *meta.CLIRequest, regionValue *meta.UserParamValue) error {
    if !strings.Contains(cliRequest.Path, "{{") {
        return nil
    }
    templateCtx := make(map[string]string, 10)
    debugTemplateCtx := make(map[string]string, 10)
    if ctx.haveParsedJsonInput() && ctx.command.jsonInputInfo.content.Path != nil {
        result, err := assembleJsonInputParams(ctx, ctx.command.jsonInputInfo.content.Path)
        if err != nil {
            return err
        }
        ctx.pathParams = result
    }
    if err := ctx.buildPathParams(cliRequest, templateCtx, debugTemplateCtx); err != nil {
        return err
    }

    // 使用用户输入的project-id或配置文件中的project_id处理路径中的{{project_id}}参数
    if strings.Contains(cliRequest.Path, "{{project_id}}") && config.IsKeyEmpty(templateCtx, userProjectId) {
        err := getProjectIdFromCtx(ctx, templateCtx, debugTemplateCtx, regionValue)
        if err != nil {
            return err
        }
    }

    // 使用用户输入的domain-id或配置文件中的domain_id处理路径中的{{domain_id}}参数
    if strings.Contains(cliRequest.Path, "{{domain_id}}") && config.IsKeyEmpty(templateCtx, userDomainId) && config.IsGlobalService {
        err := getDomainIdFromCtx(ctx, templateCtx, debugTemplateCtx, regionValue)
        if err != nil {
            return err
        }
    }

    cliRequest.Path = assignmentToPath(cliRequest.Path, templateCtx)
    ctx.debugRequest.Path = assignmentToPath(ctx.debugRequest.Path, debugTemplateCtx)

    return isPathValid(cliRequest.Path)
}

// 从ctx的projectIdParam和profile中获取project_id参数
func getProjectIdFromCtx(ctx *Context, templateCtx, debugTemplateCtx map[string]string, regionValue *meta.UserParamValue) error {
    if isSpecialCategory(ctx.command.serviceCategory) {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, userProjectId))
    }
    if ctx.projectIdParam != nil && ctx.projectIdParam.Value != util.NullString {
        templateCtx[userProjectId] = ctx.projectIdParam.Value
        debugTemplateCtx[userProjectId] = valueForDebug(ctx.projectIdParam)
    } else {
        // token模式、用户名密码模式调用时，在生成token或切换token的过程中生成projectId，所以在此处获取
        if ctx.profile.ProjectId == util.NullString && ctx.profile.AuthMode == meta.XAuthToken {
            setProjectIdByRemote(ctx, ctx.profile, regionValue)
        }
        if len(ctx.profile.ProjectId) == 0 {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, userProjectId))
        }
        templateCtx[userProjectId] = ctx.profile.ProjectId
        debugTemplateCtx[userProjectId] = ctx.profile.ProjectId
    }
    return nil
}

// 从ctx的domainIdParam和profile中获取domain_id参数
func getDomainIdFromCtx(ctx *Context, templateCtx, debugTemplateCtx map[string]string, regionValue *meta.UserParamValue) error {
    if ctx.domainIdParam != nil && ctx.domainIdParam.Value != util.NullString {
        templateCtx[userDomainId] = ctx.domainIdParam.Value
        debugTemplateCtx[userDomainId] = valueForDebug(ctx.domainIdParam)
    } else {
        if len(ctx.profile.DomainId) == 0 {
            setDomainIdByRemote(ctx, ctx.profile, regionValue)
            if len(ctx.profile.DomainId) == 0 {
                return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, userDomainId))
            }
        }
        templateCtx[userDomainId] = ctx.profile.DomainId
        debugTemplateCtx[userDomainId] = ctx.profile.DomainId
    }
    return nil
}

// 处理原jsonInput中的数据，若该数据为custom值，询问用户是否原样处理or退出
func assembleJsonInputParams(ctx *Context, params map[string]interface{}) (meta.UserParams, error) {
    result := make(meta.UserParams, len(params))
    for key, value := range params {
        arrayParam, ok := value.([]interface{})
        if !ok {
            val, err := util.InterfaceToString(key, value)
            if err != nil {
                return nil, err
            }
            err = executionWhenCustomInJsonInput(ctx, val, false)
            if err != nil {
                return nil, err
            }
            result[key] = &meta.UserParamValue{Value: val, IsCustom: false, IsEncrypt: false, HasParsed: true}
            continue
        }
        for i, v := range arrayParam {
            val, err := util.InterfaceToString(key, v)
            if err != nil {
                return nil, err
            }
            err = executionWhenCustomInJsonInput(ctx, val, false)
            if err != nil {
                return nil, err
            }

            result[fmt.Sprintf("%s.%v", key, i+1)] = &meta.UserParamValue{Value: val, IsCustom: false, IsEncrypt: false, HasParsed: true}
        }
    }
    return result, nil
}

func (ctx *Context) buildQuery(cliRequest *meta.CLIRequest) error {
    if ctx.haveParsedJsonInput() && ctx.command.jsonInputInfo.content.Query != nil {
        result, err := assembleJsonInputParams(ctx, ctx.command.jsonInputInfo.content.Query)
        if err != nil {
            return err
        }
        ctx.queryParams = result
    }
    queryStr, debugQueryStr, err := ctx.getRequestQuery()
    if err != nil {
        return err
    }

    if len(queryStr) == 0 {
        return nil
    }

    cliRequest.Query = "?" + queryStr[1:]
    ctx.debugRequest.Query = "?" + debugQueryStr[1:]
    return nil
}

func buildCookie(cookies meta.UserParams, request *http.Request) {
    for cookieKey, cookieValue := range cookies {
        request.AddCookie(&http.Cookie{Name: cookieKey, Value: valueForDryRun(cookieValue), HttpOnly: true})
    }
}

func buildBody(bodyParams meta.UserParams, bodyTemplate map[string]interface{}, paramLib []meta.InnerParam) (map[string]interface{}, error) {
    var tempParams []string
    for paramKey, paramValue := range bodyParams {
        tempParams = append(tempParams, fmt.Sprintf("--%s=%s", paramKey, paramValue.Value))
    }
    // 排序
    sort.Sort(UserParamSlice(tempParams))

    targetBody, err := buildBodyInner(bodyParams, tempParams, bodyTemplate, paramLib)
    if err != nil {
        return nil, err
    }
    if bodyMap, ok := targetBody.(map[string]interface{}); ok {
        return bodyMap, nil
    }
    util.CLIDebug("The target request body is not a map.")
    return nil, util.CliTagError(util.GetMessage(util.MSG_META_BODY_STR_PARSE_FAILED_ERROR))
}

func (ctx *Context) getRequestQuery() (string, string, error) {
    var result string
    var queryStr string
    var debugResult string
    var debugQueryStr string
    for _, v := range ctx.command.definition.Params {
        if v.Position != paramPositionQuery {
            continue
        }
        if len(ctx.queryParams) <= 0 && v.Required && !isInParamWhitelist(v, ctx.command.serviceCategory) {
            return util.NullString, util.NullString, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, v.ParamName))
        }
        if paramTypeIsItem(v.ParamType) {
            queryStr, debugQueryStr = ctx.assembleQueryArrayParam(v)
        } else {
            queryStr, debugQueryStr = ctx.assembleQueryBasicParam(v)
        }
        if len(queryStr) <= 0 && v.Required && !isInParamWhitelist(v, ctx.command.serviceCategory) {
            return util.NullString, util.NullString, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, v.ParamName))
        }
        result += queryStr
        debugResult += debugQueryStr
    }
    return result, debugResult, nil
}

func (ctx *Context) assembleQueryBasicParam(v meta.InnerParam) (string, string) {
    var queryStr string
    var debugQueryStr string
    paramValue, ok := ctx.queryParams[v.ParamName]
    if ok {
        queryStr += addSign + v.ParamName + util.EqualSign + paramValue.Value
        debugQueryStr += addSign + v.ParamName + util.EqualSign + valueForDebug(paramValue)
    }
    return queryStr, debugQueryStr
}

func (ctx *Context) assembleQueryArrayParam(v meta.InnerParam) (string, string) {
    var queryStr string
    var debugQueryStr string
    isSpecialArray := (v.Style == util.SwaggerThreeFormStyle && !v.Explode) || v.CollectionFormat == util.CollectionFormatCSV
    for paramKey, paramValue := range ctx.queryParams {
        tempKey := replaceLastDigits(paramKey)
        if v.ParamName == tempKey {
            if isSpecialArray {
                queryStr += paramValue.Value + util.Comma
                debugQueryStr += valueForDebug(paramValue) + util.Comma
                continue
            }
            queryStr += addSign + strings.TrimSuffix(v.ParamName, util.ArraySuffix) + util.EqualSign + paramValue.Value
            debugQueryStr += addSign + strings.TrimSuffix(v.ParamName, util.ArraySuffix) + util.EqualSign + valueForDebug(paramValue)
        }
    }
    if isSpecialArray && len(queryStr) > 0 {
        queryStr = addSign + strings.TrimSuffix(v.ParamName, util.ArraySuffix) + util.EqualSign + strings.TrimSuffix(queryStr, util.Comma)
        debugQueryStr = addSign + strings.TrimSuffix(v.ParamName, util.ArraySuffix) + util.EqualSign + strings.TrimSuffix(debugQueryStr, util.Comma)
    }
    return queryStr, debugQueryStr
}

func (ctx *Context) buildRequestBody(cliRequest *meta.CLIRequest) (err error) {
    if ctx.haveParsedJsonInput() && ctx.command.jsonInputInfo.content.Body != nil {
        bodyStr, err := util.ConvertMapToJsonStr(ctx.command.jsonInputInfo.content.Body)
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

    requestBody, err := getRequestTemplateBody(ctx.command.definition)
    if err != nil {
        return util.CliTagError(util.GetMessageWithOneParam(util.MSG_REQUEST_BODY_PARSE_ERROR, err.Error()))
    }

    if requestBody == nil {
        return
    }

    cliRequest.BodyMap, err = buildBody(ctx.bodyParams, requestBody, ctx.command.definition.Params)
    if err != nil {
        return err
    }
    if strings.Contains(cliRequest.ContentType, xmlContentType) {
        if bodyMap, ok := cliRequest.BodyMap[paramPositionBody].(map[string]interface{}); ok {
            cliRequest.Body, err = xml.MarshalIndent(ApiRequestBodyMap(bodyMap), util.NullString, util.Tabs)
        } else if bodyMap, ok := cliRequest.BodyMap[paramPositionBody].([]interface{}); ok {
            cliRequest.Body, err = xml.MarshalIndent(ApiRequestBodyItem(bodyMap), util.NullString, util.Tabs)
        } else {
            return util.CliTagError(util.GetMessage(util.MSG_XML_REQUEST_BODY_PARSE_UNKNOW_BODY_TYPE_ERROR))
        }
    } else {
        cliRequest.Body, err = util.ConvertMapToJsonStr(cliRequest.BodyMap[paramPositionBody])
    }
    if err != nil {
        return util.CliTagError(util.GetMessageWithOneParam(util.MSG_REQUEST_BODY_PARSE_ERROR, err.Error()))
    }

    return
}

func (ctx *Context) buildFormData(cliRequest *meta.CLIRequest) error {
    // 解析jsonInput中的formData字段
    if ctx.haveParsedJsonInput() && ctx.command.jsonInputInfo.content.FormData != nil {
        ctx.formData = make(meta.UserParams, len(ctx.command.jsonInputInfo.content.FormData))
        for formDataKey, formDataValue := range ctx.command.jsonInputInfo.content.FormData {
            err := executionWhenCustomInJsonInput(ctx, formDataValue, false)
            if err != nil {
                return util.UseTagError(err)
            }
            ctx.formData[formDataKey] = &meta.UserParamValue{Value: formDataValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
        }
    }
    if len(ctx.formData) == 0 {
        return nil
    }

    formDataBuff := &bytes.Buffer{}
    mpWriter := multipart.NewWriter(formDataBuff)

    if err := ctx.buildFormDataParams(mpWriter); err != nil {
        return err
    }

    if err := mpWriter.Close(); err != nil {
        return util.CliTagError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, util.NullString, err.Error()))
    }
    cliRequest.ContentType = mpWriter.FormDataContentType()
    cliRequest.Body = formDataBuff

    return nil
}

func (ctx *Context) buildFormDataParams(mpWriter *multipart.Writer) error {
    for paramKey, paramValue := range ctx.formData {
        innerParam, err := getInnerParam(paramKey, ctx.command.definition.Params)
        if err != nil {
            return util.UseTagError(err)
        }

        if innerParam.ParamType != string(fileParamType) {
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

func buildFileFormDataParams(mpWriter *multipart.Writer, paramKey string, paramValue *meta.UserParamValue) error {
    // 对文件名及文件大小进行校验
    realPath, err := util.CheckUploadFileSize(paramValue.Value, paramKey, util.MaxUploadFileSize)
    if err != nil {
        return err
    }
    formFile, formFileErr := mpWriter.CreateFormFile(paramKey, filepath.Base(realPath))
    if formFileErr != nil {
        return util.CliTagError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, paramKey, formFileErr.Error()))
    }
    file, fileErr := os.Open(realPath)
    if fileErr != nil {
        return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_FILE_CANNOT_FIND_ERROR, paramKey))
    }
    defer file.Close()
    if _, fileCopyErr := io.Copy(formFile, file); fileCopyErr != nil {
        return util.CliTagError(util.GetMessageWithTwoParam(util.MSG_REQUEST_FORMDATA_PARSE_FAILED_ERROR, paramKey, fileCopyErr.Error()))
    }
    return nil
}

// 以dry-run模式调用接口时打印当前request的信息
func buildRequestWhenDryRun(request *http.Request, preRequest *meta.CLIRequest, url string, write io.Writer) {
    util.WarnWrite(write, util.GetMessage(util.MSG_SKIP_INVOKE_IN_DRYRUN_MODE_TIP))
    util.WritePrint(write, "%s %s\n", request.Method, url)
    for k, v := range request.Header {
        if util.IsElemInSliceIgnoreCase(k, authRequestHeader) {
            if len(v) == 1 {
                util.WritePrint(write, "%s%s %s\n", k, config.Colon, util.AnonymousString)
            } else {
                util.WritePrint(write, "%s%s %s\n", k, config.Colon, strings.TrimSuffix(strings.Repeat(util.AnonymousString+util.Semicolon, len(v)), util.Semicolon))
            }
        } else {
            util.WritePrint(write, "%s%s %s\n", k, config.Colon, strings.Join(v, util.Semicolon))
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

func (ctx *Context) buildHeader(cliRequest *meta.CLIRequest) error {
    if ctx.haveParsedJsonInput() && ctx.command.jsonInputInfo.content.Header != nil {
        result, err := assembleJsonInputParams(ctx, ctx.command.jsonInputInfo.content.Header)
        if err != nil {
            return err
        }
        ctx.headerParams = result
    }
    return ctx.getRequestHeader(cliRequest)
}

func (ctx *Context) getRequestHeader(cliRequest *meta.CLIRequest) error {
    var err error
    for _, v := range ctx.command.definition.Params {
        if v.Position != paramPositionHeader {
            continue
        }
        if paramTypeIsItem(v.ParamType) {
            err = ctx.assembleHeaderArrayParam(v, cliRequest)
        } else {
            err = ctx.assembleHeaderBasicParam(v, cliRequest)
        }
        if err != nil {
            return err
        }
    }
    return nil
}

func (ctx *Context) assembleHeaderArrayParam(v meta.InnerParam, cliRequest *meta.CLIRequest) error {
    if len(v.Style) > 0 && len(v.CollectionFormat) == 0 {
        return ctx.assembleHeader(v, cliRequest, util.Comma)
    }
    return ctx.assembleHeader(v, cliRequest, util.CollectionFormat[v.CollectionFormat])
}

func (ctx *Context) assembleHeader(v meta.InnerParam, cliRequest *meta.CLIRequest, symbol string) error {
    var headerArrayValue string
    flag := false
    for paramKey, paramValue := range ctx.headerParams {
        tempKey := replaceLastDigits(paramKey)
        if tempKey == v.ParamName {
            headerArrayValue += valueForDryRun(paramValue) + symbol
            flag = true
        }
    }
    if flag {
        cliRequest.Headers[strings.TrimSuffix(v.ParamName, util.ArraySuffix)] = &meta.UserParamValue{Value: strings.TrimSuffix(headerArrayValue, symbol), IsCustom: false, IsEncrypt: false, HasParsed: true}
    }
    if !flag && v.Required && !isInParamWhitelist(v, ctx.command.serviceCategory) {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, v.ParamName))
    }
    return nil
}

func (ctx *Context) assembleHeaderBasicParam(v meta.InnerParam, cliRequest *meta.CLIRequest) error {
    paramValue, ok := ctx.headerParams[v.ParamName]
    if ok {
        cliRequest.Headers[v.ParamName] = paramValue
        ctx.debugRequest.Headers[v.ParamName] = paramValue
    }
    if !ok && v.Required && !isInParamWhitelist(v, ctx.command.serviceCategory) {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, v.ParamName))
    }
    return nil
}

func (ctx *Context) buildPathParams(cliRequest *meta.CLIRequest, templateCtx, debugTemplateCtx map[string]string) error {
    for _, v := range ctx.command.definition.Params {
        if v.Position != paramPositionPath {
            continue
        }
        if paramTypeIsItem(v.ParamType) {
            ctx.assemblePathArrayParam(v, templateCtx, debugTemplateCtx)
        } else {
            ctx.assemblePathBasicParam(v, templateCtx, debugTemplateCtx)
        }
        if _, ok := templateCtx[strings.TrimSuffix(v.ParamName, util.ArraySuffix)]; !ok && v.Required && !isInParamWhitelist(v, ctx.command.serviceCategory) {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, v.ParamName))
        }
    }
    return nil
}

func (ctx *Context) assemblePathArrayParam(v meta.InnerParam, templateCtx, debugTemplateCtx map[string]string) {
    if len(v.Style) > 0 && len(v.CollectionFormat) == 0 {
        ctx.assemblePathSwaggerThree(v, templateCtx, debugTemplateCtx)
    } else {
        ctx.assemblePathSwaggerTwo(v, templateCtx, debugTemplateCtx)
    }
}

func (ctx *Context) assemblePathBasicParam(v meta.InnerParam, templateCtx, debugTemplateCtx map[string]string) {
    paramValue, ok := ctx.pathParams[v.ParamName]
    if ok {
        if strings.EqualFold(ctx.command.service, obsServer) {
            templateCtx[v.ParamName] = filepath.Base(paramValue.Value)
            debugTemplateCtx[v.ParamName] = filepath.Base(paramValue.Value)
            if paramValue.IsEncrypt {
                debugTemplateCtx[v.ParamName] = util.AnonymousString
            }
        } else {
            templateCtx[v.ParamName] = paramValue.Value
            debugTemplateCtx[v.ParamName] = valueForDebug(paramValue)
        }
    }
}

func (ctx *Context) assemblePathSwaggerTwo(v meta.InnerParam, templateCtx, debugTemplateCtx map[string]string) {
    var headerArrayParam string
    var debugHeaderArrayParam string
    for paramKey, paramValue := range ctx.pathParams {
        tempKey := replaceLastDigits(paramKey)
        if tempKey == v.ParamName {
            headerArrayParam += paramValue.Value + util.CollectionFormat[v.CollectionFormat]
            debugHeaderArrayParam += valueForDebug(paramValue) + util.CollectionFormat[v.CollectionFormat]
        }
    }
    if headerArrayParam != util.NullString {
        templateCtx[strings.TrimSuffix(v.ParamName, util.ArraySuffix)] = strings.TrimSuffix(headerArrayParam, util.CollectionFormat[v.CollectionFormat])
        debugTemplateCtx[strings.TrimSuffix(v.ParamName, util.ArraySuffix)] = strings.TrimSuffix(debugHeaderArrayParam, util.CollectionFormat[v.CollectionFormat])
    }
}

func (ctx *Context) assemblePathSwaggerThree(innerParam meta.InnerParam, templateCtx, debugTemplateCtx map[string]string) {
    var headerArrayParam string
    var debugHeaderArrayParam string
    for paramKey, paramValue := range ctx.pathParams {
        tempKey := replaceLastDigits(paramKey)
        if tempKey != innerParam.ParamName {
            continue
        }
        for key, val := range util.StyleMap {
            if innerParam.Style == key {
                headerArrayParam += paramValue.Value + val
                debugHeaderArrayParam += valueForDebug(paramValue) + val
            }
        }
        if innerParam.Style == util.SwaggerThreeMatrixStyle && innerParam.Explode {
            headerArrayParam += strings.TrimSuffix(tempKey, util.ArraySuffix) + util.EqualSign + paramValue.Value + util.Semicolon
            debugHeaderArrayParam += strings.TrimSuffix(tempKey, util.ArraySuffix) + util.EqualSign + valueForDebug(paramValue) + util.Semicolon
        } else if innerParam.Style == util.SwaggerThreeMatrixStyle && !innerParam.Explode {
            headerArrayParam += paramValue.Value + util.Comma
            debugHeaderArrayParam += valueForDebug(paramValue) + util.Comma
        }
    }
    if headerArrayParam == util.NullString {
        return
    }
    for key, val := range util.StyleMap {
        if innerParam.Style == key {
            templateCtx[strings.TrimSuffix(innerParam.ParamName, util.ArraySuffix)] = strings.TrimSuffix(headerArrayParam, val)
            debugTemplateCtx[strings.TrimSuffix(innerParam.ParamName, util.ArraySuffix)] = strings.TrimSuffix(debugHeaderArrayParam, val)
        }
    }

    if innerParam.Style == util.SwaggerThreeMatrixStyle {
        if innerParam.Explode {
            templateCtx[strings.TrimSuffix(innerParam.ParamName, util.ArraySuffix)] = strings.TrimSuffix(headerArrayParam, util.Semicolon)
            debugTemplateCtx[strings.TrimSuffix(innerParam.ParamName, util.ArraySuffix)] = strings.TrimSuffix(debugHeaderArrayParam, util.Semicolon)
        } else {
            templateCtx[strings.TrimSuffix(innerParam.ParamName, util.ArraySuffix)] = strings.TrimSuffix(innerParam.ParamName, util.ArraySuffix) + util.EqualSign + strings.TrimSuffix(headerArrayParam, util.Comma)
            debugTemplateCtx[strings.TrimSuffix(innerParam.ParamName, util.ArraySuffix)] = strings.TrimSuffix(innerParam.ParamName, util.ArraySuffix) + util.EqualSign + strings.TrimSuffix(debugHeaderArrayParam, util.Comma)
        }
    }
}

// 将参数中最后一个字段为数组的索引转为模板中的N
func replaceLastDigits(srcString string) string {
    lastField := srcString[strings.LastIndex(srcString, util.Separator)+1:]
    if util.IsDigits(lastField) {
        return srcString[:strings.LastIndex(srcString, util.Separator)+1] + util.ParamArray
    }
    return srcString
}

func (ctx *Context) buildCookie(cliRequest *meta.CLIRequest) error {
    if ctx.haveParsedJsonInput() && ctx.command.jsonInputInfo.content.Cookie != nil {
        for cookieKey, cookieValue := range ctx.command.jsonInputInfo.content.Cookie {
            val, err := util.InterfaceToString(cookieKey, cookieValue)
            if err != nil {
                return err
            }
            err = executionWhenCustomInJsonInput(ctx, val, false)
            if err != nil {
                return err
            }
            cliRequest.Cookie[cookieKey] = &meta.UserParamValue{Value: val, IsCustom: false, IsEncrypt: false, HasParsed: true}
        }
    } else {
        return ctx.getRequestCookie(cliRequest)
    }
    return nil
}

func (ctx *Context) getRequestCookie(cliRequest *meta.CLIRequest) error {
    if len(ctx.cookieParams) <= 0 {
        return nil
    }
    for _, v := range ctx.command.definition.Params {
        if v.Position != paramPositionCookie {
            continue
        }
        if paramTypeIsItem(v.ParamType) {
            return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_UNKNOW_TYPE_ERROR, v.ParamName))
        }
        ctx.assembleCookieBasicParam(v, cliRequest)
    }
    return nil
}

func (ctx *Context) assembleCookieBasicParam(v meta.InnerParam, cliRequest *meta.CLIRequest) {
    paramValue, ok := ctx.cookieParams[v.ParamName]
    if ok {
        cliRequest.Cookie[v.ParamName] = paramValue
    }
}

// 给path中的变量赋值
func assignmentToPath(source string, context map[string]string) string {
    for key, value := range context {
        if strings.Contains(source, "{{"+key+"}}") {
            source = strings.ReplaceAll(source, "{{"+key+"}}", value)
        }
    }
    return source
}

func isPathValid(path string) error {
    split := strings.Split(path, "{{")
    if len(split) <= 1 {
        if strings.Contains(path, "{") {
            return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARSE_PATH_FAILED_ERROR, path))
        }
        return nil
    }
    key := strings.Split(split[1], "}}")
    if len(key) > 1 {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, key[0]))
    }
    return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_PARSE_PATH_FAILED_ERROR, path))
}
