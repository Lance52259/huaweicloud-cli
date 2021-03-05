// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "github.com/c-bata/go-prompt"
    "hwcloudcli/config"
    "hwcloudcli/devstar"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "sync"
    "time"
)

const (
    // 服务名称
    obsServer     = "obs"
    iamServer     = "iam"
    meetingServer = "Meeting"

    // 接口名称
    getTokenByPassword = "KeystoneCreateUserTokenByPassword"
    exchangeToken      = "KeystoneCreateScopedToken"
    getProjectId       = "KeystoneListProjects"
    getDomainId        = "KeystoneListAuthDomains"

    // 参数项目id  配置中的项目id systemProjectId 在config包中定义
    userProjectId         = "project_id"
    userDomainId          = "domain_id"
    authorization         = "authorization"
    date                  = "date"
    contentTypeKey        = "content-type"
    xDomainId             = "X-Domain-Id"
    xProjectId            = "X-Project-Id"
    xLanguage             = "X-language"
    userAgentKey          = "User-Agent"
    userAgentValue        = "HCloud/%s ( %s, %s )"
    tagHttps              = "https"
    typeStr               = "type"
    inStr                 = "in"
    defaultRegionValue    = "cn-north-7"
    maxWaitLoop           = 60 // 5 * 60,  300 seconds, almost 5 minutes
    floatCount            = 64
    maxParamNum           = 100
    updateReadTimeout     = 0
    addSign               = "&"
    atSign                = "@"
    yes                   = "-y"
    clear                 = "--clear"
    regionHelpStr         = "--region <cli-region>\n    required    string    "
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
    openApiV3             = "3"
    requestHeaderCn       = "zh-cn"
    requestHeaderEn       = "en-us"
    // 用户手册链接
    supportHomeUrl      = "https://support.huaweicloud.com/productdesc-hcli/hcli_01.html"
    supportJsonInputUrl = "https://support.huaweicloud.com/usermanual-hcli/hcli_05.html#hcli_05__li166771027173912"
)

var wg sync.WaitGroup

type CmdType string

const (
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

var (
    ParamsLib            = make([]meta.InnerParam, maxParamNum)
    ResultMap            = make(map[string]interface{})
    hiddenParams         = []string{config.XAuthToken, authorization, date, contentTypeKey}
    denyAkSkHiddenParams = []string{config.XAuthToken, date, contentTypeKey}
    denyAkSkService      = []string{meetingServer}
    InnerRequestFlag     = false
    requestHeaderLang    = requestHeaderCn
    numberTypeList       = []string{string(integerType), string(numberType), string(floatType)}
    arrayParamType       = map[string]string{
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

    TimeoutMap = map[string]time.Duration{
        config.ReadTimeout:    config.DefaultReadTimeout * time.Second,
        config.ConnectTimeout: config.DefaultConnectTimeout * time.Second,
    }

    systemOperates = []string{
        configureOperate,
        metaOperate,
        autoCompleteOperate,
        logOperate,
    }

    responseBodyErrorPrefix = map[meta.CacheType]string{
        meta.ServiceCacheType:   util.MSG_SERVICE_GET_FAILED_ERROR,
        meta.OperationCacheType: util.MSG_APIS_GET_FAILED_ERROR,
        meta.ParamCacheType:     util.MSG_API_DETAILS_GET_FAILED_ERROR,
        meta.RegionCacheType:    util.MSG_GET_API_REGION_LIST_ERROR,
    }

    confParameters = map[string][]string{
        config.SetOperation:    configureSetParam,
        config.ListOperation:   configureListParam,
        config.ShowOperation:   configureShowParam,
        config.DeleteOperation: configureDeleteParam,
    }

    logParameters = map[string][]string{
        config.SetOperation: logParam,
    }

    systemOperationSuggests = map[string][]prompt.Suggest{
        configureOperate: {
            {Text: config.InitOperation, Description: util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP)},
            {Text: config.SetOperation, Description: util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIP)},
            {Text: config.ListOperation, Description: util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIP)},
            {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP)},
            {Text: config.DeleteOperation, Description: util.GetMessage(util.MSG_CONFIG_DELETE_USAGE_TIP)},
            {Text: config.TestOperation, Description: util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIP)},
        },
        autoCompleteOperate:
        {
            {Text: config.On, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_ON_USAGE_TIP)},
            {Text: config.Off, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_OFF_USAGE_TIP)},
        },
        logOperate: {
            {Text: config.SetOperation, Description: util.GetMessage(util.MSG_LOG_SET_USAGE_TIP)},
            {Text: config.ShowOperation, Description: util.GetMessage(util.MSG_LOG_SHOW_USAGE_TIP)},
        },
    }

    systemCommandSuggest = []prompt.Suggest{
        {Text: configureOperate, Description: util.GetMessage(util.MSG_CONFIG_HELP_TIP)},
        {Text: updateOperate, Description: util.GetMessage(util.MSG_UPDATE_USAGE_TIP)},
        {Text: metaOperate, Description: util.GetMessage(util.MSG_META_USAGE_TIP)},
        {Text: versionOperate, Description: util.GetMessage(util.MSG_VERSION_USAGE_TIP)},
        {Text: autoCompleteOperate, Description: util.GetMessage(util.MSG_AUTO_COMPLETE_HELP_TIP)},
        {Text: logOperate, Description: util.GetMessage(util.MSG_LOG_HELP_TIP)},
    }

    CmdOperations = map[string]func(param []string, write io.Writer){
        initializeOperate:   devstar.ProcessInitializrCommand,
        versionOperate:      config.ShowVersion,
        updateOperate:       updateCli,
        metaOperate:         operatorMeta,
        configureOperate:    doConfigureCmd,
        autoCompleteOperate: doAutoCompleteCmd,
        logOperate:          doLogCmd,
    }
)

type updateStep int

const (
    checkVersion updateStep = iota
    downloadTool
    checkSha
)

var updateErrorPrefix = map[updateStep]string{
    checkVersion: util.MSG_UPDATE_GET_NEW_VERSION_ERROR,
    downloadTool: util.MSG_UPDATE_DOWNLOAD_HCLOUD_ERROR,
    checkSha:     util.MSG_UPDATE_GET_SHA_VALUE_ERROR,
}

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
    tagMethod               = "method"
    refPrefix               = "#/"
    quoteSeparator          = "\""
    underLine               = "_"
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
    logOperate          = "log"
    updateOperate       = "update"
    metaOperate         = "meta"
    versionOperate      = "version"
    autoCompleteOperate = "auto-complete"
    initializeOperate   = "initializr"
)

const (
    paramAccessKey       = "--access-key"
    paramSecretKey       = "--secret-key"
    paramRegion          = "--region"
    paramProjectId       = "--project-id"
    paramProfile         = "--profile"
    paramLang            = "--lang"
    paramXAuthToken      = "--X-Auth-Token"
    paramMode            = "--mode"
    paramSecurityToken   = "--security-token"
    paramJsonInput       = "--jsonInput"
    paramOutputCols      = "--output-cols"
    paramOutputRows      = "--output-rows"
    paramOutputNum       = "--output-num"
    paramUserName        = "--username"
    paramPassword        = "--password"
    paramDomain          = "--domain"
    paramDomainId        = "--domain-id"
    paramConnectTimeOut  = "--connect-timeout"
    paramReadTimeOut     = "--read-timeout"
    paramHelp            = "--help"
    paramRetryCount      = "--retry-count"
    paramLevel           = "--level"
    paramMaxFileSize     = "--max-file-size"
    paramMaxFileNum      = "--max-file-num"
    paramRetentionPeriod = "--retention-period"
    ParamInteractive     = "--interactive"
)
const (
    paramRegionEqual        = "--region="
    paramRegionWithCli      = "--cli-region"
    paramRegionWithCliEqual = "--cli-region="
    promptDefaultInitLen    = 7
    promptDefaultMaxNum     = 10
)

const (
    htmlContentType = "text/html"
    xmlContentType  = "application/xml"
)

var (
    paramCommand = []string{paramHelp, util.ParamDebug, paramRegion, ParamInteractive, util.ParamDryRun, paramProjectId, paramProfile, paramMode,
        paramJsonInput, paramOutputCols, paramOutputRows, paramOutputNum, paramAccessKey, paramSecretKey, paramUserName,
        paramPassword, paramDomain, paramDomainId, paramReadTimeOut, paramConnectTimeOut, paramRetryCount}
    authReservedCommand = []string{config.AccessKey, config.SecretKey, config.DomainId, config.UserName, config.Password,
        config.Domain, config.XAuthToken, config.SystemProjectId, userProjectId}
    systemCommand     = []string{configureOperate, updateOperate, metaOperate, versionOperate, autoCompleteOperate, logOperate}
    configureSetParam = []string{paramProfile, paramMode, paramRegion, paramAccessKey, paramSecretKey, paramXAuthToken,
        paramSecurityToken, paramLang, paramProjectId, paramDomainId, paramConnectTimeOut, paramReadTimeOut, paramRetryCount}
    configureShowParam   = []string{paramProfile, paramOutputRows, paramOutputCols, paramOutputNum}
    configureListParam   = []string{paramOutputRows, paramOutputCols, paramOutputNum}
    configureDeleteParam = []string{paramProfile}
    logParam             = []string{paramLevel, paramMaxFileNum, paramMaxFileSize, paramRetentionPeriod}
    requestMethodList    = []string{getMethod, postMethod, putMethod, patchMethod, deleteMethod, headMethod, optionsMethod, traceMethod}
    authRequestHeader    = []string{config.XAuthToken, util.HeaderStsTokenObs, util.HeaderAuth}
    cliNoValueParamList  = []string{paramHelp, util.ParamDebug, yes, clear, util.ParamDryRun, ParamInteractive}
    apiNoValueParamList  = []string{paramHelp, util.ParamDebug, yes, util.ParamDryRun, ParamInteractive}
    cliSysParamWhiteList = []string{util.ParamDebug, yes, paramHelp}
    regionConflictApi    = []string{"RDS/CreateInstance/v3", "RDS/CreateInstance/1.0.0", "RDS/CreateInstance"}
    CustomizeBodyApi     = []string{"Meeting/AddToPersonalSpace/v1", "Meeting/AddToPersonalSpace", "Meeting/ShowMeetingFileList/v1", "Meeting/ShowMeetingFileList"}
    AkSkAuthentication   = []string{config.AccessKey, config.SecretKey}
    UserAuthentication   = []string{config.UserName, config.Password, config.Domain}
    timeoutParamList     = []string{config.ConnectTimeout, config.ReadTimeout, config.ConnectTimeoutWithCli,
        config.ReadTimeoutWithCli, config.ProfileField, config.ProfileFieldWithCli}
    OptionsLib = []string{config.Help, config.Debug, config.DryRun, config.Interactive, config.Region, config.AccessKey,
        config.SecretKey, config.UserName, config.Password, config.Domain, config.DomainId, config.SystemProjectId,
        config.ProfileField, config.Mode, config.JsonInput, config.OutputCols, config.OutputRows, config.OutputNum,
        config.ConnectTimeout, config.ReadTimeout, config.RetryCount}
)
