// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
    "github.com/c-bata/go-prompt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
)

const (
    // 服务名称
    obsServer     = "obs"
    iamServer     = "iam"
    meetingServer = "Meeting"
    // 接口名称
    getAccountTokenApi    = "KeystoneCreateUserTokenByPassword/v3"
    exchangeTokenApi      = "KeystoneCreateScopedToken/v3"
    getAgencyTokenApi     = "KeystoneCreateAgencyToken/v3"
    objectName            = "objectName" // Obs path 参数
    userProjectId         = "project_id" // 参数项目id  配置中的项目id systemProjectId 在config包中定义
    userDomainId          = "domain_id"
    authorization         = "authorization"
    date                  = "date"
    contentTypeKey        = "content-type"
    xDomainId             = "X-Domain-Id"
    xProjectId            = "X-Project-Id"
    tagHttps              = "https"
    typeStr               = "type"
    inStr                 = "in"
    maxWaitLoop           = 60 // 5 * 60,  300 seconds, almost 5 minutes
    floatCount            = 64
    addSign               = "&"
    atSign                = "@"
    yes                   = "-y"
    clear                 = "--clear"
    regionHelpStr         = "--cli-region\n    required\tstring\t"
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
    paramPositionCookie   = "cookie"
    openApiV3             = "3"
    itemInitIndex         = "1"
    latestVersion         = "latest/"
    MultiOperStandardLen  = 2
    ShaSuffix             = ".sha256"
    groupsStr             = "groups"
)

var (
    codelabsDownloadTemplateUrl = config.DevStarDomain + "/DevStarServer/v2/templates/{template_id}/zip/download"
    ecsAgencyAKSKUrl            string
    supportHomeUrl              string // 用户手册链接
    supportJsonInputUrl         string
    iamApiHost                  string
    defaultIamHost              string
    originRepoUrl               string
    privacyStatementUrl         string
    codelabsListCodeSamples     string
    codelabsTemplateDetailUrl   string
)

type SkipSecureVerify struct {
    isSkipSecureVerify    bool
    isHandled             bool
    skipSecureVerifyParam *meta.UserParamValue
    profileParam          *meta.UserParamValue
    cliProfileParam       *meta.UserParamValue
    command               *Command
}

var ClientSkipSecureVerify *SkipSecureVerify

type CmdType string

const (
    service CmdType = "SERVICE"
)

type ParamPosition string

const (
    path     ParamPosition = "path"
    query    ParamPosition = "query"
    body     ParamPosition = "body"
    header   ParamPosition = "header"
    option   ParamPosition = "option"
    formData ParamPosition = "formData"
    cookie   ParamPosition = "cookie"
)

type ParamType string

const (
    stringType       ParamType = "string"
    integerType      ParamType = "integer"
    numberType       ParamType = "number"
    floatType        ParamType = "float"
    booleanType      ParamType = "boolean"
    arrayType        ParamType = "array"
    arrayTempType    ParamType = "array<%v>"
    arrayStringType  ParamType = "array<string>"
    arrayBooleanType ParamType = "array<boolean>"
    arrayIntegerType ParamType = "array<integer>"
    arrayNumberType  ParamType = "array<number>"
    arrayFloatType   ParamType = "array<float>"
    objectType       ParamType = "object"
    fileParamType    ParamType = "file"
)

var (
    ResultMap            = make(map[string]interface{})
    hiddenParams         = []string{config.XAuthToken, authorization, date, contentTypeKey}
    denyAkSkHiddenParams = []string{config.XAuthToken, date, contentTypeKey}
    denyAkSkService      = []string{meetingServer}
    numberTypeList       = []string{string(integerType), string(numberType), string(floatType)}
    arrayParamType       = []string{string(stringType), string(integerType), string(objectType), string(numberType), string(floatType), string(booleanType)}
)

var (
    parseParamKeyAndValue = map[string]func(upItem map[string]interface{}, paramKey string, paramValue *meta.UserParamValue, innerParam meta.InnerParam) error{
        string(stringType):    parseStringAndFile,
        string(fileParamType): parseStringAndFile,
        string(integerType):   parseInteger,
        string(numberType):    parseNumberAndFloat,
        string(floatType):     parseNumberAndFloat,
        string(booleanType):   parseBoolean,
    }

    cmdOperations = map[string]func(ctx *Context){
        versionOperate:      showVersion,
        updateOperate:       updateCli,
        metaOperate:         operatorMeta,
        configureOperate:    doConfigureCmd,
        autoCompleteOperate: doAutoCompleteCmd,
        logOperate:          doLogCmd,
        templateOperate:     doTemplate,
    }

    systemParamMap = map[string]map[string][]string{
        configureOperate: config.ConfigureCmdParams,
        logOperate:       config.LogCmdParams,
        templateOperate:  config.TemplateCmdParams,
        updateOperate:    config.UpdateCmdParams,
        metaOperate:      config.MetaCmdParams,
    }
)

var (
    systemOperationSuggests = map[string]func() []prompt.Suggest{
        configureOperate:    buildConfigureOperateSuggests,
        autoCompleteOperate: buildAutoCompleteOperateSuggests,
        logOperate:          buildLogOperateMap,
        templateOperate:     buildTemplateOperateSuggests,
        metaOperate:         buildMetaOperateSuggests,
    }

    templateOperationHelpMap = map[string]func(io.Writer){
        config.ListOperation:     templateListHelp,
        config.DownloadOperation: templateDownloadHelp,
    }

    templateOperations = map[string]func(paramMap meta.UserParams) error{
        config.ListOperation:     templateList,
        config.DownloadOperation: templateDownload,
    }

    autoCompleteOperationHelpMap = map[string]func(io.Writer){
        config.On:  autoCompleteOnHelp,
        config.Off: autoCompleteOffHelp,
    }

    metaOperationHelpMap = map[string]func(io.Writer){
        config.ClearOperation:    metaClearHelp,
        config.DownloadOperation: metaDownloadHelp,
    }
)

type remoteRepoAction int

const (
    checkVersion remoteRepoAction = iota
    downloadTool
    checkUpdateSha
    downloadOfflinePackage
    checkOfflinePackageSha
    checkOriginFileSha
)

var (
    updateErrorPrefix = map[remoteRepoAction]string{
        checkVersion:           util.MSG_UPDATE_GET_NEW_VERSION_ERROR,
        downloadTool:           util.MSG_UPDATE_DOWNLOAD_HCLOUD_ERROR,
        checkUpdateSha:         util.MSG_UPDATE_GET_SHA_VALUE_ERROR,
        downloadOfflinePackage: util.MSG_OFFLINE_META_PACKAGE_DOWNLOAD_ERROR,
        checkOfflinePackageSha: util.MSG_OFFLINE_META_PACKAGE_GET_SHA_VALUE_ERROR,
        checkOriginFileSha:     util.MSG_ORIGIN_META_FILE_GET_SHA_VALUE_ERROR,
    }

    responseBodyErrorPrefix = map[meta.CacheType]string{
        meta.ServiceCacheType:   util.MSG_SERVICE_GET_FAILED_ERROR,
        meta.OperationCacheType: util.MSG_APIS_GET_FAILED_ERROR,
        meta.ParamCacheType:     util.MSG_API_DETAILS_GET_FAILED_ERROR,
        meta.EndpointCacheType:  util.MSG_ENDPOINT_GET_FAILED_ERROR,
        meta.VersionCacheType:   util.MSG_VERSION_LIST_GET_FAILED_ERROR,
    }
)

const (
    tagPaths                = "paths"
    tagConsumes             = "consumes"
    tagGroupId              = "group_id"
    tagEnum                 = "enum"
    tagBasePath             = "base_path"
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
    tagFormat               = "format"
    tagXObfuscated          = "x-obfuscated"
    tagType                 = "type"
    tagObject               = "object"
    tagRequired             = "required"
    tagOneOf                = "oneOf"
    tagAllOf                = "allOf"
    tagAnyOf                = "anyOf"
    tagNot                  = "not"
    tagName                 = "name"
    tagMethod               = "method"
    tagXml                  = "xml"
    tagCollectionFormat     = "collectionFormat"
    tagStyle                = "style"
    tagExplode              = "explode"
    refPrefix               = "#/"
    quoteSeparator          = "\""
    iotdaBasicRegexp        = "^[a-z][a-z0-9-]+(\\.[a-z]{2,}-[a-z]+-\\d{1,2})?\\.(my)?(huaweicloud|myhwclouds).(com|cn)"
)

const (
    configureOperate    = "configure"
    logOperate          = "log"
    updateOperate       = "update"
    metaOperate         = "meta"
    versionOperate      = "version"
    autoCompleteOperate = "auto-complete"
    initializeOperate   = "initializr"
    templateOperate     = "template"
)

const (
    paramRegionWithCli   = "--cli-region"
    paramHelp            = "--help"
    paramRegionEqual     = "--region="
    promptDefaultInitLen = 7
    promptDefaultMaxNum  = 10
    maxParamPrintCount   = 10
)

const (
    htmlContentType = "text/html"
    xmlContentType  = "application/xml"
)

var (
    authReservedParams = []string{config.AccessKey, config.SecretKey, config.DomainId, config.UserName, config.Password,
        config.Domain, config.XAuthToken, config.SecurityToken, config.SystemProjectId, userProjectId, config.AgencyDomainId,
        config.AgencyDomainName, config.AgencyName, config.SourceProfile}
    allAuthentication = []string{config.AgencyDomainId, config.AgencyDomainName, config.AgencyName,
        config.SourceProfile, config.AccessKey, config.SecretKey, config.SecurityToken, config.UserName, config.Password,
        config.Domain, config.XAuthToken}
    systemCommand = []string{configureOperate, updateOperate, metaOperate, versionOperate, autoCompleteOperate,
        logOperate, templateOperate}
    requestMethodList = []string{util.GetMethod, util.PostMethod, util.PutMethod, util.PatchMethod, util.DeleteMethod,
        util.HeadMethod, util.OptionsMethod, util.TraceMethod}
    authRequestHeader    = []string{config.XAuthToken, util.HeaderStsTokenObs, util.HeaderAuth, util.SecurityTokenHeader}
    cliNoValueParamList  = []string{paramHelp, util.ParamDebug, yes, clear, util.ParamDryRun, util.ParamInteractive}
    apiNoValueParamList  = []string{paramHelp, util.ParamDebug, yes, util.ParamDryRun, util.ParamInteractive}
    cliSysParamWhiteList = []string{util.ParamDebug, yes, paramHelp}
    regionConflictApis   = []string{"RDS/CreateInstance/v3", "BSS/ListSubCustomerResFeeRecords/v2",
        "BSS/ListCustomerselfResourceRecords/v2", "CDN/ShowDomainItemLocationDetails/v1", "DDS/CreateInstance/v3",
        "GaussDB/CreateOpenGaussInstance/v1", "GaussDB/CreateMysqlInstance/v1", "IMS/CopyImageCrossRegion/v2",
        "Live/CreateDomain/v1", "NoSQL/CreateInstance/v3", "RDS/CreateInstance/v3", "SMS/UpdateMigproject/v3"}
    customizeBodyApis = []string{"Meeting/AddToPersonalSpace/v1", "Meeting/ShowMeetingFileList/v1",
        "FunctionGraph/InvokeFunction/v2", "FunctionGraph/AsyncInvokeFunction/v2", "FunctionGraph/AsyncInvokeReservedFunction/v2"}
    OptionsLibForHelp = []string{config.Help, config.Debug, config.DryRun, config.Interactive, config.RegionWithCli, config.EndpointWithCli,
        config.AccessKeyWithCli, config.SecretKeyWithCli, config.XAuthTokenWithCli, config.SecurityTokenWithCli,
        config.UserNameWithCli, config.PasswordWithCli, config.DomainWithCli, config.DomainIdWithCli, config.SystemProjectIdWithCli,
        config.ProfileFieldWithCli, config.ModeWithCli, config.JsonInputWithCli, config.ConnectTimeoutWithCli,
        config.ReadTimeoutWithCli, config.RetryCountWithCli, config.OutputWithCli, config.QueryWithCli, config.OutputNumWithCli,
        config.SkipSecureVerify, config.AgencyDomainId, config.AgencyDomainName, config.AgencyName, config.SourceProfile}
    commonOptionsForHelp = []string{config.Help, config.Debug, config.Interactive}
)

const (
    AKSKAuthMode    string = "AKSK"
    TokenAuthMode   string = "Token"
    AccountAuthMode string = "Account"
)
