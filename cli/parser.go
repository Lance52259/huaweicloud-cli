package cli

import (
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io/ioutil"
	"net/http"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"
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

func parseOperations(response *http.Response) (operations []string, apiCount float64, err error) {
	var jsonMap = make(map[string]interface{})
	bodyByte, err := parseResponseBody(response)
	if nil != err {
		return
	}

	err = util.ConvertStrToMap(string(bodyByte), &jsonMap)
	if nil != err {
		return
	}

	result, ok := jsonMap["result"].(map[string]interface{})
	if !ok {
		return
	}

	apis, ok := result["apis"].([]interface{})
	if !ok {
		return
	}

	for index := 0; index < len(apis); index++ {
		if api, ok := apis[index].(map[string]interface{}); ok {
			if operation, ok := api["name"].(string); ok {
				operations = append(operations, operation)
			}
		}

		if count, isExist := result["count"].(float64); isExist {
			apiCount = count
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

func getOperationsFromRemote(fileName string, service string) ([]string, error) {
	var operations []string
	var pageNum float64

	pageNum = 1
	/* one page 100 api info, one request one page */
	for {
		url := config.ApiListUrl + "?productshort=" + getServiceName(service) + "&pageno=" + strconv.FormatFloat(pageNum, 'f', -1, 64) + "&pagesize=100"
		response, err := http.Get(url)
		if nil != err {
			return nil, fmt.Errorf("Get operations failed, please access " + config.SupportUrl + service + ".html for more information")
		}

		apis, apiCount, err := parseOperations(response)
		if nil != err {
			return nil, err
		}

		operations = append(operations, apis...)
		if apiCount <= pageNum*100 {
			break
		}
		pageNum++
	}

	serviceList := meta.ItemList{}
	serviceList.UpdateTime = time.Now().Unix()
	serviceList.Items = operations
	meta.WriteLocalCache(fileName, serviceList)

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

func replaceReferenceProperties(paramRefTmp map[string]interface{}, jsnMap map[string]interface{}) {
	for keyTmp := range paramRefTmp {
		replaceReference(jsnMap, paramRefTmp[keyTmp])
	}
}

func replaceReference(jsnMap map[string]interface{}, refValue interface{}) {
	refValueMap, ok := refValue.(map[string]interface{})
	if !ok {
		return
	}

	if refStr, ok := refValueMap["$ref"].(string); ok {
		getAndReplaceReference(jsnMap, refStr, refValueMap)
	}

	if paramRefTmp, ok := refValueMap["properties"].(map[string]interface{}); ok {
		replaceReferenceProperties(paramRefTmp, jsnMap)
	} else if nil != refValueMap["items"] {
		replaceReference(jsnMap, refValueMap["items"])
	} else if nil != refValueMap["allOf"] {
		tmpMap, ok := refValueMap["allOf"].([]interface{})
		if !ok {
			return
		}
		for index := 0; index < len(tmpMap); index++ {
			replaceReference(jsnMap, tmpMap[index])
		}

	} else if "body" == refValueMap["in"] {
		replaceReference(refValueMap, jsnMap)
	}

}

func getAndReplaceReference(jsnMap map[string]interface{}, refStr string, tmpMap map[string]interface{}) {
	refTmpArr := strings.Split(refStr, "/")
	paramNext, ok := jsnMap[refTmpArr[1]].(map[string]interface{})
	if !ok {
		return
	}

	refValue := paramNext[refTmpArr[2]]
	tmpMap[refTmpArr[2]] = refValue
	replaceReference(jsnMap, refValue)
}

func replaceParameters(jsnMap map[string]interface{}, paramMapTmp map[string]interface{}) {
	if refStr, ok := paramMapTmp["$ref"].(string); ok {
		getAndReplaceReference(jsnMap, refStr, paramMapTmp)
		return
	}

	if "body" == paramMapTmp["in"] {
		if schemaTmp, ok := paramMapTmp["schema"].(map[string]interface{}); ok {
			if refStr, isExist := schemaTmp["$ref"].(string); isExist {
				getAndReplaceReference(jsnMap, refStr, schemaTmp)
			} else if nil != schemaTmp["items"] {
				replaceReference(jsnMap, schemaTmp["items"])
			}
		}
	}
}

func parseParamReference(resultMap map[string]interface{}, methodValue map[string]interface{}) {
	param := "parameters"
	if paramTmp, ok := methodValue[param].([]interface{}); ok {
		for i := 0; i < len(paramTmp); i++ {
			paramMapTmp, ok := paramTmp[i].(map[string]interface{})
			if ok {
				replaceParameters(resultMap, paramMapTmp)
			}
		}
	}
}

func parseReference(resultMap map[string]interface{}, methodMap map[string]interface{}, apiDef *meta.ApiDefinition) error {
	key, err := getKeyFromMap(methodMap)
	if nil != err {
		return err
	}

	apiDef.Request.Method = key
	methodValue, isExist := methodMap[key].(map[string]interface{})
	if !isExist {
		return fmt.Errorf("incorrect data returned")
	}

	parseParamReference(resultMap, methodValue)

	return nil
}

func getAndParseReference(jsnMap map[string]interface{}, refStr string, tmpMap map[string]interface{}, paramTests []ParamMap) {
	paramIndex := 0

	refTmpArr := strings.Split(refStr, "/")
	if paramNext, ok := jsnMap[refTmpArr[1]].(map[string]interface{}); ok {
		refValue := paramNext[refTmpArr[2]]
		tmpMap[refTmpArr[2]] = refValue
		tmpMap := make(map[string]interface{})
		tmpMap[refTmpArr[2]] = refValue

		if itemTmp, is := tmpMap["type"].(string); is {
			if "array" == itemTmp {
				firstMap := make(map[string]interface{})
				var itemArr = make([]interface{}, 1)
				firstMap[""] = itemArr
				firstMap["type"] = arrayStr
				itemArr[0] = tmpMap
				paramTests[paramIndex].name = firstMap
			} else {
				paramTests[paramIndex].name = tmpMap
			}
		} else {
			paramTests[paramIndex].name = tmpMap
		}

	}
}

func parseItemReference(jsnMap map[string]interface{}, tmpMap interface{}, paramTests []ParamMap) {

	refValueMap, ok := tmpMap.(map[string]interface{})
	if !ok {
		return
	}

	refStr, ok := refValueMap["$ref"].(string)
	if !ok {
		return
	}
	getAndParseReference(jsnMap, refStr, refValueMap, paramTests)
}

func parseParameters(jsnMap map[string]interface{}, paramMap map[string]interface{}, paramTests []ParamMap) {

	if "body" == paramMap["in"] {
		if schemaTmp, ok := paramMap["schema"].(map[string]interface{}); ok {
			if refStr, isExist := schemaTmp["$ref"].(string); isExist {
				getAndParseReference(jsnMap, refStr, schemaTmp, paramTests)
			} else if nil != schemaTmp["items"] {
				parseItemReference(jsnMap, schemaTmp["items"], paramTests)
			}
		}
	}
}

func parseSwaggerParameters(jsnMap map[string]interface{}, methodValue interface{}, paramTests []ParamMap) (description string) {
	paramValue, ok := methodValue.(map[string]interface{})
	if !ok {
		return
	}

	if nil != paramValue["description"] {
		description = paramValue["description"].(string)
	}

	param := "parameters"
	if paramTmp, ok := paramValue[param].([]interface{}); ok {
		for i := 0; i < len(paramTmp); i++ {
			paramMapTmp := paramTmp[i].(map[string]interface{})
			parseParameters(jsnMap, paramMapTmp, paramTests)
		}
	}

	return
}

func setHeaderParams(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (value interface{}) {

	if refTmp, ok := paramMap["$ref"].(string); ok {
		refTmpArr := strings.Split(refTmp, ".")
		if nextTmp, ok := paramMap[refTmpArr[2]].(map[string]interface{}); ok {
			return setBodyParams(nextTmp, isRequired, inParam, outParamArr)
		}
	} else if _, ok := paramMap["properties"].(map[string]interface{}); ok {
		return dealProperties(paramMap, inParam, outParamArr)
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
	if _, ok := paramMapTmp[inStr].(string); !ok {
		var tmpParam meta.InnerParam
		tmpParam.ParamName = ""
		setHeaderParams(paramMapTmp, tmpParam.Required, tmpParam, outParamArr)
		return
	}

	paramTmpValue.Position = paramMapTmp[inStr].(string)
	if name, ok := paramMapTmp["name"]; ok {
		paramTmpValue.ParamName = name.(string)
		paramTmpValue.Alias = name.(string)
	}

	if mandatory, ok := paramMapTmp[requiredStr]; ok {
		paramTmpValue.Required = mandatory.(bool)
	}

	setParamType(paramMapTmp, &paramTmpValue)
	setParamUsage(paramMapTmp, &paramTmpValue)

	*outParamArr = append(*outParamArr, paramTmpValue)
}

func setOtherParamsByMethod(paramValue map[string]interface{}, outParamArr *[]meta.InnerParam) {
	if paramTmp, ok := paramValue["parameters"].([]interface{}); ok {
		for i := 0; i < len(paramTmp); i++ {
			paramMapTmp, ok := paramTmp[i].(map[string]interface{})
			if !ok {
				continue
			}
			if "body" != paramMapTmp[inStr] {
				setSingleLevelParamValue(paramMapTmp, outParamArr)
			}
		}
	}
}

func setOtherParams(jsnMap map[string]interface{}, outParamArr *[]meta.InnerParam, path string, method string) {
	if paths, ok := jsnMap["paths"].(map[string]interface{}); ok {
		if methodValue, ok := paths[path].(map[string]interface{}); ok {
			if paramValue, ok := methodValue[method].(map[string]interface{}); ok {
				setOtherParamsByMethod(paramValue, outParamArr)
			}
		}
	}
}

func sortByPosition(params []meta.InnerParam, inputParams []meta.InnerParam) []meta.InnerParam {

	sort.Sort(ParamSlice(inputParams))
	for index := 0; index < len(inputParams); index++ {
		params = append(params, inputParams[index])
	}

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
	if nil == nextParam[typeStr] {
		paramTmp.ParamType = ""
	} else if arrayStr == nextParam[typeStr] {
		paramTmp.ParamType = nextParam[typeStr].(string)
		setParamItemRange(nextParam, paramTmp)
	} else {
		paramTmp.ParamType = nextParam[typeStr].(string)
		if "string" == nextParam[typeStr] {
			setParamLengthRange(nextParam, paramTmp)
		} else if "integer" == nextParam[typeStr] {
			setParamNumRange(nextParam, paramTmp)
		} else { //boolean
			return
		}
	}
}

func convertInterfaceToString(name interface{}, isNeedSingleQuota bool) (string, error) {
	defaultType := reflect.TypeOf(name)
	if "string" == defaultType.Name() {
		//枚举值字符串加上''
		var result string
		if isNeedSingleQuota {
			result = "'" + name.(string) + "'"
		} else {
			result = name.(string)
		}
		return result, nil
	} else if "float64" == defaultType.Name() {
		return strconv.FormatFloat(name.(float64), 'f', -1, 64), nil
	} else if "bool" == defaultType.Name() {
		return strconv.FormatBool(name.(bool)), nil
	} else if "integer" == defaultType.Name() {
		return strconv.FormatInt(name.(int64), 10), nil
	} else { //do nothing
		return "", fmt.Errorf("unsupport type %s", defaultType)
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
	if enumValue, ok := nextParam["enum"]; ok {
		paramTmp.EnumValue = append(paramTmp.EnumValue, enumValue.([]interface{})...)
	}
}

func dealFinalParamArray(nextParam map[string]interface{}, paramTmp *meta.InnerParam) {
	if arrayStr == paramTmp.ParamType {
		if enumItem, ok := nextParam["items"].(map[string]interface{}); ok {
			setParamEnum(enumItem, paramTmp)
		}
	}
}

func setParamRequired(paramMap map[string]interface{}, paramTmp *meta.InnerParam, key string, inParam meta.InnerParam) {
	paramTmp.Required = false
	if (!inParam.Required) && ("" != inParam.ParamName) {
		paramTmp.Required = false
	} else {
		if paramRequired, ok := paramMap[requiredStr]; ok {
			paramTmp.Required = isParamRequired(paramRequired, key)
		}
	}
}

func setParamInfo(paramMap map[string]interface{}, nextParam map[string]interface{}, paramTmp *meta.InnerParam, key string, inParam meta.InnerParam) {
	if "" == inParam.ParamName {
		if "array" == inParam.ParamType {
			paramTmp.ParamName = "N" + config.Separator + key
		} else {
			paramTmp.ParamName = inParam.ParamName + key
		}
		if nil != nextParam[typeStr] {
			paramTmp.ParamType = nextParam[typeStr].(string)
		} else {
			paramTmp.ParamType = ""
		}

		/* 解析第一层时，需要给是否必选赋值 */
		if paramRequired, ok := paramMap[requiredStr]; ok {
			paramTmp.Required = isParamRequired(paramRequired, key)
		}
		setParamUsage(nextParam, paramTmp)
	} else {
		if arrayStr == inParam.ParamType {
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
	if nextParam, ok := properMap[key].(map[string]interface{}); ok {
		var paramTmp meta.InnerParam
		setParamInfo(paramMap, nextParam, &paramTmp, key, inParam)
		value = setBodyParams(nextParam, inParam.Required, paramTmp, outParamArr)
	}

	return
}

func dealProperties(paramMap map[string]interface{}, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (value interface{}) {
	properMap := paramMap["properties"].(map[string]interface{})
	if arrayStr == inParam.ParamType {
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
	if ("" == inParam.ParamType) && (nil != paramMap[typeStr]) {
		paramTmp.ParamType = paramMap[typeStr].(string)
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

	desc := "description"
	if ("" == inParam.Usage) && (nil != paramMap[desc]) {
		paramTmp.Usage = paramMap[desc].(string)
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
		defaultValue, err := convertInterfaceToString(param.Default, false)
		if nil != err {
			return ""
		}

		return defaultValue
	}

	return ""
}

func setOtherParamValueInBody(paramMap map[string]interface{}, isRequired bool, inParam meta.InnerParam, outParamArr *[]meta.InnerParam) (value interface{}) {
	pos := "body"
	if _, ok := paramMap["in"].(string); ok {
		pos = paramMap["in"].(string)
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

	if _, ok := paramMap["name"].(string); ok && "" == inParam.ParamName {
		inParam.ParamName = paramMap["name"].(string)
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
		return dealProperties(paramMap, inParam, outParamArr)
	} else {
		return setOtherParamInBody(paramMap, isRequired, inParam, outParamArr)
	}
}

func setParameters(jsnMap map[string]interface{}, apiDef *meta.ApiDefinition, paramTests []ParamMap) error {
	var otherParams []meta.InnerParam
	var bodyParams []meta.InnerParam
	var err error
	bodyTest := make(map[string]interface{})

	setOtherParams(jsnMap, &otherParams, apiDef.Request.Path, apiDef.Request.Method)

	params, err := sortParams(otherParams)
	if nil != err {
		return err
	}

	if paramTests[0].name != nil {
		var tmpParam meta.InnerParam
		tmpParam.ParamName = ""
		bodyTest["body"] = setBodyParams(paramTests[0].name, tmpParam.Required, tmpParam, &bodyParams)
	}

	sort.Sort(ParamSlice(bodyParams))
	for index := 0; index < len(bodyParams); index++ {
		params = append(params, bodyParams[index])
	}

	apiDef.Params = params
	if nil != bodyTest["body"] {
		apiDef.Request.Body = bodyTest["body"]
	}

	return nil
}

func makeApiCliTemplate(jsnMap map[string]interface{}, apiDef *meta.ApiDefinition, paramTests []ParamMap) error {
	err := setParameters(jsnMap, apiDef, paramTests)
	if nil != err {
		return err
	}

	apiDef.Request.Path = strings.Replace(apiDef.Request.Path, "{", "{{", -1)
	apiDef.Request.Path = strings.Replace(apiDef.Request.Path, "}", "}}", -1)

	if "" == apiDef.Request.Scheme {
		apiDef.Request.Scheme = "https"
	}

	return nil
}

func parseSwaggerPath(jsnMap map[string]interface{}, method map[string]interface{}, apiDef *meta.ApiDefinition) error {
	var paramTests = make([]ParamMap, 200)
	key := apiDef.Request.Method

	description := parseSwaggerParameters(jsnMap, method[key], paramTests)
	apiDef.Description = description

	return makeApiCliTemplate(jsnMap, apiDef, paramTests)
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

func parseAndReturnApiDetail(resultMap map[string]interface{}) (*meta.ApiDefinition, error) {
	var apiDef meta.ApiDefinition

	pathsMap, ok := resultMap["paths"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("paths not exist")
	}

	key, err := getKeyFromMap(pathsMap)
	if nil != err {
		return nil, err
	}

	apiDef.Request.Path = key
	method, ok := pathsMap[key].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("parse data failed")
	}

	err = parseReference(resultMap, method, &apiDef)
	if nil != err {
		return nil, err
	}

	err = parseSwaggerPath(resultMap, method, &apiDef)
	if nil != err {
		return nil, err
	}

	return &apiDef, nil
}
