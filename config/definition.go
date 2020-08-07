package config

const (
    Separator       = "."
    ParamPrefix     = "--"
    ParamOnePrefix  = "-"
    ParamArray      = "[N]"
    ParamObject     = "{*}"
    configFile      = "config.json"
    DefaultProfile  = "default"
    SpaceStr        = "  "
    NullString      = ""
    ACCESS_KEY      = "access-key"
    SECRET_KEY      = "secret-key"
    DOMAIN_ID       = "domain-id"
    REGION          = "region"
    OUTPUT          = "output"
    OUTPUT_ROWS     = "output-rows"
    OUTPUT_COLS     = "output-cols"
    OUTPUT_NUM      = "output-num"
    LANG            = "lang"
    X_AUTH_TOKEN    = "X-Auth-Token"
    X_DOMAIN_ID     = "X-Domain-Id"
    X_SUBJECT_TOKEN = "X-Subject-Token"
    MODE            = "mode"
    INIT            = "init"
    LIST            = "list"
    SHOW            = "show"
    DELETE          = "delete"
    SET             = "set"
    PROFILE         = "profile"
    // 配置项中的项目id 格式和ak sk等统一  cli中定义的PROJECT_ID为参数中使用的项目ID  key
    PROJECT_ID        = "project-id"
    OPERATION         = "Operation"
    DESCRIPTION       = "Description"
    PARAMS            = "Params"
    USAGE             = "Usage"
    SECURITY_TOKEN    = "security-token"
    DEBUG             = "debug"
    HELP              = "help"
    JSON_INPUT        = "jsonInput"
    LANG_CN           = "cn"
    LANG_EN           = "en"
    ON                = "on"
    OFF               = "off"
    ACCESS_KEY_REGEXP = "^[A-Z0-9]{20}$"
    SECRET_KEY_REGEXP = "^[a-zA-Z0-9]{40}$"
    REGION_REGEXP     = "^[a-z]{2}\\-[a-z]{4,9}\\-[a-z]{0,4}\\d$"
    PROJECT_ID_REGEXP = "^[a-zA-Z0-9]{32}$"
    DOMAIN_ID_REGEXP  = "^[a-zA-Z0-9]{32}$"
    OUTPUT_REGEXP     = "json"
    Comma             = ","
    METHOD            = "Method"

    // add for cipher key
    cipherRoot                  = "root"
    cipherFile                  = "cipher.json"
    cipherRootBak               = "root_bak"
    cipherFileBak               = "cipher_bak.json"
    configFileBak               = "config_bak.json"
    RootLen                     = 72
    DefaultRootKey              = "Do9OdQSvYhaoKWpAGax3TrlFrodJ4xMDzXcQ4u7IELIc9hokGNpg2UhXxeIUGGMOdXPRoEIg"
    expiresAt                   = "expires_at"
    UpdaterDiff                 = 31536000
    PARAM_AUTH_IDENTITY_METHODS = "--auth.identity.methods=token"
    PARAM_XAUTH_TOKEN_EQUAL     = "--auth.identity.token.id="
    PARAM_REGION_EQUAL          = "--region="
    cloudShell                  = "CLOUD_SHELL"
    Success                     = "success"
    Failed                      = "failed"
    No                          = "n"
    Yes                         = "y"
    True                        = "true"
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
    Language             = LANG_CN
    IsGlobalService      = false
    ConfigureCmd         = []string{INIT, SET, LIST, SHOW, DELETE}
    configureInitParam   = []string{ACCESS_KEY, SECRET_KEY, PROJECT_ID, REGION, DOMAIN_ID}
    configureSetParam    = []string{PROFILE, ACCESS_KEY, SECRET_KEY, PROJECT_ID, REGION, MODE, SECURITY_TOKEN, X_AUTH_TOKEN, LANG, DOMAIN_ID}
    configureShowParam   = []string{PROFILE, OUTPUT_ROWS, OUTPUT_COLS, OUTPUT_NUM}
    configureListParam   = []string{OUTPUT_ROWS, OUTPUT_COLS, OUTPUT_NUM}
    configureDeleteParam = []string{PROFILE}
    CompleteCmd          = []string{ON, OFF}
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
        ACCESS_KEY: ACCESS_KEY_REGEXP,
        SECRET_KEY: SECRET_KEY_REGEXP,
        REGION:     REGION_REGEXP,
        PROJECT_ID: PROJECT_ID_REGEXP,
        DOMAIN_ID:  DOMAIN_ID_REGEXP,
    }

    ConfigureOperations = map[string]func(paramMap map[string]string){
        INIT:   InteractiveInitConfig,
        SET:    SetConfigure,
        SHOW:   Show,
        LIST:   List,
        DELETE: Delete,
    }

    ConfigureParams = map[string][]string{
        INIT:   make([]string, 0),
        SET:    configureSetParam,
        SHOW:   configureShowParam,
        DELETE: configureDeleteParam,
        LIST:   configureListParam,
    }

    AKSKConfigureParams = map[string]func(profile Profile) string{
        ACCESS_KEY: getAndPrintAccessKey,
        SECRET_KEY: getAndPrintSecretKey,
        PROJECT_ID: getAndPrintProject,
        REGION:     getAndPrintRegion,
        OUTPUT:     getAndPrintOutput,
        DOMAIN_ID:  getAndPrintDomainId,
    }
)
