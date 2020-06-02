package cli

import (
        "bytes"
        "fmt"
        "hwcloudcli/config"
        "hwcloudcli/meta"
        "hwcloudcli/util"
        "io/ioutil"
        "net/http"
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
                if nil != response {
                        err = response.Body.Close()
                }
        }()

        if 0 == len(string(bodyByte)) {
                return nil, fmt.Errorf(util.GetMessage(util.MSG_APIINFO_RESPONSE_BODY_EMPTY_ERROR,config.Language))
        }

        if !isSuccess(response.StatusCode) {
                return nil, fmt.Errorf(string(bodyByte))
        }

        return bodyByte, nil
}

func parseEndpoint(endpointByte []byte) ([]meta.ServiceGroupInfo, error) {

        endpointMap := make(map[string]interface{})
        err := util.ConvertStrToMap(string(endpointByte), &endpointMap)
        if nil != err {
                return nil, err
        }

        if endpointGroupSlice, ok := endpointMap["groups"].([]interface{}); ok {
                var endpointGroup []meta.ServiceGroupInfo
                groupInfo := meta.ServiceGroupInfo{}
                for _, item := range endpointGroupSlice {
                        if itemMap, ok := item.(map[string]interface{}); ok {
                                groupInfo.Region, ok = itemMap["region_id"].(string)
                                if !ok {
                                        return nil, fmt.Errorf(util.GetMessage1(util.MSG_RESPONSE_PARSE_FAILED_ERROR,config.Language,"region_id"))
                                }

                                groupInfo.GroupId, ok = itemMap["group_id"].(string)
                                if !ok {
                                        return nil, fmt.Errorf(util.GetMessage1(util.MSG_RESPONSE_PARSE_FAILED_ERROR,config.Language,"group_id"))
                                }

                                groupInfo.Endpoint, ok = itemMap["domain_url"].(string)
                                if !ok {
                                        return nil, fmt.Errorf(util.GetMessage1(util.MSG_RESPONSE_PARSE_FAILED_ERROR,config.Language,"domain_url"))
                                }

                                endpointGroup = append(endpointGroup, groupInfo)
                        }
                }

                return endpointGroup, nil
        }

        return nil, fmt.Errorf(util.GetMessage1(util.MSG_RESPONSE_PARSE_FAILED_ERROR,config.Language,"endpoint"))
}

func parseOperations(response *http.Response) (operations []string, apiCount uint16, err error) {
        var dataMap = make(map[string]interface{})
        bodyByte, err := parseResponseBody(response)
        if nil != err {
                return
        }

        err = util.ConvertStrToMap(string(bodyByte), &dataMap)
        if nil != err {
                return
        }

        count, isExist := dataMap["count"].(float64)
        if !isExist {
                err = fmt.Errorf(util.GetMessage1(util.MSG_RESPONSE_PARSE_FAILED_ERROR,config.Language,"count"))
                return
        }
        if 0 == count {
                err = fmt.Errorf(util.GetMessage(util.MSG_SERVICE_NO_API_ERROR,config.Language))
                return
        }
        apiCount = uint16(count)

        apiArr, ok := dataMap["apis"].([]interface{})
        if !ok {
                err = fmt.Errorf(util.GetMessage(util.MSG_SERVICE_NO_API_ERROR,config.Language))
                return
        }

        for index := 0; index < len(apiArr); index++ {
                if apiMap, ok := apiArr[index].(map[string]interface{}); ok {
                        if operation, ok := apiMap["name"].(string); ok {
                                operations = append(operations, operation)
                        }
                }
        }

        return
}

func getServiceName(service string) string {
        var name string
        space := " "

        if strings.Contains(service, space) {
                arr := strings.Split(service, space)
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

func getOperationsFromRemote(service string) ([]string, error) {
        util.CLIDebug(fmt.Sprintf("ApiListUrl=%v", config.ApiListUrl))
        var operations []string
        offset := uint16(0)
        /* offset不是pgaeNum是偏移量从多少开始 */
        /* one page 100 api info, one request one page */
        for {
                url := config.ApiListUrl + "?productshort=" + getServiceName(service) + "&offset=" + fmt.Sprintf("%v", offset) + "&limit=100"
                request, err := http.NewRequest("GET", url, bytes.NewBuffer([]byte("")))
                if nil != err {
                        return nil, err
                }

                response, err := sendRequest(request)
                if nil != err {
                        return nil, fmt.Errorf(util.GetMessage(util.MSG_APIS_GET_FAILED_ERROR,config.Language))
                }

                operationsEachTime, apiCount, err := parseOperations(response)
                if nil != err {
                        return nil, err
                }

                operations = append(operations, operationsEachTime...)
                offset = offset + 100
                if apiCount <= offset {
                        break
                }
        }

        return operations, nil
}

func parseServices(resultMap map[string]interface{}, services []string) []string {
        serviceArr, ok := resultMap["products"].([]interface{})
        if !ok {
                return nil
        }

        for index := 0; index < len(serviceArr); index++ {
                if serviceMap, ok := serviceArr[index].(map[string]interface{}); ok {
                        if serviceName, isExist := serviceMap["productshort"].(string); isExist {
                                services = append(services, serviceName)
                        }
                }
        }

        return services
}

func replaceReference(refValue interface{}) {
        refValueMap, ok := refValue.(map[string]interface{})
        if !ok {
                return
        }

        if refStr, ok := refValueMap[TAG_REF].(string); ok {
                getAndReplaceReference(refStr, refValueMap)
        }

        if paramPropertiesMap, ok := refValueMap[TAG_PROPERTIES].(map[string]interface{}); ok {
                for key := range paramPropertiesMap {
                        replaceReference(paramPropertiesMap[key])
                }

        } else if paramPropertiesMap, ok := refValueMap[TAG_ADDITIONALPROPERTIES].(map[string]interface{}); ok {
                replaceReference(paramPropertiesMap)

        } else if nil != refValueMap[TAG_ITEMS] {
                replaceReference(refValueMap[TAG_ITEMS])

        } else if nil != refValueMap[TAG_ALLOF] {
                allOfArr, ok := refValueMap[TAG_ALLOF].([]interface{})
                if !ok {
                        return
                }
                for index := 0; index < len(allOfArr); index++ {
                        replaceReference(allOfArr[index])
                }
        } else if nil != refValueMap[TAG_ONEOF] {
                oneOfArr, ok := refValueMap[TAG_ONEOF].([]interface{})
                if !ok {
                        return
                }
                for index := 0; index < len(oneOfArr); index++ {
                        replaceReference(oneOfArr[index])
                }
        }

}

func getAndReplaceReference(refStr string, paramMap map[string]interface{}) {
        path := strings.ReplaceAll(refStr, REF_PREFIX, config.NullString)
        refTmpArr := strings.Split(path, REF_SEPARATOR)
        refValue := util.GetObject(ResultMap, path, REF_SEPARATOR)
        paramMap[refTmpArr[len(refTmpArr)-1]] = refValue
        replaceReference(refValue)
}

func replaceParamReference(paramMap map[string]interface{}) {
        if refStr, ok := paramMap[TAG_REF].(string); ok {
                getAndReplaceReference(refStr, paramMap)
                return
        }

        pos, ok := paramMap[TAG_IN].(string)
        if !ok {
                return
        }

        if schemaMap, ok := paramMap[TAG_SCHEMA].(map[string]interface{}); ok && "body" == pos {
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
        if nil != err {
                return err
        }

        return nil
}

func isParamValid(inPara meta.InnerParam) bool {
        if "" == inPara.ParamType {
                return false
        }

        if "" == inPara.Position {
                return false
        }

        return true
}

func setSingleLevelParamValue(paramMapTmp map[string]interface{}, outParamArr *[]meta.InnerParam) error {
        var paramTmpValue meta.InnerParam

        /* 非body参数当前认为只有一层$ref */
        if refStr, ok := paramMapTmp[TAG_REF].(string); ok {
                refTmpArr := strings.Split(refStr, REF_SEPARATOR)
                //$ref=#/components/parameters/auth-token
                refMap, ok := paramMapTmp[refTmpArr[len(refTmpArr)-1]].(map[string]interface{})
                if !ok {
                        util.CLIDebug(fmt.Sprintf("parse.setSingleLevelParamValue get ref param failed:%s",refStr))
                        return fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
                }
                return setSingleLevelParamValue(refMap, outParamArr)
        }

        pos, ok := paramMapTmp[inStr].(string)
        if !ok {
                util.CLIDebug("parse.setSingleLevelParamValue get position failed")
                return fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
        }

        /* 此接口处理非body param */
        if "body" == pos {
                return nil
        }

        setParamInfo(paramMapTmp, &paramTmpValue)

        if pos == string(QUERY) {
                //swagger v2
                if _, ok := paramMapTmp[TAG_ITEMS].(map[string]interface{}); ok {
                        return parseQueryItem(paramMapTmp, paramTmpValue, outParamArr)
                }
                //swagger v3 query 数组
                v3schemaMap, ok := paramMapTmp[TAG_SCHEMA].(map[string]interface{})
                if ok {
                        if _, ok := v3schemaMap[TAG_ITEMS].(map[string]interface{}); ok {
                                return parseQueryItem(v3schemaMap, paramTmpValue, outParamArr)
                        }
                }
        }

        if !isParamValid(paramTmpValue) {
                return fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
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
                case "body":
                        bodyParams = append(bodyParams, item)
                case "path":
                        pathParams = append(pathParams, item)
                case "query":
                        queryParams = append(queryParams, item)
                case "header":
                        headerParams = append(headerParams, item)
                case "formData":
                        formParams = append(formParams, item)
                default:
                        return nil, fmt.Errorf(util.GetMessage2(util.MSG_PARAM_INVALID_POSITION_ERROR,config.Language,item.ParamName,item.Position))
                }
        }

        if 0 != len(headerParams) {
                outputParams = sortByPosition(outputParams, headerParams)
        }

        if 0 != len(pathParams) {
                outputParams = sortByPosition(outputParams, pathParams)
        }

        if 0 != len(queryParams) {
                outputParams = sortByPosition(outputParams, queryParams)
        }

        if 0 != len(formParams) {
                outputParams = sortByPosition(outputParams, formParams)
        }

        if 0 != len(bodyParams) {
                outputParams = sortByPosition(outputParams, bodyParams)
        }

        return outputParams, nil
}

func setRefParam(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (value interface{}, err error) {
        if refStr, ok := paramMap[TAG_REF].(string); ok {
                refTmpArr := strings.Split(refStr, REF_SEPARATOR)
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
        if usage, ok := nextParam["description"].(string); ok {
                paramTmp.Usage = usage
        }
}

func setParamItemRange(nextParam map[string]interface{}, paramTmp *meta.InnerParam) {
        if minItems, ok := nextParam["minItems"].(float64); ok {
                paramTmp.MinItems = minItems
        }
        if maxItems, ok := nextParam["maxItems"].(float64); ok {
                paramTmp.MaxItems = maxItems
        }
}

func setParamLengthRange(nextParam map[string]interface{}, paramTmp *meta.InnerParam) {
        if minLength, ok := nextParam["minLength"].(float64); ok {
                paramTmp.MinLength = minLength
        }
        if maxLength, ok := nextParam["maxLength"].(float64); ok {
                paramTmp.MaxLength = maxLength
        }
}

func setParamNumRange(nextParam map[string]interface{}, paramTmp *meta.InnerParam) {
        if minNum, ok := nextParam["minimum"].(float64); ok {
                paramTmp.Minimum = minNum
        }
        if maxNum, ok := nextParam["maximum"].(float64); ok {
                paramTmp.Maximum = maxNum
        }
}

func setParamType(paramMap map[string]interface{}, paramTmp *meta.InnerParam, isLastLevel bool) {
        inParamType := paramTmp.ParamType
        paramType, ok := paramMap[typeStr].(string)
        if !ok {
                //swagger v3处理
                schemaMap, v3 := paramMap[TAG_SCHEMA].(map[string]interface{})
                if (v3) {
                        paramType, ok = schemaMap[TAG_TYPE].(string)
                        if (!ok) {
                                paramTmp.ParamType = inParamType
                                return
                        }
                        paramMap = schemaMap
                }
        }
        if config.NullString == string(paramType) {
                paramTmp.ParamType = inParamType
                return
        }

        if "" == inParamType || string(ARRAY) == inParamType {
                paramTmp.ParamType = paramType
        }

        if string(ARRAY) == paramType && (string(ARRAY) != inParamType) { // 解决array重复添加[N]
                paramTmp.ParamType = paramType
                setParamArray(paramMap, paramTmp)
        }

        if !isLastLevel {
                return
        }

        if string(ARRAY) == inParamType { // 最后一层才需要将array细化为array<string>、array<object>等
                setParamArrayType(paramTmp)
        }

        if string(STRING) == paramType {
                setParamLengthRange(paramMap, paramTmp)
        } else if string(INTEGER) == paramType {
                setParamNumRange(paramMap, paramTmp)
        }
}

func convertInterfaceToString(name interface{}) (string, error) {
        if result, ok := name.(string); ok {
                return result, nil
        } else if result, ok := name.(float64); ok {
                return strconv.FormatFloat(result, 'f', -1, 64), nil
        } else if result, ok := name.(bool); ok {
                return strconv.FormatBool(result), nil
        } else if result, ok := name.(int64); ok {
                return strconv.FormatInt(result, 10), nil
        } else { //do nothing
                util.CLIDebug(fmt.Sprintf("unsupport the type of %v", name))
                return "", fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
        }
}

func setParamDefault(nextParam map[string]interface{}, paramTmp *meta.InnerParam) {
        if defaultValue, ok := nextParam["default"].(interface{}); ok {
                doubleQuotes := "\"\""
                if doubleQuotes == defaultValue {
                        return
                }
                paramTmp.Default = defaultValue
        }
}

func setParamEnum(nextParam map[string]interface{}, paramTmp *meta.InnerParam) {
        if enumValue, ok := nextParam["enum"].([]interface{}); ok {
                paramTmp.EnumValue = nil // 防止多次append枚举值
                paramTmp.EnumValue = append(paramTmp.EnumValue, enumValue...)
        }
}

func setParamArray(paramMap map[string]interface{}, paramTmp *meta.InnerParam) {
        if string(ARRAY) == paramTmp.ParamType {
                if "" == paramTmp.ParamName {
                        paramTmp.ParamName += config.ParamArray
                } else {
                        paramTmp.ParamName += config.Separator + config.ParamArray
                }

                setParamItemRange(paramMap, paramTmp)
                if enumItem, ok := paramMap["items"].(map[string]interface{}); ok {
                        setParamEnum(enumItem, paramTmp)
                }
        }
}

func setParamRequired(paramMap map[string]interface{}, paramTmp *meta.InnerParam, key string, inParam meta.InnerParam) {
        paramTmp.Required = false
        if (!inParam.Required) && ("" != inParam.ParamName) {
                paramTmp.Required = false
        } else if paramRequired, ok := paramMap[REQUIRED].([]interface{}); ok {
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

        if "" != inParam.ParamName {
                namePrefix = inParam.ParamName + config.Separator
        }

        paramTmp.ParamName = namePrefix + key
        paramTmp.Alias = paramTmp.ParamName
        setParamUsage(nextParam, &paramTmp)
        setParamType(nextParam, &paramTmp, false)
        setParamDefault(nextParam, &paramTmp)
        setParamEnum(nextParam, &paramTmp)
        setParamRequired(paramMap, &paramTmp, key, inParam)

        return setBodyParams(nextParam, inParam.Required, paramTmp, outParamArr)
}

func parseProperties(paramMap map[string]interface{}, inParam meta.InnerParam, key string, outParamArr *[]meta.InnerParam) (value interface{}, err error) {
        properMap, ok := paramMap[key].(map[string]interface{})
        if !ok {
                return
        }

        if string(ARRAY) == inParam.ParamType {
                valueArr := make([]interface{}, 1)
                value = valueArr
                tmpValue := make(map[string]interface{})
                valueArr[0] = tmpValue
                for key := range properMap {
                        tmpValue[key], err = setSingleParam(paramMap, properMap, key, inParam, outParamArr)
                        if nil != err {
                                return nil, err
                        }
                }
        } else {
                valueArr := make(map[string]interface{}, len(properMap))
                value = valueArr
                for key := range properMap {
                        valueArr[key], err = setSingleParam(paramMap, properMap, key, inParam, outParamArr)
                        if nil != err {
                                return nil, err
                        }
                }
        }
        return
}

func isInvalidDefaultValue(defaultValue interface{}) bool {
        return (nil == defaultValue) || ("" == defaultValue) || ("\"\"" == defaultValue) || ("\"'" == defaultValue)
}

func getDefaultValue(param meta.InnerParam) string {
        if !isInvalidDefaultValue(param.Default) {
                defaultValue, err := convertInterfaceToString(param.Default)
                if nil != err {
                        return ""
                }

                return defaultValue
        }

        return ""
}

func setParamArrayType(inParam *meta.InnerParam) {
        if string(STRING) == inParam.ParamType {
                inParam.ParamType = string(ARRAY_STRING)
        } else if string(INTEGER) == inParam.ParamType {
                inParam.ParamType = string(ARRAY_INTERGER)
        } else if string(OBJECT) == inParam.ParamType {
                inParam.ParamType = string(ARRAY_OBJECT)
        } else {
                inParam.ParamType = string(ARRAY)
        }
}

func setOtherParamValueInBody(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (interface{}, error) {

        /* 这里是为了解决$ref和properties有相同的param，需要用properties覆盖掉ref param的问题 */
        for index := 0; index < len(*outParamArr); index++ {
                comParam := (*outParamArr)[index]
                if comParam.ParamName == inParam.ParamName {
                        *outParamArr = append((*outParamArr)[:index], (*outParamArr)[index+1:]...)
                        break
                }
        }

        setParamType(paramMap, &inParam, true)
        if desc, ok := paramMap["description"].(string); ("" == inParam.Usage) && ok {
                inParam.Usage = desc
        }

        pos := "body"
        if tmpPos, ok := paramMap["in"].(string); ok {
                pos = tmpPos
        } else if "" != inParam.Position { // 为了支持query为数组的解析
                pos = inParam.Position
        }

        setParamEnum(paramMap, &inParam)
        setParamDefault(paramMap, &inParam)
        inParam.Position = pos
        inParam.Alias = inParam.ParamName

        if !isParamValid(inParam) {
                util.CLIDebug("parse.setOtherParamValueInBody parse param failed")
                return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
        }

        *outParamArr = append(*outParamArr, inParam)

        var value interface{}
        if isRequired {
                value = getDefaultValue(inParam)
        } else {
                value = ""
        }

        return value, nil
}

func setItemType(paramMap map[string]interface{}, inParam *meta.InnerParam) {
        if _, ok := paramMap["items"].(map[string]interface{}); ok {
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
                                                return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
                                        }
                                }
                        }
                } else {
                        util.CLIDebug("parse.setArrayParamValue parse param failed:is not array")
                        return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
                }
        } else if tmpValueMap, ok := tmpValue.(map[string]interface{}); ok {
                for key := range tmpValueMap {
                        if tmpV, isExist := value.(map[string]interface{}); isExist {
                                tmpV[key] = tmpValueMap[key]
                        } else {
                                util.CLIDebug(fmt.Sprintf("parse.setArrayParamValue parse param failed:%s not exist",key))
                                return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
                        }
                }
        }
        return value, nil
}

func setItemBody(paramMap map[string]interface{}, key string, value interface{}) interface{} {
	/* 这里使用value为string类型来判断是否最后倒数第二层 */
	if str, ok := value.(string); ok && key == TAG_ITEMS && paramMap["type"].(string) == string(ARRAY) {
		tmpValue := make([]interface{}, 1)
		value = tmpValue
		tmpValue[0] = str
	}

	return value
}

func setOtherParamInBody(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (value interface{}, err error) {
        isHasNextParam := false
        setItemType(paramMap, &inParam)

        for key := range paramMap {
                if tmp, ok := paramMap[key].(map[string]interface{}); ok {
                        value, err = setBodyParams(tmp, isRequired, inParam, outParamArr)
                        if nil != err {
                                return nil, err
			}
			value = setItemBody(paramMap, key, value)
                        isHasNextParam = true
                } else if tmp, ok := paramMap[key].([]interface{}); ok && (key == TAG_ALLOF || key == TAG_ONEOF) {
                        for index := 0; index < len(tmp); index++ {
                                tmpMap, isExist := tmp[index].(map[string]interface{})
                                if !isExist {
                                        continue
                                }

                                setParamType(paramMap, &inParam, false)
                                tmpValue, err := setBodyParams(tmpMap, isRequired, inParam, outParamArr)
                                if nil != err {
                                        return nil, err
                                }

                                isHasNextParam = true
                                if nil == value {
                                        value = tmpValue
                                        continue
                                }
                                value, err = setArrayParamValue(tmpValue, value)
                                if nil != err {
                                        return nil, err
                                }
                        }
                }
        }

        if name, ok := paramMap["name"].(string); ok && "" == inParam.ParamName {
                inParam.ParamName = name
        }
        if isHasNextParam {
                return value, nil
        }

        return setOtherParamValueInBody(paramMap, isRequired, inParam, outParamArr)
}

func parseAdditionalProperties(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (interface{}, error) {
        additionalMap, ok := paramMap[TAG_ADDITIONALPROPERTIES].(map[string]interface{})
        if !ok {
                util.CLIDebug("parse.parseAdditionalProperties parse failed:additionalProperties not exist")
                return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
        }

        if paramType, ok := paramMap[TAG_TYPE].(string); ok && "object" == paramType {
                tmpMap := make(map[string]interface{})
                /* additionalProperties key，string type */
                if "" == inParam.ParamName {
                        inParam.ParamName = config.ParamObject
                } else {
                        inParam.ParamName += config.Separator + config.ParamObject
                }
                inParam.ParamType = paramType
                value, err := setBodyParams(additionalMap, isRequired, inParam, outParamArr)
                if nil != err {
                        return nil, err
                }

                tmpMap[""] = value

                return tmpMap, nil
        }

        return setBodyParams(additionalMap, isRequired, inParam, outParamArr)
}

func parseAdditionalPropertiesTrue(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (interface{}, error) {
        _, ok := paramMap[TAG_ADDITIONALPROPERTIES].(bool)
        if !ok {
                util.CLIDebug("parse.parseAdditionalPropertiesTrue parse failed:additionalProperties not exist")
                return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
        }

        if paramType, ok := paramMap[TAG_TYPE].(string); ok && "object" == paramType {
                tmpMap := make(map[string]interface{})
                additionalMap := make(map[string]interface{})

                /* additionalProperties true  自定义格式*/
                if "" == inParam.ParamName {
                        inParam.ParamName = config.ParamObject
                } else {
                        inParam.ParamName += config.Separator + config.ParamObject
                }

                inParam.ParamType = paramType
                additionalMap[TAG_TYPE] = "object"
                value, err := setBodyParams(additionalMap, isRequired, inParam, outParamArr)
                if nil != err {
                        return nil, err
                }

                tmpMap[""] = value

                return tmpMap, nil
        }

        util.CLIDebug("parse.parseAdditionalPropertiesTrue parse failed:additionalProperties is not object")
        return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
}

func setBodyParams(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (interface{}, error) {
        if _, ok := paramMap[TAG_REF]; ok {
                return setRefParam(paramMap, isRequired, inParam, outParamArr)
        } else if _, ok := paramMap[TAG_PROPERTIES].(map[string]interface{}); ok {
                return parseProperties(paramMap, inParam, TAG_PROPERTIES, outParamArr)
        } else if _, ok := paramMap[TAG_ITEMS].(map[string]interface{}); ok {
                return setOtherParamInBody(paramMap, isRequired, inParam, outParamArr)
        } else if _, ok := paramMap[TAG_ADDITIONALPROPERTIES].(map[string]interface{}); ok {
                return parseAdditionalProperties(paramMap, isRequired, inParam, outParamArr)
        } else if _, ok := paramMap[TAG_ADDITIONALPROPERTIES].(bool); ok {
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
                        util.CLIDebug(fmt.Sprintf("parse.getOtherParam parse param failed:item of %v is not map[string]interface{}",i))
                        return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
                }

                err := setSingleLevelParamValue(paramMapTmp, &otherParams)
                if nil != err {
                        return nil, err
                }
        }

        params, err := sortParams(otherParams)
        if nil != err {
                return nil, err
        }

        return params, nil
}

func getBodyParam(paramArr []interface{}, bodyMap map[string]interface{}) ([]meta.InnerParam, error) {
        var bodyParams []meta.InnerParam

        bodyParamMap, err := getBodyParamMap(paramArr)
        if nil != err {
                return nil, err
        }
        if nil == bodyParamMap {
                return nil, nil
        }

        var tmpParam meta.InnerParam
        tmpParam.ParamName = ""
        tmpParam.Required = true
        bodyMap["body"], err = setBodyParams(bodyParamMap, tmpParam.Required, tmpParam, &bodyParams)
        if nil != err {
                return nil, err
        }
        sort.Sort(ParamSlice(bodyParams))

        return bodyParams, nil
}

func setApiDefinitionParam(paramArr []interface{}, apiDef *meta.ApiDefinition) (map[string]interface{}, error) {
        bodyMap := make(map[string]interface{})

        otherParams, err := getOtherParam(paramArr)
        if nil != err {
                return nil, err
        }

        bodyParams, err := getBodyParam(paramArr, bodyMap)
        if nil != err {
                return nil, err
        }

        apiDef.Params = append(otherParams, bodyParams...)

        return bodyMap, nil
}

func setApiDefinitionRequest(bodyMap map[string]interface{}, apiDef *meta.ApiDefinition) {
        if nil != bodyMap["body"] {
                apiDef.Request.Body = bodyMap["body"]
        }

        apiDef.Request.Path = strings.Replace(apiDef.Request.Path, "{", "{{", -1)
        apiDef.Request.Path = strings.Replace(apiDef.Request.Path, "}", "}}", -1)

        if "" == apiDef.Request.Scheme {
                apiDef.Request.Scheme = "https"
        }
}

func setApiDefinitionDescription(methodValue map[string]interface{}, apiDef *meta.ApiDefinition) {

        if desc, ok := methodValue["description"].(string); ok {
                apiDef.Description = desc
        }
}

func setApiDefinition(paramArr []interface{}, apiDef *meta.ApiDefinition) error {

        bodyMap, err := setApiDefinitionParam(paramArr, apiDef)
        if nil != err {
                return err
        }

        setApiDefinitionRequest(bodyMap, apiDef)

        return nil
}

func setParamInfo(paramMap map[string]interface{}, inParam *meta.InnerParam) {
        if name, ok := paramMap["name"].(string); ok {
                inParam.ParamName = name
        }

        inParam.Alias = inParam.ParamName
        setParamUsage(paramMap, inParam)
        setParamType(paramMap, inParam, true)
        setParamDefault(paramMap, inParam)
        setParamEnum(paramMap, inParam)
        if pos, ok := paramMap["in"].(string); ok {
                inParam.Position = pos
        }

        if required, ok := paramMap["required"].(bool); ok {
                inParam.Required = required
        }
}

func getBodyParamMap(paramArr []interface{}) (map[string]interface{}, error) {

        for i := 0; i < len(paramArr); i++ {
                paramMapTmp, ok := paramArr[i].(map[string]interface{})
                if !ok {
                        util.CLIDebug("param format error")
                        return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
                }

                if refStr, ok := paramMapTmp["$ref"].(string); ok {
                        refTmpArr := strings.Split(refStr, "/")
                        refMap, ok := paramMapTmp[refTmpArr[len(refTmpArr)-1]].(map[string]interface{})
                        if !ok {
                                util.CLIDebug(fmt.Sprintf("parse.getBodyParamMap get ref param failed:%s is not exist",refStr))
                                return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
                        }

                        paramMapTmp = refMap
                }

                pos, ok := paramMapTmp["in"].(string)
                if !ok {
                        util.CLIDebug("param format error:have no in")
                        return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
                }

                if schemaMap, ok := paramMapTmp["schema"].(map[string]interface{}); ok && "body" == pos {
                        return schemaMap, nil
                }
        }

        return nil, nil
}

func getMethodFromMap(tmpMap map[string]interface{}) (string, error) {
        for k := range tmpMap {
                switch strings.ToUpper(k) {
                case METHOD_DELETE:
                        return k, nil
                case METHOD_GET:
                        return k, nil
                case METHOD_POST:
                        return k, nil
                case METHOD_PUT:
                        return k, nil
                case METHOD_PATCH:
                        return k, nil
                case METHOD_HEAD:
                        return k, nil
                case METHOD_OPTIONS:
                        return k, nil
                case METHOD_TRACE:
                        return k, nil
                }
        }
        //来到这里  情况可能为$ref=#/definitions/POST
        _,ok:=tmpMap[TAG_REF].(string)
        if(ok){
             return  TAG_REF,nil
        }
        util.CLIDebug("parse.getMethodFromMap failed:incorrect data returned")
        return config.NullString, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
}

func getKeyFromMap(tmpMap map[string]interface{}) (string, error) {
        var keys []string
        for k := range tmpMap {
                keys = append(keys, k)
        }

        if 1 != len(keys) {
                util.CLIDebug("parse.getKeyFromMap failed:incorrect data returned")
                return config.NullString, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
        }
        return keys[0], nil
}

func getOperationObject(resultMap map[string]interface{}, pathValue map[string]interface{}, apiDef *meta.ApiDefinition) (methodValue map[string]interface{}, err error) {
        methodKey, err := getMethodFromMap(pathValue)
        if nil != err {
                return nil, err
        }

        /* there are two type of key, one is $ref, the other is get/put/post/... */
        if "$ref" == methodKey {
                refStr, ok := pathValue[methodKey].(string)
                if !ok {
                        util.CLIDebug(fmt.Sprintf("parse.getOperationObject failed:%s not exit",methodKey))
                        return nil,fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
                }

                refArr := strings.Split(refStr, "/")
                refValue, ok := resultMap[refArr[1]].(map[string]interface{})
                if !ok {
                        util.CLIDebug(fmt.Sprintf("parse.getOperationObject failed:%s not exit",refArr[1]))
                        return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
                }

                methodKey = refArr[2]
                methodValue, ok = refValue[methodKey].(map[string]interface{})
                if !ok {
                        util.CLIDebug(fmt.Sprintf("parse.getOperationObject failed:%s not map[string]interface",methodKey))
                        return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
                }
        } else {
                var isExist bool
                methodValue, isExist = pathValue[methodKey].(map[string]interface{})
                if !isExist {
                        util.CLIDebug(fmt.Sprintf("parse.getOperationObject failed:%s not map[string]interface",methodKey))
                        return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
                }
        }

        apiDef.Request.Method = strings.ToUpper(methodKey)
        return methodValue, nil
}

func getParamObject(resultMap map[string]interface{}, apiDef *meta.ApiDefinition) ([]interface{}, error) {
        pathsMap, ok := resultMap["paths"].(map[string]interface{})
        if !ok {
                util.CLIDebug("parse.getParamObject failed:paths not exist")
                return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
        }

        pathKey, err := getKeyFromMap(pathsMap)
        if nil != err {
                return nil, err
        }

        apiDef.Request.Path = pathKey
        pathItemMap, ok := pathsMap[pathKey].(map[string]interface{})
        if !ok {
                util.CLIDebug(fmt.Sprintf("parse.getParamObject failed:%s not map[string]interface",pathKey))
                return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
        }
        //获取公共参数
        commonParamArr, ok := pathItemMap["parameters"].([]interface{})
        if (!ok) {
                util.CLIDebug("No common parameters")
        }
        methodValue, err := getOperationObject(resultMap, pathItemMap, apiDef)
        if nil != err {
                return nil, err
        }

        setApiDefinitionDescription(methodValue, apiDef)

        /* there can be no parameters */
        paramArr, ok := methodValue["parameters"].([]interface{})
        if !ok {
                if (commonParamArr != nil) {
                        return commonParamArr, nil
                }
                return nil, nil
        }

        if commonParamArr != nil {
                //公共参数存在
                paramArr,err = mergeCommonParameters(commonParamArr,paramArr)
                if(err != nil){
                        return nil, err
                }
        }
        return paramArr, nil
}
//合并公共参数和接口参数
//取出公共参数的name 如果有则遍历接口参数通过name判断是否存在
//如果没有name 则看是否有$ref 如果有则通过$ref 判断
//如果都没有直接报错 参数不正确
func mergeCommonParameters(commonParamArr, paramArr []interface{}) ([]interface{},error){
        for _, comPara := range commonParamArr {
                duplicate :=false
                var err error
                comParaMap,ok :=comPara.(map[string]interface{})
                if(!ok){
                        util.CLIDebug("parse.mergeCommonParameters failed:common parameters is not correct")
                        return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
                }
                comName, ok := comParaMap[TAG_NAME].(string)
                if(!ok){
                        //name不存在
                        comRefName, ok := comParaMap[TAG_REF].(string)
                        if (ok){
                               //是ref引用的参数
                                duplicate,err=checkParamExists(TAG_REF,comRefName,paramArr)
                                if(err != nil){
                                   return nil,err
                                }
                        }else{
                                util.CLIDebug("parse.mergeCommonParameters failed:ref not exist")
                                return nil, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
                        }

                }else{
                        duplicate,err=checkParamExists(TAG_NAME,comName,paramArr)
                        if(err != nil){
                                return nil,err
                        }
                }
                if !duplicate{
                        paramArr = append(paramArr, comPara)
                }
        }
        return paramArr,nil
}

func checkParamExists(key string,value string,paramArr []interface{}) (bool,error){
        for _, methodPara := range paramArr {
                paraMap,ok :=methodPara.(map[string]interface{})
                if !ok{
                        util.CLIDebug("parse.checkParamExists failed:methodPara convert failed")
                        return false, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
                }
                v1, ok := paraMap[key].(string)
                if !ok{
                        util.CLIDebug(fmt.Sprintf("parse.checkParamExists failed:%s not exist",key))
                        return false, fmt.Errorf(util.GetMessage(util.MSG_META_CONSTRUCT_ERROR,config.Language))
                }
                if value == v1 {
                        return true,nil
                }
        }
        return false,nil
}

func parseAndReturnApiDefinitionV2(resultMap map[string]interface{}) (*meta.ApiDefinition, error) {
        var apiDef meta.ApiDefinition

        paramArr, err := getParamObject(resultMap, &apiDef)
        if nil != err {
                return nil, err
        }

        ResultMap = resultMap
        replaceParamArrayReference(paramArr)

        err = setApiDefinition(paramArr, &apiDef)
        if nil != err {
                return nil, err
        }

        return &apiDef, nil
}
