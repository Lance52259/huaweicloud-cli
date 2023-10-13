// Package common
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package common

var (
	RootPath       string
	LogPath        string
	MetadataPath   string
	TemplatePath   string
	CipherFilePath string
	ConfigPath     string
	RootFolderPath string
)

const (
	ServiceListFile         = "services.json"
	ServiceListCnFile       = "services_cn.json"
	ServiceListEnFile       = "services_en.json"
	ServiceListOriginCnFile = "services_origin_cn.json"
	ServiceListOriginEnFile = "services_origin_en.json"
	TimeRecordFile          = "timeRecord.json"
	VersionsOriginCnFile    = "versions_origin_cn.json"
	VersionsOriginEnFile    = "versions_origin_en.json"
	ApiListFile             = "apis.json"
	ApiListCnFile           = "apis_cn.json"
	ApiListEnFile           = "apis_en.json"
	ApiListOriginCnFile     = "apis_origin_cn.json"
	ApiListOriginEnFile     = "apis_origin_en.json"
	EndpointFile            = "endpoint.json"
	EndpointsCnFile         = "endpoints_cn.json"
	EndpointsEnFile         = "endpoints_en.json"
	EndpointsOriginCnFile   = "endpoints_origin_cn.json"
	EndpointsOriginEnFile   = "endpoints_origin_en.json"
	RegionListFile          = "regionlist"
	RegionListDir           = "region_list"
	logPathName             = "log"
	cipherRoot              = "root"
	cipherFile              = "cipher.json"
	configFile              = "config.json"
	OnlineMetaRepo          = "metaRepo"
	OfflineMetaRepo         = "metaOrigin"
	TemplateMeta            = "template"
	YamlSuffix              = ".yaml"
	JsonSuffix              = ".json"
	BckSuffix               = ".bck"
	ApiPosParam             = "api"
	SystemPosParam          = "sys"
	SysAndApiPosParam       = "both"
	CommonFormat            = "common"
	PasswordFormat          = "password"
)

type AuthMode string

const (
	AkSk        AuthMode = "AKSK"
	DerivedAkSk AuthMode = "DerivedAkSk"
	XAuthToken  AuthMode = "token"
	Agency      AuthMode = "agency"
	EcsAgency   AuthMode = "ecsAgency"
	Sso         AuthMode = "SSO"
)

type InputParam struct {
	Value           string         // 用户入参的参数值
	IsCustom        bool           // 用户入参的参数值是否使用custom
	IsEncrypt       bool           // 用户入参的custom参数值是否加密
	HasParsed       bool           // 标识此用户入参的参数值是否已经解析了
	ParamPosition   string         // 标识此参数的位置:系统参数(sys),Api参数(api),或(both),避免前后重复询问
	MatchedApiType  ParamMatchType // 标识此参数是完全匹配还是部分匹配
	MatchedApiParam InnerParam     // 标识此参数匹配到的api参数
}

type InputParams map[string]*InputParam

type LastMatched struct {
	Total   string
	Partial string
}

type InnerParam struct {
	ParamName        string        `json:"ParamName,omitempty"`        // API参数名
	Name             []string      `json:"Name,omitempty"`             // API参数名以"."分割的切片,用于区分参数名中自带的"."
	Required         bool          `json:"Required"`                   // 是否必填
	Position         string        `json:"Position,omitempty"`         // 参数位置 head/path/query/formData/cookie/body
	ParamType        string        `json:"ParamType,omitempty"`        // 参数类型 string/integer/number/float/boolean/array/object/file
	Usage            string        `json:"Usage"`                      // 使用说明
	Default          interface{}   `json:"Default,omitempty"`          // 默认值
	EnumValue        []interface{} `json:"EnumValue,omitempty"`        // 枚举值
	MinLength        float64       `json:"MinLength,omitempty"`        // string 类型 字符串最小长度
	MaxLength        float64       `json:"MaxLength,omitempty"`        // string 类型 字符串最大长度
	MinItems         float64       `json:"MinItems,omitempty"`         // array 类型 数组成员的最小个数
	MaxItems         float64       `json:"MaxItems,omitempty"`         // array 类型 数组成员的最大个数
	Minimum          float64       `json:"Minimum,omitempty"`          // integer 类型 整型最小数值
	Maximum          float64       `json:"Maximum,omitempty"`          // integer 类型 整型最大数值
	Pattern          string        `json:"Pattern,omitempty"`          // string 类型 校验规则
	SpecType         string        `json:"SpecType,omitempty"`         // string 类型 标识当前参数是oneOf/allOf/anyOf之一
	CollectionFormat string        `json:"CollectionFormat,omitempty"` // 2.0数组类型的格式
	Style            string        `json:"Style,omitempty"`            // 3.0数组类型的格式
	Format           string        `json:"Format,omitempty"`           // 参数的特殊格式
	Explode          bool          `json:"Explode,omitempty"`          // 3.0数组的每个值是否生成单独的参数
	IsPlaceholder    bool          `json:"IsPlaceholder,omitempty"`    // 参数可能未命名,此处保留参数的引用对象的名称,在参数名称为空时,将其作为参数名
	LastMatched      LastMatched   `json:"-"`                          // 获取与当前入参关联的API参数:“完全匹配”优先,多个“部分匹配”的情况下,取第一个;匹配成功后将当前入参赋值给API的LastMatched,用于自动补全逻辑
}

type ParamMatchType int

const (
	NotMatched ParamMatchType = iota // 将未match的状态放在最上面，作为初始值
	TotalMatched
	PartialMatched
)
