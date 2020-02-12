package cli

import (
	"../config"
	"../util"
	"fmt"
	"io/ioutil"
	"os"
	"sort"
	"strings"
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
	fmt.Println(spaceStr + "--profile")
	fmt.Println(nextSpaceStr + "specifies a profile to use")
	fmt.Println(spaceStr + "--output")
	fmt.Println(nextSpaceStr + "specifies output format. Json, table, and so on")
	fmt.Println(spaceStr + "--mode")
	fmt.Println(nextSpaceStr + "specifies authentication mode")
	fmt.Println(spaceStr + "--debug")
	fmt.Println(nextSpaceStr + "turn on debug logging")
	fmt.Println(spaceStr + "--region")
	fmt.Println(nextSpaceStr + "specifies region")
	fmt.Println(spaceStr + "--project")
	fmt.Println(nextSpaceStr + "specifies project")
	fmt.Println(spaceStr + "--help")
	fmt.Println(nextSpaceStr + "print help")
}

/*
方便调试，从本地读取元数据
*/
func getServiceFromLocalMeta() []string {

	dir := config.GetTemplateMetaPath()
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

	children, err:= util.GetSubCommand("metaFile" + string(os.PathSeparator) + config.TemplateMeta)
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

func getAllService() (service []string) {

	if UseLocalMeta {
		return getServiceFromLocalMeta()
	}

	return getServiceFromCode()
}

func serviceSupport() {

	fmt.Println("Available Service:")
	services := getAllService()
	for index := 0; index < len(services); index++ {
		fmt.Println(spaceStr + services[index])
	}
}

func SystemHelp() {
	fmt.Println(config.GetCopyright())
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println(spaceStr + "hcloud [options] <service> <operation> [params]")
	fmt.Println()
	optionHelp()
	fmt.Println()
	fmt.Println("System Command:")
	fmt.Println(spaceStr + "configure")
	//fmt.Println(spaceStr + "upgrade") 还没实现，暂时屏蔽
	fmt.Println(spaceStr + "version")
	fmt.Println(spaceStr + "history")
	fmt.Println()
	serviceSupport()
}

func getOperationFromLocalMeta(command string) (operation []string) {

	dir := config.GetTemplateMetaPath() + command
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

	dir := "metaFile" + string(os.PathSeparator) + config.TemplateMeta + string(os.PathSeparator) + command
	children, err:= util.GetSubCommand(dir)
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

func serviceHelp(command string){

	fmt.Println(config.GetCopyright())
	fmt.Println()

	fmt.Println("Usage:")
	fmt.Println(spaceStr + "hcloud", command, "<operation> --param1=value1 --param2=value2 ...")
	fmt.Println()

	fmt.Println("Service:")
	service := spaceStr + strings.Title(command) + "\n"
	fmt.Println(service)

	var operations []string
	if UseLocalMeta {
		operations = getOperationFromLocalMeta(command)
	} else {
		operations = getOperationFromCode(command)
	}

	fmt.Println("Available operations:")

	for index := 0; index < len(operations); index++ {
		fmt.Println(spaceStr + operations[index])
	}

	fmt.Println()
	fmt.Println("Run hcloud ", command, "<operation> --help to get more information about the operation")
}

func getUsage(param *config.InnerParam) string {
	tmpArr := strings.Split(param.Usage, "\n")
	/* 枚举值不为空的，则把所有的描述信息都打印出来；枚举值为空的，默认只打印第一句描述信息，防止描述信息太长，凌乱 */
	if nil != param.EnumValue {
		var str string
		for index := 0; index < len(tmpArr); index ++ {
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

func getRequired(param *config.InnerParam) (paramValue string) {

	if param.Required {
		paramValue = "required"
	} else {
		paramValue = "optional"
	}

	return paramValue
}

func getRegionOrProjectUsage(key string) string {
	return "。若之前在配置里添加过"+ key + ", 则这里可以不输入，也可以输入特定" + key + "; 若之前在配置中没有添加过的，这里必须输入。"
}

func isHiddenParam(name string) bool {
	return (X_AUTH_TOKEN == name) || (AUTHORIZATION == name) || (DATE == name)
}

func serviceApiHelp(command *Command) {
	var param []string

	/* 每个api默认带上region参数 */
	fourSpace := spaceStr + spaceStr
	key := "region"
	item := config.ParamPrefix + key + "\n" + fourSpace + "required" + fourSpace + "string" + fourSpace + "当前可调用的地域" + getRegionOrProjectUsage(key)
	param = append(param,item)
	/* get param */
	for index := 0; index < len(ParamsLib); index++ {

		innerParam := ParamsLib[index]

		/* 若为不需要用户输入的参数，则help命令不显示该参数 */
		if isHiddenParam(innerParam.ParamName) {
			continue
		}

		item = config.ParamPrefix + innerParam.Alias + "\n"
		item += fourSpace + getRequired(&innerParam) + fourSpace + innerParam.ParamType + fourSpace + getUsage(&innerParam)
		if (PROJECT_ID  == innerParam.ParamName) || ("project-id" == innerParam.ParamName) {
			item += getRegionOrProjectUsage("project")
		}
		param = append(param,item)
	}

	fmt.Println(config.GetCopyright())
	fmt.Println()

	fmt.Println("Service: ")
	service := spaceStr + strings.Title(command.service)
	fmt.Println(service)
	fmt.Println()

	fmt.Println("Description:")
	descriptionArr := strings.Split(command.definition.Description, "\n")
	length := len(descriptionArr)
    for i := 0; i < length; i++ {
		fmt.Println(spaceStr + descriptionArr[i] )
	}

	fmt.Println()
    if 0 != len(param) {
		fmt.Println("Params:")
	}
	for i := 0; i < len(param); i++ {
		fmt.Println(spaceStr + param[i])
	}
}

func doHelpCmd(command *Command) {

	if 0 == len(command.operation) {
		serviceHelp(command.service)
		return
	}

	serviceApiHelp(command)
}

func AssociationService(service , input string) {

	var operations []string
	if UseLocalMeta {
		operations = getOperationFromLocalMeta(service)
	} else {
		operations = getOperationFromCode(service)
	}

	fmt.Println("Maybe you want to do the following: ")
	fmt.Println()

	isValidInput := false
	for index := 0 ; index < len(operations); index++ {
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

func HistoryHelp() {
	fmt.Println(config.GetCopyright())
	fmt.Println()
	fmt.Println("Command:")
	fmt.Println(config.SpaceStr + "history")
	fmt.Println()
	fmt.Println("Description: ")
	fmt.Println(config.SpaceStr + "Show previously run commands and their result.")
}