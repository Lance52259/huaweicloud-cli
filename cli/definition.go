package cli

import (
	"hwcloudcli/config"
	"net/http"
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

type InnerParam struct {
	ParamName string        `yaml:"paramName"` /* 内部参数名 */
	Alias     string        `yaml:"alias"`     /* 别名, cli输入使用 */
	Required  bool          `yaml:"required"`  /* 是否必须 */
	Position  string        `yaml:"position"`  /* 参数位置 head, path, query, body */
	ParamType string        `yaml:"paramType"` /* 参数类型 string integer boolean array object */
	Default   interface{}   `yaml:"default"`   /* 默认值 */
	EnumValue []interface{} `yaml:"enumValue"` /* 枚举值 */
	MinLength float64       `yaml:"minLength"` /* string 类型 字符串最小长度 */
	MaxLength float64       `yaml:"maxLength"` /* string 类型 字符串最大长度 */
	MinItems  float64       `yaml:"minItems"`  /* array 类型 数组成员的最小个数 */
	MaxItems  float64       `yaml:"maxItems"`  /* array 类型 数组成员的最大个数 */
	Minimum   float64       `yaml:"minimum"`   /* integer 类型 整型最小数值 */
	Maximum   float64       `yaml:"maximum"`   /* integer 类型 整型最大数值 */
	Usage string            `yaml:"usage"`     /* 使用说明 */
}

type apiDefinition struct {
	Params []InnerParam `yaml:"params"`
	Description string         `yaml:"description"`
	Request CLIRequest         `yaml:"request"`
	Wait *waitDefinition       `yaml:"wait"`
	Output *outputDefinition   `yaml:"output"`
}

const (
	helpParam = "--help"
	OBS_SERVER = "obs"
	IAM_SERVER = "iam"
	CDN_SERVER = "cdn"
	REGION_ODINL = "br-iaas-odin1"

	PROJECT_ID     = "project_id"
	X_AUTH_TOKEN   = "x-auth-token"
	AUTHORIZATION  = "authorization"
	DATE           = "date"
	CONTENT_TYPE   = "content-type"

	MAX_WAIT_LOOP = 60   /* 5 * 60,  300 seconds, almost 5 minutes */
	UseLocalMeta = false /* 是否使用本地元数据，默认使用本地元数据用作调试用，版本发布将元数据打包到exe中，需要将值置为 false */
)

type CmdType string
const (
	SYSTEM CmdType = "SYSTEM"
	SERVICE CmdType = "SERVICE"
)


type ParamPosition string
const (
	PATH      ParamPosition = "path"
	QUERY     ParamPosition = "query"
	BODY      ParamPosition = "body"
	HEADER    ParamPosition = "header"
	OPTION    ParamPosition = "option"
	FORM_DATA ParamPosition = "formData"
	OTHER     ParamPosition = "OTHER"
)

type ParamType string
const (
	STRING  ParamType  = "string"
	INTEGER ParamType  = "integer"
	BOOLEAN ParamType  = "boolean"
	ARRAY   ParamType  = "array"
	OBJECT  ParamType  = "object"
	FILE    ParamType  = "file"
)

var OptionsLib = []string{
	"region",
	"project",
	"user",
	"debug",
	"output",
	"profile",
	"help",
	"mode",
	"jsonInput",
}

var (
	ParamsLib = make([]InnerParam, 100)
	NormalGlobalService = []string{CDN_SERVER}
	SpecialGlobalService = []string{IAM_SERVER}
)