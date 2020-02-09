package clitemplate

import (
	"../config"
	"os"
	"strings"
)

func isFileExist(filename string) bool {
	f, err := os.Open(filename)
	if (nil != err) && os.IsNotExist(err) {
		//log.Println(filename + " file not exist!\n")
		return false
	}
	defer f.Close()

	return true
}

/* 替换各层级的引用ref */
func makeReferenceMap(paramRefTmp map[string]interface{}, jsnMap map[string]interface{}) {
	if nil != paramRefTmp["$ref"] {
		refTmpArr := strings.Split(paramRefTmp["$ref"].(string), "/")
		if paramNext, ok := jsnMap[refTmpArr[1]].(map[string]interface{}); ok {
			refValue := paramNext[refTmpArr[2]]
			paramRefTmp[refTmpArr[2]] = refValue
			replaceReference(refValue, jsnMap)
		}
	} else {
		for keyTmp := range paramRefTmp {
			replaceReference(paramRefTmp[keyTmp], jsnMap)
		}
	}
}

func replaceReference(refValue interface{}, jsnMap map[string]interface{}) {
	if refValueMap, ok := refValue.(map[string]interface{}); ok {
		if nil != refValueMap["properties"] {
			if paramRefTmp, ok := refValueMap["properties"].(map[string]interface{}); ok {
				makeReferenceMap(paramRefTmp, jsnMap)
			}
		} else if nil != refValueMap["$ref"] {
			makeReferenceMap(refValueMap, jsnMap)
		} else {
			for keyTmp := range refValueMap {
				replaceReference(refValueMap[keyTmp], jsnMap)
			}
		}
	}
}

func replaceParamRefInBody(jsnMap map[string]interface{}, paramMapTmp map[string]interface{}) {
	if ("body" == paramMapTmp["in"]) && (nil != paramMapTmp["schema"]) {
		if schemaTmp, ok := paramMapTmp["schema"].(map[string]interface{}); ok && (nil != schemaTmp["$ref"]) {
			refTmp := schemaTmp["$ref"]
			refTmpArr := strings.Split(refTmp.(string), "/")
			if paramNext, ok := jsnMap[refTmpArr[1]].(map[string]interface{}); ok {
				refValue := paramNext[refTmpArr[2]]
				schemaTmp[refTmpArr[2]] = refValue
				replaceReference(refValue, jsnMap)
			}
		}
	} else {
		replaceReference(paramMapTmp, jsnMap)
	}
}

func replaceParamRef(jsnMap map[string]interface{}, cli *CliTemplate, paramValue map[string]interface{}) {
	hostArr := strings.Split(cli.Request.Host, ".")
	yamlName := config.GetTemplateMetaPath() + string(os.PathSeparator) + hostArr[0] + string(os.PathSeparator) + paramValue["operationId"].(string) + ".yaml"
	if isFileExist(yamlName) {
		os.Remove(yamlName)
	}

	param := "parameters"
	if paramTmp, ok := paramValue[param].([]interface{}); ok {
		for i := 0; i < len(paramTmp); i++ {
			paramMapTmp := paramTmp[i].(map[string]interface{})
			replaceParamRefInBody(jsnMap, paramMapTmp)
		}
	}
}

func replaceMethodRef(jsnMap map[string]interface{}, cli *CliTemplate, methodValue map[string]interface{}) {
	for method := range methodValue {
		if paramValue, ok := methodValue[method].(map[string]interface{}); ok {
			replaceParamRef(jsnMap, cli, paramValue)
		}
	}
}

func replaceApiReference(jsnMap map[string]interface{}, cli *CliTemplate, path string) (isSucceed bool) {
	/* 替换各层级参数的引用ref */
	if paths, ok := jsnMap["paths"].(map[string]interface{}); ok {
		cli.Request.Path = path
		if methodValue, ok := paths[path].(map[string]interface{}); ok {
			replaceMethodRef(jsnMap, cli, methodValue)
		}
		return true
	}
	return false
}