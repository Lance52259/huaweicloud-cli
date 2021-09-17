// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package config

import (
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "time"
)

const (
    configFile                 = "config.json"
    DefaultProfile             = "default"
    Colon                      = ":"
    requiredStr                = "required"
    optionalStr                = "optional"
    TrueStr                    = "true"
    FalseStr                   = "false"
    AccessKey                  = "access-key"
    JsonInput                  = "jsonInput"
    SecretKey                  = "secret-key"
    DomainId                   = "domain-id"
    Region                     = "region"
    OutputRows                 = "output-rows"
    OutputCols                 = "output-cols"
    OutputNum                  = "output-num"
    Lang                       = "lang"
    SecurityToken              = "security-token"
    Mode                       = "mode"
    templateId                 = "template-id"
    downloadPath               = "download-path"
    ProfileField               = "profile"
    SystemProjectId            = "project-id" // 配置项中的项目id 格式和ak sk等统一  cli中定义的userProjectId为参数中使用的项目ID  key
    UserName                   = "username"
    Password                   = "password"
    Domain                     = "domain"
    XAuthToken                 = "X-Auth-Token"
    ReadTimeout                = "read-timeout"
    ConnectTimeout             = "connect-timeout"
    RetryCount                 = "retry-count"
    CustomFlag                 = "custom"
    customKey                  = "custom-key"
    level                      = "level"
    maxFileSize                = "max-file-size"
    maxFileNum                 = "max-file-num"
    retentionPeriod            = "retention-period"
    Interactive                = "interactive"
    JsonFilter                 = "json-filter"
    AccessKeyWithCli           = "cli-access-key"
    JsonInputWithCli           = "cli-jsonInput"
    SecretKeyWithCli           = "cli-secret-key"
    DomainIdWithCli            = "cli-domain-id"
    RegionWithCli              = "cli-region"
    OutputRowsWithCli          = "cli-output-rows"
    OutputColsWithCli          = "cli-output-cols"
    OutputNumWithCli           = "cli-output-num"
    langWithCli                = "cli-lang"
    SecurityTokenWithCli       = "cli-security-token"
    ModeWithCli                = "cli-mode"
    ProfileFieldWithCli        = "cli-profile"
    SystemProjectIdWithCli     = "cli-project-id"
    UserNameWithCli            = "cli-username"
    PasswordWithCli            = "cli-password"
    DomainWithCli              = "cli-domain"
    XAuthTokenWithCli          = "cli-x-auth-token"
    ReadTimeoutWithCli         = "cli-read-timeout"
    ConnectTimeoutWithCli      = "cli-connect-timeout"
    RetryCountWithCli          = "cli-retry-count"
    JsonFilterWithCli          = "cli-json-filter"
    customFlagWithCli          = "cli-custom"
    customKeyWithCli           = "cli-custom-key"
    CLIParamPrefix             = "cli-"
    InitOperation              = "init"
    ListOperation              = "list"
    ShowOperation              = "show"
    DeleteOperation            = "delete"
    SetOperation               = "set"
    TestOperation              = "test"
    DownloadOperation          = "download"
    Operation                  = "Operation"
    Description                = "Description"
    Params                     = "Params"
    Usage                      = "Usage"
    AvailableOperation         = "Available Operations"
    Debug                      = "debug"
    Help                       = "help"
    DryRun                     = "dryrun"
    On                         = "on"
    Off                        = "off"
    regionRegexp               = "^[a-z]{2}\\-[a-z]{4,9}\\-[a-z]{0,4}\\d$"
    projectIdRegexp            = "^[a-zA-Z0-9]{32}$"
    domainIdRegexp             = "^[a-zA-Z0-9]{16,32}$"
    Method                     = "Method"
    trademark                  = "HCloud CLI(Huawei Cloud CLI) Version %s Copyright(C) 2020-2021 www.huaweicloud.com"
    cipherRoot                 = "root" // add for cipher key
    cipherFile                 = "cipher.json"
    cipherRootBak              = "root_bak"
    cipherFileBak              = "cipher_bak.json"
    configFileBak              = "config_bak.json"
    DefaultRootKey             = "Do9OdQSvYhaoKWpAGax3TrlFrodJ4xMDzXcQ4u7IELIc9hokGNpg2UhXxeIUGGMOdXPRoEIg"
    expiresAt                  = "expires_at"
    RootLen                    = 72
    cipherPathLen              = 8
    UpdaterDiff                = 31536000
    IndexInitValue             = -1
    RegionInCommandMark        = 0
    CliRegionInCommandMark     = -2
    No                         = "n"
    Yes                        = "y"
    ATip                       = "a"
    BTip                       = "b"
    CTip                       = "c"
    DefaultReadTimeout         = 10
    DefaultConnectTimeout      = 5
    MaxReadTimeout             = 60
    MaxConnectTimeout          = 30
    minRetryCount              = 0
    maxRetryCount              = 5
    maxCustomCountPerTime      = 20
    maxCustomCommandOutputLen  = 32
    DefaultWrongParamNumInMess = 3
    MinTimeout                 = 1
    langOptions                = "[cn|en]"
    modeOptions                = "[AKSK|token]"
    UserAgentKey               = "User-Agent"
    CLIShortName               = "HCloud CLI"
    CustomPrefix               = "custom."
)

var (
    ApiExplorerBackup           = "https://apiexplorer.cn-north-7.myhuaweicloud.cn"
    ApiExplorerDomain           = "https://apiexplorer.cn-north-7.myhuaweicloud.com"
    DepositoryUrl               = "https://obs.cn-north-6.myhuaweicloud.com/cn-north-6-hdn-hwcloudcli/cli/"
    ServicesUrl                 = ApiExplorerDomain + "/v4/products?online_cli=true"
    ServicesUrlBackup           = ApiExplorerBackup + "/v4/products?online_cli=true"
    ApiListUrl                  = ApiExplorerDomain + "/v2/apis"
    ApiListUrlBackup            = ApiExplorerBackup + "/v2/apis"
    RegionListUrl               = ApiExplorerDomain + "/v4/regions"
    RegionListUrlBackup         = ApiExplorerBackup + "/v4/regions"
    ApiUrl                      = ApiExplorerDomain + "/v3/apis/detail"
    ApiUrlBackup                = ApiExplorerBackup + "/v3/apis/detail"
    ReportInfoFlag              = "false"
    ReportInfoUrl               = ApiExplorerDomain + "/v2/apis/actions"
    ReportInfoUrlBackup         = ApiExplorerBackup + "/v2/apis/actions"
    DevStarTemplateDomain       = "https://devcloud-backend.cn-north-7.myhuaweicloud.com:7645"
    DevStarDomain               = "https://devcloud-backend.cn-north-7.myhuaweicloud.com:7644"
    DevStarUrl                  = DevStarDomain + "/DevStarServer"
    TemplateUrl                 = DevStarTemplateDomain + "/template"
    codelabsDomain              = "https://codelabs.cn-north-7.myhuaweicloud.com"
    codelabsListCodeSamples     = codelabsDomain + "/v1/code-samples?product_short=HCloud%20CLI"
    codelabsTemplateDetailUrl   = "https://codelabs-hdn.developer.cn-north-7.ulanqab.huawei.com/codelabs/samples/"
    codelabsDownloadTemplateUrl = DevStarDomain + "/DevStarServer/v2/templates/{template_id}/zip/download"
    SupportAuthUrl              = "https://support.huaweicloud.com/usermanual-hcli/hcli_09.html"
    IsGlobalService             = false
    IsMutual                    = false // 是否是无交互模式
    UserAgentValue              = "HCloud/%s ( %s, %s )"
    nonParam                    []string
    ConflictReservedParamLib    = []string{Region, AccessKey, SecretKey, UserName, Password, Domain, DomainId, ProfileField,
        SystemProjectId, Mode, JsonInput, OutputCols, OutputRows, OutputNum, ReadTimeout, ConnectTimeout, RetryCount, XAuthToken, SecurityToken, JsonFilter}
    ConfigureCmd       = []string{InitOperation, SetOperation, ListOperation, ShowOperation, DeleteOperation, TestOperation}
    configureInitParam = []string{AccessKey, SecretKey, Region}
    configureSetParam  = []string{ProfileField, Mode, Region, AccessKey, SecretKey, XAuthToken, SecurityToken,
        Lang, SystemProjectId, DomainId, CustomFlag, ReadTimeout, ConnectTimeout, RetryCount}
    configureShowParam    = []string{ProfileField, OutputRows, OutputCols, OutputNum, JsonFilter, CustomFlag}
    ConfigureListParam    = []string{OutputRows, OutputCols, OutputNum, JsonFilter, CustomFlag}
    OutputFormatParams    = []string{OutputRows, OutputCols, OutputNum, JsonFilter}
    configureDeleteParam  = []string{ProfileField, CustomFlag, customKey}
    CompleteCmd           = []string{On, Off}
    IntTypeParam          = []string{ReadTimeout, ConnectTimeout, RetryCount, maxFileSize, maxFileNum, retentionPeriod}
    LogCmd                = []string{SetOperation, ShowOperation}
    LogSetParam           = []string{level, maxFileSize, maxFileNum, retentionPeriod}
    levelList             = []string{util.InfoLevel, util.WarningLevel, util.ErrorLevel}
    langList              = []string{util.LangCn, util.LangEn}
    boolValueList         = []string{FalseStr, TrueStr}
    modeList              = []string{"AKSK", "token"}
    TemplateCmd           = []string{ListOperation, DownloadOperation}
    templateListParam     = []string{OutputRows, OutputCols, OutputNum, JsonFilter}
    templateDownloadParam = []string{templateId, downloadPath}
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
        Region:          regionRegexp,
        SystemProjectId: projectIdRegexp,
        DomainId:        domainIdRegexp,
    }

    ConfigureOperations = map[string]func(paramMap meta.UserParams){
        InitOperation:   InteractiveInitConfig,
        SetOperation:    SetConfigure,
        ShowOperation:   Show,
        ListOperation:   List,
        DeleteOperation: Delete,
        TestOperation:   CheckConfigureFormat,
    }

    ConfigureOperationHelpMap = map[string]func(io.Writer){
        InitOperation:   configureInitHelp,
        SetOperation:    configureSetHelp,
        ShowOperation:   configureShowHelp,
        ListOperation:   configureListHelp,
        DeleteOperation: configureDeleteHelp,
        TestOperation:   configureTestHelp,
    }

    AutoCompleteOperationHelpMap = map[string]func(io.Writer){
        On:  autoCompleteOnHelp,
        Off: autoCompleteOffHelp,
    }

    ConfigureParams = map[string][]string{
        InitOperation:   nonParam,
        SetOperation:    configureSetParam,
        ShowOperation:   configureShowParam,
        DeleteOperation: configureDeleteParam,
        ListOperation:   ConfigureListParam,
        TestOperation:   nonParam,
    }

    LogParams = map[string][]string{
        ShowOperation: nonParam,
        SetOperation:  LogSetParam,
    }

    AKSKConfigureParamMessage = map[string]string{
        AccessKey: "Access Key ID [required]: ",
        SecretKey: "Secret Access Key [required]: ",
        Region:    "Region Name: ",
    }

    ReservedParamLib = map[string]string{
        Region:          RegionWithCli,
        AccessKey:       AccessKeyWithCli,
        SecretKey:       SecretKeyWithCli,
        UserName:        UserNameWithCli,
        Password:        PasswordWithCli,
        Domain:          DomainWithCli,
        DomainId:        DomainIdWithCli,
        SystemProjectId: SystemProjectIdWithCli,
        ProfileField:    ProfileFieldWithCli,
        Mode:            ModeWithCli,
        JsonInput:       JsonInputWithCli,
        Lang:            langWithCli,
        SecurityToken:   SecurityTokenWithCli,
        OutputCols:      OutputColsWithCli,
        OutputRows:      OutputRowsWithCli,
        OutputNum:       OutputNumWithCli,
        XAuthToken:      XAuthTokenWithCli,
        ReadTimeout:     ReadTimeoutWithCli,
        ConnectTimeout:  ConnectTimeoutWithCli,
        RetryCount:      RetryCountWithCli,
        JsonFilter:      JsonFilterWithCli,
        CustomFlag:      customFlagWithCli,
        customKey:       customKeyWithCli,
    }

    ReservedParamOptions = map[string]string{
        ProfileField:    util.MSG_PROFILE_USAGE_TIP,
        Mode:            util.MSG_MODE_USAGE_TIP,
        Debug:           util.MSG_DEBUG_USAGE_TIP,
        Interactive:     util.MSG_INTERACTIVE_USAGE_TIP,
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
        Lang:            util.MSG_LANG_USAGE_TIP,
        SecurityToken:   util.MSG_SECURITY_TOKEN_USAGE_TIP,
        XAuthToken:      util.MSG_X_AUTH_TOKEN_USAGE_TIP,
        ReadTimeout:     util.MSG_READ_TIMEOUT_USAGE_TIP,
        ConnectTimeout:  util.MSG_CONNECT_TIMEOUT_USAGE_TIP,
        DryRun:          util.MSG_DRYRUN_USAGE_TIP,
        RetryCount:      util.MSG_RETRY_COUNT_USAGE_TIP,
        level:           util.MSG_LOG_LEVEL_USAGE_TIP,
        maxFileSize:     util.MSG_LOG_MAX_FILE_SIZE_USAGE_TIP,
        maxFileNum:      util.MSG_LOG_MAX_FILE_NUM_USAGE_TIP,
        retentionPeriod: util.MSG_LOG_RETENTION_PERIOD_USAGE_TIP,
        JsonFilter:      util.MSG_JSON_FILTER_USAGE_TIP,
        templateId:      util.MSG_TEMPLATE_ID_USAGE_TIP,
        downloadPath:    util.MSG_TEMPLATE_DOWNLOADPATH_USAGE_TIP,
        CustomFlag:      util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIP,
        customKey:       util.MSG_CUSTOM_PARAM_KEY_USAGE_TIP,
    }

    configureParamsLen = map[string]int{
        AccessKey:     20,
        SecretKey:     40,
        SecurityToken: 1704,
        XAuthToken:    12744,
        ProfileField:  64,
    }

    LogOperationHelpMap = map[string]func(io.Writer){
        SetOperation:  logSetHelp,
        ShowOperation: logShowHelp,
    }

    LogCheckOperations = map[string]func(paramKey string, paramValue *meta.UserParamValue) error{
        level:           checkLevel,
        maxFileNum:      checkIntTypeParam,
        maxFileSize:     checkIntTypeParam,
        retentionPeriod: checkIntTypeParam,
    }

    levelParamMap = map[string]int{
        util.InfoLevel:    4,
        util.WarningLevel: 3,
        util.ErrorLevel:   2,
    }

    SystemParamValue = map[string][]string{
        Mode:       modeList,
        Lang:       langList,
        level:      levelList,
        CustomFlag: boolValueList,
    }

    TemplateOperations = map[string]func(paramMap meta.UserParams){
        ListOperation:     templateList,
        DownloadOperation: templateDownload,
    }

    templateOperationHelpMap = map[string]func(io.Writer){
        ListOperation:     templateListHelp,
        DownloadOperation: templateDownloadHelp,
    }

    TemplateParams = map[string][]string{
        ListOperation:     templateListParam,
        DownloadOperation: templateDownloadParam,
    }

    TimeoutMap = map[string]time.Duration{
        ReadTimeout:    DefaultReadTimeout * time.Second,
        ConnectTimeout: DefaultConnectTimeout * time.Second,
    }
)
