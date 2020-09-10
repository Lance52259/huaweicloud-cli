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

//wait 字段成员
type WaitDefinition struct {
    Scheme string   `yaml:"scheme"` // 传输协议 HTTP HTTPS
    Path   string   `yaml:"path"`   // api 资源路径
    Method string   `yaml:"method"` // 请求方法
    Status []string `yaml:"status"` // 需要等待的状态
}

type InnerParam struct {
    ParamName string        `yaml:"paramName"` // 内部参数名
    Alias     string        `yaml:"alias"`     // 别名, cli输入使用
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

// service cache
type ServiceList struct {
    Description  string              `json:"description"`
    UpdateTime   int64               `json:"updateTime"`
    IsMultiple   bool                `json:"isMultiple,omitempty"`
    Items        []string            `json:"items,omitempty"`
    ApiList      map[string][]string `json:"apiList,omitempty"`
    GlobalServer []string            `json:"globalServer,omitempty"`
}

// operation cache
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
    MetadataPath                  = ""
    TemplatePath                  = ""
    CustomPath                    = ""
    MetaDataName                  = "metaRepo"
    TemplateMeta                  = "template"
    CustomMeta                    = "custom"
    RegionList                    = "region_list"
    EnvType                       = "beta"
    HelpInfoListExpireTime  int64 = 0
    TemplateExpireTime      int64 = 0
    RegionListExpireTime    int64 = 0
    OperationListExpireTime int64 = 0
    Language                      = "cn"
)

// hcloud meta --clear
// hcloud meta --help
var MetaOption = []string{
    "--clear",
    "--help",
}

var MetaOptionDesc = []string{
    "clear local meta cache",
    "show `hcloud meta` help info",
}

const (
    GlobalRegion      = "cn-north-1" /* support global endpoint */
    MetaCommandDesc   = "clear local meta cache"
    ServiceListFile   = "services.json"
    ReportMessageFile = "report.json"
    ApiListFile       = "apis.json"
    EndpointFile      = "endpoint.json"
    RegionListFile    = "regionlist"
    MaxRegionNum      = 50 /* max region num  is 11 now */
)

type AuthMode string

const (
    AkSk          AuthMode = "AKSK"
    XAuthToken    AuthMode = "token"
    ObAkSk        AuthMode = "OBS_AKSK"
    SecurityToken AuthMode = "SecurityToken"
)

var (
    cliDataType = map[CacheType]CliData{
        ServiceCacheType:   &ServiceList{},
        OperationCacheType: &OperationList{},
        ParamCacheType:     &ApiDefinition{},
        RegionCacheType:    &ApiRegionList{},
    }

    cliDataExpireTime = map[CacheType]int64{
        ServiceCacheType:   HelpInfoListExpireTime,
        OperationCacheType: OperationListExpireTime,
        ParamCacheType:     TemplateExpireTime,
        RegionCacheType:    RegionListExpireTime,
    }
)
