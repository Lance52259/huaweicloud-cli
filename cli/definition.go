package cli

import (
    "hwcloudcli/config"
    "hwcloudcli/devstar"
    "hwcloudcli/meta"
)

const (
    // 服务名称
    obsServer        = "obs"
    iamServer        = "iam"
    cdnServer        = "cdn"
    meetingServer    = "Meeting"
    projectManServer = "ProjectMan"

    // 接口名称
    getTokenByPassword    = "KeystoneCreateUserTokenByPassword"
    exchangeToken         = "KeystoneCreateScopedToken"
    currentUserInfo       = "currentUserInfo"
    keystoneValidateToken = "KeystoneValidateToken"

    // 参数项目id  配置中的项目id systemProjectId 在config包中定义
    userProjectId  = "project_id"
    userXAuthToken = "X-Auth-Token"
    authorization  = "authorization"
    date           = "date"
    contentTypeKey = "content-type"
    tagHttps       = "https"
    typeStr        = "type"
    inStr          = "in"

    maxWaitLoop = 60 /* 5 * 60,  300 seconds, almost 5 minutes */
    recordCount = 50
    floatCount  = 64
    maxParamNum = 100

    Bash                  = "bash"
    hCloud                = "hcloud"
    equalSign             = "="
    addSign               = "&"
    atSign                = "@"
    yes                   = "-y"
    clear                 = "--clear"
    regionHelpStr         = "--cli-region\n    required    string    "
    minLength             = "minLength"
    maxLength             = "maxLength"
    pattern               = "pattern"
    minItems              = "minItems"
    maxItems              = "maxItems"
    maximum               = "maximum"
    minimum               = "minimum"
    paramPositionPath     = "path"
    paramPositionQuery    = "query"
    paramPositionBody     = "body"
    paramPositionFormData = "formData"
    paramPositionHeader   = "header"
)

type CmdType string

const (
    system  CmdType = "SYSTEM"
    service CmdType = "SERVICE"
)

type ActionType string

const (
    view     ActionType = "view"
    debug    ActionType = "debug"
    overview ActionType = "overview"
)

type ParamPosition string

const (
    path     ParamPosition = "path"
    query    ParamPosition = "query"
    body     ParamPosition = "body"
    header   ParamPosition = "header"
    option   ParamPosition = "option"
    formData ParamPosition = "formData"
)

type ParamType string

const (
    stringType       ParamType = "string"
    integerType      ParamType = "integer"
    numberType       ParamType = "number"
    floatType        ParamType = "float"
    booleanType      ParamType = "boolean"
    arrayType        ParamType = "array"
    arrayStringType  ParamType = "array<string>"
    arrayIntegerType ParamType = "array<integer>"
    arrayObjectType  ParamType = "array<object>"
    arrayNumberType  ParamType = "array<number>"
    arrayFloatType   ParamType = "array<float>"
    objectType       ParamType = "object"
    fileParamType    ParamType = "file"
)

var OptionsLib = []string{
    config.Help,
    config.Debug,
    config.Region,
    config.AccessKey,
    config.SecretKey,
    config.UserName,
    config.Password,
    config.Domain,
    config.DomainId,
    config.SystemProjectId,
    config.ProfileField,
    config.Mode,
    config.JsonInput,
    config.OutputCols,
    config.OutputRows,
    config.OutputNum,
}

var UserAuthentication = []string{
    config.UserName,
    config.Password,
    config.Domain,
}

var AkSkAuthentication = []string{
    config.AccessKey,
    config.SecretKey,
}

var (
    ParamsLib            = make([]meta.InnerParam, maxParamNum)
    ResultMap            = make(map[string]interface{})
    hiddenParams         = []string{userXAuthToken, authorization, date, contentTypeKey}
    denyAkSkHiddenParams = []string{userXAuthToken, date, contentTypeKey}
    denyAkSkService      = []string{meetingServer}
    NormalGlobalService  = []string{cdnServer}
    SpecialGlobalService = []string{iamServer}
    InnerRequestFlag     = false

    CommandMap = map[string]func(singleCmd []string){
        versionOperate: config.ShowVersion,
        updateOperate:  checkUpgrade,
        historyOperate: GetHistoryCommand,
        metaOperate:    operatorMeta,
    }

    numberTypeList = []string{string(integerType), string(numberType), string(floatType)}

    arrayParamType = map[string]string{
        string(stringType):  string(arrayStringType),
        string(integerType): string(arrayIntegerType),
        string(objectType):  string(arrayObjectType),
        string(numberType):  string(arrayNumberType),
        string(floatType):   string(arrayFloatType),
    }

    parseParamKeyAndValue = map[string]func(upItem map[string]interface{}, index int, paramKey, paramValue string, innerParam meta.InnerParam) error{
        string(stringType):       parseStringAndFile,
        string(fileParamType):    parseStringAndFile,
        string(integerType):      parseInteger,
        string(numberType):       parseNumberAndFloat,
        string(floatType):        parseNumberAndFloat,
        string(booleanType):      parseBoolean,
        string(arrayType):        parseArrayLike,
        string(arrayStringType):  parseArrayLike,
        string(arrayIntegerType): parseArrayLike,
        string(arrayObjectType):  parseArrayLike,
        string(arrayNumberType):  parseArrayLike,
        string(arrayFloatType):   parseArrayLike,
    }
)

const (
    tagPaths                = "paths"
    tagConsumes             = "consumes"
    tagGroupId              = "group_id"
    tagEnum                 = "enum"
    tagBasePath             = "base_path"
    tagHost                 = "host"
    tagXApiExplorerAuth     = "x-apiexplorer-auth"
    tagParameters           = "parameters"
    tagRequestBody          = "requestBody"
    tagContent              = "content"
    tagApplicationJson      = "application/json"
    tagSchema               = "schema"
    tagRef                  = "$ref"
    tagProperties           = "properties"
    tagAdditionalProperties = "additionalProperties"
    tagItems                = "items"
    tagIn                   = "in"
    tagBody                 = "body"
    tagDescription          = "description"
    tagType                 = "type"
    tagObject               = "object"
    tagRequired             = "required"
    tagOneOf                = "oneOf"
    tagAllOf                = "allOf"
    tagName                 = "name"
    refPrefix               = "#/"
    refSeparator            = "/"
    quoteSeparator          = "\""
    oneQuoteSeparator       = "'"
)

const (
    getMethod     = "GET"
    postMethod    = "POST"
    putMethod     = "PUT"
    patchMethod   = "PATCH"
    deleteMethod  = "DELETE"
    headMethod    = "HEAD"
    optionsMethod = "OPTIONS"
    traceMethod   = "TRACE"
)

const (
    configureOperate    = "configure"
    updateOperate       = "update"
    metaOperate         = "meta"
    versionOperate      = "version"
    historyOperate      = "history"
    autoCompleteOperate = "auto-complete"
    initializeOperate   = "initializr"
)

const (
    paramAccessKey     = "--cli-access-key"
    paramSecretKey     = "--cli-secret-key"
    paramRegion        = "--cli-region"
    paramProjectId     = "--cli-project-id"
    paramProfile       = "--cli-profile"
    paramLang          = "--cli-lang"
    paramXAuthToken    = "--cli-x-auth-token"
    paramMode          = "--cli-mode"
    paramSecurityToken = "--cli-security-token"
    paramJsonInput     = "--cli-jsonInput"
    paramOutputCols    = "--cli-output-cols"
    paramOutputRows    = "--cli-output-rows"
    paramOutputNum     = "--cli-output-num"
    paramUserName      = "--cli-username"
    paramPassword      = "--cli-password"
    paramDomain        = "--cli-domain"
    paramDomainId      = "--cli-domain-id"
    paramDebug         = "--debug"
    paramHelp          = "--help"
)

var (
    paramCommand           = []string{paramHelp, paramDebug, paramRegion, paramProjectId, paramProfile, paramMode, paramJsonInput, paramOutputCols, paramOutputRows, paramOutputNum, paramAccessKey, paramSecretKey, paramUserName, paramPassword, paramDomain, paramDomainId}
    AuthReservedCommand    = []string{config.AccessKey, config.SecretKey, config.DomainId, config.UserName, config.Password, config.Domain, config.XAuthToken}
    nonAuthReservedCommand = []string{config.SystemProjectId, config.ProfileField, config.Mode, config.JsonInput, config.OutputCols, config.OutputRows, config.OutputNum}
    systemCommand          = []string{configureOperate, updateOperate, metaOperate, versionOperate, historyOperate, autoCompleteOperate}
    configureSetParam      = []string{paramProfile, paramAccessKey, paramSecretKey, paramProjectId, paramRegion, paramMode, paramSecurityToken, paramXAuthToken, paramLang, paramDomainId}
    configureShowParam     = []string{paramProfile, paramOutputCols, paramOutputRows}
    configureListParam     = []string{paramOutputCols, paramOutputRows}
    configureDeleteParam   = []string{paramProfile}
    autoCompleteParam      = []string{config.On, config.Off}
    requestMethodList      = []string{getMethod, postMethod, putMethod, patchMethod, deleteMethod, headMethod, optionsMethod, traceMethod}
    jsonInputTarget        = []string{paramPositionPath, paramPositionQuery, paramPositionBody, paramPositionFormData, paramPositionHeader}
)

var confParameters = map[string][]string{
    config.SetOperation:    configureSetParam,
    config.ListOperation:   configureListParam,
    config.ShowOperation:   configureShowParam,
    config.DeleteOperation: configureDeleteParam,
}

var systemOperations = map[string][]string{
    configureOperate:    config.ConfigureCmd,
    metaOperate:         meta.MetaOption,
    autoCompleteOperate: autoCompleteParam,
}

var CmdOperations = map[string]func(param []string){
    initializeOperate:   devstar.ProcessInitializrCommand,
    versionOperate:      processSingleSystemCommand,
    updateOperate:       processSingleSystemCommand,
    historyOperate:      processSingleSystemCommand,
    metaOperate:         processSingleSystemCommand,
    configureOperate:    processMultiLevelSystemCommand,
    autoCompleteOperate: processMultiLevelSystemCommand,
}
