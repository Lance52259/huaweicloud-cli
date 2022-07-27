// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package meta

import (
    "github.com/c-bata/go-prompt"
)

type CLIRequest struct {
    Scheme           string                                             // 传输协议 HTTP HTTPS
    Path             string                                             // api 资源路径
    Method           string                                             // 请求方法
    Query            string                                             // 查询参数
    Body             interface{}                                        // body 体
    XApiExplorerAuth bool                                               // 标志当前API是否使用IAM+APIG方式认证
    ContentType      string                                             // 内容格式 默认application/json
    Host             string                 `json:"Host,omitempty"`     // api 的终端节点 主机
    Endpoint         string                 `json:"Host,omitempty"`     // 自定义请求的URL
    AuthMode         AuthMode               `json:"AuthMode,omitempty"` // 请求时的认证模式
    Headers          UserParams             `json:"Headers,omitempty"`  // 请求头参数
    Cookie           UserParams             `json:"Cookie,omitempty"`   // 请求的cookie位置参数
    BodyMap          map[string]interface{} `json:"BodyMap,omitempty"`  // body体的json map 格式
}

type WaitDefinition struct {
    Scheme string   // 传输协议 HTTP HTTPS
    Path   string   // api 资源路径
    Method string   // 请求方法
    Status []string // 需要等待的状态
}

type InnerParam struct {
    ParamName        string                                            // 内部参数名
    Required         bool                                              // 是否必须
    Position         string                                            // 参数位置 head, path, query, body
    ParamType        string                                            // 参数类型 string integer boolean array object
    Usage            string                                            // 使用说明
    Default          interface{}   `json:"Default,omitempty"`          // 默认值
    EnumValue        []interface{} `json:"EnumValue,omitempty"`        // 枚举值
    MinLength        float64       `json:"MinLength,omitempty"`        // string 类型 字符串最小长度
    MaxLength        float64       `json:"MaxLength,omitempty"`        // string 类型 字符串最大长度
    MinItems         float64       `json:"MinItems,omitempty"`         // array 类型 数组成员的最小个数
    MaxItems         float64       `json:"MaxItems,omitempty"`         // array 类型 数组成员的最大个数
    Minimum          float64       `json:"Minimum,omitempty"`          // integer 类型 整型最小数值
    Maximum          float64       `json:"Maximum,omitempty"`          // integer 类型 整型最大数值
    Pattern          string        `json:"Pattern,omitempty"`          // string 类型 校验规则
    SpecType         string        `json:"SpecType,omitempty"`         // string 类型 标识当前参数是oneOf，allOf，anyOf中的一种
    CollectionFormat string        `json:"CollectionFormat,omitempty"` // 2.0数组类型的格式
    Style            string        `json:"Style,omitempty"`            // 3.0数组类型的格式
    Format           string        `json:"Format,omitempty"`           // 参数的特殊格式
    Explode          bool          `json:"Explode,omitempty"`          // 3.0数组的每个值是否生成单独的参数
}

type UserParams map[string]*UserParamValue

type UserParamValue struct {
    Value     string // 用户入参的参数值
    IsCustom  bool   // 用户入参的参数值是否使用custom
    IsEncrypt bool   // 用户入参的custom参数值是否加密
    IntValue  int    // 用户入参的参数值转为数字
    HasParsed bool   // 标识此用户入参的参数值是否已经解析了
    ParamType string // 标识此参数是系统参数（sys），Api参数（api），或（both），避免前后重复询问
}

type ApiDefinition struct {
    Params      []InnerParam
    Description string
    Request     CLIRequest
    GroupId     string
    UpdateTime  int64
    CLIVersion  string
    Version     string          `json:"Version,omitempty"`
    Wait        *WaitDefinition `json:"Wait,omitempty"`
}

type ServiceDefinition struct {
    Service  prompt.Suggest
    Category string
    IsGlobal bool
}

type ServiceList struct {
    Description  string              `json:"description"`
    UpdateTime   int64               `json:"updateTime"`
    Items        []ServiceDefinition `json:"items,omitempty"`
    GlobalServer []string            `json:"globalServer,omitempty"`
}

type OperationList struct {
    UpdateTime int64                          `json:"updateTime"`
    IsMultiple bool                           `json:"isMultiple"`
    ApiList    map[string]OperationDefinition `json:"apiList,omitempty"`
}

type OperationDefinition struct {
    Name     string
    Versions []string
    Suggests map[string]string
}

type VersionDefinition struct {
    Count             uint16
    IsMultipleVersion bool
    Versions          []interface{}
}

type EndpointDefinition struct {
    Region   string `json:"region"`
    GroupId  string `json:"groupId"`
    Endpoint string `json:"endpoint"`
}

type EndpointList struct {
    Service    string               `json:"service"`
    GroupList  []EndpointDefinition `json:"groupInfo"`
    UpdateTime int64                `json:"updateTime"`
}

var (
    RootPath                string
    LogPath                 string
    MetadataPath            string
    TemplatePath            string
    RootsFilePath           string
    ConfigPath              string
    RootKeyPath             string
    Environment                   = BetaEnvironment
    HelpInfoListExpireTime  int64 = 60
    TemplateExpireTime      int64 = 60
    OperationListExpireTime int64 = 60
    EndpointExpireTime      int64 = 60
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
    ApiTypeParam            = "api"
    SystemTypeParam         = "sys"
    SysAndApiTypeParam      = "both"
    CommonFormat            = "common"
    PasswordFormat          = "password"
)

const (
    BetaEnvironment          = "beta"
    InternationalEnvironment = "intl"
    G42GammaEnvironment      = "g42"
)

type AuthMode string

const (
    AkSk        AuthMode = "AKSK"
    DerivedAkSk AuthMode = "DerivedAkSk"
    XAuthToken  AuthMode = "token"
    ObsAkSk     AuthMode = "obsAKSK"
    Agency      AuthMode = "agency"
    EcsAgency   AuthMode = "ecsAgency"
)

type CacheType string

const (
    ServiceCacheType   CacheType = "FC_SERVICES"
    OperationCacheType CacheType = "FC_OPERATION"
    ParamCacheType     CacheType = "FC_PARAMS"
    EndpointCacheType  CacheType = "FC_ENDPOINT"
    VersionCacheType   CacheType = "FC_VERSION"
)

var (
    cliDataExpireTime = map[CacheType]int64{
        ServiceCacheType:   HelpInfoListExpireTime,
        OperationCacheType: OperationListExpireTime,
        ParamCacheType:     TemplateExpireTime,
        EndpointCacheType:  EndpointExpireTime,
    }

    apiNeedClearFileList     = []string{ApiListFile, ApiListCnFile, ApiListEnFile, EndpointFile, EndpointsCnFile, EndpointsEnFile}
    serviceNeedClearFileList = []string{ServiceListFile, ServiceListCnFile, ServiceListEnFile}
)
