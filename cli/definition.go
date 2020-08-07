package cli

import (
    "hwcloudcli/config"
    "hwcloudcli/devstar"
    "hwcloudcli/meta"
)

const (
    OBS_SERVER   = "obs"
    IAM_SERVER   = "iam"
    CDN_SERVER   = "cdn"
    REGION_ODINL = "br-iaas-odin1"
    CN_NORTH_SIX = "cn-north-6"
    // 参数项目id  配置中的项目id 用project-id 在config包中定义
    PROJECT_ID              = "project_id"
    X_AUTH_TOKEN            = "x-auth-token"
    AUTHORIZATION           = "authorization"
    DATE                    = "date"
    CONTENT_TYPE            = "content-type"
    TAG_HTTPS               = "https"
    typeStr                 = "type"
    REQUIRED                = "required"
    inStr                   = "in"
    GET_TOKEN_API_NAME      = "KeystoneCreateUserTokenByPassword"
    EXCHANGE_TOKEN_API_NAME = "KeystoneCreateScopedToken"

    MAX_WAIT_LOOP = 60 /* 5 * 60,  300 seconds, almost 5 minutes */

    RECORD_COUNT   = 50
    FLOAT_COUNT    = 64
    MAX_PARAMA_NUM = 100
    Bash           = "bash"
    Hcloud         = "hcloud"
    COLON          = ":"

    equalSign     = "="
    addSign       = "&"
    AITE          = "@"
    yes           = "-y"
    clear         = "--clear"
    MEETING       = "Meeting"
    regionHelpStr = "--region\n    required    string    "
    minLength     = "minLength"
    maxLength     = "maxLength"
    pattern       = "pattern"
    minItems      = "minItems"
    maxItems      = "maxItems"
    maximum       = "maximum"
    minimum       = "minimum"
)

type CmdType string

const (
    SYSTEM  CmdType = "SYSTEM"
    SERVICE CmdType = "SERVICE"
)

type ActionType string

const (
    VIEW  ActionType = "view"
    DEBUG ActionType = "debug"
)

type ParamPosition string

const (
    PATH      ParamPosition = "path"
    QUERY     ParamPosition = "query"
    BODY      ParamPosition = "body"
    HEADER    ParamPosition = "header"
    OPTION    ParamPosition = "option"
    FORM_DATA ParamPosition = "formData"
    OTHER     ParamPosition = "OTHER"
)

type ParamType string

const (
    STRING         ParamType = "string"
    INTEGER        ParamType = "integer"
    NUMBER         ParamType = "number"
    FLOAT          ParamType = "float"
    BOOLEAN        ParamType = "boolean"
    ARRAY          ParamType = "array"
    ARRAY_STRING   ParamType = "array<string>"
    ARRAY_INTERGER ParamType = "array<integer>"
    ARRAY_OBJECT   ParamType = "array<object>"
    ARRAY_NUMBER   ParamType = "array<number>"
    ARRAY_FLOAT    ParamType = "array<float>"
    OBJECT         ParamType = "object"
    FILE           ParamType = "file"
)

var OptionsLib = []string{
    config.REGION,
    config.PROJECT_ID,
    config.DEBUG,
    config.OUTPUT_COLS,
    config.OUTPUT_ROWS,
    config.OUTPUT_NUM,
    config.PROFILE,
    config.HELP,
    config.MODE,
    config.JSON_INPUT,
}

var UserAuthentication = []string{
    USERNAME,
    PASSWORD,
    DOMAIN_NAME,
}

var AkskAuthentication = []string{
    config.ACCESS_KEY,
    config.SECRET_KEY,
}

var (
    ParamsLib            = make([]meta.InnerParam, MAX_PARAMA_NUM)
    ResultMap            = make(map[string]interface{})
    hiddenParams         = []string{X_AUTH_TOKEN, AUTHORIZATION, DATE, CONTENT_TYPE}
    denyAkSkHiddenParams = []string{X_AUTH_TOKEN, DATE, CONTENT_TYPE}
    denyAkSkService      = []string{MEETING}
    NormalGlobalService  = []string{CDN_SERVER}
    SpecialGlobalService = []string{IAM_SERVER}
    InnerRequestFlag     = false

    CommandMap = map[string]func(singleCmd []string){
        VERSION: config.ShowVersion,
        UPDATE:  checkUpgrade,
        HISTORY: GetHistoryCommand,
        META:    operatorMeta,
    }

    numberType = []string{"integer", "number", "float"}

    arrayParamType = map[string]string{
        string(STRING):  string(ARRAY_STRING),
        string(INTEGER): string(ARRAY_INTERGER),
        string(OBJECT):  string(ARRAY_OBJECT),
        string(NUMBER):  string(ARRAY_NUMBER),
        string(FLOAT):   string(ARRAY_FLOAT),
    }

    parseParamKeyAndValue = map[string]func(upItem map[string]interface{}, index int, paramKey, paramValue string, innerParam meta.InnerParam) error{
        string(STRING):         parseStringAndFile,
        string(FILE):           parseStringAndFile,
        string(INTEGER):        parseInteger,
        string(NUMBER):         parseNumberAndFloat,
        string(FLOAT):          parseNumberAndFloat,
        string(BOOLEAN):        parseBoolean,
        string(ARRAY):          parseArrayLike,
        string(ARRAY_STRING):   parseArrayLike,
        string(ARRAY_INTERGER): parseArrayLike,
        string(ARRAY_OBJECT):   parseArrayLike,
        string(ARRAY_NUMBER):   parseArrayLike,
        string(ARRAY_FLOAT):    parseArrayLike,
    }
)

const (
    TAG_PATHS                = "paths"
    TAG_CONSUMES             = "consumes"
    TAG_GROUPID              = "group_id"
    TAG_ENUM                 = "enum"
    TAG_BASE_PATH            = "base_path"
    TAG_HOST                 = "host"
    TAG_X_APIEXPLORER_AUTH   = "x-apiexplorer-auth"
    TAG_PARAMETERS           = "parameters"
    TAG_REQUESTBODY          = "requestBody"
    TAG_CONTENT              = "content"
    TAG_APPLICATION_JSON     = "application/json"
    TAG_SCHEMA               = "schema"
    TAG_REF                  = "$ref"
    TAG_PROPERTIES           = "properties"
    TAG_ADDITIONALPROPERTIES = "additionalProperties"
    TAG_ITEMS                = "items"
    TAG_IN                   = "in"
    TAG_BODY                 = "body"
    TAG_DESCRIPTION          = "description"
    TAG_TYPE                 = "type"
    TAG_OBJECT               = "object"
    TAG_REQUIRED             = "required"
    TAG_ONEOF                = "oneOf"
    TAG_ALLOF                = "allOf"
    TAG_NAME                 = "name"
    REF_PREFIX               = "#/"
    REF_SEPARATOR            = "/"
    REF_SEPARATOR_DUP        = "\""
)

const (
    METHOD_GET     = "GET"
    METHOD_POST    = "POST"
    METHOD_PUT     = "PUT"
    METHOD_PATCH   = "PATCH"
    METHOD_DELETE  = "DELETE"
    METHOD_HEAD    = "HEAD"
    METHOD_OPTIONS = "OPTIONS"
    METHOD_TRACE   = "TRACE"
)

const (
    CONFIGURE    = "configure"
    UPDATE       = "update"
    META         = "meta"
    VERSION      = "version"
    HISTORY      = "history"
    AUTOCOMPLETE = "auto-complete"
    INITIALIZR   = "initializr"
)

const (
    paramAccessKey     = "--access-key"
    paramSecretKey     = "--secret-key"
    paramRegion        = "--region"
    paramProjectId     = "--project-id"
    paramProfile       = "--profile"
    paramLang          = "--lang"
    paramXAuthToken    = "--X-Auth-Token"
    paramMode          = "--mode"
    paramSecurityToken = "--security-token"
    paramDebug         = "--debug"
    paramHelp          = "--help"
    paramJsonInput     = "--jsonInput"
    paramOutputCols    = "--output-cols"
    paramOutputRows    = "--output-rows"
)

var (
    paramCommand         = []string{paramRegion, paramProjectId, paramDebug, paramProfile, paramHelp, paramMode, paramJsonInput, paramOutputCols, paramOutputRows}
    systemCommand        = []string{CONFIGURE, UPDATE, META, VERSION, HISTORY, AUTOCOMPLETE}
    configureSetParam    = []string{paramProfile, paramAccessKey, paramSecretKey, paramProjectId, paramRegion, paramMode, paramSecurityToken, paramXAuthToken, paramLang}
    configureShowParam   = []string{paramProfile, paramOutputCols, paramOutputRows}
    configureListParam   = []string{paramOutputCols, paramOutputRows}
    configureDeleteParam = []string{paramProfile}
    autoCompleteParam    = []string{config.ON, config.OFF}
)

var confParameters = map[string][]string{
    config.SET:    configureSetParam,
    config.LIST:   configureListParam,
    config.SHOW:   configureShowParam,
    config.DELETE: configureDeleteParam,
}

var systemOperations = map[string][]string{
    CONFIGURE:    config.ConfigureCmd,
    META:         meta.MetaOption,
    AUTOCOMPLETE: autoCompleteParam,
}

var CmdOperations = map[string]func(param []string){
    INITIALIZR:   devstar.ProcessInitializrCommand,
    VERSION:      processSingleSystemCommand,
    UPDATE:       processSingleSystemCommand,
    HISTORY:      processSingleSystemCommand,
    META:         processSingleSystemCommand,
    CONFIGURE:    processMultiLevelSystemCommand,
    AUTOCOMPLETE: processMultiLevelSystemCommand,
}
