package cli

import (
	"../config"
	"../util"
	"fmt"
	"net/http"
	"strings"
)

type CLIRequest struct {
	Scheme string      `yaml:"scheme"` /* 传输协议 HTTP HTTPS */
	Host   string      `yaml:"host"`   /* api 的终端节点 主机 */
	Path   string      `yaml:"path"`   /* api 资源路径 */
	Method string      `yaml:"method"` /* 请求方法 */
	Query  string      `yaml:"query"`  /* 查询参数 */
	Body   interface{} `yaml:"body"`   /* body 体 */

	AuthMode    config.AuthMode
	Headers     []string
	ContentType string                 /* 内容格式 默认application/json */
	Bodymap     map[string]interface{} /* body体的json map 格式 */
}

type WaitContext struct {
	waitRequest CLIRequest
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
	Request CLIRequest         `yaml:"request"`
	Wait *waitDefinition       `yaml:"wait"`
	Output *outputDefinition   `yaml:"output"`
}

type Command struct {
	commandType CmdType        /* 命令类型 系统命令 业务命令 */
	service     string         /* 服务名称 */
	operation   string         /* 具体操作 */
	definition  *apiDefinition /* 命令模板 */
	defFile     string         /* 定义模板文件 */
	isHelp      bool           /* 是否是 帮助命令 */

	// Event Handles
	HandleBeforeRequest func(*Context, *CLIRequest) // Invoke after Context parsed, and before RESTful invoking
	HandleAfterRequest  func(*http.Response, *Context)
	//execute             func(*Context)
}

func CreateCliCommand(commandType CmdType, service string, operation string) Command {
	return Command {
		commandType : commandType,
		service     : service,
		operation   : operation,
	}
}

func printServiceUsage(service string){
	fmt.Println("Usage:")
	fmt.Println(config.SpaceStr + "hcloud", service, "<operation> --param1=value1 --param2=value2 ...")
	fmt.Println()
}

func printServiceInfo(service string){
	fmt.Println("Service:")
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

	fmt.Println("Available Operations:")

	for index := 0; index < len(operations); index++ {
		fmt.Println(config.SpaceStr + operations[index])
	}

	fmt.Println()
	fmt.Println("Run hcloud ", service, "<operation> --help to get more information about the operation")
}

func printOperationDescription(description string){
	fmt.Println(config.DESCRIPTION+":")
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
		fmt.Println(config.PARAMS+":")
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

/*
 do special operation according to service
*/

func (c *Command) setServiceCustomOperation() {

	switch c.service {
	case IAM_SERVER:
		initIamOperation(c)
	case OBS_SERVER:
		initObsOperation(c)
	}
}

func (c *Command) processCustomInfo() error {

	customDefFile := getDefFileName(c.service, c.operation)
	customInfo, err := getProductCustom(customDefFile)
	if nil == err {
		return replaceCustomInfo(customInfo, c)
	}

	/* 这里指的是没有定制元数据，因此不返错 */
	util.LogError(err.Error())
	return nil
}

func (c *Command) execute(cliContext *Context) {

	/* construct api request */
	cliRequest, err := constructCLIRequest(cliContext)
	if nil != err {
		fmt.Println(err)
		return
	}

	/* something need to do before invoke */
	if nil != c.HandleBeforeRequest {
		c.HandleBeforeRequest(cliContext, &cliRequest)
	}

	/* invoke restful api */
	response, err := restInvoke(&cliRequest)
	if err != nil {
		fmt.Println(err)
		return
	}

	/* check wait */
	waitOpera := c.definition.Wait
	if nil != waitOpera && isSuccess(response.StatusCode) {
		waitCtx, err := buildWaitContext(cliContext, response)
		if nil != err {
			fmt.Println(err, " please check the command status by job id")
			/* process response */
			processResponse(response, cliContext)
			return
		}

		waitCtx.waitOpera = waitOpera
		waitCtx.waitRequest.Host = cliRequest.Host
		doWait(waitCtx)
		if nil != waitCtx.response {
			_ = response.Body.Close()
			processResponse(waitCtx.response, cliContext)
			return
		}
	}

	/* process response */
	processResponse(response, cliContext)
}