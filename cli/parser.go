package cli

import (
    "bytes"
    "fmt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "net/http"
    "regexp"
    "sort"
    "strconv"
    "strings"
)

func parseResponseBody(response *http.Response) ([]byte, error) {

    bodyByte, err := ioutil.ReadAll(response.Body)
    if err != nil {
        return nil, err
    }

    defer func() {
        if response != nil {
            err = response.Body.Close()
        }
    }()

    if len(string(bodyByte)) == 0 {
        return nil, fmt.Errorf(util.GetMessage(util.MSG_APIINFO_RESPONSE_BODY_EMPTY_ERROR, config.Language))
    }

    if !isSuccess(response.StatusCode) {
        return nil, fmt.Errorf(string(bodyByte))
    }

    return bodyByte, nil
}

func parseRegionList(RegionListByte []byte) ([]string, error) {
    var regionListMap = make(map[string]interface{})
    var regionList []string
    err := util.ConvertStrToMap(string(RegionListByte), &regionListMap)
    if err != nil {
        return nil, err
    }

    if regionListSlice, ok := regionListMap["regions"].([]interface{}); ok {
        for _, item := range regionListSlice {
            if itemMap, ok := item.(map[string]interface{}); ok {
                tempRegion, ret := itemMap["region_id"].(string)
                if !ret {
                    return nil, fmt.Errorf(util.GetMessage1(util.MSG_RESPONSE_PARSE_FAILED_ERROR, config.Language, "region_id"))
                }
                regionList = append(regionList, tempRegion)
            }
        }
        return regionList, nil
    }

    return nil, fmt.Errorf(util.GetMessage1(util.MSG_RESPONSE_PARSE_FAILED_ERROR, config.Language, meta.RegionListFile))
}

// 接口信息保存在serviceApis中
func parseOperations(response *http.Response, operationList *meta.OperationList) (apiCount uint16, err error) {
    var dataMap = make(map[string]interface{})
    bodyByte, err := parseResponseBody(response)
    if err != nil {
        return
    }

    err = util.ConvertStrToMap(string(bodyByte), &dataMap)
    if err != nil {
        return
    }

    count, isExist := dataMap["count"].(float64)
    if !isExist {
        err = fmt.Errorf(util.GetMessage1(util.MSG_RESPONSE_PARSE_FAILED_ERROR, config.Language, "count"))
        return
    }
    if count == 0 {
        err = fmt.Errorf(util.GetMessage(util.MSG_SERVICE_NO_API_ERROR, config.Language))
        return
    }
    apiCount = uint16(count)

    apiArr, ok := dataMap["apis"].([]interface{})
    if !ok {
        err = fmt.Errorf(util.GetMessage(util.MSG_SERVICE_NO_API_ERROR, config.Language))
        return
    }
    parseApiArr(apiArr, operationList)
    return
}

func parseApiArr(apiArr []interface{}, operationList *meta.OperationList) {
    for index := 0; index < len(apiArr); index++ {
        // 接口版本切片
        if apiMap, ok := apiArr[index].(map[string]interface{}); ok {
            if operation, ok := apiMap["name"].(string); ok {
                // 尚无版本信息，就赋值空切片
                if versions := operationList.ApiList[operation]; versions == nil {
                    operationList.ApiList[operation] = make([]string, 0)
                }
                // 如果没有版本号(旧的返回值), 则接口版本为空切片
                isMult, ok := apiMap["is_multiple_version"].(bool)
                if !ok {
                    continue
                }
                // 有版本信息，说明服务为多版本服务
                if !operationList.IsMultiple && isMult {
                    operationList.IsMultiple = isMult
                }
                // 有版本信息就添加版本信息
                if infoVersion, ok := apiMap["info_version"].(string); ok {
                    addApiVersion(operationList, infoVersion, operation)
                }
            }
        }
    }
}

func addApiVersion(operationList *meta.OperationList, infoVersion, operation string) {
    if len(operationList.ApiList[operation]) == 0 {
        operationList.ApiList[operation] = append(operationList.ApiList[operation], infoVersion)
    } else {
        repeat := false
        for i := 0; i < len(operationList.ApiList[operation]); i++ {
            if operationList.ApiList[operation][i] == infoVersion {
                repeat = true
                break
            }
        }
        if !repeat {
            operationList.ApiList[operation] = append(operationList.ApiList[operation], infoVersion)
            // 按字母顺序保存
            sort.Strings(operationList.ApiList[operation])
        }
    }
}

func getServiceName(service string) string {
    var name string

    if strings.Contains(service, config.OneSpaceStr) {
        arr := strings.Split(service, config.OneSpaceStr)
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

func getOperationsFromRemote(service string) (operationList *meta.OperationList, err error) {
    util.CLIDebug(fmt.Sprintf("ApiListUrl=%v", config.ApiListUrl))

    offset := uint16(0)
    // offset不是pageNum是偏移量从多少开始
    // one page 100 api info, one request one page
    operationList = &meta.OperationList{}
    apis := make(map[string][]string)
    operationList.ApiList = apis
    for {
        url := config.ApiListUrl + "?productshort=" + getServiceName(service) + "&is_cli_used=true&offset=" + fmt.Sprintf("%v", offset) + "&limit=100"
        request, err := http.NewRequest(getMethod, url, bytes.NewBuffer([]byte("")))
        if err != nil {
            return nil, err
        }

        response, err := sendRequest(request)
        if err != nil {
            if config.ApiListUrl == config.ApiExplorerDomain+"/v2/apis" {
                config.ApiListUrl = config.ApiExplorerBackup + "/v2/apis"
                continue
            }
            config.ApiListUrl = config.ApiExplorerDomain + "/v2/apis"
            return nil, fmt.Errorf(util.GetMessage(util.MSG_APIS_GET_FAILED_ERROR, config.Language))
        }

        apiCount, err := parseOperations(response, operationList)
        if err != nil {
            if config.ApiListUrl == config.ApiExplorerDomain+"/v2/apis" {
                config.ApiListUrl = config.ApiExplorerBackup + "/v2/apis"
                continue
            }
            config.ApiListUrl = config.ApiExplorerDomain + "/v2/apis"
            return nil, err
        }

        offset = offset + 100
        if apiCount <= offset {
            break
        }
    }
    return operationList, nil
}

func parseServices(resultMap map[string]interface{}, services, globalServices []string) ([]string, []string) {
    serviceArr, ok := resultMap["products"].([]interface{})
    if !ok {
        return nil, nil
    }

    for index := 0; index < len(serviceArr); index++ {
        if serviceMap, ok := serviceArr[index].(map[string]interface{}); ok {
            if serviceName, isExist := serviceMap["productshort"].(string); isExist {
                services = append(services, serviceName)
                // 全球服务添加到 globalServices 中
                if isGlobal, ok1 := serviceMap["is_global"].(bool); ok1 && isGlobal {
                    globalServices = append(globalServices, serviceName)
                }
            }
        }
    }

    return services, globalServices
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
    }

}

func getAndReplaceReference(refStr string, paramMap map[string]interface{}) {
    path := strings.ReplaceAll(refStr, refPrefix, config.NullString)
    refTmpArr := strings.Split(path, refSeparator)
    refValue := util.GetObject(ResultMap, path, refSeparator)
    paramMap[refTmpArr[len(refTmpArr)-1]] = refValue
    replaceReference(refValue)
}

func replaceParamReference(paramMap map[string]interface{}) {
    if refStr, ok := paramMap[tagRef].(string); ok {
        getAndReplaceReference(refStr, paramMap)
        return
    }

    pos, ok := paramMap[tagIn].(string)
    if !ok {
        return
    }

    if schemaMap, ok := paramMap[tagSchema].(map[string]interface{}); ok && pos == tagBody {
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
    if inPara.ParamType == config.NullString {
        return false
    }

    if inPara.Position == config.NullString {
        return false
    }

    return true
}

func setSingleLevelParamValue(paramMapTmp map[string]interface{}, outParamArr *[]meta.InnerParam) error {
    var paramTmpValue meta.InnerParam

    // 非body参数当前认为只有一层$ref
    if refStr, ok := paramMapTmp[tagRef].(string); ok {
        refTmpArr := strings.Split(refStr, refSeparator)
        // $ref=#/components/parameters/auth-token
        refMap, ok := paramMapTmp[refTmpArr[len(refTmpArr)-1]].(map[string]interface{})
        if !ok {
            util.CLIDebug(fmt.Sprintf("parse.setSingleLevelParamValue get ref param failed:%s", refStr))
            return fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
        }
        return setSingleLevelParamValue(refMap, outParamArr)
    }

    pos, ok := paramMapTmp[inStr].(string)
    if !ok {
        util.CLIDebug("parse.setSingleLevelParamValue get position failed")
        return fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
    }

    // 此接口处理非body param
    if pos == tagBody {
        return nil
    }

    setParamInfo(paramMapTmp, &paramTmpValue)

    if pos == string(query) {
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
        return fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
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
        case paramPositionheader:
            headerParams = append(headerParams, item)
        case paramPositionFormData:
            formParams = append(formParams, item)
        default:
            return nil, fmt.Errorf(util.GetMessage2(util.MSG_PARAM_INVALID_POSITION_ERROR, config.Language, item.ParamName, item.Position))
        }
    }

    if len(headerParams) != 0 {
        outputParams = sortByPosition(outputParams, headerParams)
    }

    if len(pathParams) != 0 {
        outputParams = sortByPosition(outputParams, pathParams)
    }

    if len(queryParams) != 0 {
        outputParams = sortByPosition(outputParams, queryParams)
    }

    if len(formParams) != 0 {
        outputParams = sortByPosition(outputParams, formParams)
    }

    if len(bodyParams) != 0 {
        outputParams = sortByPosition(outputParams, bodyParams)
    }

    return outputParams, nil
}

func setRefParam(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (value interface{}, err error) {
    if refStr, ok := paramMap[tagRef].(string); ok {
        refTmpArr := strings.Split(refStr, refSeparator)
        if nextTmp, ok := paramMap[refTmpArr[len(refTmpArr)-1]].(map[string]interface{}); ok {
            return setBodyParams(nextTmp, isRequired, inParam, outParamArr)
        }
    }
    return
}

func isParamRequired(paramRequiredArr []interface{}, key string) bool {
    for i := 0; i < len(paramRequiredArr); i++ {
        if str, isExist := paramRequiredArr[i].(string); isExist && (key == str) {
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
    if minNum, ok := nextParam[minimum].(float64); ok {
        paramTmp.Minimum = minNum
    }
    if maxNum, ok := nextParam[maximum].(float64); ok {
        paramTmp.Maximum = maxNum
    }
}

func setParamType(paramMap map[string]interface{}, paramTmp *meta.InnerParam, isLastLevel bool) {
    inParamType := paramTmp.ParamType
    paramType, ok := paramMap[typeStr].(string)
    if !ok {
        // swagger v3处理
        schemaMap, v3 := paramMap[tagSchema].(map[string]interface{})
        if v3 {
            paramType, ok = schemaMap[tagType].(string)
            if !ok {
                paramTmp.ParamType = inParamType
                return
            }
            paramMap = schemaMap
        }
    }
    if paramType == config.NullString {
        paramTmp.ParamType = inParamType
        return
    }

    if inParamType == config.NullString || inParamType == string(arrayType) {
        paramTmp.ParamType = paramType
    }

    if string(arrayType) == paramType && (string(arrayType) != inParamType) { // 解决array重复添加[N]
        paramTmp.ParamType = paramType
        setParamArray(paramMap, paramTmp)
    }

    if !isLastLevel {
        return
    }

    if inParamType == string(arrayType) { // 最后一层才需要将array细化为array<string>、array<object>等
        setParamArrayType(paramTmp)
    }

    if paramType == string(stringType) {
        setParamLengthRange(paramMap, paramTmp)
    } else if util.IsContainParam(paramType, numberTypeList) {
        setParamNumRange(paramMap, paramTmp)
    }
}

func setParamDefault(nextParam map[string]interface{}, paramTmp *meta.InnerParam) {
    if defaultValue, ok := nextParam[config.DefaultProfile].(interface{}); ok {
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
    if paramTmp.ParamType == string(arrayType) {
        if paramTmp.ParamName == config.NullString {
            paramTmp.ParamName += config.ParamArray
        } else {
            paramTmp.ParamName += config.Separator + config.ParamArray
        }

        setParamItemRange(paramMap, paramTmp)
        if enumItem, ok := paramMap[tagItems].(map[string]interface{}); ok {
            setParamEnum(enumItem, paramTmp)
        }
    }
}

func setParamRequired(paramMap map[string]interface{}, paramTmp *meta.InnerParam, key string, inParam meta.InnerParam) {
    paramTmp.Required = false
    if (!inParam.Required) && (inParam.ParamName != config.NullString) {
        paramTmp.Required = false
    } else if paramRequired, ok := paramMap[tagRequired].([]interface{}); ok {
        paramTmp.Required = isParamRequired(paramRequired, key)
    }
}

func setSingleParam(paramMap map[string]interface{}, properMap map[string]interface{}, key string, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (value interface{}, err error) {
    nextParam, ok := properMap[key].(map[string]interface{})
    if !ok {
        return
    }

    var paramTmp meta.InnerParam
    var namePrefix string

    if inParam.ParamName != config.NullString {
        namePrefix = inParam.ParamName + config.Separator
    }
    paramTmp.SpecType = inParam.SpecType

    paramTmp.ParamName = namePrefix + key
    paramTmp.Alias = paramTmp.ParamName
    setParamUsage(nextParam, &paramTmp)
    setParamType(nextParam, &paramTmp, false)
    setParamDefault(nextParam, &paramTmp)
    setParamEnum(nextParam, &paramTmp)
    setParamRequired(paramMap, &paramTmp, key, inParam)

    return setBodyParams(nextParam, paramTmp.Required, paramTmp, outParamArr)
}

func parseProperties(paramMap map[string]interface{}, inParam meta.InnerParam, key string, outParamArr *[]meta.InnerParam) (value interface{}, err error) {
    properMap, ok := paramMap[key].(map[string]interface{})
    if !ok {
        return
    }

    if inParam.ParamType == string(arrayType) {
        valueArr := make([]interface{}, 1)
        value = valueArr
        tmpValue := make(map[string]interface{})
        valueArr[0] = tmpValue
        for key := range properMap {
            tmpValue[key], err = setSingleParam(paramMap, properMap, key, inParam, outParamArr)
            if err != nil {
                return nil, err
            }
        }
    } else {
        valueArr := make(map[string]interface{}, len(properMap))
        value = valueArr
        for key := range properMap {
            valueArr[key], err = setSingleParam(paramMap, properMap, key, inParam, outParamArr)
            if err != nil {
                return nil, err
            }
        }
    }
    return
}

func isInvalidDefaultValue(defaultValue interface{}) bool {
    return (defaultValue == nil) || (defaultValue == config.NullString) || (defaultValue == "\"\"") || (defaultValue == "\"'")
}

func getDefaultValue(param meta.InnerParam) interface{} {
    if !isInvalidDefaultValue(param.Default) {

        return param.Default
    }

    return config.NullString
}

func setParamArrayType(inParam *meta.InnerParam) {
    matched := false
    for paramType, arrayParamType := range arrayParamType {
        if strings.EqualFold(paramType, inParam.ParamType) {
            matched = true
            inParam.ParamType = arrayParamType
            break
        }
    }
    if !matched {
        inParam.ParamType = string(arrayType)
    }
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

    setParamType(paramMap, &inParam, true)
    if desc, ok := paramMap[tagDescription].(string); (inParam.Usage == config.NullString) && ok {
        inParam.Usage = desc
    }

    pos := tagBody
    if tmpPos, ok := paramMap[tagIn].(string); ok {
        pos = tmpPos
    } else if inParam.Position != config.NullString { // 为了支持query为数组的解析
        pos = inParam.Position
    }

    setParamEnum(paramMap, &inParam)
    setParamDefault(paramMap, &inParam)
    inParam.Position = pos
    inParam.Alias = inParam.ParamName

    if !isParamValid(inParam) {
        util.CLIDebug("parse.setOtherParamValueInBody parse param failed")
        return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
    }

    *outParamArr = append(*outParamArr, inParam)

    var value interface{}
    if isRequired {
        value = getDefaultValue(inParam)
    } else {
        value = config.NullString
    }

    return value, nil
}

func setItemType(paramMap map[string]interface{}, inParam *meta.InnerParam) {
    if _, ok := paramMap[tagItems].(map[string]interface{}); ok {
        setParamType(paramMap, inParam, false)
    }
}

func setArrayParamValue(tmpValue interface{}, value interface{}) (interface{}, error) {

    if tmpValueArr, ok := tmpValue.([]interface{}); ok { /* allOf ref的参数为array，则allOf properties的必定为array */
        if valueArr, isExist := value.([]interface{}); isExist {
            if tmpValueMap, ok := tmpValueArr[0].(map[string]interface{}); ok {
                for key := range tmpValueMap {
                    if tmpV, isExist := valueArr[0].(map[string]interface{}); isExist {
                        tmpV[key] = tmpValueMap[key]
                    } else {
                        util.CLIDebug("parse.setArrayParamValue parse param failed:no item in array")
                        return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
                    }
                }
            }
        } else {
            util.CLIDebug("parse.setArrayParamValue parse param failed:is not array")
            return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
        }
    } else if tmpValueMap, ok := tmpValue.(map[string]interface{}); ok {
        for key := range tmpValueMap {
            if tmpV, isExist := value.(map[string]interface{}); isExist {
                tmpV[key] = tmpValueMap[key]
            } else {
                util.CLIDebug(fmt.Sprintf("parse.setArrayParamValue parse param failed:%s not exist", key))
                return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
            }
        }
    }
    return value, nil
}

func setItemBody(paramMap map[string]interface{}, key string, value interface{}) interface{} {
    // 这里使用value为string类型来判断是否最后倒数第二层
    if key == tagItems && paramMap[typeStr].(string) == string(arrayType) {
        if str, ok := value.(string); ok {
            tmpValue := make([]interface{}, 1)
            value = tmpValue
            tmpValue[0] = str
        } else if newMap, ok := value.(map[string]interface{}); ok {
            keyFlag := true
            for k := range newMap {
                if k != config.NullString {
                    keyFlag = false
                }
            }
            if keyFlag {
                tmpValue := make([]interface{}, 1)
                value = tmpValue
                tmpValue[0] = newMap
            }

        }
    }
    return value
}

func setOtherParamInBody(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (value interface{}, err error) {
    isHasNextParam := false
    setItemType(paramMap, &inParam)

    for key := range paramMap {
        if tmp, ok := paramMap[key].(map[string]interface{}); ok {
            value, err = setBodyParams(tmp, isRequired, inParam, outParamArr)
            if err != nil {
                return nil, err
            }
            value = setItemBody(paramMap, key, value)
            isHasNextParam = true
        } else if tmp, ok := paramMap[key].([]interface{}); ok && (key == tagAllOf || key == tagOneOf) {
            inParam.SpecType = key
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
                value, err = setArrayParamValue(tmpValue, value)
                if err != nil {
                    return nil, err
                }
            }
        }
    }

    if name, ok := paramMap[tagName].(string); ok && inParam.ParamName == config.NullString {
        inParam.ParamName = name
    }
    if isHasNextParam {
        return value, nil
    }

    return setOtherParamValueInBody(paramMap, isRequired, inParam, outParamArr)
}

func parseAdditionalProperties(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (interface{}, error) {
    additionalMap, ok := paramMap[tagAdditionalProperties].(map[string]interface{})
    if !ok {
        util.CLIDebug("parse.parseAdditionalProperties parse failed:additionalProperties not exist")
        return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
    }

    if paramType, ok := paramMap[tagType].(string); ok && paramType == tagObject {
        tmpMap := make(map[string]interface{})
        // additionalProperties key，string type
        if inParam.ParamName == config.NullString {
            inParam.ParamName = config.ParamObject
        } else {
            inParam.ParamName += config.Separator + config.ParamObject
        }
        inParam.ParamType = paramType
        value, err := setBodyParams(additionalMap, isRequired, inParam, outParamArr)
        if err != nil {
            return nil, err
        }

        tmpMap[config.NullString] = value

        return tmpMap, nil
    }

    return setBodyParams(additionalMap, isRequired, inParam, outParamArr)
}

func parseAdditionalPropertiesTrue(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (interface{}, error) {
    _, ok := paramMap[tagAdditionalProperties].(bool)
    if !ok {
        util.CLIDebug("parse.parseAdditionalPropertiesTrue parse failed:additionalProperties not exist")
        return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
    }

    if paramType, ok := paramMap[tagType].(string); ok && paramType == tagObject {
        tmpMap := make(map[string]interface{})
        additionalMap := make(map[string]interface{})

        // additionalProperties true  自定义格式
        if inParam.ParamName == config.NullString {
            inParam.ParamName = config.ParamObject
        } else {
            inParam.ParamName += config.Separator + config.ParamObject
        }

        inParam.ParamType = paramType
        additionalMap[tagType] = tagObject
        value, err := setBodyParams(additionalMap, isRequired, inParam, outParamArr)
        if err != nil {
            return nil, err
        }

        tmpMap[config.NullString] = value

        return tmpMap, nil
    }

    util.CLIDebug("parse.parseAdditionalPropertiesTrue parse failed:additionalProperties is not object")
    return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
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
    } else if _, ok := paramMap[tagAdditionalProperties].(bool); ok {
        return parseAdditionalPropertiesTrue(paramMap, isRequired, inParam, outParamArr)
    } else {
        return setOtherParamInBody(paramMap, isRequired, inParam, outParamArr)
    }
}

func getOtherParam(paramArr []interface{}) ([]meta.InnerParam, error) {
    var otherParams []meta.InnerParam

    for i := 0; i < len(paramArr); i++ {
        paramMapTmp, ok := paramArr[i].(map[string]interface{})
        if !ok {
            util.CLIDebug(fmt.Sprintf("parse.getOtherParam parse param failed:item of %v is not map[string]interface{}", i))
            return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
        }

        err := setSingleLevelParamValue(paramMapTmp, &otherParams)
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

    bodyParamMap, err := getBodyParamMap(paramArr)
    if err != nil {
        return nil, err
    }
    if bodyParamMap == nil {
        return nil, nil
    }

    var tmpParam meta.InnerParam
    tmpParam.ParamName = config.NullString
    tmpParam.Required = true
    bodyMap[tagBody], err = setBodyParams(bodyParamMap, tmpParam.Required, tmpParam, &bodyParams)
    if err != nil {
        return nil, err
    }
    sort.Sort(ParamSlice(bodyParams))

    return bodyParams, nil
}

func setApiDefinitionParam(paramArr []interface{}, apiDef *meta.ApiDefinition) (map[string]interface{}, error) {
    bodyMap := make(map[string]interface{})

    otherParams, err := getOtherParam(paramArr)
    if err != nil {
        return nil, err
    }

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

    apiDef.Request.Path = strings.Replace(apiDef.Request.Path, "{", "{{", -1)
    apiDef.Request.Path = strings.Replace(apiDef.Request.Path, "}", "}}", -1)

    if apiDef.Request.Scheme == config.NullString {
        apiDef.Request.Scheme = tagHttps
    }
}

func setApiDefinitionDescription(methodValue map[string]interface{}, apiDef *meta.ApiDefinition) {

    if desc, ok := methodValue[tagDescription].(string); ok {
        apiDef.Description = desc
    }
}

func setApiDefinition(paramArr []interface{}, apiDef *meta.ApiDefinition) error {

    bodyMap, err := setApiDefinitionParam(paramArr, apiDef)
    if err != nil {
        return err
    }

    setApiDefinitionRequest(bodyMap, apiDef)

    return nil
}

func setParamInfo(paramMap map[string]interface{}, inParam *meta.InnerParam) {
    if name, ok := paramMap[tagName].(string); ok {
        inParam.ParamName = name
    }

    inParam.Alias = inParam.ParamName
    setParamUsage(paramMap, inParam)
    setParamType(paramMap, inParam, true)
    setParamDefault(paramMap, inParam)
    setParamEnum(paramMap, inParam)
    if pos, ok := paramMap[tagIn].(string); ok {
        inParam.Position = pos
    }

    if required, ok := paramMap[tagRequired].(bool); ok {
        inParam.Required = required
    }
}

func getBodyParamMap(paramArr []interface{}) (map[string]interface{}, error) {

    for i := 0; i < len(paramArr); i++ {
        paramMapTmp, ok := paramArr[i].(map[string]interface{})
        if !ok {
            util.CLIDebug("param format error")
            return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
        }

        if refStr, ok := paramMapTmp[tagRef].(string); ok {
            refTmpArr := strings.Split(refStr, refSeparator)
            refMap, ok := paramMapTmp[refTmpArr[len(refTmpArr)-1]].(map[string]interface{})
            if !ok {
                util.CLIDebug(fmt.Sprintf("parse.getBodyParamMap get ref param failed:%s is not exist", refStr))
                return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
            }

            paramMapTmp = refMap
        }

        pos, ok := paramMapTmp[tagIn].(string)
        if !ok {
            util.CLIDebug("param format error:have no in")
            return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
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
    util.CLIDebug("parse.getMethodFromMap failed:incorrect data returned")
    return config.NullString, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
}

func getKeyFromMap(tmpMap map[string]interface{}) (string, error) {
    var keys []string
    for k := range tmpMap {
        keys = append(keys, k)
    }

    if len(keys) == 1 {
        return keys[0], nil
    }
    util.CLIDebug("parse.getKeyFromMap failed:incorrect data returned")
    return config.NullString, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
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
            util.CLIDebug(fmt.Sprintf("parse.getOperationObject failed:%s not exit", methodKey))
            return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
        }

        refArr := strings.Split(refStr, refSeparator)
        refValue, ok := resultMap[refArr[1]].(map[string]interface{})
        if !ok {
            util.CLIDebug(fmt.Sprintf("parse.getOperationObject failed:%s not exit", refArr[1]))
            return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
        }

        methodKey = refArr[2]
        methodValue, ok = refValue[methodKey].(map[string]interface{})
        if !ok {
            util.CLIDebug(fmt.Sprintf("parse.getOperationObject failed:%s not map[string]interface", methodKey))
            return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
        }
    } else {
        var isExist bool
        methodValue, isExist = pathValue[methodKey].(map[string]interface{})
        if !isExist {
            util.CLIDebug(fmt.Sprintf("parse.getOperationObject failed:%s not map[string]interface", methodKey))
            return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
        }
    }

    apiDef.Request.Method = strings.ToUpper(methodKey)
    return methodValue, nil
}

func getParamObject(resultMap map[string]interface{}, apiDef *meta.ApiDefinition) ([]interface{}, error) {
    pathsMap, ok := resultMap[tagPaths].(map[string]interface{})
    if !ok {
        util.CLIDebug("parse.getParamObject failed:paths not exist")
        return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
    }

    pathKey, err := getKeyFromMap(pathsMap)
    if err != nil {
        return nil, err
    }
    if basePath, ok := resultMap[tagBasePath].(string); ok && basePath != refSeparator {
        // 若base_path有值且不为“/”，则路径先拼接base_path的值
        apiDef.Request.Path = basePath
    }
    apiDef.Request.Path += pathKey

    if hostValue, ok := resultMap[tagHost].(string); ok && len(hostValue) != 0 {
        apiDef.Request.Host = hostValue
    }

    pathItemMap, ok := pathsMap[pathKey].(map[string]interface{})
    if !ok {
        util.CLIDebug(fmt.Sprintf("parse.getParamObject failed:%s not map[string]interface", pathKey))
        return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
    }

    // 获取公共参数
    commonParamArr, ok := pathItemMap[tagParameters].([]interface{})
    if !ok {
        util.CLIDebug("No common parameters")
    }
    methodValue, err := getOperationObject(resultMap, pathItemMap, apiDef)
    if err != nil {
        return nil, err
    }
    // 设置x-apiexplorer-auth
    apiDef.Request.XApiexplorerAuth = true
    if xApiexplorerAuth, ok := methodValue[tagXApiExplorerAuth].(bool); ok {
        apiDef.Request.XApiexplorerAuth = xApiexplorerAuth
    }

    setApiDefinitionDescription(methodValue, apiDef)

    // there can be no parameters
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
            util.CLIDebug("parse.mergeCommonParameters failed:common parameters is not correct")
            return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
        }
        comName, ok := comParaMap[tagName].(string)
        if !ok {
            // name不存在
            comRefName, ok := comParaMap[tagRef].(string)
            if ok {
                // 是ref引用的参数
                duplicate, err = checkParamExists(tagRef, comRefName, paramArr)
                if err != nil {
                    return nil, err
                }
            } else {
                util.CLIDebug("parse.mergeCommonParameters failed:ref not exist")
                return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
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

func checkParamExists(key string, value string, paramArr []interface{}) (bool, error) {
    for _, methodPara := range paramArr {
        paraMap, ok := methodPara.(map[string]interface{})
        if !ok {
            util.CLIDebug("parse.checkParamExists failed:methodPara convert failed")
            return false, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR, config.Language))
        }
        v1, ok := paraMap[key].(string)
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
    if consumers, ok := resultMap[tagConsumes].(string); ok && len(consumers) > 0 {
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
    replaceParamArrayReference(paramArr)

    err = setApiDefinition(paramArr, &apiDef)
    if err != nil {
        return nil, err
    }

    return &apiDef, nil
}

func parseStringAndFile(upItem map[string]interface{}, index int, paramKey, paramValue string, innerParam meta.InnerParam) error {
    if !IsStringValueValid(&innerParam, paramValue) {
        return fmt.Errorf(util.GetMessage3(util.MSG_PARAM_INVALID_VALUE_ERROR, config.Language, paramKey, paramValue, innerParam.ParamType))
    }

    upItem[paramKey] = paramValue
    return nil
}

func parseInteger(upItem map[string]interface{}, index int, paramKey, paramValue string, innerParam meta.InnerParam) error {

    ok, value := IsIntegerValueValid(&innerParam, paramValue)
    if !ok {
        return fmt.Errorf(util.GetMessage3(util.MSG_PARAM_INVALID_VALUE_ERROR, config.Language, paramKey, paramValue, string(integerType)))
    }

    upItem[paramKey] = value
    return nil
}

func parseNumberAndFloat(upItem map[string]interface{}, index int, paramKey, paramValue string, innerParam meta.InnerParam) error {
    ok, value := IsFloatValueValid(&innerParam, paramValue)
    if !ok {
        return fmt.Errorf(util.GetMessage3(util.MSG_PARAM_INVALID_VALUE_ERROR, config.Language, paramKey, paramValue, innerParam.ParamType))
    }

    upItem[paramKey] = value
    return nil
}

func parseBoolean(upItem map[string]interface{}, index int, paramKey, paramValue string, innerParam meta.InnerParam) error {
    boolValue, err := strconv.ParseBool(paramValue)
    if err != nil {
        return fmt.Errorf(util.GetMessage3(util.MSG_PARAM_INVALID_VALUE_ERROR, config.Language, paramKey, paramValue, string(booleanType)))
    }

    upItem[paramKey] = boolValue
    return nil
}

func parseArrayLike(upItem map[string]interface{}, index int, paramKey, paramValue string, innerParam meta.InnerParam) error {
    if !IsArrayValueValid(&innerParam, upItem[paramKey].([]interface{})) {
        return fmt.Errorf(util.GetMessage3(util.MSG_PARAM_INVALID_ARRAYVALUE_ERROR, config.Language, strconv.Itoa(index), paramValue, innerParam.ParamType))
    }

    if index == 1 {
        tmpInterface := make([]interface{}, 1)
        tmpInterface[0] = paramValue
        upItem[paramKey] = tmpInterface
    } else {
        (upItem[paramKey].([]interface{}))[index-1] = paramValue
    }
    return nil
}

func IsStringValueValid(paramStruct *meta.InnerParam, paramValue string) bool {
    if len(paramStruct.EnumValue) > 0 {
        enumList := make([]string, len(paramStruct.EnumValue))
        for key, value := range paramStruct.EnumValue {
            if enumStr, ok := value.(string); ok {
                enumList[key] = enumStr
                if paramValue == enumStr {
                    return true
                }
            }
        }
        fmt.Println(util.GetMessage2(util.MSG_PARAM_INVALID_ENUM_ERROR, config.Language, paramStruct.ParamName, "["+strings.Join(enumList, "; ")+"]"))
        return false
    }
    // 校验正则表达式
    isSpeicalRegexp := strings.Contains(paramStruct.Pattern, "?!") || strings.Contains(paramStruct.Pattern, "?=") || strings.Contains(paramStruct.Pattern, "?<=") || strings.Contains(paramStruct.Pattern, "?<!") || strings.Contains(paramStruct.Pattern, "\\u")
    if paramStruct.Pattern != config.NullString && !isSpeicalRegexp {
        regexpStr, err := regexp.Compile(paramStruct.Pattern)
        if err != nil || !regexpStr.MatchString(paramValue) {
            fmt.Println(util.GetMessage3(util.MSG_PARAM_INVALID_PATTERN_ERROR, config.Language, paramStruct.ParamName, paramValue, paramStruct.Pattern))
            return false
        }
        return true
    }

    if paramStruct.MinLength == 0 && paramStruct.MaxLength == 0 {
        return true
    }
    valueLen := len(paramValue)
    if float64(valueLen) < paramStruct.MinLength || float64(valueLen) > paramStruct.MaxLength {
        fmt.Println(util.GetMessage3(util.MSG_PARAM_INVALID_LENGTH_ERROR, config.Language, paramStruct.ParamName, fmt.Sprintf("%v", paramStruct.MinLength), fmt.Sprintf("%v", paramStruct.MaxLength)))
        return false
    }
    return true
}

func IsIntegerValueValid(paramStruct *meta.InnerParam, paramValue string) (bool, int) {

    value, err := strconv.Atoi(paramValue)
    if err != nil || value < 0 {
        fmt.Println(util.GetMessage2(util.MSG_PARAM_INVALID_INTEGER_ERROR, config.Language, paramStruct.ParamName, paramValue))
        return false, 0
    }

    if paramStruct.Minimum == 0 && paramStruct.Maximum == 0 {
        return true, value
    }

    if float64(value) < paramStruct.Minimum || float64(value) > paramStruct.Maximum {
        fmt.Println(util.GetMessage4(util.MSG_PARAM_OUTOFRANGE_ERROR, config.Language, paramStruct.ParamName, paramValue, fmt.Sprintf("%v", paramStruct.Minimum), fmt.Sprintf("%v", paramStruct.Maximum)))
        return false, 0
    }

    return true, value
}

func IsFloatValueValid(paramStruct *meta.InnerParam, paramValue string) (bool, float64) {

    value, err := strconv.ParseFloat(paramValue, floatCount)
    if err != nil || value < 0 {
        fmt.Println(util.GetMessage2(util.MSG_PARAM_INVALID_FLOAT_ERROR, config.Language, paramStruct.ParamName, paramValue))
        return false, 0
    }

    if paramStruct.Minimum == 0 && paramStruct.Maximum == 0 {
        return true, value
    }

    if value < paramStruct.Minimum || value > paramStruct.Maximum {
        fmt.Println(util.GetMessage4(util.MSG_PARAM_OUTOFRANGE_ERROR, config.Language, paramStruct.ParamName, paramValue, fmt.Sprintf("%v", paramStruct.Minimum), fmt.Sprintf("%v", paramStruct.Maximum)))
        return false, 0
    }

    return true, value
}

func IsArrayValueValid(paramStruct *meta.InnerParam, paramValue []interface{}) bool {

    if paramStruct.MinItems == 0 && paramStruct.MaxItems == 0 {
        return true
    }

    itemLen := len(paramValue)
    if float64(itemLen) > paramStruct.MaxItems {
        fmt.Println(util.GetMessage3(util.MSG_PARAM_ITEMS_OUTOFRANGE_ERROR, config.Language, paramStruct.ParamName, fmt.Sprintf("%v", paramStruct.MinItems), fmt.Sprintf("%v", paramStruct.MaxItems)))
        return false
    }

    return true
}

func doOutput(result string, response *http.Response, cliContext *Context) {

    if !needPrintBody(cliContext.command.service, cliContext.command.operation) {
        result = config.NullString
    }

    if cliContext.command.HandleAfterRequest != nil {
        err := cliContext.command.HandleAfterRequest(result, response, cliContext)
        if err != nil {
            fmt.Println(err)
            return
        }
    } else {
        format := getOutputFormat(cliContext)
        processOutput(result, format, cliContext.command.definition)
    }
}

func getOutputFormat(cliContext *Context) string {

    input := cliContext.inputParams
    for _, v := range input {
        if strings.HasPrefix(strings.ToLower(v), paramOutputCols) || strings.HasPrefix(strings.ToLower(v), paramOutputRows) {
            return config.TableFormat
        }
    }

    value := getValueFromOptions(config.Output, cliContext.options)
    if len(value) != 0 {
        return value
    }

    if len(cliContext.profile.OutputFormat) > 0 {
        return cliContext.profile.OutputFormat
    }

    return config.RawFormat
}

func checkJsonInputParam(jsonInputMap map[string]interface{}) bool {
    for jsonInputKey := range jsonInputMap {
        if util.IsContainParam(jsonInputKey, jsonInputTarget) {
            return true
        }
    }
    return false
}