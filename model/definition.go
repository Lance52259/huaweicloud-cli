// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io"
	"net/http"
)

type Context struct {
	Command                *Command
	InputParams            meta.UserParams // 参数列表字符串
	Options                meta.UserParams // 选项列表字符串
	PathParams             meta.UserParams // 在path中的参数字符串
	BodyParams             meta.UserParams // 在body中的参数字符串
	QueryParams            meta.UserParams // 在query中的参数字符串
	HeaderParams           meta.UserParams // 在header中的参数字符串
	FormData               meta.UserParams // 在formdata中的参数字符串
	CookieParams           meta.UserParams // 在cookie中的参数字符串
	AuthParams             meta.UserParams // use Anonymous profile
	ConfirmCustomJsonInput bool            // 检测到jsonInput文件中有custom参数时，由用户确认是否继续解析的结果
	Write                  io.Writer
	DebugRequest           meta.CLIRequest      // 保存用于debug信息的request数据
	ProjectIdParam         *meta.UserParamValue // 保存解析后的project_id或cli-project-id或project-id参数,主要关系到其为custom参数时是否加密显示其值
	DomainIdParam          *meta.UserParamValue // 保存解析后的cli-domain-id或domain-id参数,主要关系到其为custom参数时是否加密显示其值
}

type CmdType string

type Command struct {
	CommandType         CmdType                                      // 命令类型 系统命令 业务命令
	Service             string                                       // 服务名称
	ServiceCategory     string                                       // 服务类别
	IsMultipleVersion   bool                                         // 服务是否是多版本
	Operation           string                                       // 具体操作
	HasProjectIdParam   bool                                         // 接口的project_id参数含义是否与系统参数project-id相同
	HasDomainIdParam    bool                                         // 接口的domain_id参数含义是否与系统参数domain-id相同
	Definition          *meta.ApiDefinition                          // 命令模板
	IsHelp              bool                                         // 是否是 帮助命令
	IsAutoComplete      bool                                         // 是否是 自动补全
	Host                string                                       // 从endpoint列表中根据region获取的host值
	Output              *util.OutputInfo                             // 输出格式相关的信息
	Conf                *config.Conf                                 // 保存配置项相关的信息
	Profile             *config.Profile                              // 当前配置
	JsonInputInfo       *JsonInputInfo                               // jsonInput结构体
	HandleBeforeRequest func(*Context, *meta.CLIRequest) error       // context解析后接口调用前调用
	HandleAfterRequest  func(string, *http.Response, *Context) error // 接口调用后调用
}

type JsonInputMap struct {
	Path     map[string]interface{} `json:"path"`     // 请求的path位置上的参数
	Query    map[string]interface{} `json:"query"`    // 请求的query位置上的参数
	Body     interface{}            `json:"body"`     // 请求的body位置上的参数
	FormData map[string]string      `json:"formData"` // 请求的formData位置上的参数
	Header   map[string]interface{} `json:"Header"`   // 请求的header位置上的参数
	Cookie   map[string]interface{} `json:"cookie"`   // 请求的cookie位置上的参数
}

type JsonInputInfo struct {
	Key     string        // jsonInput参数的参数名
	Value   string        // jsonInput参数的值，即文件名称
	Content *JsonInputMap // jsonInput参数解析后的结构体
}

type SkipSecureVerify struct {
	isSkipSecureVerify    bool
	isHandled             bool
	skipSecureVerifyParam *meta.UserParamValue
	profileParam          *meta.UserParamValue
	cliProfileParam       *meta.UserParamValue
	command               *Command
}

var ClientSkipSecureVerify *SkipSecureVerify

type ParamType string

const (
	StringType       ParamType = "string"
	IntegerType      ParamType = "integer"
	NumberType       ParamType = "number"
	FloatType        ParamType = "float"
	BooleanType      ParamType = "boolean"
	ArrayType        ParamType = "array"
	ArrayTempType    ParamType = "array<%v>"
	ArrayStringType  ParamType = "array<string>"
	arrayBooleanType ParamType = "array<boolean>"
	arrayIntegerType ParamType = "array<integer>"
	arrayNumberType  ParamType = "array<number>"
	arrayFloatType   ParamType = "array<float>"
	ObjectType       ParamType = "object"
	FileParamType    ParamType = "file"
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

type remoteRepoAction int

const (
	CheckVersion remoteRepoAction = iota
	DownloadTool
	CheckUpdateSha
	downloadOfflinePackage
	checkOfflinePackageSha
	CheckOriginFileSha
)

const (
	ConfigureOperate    = "configure"
	LogOperate          = "log"
	UpdateOperate       = "update"
	MetaOperate         = "meta"
	VersionOperate      = "version"
	AutoCompleteOperate = "auto-complete"
	InitializeOperate   = "initializr"
	TemplateOperate     = "template"
)

const (
	// 服务名称
	ObsServer          = "obs"
	IamServer          = "iam"
	objectName         = "objectName" // Obs Path 参数
	TagApplicationJson = "application/json"
	Authorization      = "authorization"
	TagHttps           = "https"
	ShaSuffix          = ".sha256"
	Date               = "date"
	ParamHelp          = "--help"
	Yes                = "-y"
	Clear              = "--clear"
	UserProjectId      = "project_id" // 参数项目id  配置中的项目id systemProjectId 在config包中定义
	LatestVersion      = "latest/"
	floatCount         = 64
)

const (
	aKSKAuthMode    = "AKSK"
	tokenAuthMode   = "Token"
	accountAuthMode = "Account"
)

var (
	SupportJsonInputUrl string
	IamApiHost          string
	OriginRepoUrl       string
)

var (
	SystemParamMap = map[string]map[string][]string{
		ConfigureOperate: config.ConfigureCmdParams,
		LogOperate:       config.LogCmdParams,
		TemplateOperate:  config.TemplateCmdParams,
		UpdateOperate:    config.UpdateCmdParams,
		MetaOperate:      config.MetaCmdParams,
	}

	updateErrorPrefix = map[remoteRepoAction]string{
		CheckVersion:           util.MSG_UPDATE_GET_NEW_VERSION_ERROR,
		DownloadTool:           util.MSG_UPDATE_DOWNLOAD_HCLOUD_ERROR,
		CheckUpdateSha:         util.MSG_UPDATE_GET_SHA_VALUE_ERROR,
		downloadOfflinePackage: util.MSG_OFFLINE_META_PACKAGE_DOWNLOAD_ERROR,
		checkOfflinePackageSha: util.MSG_OFFLINE_META_PACKAGE_GET_SHA_VALUE_ERROR,
		CheckOriginFileSha:     util.MSG_ORIGIN_META_FILE_GET_SHA_VALUE_ERROR,
	}

	responseBodyErrorPrefix = map[meta.CacheType]string{
		meta.ServiceCacheType:   util.MSG_SERVICE_GET_FAILED_ERROR,
		meta.OperationCacheType: util.MSG_APIS_GET_FAILED_ERROR,
		meta.ParamCacheType:     util.MSG_API_DETAILS_GET_FAILED_ERROR,
		meta.EndpointCacheType:  util.MSG_ENDPOINT_GET_FAILED_ERROR,
		meta.VersionCacheType:   util.MSG_VERSION_LIST_GET_FAILED_ERROR,
	}
)

var (
	AuthReservedParams = []string{config.AccessKey, config.SecretKey, config.DomainId, config.UserName, config.Password,
		config.Domain, config.XAuthToken, config.SecurityToken, config.SystemProjectId, UserProjectId, config.AgencyDomainId,
		config.AgencyDomainName, config.AgencyName, config.SourceProfile}
	regionConflictApis = []string{"RDS/CreateInstance/v3", "BSS/ListSubCustomerResFeeRecords/v2",
		"BSS/ListCustomerselfResourceRecords/v2", "CDN/ShowDomainItemLocationDetails/v1", "DDS/CreateInstance/v3",
		"GaussDB/CreateOpenGaussInstance/v1", "GaussDB/CreateMysqlInstance/v1", "IMS/CopyImageCrossRegion/v2",
		"Live/CreateDomain/v1", "NoSQL/CreateInstance/v3", "RDS/CreateInstance/v3", "SMS/UpdateMigproject/v3"}
	customizeBodyApis = []string{"Meeting/AddToPersonalSpace/v1", "Meeting/ShowMeetingFileList/v1",
		"FunctionGraph/InvokeFunction/v2", "FunctionGraph/AsyncInvokeFunction/v2", "FunctionGraph/AsyncInvokeReservedFunction/v2"}
	cliNoValueParamList = []string{ParamHelp, util.ParamDebug, Yes, Clear, util.ParamDryRun, util.ParamInteractive}
)
