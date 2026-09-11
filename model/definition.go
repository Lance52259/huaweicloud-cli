// Package model
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2026. All rights reserved.
package model

import (
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"io"
	"net/http"
)

type Context struct {
	Command                *Command
	Write                  io.Writer
	InputParams            common.InputParams // 参数列表字符串
	Options                common.InputParams // 选项列表字符串
	PathParams             common.InputParams // 在path中的参数字符串
	BodyParams             common.InputParams // 在body中的参数字符串
	QueryParams            common.InputParams // 在query中的参数字符串
	HeaderParams           common.InputParams // 在header中的参数字符串
	FormData               common.InputParams // 在formData中的参数字符串
	CookieParams           common.InputParams // 在cookie中的参数字符串
	AuthParams             common.InputParams // use Anonymous profile
	ConfirmCustomJsonInput bool               // 检测到jsonInput文件中有custom参数时，由用户确认是否继续解析的结果
	DebugRequest           CLIDebugRequest    // 保存用于debug信息的request数据
	ProjectIdParam         *common.InputParam // 保存解析后的project_id或cli-project-id或project-id参数,主要关系到其为custom参数时是否加密显示其值
	DomainIdParam          *common.InputParam // 保存解析后的cli-domain-id或domain-id参数,主要关系到其为custom参数时是否加密显示其值
}

type Record struct {
	ProductShort   string `json:"product_short"`
	ApiName        string `json:"api_name"`
	ApiVersion     string `json:"api_version"`
	RegionId       string `json:"region_id"`
	Method         string `json:"method"`
	Url            string `json:"url"`
	RequestId      string `json:"request_id"`
	StatusCode     int    `json:"status_code,omitempty"` // Nemo对status_code有正则校验，传0会有问题，所以值为0时不传该字段
	ResponseHeader string `json:"response_header"`
	ResponseBody   string `json:"response_body"`
	CliCommand     string `json:"cli_command"`
	CliResponse    string `json:"cli_response"`
	TimeConsuming  int64  `json:"time_consuming"`
	Result         bool   `json:"result"`
}

type cmdScenarios struct {
	Help         bool // 帮助命令
	Autocomplete bool // 自动补全
	Skeleton     bool // 提示Json骨架
}

type Command struct {
	cmdScenarios       *cmdScenarios                          // 命令场景
	Service            string                                 // 服务名称
	ServiceCategory    string                                 // 服务类别
	IsMultipleVersion  bool                                   // 服务是否是多版本
	Operation          string                                 // 具体操作
	Description        string                                 // api的描述信息
	HasProjectIdParam  bool                                   // 接口的project_id参数含义是否与系统参数project-id相同
	HasDomainIdParam   bool                                   // 接口的domain_id参数含义是否与系统参数domain-id相同
	Params             []common.InnerParam                    // api的参数列表
	Request            CLIRequest                             // api的请求参数
	HostList           []string                               // 从endpoint列表中根据region获取的host值
	Wait               *WaitInfo                              // Wait相关的信息
	Output             *util.OutputInfo                       // 输出格式相关的信息
	Conf               *config.Conf                           // 保存配置项相关的信息
	Profile            *config.Profile                        // 当前配置
	JsonInputInfo      *JsonInputInfo                         // jsonInput结构体
	HandleAfterRequest func(string, *http.Response, *Context) // 接口调用后调用
}

type WaitInfo struct {
	Expr     string // 定义的JMESPath表达式,用于过滤Response信息
	To       string // 期待按照Expr的表达式查询出的内容
	Timeout  int    // 轮询的超时时间
	Interval int    // 轮询的间隔时间
}

type (
	JsonInputInfo struct {
		JsonKey  string    // jsonInput参数的参数名
		JsonFile string    // jsonInput参数的值，即文件名称
		Content  *Skeleton // jsonInput参数解析后的结构体
	}

	skeletonFile struct {
		params   *Skeleton
		splitMsg string
		docs     *Skeleton
	}

	// Skeleton API入参骨架
	Skeleton struct {
		Header   map[string]interface{} `json:"header,omitempty"`   // 请求的header位置上的参数
		Path     map[string]interface{} `json:"path,omitempty"`     // 请求的path位置上的参数
		Query    map[string]interface{} `json:"query,omitempty"`    // 请求的query位置上的参数
		FormData map[string]interface{} `json:"formData,omitempty"` // 请求的formData位置上的参数
		Cookie   map[string]interface{} `json:"cookie,omitempty"`   // 请求的cookie位置上的参数
		Body     interface{}            `json:"body,omitempty"`     // 请求的body位置上的参数
	}
)

type SkipSecureVerify struct {
	isSkipSecureVerify    bool
	isHandled             bool
	skipSecureVerifyParam *common.InputParam
	profileParam          *common.InputParam
	cliProfileParam       *common.InputParam
	command               *Command
}

var ClientSkipSecureVerify *SkipSecureVerify

type ParamType string

const (
	StringType      ParamType = "string"
	IntegerType     ParamType = "integer"
	NumberType      ParamType = "number"
	FloatType       ParamType = "float"
	BooleanType     ParamType = "boolean"
	ArrayType       ParamType = "array"
	ArrayTempType   ParamType = "array<%v>"
	ArrayStringType ParamType = "array<string>"
	ObjectType      ParamType = "object"
	FileType        ParamType = "file"
	MapParamType    ParamType = "map"
)

const (
	ParamPositionPath     = "path"
	ParamPositionQuery    = "query"
	ParamPositionBody     = "body"
	ParamPositionFormData = "formData"
	ParamPositionHeader   = "header"
	ParamPositionCookie   = "cookie"
)

type ParamPosition string

const (
	Path     ParamPosition = "path"
	Query    ParamPosition = "query"
	Body     ParamPosition = "body"
	Header   ParamPosition = "header"
	option   ParamPosition = "option"
	formData ParamPosition = "formData"
	cookie   ParamPosition = "cookie"
)

const (
	ConfigureOperate    = "configure"
	LogOperate          = "log"
	UpdateOperate       = "update"
	MetaOperate         = "meta"
	VersionOperate      = "version"
	AutoCompleteOperate = "auto-complete"
	TemplateOperate     = "template"
	ObsOperate          = "obs"
	CceOperate          = "cce"
	HcopenOperate       = "hcopen"
)

const (
	meetingServer              = "Meeting"
	IamServer                  = "iam"
	JsonContentType            = "application/json"
	HeaderAuthorization        = "authorization"
	HeaderXDate                = "X-Sdk-Date"
	HeaderContentSha256        = "X-Sdk-Content-Sha256"
	HttpsScheme                = "https"
	ShaSuffix                  = ".sha256"
	HeaderDate                 = "date"
	ParamClear                 = "--clear"
	ApiParamProjectId          = "project_id" // 参数项目id  配置中的项目id systemProjectId 在config包中定义
	LatestVersion              = "latest/"
	aTip                       = "a"
	bTip                       = "b"
	cTip                       = "c"
	HeaderUserAgent            = "User-Agent"
	defaultWrongParamNumInMess = 3   // 提示不正确的参数列表,默认提示前三个,超过的用...代替
	connectErrorStatusCode     = 503 // 服务连接异常错误码
)

// DerivedSignAuthType 签名算法类型，--cli-auth-type参数的取值
const (
	DerivedSignAuthType = "derivedSign" // 衍生签名算法，调用iotda服务的某些场景时使用
)

const (
	aKSKAuthMode    = "AKSK"
	tokenAuthMode   = "Token"
	accountAuthMode = "Account"
)

var (
	regionConflictApis = []string{"RDS/CreateInstance/v3", "BSS/ListSubCustomerResFeeRecords/v2",
		"BSS/ListCustomerselfResourceRecords/v2", "CDN/ShowDomainItemLocationDetails/v1", "DDS/CreateInstance/v3",
		"GaussDB/CreateOpenGaussInstance/v1", "GaussDB/CreateMysqlInstance/v1", "IMS/CopyImageCrossRegion/v2",
		"Live/CreateDomain/v1", "NoSQL/CreateInstance/v3", "RDS/CreateInstance/v3", "SMS/UpdateMigproject/v3"}
	customizeBodyApis = []string{"Meeting/AddToPersonalSpace/v1", "Meeting/ShowMeetingFileList/v1",
		"FunctionGraph/InvokeFunction/v2", "FunctionGraph/AsyncInvokeFunction/v2", "FunctionGraph/AsyncInvokeReservedFunction/v2"}
	cliNoValueParamList = []string{util.ParamPrefix + util.Help, util.ParamPrefix + util.Debug, util.ParamYes, ParamClear,
		util.ParamPrefix + util.DryRun, util.ParamPrefix + config.Interactive, util.ParamPrefix + util.Skeleton}
	SysParamWhiteList = []string{util.ParamPrefix + util.Debug, util.ParamYes, util.ParamPrefix + util.Help}
)

type CLIRequest struct {
	Scheme           string             // 传输协议 HTTP HTTPS
	Path             string             // api 资源路径
	Method           string             // 请求方法
	Query            string             // 查询参数
	Body             interface{}        // body 体
	HasBodyParams    bool               // 标识API是否有body参数
	XApiExplorerAuth bool               // 标志当前API是否使用IAM+APIG方式构造请求头的Cert信息
	ContentType      string             // 内容格式 默认application/json
	HostList         []string           `json:"HostList,omitempty"` // api 的终端节点 主机
	Endpoint         string             `json:"Endpoint,omitempty"` // 自定义请求的域名
	AuthMode         []common.AuthMode  `json:"AuthMode,omitempty"` // 请求时的Auth模式
	Headers          common.InputParams `json:"Headers,omitempty"`  // 请求头参数
	Cookie           common.InputParams `json:"Cookie,omitempty"`   // 请求的cookie位置参数
}

// CLIDebugRequest 避免日志打印中出现敏感信息
type CLIDebugRequest struct {
	Path     string   // api 资源路径
	HostList []string // api 的终端节点 主机
	Query    string   // 查询参数
}
