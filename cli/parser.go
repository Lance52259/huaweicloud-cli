// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
    "fmt"
    "github.com/c-bata/go-prompt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "math"
    "net/http"
    "regexp"
    "sort"
    "strconv"
    "strings"
)

func parseResponseBody(response *http.Response, target meta.CacheType) ([]byte, error) {
    if response == nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(responseBodyErrorPrefix[target], "response is null"))
    }
    bodyByte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(responseBodyErrorPrefix[target], err.Error()))
    }

    defer response.Body.Close()

    if len(string(bodyByte)) == 0 {
        return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(responseBodyErrorPrefix[target], util.GetMessage(util.MSG_API_INFO_RESPONSE_BODY_EMPTY_ERROR)))
    }

    if !util.IsSuccess(response.StatusCode) {
        return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(responseBodyErrorPrefix[target], strings.TrimSuffix(string(bodyByte), util.NewlineSeparator)))
    }

    return bodyByte, nil
}

func parseServices(resultMap map[string]interface{}) []meta.ServiceDefinition {
    serviceArr, ok := resultMap["products"].([]interface{})
    if !ok {
        return nil
    }
    category, ok := resultMap["name"].(string)
    if !ok {
        category = util.NullString
    }
    serviceDefinition := meta.ServiceDefinition{Category: category}
    var serviceDefinitionList []meta.ServiceDefinition
    var serviceSuggest prompt.Suggest
    var serviceShortName string
    var serviceDescription string
    var hasData bool
    var isGlobal bool
    for index := 0; index < len(serviceArr); index++ {
        if serviceMap, ok := serviceArr[index].(map[string]interface{}); ok {
            serviceShortName, ok = serviceMap["productshort"].(string)
            if !ok || serviceShortName == util.NullString {
                continue
            }
            if hasData, ok = serviceMap["has_data"].(bool); !ok || !hasData {
                continue
            }
            serviceDescription, ok = serviceMap["name"].(string)
            if !ok || serviceDescription == util.NullString {
                serviceDescription = serviceShortName
            }
            serviceSuggest.Text = serviceShortName
            serviceSuggest.Description = serviceDescription
            serviceDefinition.Service = serviceSuggest
            if isGlobal, ok = serviceMap["is_global"].(bool); ok {
                serviceDefinition.IsGlobal = isGlobal
            }
            serviceDefinitionList = append(serviceDefinitionList, serviceDefinition)
        }
    }
    return serviceDefinitionList
}

// 解析获取service列表的返回数据
func parseServicesDate(responseBodyBytes []byte) ([]meta.ServiceDefinition, error) {
    var services []meta.ServiceDefinition
    var dataMap map[string]interface{}
    if err := util.ConvertStrToMap(string(responseBodyBytes), &dataMap); err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_SERVICE_GET_FAILED_ERROR, err.Error()))
    }
    servicesMap, ok := dataMap[groupsStr]
    if !ok {
        return services, util.OpenApiError.FormatError(util.GetMessage(util.MSG_APIEXPLORE_HAS_NO_SERVICE_ERROR))
    }
    if dataArr, ok := servicesMap.([]interface{}); ok {
        for i := 0; i < len(dataArr); i++ {
            if resultMap, ok := dataArr[i].(map[string]interface{}); ok {
                services = append(services, parseServices(resultMap)...)
            }
        }
    }
    return services, nil
}

// 解析调用APIE接口远程获取的version列表
func parseAPIEVersions(bodyByte []byte, versionList *meta.VersionDefinition) (uint16, error) {
    var dataMap map[string]interface{}
    if err := util.ConvertStrToMap(string(bodyByte), &dataMap); err != nil {
        return 0, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, err.Error()))
    }
    if versionList.Count == 0 {
        count, isExist := dataMap["count"]
        if !isExist {
            return 0, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "the response body does not contain 'count' field."))
        }
        num, ok := count.(float64)
        if !ok {
            return 0, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "The value of 'count' in the response body is not float64 type."))
        }
        versionList.Count = uint16(num)

        isMultipleVersion, isExist := dataMap["is_multiple_version"]
        if !isExist {
            return 0, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "the response body does not contain 'is_multiple_version' field."))
        }
        isMultiple, ok := isMultipleVersion.(bool)
        if !ok {
            return 0, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "The value of 'is_multiple_version' in the response body is not bool type."))
        }
        versionList.IsMultipleVersion = isMultiple
    }
    versions, ok := dataMap["versions"]
    if !ok {
        return 0, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "the response body does not contain 'versions' field."))
    }
    versionsArr, ok := versions.([]interface{})
    if !ok {
        return 0, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, "The value of 'versions' in the response body is not an array."))
    }
    versionList.Versions = append(versionList.Versions, versionsArr...)
    return versionList.Count, nil
}

// 解析从OBS的Origin文件获取的version列表
func parseOriginVersions(command *Command, responseBodyBytes []byte) ([]string, error) {
    var versionList []string
    var dataMap map[string]interface{}
    if err := util.ConvertStrToMap(string(responseBodyBytes), &dataMap); err != nil {
        return versionList, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_VERSION_LIST_GET_FAILED_ERROR, err.Error()))
    }
    if isMultipleVersion, ok := dataMap["is_multiple_version"]; ok {
        if multiple, ok := isMultipleVersion.(bool); ok {
            command.isMultiple = multiple
        }
    }
    if versions, ok := dataMap["versions"]; ok {
        if versionSlice, ok := versions.([]interface{}); ok {
            versionList = parseVersions(versionSlice)
        }
    }
    return versionList, nil
}

// 从获取version列表的返回体中取出version列表
func parseVersions(versions []interface{}) []string {
    var versionList []string
    for _, versionStruct := range versions {
        versionMap, ok := versionStruct.(map[string]interface{})
        if !ok {
            continue
        }
        version, ok := versionMap["name"]
        if !ok {
            continue
        }
        if versionStr, ok := version.(string); ok {
            versionList = append(versionList, versionStr)
        }
    }
    // 按字母顺序倒序保存
    sort.Sort(sort.Reverse(sort.StringSlice(versionList)))
    return versionList
}

// 解析调用APIE接口获取的endpoints列表数据
func parseAPIEEndpoints(endpointByte []byte, endpointList *meta.EndpointList) (uint16, error) {
    var endpointCount uint16
    endpointMap := make(map[string]interface{})
    if err := util.ConvertStrToMap(string(endpointByte), &endpointMap); err != nil {
        return endpointCount, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, err.Error()))
    }
    count, isExist := endpointMap["count"].(float64)
    if !isExist || count == 0 {
        return endpointCount, util.OpenApiError.FormatError(util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR))
    }
    endpointCount = uint16(count)
    endpointGroupSlice, ok := endpointMap[groupsStr].([]interface{})
    if !ok {
        return endpointCount, util.OpenApiError.FormatError(util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR))
    }
    parseEndpoints(endpointGroupSlice, endpointList)
    return endpointCount, nil
}

// 解析从OBS的Origin文件获取的endpoints列表数据
func parseOriginEndpoints(endpointByte []byte, endpointList *meta.EndpointList) error {
    endpointMap := make(map[string]interface{})
    if err := util.ConvertStrToMap(string(endpointByte), &endpointMap); err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_ENDPOINT_GET_FAILED_ERROR, err.Error()))
    }
    endpointGroupSlice, ok := endpointMap[groupsStr].([]interface{})
    if !ok {
        return util.OpenApiError.FormatError(util.GetMessage(util.MSG_SERVICE_HAS_NO_ENDPOINT_ERROR))
    }
    parseEndpoints(endpointGroupSlice, endpointList)
    return nil
}

// 解析获取的endpoints列表数据
func parseEndpoints(endpointGroupSlice []interface{}, endpointList *meta.EndpointList) {
    var endpointDefinition meta.EndpointDefinition
    for _, item := range endpointGroupSlice {
        if itemMap, ok := item.(map[string]interface{}); ok {
            endpointDefinition.Region, ok = itemMap["region_id"].(string)
            if !ok {
                continue
            }
            endpointDefinition.Endpoint, ok = itemMap["domain_url"].(string)
            if !ok {
                continue
            }
            endpointDefinition.GroupId, ok = itemMap["group_id"].(string)
            if !ok {
                endpointList.GroupList = append(endpointList.GroupList, endpointDefinition)
                continue
            }
            endpointList.GroupList = append(endpointList.GroupList, endpointDefinition)
        }
    }
}

// 调用APIE接口返回的operation列表信息保存在入参的operationList中
func parseAPIEOperations(bodyByte []byte, operationList *meta.OperationList) (uint16, error) {
    var apiCount uint16
    var dataMap = make(map[string]interface{})
    err := util.ConvertStrToMap(string(bodyByte), &dataMap)
    if err != nil {
        return apiCount, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
    }
    count, isExist := dataMap["count"].(float64)
    if !isExist {
        return apiCount, util.OpenApiError.FormatError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
    }
    if count == 0 {
        return apiCount, nil
    }
    apiCount = uint16(count)
    apiArr, ok := dataMap["api_basic_infos"].([]interface{})
    if !ok {
        return apiCount, util.OpenApiError.FormatError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
    }
    parseOperations(apiArr, operationList)
    return apiCount, nil
}

// 把从OBS的Origin元数据中拿到的Operation列表保存在入参operationList中
func parseOriginOperations(bodyByte []byte, operationList *meta.OperationList) error {
    var dataMap = make(map[string]interface{})
    err := util.ConvertStrToMap(string(bodyByte), &dataMap)
    if err != nil {
        return util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_APIS_GET_FAILED_ERROR, err.Error()))
    }
    apiArr, ok := dataMap["api_basic_infos"].([]interface{})
    if !ok {
        return util.OpenApiError.FormatError(util.GetMessage(util.MSG_SERVICE_HAS_NO_API_ERROR))
    }
    parseOperations(apiArr, operationList)
    return nil
}

func parseOperations(OperationArr []interface{}, operationList *meta.OperationList) {
    var opeDef meta.OperationDefinition
    var opeToLow string
    var desc string
    var version string
    for _, operation := range OperationArr {
        // 接口版本切片
        apiMap, ok := operation.(map[string]interface{})
        if !ok {
            continue
        }
        operation, ok := apiMap["name"].(string)
        if !ok {
            continue
        }
        desc, ok = apiMap["summary"].(string)
        if !ok {
            desc = operation
        }
        version, ok = apiMap["info_version"].(string)
        if !ok {
            version = util.NullString
        }
        // 尚无api信息，就构造一个并赋值当前值
        opeToLow = strings.ToLower(operation)
        opeDef, ok = operationList.ApiList[opeToLow]
        if !ok {
            opeDef.Name = operation
            opeDef.Versions = []string{version}
            opeDef.Suggests = map[string]string{version: desc}
        } else {
            // 在接口opeDef结构体的Versions中添加接口所有版本;Suggests中添加{版本:描述}
            compOperationDefinition(&opeDef, version, desc)
        }
        operationList.ApiList[opeToLow] = opeDef
    }
}

// 解析operation详情信息的返回体
func parseApiDetailsDate(responseBodyByte []byte) (*meta.ApiDefinition, error) {
    var dataMap = make(map[string]interface{})
    err := util.ConvertStrToMap(string(responseBodyByte), &dataMap)
    if err != nil {
        return nil, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_ERROR, err.Error()))
    }
    return getApiDefinition(dataMap)
}

func compOperationDefinition(opeDef *meta.OperationDefinition, version, desc string) {
    opeDef.Versions = addApiVersion(opeDef.Versions, version)
    if _, ok := opeDef.Suggests[version]; !ok {
        opeDef.Suggests[version] = desc
    }
}

func getServiceName(service string) string {
    var name string
    if strings.Contains(service, util.OneSpaceStr) {
        arr := strings.Split(service, util.OneSpaceStr)
        for i := 0; i < len(arr); i++ {
            name += arr[i]
            if i != len(arr)-1 {
                name += "%20"
            }
        }
    } else {
        name = service
    }
    return name
}

// 将接口的版本号信息保存在接口下的切片中
func addApiVersion(versionLists []string, version string) []string {
    if !util.IsElemInSlice(version, versionLists) {
        versionLists = append(versionLists, version)
        // 按字母顺序倒序保存
        sort.Sort(sort.Reverse(sort.StringSlice(versionLists)))
    }
    return versionLists
}

func replaceReference(refValue interface{}) {
    refValueMap, ok := refValue.(map[string]interface{})
    if !ok {
        return
    }

    if refStr, ok := refValueMap[tagRef].(string); ok {
        getAndReplaceReference(refStr, refValueMap)
    }

    if paramPropertiesMap, ok := refValueMap[tagProperties].(map[string]interface{}); ok {
        for key := range paramPropertiesMap {
            replaceReference(paramPropertiesMap[key])
        }

    } else if paramPropertiesMap, ok := refValueMap[tagAdditionalProperties].(map[string]interface{}); ok {
        replaceReference(paramPropertiesMap)

    } else if refValueMap[tagItems] != nil {
        replaceReference(refValueMap[tagItems])

    } else if refValueMap[tagAllOf] != nil {
        allOfArr, ok := refValueMap[tagAllOf].([]interface{})
        if !ok {
            return
        }
        for index := 0; index < len(allOfArr); index++ {
            replaceReference(allOfArr[index])
        }
    } else if refValueMap[tagOneOf] != nil {
        oneOfArr, ok := refValueMap[tagOneOf].([]interface{})
        if !ok {
            return
        }
        for index := 0; index < len(oneOfArr); index++ {
            replaceReference(oneOfArr[index])
        }
    } else if refValueMap[tagAnyOf] != nil {
        anyOfArr, ok := refValueMap[tagAnyOf].([]interface{})
        if !ok {
            return
        }
        for index := 0; index < len(anyOfArr); index++ {
            replaceReference(anyOfArr[index])
        }
    } else if schemaMap, ok := refValueMap[tagSchema].(map[string]interface{}); ok {
        replaceReference(schemaMap)
    }

}

func getAndReplaceReference(refStr string, paramMap map[string]interface{}) {
    path := strings.ReplaceAll(refStr, refPrefix, util.NullString)
    refTmpArr := strings.Split(path, util.RefSeparator)
    refValue := util.GetObject(ResultMap, path, util.RefSeparator)
    paramMap[refTmpArr[len(refTmpArr)-1]] = refValue
    replaceReference(refValue)
}

func replaceParamReference(paramMap map[string]interface{}) {
    if refStr, ok := paramMap[tagRef].(string); ok {
        getAndReplaceReference(refStr, paramMap)
        return
    }

    if schemaMap, ok := paramMap[tagSchema].(map[string]interface{}); ok {
        replaceReference(schemaMap)
    }

}

func replaceParamArrayReference(paramArr []interface{}) {
    for i := 0; i < len(paramArr); i++ {
        paramMap, ok := paramArr[i].(map[string]interface{})
        if ok {
            replaceParamReference(paramMap)
        }
    }
}

func parseQueryItem(itemMap map[string]interface{}, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) error {
    _, err := setOtherParamInBody(itemMap, inParam.Required, inParam, outParamArr)
    if err != nil {
        return err
    }

    return nil
}

func isParamValid(inPara meta.InnerParam) bool {
    return inPara.ParamName != util.NullString && inPara.ParamType != util.NullString && inPara.Position != util.NullString
}

func setSingleLevelParamValue(paramMapTmp map[string]interface{}, outParamArr *[]meta.InnerParam, isSwaggerThree bool) error {
    var paramTmpValue meta.InnerParam

    // 非body参数当前认为只有一层$ref
    if refStr, ok := paramMapTmp[tagRef].(string); ok {
        refTmpArr := strings.Split(refStr, util.RefSeparator)
        // $ref=#/components/parameters/auth-token
        refMap, ok := paramMapTmp[refTmpArr[len(refTmpArr)-1]].(map[string]interface{})
        if !ok {
            util.CLIDebug(fmt.Sprintf("Failed to obtain $ref parameter. Cause: %s does not exist.", refStr))
            return util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_PARAM_VALUE_MISSING_ERROR, tagRef))
        }
        return setSingleLevelParamValue(refMap, outParamArr, isSwaggerThree)
    }

    pos, ok := paramMapTmp[inStr].(string)
    if !ok {
        return util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_PARAM_VALUE_MISSING_ERROR, "position"))
    }

    // 此接口处理非body param
    if pos == tagBody {
        return nil
    }

    setParamInfo(paramMapTmp, &paramTmpValue, isSwaggerThree)

    if pos == paramPositionQuery || pos == paramPositionPath || pos == paramPositionHeader || pos == paramPositionFormData {
        // swagger v2
        if _, ok := paramMapTmp[tagItems].(map[string]interface{}); ok {
            return parseQueryItem(paramMapTmp, paramTmpValue, outParamArr)
        }
        // swagger v3 query 数组
        v3schemaMap, ok := paramMapTmp[tagSchema].(map[string]interface{})
        if ok {
            if _, ok := v3schemaMap[tagItems].(map[string]interface{}); ok {
                return parseQueryItem(v3schemaMap, paramTmpValue, outParamArr)
            }
        }
    }

    if !isParamValid(paramTmpValue) {
        return util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_PARAM_INVALID_ERROR, paramTmpValue.ParamName))
    }

    *outParamArr = append(*outParamArr, paramTmpValue)

    return nil
}

func sortByPosition(params []meta.InnerParam, inputParams []meta.InnerParam) []meta.InnerParam {
    sort.Sort(ParamSlice(inputParams))
    params = append(params, inputParams...)

    return params
}

func sortParams(inputParams []meta.InnerParam) ([]meta.InnerParam, error) {
    outputParams := make([]meta.InnerParam, 0)
    headerParams := make([]meta.InnerParam, 0)
    pathParams := make([]meta.InnerParam, 0)
    queryParams := make([]meta.InnerParam, 0)
    bodyParams := make([]meta.InnerParam, 0)
    formParams := make([]meta.InnerParam, 0)
    cookieParams := make([]meta.InnerParam, 0)

    for index := 0; index < len(inputParams); index++ {
        item := inputParams[index]
        paramPosition := item.Position

        switch paramPosition {
        case paramPositionBody:
            bodyParams = append(bodyParams, item)
        case paramPositionPath:
            pathParams = append(pathParams, item)
        case paramPositionQuery:
            queryParams = append(queryParams, item)
        case paramPositionHeader:
            headerParams = append(headerParams, item)
        case paramPositionFormData:
            formParams = append(formParams, item)
        case paramPositionCookie:
            cookieParams = append(cookieParams, item)
        default:
            return nil, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_API_DETAILS_GET_FAILED_PARAM_POSITION_ERROR, item.ParamName, item.Position))
        }
    }

    for _, params := range [][]meta.InnerParam{headerParams, pathParams, queryParams, formParams, bodyParams, cookieParams} {
        if len(params) > 0 {
            outputParams = sortByPosition(outputParams, params)
        }
    }
    return outputParams, nil
}

func setRefParam(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (value interface{}, err error) {
    if refStr, ok := paramMap[tagRef].(string); ok {
        refTmpArr := strings.Split(refStr, util.RefSeparator)
        if nextTmp, ok := paramMap[refTmpArr[len(refTmpArr)-1]].(map[string]interface{}); ok {
            return setBodyParams(nextTmp, isRequired, inParam, outParamArr)
        }
    }
    return
}

func isParamRequired(paramRequiredArr []interface{}, paramName string) bool {
    for i := 0; i < len(paramRequiredArr); i++ {
        if str, isExist := paramRequiredArr[i].(string); isExist && paramName == str {
            return true
        }
    }

    return false
}

func setParamUsage(nextParam map[string]interface{}, paramTmp *meta.InnerParam) {
    if usage, ok := nextParam[tagDescription].(string); ok {
        paramTmp.Usage = usage
    }
}

// 设置参数是否需要匿名化处理的标识
func setParamFormat(nextParam map[string]interface{}, paramTmp *meta.InnerParam) {
    // 如果format字段的值是password，则设置为匿名处理
    if format, ok := nextParam[tagFormat].(string); ok && format == meta.PasswordFormat {
        paramTmp.Format = meta.PasswordFormat
        return
    }
    // 如果x-obfuscated字段的值是true，则设置为匿名处理
    if obfuscated, ok := nextParam[tagXObfuscated].(bool); ok && obfuscated {
        paramTmp.Format = meta.PasswordFormat
        return
    }
    if paramTmp.Format == util.NullString {
        paramTmp.Format = meta.CommonFormat
    }
}

func setParamItemRange(nextParam map[string]interface{}, paramTmp *meta.InnerParam) {
    if minItems, ok := nextParam[minItems].(float64); ok {
        paramTmp.MinItems = minItems
    }
    if maxItems, ok := nextParam[maxItems].(float64); ok {
        paramTmp.MaxItems = maxItems
    }
}

func setParamLengthRange(nextParam map[string]interface{}, paramTmp *meta.InnerParam) {
    if minLength, ok := nextParam[minLength].(float64); ok {
        paramTmp.MinLength = minLength
    }
    if maxLength, ok := nextParam[maxLength].(float64); ok {
        paramTmp.MaxLength = maxLength
    }
    if pattern, ok := nextParam[pattern].(string); ok {
        paramTmp.Pattern = pattern
    }
}

func setParamNumRange(nextParam map[string]interface{}, paramTmp *meta.InnerParam) {
    if originMinNum, ok := nextParam[minimum]; ok {
        if minNum, ok := originMinNum.(float64); ok {
            paramTmp.Minimum = minNum
        } else {
            paramTmp.Minimum = math.MinInt64
        }
    } else {
        paramTmp.Minimum = math.MinInt64
    }
    if originMaxNum, ok := nextParam[maximum]; ok {
        if maxNum, ok := originMaxNum.(float64); ok {
            paramTmp.Maximum = maxNum
        } else {
            paramTmp.Maximum = math.MaxInt64
        }
    } else {
        paramTmp.Maximum = math.MaxInt64
    }
}

func setParamType(paramMap map[string]interface{}, paramTmp *meta.InnerParam, isLastLevel bool) {
    inParamType := paramTmp.ParamType
    paramType, ok := paramMap[typeStr].(string)
    if !ok {
        // 非body体参数处理外层未定义参数类型情况
        schemaMap, schemaOk := paramMap[tagSchema].(map[string]interface{})
        if schemaOk {
            // 认为“not”字段只存在于参数叶子节点“type”的上一级
            notMap, tagNotOk := schemaMap[tagNot].(map[string]interface{})
            if tagNotOk {
                schemaMap = notMap
            }
            paramType, ok = schemaMap[tagType].(string)
            if !ok {
                getTypeFromRef(schemaMap, paramTmp)
                return
            }
            if tagNotOk {
                paramType = util.ParamTypeNonFlag + paramType
            }
            paramMap = schemaMap
        }
    }
    if paramType == util.NullString {
        return
    }

    if inParamType == util.NullString {
        if paramType == string(arrayType) {
            paramTmp.ParamType = string(arrayTempType)
            setParamArray(paramMap, paramTmp)
        } else {
            paramTmp.ParamType = paramType
        }
    } else {
        if paramTypeIsItem(inParamType) {
            // 拼接array类型的参数类型
            setParamArrayType(paramTmp, strings.ToLower(paramType))
        }
        if paramType == string(arrayType) && !isLastLevel {
            if !paramTypeIsItem(inParamType) {
                paramTmp.ParamType = string(arrayTempType)
            }
            // 拼接array类型的参数名称及其取值范围
            setParamArray(paramMap, paramTmp)
        }
        if inParamType != paramType && isLastLevel && !paramTypeIsItem(inParamType) && paramType != string(arrayType) {
            // 修改additionProperties的参数类型
            paramTmp.ParamType = paramType
        }
    }
    if !isLastLevel {
        return
    }

    setParamRange(paramType, paramMap, paramTmp)
}

// 根据参数类型，设置其取值范围
func setParamRange(paramType string, paramMap map[string]interface{}, paramTmp *meta.InnerParam) {
    if paramType == string(stringType) {
        setParamLengthRange(paramMap, paramTmp)
    } else if util.IsElemInSliceIgnoreCase(paramType, numberTypeList) {
        setParamNumRange(paramMap, paramTmp)
    }
}

// 判断当前参数是否是数组类型的参数
func paramTypeIsItem(paramType string) bool {
    return strings.HasPrefix(paramType, string(arrayType))
}

func setParamDefault(nextParam map[string]interface{}, paramTmp *meta.InnerParam) {
    if defaultValue, ok := nextParam[config.DefaultProfile]; ok {
        if isInvalidDefaultValue(defaultValue) {
            return
        }
        paramTmp.Default = defaultValue
    }
}

func setParamEnum(nextParam map[string]interface{}, paramTmp *meta.InnerParam) {
    if enumValue, ok := nextParam[tagEnum].([]interface{}); ok {
        paramTmp.EnumValue = nil // 防止多次append枚举值
        paramTmp.EnumValue = append(paramTmp.EnumValue, enumValue...)
    }
}

func setParamArray(paramMap map[string]interface{}, paramTmp *meta.InnerParam) {
    if paramTypeIsItem(paramTmp.ParamType) {
        if paramTmp.ParamName == util.NullString {
            paramTmp.ParamName += util.ParamArray
        } else {
            paramTmp.ParamName += util.Separator + util.ParamArray
        }

        setParamItemRange(paramMap, paramTmp)
        if enumItem, ok := paramMap[tagItems].(map[string]interface{}); ok {
            setParamEnum(enumItem, paramTmp)
        }
    }
}

func setParamRequired(paramMap map[string]interface{}, paramTmp *meta.InnerParam, paramName string, inParam meta.InnerParam) {
    paramTmp.Required = false
    if (!inParam.Required) && (inParam.ParamName != util.NullString) {
        paramTmp.Required = false
    } else if paramRequired, ok := paramMap[tagRequired].([]interface{}); ok {
        paramTmp.Required = isParamRequired(paramRequired, paramName)
    }
}

func setSingleParam(paramMap, propertyMap map[string]interface{}, propertyName string, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (value interface{}, err error) {
    nextParam, ok := propertyMap[propertyName].(map[string]interface{})
    if !ok {
        return
    }

    var paramTmp meta.InnerParam
    var namePrefix string

    if inParam.ParamName != util.NullString {
        namePrefix = inParam.ParamName + util.Separator
    }
    paramTmp.SpecType = inParam.SpecType

    paramTmp.ParamName = namePrefix + changeParamName(nextParam, propertyName)
    setParamUsage(nextParam, &paramTmp)
    setParamFormat(nextParam, &paramTmp)
    if _, ok := nextParam[tagItems].(map[string]interface{}); !ok {
        // 解析properties时，不处理item的参数类型组装；解决array重复添加[N]
        setParamType(nextParam, &paramTmp, false)
    }
    setParamDefault(nextParam, &paramTmp)
    setParamEnum(nextParam, &paramTmp)
    setParamRequired(paramMap, &paramTmp, propertyName, inParam)

    return setBodyParams(nextParam, paramTmp.Required, paramTmp, outParamArr)
}

func parseProperties(paramMap map[string]interface{}, inParam meta.InnerParam, propertyName string, outParamArr *[]meta.InnerParam) (value interface{}, err error) {
    propertyMap, ok := paramMap[propertyName].(map[string]interface{})
    if !ok {
        return
    }
    valueArr := make(map[string]interface{}, len(propertyMap))
    value = valueArr
    for propertyName := range propertyMap {
        nextParam, ok := propertyMap[propertyName].(map[string]interface{})
        if !ok {
            return
        }
        tmpKey := changeParamName(nextParam, propertyName)
        valueArr[tmpKey], err = setSingleParam(paramMap, propertyMap, propertyName, inParam, outParamArr)
        if err != nil {
            return nil, err
        }
    }
    return
}

func isInvalidDefaultValue(defaultValue interface{}) bool {
    return (defaultValue == nil) || (defaultValue == util.NullString) || (defaultValue == "\"\"") || (defaultValue == "\"'")
}

func getDefaultValue(param meta.InnerParam) interface{} {
    if !isInvalidDefaultValue(param.Default) {

        return param.Default
    }

    return util.NullString
}

func setParamArrayType(inParam *meta.InnerParam, paramType string) {
    if inParam.ParamType == string(arrayType) {
        return
    }
    if paramType == string(arrayType) {
        inParam.ParamType = fmt.Sprintf(inParam.ParamType, arrayTempType)
        return
    }

    for _, allowParamType := range arrayParamType {
        if strings.EqualFold(allowParamType, paramType) {
            inParam.ParamType = fmt.Sprintf(inParam.ParamType, allowParamType)
            return
        } else if strings.EqualFold(util.ParamTypeNonFlag+allowParamType, paramType) {
            inParam.ParamType = fmt.Sprintf(inParam.ParamType, util.ParamTypeNonFlag+allowParamType)
            return
        }
    }
    inParam.ParamType = string(arrayType)
}

func setOtherParamValueInBody(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (interface{}, error) {
    // 这里是为了解决$ref和properties有相同的param，需要用properties覆盖掉ref param的问题
    for index := 0; index < len(*outParamArr); index++ {
        comParam := (*outParamArr)[index]
        if comParam.ParamName == inParam.ParamName {
            *outParamArr = append((*outParamArr)[:index], (*outParamArr)[index+1:]...)
            break
        }
    }
    // 声明array类型参数的数组元素类型/声明参数的普通类型
    setParamType(paramMap, &inParam, true)
    if desc, ok := paramMap[tagDescription].(string); ok && (inParam.Usage == util.NullString) {
        inParam.Usage = desc
    }

    pos := tagBody
    if tmpPos, ok := paramMap[tagIn].(string); ok {
        pos = tmpPos
    } else if inParam.Position != util.NullString { // 为了支持query为数组的解析
        pos = inParam.Position
    }
    setParamFormat(paramMap, &inParam)
    setParamEnum(paramMap, &inParam)
    setParamDefault(paramMap, &inParam)
    inParam.Position = pos

    if !isParamValid(inParam) {
        return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_PARAM_INVALID_ERROR, inParam.ParamName))
    }

    *outParamArr = append(*outParamArr, inParam)

    var value interface{}
    if isRequired {
        value = getDefaultValue(inParam)
    } else {
        value = util.NullString
    }

    return value, nil
}

func setItemType(paramMap map[string]interface{}, inParam *meta.InnerParam) {
    if _, ok := paramMap[tagItems].(map[string]interface{}); ok {
        setParamType(paramMap, inParam, false)
    }
}

// 合并参数：把tmpValue的属性合并进value中
func setArrayParamValue(tmpValue, value interface{}, paramName string) (interface{}, error) {
    if tmpValueArr, ok := tmpValue.([]interface{}); ok {
        // 合并array类型参数的allOf标签下的参数，构造数据时是长度为1的数组,参见parseProperties()，故只处理层级0；若allOf ref的参数为array，则allOf properties的必定为array
        valueArr, isExist := value.([]interface{})
        if !isExist {
            util.CLIDebug(fmt.Sprintf("Failed to merge %s parameter. Cause: Parameter is not an array.", paramName))
            return nil, util.OpenApiError.FormatError(util.GetMessage(util.MSG_API_DETAILS_GET_FAILED_PARAM_MERGE_ERROR))
        }
        if len(tmpValueArr) == 0 {
            return value, nil
        }
        tmpValueMap, ok := tmpValueArr[0].(map[string]interface{})

        if !ok {
            util.CLIDebug(fmt.Sprintf("Failed to merge the %s parameter. Cause: This parameter is not a map.", paramName))
            return nil, util.OpenApiError.FormatError(util.GetMessage(util.MSG_API_DETAILS_GET_FAILED_PARAM_MERGE_ERROR))
        }
        for key := range tmpValueMap {
            if tmpV, isExist := valueArr[0].(map[string]interface{}); isExist {
                tmpV[key] = tmpValueMap[key]
            } else {
                util.CLIDebug(fmt.Sprintf("Failed to merge the %s parameter. Cause: Target parameter is not a map.", key))
                return nil, util.OpenApiError.FormatError(util.GetMessage(util.MSG_API_DETAILS_GET_FAILED_PARAM_MERGE_ERROR))
            }
        }
    } else if tmpValueMap, ok := tmpValue.(map[string]interface{}); ok {
        // 合并OneOf，AnyOf参数，同层级合并
        for key := range tmpValueMap {
            if tmpV, isExist := value.(map[string]interface{}); isExist {
                tmpV[key] = tmpValueMap[key]
            } else {
                util.CLIDebug(fmt.Sprintf("Failed to merge the %s parameter. Cause: This parameter is not a map.", key))
                return nil, util.OpenApiError.FormatError(util.GetMessage(util.MSG_API_DETAILS_GET_FAILED_PARAM_MERGE_ERROR))
            }
        }
    }
    return value, nil
}

func setItemBody(paramMap map[string]interface{}, tagName string, value interface{}) interface{} {
    // 这里使用value为string类型来判断是否最后倒数第二层
    paramType, ok := paramMap[typeStr].(string)
    if ok && tagName == tagItems && paramType == string(arrayType) {
        if str, ok := value.(string); ok {
            tmpValue := make([]interface{}, 1)
            value = tmpValue
            tmpValue[0] = str
        } else if newMap, ok := value.(map[string]interface{}); ok {
            tmpValue := make([]interface{}, 1)
            value = tmpValue
            tmpValue[0] = newMap
        } else if newArray, ok := value.([]interface{}); ok {
            tmpValue := make([]interface{}, 1)
            value = tmpValue
            tmpValue[0] = newArray
        }
    }
    return value
}

func mapAllKeyIsNullString(newMap map[string]interface{}) bool {
    for k := range newMap {
        if k != util.NullString {
            return false
        }
    }
    return true
}

func setOtherParamInBody(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (value interface{}, err error) {
    isHasNextParam := false
    setItemType(paramMap, &inParam)

    for tagName := range paramMap {
        if tmp, ok := paramMap[tagName].(map[string]interface{}); ok {
            if tagName == tagXml || tagName == "example" {
                continue
            }
            changeParamType(tagName, tmp)
            value, err = setBodyParams(tmp, isRequired, inParam, outParamArr)
            if err != nil {
                return nil, err
            }
            value = setItemBody(paramMap, tagName, value)
            isHasNextParam = true
            continue
        }
        tmp, ok := paramMap[tagName].([]interface{})
        if !ok || (tagName != tagAllOf && tagName != tagOneOf && tagName != tagAnyOf) {
            continue
        }
        inParam.SpecType = tagName
        for index := 0; index < len(tmp); index++ {
            tmpMap, isExist := tmp[index].(map[string]interface{})
            if !isExist {
                continue
            }
            setParamType(paramMap, &inParam, false)
            tmpValue, err := setBodyParams(tmpMap, isRequired, inParam, outParamArr)
            if err != nil {
                return nil, err
            }
            isHasNextParam = true
            if value == nil {
                value = tmpValue
                continue
            }
            value, err = setArrayParamValue(tmpValue, value, inParam.SpecType)
            if err != nil {
                return nil, err
            }
        }
    }

    if name, ok := paramMap[tagName].(string); ok && inParam.ParamName == util.NullString {
        inParam.ParamName = name
    }
    if isHasNextParam {
        return value, nil
    }

    return setOtherParamValueInBody(paramMap, isRequired, inParam, outParamArr)
}

// 如果参数上一层是“not”，这一层的type取反
func changeParamType(tagName string, paramMap map[string]interface{}) {
    if tagName == tagNot {
        paramType, ok := paramMap[typeStr].(string)
        if ok {
            paramMap[typeStr] = util.ParamTypeNonFlag + paramType
        }
    }
}

// 如果参数上一层是“xml”，这一层的参数名称做修改
func changeParamName(paramMap map[string]interface{}, paramName string) string {
    if nameMap, ok := paramMap[tagXml].(map[string]interface{}); ok {
        paramName, ok := nameMap[tagName].(string)
        if ok {
            return paramName
        }
    }
    return paramName
}

func parseAdditionalProperties(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (interface{}, error) {
    additionalMap, ok := paramMap[tagAdditionalProperties].(map[string]interface{})
    if !ok {
        util.CLIDebug("Failed to obtain additional properties parameter. Cause: Parameter does not exist.")
        return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_PARAM_VALUE_MISSING_ERROR, tagAdditionalProperties))
    }

    if paramType, ok := paramMap[tagType].(string); ok && paramType == tagObject {
        tmpMap := make(map[string]interface{})
        // additionalProperties key，string type
        if inParam.ParamName == util.NullString {
            inParam.ParamName = util.ParamObject
        } else {
            inParam.ParamName += util.Separator + util.ParamObject
        }
        inParam.ParamType = paramType
        value, err := setBodyParams(additionalMap, isRequired, inParam, outParamArr)
        if err != nil {
            return nil, err
        }

        tmpMap[util.NullString] = value

        return tmpMap, nil
    }

    return setBodyParams(additionalMap, isRequired, inParam, outParamArr)
}

func parseAdditionalPropertiesTrue(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (interface{}, error) {
    if paramType, ok := paramMap[tagType].(string); ok && paramType == tagObject {
        tmpMap := make(map[string]interface{})
        additionalMap := make(map[string]interface{})

        // additionalProperties true  自定义格式
        if inParam.ParamName == util.NullString {
            inParam.ParamName = util.ParamObject
        } else {
            inParam.ParamName += util.Separator + util.ParamObject
        }

        inParam.ParamType = paramType
        additionalMap[tagType] = tagObject
        value, err := setBodyParams(additionalMap, isRequired, inParam, outParamArr)
        if err != nil {
            return nil, err
        }

        tmpMap[util.NullString] = value

        return tmpMap, nil
    }

    return nil, util.OpenApiError.FormatError(util.GetMessage(util.MSG_API_DETAILS_GET_FAILED_PARAM_NOT_OBJECT_ERROR))
}

func setBodyParams(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (interface{}, error) {
    if _, ok := paramMap[tagRef]; ok {
        return setRefParam(paramMap, isRequired, inParam, outParamArr)
    } else if _, ok := paramMap[tagProperties].(map[string]interface{}); ok {
        return parseProperties(paramMap, inParam, tagProperties, outParamArr)
    } else if _, ok := paramMap[tagItems].(map[string]interface{}); ok {
        return setOtherParamInBody(paramMap, isRequired, inParam, outParamArr)
    } else if _, ok := paramMap[tagAdditionalProperties].(map[string]interface{}); ok {
        return parseAdditionalProperties(paramMap, isRequired, inParam, outParamArr)
    } else if additionFlag, ok := paramMap[tagAdditionalProperties].(bool); ok && additionFlag {
        return parseAdditionalPropertiesTrue(paramMap, isRequired, inParam, outParamArr)
    } else {
        return setOtherParamInBody(paramMap, isRequired, inParam, outParamArr)
    }
}

func getOtherParam(paramArr []interface{}, isSwaggerThree bool) ([]meta.InnerParam, error) {
    var otherParams []meta.InnerParam

    for i := 0; i < len(paramArr); i++ {
        paramMapTmp, ok := paramArr[i].(map[string]interface{})
        if !ok {
            util.CLIDebug("Failed to convert array parameter element to map type. Index: " + strconv.Itoa(i))
            return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, tagParameters))
        }

        err := setSingleLevelParamValue(paramMapTmp, &otherParams, isSwaggerThree)
        if err != nil {
            return nil, err
        }
    }

    params, err := sortParams(otherParams)
    if err != nil {
        return nil, err
    }

    return params, nil
}

func getBodyParam(paramArr []interface{}, bodyMap map[string]interface{}) ([]meta.InnerParam, error) {
    var bodyParams []meta.InnerParam
    // 拿到body参数对应的schema的map内容
    bodyParamMap, err := getBodyParamMap(paramArr)
    if err != nil {
        return nil, err
    }
    if bodyParamMap == nil {
        return nil, nil
    }

    var tmpParam meta.InnerParam
    tmpParam.ParamName = util.NullString
    tmpParam.Required = true
    bodyMap[tagBody], err = setBodyParams(bodyParamMap, tmpParam.Required, tmpParam, &bodyParams)
    if err != nil {
        return nil, err
    }
    sort.Sort(ParamSlice(bodyParams))

    return bodyParams, nil
}

func setApiDefinitionParam(paramArr []interface{}, apiDef *meta.ApiDefinition, isSwaggerThree bool) (map[string]interface{}, error) {
    // bodyMap是未来的request的body体模板
    bodyMap := make(map[string]interface{})
    // 构造非body体参数
    otherParams, err := getOtherParam(paramArr, isSwaggerThree)
    if err != nil {
        return nil, err
    }
    // 构造body体参数，解析复杂的参数引用关系；并构建request的body体模板
    bodyParams, err := getBodyParam(paramArr, bodyMap)
    if err != nil {
        return nil, err
    }

    apiDef.Params = append(otherParams, bodyParams...)

    return bodyMap, nil
}

func setApiDefinitionRequest(bodyMap map[string]interface{}, apiDef *meta.ApiDefinition) {
    if bodyMap[tagBody] != nil {
        apiDef.Request.Body = bodyMap[tagBody]
    }

    apiDef.Request.Path = strings.ReplaceAll(apiDef.Request.Path, "{", "{{")
    apiDef.Request.Path = strings.ReplaceAll(apiDef.Request.Path, "}", "}}")

    if apiDef.Request.Scheme == util.NullString {
        apiDef.Request.Scheme = tagHttps
    }
}

func setApiDefDescriptionAndPathConsumers(methodValue map[string]interface{}, apiDef *meta.ApiDefinition) {
    if desc, ok := methodValue[tagDescription].(string); ok {
        apiDef.Description = desc
    }
    // 根据path中的consumes参数设置ContentType
    if consumers, ok := methodValue[tagConsumes].([]interface{}); ok && len(consumers) > 0 {
        if consumer, ok := consumers[0].(string); ok && len(consumer) > 0 && consumer != "*/*" {
            apiDef.Request.ContentType = consumer
        }
    }
}

func setApiDefinition(paramArr []interface{}, apiDef *meta.ApiDefinition, isSwaggerThree bool) error {
    bodyMap, err := setApiDefinitionParam(paramArr, apiDef, isSwaggerThree)
    if err != nil {
        return err
    }

    setApiDefinitionRequest(bodyMap, apiDef)

    return nil
}

func whetherSetParamType(paramMap map[string]interface{}) bool {
    // v2.0不在此处处理item的参数类型组装；解决array重复添加[N]
    if _, ok := paramMap[tagItems].(map[string]interface{}); ok {
        return false
    }
    // v3.0不在此处处理query/path/header位置有item的参数类型组装；解决array重复添加[N]
    if schemaMap, v3 := paramMap[tagSchema].(map[string]interface{}); v3 {
        if pos, ok := paramMap[inStr].(string); !ok || (pos != paramPositionQuery && pos != paramPositionPath && pos != paramPositionHeader) {
            return true
        }
        if _, ok := schemaMap[tagItems].(map[string]interface{}); ok {
            return false
        }
    }
    return true
}

func setParamInfo(paramMap map[string]interface{}, inParam *meta.InnerParam, isSwaggerThree bool) {
    if name, ok := paramMap[tagName].(string); ok {
        inParam.ParamName = name
    }
    setParamFormat(paramMap, inParam)
    setParamUsage(paramMap, inParam)
    if whetherSetParamType(paramMap) {
        setParamType(paramMap, inParam, true)
    }
    setParamDefault(paramMap, inParam)
    setParamEnum(paramMap, inParam)
    if pos, ok := paramMap[tagIn].(string); ok {
        inParam.Position = pos
    }

    if required, ok := paramMap[tagRequired].(bool); ok {
        inParam.Required = required
    }

    if isSwaggerThree {
        swaggerStyle(paramMap, inParam)
    } else {
        swaggerCollectionFormat(paramMap, inParam)
    }
}

func swaggerStyle(paramMap map[string]interface{}, inParam *meta.InnerParam) {
    if style, ok := paramMap[tagStyle].(string); ok {
        inParam.Style = style
    } else {
        if inParam.Position == paramPositionPath || inParam.Position == paramPositionHeader {
            inParam.Style = util.SwaggerThreeSimpleStyle
        } else if inParam.Position == paramPositionQuery || inParam.Position == paramPositionCookie {
            inParam.Style = util.SwaggerThreeFormStyle
        }
    }
    if explode, ok := paramMap[tagExplode].(bool); ok {
        inParam.Explode = explode
    } else {
        inParam.Explode = inParam.Style == util.SwaggerThreeFormStyle
    }
}

func swaggerCollectionFormat(paramMap map[string]interface{}, inParam *meta.InnerParam) {
    if collectionFormat, ok := paramMap[tagCollectionFormat].(string); ok {
        inParam.CollectionFormat = collectionFormat
    } else if paramType, ok := paramMap[tagType].(string); ok && paramTypeIsItem(paramType) {
        inParam.CollectionFormat = util.CollectionFormatCSV
    }
}

func getBodyParamMap(paramArr []interface{}) (map[string]interface{}, error) {
    for i := 0; i < len(paramArr); i++ {
        paramMapTmp, ok := paramArr[i].(map[string]interface{})
        if !ok {
            util.CLIDebug("Failed to convert array parameter element to map type. Index: " + strconv.Itoa(i))
            return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, tagParameters))
        }

        if refStr, ok := paramMapTmp[tagRef].(string); ok {
            refTmpArr := strings.Split(refStr, util.RefSeparator)
            refMap, ok := paramMapTmp[refTmpArr[len(refTmpArr)-1]].(map[string]interface{})
            if !ok {
                util.CLIDebug(fmt.Sprintf("Failed to obtain $ref parameter. Cause: %s does not exist.", refStr))
                return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_PARAM_VALUE_MISSING_ERROR, tagRef))
            }

            paramMapTmp = refMap
        }

        pos, ok := paramMapTmp[tagIn].(string)
        if !ok {
            return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_PARAM_VALUE_MISSING_ERROR, "position"))
        }

        if schemaMap, ok := paramMapTmp[tagSchema].(map[string]interface{}); ok && pos == tagBody {
            return schemaMap, nil
        }
    }

    return nil, nil
}

func getMethodFromMap(tmpMap map[string]interface{}) (string, error) {
    for k := range tmpMap {
        for _, requestMethod := range requestMethodList {
            if strings.EqualFold(k, requestMethod) {
                return k, nil
            }
        }
    }
    // 来到这里  情况可能为$ref=#/definitions/POST
    _, ok := tmpMap[tagRef].(string)
    if ok {
        return tagRef, nil
    }
    util.CLIDebug("Incorrect response data. The API method does not exist.")
    return util.NullString, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_EMPTY_KEY_ERROR, tagMethod))
}

func getKeyFromMap(tmpMap map[string]interface{}) (string, error) {
    var keys []string
    for k := range tmpMap {
        keys = append(keys, k)
    }

    if len(keys) == 1 {
        return keys[0], nil
    }
    return util.NullString, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, tagPaths))
}

func getOperationObject(resultMap map[string]interface{}, pathValue map[string]interface{}, apiDef *meta.ApiDefinition) (methodValue map[string]interface{}, err error) {
    methodKey, err := getMethodFromMap(pathValue)
    if err != nil {
        return nil, err
    }

    // there are two type of key, one is $ref, the other is get/put/post/...
    if methodKey == tagRef {
        refStr, ok := pathValue[methodKey].(string)
        if !ok {
            util.CLIDebug(fmt.Sprintf("Failed to parse API details response. Cause: %s does not exist.", methodKey))
            return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, tagMethod))
        }

        refArr := strings.Split(refStr, util.RefSeparator)
        refValue, ok := resultMap[refArr[1]].(map[string]interface{})
        if !ok {
            util.CLIDebug(fmt.Sprintf("Failed to parse API details response. Cause: %s does not exist.", refArr[1]))
            return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, tagMethod))
        }

        methodKey = refArr[2]
        methodValue, ok = refValue[methodKey].(map[string]interface{})
        if !ok {
            util.CLIDebug(fmt.Sprintf("Failed to parse API details response. Cause: %s is not a map.", methodKey))
            return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, tagMethod))
        }
    } else {
        var isExist bool
        methodValue, isExist = pathValue[methodKey].(map[string]interface{})
        if !isExist {
            util.CLIDebug(fmt.Sprintf("Failed to parse API details response. Cause: %s is not a map.", methodKey))
            return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, tagMethod))
        }
    }

    apiDef.Request.Method = strings.ToUpper(methodKey)
    return methodValue, nil
}

func getParamObject(resultMap map[string]interface{}, apiDef *meta.ApiDefinition) ([]interface{}, error) {
    pathsMap, ok := resultMap[tagPaths].(map[string]interface{})
    if !ok {
        return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_EMPTY_KEY_ERROR, tagPaths))
    }
    pathKey, err := getKeyFromMap(pathsMap)
    if err != nil {
        return nil, err
    }
    if basePath, ok := resultMap[tagBasePath].(string); ok && basePath != util.RefSeparator {
        // 若base_path有值且不为“/”，则路径先拼接base_path的值
        apiDef.Request.Path = basePath
    }
    apiDef.Request.Path += pathKey
    pathItemMap, ok := pathsMap[pathKey].(map[string]interface{})
    if !ok {
        util.CLIDebug("Failed to parse path " + pathKey)
        return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, tagPaths))
    }

    // 获取公共参数
    commonParamArr, ok := pathItemMap[tagParameters].([]interface{})
    if !ok {
        util.CLIDebug("No common parameters.")
    }
    methodValue, err := getOperationObject(resultMap, pathItemMap, apiDef)
    if err != nil {
        return nil, err
    }
    // 设置x-apiexplorer-auth
    apiDef.Request.XApiExplorerAuth = true
    if xApiExplorerAuth, ok := methodValue[tagXApiExplorerAuth].(bool); ok {
        apiDef.Request.XApiExplorerAuth = xApiExplorerAuth
    }

    setApiDefDescriptionAndPathConsumers(methodValue, apiDef)

    // 返回接口参数：接口没有参数时返回公共参数；接口有参数时返回公共参数和接口参数
    paramArr, ok := methodValue[tagParameters].([]interface{})
    if !ok {
        if commonParamArr != nil {
            return commonParamArr, nil
        }
        return nil, nil
    }

    if commonParamArr != nil {
        // 公共参数存在
        paramArr, err = mergeCommonParameters(commonParamArr, paramArr)
        if err != nil {
            return nil, err
        }
    }
    return paramArr, nil
}

// 合并公共参数和接口参数
// 取出公共参数的name 如果有则遍历接口参数通过name判断是否存在
// 如果没有name 则看是否有$ref 如果有则通过$ref 判断
// 如果都没有直接报错 参数不正确
func mergeCommonParameters(commonParamArr, paramArr []interface{}) ([]interface{}, error) {
    for _, comPara := range commonParamArr {
        duplicate := false
        var err error
        comParaMap, ok := comPara.(map[string]interface{})
        if !ok {
            util.CLIDebug("Failed to convert common parameter to map type.")
            return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, tagParameters))
        }
        comName, ok := comParaMap[tagName].(string)
        if !ok {
            // name不存在
            comRefName, ok := comParaMap[tagRef].(string)
            if !ok {
                util.CLIDebug("Parameter name and $ref do not exist.")
                return nil, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_PARAM_VALUE_MISSING_ERROR, tagName))
            }
            // 是ref引用的参数
            duplicate, err = checkParamExists(tagRef, comRefName, paramArr)
            if err != nil {
                return nil, err
            }

        } else {
            duplicate, err = checkParamExists(tagName, comName, paramArr)
            if err != nil {
                return nil, err
            }
        }
        if !duplicate {
            paramArr = append(paramArr, comPara)
        }
    }
    return paramArr, nil
}

func checkParamExists(propertyName string, value string, paramArr []interface{}) (bool, error) {
    for _, methodPara := range paramArr {
        paraMap, ok := methodPara.(map[string]interface{})
        if !ok {
            util.CLIDebug("Failed to convert method parameter to map type.")
            return false, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_API_DETAILS_GET_FAILED_WRONG_VALUE_ERROR, tagParameters))
        }
        v1, ok := paraMap[propertyName].(string)
        if !ok {
            continue
        }
        if value == v1 {
            return true, nil
        }
    }
    return false, nil
}

func parseAndReturnApiDefinitionV2(resultMap map[string]interface{}) (*meta.ApiDefinition, error) {
    var apiDef meta.ApiDefinition
    // 设置consumes
    if consumers, ok := resultMap[tagConsumes].(string); ok && len(consumers) > 0 && consumers != "*/*" {
        apiDef.Request.ContentType = strings.Split(consumers, quoteSeparator)[1]
    }
    // 设置groupId
    if groupId, ok := resultMap[tagGroupId].(string); ok && len(groupId) > 0 {
        apiDef.GroupId = groupId
    }

    paramArr, err := getParamObject(resultMap, &apiDef)
    if err != nil {
        return nil, err
    }

    ResultMap = resultMap
    // 解析参数中的相互引用
    replaceParamArrayReference(paramArr)
    // 将参数层层解析并赋值给apiDef：所有参数组装完成赋值给apiDef.Params；body体参数组装body模板赋值给apiDef.Request.Body
    err = setApiDefinition(paramArr, &apiDef, false)
    if err != nil {
        return nil, err
    }

    return &apiDef, nil
}

func parseStringAndFile(upItem map[string]interface{}, paramKey string, paramValue *meta.UserParamValue, innerParam meta.InnerParam) error {
    if err := IsStringValueValid(&innerParam, paramValue.Value); err != nil {
        return err
    }

    upItem[paramKey] = valueForDryRun(paramValue)
    return nil
}

func parseInteger(upItem map[string]interface{}, paramKey string, paramValue *meta.UserParamValue, innerParam meta.InnerParam) error {
    value, err := IsIntegerValueValid(&innerParam, paramValue.Value)
    if err != nil {
        return err
    }
    if isDryRun() && paramValue.IsEncrypt {
        upItem[paramKey] = util.AnonymousString
        return nil
    }
    upItem[paramKey] = value
    return nil
}

func parseNumberAndFloat(upItem map[string]interface{}, paramKey string, paramValue *meta.UserParamValue, innerParam meta.InnerParam) error {
    value, err := IsFloatValueValid(&innerParam, paramValue.Value)
    if err != nil {
        return err
    }
    if isDryRun() && paramValue.IsEncrypt {
        upItem[paramKey] = util.AnonymousString
    } else {
        upItem[paramKey] = value
    }
    return nil
}

func parseBoolean(upItem map[string]interface{}, paramKey string, paramValue *meta.UserParamValue, innerParam meta.InnerParam) error {
    boolValue, err := strconv.ParseBool(paramValue.Value)
    if err != nil {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, innerParam.ParamType, paramKey))
    }
    if isDryRun() && paramValue.IsEncrypt {
        upItem[paramKey] = util.AnonymousString
    } else {
        upItem[paramKey] = boolValue
    }
    return nil
}

// 判断是否是dry-run模式
func isDryRun() bool {
    return util.DryRunMode
}

// 给map中的数组类型参数的对应索引位赋值
func parseArrayLike(upItem map[string]interface{}, index int, paramKey string, paramValue *meta.UserParamValue, innerParam meta.InnerParam) error {
    if err := IsArrayValueValid(&innerParam, upItem[paramKey].([]interface{}), paramKey); err != nil {
        return err
    }
    paramType := getArrayParamType(innerParam.ParamType)
    upItemMap := map[string]interface{}{paramKey: paramValue.Value}
    if paramFunc, ok := parseParamKeyAndValue[paramType]; ok {
        err := paramFunc(upItemMap, paramKey, paramValue, innerParam)
        if err != nil {
            return err
        }
    }
    if index == 1 {
        tmpInterface := make([]interface{}, 1)
        tmpInterface[0] = upItemMap[paramKey]
        upItem[paramKey] = tmpInterface
    } else {
        (upItem[paramKey].([]interface{}))[index-1] = upItemMap[paramKey]
    }
    return nil
}

// 获取数组类型参数的最里层的参数类型
func getArrayParamType(paramType string) string {
    if !paramTypeIsItem(paramType) {
        return paramType
    }
    compile := regexp.MustCompile("array<(.*)>")
    for paramTypeIsItem(paramType) {
        subMatch := compile.FindStringSubmatch(paramType)
        if len(subMatch) == 2 {
            paramType = subMatch[1]
        } else {
            return paramType
        }
    }
    return paramType
}

// 给预留索引位的数组中的对应索引位赋值
func parseSliceArrayLike(upItem *[]interface{}, index int, paramKey string, paramValue *meta.UserParamValue, innerParam meta.InnerParam) error {
    if err := IsArrayValueValid(&innerParam, *upItem, paramKey); err != nil {
        return err
    }
    if index > len(*upItem) {
        return fmt.Errorf(util.GetMessage(util.MSG_PARAM_FAILED_INDEX_OUT_RANGE_ERROR))
    }
    paramType := getArrayParamType(innerParam.ParamType)
    upItemMap := map[string]interface{}{paramKey: paramValue.Value}
    if paramFunc, ok := parseParamKeyAndValue[paramType]; ok {
        err := paramFunc(upItemMap, paramKey, paramValue, innerParam)
        if err != nil {
            return err
        }
    }
    (*upItem)[index-1] = upItemMap[paramKey]
    return nil
}

// 校验string类型的参数的枚举值和长度
func IsStringValueValid(paramStruct *meta.InnerParam, paramValue string) error {
    if paramValue == util.ParamWithEmptyValue {
        paramValue = util.NullString
    }
    if len(paramStruct.EnumValue) > 0 {
        return checkEnumValue(paramStruct, paramValue)
    }

    if paramStruct.MinLength == 0 && paramStruct.MaxLength == 0 {
        return nil
    }
    valueLen := len(paramValue)
    if paramStruct.MinLength > 0 && paramStruct.MaxLength <= 0 {
        if float64(valueLen) < paramStruct.MinLength {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_LENGTH_ERROR, paramStruct.ParamName, convertMinValue(paramStruct.MinLength)))
        }
        return nil
    }
    if float64(valueLen) < paramStruct.MinLength || float64(valueLen) > paramStruct.MaxLength {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_LENGTH_ERROR, paramStruct.ParamName, convertMinAndMaxValue(paramStruct.MinLength, paramStruct.MaxLength)))
    }
    return nil
}

// 校验是否符合枚举值
func checkEnumValue(paramStruct *meta.InnerParam, paramValue string) error {
    enumList := make([]string, len(paramStruct.EnumValue))
    for key, enumValue := range paramStruct.EnumValue {
        enumStr, err := util.InterfaceToString(paramStruct.ParamName, enumValue)
        if err != nil {
            continue
        }
        enumList[key] = enumStr
        if paramValue == enumStr {
            return nil
        }
    }
    return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_ENUM_ERROR, paramStruct.ParamName, config.BracketSliceToString(enumList)))
}

// 校验Integer类型参数的最大和最小值
func IsIntegerValueValid(paramStruct *meta.InnerParam, paramValue string) (int, error) {
    value, err := strconv.Atoi(paramValue)
    if err != nil {
        return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, paramStruct.ParamType, paramStruct.ParamName))
    }
    if len(paramStruct.EnumValue) > 0 {
        return value, checkEnumValue(paramStruct, paramValue)
    }
    if paramStruct.Minimum != math.MinInt64 && float64(value) < paramStruct.Minimum {
        if paramStruct.Maximum == math.MaxInt64 {
            return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramStruct.ParamName, convertMinValue(paramStruct.Minimum)))
        }
        return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramStruct.ParamName, convertMinAndMaxValue(paramStruct.Minimum, paramStruct.Maximum)))
    }
    if paramStruct.Maximum != math.MaxInt64 && float64(value) > paramStruct.Maximum {
        if paramStruct.Minimum == math.MinInt64 {
            return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramStruct.ParamName, convertMaxValue(paramStruct.Maximum)))
        }
        return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramStruct.ParamName, convertMinAndMaxValue(paramStruct.Minimum, paramStruct.Maximum)))
    }
    return value, nil
}

// 校验float类型参数的最大和最小值
func IsFloatValueValid(paramStruct *meta.InnerParam, paramValue string) (float64, error) {
    value, err := strconv.ParseFloat(paramValue, floatCount)
    if err != nil {
        return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, paramStruct.ParamType, paramStruct.ParamName))
    }
    if len(paramStruct.EnumValue) > 0 {
        return value, checkEnumValue(paramStruct, paramValue)
    }
    if paramStruct.Minimum != math.MinInt64 && value < paramStruct.Minimum {
        if paramStruct.Maximum == math.MaxInt64 {
            return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramStruct.ParamName, convertMinValue(paramStruct.Minimum)))
        }
        return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramStruct.ParamName, convertMinAndMaxValue(paramStruct.Minimum, paramStruct.Maximum)))
    }
    if paramStruct.Maximum != math.MaxInt64 && value > paramStruct.Maximum {
        if paramStruct.Minimum == math.MinInt64 {
            return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramStruct.ParamName, convertMaxValue(paramStruct.Maximum)))
        }
        return 0, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramStruct.ParamName, convertMinAndMaxValue(paramStruct.Minimum, paramStruct.Maximum)))
    }
    return value, nil
}

// 校验bool类型的参数
func IsBoolValueValid(paramStruct *meta.InnerParam, paramValue string) error {
    _, err := strconv.ParseBool(paramValue)
    if err != nil {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_TYPE_VALUE_ERROR, paramStruct.ParamType, paramStruct.ParamName))
    }
    return nil
}

// 数组元素个数校验
func IsArrayValueValid(paramStruct *meta.InnerParam, paramValue []interface{}, paramKey string) error {
    itemLen := len(paramValue)
    if paramStruct.MaxItems > 0 && float64(itemLen) > paramStruct.MaxItems {
        return fmt.Errorf(util.GetMessageWithThreeParam(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, paramKey, strconv.FormatFloat(paramStruct.MinItems, 'f', -1, 64), strconv.FormatFloat(paramStruct.MaxItems, 'f', -1, 64)))
    }
    return nil
}

func convertMinValue(min float64) string {
    return fmt.Sprintf("Min.: %s", strconv.FormatFloat(min, 'f', -1, 64))
}

func convertMaxValue(min float64) string {
    return fmt.Sprintf("Max.: %s", strconv.FormatFloat(min, 'f', -1, 64))
}

func convertMinAndMaxValue(min, max float64) string {
    return fmt.Sprintf("Min.: %s; max.: %s", strconv.FormatFloat(min, 'f', -1, 64), strconv.FormatFloat(max, 'f', -1, 64))
}

func doOutput(result string, response *http.Response, cliContext *Context) {
    if response.Header != nil {
        if requestId, ok := response.Header["X-Request-Id"]; ok && len(requestId) > 0 {
            util.CliLogInfo(fmt.Sprintf("API response X-Request-Id is %s.", requestId[0]))
            util.CLIDebug(fmt.Sprintf("API response X-Request-Id is %s.", requestId[0]))
        }
    }
    if notNeedPrintBody(cliContext.command.service, cliContext.command.operation) {
        result = util.NullString
    }

    if cliContext.command.HandleAfterRequest != nil {
        err := cliContext.command.HandleAfterRequest(result, response, cliContext)
        if err != nil {
            util.Errorln(err)
            return
        }
    } else {
        processOutput(result, cliContext)
    }
}

// 格式化输出：表格打印或json打印
func processOutput(body string, cliContext *Context) {
    if len(body) == 0 {
        return
    }
    if cliContext.command.Output.QueryOutput != nil {
        util.FormatOutput(cliContext.command.Output.QueryOutput, body, cliContext.Write)
    } else if cliContext.command.Output.OutputFormat == util.TableFormat {
        util.TableOutput(body, cliContext.command.Output)
    } else {
        util.PrintPrettyJson(cliContext.command.Output, body, cliContext.Write)
    }
}
