// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package meta

import "hwcloudcli/util"

type CLIRequest struct {
    Scheme           string      `yaml:"scheme"` // 传输协议 HTTP HTTPS
    Host             string      `yaml:"host"`   // api 的终端节点 主机
    Path             string      `yaml:"path"`   // api 资源路径
    Method           string      `yaml:"method"` // 请求方法
    Query            string      `yaml:"query"`  // 查询参数
    Body             interface{} `yaml:"body"`   // body 体
    XApiexplorerAuth bool        `yaml:"x-apiexplorer-auth"`
    AuthMode         AuthMode
    Headers          []string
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
    ParamName string        `yaml:"paramName"` // 内部参数名
    Required  bool          `yaml:"required"`  // 是否必须
    Position  string        `yaml:"position"`  // 参数位置 head, path, query, body
    ParamType string        `yaml:"paramType"` // 参数类型 string integer boolean array object
    Default   interface{}   `yaml:"default"`   // 默认值
    EnumValue []interface{} `yaml:"enumValue"` // 枚举值
    MinLength float64       `yaml:"minLength"` // string 类型 字符串最小长度
    MaxLength float64       `yaml:"maxLength"` // string 类型 字符串最大长度
    MinItems  float64       `yaml:"minItems"`  // array 类型 数组成员的最小个数
    MaxItems  float64       `yaml:"maxItems"`  // array 类型 数组成员的最大个数
    Minimum   float64       `yaml:"minimum"`   // integer 类型 整型最小数值
    Maximum   float64       `yaml:"maximum"`   // integer 类型 整型最大数值
    Usage     string        `yaml:"usage"`     // 使用说明
    Pattern   string        `yaml:"pattern"`   // string 类型 校验规则
    SpecType  string        `yaml:"specType"`  // string 类型 标识当前参数是oneOf，allOf中的一种
}

type ApiDefinition struct {
    Params            []InnerParam           `yaml:"params"`
    Description       string                 `yaml:"description"`
    Request           CLIRequest             `yaml:"request"`
    Wait              *WaitDefinition        `yaml:"wait"`
    Output            *util.OutputDefinition `yaml:"output"`
    GroupId           string                 `yaml:"groupId"`
    UpdateTime        int64                  `yaml:"updateTime"`
    HasProjectIdParam bool
}

type ServiceList struct {
    Description  string              `json:"description"`
    UpdateTime   int64               `json:"updateTime"`
    IsMultiple   bool                `json:"isMultiple,omitempty"`
    Items        []string            `json:"items,omitempty"`
    ApiList      map[string][]string `json:"apiList,omitempty"`
    GlobalServer []string            `json:"globalServer,omitempty"`
}

type OperationList struct {
    Description string              `json:"description"`
    UpdateTime  int64               `json:"updateTime"`
    IsMultiple  bool                `json:"isMultiple"`
    ApiList     map[string][]string `json:"apiList,omitempty"`
}

type ApiRegionList struct {
    Service    string   `json:"service"`
    ApiName    string   `json:"apiName"`
    RegionList []string `json:"regionList"`
    UpdateTime int64    `json:"updateTime"`
}

var (
    RootPath                      = ""
    LogPath                       = ""
    MetadataPath                  = ""
    TemplatePath                  = ""
    CustomPath                    = ""
    EnvType                       = "beta"
    HelpInfoListExpireTime  int64 = 60
    TemplateExpireTime      int64 = 60
    RegionListExpireTime    int64 = 60
    OperationListExpireTime int64 = 60
)

var MetaOption = []string{"--clear"}

const (
    GlobalRegion      = "cn-north-1" // support global endpoint
    ServiceListFile   = "services.json"
    ServiceListCnFile = "services_cn.json"
    ServiceListEnFile = "services_en.json"
    ReportMessageFile = "report.json"
    ApiListFile       = "apis.json"
    ApiListCnFile     = "apis_cn.json"
    ApiListEnFile     = "apis_en.json"
    EndpointFile      = "endpoint.json"
    RegionListFile    = "regionlist"
    RegionListDir     = "region_list"
    logPathName       = "log"
    MetadataName      = "metaRepo"
    TemplateMeta      = "template"
    BetaEnvironment   = "beta"
    YamlSuffix        = ".yaml"
    JsonSuffix        = ".json"
    BckSuffix         = ".bck"
)

type AuthMode string

const (
    AkSk          AuthMode = "AKSK"
    XAuthToken    AuthMode = "token"
    ObAkSk        AuthMode = "OBS_AKSK"
    SecurityToken AuthMode = "SecurityToken"
)

type CacheType string

const (
    ServiceCacheType   CacheType = "FC_SERVICES"
    OperationCacheType CacheType = "FC_OPERATION"
    ParamCacheType     CacheType = "FC_PARAMS"
    RegionCacheType    CacheType = "FC_REGION"
)

var (
    cliDataExpireTime = map[CacheType]int64{
        ServiceCacheType:   HelpInfoListExpireTime,
        OperationCacheType: OperationListExpireTime,
        ParamCacheType:     TemplateExpireTime,
        RegionCacheType:    RegionListExpireTime,
    }

    apiNeedClearFileList     = []string{ApiListFile, ApiListCnFile, ApiListEnFile, EndpointFile}
    serviceNeedClearFileList = []string{ServiceListFile, ServiceListCnFile, ServiceListEnFile}
)
