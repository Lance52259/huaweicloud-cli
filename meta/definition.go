// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package meta

import (
    "github.com/c-bata/go-prompt"
)

type CLIRequest struct {
    Scheme           string      `yaml:"scheme"` // 传输协议 HTTP HTTPS
    Path             string      `yaml:"path"`   // api 资源路径
    Method           string      `yaml:"method"` // 请求方法
    Query            string      `yaml:"query"`  // 查询参数
    Body             interface{} `yaml:"body"`   // body 体
    XApiExplorerAuth bool        `yaml:"x-apiexplorer-auth"`
    Host             string // api 的终端节点 主机
    AuthMode         AuthMode
    Headers          UserParams
    Cookie           UserParams
    ContentType      string                 // 内容格式 默认application/json
    BodyMap          map[string]interface{} // body体的json map 格式
}

type WaitDefinition struct {
    Scheme string   `yaml:"scheme"` // 传输协议 HTTP HTTPS
    Path   string   `yaml:"path"`   // api 资源路径
    Method string   `yaml:"method"` // 请求方法
    Status []string `yaml:"status"` // 需要等待的状态
}

type InnerParam struct {
    ParamName        string        `yaml:"paramName"`        // 内部参数名
    Required         bool          `yaml:"required"`         // 是否必须
    Position         string        `yaml:"position"`         // 参数位置 head, path, query, body
    ParamType        string        `yaml:"paramType"`        // 参数类型 string integer boolean array object
    Default          interface{}   `yaml:"default"`          // 默认值
    EnumValue        []interface{} `yaml:"enumValue"`        // 枚举值
    MinLength        float64       `yaml:"minLength"`        // string 类型 字符串最小长度
    MaxLength        float64       `yaml:"maxLength"`        // string 类型 字符串最大长度
    MinItems         float64       `yaml:"minItems"`         // array 类型 数组成员的最小个数
    MaxItems         float64       `yaml:"maxItems"`         // array 类型 数组成员的最大个数
    Minimum          float64       `yaml:"minimum"`          // integer 类型 整型最小数值
    Maximum          float64       `yaml:"maximum"`          // integer 类型 整型最大数值
    Usage            string        `yaml:"usage"`            // 使用说明
    Pattern          string        `yaml:"pattern"`          // string 类型 校验规则
    SpecType         string        `yaml:"specType"`         // string 类型 标识当前参数是oneOf，allOf，anyOf中的一种
    CollectionFormat string        `yaml:"collectionFormat"` // 2.0数组类型的格式
    Style            string        `yaml:"style"`            // 3.0数组类型的格式
    Format           string        `yaml:"format"`           // 参数的特殊格式
    Explode          bool          `yaml:"explode"`          // 3.0数组的每个值是否生成单独的参数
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
    Params      []InnerParam    `yaml:"params"`
    Description string          `yaml:"description"`
    Request     CLIRequest      `yaml:"request"`
    Wait        *WaitDefinition `yaml:"wait"`
    GroupId     string          `yaml:"groupId"`
    UpdateTime  int64           `yaml:"updateTime"`
    Version     string          `yaml:"version"`
    CLIVersion  string          `yaml:"cliVersion"`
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
    ApiList    map[string]OperationDefinition `json:"apiList,omitempty"`
}

type VersionList struct {
    UpdateTime  int64    `json:"updateTime"`
    IsMultiple  bool     `json:"isMultiple"`
    VersionList []string `json:"versionList,omitempty"`
}

type OperationDefinition struct {
    Name     string
    Versions []string
    Suggests map[string]string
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
    LogPath                       = ""
    MetadataPath                  = ""
    TemplatePath                  = ""
    EnvType                       = "beta"
    HelpInfoListExpireTime  int64 = 60
    TemplateExpireTime      int64 = 60
    OperationListExpireTime int64 = 60
    EndpointExpireTime      int64 = 60
    VersionExpireTime       int64 = 60
)

const (
    ServiceListFile         = "services.json"
    ServiceListCnFile       = "services_cn.json"
    ServiceListEnFile       = "services_en.json"
    ServiceListOriginCnFile = "services_origin_cn.json"
    ServiceListOriginEnFile = "services_origin_en.json"
    TimeRecordFile          = "timeRecord.json"
    VersionsCnFile          = "versions_cn.json"
    VersionsEnFile          = "versions_en.json"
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
    OnlineMetaRepo          = "metaRepo"
    OfflineMetaRepo         = "metaOrigin"
    TemplateMeta            = "template"
    BetaEnvironment         = "beta"
    YamlSuffix              = ".yaml"
    JsonSuffix              = ".json"
    BckSuffix               = ".bck"
    ApiTypeParam            = "api"
    SystemTypeParam         = "sys"
    SysAndApiTypeParam      = "both"
    CommonFormat            = "common"
    PasswordFormat          = "password"
)

type AuthMode string

const (
    AkSk       AuthMode = "AKSK"
    XAuthToken AuthMode = "token"
    ObsAkSk    AuthMode = "obsAKSK"
    Agency     AuthMode = "agency"
    EcsAgency  AuthMode = "ecsAgency"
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
        VersionCacheType:   VersionExpireTime,
    }

    apiNeedClearFileList     = []string{ApiListFile, ApiListCnFile, ApiListEnFile, EndpointFile, EndpointsCnFile, EndpointsEnFile, VersionsCnFile, VersionsEnFile}
    serviceNeedClearFileList = []string{ServiceListFile, ServiceListCnFile, ServiceListEnFile}
)
