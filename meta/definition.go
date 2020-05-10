package meta

type CLIRequest struct {
        Scheme string      `yaml:"scheme"` /* 传输协议 HTTP HTTPS */
        Host   string      `yaml:"host"`   /* api 的终端节点 主机 */
        Path   string      `yaml:"path"`   /* api 资源路径 */
        Method string      `yaml:"method"` /* 请求方法 */
        Query  string      `yaml:"query"`  /* 查询参数 */
        Body   interface{} `yaml:"body"`   /* body 体 */

        AuthMode    AuthMode
        Headers     []string
        ContentType string                 /* 内容格式 默认application/json */
        Bodymap     map[string]interface{} /* body体的json map 格式 */
}

/*
  wait 字段成员
*/
type WaitDefinition struct {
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
type TablePrintInfo struct {
        TablePath string   `yaml:"tablePath"` /* 数据源 */
        Columns   []Column `yaml:"columns"`   /* 展示在表格中的属性 */
}

type OutputDefinition struct {
        PrettyJson  string          `yaml:"prettyJson"`  /* 简化json打印 */
        TableFormat *TablePrintInfo `yaml:"tableFormat"` /* 表格打印 */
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
        Usage     string        `yaml:"usage"`     /* 使用说明 */
}

type ApiDefinition struct {
        Params      []InnerParam      `yaml:"params"`
        Description string            `yaml:"description"`
        Request     CLIRequest        `yaml:"request"`
        Wait        *WaitDefinition   `yaml:"wait"`
        Output      *OutputDefinition `yaml:"output"`
        UpdateTime  int64             `yaml:"updateTime"`
}

/* service, operation cache */
type ItemList struct {
        Description string   `json:"description"`
        UpdateTime  int64    `json:"updateTime"`
        Items       []string `json:"items"`
}

var (
        RootPath                     = ""
        MetadataPath                 = ""
        TemplatePath                 = ""
        CustomPath                   = ""
        MetaDataName                 = "metaRepo"
        TemplateMeta                 = "template"
        CustomMeta                   = "custom"
        EnvType                      = "beta"
        HelpInfoListExpireTime int64 = 0
        TemplateExpireTime     int64 = 0
        EndpointExpireTime     int64 = 0
        Language                     = "cn"
)

/*
hcloud meta --clear
hcloud meta --help
*/

var MetaOption = []string{
        "--clear",
        "--help",
}

var MetaOptionDesc = []string{
        "clear local meta cache",
        "show `hcloud meta` help info",
}

const (
        GlobalRegion    = "cn-north-1" /* support global endpoint */
        MetaCommandArgc = 3
        MetaCommandDesc = "clear local meta cache"
        ServiceListFile = "services.json"
        ApiListFile     = "apis.json"
        EndpointFile    = "endpoint.json"
        MaxRegionNum    = 50 /* max region num  is 11 now */
)

type AuthMode string

const (
        AKSK           AuthMode = "AKSK"
        XAuthToken     AuthMode = "token"
        OBS_AKSK       AuthMode = "OBS_AKSK"
        SECURITY_TOKEN AuthMode = "SecurityToken"
)

type AlignMode int

const (
        ALIGN_LEFT AlignMode = iota
        ALIGN_CENTRE
        ALIGN_RIGHT
)
