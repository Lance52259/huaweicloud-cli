package config

const (
    Separator      = "."
    ParamPrefix    = "--"
    ParamOnePrefix = "-"
    ParamArray     = "[N]"
    ParamObject    = "{*}"
    configFile     = "config.json"
    DefaultProfile = "default"
    SpaceStr       = "  "
    OneSpaceStr    = " "
    NullString     = ""
    AccessKey      = "access-key"
    SecretKey      = "secret-key"
    DomainId       = "domain-id"
    Region         = "region"
    Output         = "output"
    OutputRows     = "output-rows"
    OutputCols     = "output-cols"
    OutputNum      = "output-num"
    lang           = "lang"
    XAuthToken     = "X-Auth-Token"
    SecurityToken  = "security-token"
    Mode           = "mode"

    InitOperation   = "init"
    ListOperation   = "list"
    ShowOperation   = "show"
    DeleteOperation = "delete"
    SetOperation    = "set"
    ProfileField    = "profile"

    // 配置项中的项目id 格式和ak sk等统一  cli中定义的userProjectId为参数中使用的项目ID  key
    SystemProjectId = "project-id"
    Operation       = "Operation"
    Description     = "Description"
    Params          = "Params"
    Usage           = "Usage"
    Debug           = "debug"
    Help            = "help"
    RawFormat       = "raw"
    JsonFormat      = "json"
    TableFormat     = "table"
    UserName        = "username"
    Password        = "password"
    Domain          = "domain"
    LangCn          = "cn"
    LangEn          = "en"
    On              = "on"
    Off             = "off"
    AccessKeyRegexp = "^[A-Z0-9]{20}$"
    secretKeyRegexp = "^[a-zA-Z0-9]{40}$"
    regionRegexp    = "^[a-z]{2}\\-[a-z]{4,9}\\-[a-z]{0,4}\\d$"
    projectIdRegexp = "^[a-zA-Z0-9]{32}$"
    domainIdRegexp  = "^[a-zA-Z0-9]{32}$"
    outputRegexp    = "json"
    Comma           = ","
    Colon           = ":"
    asterisk        = "*"
    Method          = "Method"

    // add for cipher key
    cipherRoot     = "root"
    cipherFile     = "cipher.json"
    cipherRootBak  = "root_bak"
    cipherFileBak  = "cipher_bak.json"
    configFileBak  = "config_bak.json"
    RootLen        = 72
    DefaultRootKey = "Do9OdQSvYhaoKWpAGax3TrlFrodJ4xMDzXcQ4u7IELIc9hokGNpg2UhXxeIUGGMOdXPRoEIg"
    expiresAt      = "expires_at"
    UpdaterDiff    = 31536000

    cloudShellKey   = "STACK"
    cloudShellValue = "cloudshell"
    Success         = "success"
    Failed          = "failed"
    No              = "n"
    Yes             = "y"
)

var IsMutual = false // 是否是无交互模式

var (
    ApiExplorerBackup    = "https://apiexplorer.alpha.cn-north-7.myhuaweicloud.cn"
    ApiExplorerDomain    = "https://self.wlcb1api.inhuawei.com/APIExplorerServer"
    DepositoryUrl        = "https://obs.cn-north-6.myhuaweicloud.com/cn-north-6-hdn-hwcloudcli/cli/"
    ServicesUrl          = ApiExplorerDomain + "/v2/products?online_cli=1"
    ApiListUrl           = ApiExplorerDomain + "/v2/apis"
    RegionListUrl        = ApiExplorerDomain + "/v4/regions"
    ApiUrl               = ApiExplorerDomain + "/v3/apis/detail"
    ReportInfoUrl        = ApiExplorerDomain + "/v1/apis/actions"
    ReportInfoUrlBack    = ApiExplorerBackup + "/v1/apis/actions"
    DevStarDomain        = "https://self.wlcb1api.inhuawei.com"
    DevStarUrl           = DevStarDomain + "/DevStarServer"
    TemplateUrl          = DevStarDomain + "/template"
    SupportUrl           = "https://support.huaweicloud.com/devg-hcli/hcli_01.html"
    CurrentProfile       = Profile{}
    Language             = LangCn
    IsGlobalService      = false
    ConfigureCmd         = []string{InitOperation, SetOperation, ListOperation, ShowOperation, DeleteOperation}
    configureInitParam   = []string{AccessKey, SecretKey, SystemProjectId, Region, DomainId}
    configureSetParam    = []string{ProfileField, AccessKey, SecretKey, SystemProjectId, Region, Mode, SecurityToken, XAuthToken, lang, DomainId}
    configureShowParam   = []string{ProfileField, OutputRows, OutputCols, OutputNum}
    configureListParam   = []string{OutputRows, OutputCols, OutputNum}
    configureDeleteParam = []string{ProfileField}
    CompleteCmd          = []string{On, Off}
)

var (
    FileTypes = map[string]string{
        "text/asp":         ".asp",
        "video/avi":        ".avi",
        "text/css":         ".css",
        "text/csv":         ".csv",
        "image/gif":        ".gif",
        "text/html":        ".html",
        "image/jpeg":       ".jpeg",
        "application/json": ".json",
        "mp3":              ".audio/mp3",
        "image/png":        ".png",
        "text/xml":         ".xml",
        "text/yaml":        ".yaml",
        "application/zip":  ".zip",
        "application/gzip": ".gz",
    }

    ContentType = map[string]string{
        "asp":  "text/asp",
        "avi":  "video/avi",
        "css":  "text/css",
        "csv":  "text/csv",
        "gif":  "image/gif",
        "html": "text/html",
        "jpeg": "image/jpeg",
        "json": "application/json",
        "mp3":  "audio/mp3",
        "png":  "image/png",
        "xml":  "text/xml",
        "yaml": "text/yaml",
        "zip":  "application/zip",
        "gz":   "application/gzip",
    }

    ConfigureInitRegExp = map[string]string{
        // configure init时做正则校验
        AccessKey:       AccessKeyRegexp,
        SecretKey:       secretKeyRegexp,
        Region:          regionRegexp,
        SystemProjectId: projectIdRegexp,
        DomainId:        domainIdRegexp,
    }

    ConfigureOperations = map[string]func(paramMap map[string]string){
        InitOperation:   InteractiveInitConfig,
        SetOperation:    SetConfigure,
        ShowOperation:   Show,
        ListOperation:   List,
        DeleteOperation: Delete,
    }

    ConfigureOperationHelp = map[string]func(){
        InitOperation:   configureInitHelp,
        SetOperation:    configureSetHelp,
        ShowOperation:   configureShowHelp,
        ListOperation:   configureListHelp,
        DeleteOperation: configureDeleteHelp,
    }

    ConfigureParams = map[string][]string{
        InitOperation:   make([]string, 0),
        SetOperation:    configureSetParam,
        ShowOperation:   configureShowParam,
        DeleteOperation: configureDeleteParam,
        ListOperation:   configureListParam,
    }

    AKSKConfigureParamMessage = map[string]string{
        AccessKey:       "Access Key[]: ",
        SecretKey:       "Secret Key[]: ",
        SystemProjectId: "Project ID[]: ",
        Region:          "Region Name[]: ",
        DomainId:        "Domain ID[]: ",
    }
)
