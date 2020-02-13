package cli

import (
	"../config"
	"fmt"
	"net/http"
	"strings"
)

type WaitContext struct {
	waitRequest config.ApiRequest
	region string
	project string
	jobId string
	response *http.Response
	waitOpera *waitDefinition
}

/*
  wait 字段成员
*/
type waitDefinition struct {
	Scheme string   `yaml:"scheme"` /* 传输协议 HTTP HTTPS */
	Path   string   `yaml:"path"`   /* api 资源路径 */
	Method string   `yaml:"method"` /* 请求方法 */
	Status []string `yaml:"status"` /* 需要等待的状态 */
}

/*
表格一列显示数据的属性
*/
type Column struct {
	Name    string    `yaml:"column"`
	Label   string    `yaml:"label"`
	ColPath string    `yaml:"colPath"`
	Align   AlignMode `yaml:"align"`
	Width   int       `yaml:"width"`
	Max     int       `yaml:"max"`
}

/*
  table 打印格式
*/
type tablePrintInfo struct {
	TablePath string  `yaml:"tablePath"`     /* 数据源 */
	Columns []Column `yaml:"columns"`  /* 展示在表格中的属性 */
}

type outputDefinition struct {
	PrettyJson string           `yaml:"prettyJson"`  /* 简化json打印 */
	TableFormat *tablePrintInfo `yaml:"tableFormat"` /* 表格打印 */
}

type apiDefinition struct {
	Params []config.InnerParam `yaml:"params"`
	Description string         `yaml:"description"`
	Request config.ApiRequest  `yaml:"request"`
	Wait *waitDefinition        `yaml:"wait"`
	Output *outputDefinition    `yaml:"output"`
}

type Command struct {
	commandType  CmdType                 /* 命令类型 系统命令 业务命令 */
	service      string                  /* 服务名称 */
	operation    string                  /* 具体操作 */
	paramSlice   []string                /* 参数列表字符串 */
	innerParams  []string                /* 内部参数列表字符串 */
	options      []string                /* 选项列表字符串 */
	pathParams   []string                /* 在path中的参数字符串 */
	bodyParams   []string                /* 在body中的参数字符串 */
	queryParams  []string                /* 在query中的参数字符串 */
	headerParams []string                /* 在header中的参数字符串 */
	formData     []string                /* 在formdata中的参数字符串 */
	definition   *apiDefinition          /* 命令模板 */
	defFile      string                  /* 定义模板文件 */
	profile     *config.Profile          /* 当前配置 */
	region      string                   /* 命令当前region */
	projectId   string                   /* 操作的projectId */

	jsonInput  map[string]interface{}    /* 添加json 输入 */
	isHelp     bool                      /* 是否是 帮助命令 */

	// Event Handles
	HandleBeforeRequest      func(*Command, *config.ApiRequest) // Invoke after Context parsed, and before RESTful invoking
	HandleAfterRequest func(*http.Response, *Command)
	execute func(*Command)
}

func CreateCliCommand(commandType CmdType, service string, operation string) Command {
	return Command {
		commandType : commandType,
		service     : service,
		operation   : operation,
	}
}

func printServiceUsage(service string){
	fmt.Println("USAGE")
	fmt.Println(config.SpaceStr + "hcloud", service, "<operation> --param1=value1 --param2=value2 ...")
	fmt.Println()
}

func printServiceInfo(service string){
	fmt.Println("SERVICE")
	Service := config.SpaceStr + strings.Title(service) + "\n"
	fmt.Println(Service)
}

func printServiceOperations(service string){

	var operations []string
	if UseLocalMeta {
		operations = getOperationFromLocalMeta(service)
	} else {
		operations = getOperationFromCode(service)
	}

	fmt.Println("AVAILABLE OPERATIONS")

	for index := 0; index < len(operations); index++ {
		fmt.Println(config.SpaceStr + operations[index])
	}

	fmt.Println()
	fmt.Println("Run hcloud ", service, "<operation> --help to get more information about the operation")
}

func printOperationDescription(description string){
	fmt.Println(config.DESCRIPTION)
	descriptionArr := strings.Split(description, "\n")
	length := len(descriptionArr)
	for i := 0; i < length; i++ {
		fmt.Println(config.SpaceStr + descriptionArr[i] )
	}

	fmt.Println()
}

func printOperationParams(){

	var params []string

	/* region is default param */
	fourSpace := config.SpaceStr + config.SpaceStr
	defaultParamName := "region"
	paramInfo := config.ParamPrefix + defaultParamName + "\n" + fourSpace + "required" + fourSpace + "string" + fourSpace + "当前可调用的地域" + getRegionOrProjectUsage(defaultParamName)
	params = append(params, paramInfo)

	/* get params */
	for index := 0; index < len(ParamsLib); index++ {

		param := ParamsLib[index]

		/* 若为不需要用户输入的参数，则help命令不显示该参数 */
		if isHiddenParam(param.ParamName) {
			continue
		}

		paramInfo = config.ParamPrefix + param.Alias + "\n"
		paramInfo += fourSpace + getRequired(&param) + fourSpace + param.ParamType + fourSpace + getUsage(&param)
		if (PROJECT_ID  == param.ParamName) || (config.PROJECT == param.ParamName) {
			paramInfo += getRegionOrProjectUsage("project")
		}
		params = append(params, paramInfo)
	}

	if 0 != len(params) {
		fmt.Println(config.PARAMS)
	}

	for i := 0; i < len(params); i++ {
		fmt.Println(config.SpaceStr + params[i])
	}
}

func (c *Command) help() {

	service := c.service
	operation := c.operation

	if 0 == len(service) {
		config.ShowCliInfo()
		return
	}

	if 0 == len(operation) {
		/* service help */
		config.ShowCliInfo()
		printServiceUsage(service)
		printServiceInfo(service)
		printServiceOperations(service)
	} else {
		/* operation help */
		config.ShowCliInfo()
		printServiceInfo(service)
		printOperationDescription(c.definition.Description)
		printOperationParams()
	}
}
