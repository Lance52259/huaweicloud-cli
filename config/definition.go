package config

const (
    Separator              = "."
    ParamPrefix            = "--"
    configFile             = "config.json"
    DefaultProfile         = "default"
    SpaceStr               = "  "
    NullString             = ""
    ACCESS_KEY             = "access-key"
    SECRET_KEY             = "secret-key"
    REGION                 = "region"
    OUTPUT                 = "output"
    X_AUTH_TOKEN           = "X-Auth-Token"
    X_SUBJECT_TOKEN        = "X-Subject-Token"
    MODE                   = "mode"
    INIT                   = "init"
    LIST                   = "list"
    SHOW                   = "show"
    DELETE                 = "delete"
    SET                    = "set"
    PROFILE                = "profile"
    //配置项中的项目id 格式和ak sk等统一  cli中定义的PROJECT_ID为参数中使用的项目ID  key
    PROJECT_ID             = "project-id"
    CONFIGURATION_NOT_EXIT = "Configuration not exist, please use configure init to init configuration first"
    OPERATION              = "Operation"
    DESCRIPTION            = "Description"
    PARAMS                 = "Params"
    SECURITY_TOKEN         = "security-token"
    DEBUG                  = "debug"
    HELP                   = "help"
    JSON_INPUT             = "jsonInput"
)

var (
    DepositoryUrl        = "https://obs.cn-north-6.myhuaweicloud.com/cn-north-6-hdn-hwcloudcli/cli/"
    ApiExporlerDomain    = "https://apiexplorer.developer.huaweicloud.com"
    ServicesUrl          = ApiExporlerDomain + "/v1/product"
    ApiListUrl           = ApiExporlerDomain + "/v1/apis"
    EndPointsUrl         = ApiExporlerDomain + "/v1/endpoint"
    ApiUrl               = ApiExporlerDomain + "/v2/api"
    SupportUrl           = "https://support.huaweicloud.com/cli/"
    CurrentProfile       = Profile{}
    ConfigureCmd         = []string{INIT, SET, LIST, SHOW, DELETE}
    configureInitParam   = []string{ACCESS_KEY, SECRET_KEY, PROJECT_ID, REGION, OUTPUT}
    configureSetParam    = []string{PROFILE, ACCESS_KEY, SECRET_KEY, PROJECT_ID, REGION, OUTPUT, MODE, SECURITY_TOKEN, X_AUTH_TOKEN}
    configureShowParam   = []string{PROFILE, OUTPUT}
    configureListParam   = []string{OUTPUT}
    configureDeleteParam = []string{PROFILE}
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
)
