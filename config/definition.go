package config

import "hwcloudcli/util"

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
    AccessKey      = "cli-access-key"
    JsonInput      = "cli-jsonInput"
    SecretKey      = "cli-secret-key"
    DomainId       = "cli-domain-id"
    Region         = "cli-region"
    OutputRows     = "cli-output-rows"
    OutputCols     = "cli-output-cols"
    OutputNum      = "cli-output-num"
    lang           = "cli-lang"
    SecurityToken  = "cli-security-token"
    Mode           = "cli-mode"
    ProfileField   = "cli-profile"
    // 配置项中的项目id 格式和ak sk等统一  cli中定义的userProjectId为参数中使用的项目ID  key
    SystemProjectId = "cli-project-id"
    UserName        = "cli-username"
    Password        = "cli-password"
    Domain          = "cli-domain"
    XAuthToken      = "cli-x-auth-token"
    UserPassword    = "password"
    UserXAuthToken  = "X-Auth-Token"
    CLIParamSuffix  = "cli-"
    InitOperation   = "init"
    ListOperation   = "list"
    ShowOperation   = "show"
    DeleteOperation = "delete"
    SetOperation    = "set"
    // 配置项中的项目id 格式和ak sk等统一  cli中定义的userProjectId为参数中使用的项目ID  key
    Operation          = "Operation"
    Description        = "Description"
    Params             = "Params"
    Usage              = "Usage"
    AvailableOperation = "Available Operations"
    Debug              = "debug"
    Help               = "help"
    RawFormat          = "raw"
    JsonFormat         = "json"
    TableFormat        = "table"
    LangCn             = "cn"
    LangEn             = "en"
    On                 = "on"
    Off                = "off"
    AccessKeyRegexp    = "^[A-Z0-9]{20}$"
    secretKeyRegexp    = "^[a-zA-Z0-9]{40}$"
    regionRegexp       = "^[a-z]{2}\\-[a-z]{4,9}\\-[a-z]{0,4}\\d$"
    projectIdRegexp    = "^[a-zA-Z0-9]{32}$"
    domainIdRegexp     = "^[a-zA-Z0-9]{32}$"
    Comma              = ","
    Colon              = ":"
    asterisk           = "*"
    Method             = "Method"
    trademark          = "HCloud (Huawei Cloud CLI) Version %s Copyright(C) 2020 www.huaweicloud.com"
    // add for cipher key
    cipherRoot      = "root"
    cipherFile      = "cipher.json"
    cipherRootBak   = "root_bak"
    cipherFileBak   = "cipher_bak.json"
    configFileBak   = "config_bak.json"
    RootLen         = 72
    cipherPathLen   = 8
    DefaultRootKey  = "Do9OdQSvYhaoKWpAGax3TrlFrodJ4xMDzXcQ4u7IELIc9hokGNpg2UhXxeIUGGMOdXPRoEIg"
    expiresAt       = "expires_at"
    UpdaterDiff     = 31536000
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
    ServicesUrlBackup    = ApiExplorerBackup + "/v2/products?online_cli=1"
    ApiListUrl           = ApiExplorerDomain + "/v2/apis"
    ApiListUrlBackup     = ApiExplorerBackup + "/v2/apis"
    RegionListUrl        = ApiExplorerDomain + "/v4/regions"
    RegionListUrlBackup  = ApiExplorerBackup + "/v4/regions"
    ApiUrl               = ApiExplorerDomain + "/v3/apis/detail"
    ApiUrlBackup         = ApiExplorerBackup + "/v3/apis/detail"
    ReportInfoUrl        = ApiExplorerDomain + "/v2/apis/actions"
    ReportInfoUrlBack    = ApiExplorerBackup + "/v2/apis/actions"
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

    ConfigureOperationHelpMap = map[string]func(){
        InitOperation:   configureInitHelp,
        SetOperation:    configureSetHelp,
        ShowOperation:   configureShowHelp,
        ListOperation:   configureListHelp,
        DeleteOperation: configureDeleteHelp,
    }

    AutoCompleteOperationHelpMap = map[string]func(){
        On:  autoCompleteOnHelp,
        Off: autoCompleteOffHelp,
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

    paramUsage = map[string]string{
        ProfileField:    "profile name",
        AccessKey:       "access key",
        SecretKey:       "secrete key",
        SystemProjectId: "project id",
        Region:          "region id",
        Mode:            "authentication mode",
        lang:            "language[cn|en]",
    }

    ReservedParamOptions = map[string]string{
        ProfileField:    util.MSG_PROFILE_USAGE_TIP,
        Mode:            util.MSG_MODE_USAGE_TIP,
        Debug:           util.MSG_DEBUG_USAGE_TIP,
        Region:          util.MSG_REGION_USAGE_TIP,
        SystemProjectId: util.MSG_PROJECTID_USAGE_TIP,
        Help:            util.MSG_HELP_USAGE_TIP,
        JsonInput:       util.MSG_JSONINPUT_USAGE_TIP,
        OutputCols:      util.MSG_OUTPUT_COLS_USAGE_TIP,
        OutputRows:      util.MSG_OUTPUT_ROWS_USAGE_TIP,
        OutputNum:       util.MSG_OUTPUT_NUM_USAGE_TIP,
        AccessKey:       util.MSG_OUTPUT_ACCESSKEY_USAGE_TIP,
        SecretKey:       util.MSG_OUTPUT_SECRETKEY_USAGE_TIP,
        UserName:        util.MSG_OUTPUT_USERNAME_USAGE_TIP,
        Password:        util.MSG_OUTPUT_PASSWORD_USAGE_TIP,
        Domain:          util.MSG_OUTPUT_DOMAIN_USAGE_TIP,
        DomainId:        util.MSG_OUTPUT_DOMAINID_USAGE_TIP,
        lang:            util.MSG_LANG_USAGE_TIP,
        SecurityToken:   util.MSG_SECURITY_TOKEN_USAGE_TIP,
        XAuthToken:      util.MSG_X_AUTH_TOKEN_USAGE_TIP,
    }
)
