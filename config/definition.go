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
    Ellipsis                   = "..."
    RequiredStr                = "required"
    OptionalStr                = "optional"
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
    TemplateId                 = "template-id"
    DownloadPath               = "download-path"
    ProfileField               = "profile"
    SystemProjectId            = "project-id" // 配置项中的项目id 格式和ak sk等统一  cli中定义的userProjectId为参数中使用的项目ID  key
    UserName                   = "username"
    Password                   = "password"
    Domain                     = "domain"
    XAuthToken                 = "X-Auth-Token"
    ReadTimeout                = "read-timeout"
    ConnectTimeout             = "connect-timeout"
    RetryCount                 = "retry-count"
    SkipSecureVerify           = "cli-skip-secure-verify"
    CustomFlag                 = "custom"
    customKey                  = "custom-key"
    Level                      = "level"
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
    LangWithCli                = "cli-lang"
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
    CustomFlagWithCli          = "cli-custom"
    CustomKeyWithCli           = "cli-custom-key"
    OutputWithCli              = "cli-output"
    QueryWithCli               = "cli-query"
    CLIParamPrefix             = "cli-"
    InitOperation              = "init"
    ListOperation              = "list"
    ShowOperation              = "show"
    DeleteOperation            = "delete"
    SetOperation               = "set"
    TestOperation              = "test"
    ClearOperation             = "clear"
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
    minRetryCount              = 0
    maxRetryCount              = 5
    maxCustomCountPerTime      = 20
    maxCustomCommandOutputLen  = 32
    DefaultWrongParamNumInMess = 3
    configFileOrDirPathNub     = 3
    MinTimeout                 = 1
    langOptions                = "[cn|en]"
    modeOptions                = "[AKSK|token]"
    UserAgentKey               = "User-Agent"
    CLIShortName               = "HCloud CLI"
    CustomPrefix               = "custom."
)

var (
    ApiExplorerBackup     string
    ApiExplorerDomain     string
    DepositoryUrl         string
    DevStarTemplateDomain string
    DevStarDomain         string
    SupportBaseUrl        string
)

var (
    ServicesUrl              = ApiExplorerDomain + "/v4/products?online_cli=true"
    ServicesUrlBackup        = ApiExplorerBackup + "/v4/products?online_cli=true"
    ApiListUrl               = ApiExplorerDomain + "/v2/apis"
    ApiListUrlBackup         = ApiExplorerBackup + "/v2/apis"
    RegionListUrl            = ApiExplorerDomain + "/v4/regions"
    RegionListUrlBackup      = ApiExplorerBackup + "/v4/regions"
    ApiUrl                   = ApiExplorerDomain + "/v3/apis/detail"
    ApiUrlBackup             = ApiExplorerBackup + "/v3/apis/detail"
    ReportInfoFlag           = "false"
    ReportInfoUrl            = ApiExplorerDomain + "/v2/apis/actions"
    ReportInfoUrlBackup      = ApiExplorerBackup + "/v2/apis/actions"
    DevStarUrl               = DevStarDomain + "/DevStarServer"
    TemplateUrl              = DevStarTemplateDomain + "/template"
    SupportAuthUrl           = SupportBaseUrl + "/usermanual-hcli/hcli_09.html"
    IsGlobalService          = false
    IsMutual                 = false // 是否是无交互模式
    UserAgentValue           = "HCloud/%s ( %s, %s )"
    NonParam                 []string
    ConflictReservedParamLib = []string{Region, AccessKey, SecretKey, UserName, Password, Domain, DomainId, ProfileField,
        SystemProjectId, Mode, JsonInput, OutputCols, OutputRows, OutputNum, ReadTimeout, ConnectTimeout, RetryCount,
        XAuthToken, SecurityToken, JsonFilter}
    ConfigureCmd               = []string{InitOperation, SetOperation, ListOperation, ShowOperation, DeleteOperation, TestOperation, ClearOperation}
    configureInitParamForCheck = []string{AccessKey, SecretKey, Region}
    configureSetParamForCheck  = []string{ProfileField, Mode, Region, AccessKey, SecretKey, XAuthToken, SecurityToken,
        Lang, SystemProjectId, DomainId, CustomFlag, ReadTimeout, ConnectTimeout, RetryCount, SkipSecureVerify}
    configureShowParamForCheck    = []string{ProfileField, CustomFlag, OutputRows, OutputCols, OutputNum, JsonFilter, util.OutputWithCli, util.QueryWithCli}
    configureShowParamForHelp     = []string{ProfileField, CustomFlag, util.OutputWithCli, util.QueryWithCli, OutputNumWithCli}
    ConfigureListParamForCheck    = []string{CustomFlag, OutputRows, OutputCols, OutputNum, JsonFilter, util.OutputWithCli, util.QueryWithCli}
    ConfigureListParamForHelp     = []string{CustomFlag, util.OutputWithCli, util.QueryWithCli, OutputNumWithCli}
    configureDeleteParamForCheck  = []string{ProfileField, CustomFlag, customKey}
    LogSetParamForCheck           = []string{Level, maxFileSize, maxFileNum, retentionPeriod}
    OutputFormatParams            = []string{OutputRows, OutputCols, OutputNum, JsonFilter, util.OutputWithCli, util.QueryWithCli}
    CompleteCmd                   = []string{On, Off}
    TemplateCmd                   = []string{ListOperation, DownloadOperation}
    LogCmd                        = []string{SetOperation, ShowOperation}
    IntTypeParamForHelp           = []string{ReadTimeoutWithCli, ConnectTimeoutWithCli, RetryCountWithCli, maxFileSize, maxFileNum, retentionPeriod}
    BooleanTypeParamForHelp       = []string{CustomFlagWithCli, SkipSecureVerify}
    levelList                     = []string{util.InfoLevel, util.WarningLevel, util.ErrorLevel}
    langList                      = []string{util.LangCn, util.LangEn}
    BoolValueList                 = []string{FalseStr, TrueStr}
    modeList                      = []string{"AKSK", "token"}
    TemplateListParamForCheck     = []string{ProfileField, OutputRows, OutputCols, OutputNum, JsonFilter, util.OutputWithCli, util.QueryWithCli, SkipSecureVerify, ReadTimeout, ConnectTimeout}
    TemplateListParamForHelp      = []string{ProfileField, SkipSecureVerify, util.OutputWithCli, util.QueryWithCli, OutputNumWithCli, ReadTimeout, ConnectTimeout}
    TemplateDownloadParamForCheck = []string{TemplateId, DownloadPath, ProfileField, SkipSecureVerify, ReadTimeout, ConnectTimeout}
    UpdateParamForCheck           = []string{SkipSecureVerify, ProfileField, ReadTimeout, ConnectTimeout}
    OutputParams                  = []string{util.OutputWithCli, util.QueryWithCli}
    OutputFormatList              = []string{util.JsonFormat, util.TableFormat, util.TsvFormat}

    TemplateParams = map[string][]string{
        ListOperation:     TemplateListParamForCheck,
        DownloadOperation: TemplateDownloadParamForCheck,
    }
    UpdateParams = map[string][]string{
        util.NullString: UpdateParamForCheck,
    }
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
        ClearOperation:  clearAllConfigure,
    }

    ConfigureOperationHelpMap = map[string]func(io.Writer){
        InitOperation:   configureInitHelp,
        SetOperation:    configureSetHelp,
        ShowOperation:   configureShowHelp,
        ListOperation:   configureListHelp,
        DeleteOperation: configureDeleteHelp,
        TestOperation:   configureTestHelp,
        ClearOperation:  configureClearHelp,
    }

    ConfigureParams = map[string][]string{
        InitOperation:   NonParam,
        SetOperation:    configureSetParamForCheck,
        ShowOperation:   configureShowParamForCheck,
        DeleteOperation: configureDeleteParamForCheck,
        ListOperation:   ConfigureListParamForCheck,
        TestOperation:   NonParam,
        ClearOperation:  NonParam,
    }

    LogParams = map[string][]string{
        ShowOperation: NonParam,
        SetOperation:  LogSetParamForCheck,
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
        Lang:            LangWithCli,
        SecurityToken:   SecurityTokenWithCli,
        OutputCols:      OutputColsWithCli,
        OutputRows:      OutputRowsWithCli,
        OutputNum:       OutputNumWithCli,
        XAuthToken:      XAuthTokenWithCli,
        ReadTimeout:     ReadTimeoutWithCli,
        ConnectTimeout:  ConnectTimeoutWithCli,
        RetryCount:      RetryCountWithCli,
        JsonFilter:      JsonFilterWithCli,
        CustomFlag:      CustomFlagWithCli,
        customKey:       CustomKeyWithCli,
    }

    ReservedParamOptions = map[string]string{
        ProfileFieldWithCli:    util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIP,
        ModeWithCli:            util.MSG_MODE_USAGE_TIP,
        Debug:                  util.MSG_DEBUG_USAGE_TIP,
        Interactive:            util.MSG_INTERACTIVE_USAGE_TIP,
        RegionWithCli:          util.MSG_REGION_USAGE_TIP,
        SystemProjectIdWithCli: util.MSG_PROJECTID_USAGE_TIP,
        Help:                   util.MSG_HELP_USAGE_TIP,
        JsonInputWithCli:       util.MSG_JSONINPUT_USAGE_TIP,
        OutputColsWithCli:      util.MSG_OUTPUT_COLS_USAGE_TIP,
        OutputRowsWithCli:      util.MSG_OUTPUT_ROWS_USAGE_TIP,
        OutputNumWithCli:       util.MSG_OUTPUT_NUM_USAGE_TIP,
        AccessKeyWithCli:       util.MSG_OUTPUT_ACCESSKEY_USAGE_TIP,
        SecretKeyWithCli:       util.MSG_OUTPUT_SECRETKEY_USAGE_TIP,
        UserNameWithCli:        util.MSG_OUTPUT_USERNAME_USAGE_TIP,
        PasswordWithCli:        util.MSG_OUTPUT_PASSWORD_USAGE_TIP,
        DomainWithCli:          util.MSG_OUTPUT_DOMAIN_USAGE_TIP,
        DomainIdWithCli:        util.MSG_OUTPUT_DOMAINID_USAGE_TIP,
        LangWithCli:            util.MSG_LANG_USAGE_TIP,
        SecurityTokenWithCli:   util.MSG_SECURITY_TOKEN_USAGE_TIP,
        XAuthTokenWithCli:      util.MSG_X_AUTH_TOKEN_USAGE_TIP,
        ReadTimeoutWithCli:     util.MSG_READ_TIMEOUT_USAGE_TIP,
        ConnectTimeoutWithCli:  util.MSG_CONNECT_TIMEOUT_USAGE_TIP,
        DryRun:                 util.MSG_DRYRUN_USAGE_TIP,
        RetryCountWithCli:      util.MSG_RETRY_COUNT_USAGE_TIP,
        Level:                  util.MSG_LOG_LEVEL_USAGE_TIP,
        maxFileSize:            util.MSG_LOG_MAX_FILE_SIZE_USAGE_TIP,
        maxFileNum:             util.MSG_LOG_MAX_FILE_NUM_USAGE_TIP,
        retentionPeriod:        util.MSG_LOG_RETENTION_PERIOD_USAGE_TIP,
        JsonFilterWithCli:      util.MSG_JSON_FILTER_USAGE_TIP,
        TemplateId:             util.MSG_TEMPLATE_ID_USAGE_TIP,
        DownloadPath:           util.MSG_TEMPLATE_DOWNLOADPATH_USAGE_TIP,
        CustomFlagWithCli:      util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIP,
        CustomKeyWithCli:       util.MSG_CUSTOM_PARAM_KEY_USAGE_TIP,
        SkipSecureVerify:       util.MSG_SKIP_SECURE_VERIFY_USAGE_TIP,
        OutputWithCli:          util.MSG_OUTPUT_FORMAT_USAGE_TIP,
        QueryWithCli:           util.MSG_QUERY_USAGE_TIP,
    }

    configureParamsLen = map[string]int{
        AccessKey:     20,
        SecretKey:     40,
        SecurityToken: 12744,
        XAuthToken:    12744,
        ProfileField:  64,
    }

    LogOperationHelpMap = map[string]func(io.Writer){
        SetOperation:  logSetHelp,
        ShowOperation: logShowHelp,
    }

    LogCheckOperations = map[string]func(paramKey string, paramValue *meta.UserParamValue) error{
        Level:           checkLevel,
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
        Mode:             modeList,
        Lang:             langList,
        Level:            levelList,
        CustomFlag:       BoolValueList,
        SkipSecureVerify: BoolValueList,
        OutputWithCli:    OutputFormatList,
        OutputNumWithCli: BoolValueList,
    }

    TimeoutMap = map[string]time.Duration{
        ReadTimeout:    DefaultReadTimeout * time.Second,
        ConnectTimeout: DefaultConnectTimeout * time.Second,
    }
)
