package cli

import (
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io/ioutil"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

var (
	spaceStr = config.SpaceStr
)

/*
hcloud --help
hcloud ecs --help
hcloud ecs list --help
*/

func IsHelp(commandStr []string) bool {
	for index := 0; index < len(commandStr); index++ {
		if strings.HasPrefix(commandStr[index], "--help") {
			return true
		}
	}

	return false
}

func optionHelp() {
	nextSpaceStr := spaceStr + spaceStr
	fmt.Println("Options:")

	params := OptionsLib
	for index := 0; index < len(params); index++ {
		param := params[index]
		fmt.Println(spaceStr + config.ParamPrefix + param)
		switch param {
		case config.PROFILE:
			fmt.Println(nextSpaceStr + "specifies a profile to use")
		case config.OUTPUT:
			fmt.Println(nextSpaceStr + "specifies output format. Json, table, and so on")
		case config.MODE:
			fmt.Println(nextSpaceStr + "specifies authentication mode")
		case "debug":
			fmt.Println(nextSpaceStr + "turn on debug logging")
		case config.REGION:
			fmt.Println(nextSpaceStr + "specifies region")
		case config.PROJECT:
			fmt.Println(nextSpaceStr + "specifies project")
		case "help":
			fmt.Println(nextSpaceStr + "print help")
		case "jsonInput":
			fmt.Println(nextSpaceStr + "input parameters using json file")
		default:
			fmt.Println(nextSpaceStr + param)
		}
	}
}

/*
方便调试，从本地读取元数据
*/
func getServiceFromLocalMeta() []string {

	dir := meta.GetTemplateMetaPath()
	pathname, err := ioutil.ReadDir(dir)
	if nil != err {
		panic(err.Error())
	}

	var services []string
	for _, filename := range pathname {
		if filename.IsDir() {
			services = append(services, filename.Name())
		}
	}

	return services
}

/*
版本发布后从打包到exe中的代码获取元数据
*/
func getServiceFromCode() []string {

	children, err := util.GetSubCommand("metaFile" + string(os.PathSeparator) + meta.TemplateMeta)
	if nil != err {
		panic(err.Error())
	}

	var services []string
	sort.Strings(children)
	for _, service := range children {
		if !strings.Contains(service, ".") {
			services = append(services, service)
		}
	}

	return services
}

func serviceSupport() {
	fmt.Println("Available Services:")
	services, err := getAllService()
	if nil != err {
		fmt.Println()
		fmt.Println(err)
		return
	}

	for index := 0; index < len(services); index++ {
		fmt.Println(spaceStr + strings.ToUpper(services[index]))
	}
}

func SystemHelp() {
	fmt.Println(config.GetCopyright())
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println(spaceStr + "hcloud [options] <service> <operation>  [--param1=paramValue1 --param2=paramValue2  ...]")
	fmt.Println()
	optionHelp()
	fmt.Println()
	fmt.Println("System command:")
	fmt.Println(spaceStr + "configure")
	fmt.Println(spaceStr + "update")
	fmt.Println(spaceStr + "meta")
	fmt.Println(spaceStr + "version")
	fmt.Println(spaceStr + "history")
	fmt.Println()
	serviceSupport()
}

func getOperationFromLocalMeta(command string) (operation []string) {

	dir := meta.GetTemplateMetaPath() + command
	pathname, err := ioutil.ReadDir(dir)
	if nil != err {
		panic(err.Error())
	}

	for _, filename := range pathname {
		if !filename.IsDir() && strings.HasSuffix(filename.Name(), ".yaml") {
			strByte := string([]byte(filename.Name())[:len(filename.Name())-5])
			operation = append(operation, strByte)
		}
	}

	return
}

func getOperationFromCode(command string) (operation []string) {

	dir := "metaFile" + string(os.PathSeparator) + meta.TemplateMeta + string(os.PathSeparator) + command
	children, err := util.GetSubCommand(dir)
	if nil != err {
		fmt.Println(err)
		return
	}

	sort.Strings(children)
	for _, api := range children {
		if strings.HasSuffix(api, ".yaml") {
			operation = append(operation, api[:len(api)-5])
		}
	}

	return
}

func getUsage(param *meta.InnerParam) string {
	tmpArr := strings.Split(param.Usage, "\n")
	/* 枚举值不为空的，则把所有的描述信息都打印出来；枚举值为空的，默认只打印第一句描述信息，防止描述信息太长，凌乱 */
	if nil != param.EnumValue {
		var str string
		for index := 0; index < len(tmpArr); index++ {
			if 0 != index {
				str += spaceStr + spaceStr
			}
			str += tmpArr[index] + "\n"
		}
		return str
	}
	usageArr := strings.Split(tmpArr[0], "。")

	str := usageArr[0]
	if string(OBJECT) == param.ParamType {
		str += "。格式为=key1:value1,key2:value2,..."
	}

	return str
}

func getRequired(param *meta.InnerParam) (paramValue string) {

	if param.Required {
		paramValue = "required"
	} else {
		paramValue = "optional"
	}

	return paramValue
}

func getRegionOrProjectUsage(key string) string {
	return "。若之前在配置里添加过" + key + ", 则这里可以不输入，也可以输入特定" + key + "; 若之前在配置中没有添加过的，这里必须输入。"
}

func isHiddenParam(name string) bool {
	hiddenParams := []string{X_AUTH_TOKEN, AUTHORIZATION, DATE, CONTENT_TYPE}
	return util.IsContainParam(strings.ToLower(name), hiddenParams)
}

func AssociationService(service, input string) {

	var operations []string
	if meta.UseLocalMeta {
		operations = getOperationFromLocalMeta(service)
	} else {
		operations = getOperationFromCode(service)
	}

	fmt.Println("Maybe you want to do the following: ")
	fmt.Println()

	isValidInput := false
	for index := 0; index < len(operations); index++ {
		lowerOperation := strings.ToLower(operations[index])
		if strings.Contains(lowerOperation, strings.ToLower(input)) {
			fmt.Println(spaceStr + operations[index])
			isValidInput = true
		}
	}

	if isValidInput {
		fmt.Println()
		fmt.Println("Run hcloud ", service, "<operation> --help to get more information about the operation")
	} else {
		fmt.Println(service, " do not support the operation ", input)
	}
}

type ParamSlice []meta.InnerParam

func (p ParamSlice) Len() int {
	return len(p)
}

func (p ParamSlice) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]
}

func (p ParamSlice) Less(i, j int) bool {
	if p[i].Required && p[j].Required {
		return p[i].ParamName < p[j].ParamName
	}

	if p[i].Required {
		return true
	}

	if p[j].Required {
		return false
	}

	return p[i].ParamName < p[j].ParamName
}

func MetaCmdHelp() {
	nextSpaceStr := config.SpaceStr + config.SpaceStr
	config.ShowCliInfo()
	fmt.Println("Usage:")
	fmt.Println(config.SpaceStr + "hcloud meta <option>")
	fmt.Println(config.DESCRIPTION + ":")
	fmt.Println(config.SpaceStr + meta.MetaCommandDesc)
	fmt.Println("Options:")
	for index := 0; index < len(meta.MetaOption); index++ {
		fmt.Println(config.SpaceStr + meta.MetaOption[index])
		fmt.Println(nextSpaceStr + meta.MetaOptionDesc[index])
	}
}

func getServiceOperations(service string) ([]string, error) {
	servicePath := meta.GetTemplateMetaPath() + service + string(os.PathSeparator)
	fileName := servicePath + meta.ApiListFile

	util.MakeDirIfNotExist(servicePath)
	localOperations, isExpired, err := meta.GetServicesOrOperationsFromLocal(fileName)
	if nil == err && !isExpired {
		return localOperations, nil
	}

	remoteOperations, err := getOperationsFromRemote(fileName, service)
	if nil == err {
		return remoteOperations, nil
	}

	if isExpired {
		meta.UpdateExpiredTime(fileName, meta.FC_HELP)
		return localOperations, nil
	}

	return nil, err
}

func getServicesFromRemote(fileName string) ([]string, error) {

	response, err := http.Get(config.ServicesUrl)
	if nil != err {
		return nil, fmt.Errorf("get services failed, please access " + config.SupportUrl + " for more information")
	}

	var services []string
	var jsonMap = make(map[string]interface{})
	bodyByte, err := parseResponseBody(response)
	if nil != err {
		return nil, err
	}

	err = util.ConvertStrToMap(string(bodyByte), &jsonMap)
	if nil != err {
		return nil, err
	}

	if resultArr, ok := jsonMap["result"].([]interface{}); ok {
		for i := 0; i < len(resultArr); i++ {
			if resultMap, ok := resultArr[i].(map[string]interface{}); ok {
				services = parseServices(resultMap, services)
			}
		}
	}

	serviceList := meta.ItemList{}
	serviceList.UpdateTime = time.Now().Unix()
	serviceList.Items = services
	meta.WriteLocalCache(fileName, serviceList)
	return services, nil
}

func getAllService() ([]string, error) {
	fileName := meta.GetMetadataPath() + meta.ServiceListFile

	localServices, isExpired, err := meta.GetServicesOrOperationsFromLocal(fileName)
	if nil == err && !isExpired {
		return localServices, nil
	}

	remoteServices, err := getServicesFromRemote(fileName)
	if nil == err {
		return remoteServices, nil
	}

	if isExpired {
		meta.UpdateExpiredTime(fileName, meta.FC_HELP)
		return localServices, nil
	}

	return nil, err
}

func getOperationDetailFromRemote(service string, operation string) (*meta.ApiDefinition, error) {
	response, err := http.Get("https://apiexplorer.developer.huaweicloud.com/v2/api?productshort=" + service + "&apiname=" + operation)
	if nil != err {
		return nil, err
	}

	bodyByte, err := parseResponseBody(response)
	if nil != err {
		return nil, err
	}

	var dataMap = make(map[string]interface{})
	err = util.ConvertStrToMap(string(bodyByte), &dataMap)
	if nil != err {
		return nil, err
	}

	resultMap, ok := dataMap["result"].(map[string]interface{})
	if !ok {
		return nil, fmt.Errorf("result not exist")
	}

	cli, err := parseAndReturnOperationDetail(resultMap)
	if nil != err {
		return nil, err
	}

	servicePath := meta.GetTemplateMetaPath() + service + string(os.PathSeparator)
	fileName := servicePath + operation + ".yaml"
	util.MakeDirIfNotExist(servicePath)
	meta.WriteApiDetail(fileName, cli)

	return cli, nil
}
