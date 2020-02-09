package clitemplate

import (
	"../config"
	"../util"
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"
)

func isInvalidDefaultValue(defalutValue interface{}) bool {
	return (nil != defalutValue) || ("" != defalutValue) || ("\"\"" != defalutValue) || ("\"'" != defalutValue)
}

func getCliParamDefault(param config.InnerParam) string {
	var str string

	if !isInvalidDefaultValue(param.Default) {
		defaultValue, err := convertInterfaceToString(param.Default)
		if nil != err {
			fmt.Println(err)
			return ""
		}
		if "" != defaultValue {
			str += "    default: " + defaultValue + "\n"
		}
	}
	return str
}

func getCliParamName(param config.InnerParam) string {
	str := "  - paramName: " + param.ParamName + "\n"
	str += "    alias: " + param.Alias + "\n"
	str += "    required: " + strconv.FormatBool(param.Required) + "\n"
	str += "    position: " + param.Position + "\n"
	str += "    paramType: " + param.ParamType + "\n"

	defaultValue := getCliParamDefault(param)
	if 0 != len(defaultValue) {
		str += defaultValue
	}

	return str
}

func getSingleEnumValue(name interface{}) (string, error) {
	var str string
	if nil == name {
		return "", fmt.Errorf("enum is null")
	}

	if nameArr, ok := name.([]interface{}); ok {
		for i := 0; i < len(nameArr); i++ {
			enumValue, error := getSingleEnumValue(nameArr[i])
			if nil != error {
				return "", error
			}
			str += enumValue
		}
		return str, nil
	}

	enum, err := convertInterfaceToString(name)
	if nil != err {
		fmt.Println(err)
		return "", err
	}
	str += "      - " + enum + "\n"

	return str, nil
}

func getCliParamEnum(param config.InnerParam) string {
	var str string

	if param.EnumValue != nil {
		str += "    enumValue: \n"
		for j := 0; j < len(param.EnumValue); j++ {
            enumValue, error := getSingleEnumValue(param.EnumValue[j])
            if nil != error {
            	return ""
			}
			str += enumValue
		}
	}

	return str
}

func getCliParamUsage(param config.InnerParam) string {
	var str string

	usageArr := strings.Split(param.Usage, "\n")
	length := len(usageArr)
	if length > 1 {
		str += "    usage: |-\n"
		for i := 0; i < length; i++ {
			if "\t" == usageArr[i] {
				continue
			}
			usage := deleteSpace(usageArr[i])
			str += "      "  + usage  + "\n"
		}
		str += "\n"
	} else {
		str += "    usage: " + dealSpecialCliUsage(param.Usage) + "\n\n"
	}
	return str
}

func getCliParamRange(param config.InnerParam) string {
	var str string

	if "string" == param.ParamType {
		if 0 != param.MinLength {
			str += "    minLength: " + strconv.FormatFloat(param.MinLength, 'f', -1, 64) + "\n"
		}

		if 0 != param.MaxLength {
			str += "    maxLength: " + strconv.FormatFloat(param.MaxLength, 'f', -1, 64) + "\n"
		}
	}

	if "array" == param.ParamType {
		if 0 != param.MinItems {
			str += "    minItems: " + strconv.FormatFloat(param.MinItems, 'f', -1, 64) + "\n"
		}

		if 0 != param.MaxItems {
			str += "    maxItems: " + strconv.FormatFloat(param.MaxItems, 'f', -1, 64) + "\n"
		}
	}

	if "integer" == param.ParamType {
		if 0 != param.Minimum {
			str += "    minimum: " + strconv.FormatFloat(param.Minimum, 'f', -1, 64) + "\n"
		}

		if 0 != param.Maximum {
			str += "    maximum: " + strconv.FormatFloat(param.Maximum, 'f', -1, 64) + "\n"
		}
	}

	return str
}

func getCliParam(cli *CliTemplate) string {
     var str string

	for i := 0; i < len(cli.Params); i++ {
		param := cli.Params[i]
		str += getCliParamName(param)
        str += getCliParamEnum(param)
        str += getCliParamRange(param)
		str += getCliParamUsage(param)
	}

	return str
}

func makeServiceDir(dir string) (err error){
	isDirExist, err := isPathExists(dir)
	if nil != err {
		//log.Println(err)
		return err
	} else if !isDirExist{
		err := os.Mkdir(dir, os.ModePerm)
		if nil != err {
			//log.Println(err)
			return err
		}
	} else {
        return nil
	}
	return nil
}


func getCliRequest(cli *CliTemplate) (str string, err error){
	var tmpPath []byte

	pathArr := strings.Split(cli.Request.Path, " ")
	if len(pathArr) > 1 {
		tmpPath = []byte(pathArr[len(pathArr)-1])
	} else {
		tmpPath = []byte(cli.Request.Path)
	}

	var pathStr [200]byte
	pathIndex := 0
	for i:=0; i<len(tmpPath);i++ {
		if '{' == tmpPath[i] {
			pathStr[pathIndex] = '{'
			pathIndex++
		}
		pathStr[pathIndex] = tmpPath[i]
		pathIndex++
		if '}' == tmpPath[i] {
			pathStr[pathIndex] = '}'
			pathIndex++
		}
	}
	str += "  path: " + string(pathStr[:pathIndex]) + "\n"
	str += "  method: " + strings.ToUpper(cli.Request.Method) + "\n"
	str += "  header: " + "\n" + "    content-type: " + cli.Request.Header.contentType + "\n" + "    X-Auth-Token: " + cli.Request.Header.authToken + "\n"

	if nil != cli.Request.Body["body"] {
		var buf bytes.Buffer
		buf.WriteString("  body: >\n")
		buf.WriteString("    ")
		b, err := json.Marshal(cli.Request.Body["body"])
		if nil != err {
			return "", err
		}

		err = json.Indent(&buf, b, "    ", "  ")
		if nil != err {
			return "", err
		}

		str += buf.String()
	}

	return str, nil
}

func deleteSpace(usage string) string {
	space := " "

	if strings.HasPrefix(usage, space) {
		usage = strings.TrimSpace(usage)
		return deleteSpace(usage)
	}

	return usage
}

func dealSpecialCliUsage(usage string) (str string) {
	singleQuotes := "'"
	var symbols []string

	symbols = append(symbols, "\"")
	symbols = append(symbols, " ")
	if strings.Contains(usage, singleQuotes) {
		usageArr := strings.Split(usage, singleQuotes)
		length := len(usageArr)
		for i := 0; i < length; i++ {
			str += singleQuotes + usageArr[i] + singleQuotes
		}
	} else if isContainSpacialSymbol(usage) {
		str = singleQuotes + usage + singleQuotes
	} else {
		str = usage
	}

	return
}

func isContainSpacialSymbol(usage string) bool {
    return strings.Contains(usage, "[") || strings.Contains(usage, "]") || strings.Contains(usage, ":") || strings.Contains(usage, "|") ||strings.Contains(usage, "/") || strings.Contains(usage, "\"")
}
func getCliUsageAndParam(cli *CliTemplate) string {
	var str string

	descriptionArr := strings.Split(cli.Description, "\n")
	length := len(descriptionArr)
	if length > 1 {
		str = "description: " + "|-\n"
		for i := 0; i < length; i++ {
			str += "  " + dealSpecialCliUsage(descriptionArr[i]) + "\n"
		}
		str += "\n"
	} else {
		/* 描述信息里含有英文:的需要添加单引号，不然yaml格式会报错,当前仅对单行的添加单引号 */
		str = "description: " + dealSpecialCliUsage(cli.Description) + "\n\n"
	}

	if 0 != len(cli.Params) {
		str += "params: " + "\n"
		str += getCliParam(cli)
	}

	return str
}

func writeCliYaml(cli *CliTemplate, yamlName string)(err error) {
	strByte := getCliUsageAndParam(cli)

	if "" == cli.Request.Schema {
		cli.Request.Schema = "https"
	}
	strByte += "request: " + "\n" +  "  scheme: " + cli.Request.Schema + "\n" + "  host: \n"
	str, err := getCliRequest(cli)
	if nil != err {
		return err
	}
	strByte += str

	hostArr := strings.Split(cli.Request.Host, ".")
	dir := config.GetTemplateMetaPath() + strings.ToLower(hostArr[0])
	if err := makeServiceDir(dir); nil != err {
		fmt.Println(err)
		return err
	}
	if isFileExist(dir+ string(os.PathSeparator) + yamlName) {
		os.Remove(yamlName)
	}

	fd, err := os.OpenFile(dir+ string(os.PathSeparator) + yamlName, os.O_CREATE|os.O_APPEND, 0666)
	if nil != err {
		util.LogError("open file " + yamlName + "failed. " + err.Error() )
		return err
	}
	defer fd.Close()
	_, err = fd.Write([]byte(strByte))
	if nil != err {
		return err
	}

    return nil
}

func makeApiCliTemplate(jsnMap map[string]interface{}, cli *CliTemplate, yamlName string, paramTests []ParamTest) {
	var params []config.InnerParam
	bodyTest := make(map[string]interface{})

	setOtherParams(jsnMap, &params, cli.Request.Path, cli.Request.Method)
	if paramTests[0].name != nil {
		var tmpParam config.InnerParam
		tmpParam.ParamName = ""
		bodyTest["body"] = setBodyParams(paramTests[0].name, &params, tmpParam)
	}

	cli.Request.Header.contentType = "application/json"
	cli.Request.Header.authToken = ""
	cli.Request.Body = bodyTest
	cli.Params = params

	if "" == yamlName {
		return
	}

    err := writeCliYaml(cli, yamlName)
    if nil != err {
    	fmt.Println(err)
    	return
	}
}