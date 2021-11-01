// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "github.com/c-bata/go-prompt"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "sync"
)

const (
    // 服务名称
    obsServer     = "obs"
    iamServer     = "iam"
    meetingServer = "Meeting"

    // 接口名称
    getTokenByPasswordApi = "KeystoneCreateUserTokenByPassword/v3"
    exchangeTokenApi      = "KeystoneCreateScopedToken/v3"
    // Obs path 参数
    objectName = "objectName"
    // 参数项目id  配置中的项目id systemProjectId 在config包中定义
    userProjectId         = "project_id"
    userDomainId          = "domain_id"
    authorization         = "authorization"
    date                  = "date"
    contentTypeKey        = "content-type"
    xDomainId             = "X-Domain-Id"
    xProjectId            = "X-Project-Id"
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
    paramPositionCookie   = "cookie"
    openApiV3             = "3"
    itemInitIndex         = "1"
)

var (
    // 用户手册链接
    supportHomeUrl              = config.SupportBaseUrl + "/productdesc-hcli/hcli_01.html"
    supportJsonInputUrl         = config.SupportBaseUrl + "/usermanual-hcli/hcli_05_12.html"
    codelabsListCodeSamples     = codelabsDomain + "/v1/code-samples?product_short=HCloud%20CLI"
    codelabsDownloadTemplateUrl = config.DevStarDomain + "/DevStarServer/v2/templates/{template_id}/zip/download"
    ecsAgencyAKSKUrl            string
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

var (
    codelabsDomain            string
    codelabsTemplateDetailUrl string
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
    ParamsLib            = make([]meta.InnerParam, maxParamNum)
    ResultMap            = make(map[string]interface{})
    hiddenParams         = []string{config.XAuthToken, authorization, date, contentTypeKey}
    denyAkSkHiddenParams = []string{config.XAuthToken, date, contentTypeKey}
    denyAkSkService      = []string{meetingServer}
    numberTypeList       = []string{string(integerType), string(numberType), string(floatType)}
    arrayParamType       = []string{string(stringType), string(integerType), string(objectType), string(numberType), string(floatType), string(booleanType)}

    parseParamKeyAndValue = map[string]func(upItem map[string]interface{}, paramKey string, paramValue *meta.UserParamValue, innerParam meta.InnerParam) error{
        string(stringType):    parseStringAndFile,
        string(fileParamType): parseStringAndFile,
        string(integerType):   parseInteger,
        string(numberType):    parseNumberAndFloat,
        string(floatType):     parseNumberAndFloat,
        string(booleanType):   parseBoolean,
    }

    responseBodyErrorPrefix = map[meta.CacheType]string{
        meta.ServiceCacheType:   util.MSG_SERVICE_GET_FAILED_ERROR,
        meta.OperationCacheType: util.MSG_APIS_GET_FAILED_ERROR,
        meta.ParamCacheType:     util.MSG_API_DETAILS_GET_FAILED_ERROR,
        meta.RegionCacheType:    util.MSG_GET_API_REGION_LIST_ERROR,
    }

    confParameters = map[string][]string{
        config.SetOperation:    configureSetParamForComplete,
        config.ListOperation:   configureListParamForComplete,
        config.ShowOperation:   configureShowParamForComplete,
        config.DeleteOperation: configureDeleteParamForComplete,
    }

    logParameters = map[string][]string{
        config.SetOperation: logParam,
    }

    templateParameters = map[string][]string{
        config.ListOperation:     templateListParam,
        config.DownloadOperation: templateDownloadParam,
    }

    systemOperationSuggests = map[string]func() []prompt.Suggest{
        configureOperate:    buildConfigureOperateSuggests,
        autoCompleteOperate: buildAutoCompleteOperateSuggests,
        logOperate:          buildLogOperateMap,
        templateOperate:     buildTemplateOperateSuggests,
    }

    CmdOperations = map[string]func(ctx *Context){
        versionOperate:      showVersion,
        updateOperate:       updateCli,
        metaOperate:         operatorMeta,
        configureOperate:    doConfigureCmd,
        autoCompleteOperate: doAutoCompleteCmd,
        logOperate:          doLogCmd,
        templateOperate:     doTemplate,
    }

    systemParamMap = map[string]map[string][]string{
        configureOperate: config.ConfigureParams,
        logOperate:       config.LogParams,
        templateOperate:  config.TemplateParams,
        updateOperate:    config.UpdateParams,
    }

    templateOperationHelpMap = map[string]func(io.Writer){
        config.ListOperation:     templateListHelp,
        config.DownloadOperation: templateDownloadHelp,
    }
    templateOperations = map[string]func(paramMap meta.UserParams){
        config.ListOperation:     templateList,
        config.DownloadOperation: templateDownload,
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
    underLine               = "_"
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
    paramAccessKeyWithCli      = "--cli-access-key"
    paramSecretKeyWithCli      = "--cli-secret-key"
    paramRegionWithCli         = "--cli-region"
    paramProjectIdWithCli      = "--cli-project-id"
    paramProfileWithCli        = "--cli-profile"
    paramLangWithCli           = "--cli-lang"
    paramXAuthTokenWithCli     = "--cli-x-auth-token"
    paramModeWithCli           = "--cli-mode"
    paramSecurityTokenWithCli  = "--cli-security-token"
    paramJsonInputWithCli      = "--cli-jsonInput"
    paramOutputColsWithCli     = "--cli-output-cols"
    paramOutputRowsWithCli     = "--cli-output-rows"
    paramOutputNumWithCli      = "--cli-output-num"
    paramUserNameWithCli       = "--cli-username"
    paramPasswordWithCli       = "--cli-password"
    paramDomainWithCli         = "--cli-domain"
    paramDomainIdWithCli       = "--cli-domain-id"
    paramConnectTimeOutWithCli = "--cli-connect-timeout"
    paramReadTimeOutWithCli    = "--cli-read-timeout"
    paramHelp                  = "--help"
    paramRetryCountWithCli     = "--cli-retry-count"
    paramLevel                 = "--level"
    paramMaxFileSize           = "--max-file-size"
    paramMaxFileNum            = "--max-file-num"
    paramRetentionPeriod       = "--retention-period"
    paramJsonFilterWithCli     = "--cli-json-filter"
    paramTemplateId            = "--template-id"
    paramDownloadPath          = "--download-path"
    paramCustomFlagWithCli     = "--cli-custom"
    paramCustomKeyWithCli      = "--cli-custom-key"
    paramSkipSecureVerify      = "--cli-skip-secure-verify"
)

const (
    paramRegionEqual     = "--region="
    promptDefaultInitLen = 7
    promptDefaultMaxNum  = 10
    promptUpdateTag      = "promptUpdate"
    reportInfoTag        = "time"
)

const (
    htmlContentType = "text/html"
    xmlContentType  = "application/xml"
)

var (
    paramCommandForComplete = []string{paramHelp, util.ParamDebug, util.ParamDryRun, util.ParamInteractive, paramRegionWithCli,
        paramProjectIdWithCli, paramProfileWithCli, paramModeWithCli, paramJsonInputWithCli, paramOutputColsWithCli,
        paramOutputRowsWithCli, paramOutputNumWithCli, paramAccessKeyWithCli, paramSecretKeyWithCli, paramSecurityTokenWithCli,
        paramXAuthTokenWithCli, paramUserNameWithCli, paramPasswordWithCli, paramDomainWithCli, paramDomainIdWithCli,
        paramReadTimeOutWithCli, paramConnectTimeOutWithCli, paramRetryCountWithCli, paramJsonFilterWithCli, paramSkipSecureVerify}
    authReservedCommand = []string{config.AccessKey, config.SecretKey, config.DomainId, config.UserName, config.Password,
        config.Domain, config.XAuthToken, config.SecurityToken, config.SystemProjectId, userProjectId}
    systemCommand = []string{configureOperate, updateOperate, metaOperate, versionOperate, autoCompleteOperate,
        logOperate, templateOperate}
    configureSetParamForComplete = []string{paramProfileWithCli, paramModeWithCli, paramRegionWithCli, paramAccessKeyWithCli,
        paramSecretKeyWithCli, paramXAuthTokenWithCli, paramSecurityTokenWithCli, paramLangWithCli, paramProjectIdWithCli,
        paramDomainIdWithCli, paramCustomFlagWithCli, paramConnectTimeOutWithCli, paramReadTimeOutWithCli,
        paramRetryCountWithCli, paramSkipSecureVerify}
    configureShowParamForComplete = []string{paramProfileWithCli, paramOutputRowsWithCli, paramOutputColsWithCli,
        paramOutputNumWithCli, paramJsonFilterWithCli, paramCustomFlagWithCli}
    configureListParamForComplete = []string{paramOutputRowsWithCli, paramOutputColsWithCli, paramOutputNumWithCli,
        paramJsonFilterWithCli, paramCustomFlagWithCli}
    configureDeleteParamForComplete = []string{paramProfileWithCli, paramCustomFlagWithCli, paramCustomKeyWithCli}
    logParam                        = []string{paramLevel, paramMaxFileNum, paramMaxFileSize, paramRetentionPeriod}
    templateListParam               = []string{paramOutputRowsWithCli, paramOutputColsWithCli, paramOutputNumWithCli,
        paramJsonFilterWithCli, paramProfileWithCli, paramSkipSecureVerify}
    templateDownloadParam = []string{paramTemplateId, paramDownloadPath, paramProfileWithCli, paramSkipSecureVerify}
    updateParam           = []string{paramSkipSecureVerify, paramProfileWithCli}
    requestMethodList     = []string{util.GetMethod, util.PostMethod, util.PutMethod, util.PatchMethod, util.DeleteMethod,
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
    AkSkAuthentication  = []string{config.AccessKey, config.SecretKey, config.SecurityToken}
    userAuthentication  = []string{config.UserName, config.Password, config.Domain}
    TokenAuthentication = []string{config.XAuthToken}
    OptionsLibForHelp   = []string{config.Help, config.Debug, config.DryRun, config.Interactive, config.RegionWithCli,
        config.AccessKeyWithCli, config.SecretKeyWithCli, config.XAuthTokenWithCli, config.SecurityTokenWithCli,
        config.UserNameWithCli, config.PasswordWithCli, config.DomainWithCli, config.DomainIdWithCli, config.SystemProjectIdWithCli,
        config.ProfileFieldWithCli, config.ModeWithCli, config.JsonInputWithCli, config.OutputColsWithCli,
        config.OutputRowsWithCli, config.OutputNumWithCli, config.JsonFilterWithCli, config.ConnectTimeoutWithCli,
        config.ReadTimeoutWithCli, config.RetryCountWithCli, config.SkipSecureVerify}
    commonOptionsForHelp         = []string{config.Help, config.Debug, config.Interactive}
    autoCompleteOperationHelpMap = map[string]func(io.Writer){
        config.On:  autoCompleteOnHelp,
        config.Off: autoCompleteOffHelp,
    }
)

const maxParamPrintCount = 10

const (
    AKSKAuthMode    string = "AKSK"
    TokenAuthMode   string = "token"
    AccountAuthMode string = "account"
)
