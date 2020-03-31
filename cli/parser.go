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
	if !isSuccess(response.StatusCode) {
		return nil, fmt.Errorf("do http request failed")
	}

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
		return nil, fmt.Errorf("body is empty")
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
					return nil, fmt.Errorf("parse region_id failed")
				}

				groupInfo.GroupId, ok = itemMap["group_id"].(string)
				if !ok {
					return nil, fmt.Errorf("parse group_id failed")
				}

				groupInfo.Endpoint, ok = itemMap["domain_url"].(string)
				if !ok {
					return nil, fmt.Errorf("parse domain_url failed")
				}

				endpointGroup = append(endpointGroup, groupInfo)
			}
		}

		return endpointGroup, nil
	}

	return nil, fmt.Errorf("parse endponit failed")
}

func parseOperations(response *http.Response) (operations []string, apiCount float64, err error) {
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
		err = fmt.Errorf("there is no count")
		return
	}
	if 0 == count {
		err = fmt.Errorf("api count is 0")
		return
	}
	apiCount = count

	apiArr, ok := dataMap["apis"].([]interface{})
	if !ok {
		err = fmt.Errorf("there is no apis")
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
	var operations []string
	pageNum := float64(1)

	/* one page 100 api info, one request one page */
	for {
		url := config.ApiListUrl + "?productshort=" + getServiceName(service) + "&offset=" + strconv.FormatFloat(pageNum, 'f', -1, 64) + "&limit=100"
		request, err := http.NewRequest("GET", url, bytes.NewBuffer([]byte("")))
		if nil != err {
			return nil, err
		}
		setInnerRequestFlag(url)

		response, err := sendRequest(request)
		if nil != err {
			return nil, fmt.Errorf("Get operations failed, please access " + config.SupportUrl + service + ".html for more information")
		}

		operationsEachTime, apiCount, err := parseOperations(response)
		if nil != err {
			return nil, err
		}

		operations = append(operations, operationsEachTime...)
		if apiCount <= pageNum*100 {
			break
		}
		pageNum++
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
				services = append(services, strings.ToLower(serviceName))
			}
		}
	}

	return services
}

func replaceReference(resultMap map[string]interface{}, refValue interface{}) {
	refValueMap, ok := refValue.(map[string]interface{})
	if !ok {
		return
	}

	if refStr, ok := refValueMap["$ref"].(string); ok {
		getAndReplaceReference(resultMap, refStr, refValueMap)
	}

	if paramPropertiesMap, ok := refValueMap["properties"].(map[string]interface{}); ok {
		for key := range paramPropertiesMap {
			replaceReference(resultMap, paramPropertiesMap[key])
		}

	} else if paramPropertiesMap, ok := refValueMap["additionalProperties"].(map[string]interface{}); ok {
		for key := range paramPropertiesMap {
			replaceReference(resultMap, paramPropertiesMap[key])
		}

	} else if nil != refValueMap["items"] {
		replaceReference(resultMap, refValueMap["items"])

	} else if nil != refValueMap["allOf"] {
		allOfArr, ok := refValueMap["allOf"].([]interface{})
		if !ok {
			return
		}
		for index := 0; index < len(allOfArr); index++ {
			replaceReference(resultMap, allOfArr[index])
		}
	}

}

func getAndReplaceReference(resultMap map[string]interface{}, refStr string, paramMap map[string]interface{}) {
	refTmpArr := strings.Split(refStr, "/")    /* refStr=#/definitions/xxx */
	paramNextMap, ok := resultMap[refTmpArr[1]].(map[string]interface{})
	if !ok {
		return
	}

	refValue := paramNextMap[refTmpArr[2]]
	paramMap[refTmpArr[2]] = refValue
	replaceReference(resultMap, refValue)
}

func replaceParamReference(resultMap map[string]interface{}, paramMap map[string]interface{}) {
	if refStr, ok := paramMap["$ref"].(string); ok {
		getAndReplaceReference(resultMap, refStr, paramMap)
		return
	}

	pos, ok := paramMap["in"].(string)
	if !ok {
		return
	}

	if schemaMap, ok := paramMap["schema"].(map[string]interface{}); ok && "body" == pos {
		if refStr, isExist := schemaMap["$ref"].(string); isExist {
			getAndReplaceReference(resultMap, refStr, schemaMap)
		} else if nil != schemaMap["items"] {
			replaceReference(resultMap, schemaMap["items"])
		}
	}

}

func parseReference(resultMap map[string]interface{}, methodValue map[string]interface{}) error {

	param := "parameters"
	if paramArr, ok := methodValue[param].([]interface{}); ok {
		for i := 0; i < len(paramArr); i++ {
			paramMap, ok := paramArr[i].(map[string]interface{})
			if ok {
				replaceParamReference(resultMap, paramMap)
			}
		}
	}

	return nil
}

func getAndParseReference(resultMap map[string]interface{}, refStr string, tmpMap map[string]interface{}, outParamMap map[string]interface{}) {

	refTmpArr := strings.Split(refStr, "/")
	if paramNext, ok := resultMap[refTmpArr[1]].(map[string]interface{}); ok {
		refValue := paramNext[refTmpArr[2]]
		tmpMap[refTmpArr[2]] = refValue
		outParamMap[refTmpArr[2]] = refValue

		if itemTmp, is := tmpMap["type"].(string); is {
			if string(ARRAY) == itemTmp {
				var itemArr = make([]interface{}, 1)
				outParamMap[""] = itemArr
				outParamMap["type"] = string(ARRAY)
				itemArr[0] = tmpMap
			}
		}

	}
}

func parseItemReference(resultMap map[string]interface{}, tmpMap interface{}, outParamMap map[string]interface{}) {

	refValueMap, ok := tmpMap.(map[string]interface{})
	if !ok {
		return
	}

	refStr, ok := refValueMap["$ref"].(string)
	if !ok {
		return
	}
	getAndParseReference(resultMap, refStr, refValueMap, outParamMap)
}

func parseParameters(resultMap map[string]interface{}, paramMapTmp map[string]interface{}, outParamMap map[string]interface{}) {

	pos, ok := paramMapTmp["in"].(string)
	if !ok {
		return
	}

	if schemaTmp, ok := paramMapTmp["schema"].(map[string]interface{}); ok && "body" == pos {
		if refStr, isExist := schemaTmp["$ref"].(string); isExist {
			getAndParseReference(resultMap, refStr, schemaTmp, outParamMap)
		} else if nil != schemaTmp["items"] {
			parseItemReference(resultMap, schemaTmp["items"], outParamMap)
		}
	}

}

func setHeaderParams(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (value interface{}) {

	if refStr, ok := paramMap["$ref"].(string); ok {
		refTmpArr := strings.Split(refStr, "/")
		if nextTmp, ok := paramMap[refTmpArr[2]].(map[string]interface{}); ok {
			return setBodyParams(nextTmp, isRequired, inParam, outParamArr)
		}
	} else if _, ok := paramMap["properties"].(map[string]interface{}); ok {
		return parseProperties(paramMap, inParam, outParamArr)
	} else {
		isHasNextParam := false
		for key := range paramMap {
			if tmp, ok := paramMap[key].(map[string]interface{}); ok {
				value = setBodyParams(tmp, isRequired, inParam, outParamArr)
				isHasNextParam = true
			}
		}

		if !isHasNextParam {
			setMulLevelParamValue(paramMap, outParamArr, inParam, "header")
			value = ""
		}
	}
	return
}

func setSingleLevelParamValue(paramMapTmp map[string]interface{}, outParamArr *[]meta.InnerParam) {
	var paramTmpValue meta.InnerParam
	pos, ok := paramMapTmp[inStr].(string)
	if !ok {
		var tmpParam meta.InnerParam
		tmpParam.ParamName = ""
		setHeaderParams(paramMapTmp, tmpParam.Required, tmpParam, outParamArr)
		return
	}

	paramTmpValue.Position = pos
	if name, ok := paramMapTmp["name"].(string); ok {
		paramTmpValue.ParamName = name
		paramTmpValue.Alias = name
	}

	if mandatory, ok := paramMapTmp[REQUIRED].(bool); ok {
		paramTmpValue.Required = mandatory
	}

	setParamType(paramMapTmp, &paramTmpValue)
	setParamUsage(paramMapTmp, &paramTmpValue)
	setParamDefault(paramMapTmp, &paramTmpValue)
	setParamEnum(paramMapTmp, &paramTmpValue)

	*outParamArr = append(*outParamArr, paramTmpValue)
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
			return nil, fmt.Errorf("invalid positon %s, name %s", item.Position, item.ParamName)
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

func setRefParam(paramMap map[string]interface{}, outParamArr *[]meta.InnerParam, isRequired bool, inParam meta.InnerParam) (value interface{}) {
	ref := "$ref"
	if _, ok := paramMap[ref].(string); ok {
		refTmpArr := strings.Split(paramMap[ref].(string), "/")
		if nextTmp, ok := paramMap[refTmpArr[2]].(map[string]interface{}); ok {
			value = setBodyParams(nextTmp, isRequired, inParam, outParamArr)
		}
	}
	return
}

func isParamRequired(paramRequired interface{}, key string) bool {
	if strArr, ok := paramRequired.([]interface{}); ok {
		for i := 0; i < len(strArr); i++ {
			if str, isExist := strArr[i].(string); isExist && (key == str) {
				return true
			}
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

func setParamType(nextParam map[string]interface{}, paramTmp *meta.InnerParam) {
	paramType, ok := nextParam[typeStr].(string)
	if !ok {
		paramTmp.ParamType = ""
		return
	}

	paramTmp.ParamType = paramType
	if string(ARRAY) == paramType {
		setParamItemRange(nextParam, paramTmp)
	} else if string(STRING) == paramType {
		setParamLengthRange(nextParam, paramTmp)
	} else if string(INTEGER) == paramType {
		setParamNumRange(nextParam, paramTmp)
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
		return "", fmt.Errorf("unsupport type %v", name)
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
		paramTmp.EnumValue = append(paramTmp.EnumValue, enumValue...)
	}
}

func dealFinalParamArray(nextParam map[string]interface{}, paramTmp *meta.InnerParam) {
	if string(ARRAY) == paramTmp.ParamType {
		if enumItem, ok := nextParam["items"].(map[string]interface{}); ok {
			setParamEnum(enumItem, paramTmp)
		}
	}
}

func setParamRequired(paramMap map[string]interface{}, paramTmp *meta.InnerParam, key string, inParam meta.InnerParam) {
	paramTmp.Required = false
	if (!inParam.Required) && ("" != inParam.ParamName) {
		paramTmp.Required = false
	} else if paramRequired, ok := paramMap[REQUIRED]; ok {
		paramTmp.Required = isParamRequired(paramRequired, key)
	}
}

func setParamInfo(paramMap map[string]interface{}, nextParam map[string]interface{}, paramTmp *meta.InnerParam, key string, inParam meta.InnerParam) {
	if "" == inParam.ParamName {
		if string(ARRAY) == inParam.ParamType {
			paramTmp.ParamName = "N" + config.Separator + key
		} else {
			paramTmp.ParamName = inParam.ParamName + key
		}

		if paramType, ok := nextParam[typeStr].(string); ok {
			paramTmp.ParamType = paramType
		} else {
			paramTmp.ParamType = ""
		}

		/* 解析第一层时，需要给是否必选赋值 */
		if paramRequired, ok := paramMap[REQUIRED]; ok {
			paramTmp.Required = isParamRequired(paramRequired, key)
		}
		setParamUsage(nextParam, paramTmp)
	} else {
		if string(ARRAY) == inParam.ParamType {
			paramTmp.ParamName = inParam.ParamName + config.Separator + "N" + config.Separator + key
		} else {
			paramTmp.ParamName = inParam.ParamName + config.Separator + key
		}

		setParamUsage(nextParam, paramTmp)
		setParamType(nextParam, paramTmp)

		/* 这里对param最后一层为数组的，进行特殊处理 */
		dealFinalParamArray(nextParam, paramTmp)
		setParamDefault(nextParam, paramTmp)
		setParamEnum(nextParam, paramTmp)
		setParamRequired(paramMap, paramTmp, key, inParam)
	}
}

func setSingleParam(paramMap map[string]interface{}, properMap map[string]interface{}, key string, outParamArr *[]meta.InnerParam, inParam meta.InnerParam) (value interface{}) {
	nextParam, ok := properMap[key].(map[string]interface{})
	if !ok {
		return
	}

	var paramTmp meta.InnerParam
	setParamInfo(paramMap, nextParam, &paramTmp, key, inParam)
	value = setBodyParams(nextParam, inParam.Required, paramTmp, outParamArr)

	return
}

func parseProperties(paramMap map[string]interface{}, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (value interface{}) {
	properMap, ok := paramMap["properties"].(map[string]interface{})
	if !ok {
		return
	}

	if string(ARRAY) == inParam.ParamType {
		valueArr := make([]interface{}, 1)
		value = valueArr
		tmpValue := make(map[string]interface{})
		valueArr[0] = tmpValue
		for key := range properMap {
			tmpValue[key] = setSingleParam(paramMap, properMap, key, outParamArr, inParam)
		}
	} else {
		valueArr := make(map[string]interface{}, len(properMap))
		value = valueArr
		for key := range properMap {
			valueArr[key] = setSingleParam(paramMap, properMap, key, outParamArr, inParam)
		}
	}
	return
}

func setMulLevelParamValue(paramMap map[string]interface{}, outParamArr *[]meta.InnerParam, inParam meta.InnerParam, pos string) {
	var paramTmp meta.InnerParam

	for index := 0; index < len(*outParamArr); index++ {
		comParam := (*outParamArr)[index]
		if comParam.ParamName == inParam.ParamName {
			*outParamArr = append((*outParamArr)[:index], (*outParamArr)[index+1:]...)
			break
		}
	}

	paramTmp.ParamName = inParam.ParamName
	paramTmp.Alias = inParam.ParamName
	if paramType, ok := paramMap[typeStr].(string); ("" == inParam.ParamType) && ok {
		paramTmp.ParamType = paramType
	} else {
		paramTmp.ParamType = inParam.ParamType
	}
	paramTmp.Required = inParam.Required
	paramTmp.Default = inParam.Default
	paramTmp.EnumValue = inParam.EnumValue
	paramTmp.MinItems = inParam.MinItems
	paramTmp.MaxItems = inParam.MaxItems
	paramTmp.MinLength = inParam.MinLength
	paramTmp.MaxLength = inParam.MaxLength
	paramTmp.Minimum = inParam.Minimum
	paramTmp.Maximum = inParam.Maximum

	if desc, ok := paramMap["description"].(string); ("" == inParam.Usage) && ok {
		paramTmp.Usage = desc
	} else {
		paramTmp.Usage = inParam.Usage
	}

	paramTmp.Position = pos
	*outParamArr = append(*outParamArr, paramTmp)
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

func setOtherParamValueInBody(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (value interface{}) {
	pos := "body"
	if tmpPos, ok := paramMap["in"].(string); ok {
		pos = tmpPos
	}

	setMulLevelParamValue(paramMap, outParamArr, inParam, pos)
	if isRequired {
		value = getDefaultValue(inParam)
	} else {
		value = ""
	}

	return
}

func setOtherParamInBody(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (value interface{}) {
	isHasNextParam := false
	for key := range paramMap {
		if tmp, ok := paramMap[key].(map[string]interface{}); ok {
			value = setBodyParams(tmp, isRequired, inParam, outParamArr)
			isHasNextParam = true
		} else if tmp, ok := paramMap[key].([]interface{}); ok {

			for index := 0; index < len(tmp); index++ {
				tmpMap, isExist := tmp[index].(map[string]interface{})
				if !isExist {
					continue
				}

				if paramType, is := paramMap["type"].(string); is {
					inParam.ParamType = paramType
				}

				tmpValue := setBodyParams(tmpMap, isRequired, inParam, outParamArr)
				tmp, ok := tmpValue.(map[string]interface{})
				if !ok {
					continue
				}

				for key := range tmp {
					if tmpV, isExist := value.(map[string]interface{}); isExist {
						tmpV[key] = tmp[key]
					} else {
						value = tmpValue
						break
					}
				}
				isHasNextParam = true
			}
		}
	}

	if name, ok := paramMap["name"].(string); ok && "" == inParam.ParamName {
		inParam.ParamName = name
	}

	if isHasNextParam {
		return
	}

	return setOtherParamValueInBody(paramMap, isRequired, inParam, outParamArr)
}

func setBodyParams(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (value interface{}) {
	if _, ok := paramMap["$ref"]; ok {
		return setRefParam(paramMap, outParamArr, isRequired, inParam)
	} else if _, ok := paramMap["properties"].(map[string]interface{}); ok {
		return parseProperties(paramMap, inParam, outParamArr)
	} else {
		return setOtherParamInBody(paramMap, isRequired, inParam, outParamArr)
	}
}

func getOtherParam(methodValue map[string]interface{}) ([]meta.InnerParam, error) {
	var otherParams []meta.InnerParam

	paramArr, ok := methodValue["parameters"].([]interface{})
	if !ok {
		return nil, nil
	}

	for i := 0; i < len(paramArr); i++ {
		paramMapTmp, ok := paramArr[i].(map[string]interface{})
		if !ok {
			continue
		}

		if pos, isExist := paramMapTmp[inStr].(string); isExist && ("body" != pos) {
			setSingleLevelParamValue(paramMapTmp, &otherParams)
		}
	}

	params, err := sortParams(otherParams)
	if nil != err {
		return nil, err
	}

	return params, nil
}

func getBodyParam(paramMap map[string]interface{}, bodyMap map[string]interface{}) ([]meta.InnerParam, error) {
	var bodyParams []meta.InnerParam

	if 0 == len(paramMap) {
		return nil, nil
	}

	var tmpParam meta.InnerParam
	tmpParam.ParamName = ""
	bodyMap["body"] = setBodyParams(paramMap, tmpParam.Required, tmpParam, &bodyParams)
	sort.Sort(ParamSlice(bodyParams))

	return bodyParams, nil
}

func setApiDefinitionParam(methodValue map[string]interface{}, paramMap map[string]interface{}, apiDef *meta.ApiDefinition) (map[string]interface{}, error) {
	bodyMap := make(map[string]interface{})

	otherParams, err := getOtherParam(methodValue)
	if nil != err {
		return nil, err
	}

	bodyParams, err := getBodyParam(paramMap, bodyMap)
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

func setApiDefinition(methodValue map[string]interface{}, paramMap map[string]interface{}, apiDef *meta.ApiDefinition) error {

	bodyMap, err := setApiDefinitionParam(methodValue, paramMap, apiDef)
	if nil != err {
		return err
	}

	setApiDefinitionDescription(methodValue, apiDef)
	setApiDefinitionRequest(bodyMap, apiDef)

	return nil
}

func parseSwaggerPath(resultMap map[string]interface{}, methodValue map[string]interface{}, outParamMap map[string]interface{}) error {

	param := "parameters"
	if paramTmp, ok := methodValue[param].([]interface{}); ok {
		for i := 0; i < len(paramTmp); i++ {
			if paramMapTmp, ok := paramTmp[i].(map[string]interface{}); ok {
				parseParameters(resultMap, paramMapTmp, outParamMap)
			}
		}
	}

	return nil
}

func getKeyFromMap(tmpMap map[string]interface{}) (string, error) {
	var keys []string
	for k := range tmpMap {
		keys = append(keys, k)
	}

	if 1 != len(keys) {
		return "", fmt.Errorf("incorrect data returned")
	}
	return keys[0], nil
}

func getMethodValueFromPaths(apiDef *meta.ApiDefinition, pathsMap map[string]interface{}) (map[string]interface{}, error) {
	pathKey, err := getKeyFromMap(pathsMap)
	if nil != err {
		return nil, err
	}

	apiDef.Request.Path = pathKey
	pathValue, ok := pathsMap[pathKey].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("parse data failed")
	}

	methodKey, err := getKeyFromMap(pathValue)
	if nil != err {
		return nil, err
	}

	apiDef.Request.Method = strings.ToUpper(methodKey)
	methodValue, isExist := pathValue[methodKey].(map[string]interface{})
	if !isExist {
		return nil, fmt.Errorf("incorrect data returned")
	}

	return methodValue, nil
}

func parseAndReturnApiDefinition(resultMap map[string]interface{}) (*meta.ApiDefinition, error) {
	var apiDef meta.ApiDefinition

	pathsMap, ok := resultMap["paths"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("paths not exist")
	}

	methodValue, err := getMethodValueFromPaths(&apiDef, pathsMap)
	if nil != err {
		return nil, err
	}

	err = parseReference(resultMap, methodValue)
	if nil != err {
		return nil, err
	}

	paramMap := make(map[string]interface{}, MAX_PARAMA_NUM)
	err = parseSwaggerPath(resultMap, methodValue, paramMap)
	if nil != err {
		return nil, err
	}

	err = setApiDefinition(methodValue, paramMap, &apiDef)
	if nil != err {
		return nil, err
	}

	return &apiDef, nil
}
