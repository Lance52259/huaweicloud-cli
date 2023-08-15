// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package config

import (
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io"
	"time"
)

const (
	DefaultProfile         = "default"
	Ellipsis               = "..."
	AccessKey              = "access-key"
	JsonInput              = "jsonInput"
	SecretKey              = "secret-key"
	DomainId               = "domain-id"
	Region                 = "region"
	OutputRows             = "output-rows"
	OutputCols             = "output-cols"
	OutputNum              = "output-num"
	Lang                   = "lang"
	SecurityToken          = "security-token"
	Mode                   = "mode"
	TemplateId             = "template-id"
	DownloadPath           = "download-path"
	ProfileField           = "profile"
	SystemProjectId        = "project-id" // 配置项中的项目id 格式和ak sk等统一  model包中定义的UserProjectId为参数中使用的项目ID
	UserName               = "username"
	Password               = "password"
	Domain                 = "domain"
	XAuthToken             = "X-Auth-Token"
	ReadTimeout            = "read-timeout"
	ConnectTimeout         = "connect-timeout"
	RetryCount             = "retry-count"
	CustomFlag             = "custom"
	CustomKey              = "custom-key"
	Level                  = "level"
	MaxFileSize            = "max-file-size"
	MaxFileNum             = "max-file-num"
	RetentionPeriod        = "retention-period"
	Interactive            = "interactive"
	JsonFilter             = "json-filter"
	AccessKeyWithCli       = "cli-access-key"
	JsonInputWithCli       = "cli-jsonInput"
	SecretKeyWithCli       = "cli-secret-key"
	DomainIdWithCli        = "cli-domain-id"
	RegionWithCli          = "cli-region"
	EndpointWithCli        = "cli-endpoint"
	OutputRowsWithCli      = "cli-output-rows"
	OutputColsWithCli      = "cli-output-cols"
	OutputNumWithCli       = "cli-output-num"
	LangWithCli            = "cli-lang"
	SecurityTokenWithCli   = "cli-security-token"
	ModeWithCli            = "cli-mode"
	ProfileFieldWithCli    = "cli-profile"
	SystemProjectIdWithCli = "cli-project-id"
	UserNameWithCli        = "cli-username"
	PasswordWithCli        = "cli-password"
	DomainWithCli          = "cli-domain"
	XAuthTokenWithCli      = "cli-x-auth-token"
	ReadTimeoutWithCli     = "cli-read-timeout"
	ConnectTimeoutWithCli  = "cli-connect-timeout"
	RetryCountWithCli      = "cli-retry-count"
	JsonFilterWithCli      = "cli-json-filter"
	CustomFlagWithCli      = "cli-custom"
	CustomKeyWithCli       = "cli-custom-key"
	Output                 = "cli-output"
	Query                  = "cli-query"
	Offline                = "cli-offline"
	AgreePrivacyStatement  = "cli-agree-privacy-statement"
	Warning                = "cli-warning"
	LocalDea               = "cli-local-dea"
	SkipSecureVerify       = "cli-skip-secure-verify"
	AgDomainId             = "cli-agency-domain-id"
	AgDomainName           = "cli-agency-domain-name"
	AgName                 = "cli-agency-name"
	SourceProfile          = "cli-source-profile"
	SsoStartUrl            = "cli-sso-start-url"
	SsoRegion              = "cli-sso-region"
	SsoScope               = "cli-sso-scopes"
	InitOperation          = "init"
	ListOperation          = "list"
	ShowOperation          = "show"
	DeleteOperation        = "delete"
	SetOperation           = "set"
	TestOperation          = "test"
	ClearOperation         = "clear"
	SsoOperation           = "sso"
	DownloadOperation      = "download"
	Description            = "Description"
	Params                 = "Params"
	Usage                  = "Usage"
	AvailableOperation     = "Available Operations"
	Debug                  = "debug"
	Help                   = "help"
	DryRun                 = "dryrun"
	On                     = "on"
	Off                    = "off"
	projectIdRegexp        = "^[a-zA-Z0-9]{32}$"
	domainIdRegexp         = "^[a-zA-Z0-9]{16,32}$"
	Method                 = "Method"
	trademark              = "%s Version %s %s"
	rootFolderBak          = "root_bak"
	cipherFileBak          = "cipher_bak.json"
	configFileBak          = "config_bak.json"
	defaultRootKey         = "Do9OdQSvYhaoKWpAGax3TrlFrodJ4xMDzXcQ4u7IELIc9hokGNpg2UhXxeIUGGMOdXPRoEIg"
	expiresAt              = "expires_at"
	rootLen                = 72
	cipherPathLen          = 8
	updaterDiff            = 31536000
	IndexInitValue         = -1
	DefaultReadTimeout     = 10
	DefaultConnectTimeout  = 5
	MinTimeout             = 1
	minRetryCount          = 0
	maxRetryCount          = 5
	maxCustomCountPerTime  = 20
	MinFileSizeValue       = 1
	MaxFileSizeValue       = 100
	CustomPrefix           = "custom."
	maxCustomParamKeyLen   = int(128)
)

var (
	IsGlobalService          = false
	CompleteCmd              = []string{On, Off}
	TemplateCmd              = []string{ListOperation, DownloadOperation}
	LogCmd                   = []string{SetOperation, ShowOperation}
	MetaCmd                  = []string{ClearOperation, DownloadOperation}
	OutputFormatParams       = []string{OutputRows, OutputCols, OutputNum, JsonFilter, util.OutputWithCli, util.QueryWithCli}
	IntTypeParams            = []string{ReadTimeoutWithCli, ConnectTimeoutWithCli, RetryCountWithCli, MaxFileSize, MaxFileNum, RetentionPeriod}
	BoolTypeParams           = []string{CustomFlagWithCli, SkipSecureVerify, Offline, AgreePrivacyStatement, Warning}
	BoolValueList            = []string{util.TrueStr, util.FalseStr}
	DelegatingAuthentication = []string{AgDomainId, AgDomainName, AgName}
	AgAuthentication         = []string{AgDomainId, AgDomainName, AgName, SourceProfile}
	AkSkAuthentication       = []string{AccessKey, SecretKey, SecurityToken}
	AccountAuthentication    = []string{UserName, Password, Domain}
	TokenAuthentication      = []string{XAuthToken}
	SsoAuthentication        = []string{SsoStartUrl, SsoRegion, SsoScope}
	DeaParams                = []string{LocalDea}
)

var (
	ConfigureInitRegExp = map[string]string{
		SystemProjectId: projectIdRegexp,
		DomainId:        domainIdRegexp,
	}

	ConfigureOperationHelpMap = map[string]func(io.Writer){
		InitOperation:   configureInitHelp,
		SetOperation:    configureSetHelp,
		ShowOperation:   configureShowHelp,
		ListOperation:   configureListHelp,
		DeleteOperation: configureDeleteHelp,
		TestOperation:   configureTestHelp,
		ClearOperation:  configureClearHelp,
		SsoOperation:    configureSsoHelp,
	}

	ConfigureCmdParams = map[string]func() []string{
		InitOperation:   GetNonParams,
		SetOperation:    GetConfigureSetParams,
		ShowOperation:   GetConfigureShowParams,
		DeleteOperation: GetConfigureDeleteParams,
		ListOperation:   GetConfigureListParams,
		SsoOperation:    GetConfigureSsoParams,
		TestOperation:   GetNonParams,
		ClearOperation:  GetNonParams,
	}

	LogCmdParams = map[string]func() []string{
		ShowOperation: GetNonParams,
		SetOperation:  GetLogSetParams,
	}

	TemplateCmdParams = map[string]func() []string{
		ListOperation:     GetTemplateListParams,
		DownloadOperation: GetTemplateDownloadParams,
	}

	MetaCmdParams = map[string]func() []string{
		ClearOperation:    GetNonParams,
		DownloadOperation: GetMetaDownloadParams,
	}

	UpdateCmdParams = map[string]func() []string{
		util.NullString: GetUpdateParams,
	}

	AKSKConfigureParamMessage = map[string]string{
		AccessKey: "Access Key ID [required]: ",
		SecretKey: "Secret Access Key [required]: ",
		Region:    "Region: ",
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
		CustomKey:       CustomKeyWithCli,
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

	LogCheckOperations = map[string]func(paramKey string, paramValue *meta.InputParam) error{
		Level:           checkLevel,
		MaxFileNum:      checkIntTypeParam,
		MaxFileSize:     checkMaxFileSize,
		RetentionPeriod: checkIntTypeParam,
	}

	levelParamMap = map[string]int{
		util.InfoLevel:    4,
		util.WarningLevel: 3,
		util.ErrorLevel:   2,
	}

	SystemParamValue = map[string]func() []string{
		Level:                 GetLevelList,
		ModeWithCli:           GetCheckModeList,
		LangWithCli:           GetLangList,
		CustomFlagWithCli:     GetBoolValueList,
		SkipSecureVerify:      GetBoolValueList,
		Output:                GetOutputFormatList,
		OutputNumWithCli:      GetBoolValueList,
		Offline:               GetBoolValueList,
		AgreePrivacyStatement: GetBoolValueList,
		Warning:               GetBoolValueList,
		LocalDea:              util.GetDeaList,
	}

	TimeoutMap = map[string]time.Duration{
		ReadTimeout:    DefaultReadTimeout * time.Second,
		ConnectTimeout: DefaultConnectTimeout * time.Second,
	}
)
