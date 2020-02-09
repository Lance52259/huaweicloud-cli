package clitemplate

import (
	"../config"
	"fmt"
	"reflect"
	"strconv"
	"strings"
)

const (
	DescriptionStr = "description"
	propertiesStr = "properties"
	typeStr = "type"
	schemaStr = "schema"
	pathsStr = "paths"
	arrayStr = "array"
	stringStr = "string"
	integerStr = "integer"
	booleanStr = "boolean"
	defaultStr = "default"
	requiredStr = "required"
	bodyStr = "body"
	refStr = "$ref"
    forwardSlash = "/"
    inStr = "in"
    paramStr = "parameters"

	)

func setParamUsage(nextParam map[string]interface{}, paramTmp *config.InnerParam) {
	if _, ok := nextParam[DescriptionStr]; ok {
		paramTmp.Usage = nextParam[DescriptionStr].(string)
	}
}

func setParamItemRange(nextParam map[string]interface{}, paramTmp *config.InnerParam) {
	if minItems, ok := nextParam["minItems"]; ok {
		paramTmp.MinItems = minItems.(float64)
	}
	if maxItems, ok := nextParam["maxItems"]; ok {
		paramTmp.MaxItems = maxItems.(float64)
	}
}

func setParamLengthRange(nextParam map[string]interface{}, paramTmp *config.InnerParam) {
	if minLength, ok := nextParam["minLength"]; ok {
		paramTmp.MinLength = minLength.(float64)
	}
	if maxLength, ok := nextParam["maxLength"]; ok {
		paramTmp.MaxLength = maxLength.(float64)
	}
}

func setParamNumRange(nextParam map[string]interface{}, paramTmp *config.InnerParam) {
	if minNum, ok := nextParam["minimum"]; ok {
		paramTmp.Minimum = minNum.(float64)
	}
	if maxNum, ok := nextParam["maximum"]; ok {
		paramTmp.Maximum = maxNum.(float64)
	}
}

func setParamType(nextParam map[string]interface{}, paramTmp *config.InnerParam) {
	if nil == nextParam[typeStr] {
		paramTmp.ParamType = config.NullString
	} else if arrayStr == nextParam[typeStr] {
		paramTmp.ParamType = nextParam[typeStr].(string)
        setParamItemRange(nextParam, paramTmp)
	} else {
		paramTmp.ParamType = nextParam[typeStr].(string)
		if stringStr == nextParam[typeStr] {
            setParamLengthRange(nextParam, paramTmp)
		} else if integerStr == nextParam[typeStr] {
            setParamNumRange(nextParam, paramTmp)
		} else { //boolean
		}
	}
}

func convertInterfaceToString(name interface{}) (string, error) {
	defaultType := reflect.TypeOf(name)
	if stringStr == defaultType.Name() {
		//枚举值字符串加上''
		return "'" + name.(string) + "'", nil
	} else if "float64" == defaultType.Name() {
		return strconv.FormatFloat(name.(float64), 'f', -1, 64), nil
	} else if "bool" == defaultType.Name() {
		return strconv.FormatBool(name.(bool)), nil
	} else if integerStr == defaultType.Name() {
		return strconv.FormatInt(name.(int64), 10), nil
	} else {//do nothing
	    return "", fmt.Errorf("unsupport type %s", defaultType)
	}
}

func setParamDefault(nextParam map[string]interface{}, paramTmp *config.InnerParam) {
	if defaultValue, ok := nextParam[defaultStr].(interface{}); ok {
		doubleQuotes := "\"\""
		if doubleQuotes == defaultValue {
			return
		}
		paramTmp.Default = defaultValue
	}
}

func setParamEnum(nextParam map[string]interface{}, paramTmp *config.InnerParam) {
	if enumValue, ok := nextParam["enum"]; ok {
		for _, enumTmp := range enumValue.([]interface{}) {
			paramTmp.EnumValue = append(paramTmp.EnumValue, enumTmp)
		}
	}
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

func setParamRequired(paramMap map[string]interface{}, paramTmp *config.InnerParam, key string, inParam config.InnerParam) {
	paramTmp.Required = false
	if (!inParam.Required) && (config.NullString != inParam.ParamName) {
		paramTmp.Required = false
	} else {
		if paramRequired, ok := paramMap[requiredStr]; ok {
             paramTmp.Required = isParamRequired(paramRequired, key)
		}
	}
}

func dealFinalParamArray(nextParam map[string]interface{}, paramTmp *config.InnerParam) {
	if arrayStr == paramTmp.ParamType {
		if enumItem, ok := nextParam["items"].(map[string]interface{}); ok {
			setParamEnum(enumItem, paramTmp)
		}
	}
}

func setParamInfo(paramMap map[string]interface{}, nextParam map[string]interface{}, paramTmp *config.InnerParam, key string, inParam config.InnerParam) {
	if config.NullString == inParam.ParamName {
		paramTmp.ParamName = inParam.ParamName + key
		if nil != nextParam[typeStr] {
			paramTmp.ParamType = nextParam[typeStr].(string)
		} else {
			paramTmp.ParamType = config.NullString
		}

		/* 解析第一层时，需要给是否必选赋值 */
		if paramRequired, ok := paramMap[requiredStr]; ok {
			paramTmp.Required = isParamRequired(paramRequired, key)
		}
		setParamUsage(nextParam, paramTmp)
	} else {
		if arrayStr == inParam.ParamType {
			paramTmp.ParamName = inParam.ParamName + config.Separator + "N"+ config.Separator + key
		} else  {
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

func setSingleParam(paramMap map[string]interface{}, properMap map[string]interface{}, key string, outParamArr *[]config.InnerParam, inParam config.InnerParam) (value interface{}) {
	if nextParam, ok := properMap[key].(map[string]interface{}); ok {
		var paramTmp config.InnerParam
		setParamInfo(paramMap, nextParam, &paramTmp, key, inParam)
		value = setBodyParams(nextParam, outParamArr, paramTmp)
	}

	return
}

func setMulLevelParamValue(paramMap map[string]interface{}, outParamArr *[]config.InnerParam, inParam config.InnerParam, pos string) {
	var paramTmp config.InnerParam

	paramTmp.ParamName = inParam.ParamName
	paramTmp.Alias = inParam.ParamName
	if (config.NullString == inParam.ParamType) && (nil != paramMap[typeStr]) {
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

	if (config.NullString == inParam.Usage) && (nil != paramMap[DescriptionStr]) {
		paramTmp.Usage = paramMap[DescriptionStr].(string)
	} else {
		paramTmp.Usage = inParam.Usage
	}

	paramTmp.Position = pos
	*outParamArr = append(*outParamArr, paramTmp)
}

func dealProperties(paramMap map[string]interface{}, outParamArr *[]config.InnerParam, inParam config.InnerParam) (value interface{}) {
	properMap := paramMap[propertiesStr].(map[string]interface{})
	if arrayStr == inParam.ParamType {
		valueArr := make([]map[string]interface{}, 1)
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

func setPropertiesParam(paramMap map[string]interface{}, outParamArr *[]config.InnerParam, inParam config.InnerParam) (value interface{}) {
	if _, ok := paramMap[propertiesStr].(map[string]interface{}); ok {
		value = dealProperties(paramMap, outParamArr, inParam)
	}
	return
}

func setRefParam(paramMap map[string]interface{}, outParamArr *[]config.InnerParam, inParam config.InnerParam) (value interface{}) {
	if _, ok := paramMap[refStr].(string); ok {
		refTmpArr := strings.Split(paramMap[refStr].(string), forwardSlash)
		if nextTmp, ok := paramMap[refTmpArr[2]].(map[string]interface{}); ok {
			value = setBodyParams(nextTmp, outParamArr, inParam)
		}
	}
	return
}

func setOtherParamInBody(paramMap map[string]interface{}, outParamArr *[]config.InnerParam, inParam config.InnerParam) (value interface{}) {
	isHasNextParam := false
	for key := range paramMap {
		if tmp, ok := paramMap[key].(map[string]interface{}); ok {
			value = setBodyParams(tmp, outParamArr, inParam)
			isHasNextParam = true
		}
	}

	if "" == inParam.ParamName && nil != paramMap["name"] {
		inParam.ParamName = paramMap["name"].(string)
	}
	if !isHasNextParam {
		pos := "body"
		if nil != paramMap["in"] {
			pos = paramMap["in"].(string)
		}
		setMulLevelParamValue(paramMap, outParamArr, inParam, pos)
		value = config.NullString
	}

	return
}
func setBodyParams(paramMap map[string]interface{}, outParamArr *[]config.InnerParam, inParam config.InnerParam) (value interface{}) {
	if _, ok := paramMap[propertiesStr]; ok {
		return setPropertiesParam(paramMap, outParamArr, inParam)
	} else if _, ok := paramMap[refStr]; ok {
        return setRefParam(paramMap, outParamArr, inParam)
	} else {
        return setOtherParamInBody(paramMap, outParamArr, inParam)
	}
	return
}

func setCliParamInBody (paramMapTmp map[string]interface{}, jsnMap map[string]interface{}, paramTests []ParamTest) {
	paramIndex := 0

	if (bodyStr == paramMapTmp[inStr]) && (nil != paramMapTmp[schemaStr]) {
		if schemaTmp, ok := paramMapTmp[schemaStr].(map[string]interface{}); ok && (nil != schemaTmp[refStr]) {
			refTmp := schemaTmp[refStr]
			refTmpArr := strings.Split(refTmp.(string), forwardSlash)
			if paramNext, ok := jsnMap[refTmpArr[1]].(map[string]interface{}); ok {
				refValue := paramNext[refTmpArr[2]]
				schemaTmp[refTmpArr[2]] = refValue
				tmpMap := make(map[string]interface{})
				tmpMap[refTmpArr[2]] = refValue
				paramTests[paramIndex].name = tmpMap
			}
		}
	}
}

func parseCliParam(jsnMap map[string]interface{}, paramTests []ParamTest, paramValue map[string]interface{}) {
	if paramTmp, ok := paramValue[paramStr].([]interface{}); ok {
		for i := 0; i < len(paramTmp); i++ {
			paramMapTmp := paramTmp[i].(map[string]interface{})
			setCliParamInBody(paramMapTmp, jsnMap, paramTests)
		}
	}
}

func setCliParam(jsnMap map[string]interface{}, paramTests []ParamTest, path string, method string)(yamlName string, description string) {
	/* 生成cli描述文件body的各层级参数 */
	if paths, ok := jsnMap[pathsStr].(map[string]interface{}); ok {
		if methodValue, ok := paths[path].(map[string]interface{}); ok {
			if paramValue, ok := methodValue[method].(map[string]interface{}); ok {
				if nil != paramValue[DescriptionStr] {
					description = paramValue[DescriptionStr].(string)
				}

				yamlName = paramValue["operationId"].(string) + ".yaml"
				parseCliParam(jsnMap, paramTests, paramValue)
			}
		}
	}

	return
}

func setSingleLevelParamValue(paramMapTmp map[string]interface{}, outParamArr *[]config.InnerParam) {
	var paramTmpValue config.InnerParam
	if _, ok := paramMapTmp[inStr].(string); !ok {
		var tmpParam config.InnerParam
		tmpParam.ParamName = ""
		setHeaderParams(paramMapTmp, outParamArr, tmpParam)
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

func setHeaderParams(paramMap map[string]interface{}, outParamArr *[]config.InnerParam, inParam config.InnerParam) (value interface{}) {
	if _, ok := paramMap[propertiesStr]; ok {
		if _, ok := paramMap[propertiesStr].(map[string]interface{}); ok {
			value = dealProperties(paramMap, outParamArr, inParam)
		}
	} else if refTmp, ok := paramMap[refStr]; ok {
			refTmpArr := strings.Split(refTmp.(string), forwardSlash)
			if nextTmp, ok := paramMap[refTmpArr[2]].(map[string]interface{}); ok {
			value = setBodyParams(nextTmp, outParamArr, inParam)
		}
	} else {
		isHasNextParam := false
		for key := range paramMap {
		if tmp, ok := paramMap[key].(map[string]interface{}); ok {
		value = setBodyParams(tmp, outParamArr, inParam)
		isHasNextParam = true
		}
	}

	if !isHasNextParam {
		setMulLevelParamValue(paramMap, outParamArr, inParam, "header")
		value = config.NullString
		}
	}
	return
}

func setOtherParamsValue(paramMapTmp map[string]interface{}, outParamArr *[]config.InnerParam) {
	if bodyStr != paramMapTmp[inStr] {
		setSingleLevelParamValue(paramMapTmp, outParamArr)
	}
}

func setOtherParamsByMethod(paramValue map[string]interface{}, outParamArr *[]config.InnerParam) {
	if paramTmp, ok := paramValue[paramStr].([]interface{}); ok {
		for i := 0; i < len(paramTmp); i++ {
			paramMapTmp := paramTmp[i].(map[string]interface{})
            setOtherParamsValue(paramMapTmp, outParamArr)
		}
	}
}

func setOtherParams (jsnMap map[string]interface{}, outParamArr *[]config.InnerParam, path string, method string) {
	if paths, ok := jsnMap[pathsStr].(map[string]interface{}); ok {
		if methodValue, ok := paths[path].(map[string]interface{}); ok {
			//		for method := range methodValue {
			if paramValue, ok := methodValue[method].(map[string]interface{}); ok {
				setOtherParamsByMethod(paramValue, outParamArr)
			}
		}
	}
}
