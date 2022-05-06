// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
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
    AgencyDomainId             = "cli-agency-domain-id"
    AgencyDomainName           = "cli-agency-domain-name"
    AgencyName                 = "cli-agency-name"
    SourceProfile              = "cli-source-profile"
    CustomFlag                 = "custom"
    customKey                  = "custom-key"
    Level                      = "level"
    MaxFileSize                = "max-file-size"
    MaxFileNum                 = "max-file-num"
    RetentionPeriod            = "retention-period"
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
    regionRegexp               = "^[a-z]{2}\\-[a-z]{2,9}\\-[a-z]{0,4}\\d$"
    projectIdRegexp            = "^[a-zA-Z0-9]{32}$"
    domainIdRegexp             = "^[a-zA-Z0-9]{16,32}$"
    Method                     = "Method"
    trademark                  = "HCloud CLI(Huawei Cloud CLI) Version %s Copyright(C) 2020-2022 www.huaweicloud.com"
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
    MinRetryCount              = 0
    MaxRetryCount              = 5
    maxCustomCountPerTime      = 20
    maxCustomCommandOutputLen  = 32
    DefaultWrongParamNumInMess = 3
    configFileOrDirPathNub     = 3
    MinTimeout                 = 1
    UserAgentKey               = "User-Agent"
    CLIShortName               = "HCloud CLI"
    CustomPrefix               = "custom."
    maxInputCommandLen         = int(32 * 1024)
    maxCustomParamKeyLen       = int(128)
)

var (
    ApiExplorerBackup     string
    ApiExplorerDomain     string
    DepositoryUrl         string
    DevStarTemplateDomain string
    DevStarDomain         string
    SupportBaseUrlEn      string
    SupportBaseUrlCn      string
    SupportBaseUrl        string
    SupportAuthUrl        string
)

var (
    ServicesUrl              = ApiExplorerDomain + "/v4/products?online_cli=true"
    ServicesUrlBackup        = ApiExplorerBackup + "/v4/products?online_cli=true"
    VersionListUrl           = ApiExplorerDomain + "/v2/versions"
    VersionListUrlBackup     = ApiExplorerBackup + "/v2/versions"
    ApiListUrl               = ApiExplorerDomain + "/v2/apis"
    ApiListUrlBackup         = ApiExplorerBackup + "/v2/apis"
    EndPointsUrl             = ApiExplorerDomain + "/v1/groups"
    EndPointsUrlBackup       = ApiExplorerBackup + "/v1/groups"
    ApiUrl                   = ApiExplorerDomain + "/v3/apis/detail"
    ApiUrlBackup             = ApiExplorerBackup + "/v3/apis/detail"
    DevStarUrl               = DevStarDomain + "/DevStarServer"
    TemplateUrl              = DevStarTemplateDomain + "/template"
    IsGlobalService          = false
    IsMutual                 = false // 是否是无交互模式
    UserAgentHcloud          = "HCloud-CLI/%s"
    UserAgentCloudShell      = "CloudShell-CLI/%s"
    NonParam                 []string
    ConflictReservedParamLib = []string{Region, AccessKey, SecretKey, UserName, Password, Domain, DomainId, ProfileField,
        SystemProjectId, Mode, JsonInput, OutputCols, OutputRows, OutputNum, ReadTimeout, ConnectTimeout, RetryCount,
        XAuthToken, SecurityToken, JsonFilter}
    ConfigureCmd        = []string{InitOperation, SetOperation, ListOperation, ShowOperation, DeleteOperation, TestOperation, ClearOperation}
    CompleteCmd         = []string{On, Off}
    TemplateCmd         = []string{ListOperation, DownloadOperation}
    LogCmd              = []string{SetOperation, ShowOperation}
    configureInitParams = []string{AccessKey, SecretKey, Region}
    ConfigureSetParams  = []string{ProfileField, Mode, Region, AccessKey, SecretKey, XAuthToken, SecurityToken,
        Lang, SystemProjectId, DomainId, CustomFlag, ReadTimeout, ConnectTimeout, RetryCount, SkipSecureVerify,
        AgencyDomainName, AgencyDomainId, AgencyName, SourceProfile}
    configureShowParams      = []string{ProfileField, CustomFlag, util.OutputWithCli, util.QueryWithCli, OutputRows, OutputCols, OutputNum, JsonFilter}
    ConfigureListParams      = []string{CustomFlag, util.OutputWithCli, util.QueryWithCli, OutputRows, OutputCols, OutputNum, JsonFilter}
    ConfigureDeleteParams    = []string{ProfileField, CustomFlag, customKey}
    LogSetParams             = []string{Level, MaxFileSize, MaxFileNum, RetentionPeriod}
    OutputFormatParams       = []string{OutputRows, OutputCols, OutputNum, JsonFilter, util.OutputWithCli, util.QueryWithCli}
    IntTypeParams            = []string{ReadTimeoutWithCli, ConnectTimeoutWithCli, RetryCountWithCli, MaxFileSize, MaxFileNum, RetentionPeriod}
    BoolTypeParams           = []string{CustomFlagWithCli, SkipSecureVerify}
    LevelList                = []string{util.InfoLevel, util.WarningLevel, util.ErrorLevel}
    LangList                 = []string{util.LangCn, util.LangEn}
    ModeList                 = []string{"AKSK", "token", "agency", "ecsAgency"}
    BoolValueList            = []string{FalseStr, TrueStr}
    TemplateListParams       = []string{ProfileField, SkipSecureVerify, util.OutputWithCli, util.QueryWithCli, OutputRows, OutputCols, OutputNum, JsonFilter, ReadTimeout, ConnectTimeout}
    TemplateDownloadParams   = []string{TemplateId, DownloadPath, ProfileField, SkipSecureVerify, ReadTimeout, ConnectTimeout}
    UpdateParams             = []string{SkipSecureVerify, ProfileField, ReadTimeout, ConnectTimeout}
    NewCliSysParams          = []string{SkipSecureVerify, util.OutputWithCli, util.QueryWithCli, AgencyDomainId, AgencyDomainName, AgencyName, SourceProfile}
    OutputFormatList         = []string{util.JsonFormat, util.TableFormat, util.TsvFormat}
    DelegatingAuthentication = []string{AgencyDomainId, AgencyDomainName, AgencyName}
    AgencyAuthentication     = []string{AgencyDomainId, AgencyDomainName, AgencyName, SourceProfile}
    AkSkAuthentication       = []string{AccessKey, SecretKey, SecurityToken}
    AccountAuthentication    = []string{UserName, Password, Domain}
    TokenAuthentication      = []string{XAuthToken}
    ExpiredParams            = []string{OutputRows, OutputCols, JsonFilter}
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

    ConfigureCmdParams = map[string][]string{
        InitOperation:   NonParam,
        SetOperation:    ConfigureSetParams,
        ShowOperation:   configureShowParams,
        DeleteOperation: ConfigureDeleteParams,
        ListOperation:   ConfigureListParams,
        TestOperation:   NonParam,
        ClearOperation:  NonParam,
    }

    LogCmdParams = map[string][]string{
        ShowOperation: NonParam,
        SetOperation:  LogSetParams,
    }

    TemplateCmdParams = map[string][]string{
        ListOperation:     TemplateListParams,
        DownloadOperation: TemplateDownloadParams,
    }

    UpdateCmdParams = map[string][]string{
        util.NullString: UpdateParams,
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

    configureParamsLen = map[string]int{
        AccessKey:     20,
        SecretKey:     40,
        SecurityToken: 12744,
        XAuthToken:    32000,
        ProfileField:  64,
    }

    LogOperationHelpMap = map[string]func(io.Writer){
        SetOperation:  logSetHelp,
        ShowOperation: logShowHelp,
    }

    LogCheckOperations = map[string]func(paramKey string, paramValue *meta.UserParamValue) error{
        Level:           checkLevel,
        MaxFileNum:      checkIntTypeParam,
        MaxFileSize:     checkIntTypeParam,
        RetentionPeriod: checkIntTypeParam,
    }

    levelParamMap = map[string]int{
        util.InfoLevel:    4,
        util.WarningLevel: 3,
        util.ErrorLevel:   2,
    }

    SystemParamSuggests = map[string][]string{
        Level:             LevelList,
        ModeWithCli:       ModeList,
        LangWithCli:       LangList,
        CustomFlagWithCli: BoolValueList,
        SkipSecureVerify:  BoolValueList,
        OutputWithCli:     OutputFormatList,
        OutputNumWithCli:  BoolValueList,
    }

    SystemParamValue = map[string][]string{
        Mode:             ModeList,
        Lang:             LangList,
        Level:            LevelList,
        CustomFlag:       BoolValueList,
        SkipSecureVerify: BoolValueList,
        OutputWithCli:    OutputFormatList,
        OutputNum:        BoolValueList,
    }

    TimeoutMap = map[string]time.Duration{
        ReadTimeout:    DefaultReadTimeout * time.Second,
        ConnectTimeout: DefaultConnectTimeout * time.Second,
    }
)
