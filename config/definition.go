// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2026. All rights reserved.
package config

import (
	"io"
	"time"

	"hwcloudcli/common"
	"hwcloudcli/util"
)

var stationEndpoint string // 各站点域名信息,用于打印工具的Copyright

const (
	DefaultStr             = "default"
	Ellipsis               = "..."
	AccessKeyOldParam      = "access-key"
	SecretKeyOldParam      = "secret-key"
	SecurityTokenOldParam  = "security-token"
	JsonInputOldParam      = "jsonInput"
	DomainIdOldParam       = "domain-id"
	RegionOldParam         = "region"
	OutputRowsOldParam     = "output-rows"
	OutputColsOldParam     = "output-cols"
	OutputNumOldParam      = "output-num"
	LangOldParam           = "lang"
	ModeOldParam           = "mode"
	ProfileOldParam        = "profile"
	ProjectIdOldParam      = "project-id" // 系统参数 model包中定义的ApiParamProjectId为API中定义的项目ID参数
	UserNameOldParam       = "username"
	PasswordOldParam       = "password"
	DomainOldParam         = "domain"
	XAuthTokenOldParam     = "X-Auth-Token"
	ReadTimeoutOldParam    = "read-timeout"
	ConnectTimeoutOldParam = "connect-timeout"
	RetryCountOldParam     = "retry-count"
	JsonFilterOldParam     = "json-filter"
	CustomOldParam         = "custom"
	CustomKeyOldParam      = "custom-key"
	Level                  = "level"
	MaxFileSize            = "max-file-size"
	MaxFileNum             = "max-file-num"
	RetentionPeriod        = "retention-period"
	TemplateId             = "template-id"
	DownloadPath           = "download-path"
	Interactive            = "interactive"
	AccessKeyParam         = "cli-access-key"
	SecretKeyParam         = "cli-secret-key"
	SecurityTokenParam     = "cli-security-token"
	JsonInputParam         = "cli-jsonInput"
	DomainIdParam          = "cli-domain-id"
	RegionParam            = "cli-region"
	OutputRowsParam        = "cli-output-rows"
	OutputColsParam        = "cli-output-cols"
	LangParam              = "cli-lang"
	ModeParam              = "cli-mode"
	ProfileParam           = "cli-profile"
	ProjectIdParam         = "cli-project-id"
	UserNameParam          = "cli-username"
	PasswordParam          = "cli-password"
	DomainParam            = "cli-domain"
	XAuthTokenParam        = "cli-x-auth-token"
	ReadTimeoutParam       = "cli-read-timeout"
	ConnectTimeoutParam    = "cli-connect-timeout"
	RetryCountParam        = "cli-retry-count"
	AuthTypeParam          = "cli-auth-type"
	JsonFilterParam        = "cli-json-filter"
	CustomParam            = "cli-custom"
	CustomKeyParam         = "cli-custom-key"
	EndpointParam          = "cli-endpoint"
	WaiterParam            = "cli-waiter"
	OutputParam            = "cli-output"
	OfflineParam           = "cli-offline"
	WarningParam           = "cli-warning"
	AgreePrivacyStatement  = "cli-agree-privacy-statement"
	LocalDea               = "cli-local-dea"
	AuthEncrypt            = "cli-auth-encrypt"
	SkipSecureVerify       = "cli-skip-secure-verify"
	AgDomainId             = "cli-agency-domain-id"
	AgDomainName           = "cli-agency-domain-name"
	AgName                 = "cli-agency-name"
	SourceProfile          = "cli-source-profile"
	SsoStartUrl            = "cli-sso-start-url"
	SsoRegion              = "cli-sso-region"
	SsoAccountName         = "cli-sso-account-name"
	SsoPermissionSetName   = "cli-sso-permission-set-name"
	Operate                = "cli-operate"
	XProjectIdParam        = "cli-x-project-id"
	InitOperation          = "init"
	ListOperation          = "list"
	ShowOperation          = "show"
	DeleteOperation        = "delete"
	SetOperation           = "set"
	TestOperation          = "test"
	ClearOperation         = "clear"
	SsoOperation           = "sso"
	RotateKeyOperation     = "rotate-key"
	DownloadOperation      = "download"
	Description            = "Description"
	Params                 = "Params"
	Usage                  = "Usage"
	AvailableOperation     = "Available Operations"
	On                     = "on"
	Off                    = "off"
	Login                  = "login"
	Logout                 = "logout"
	projectIdRegexp        = "^[a-zA-Z0-9]{32}$"
	domainIdRegexp         = "^[a-zA-Z0-9]{16,32}$"
	Method                 = "Method"
	trademark              = "%s Version %s %s"
	rootFolderBak          = "root_bak"
	cipherFileBak          = "cipher_bak.json"
	configFileBak          = "config_bak.json"
	// Deprecated: 旧版硬编码根密钥，安全性依赖源码保密。V2 加密体系使用 OS 密钥链存储 MasterKey。
	// 待迁移工具和相关引用整改后删除。
	defaultRootKey        = "Do9OdQSvYhaoKWpAGax3TrlFrodJ4xMDzXcQ4u7IELIc9hokGNpg2UhXxeIUGGMOdXPRoEIg"
	expiresAt             = "expires_at"
	rootLen               = 72
	cipherPathLen         = 8
	updaterDiff           = 31536000
	IndexInitValue        = -1
	DefaultReadTimeout    = 10
	DefaultConnectTimeout = 5
	MinTimeout            = 1
	minRetryCount         = 0
	maxRetryCount         = 5
	maxCustomCountPerTime = 20
	MinFileSizeValue      = 1
	MaxFileSizeValue      = 100
	CustomPrefix          = "custom."
	maxCustomParamKeyLen  = int(128)
)

var (
	IsGlobalService          = false
	CompleteCmd              = []string{On, Off}
	TemplateCmd              = []string{ListOperation, DownloadOperation}
	LogCmd                   = []string{SetOperation, ShowOperation}
	MetaCmd                  = []string{ClearOperation, DownloadOperation}
	OutputFormatParams       = []string{OutputRowsOldParam, OutputColsOldParam, OutputNumOldParam, JsonFilterOldParam, OutputParam, util.QueryParam}
	IntTypeParams            = []string{ReadTimeoutParam, ConnectTimeoutParam, RetryCountParam, MaxFileSize, MaxFileNum, RetentionPeriod}
	BoolTypeParams           = []string{CustomParam, SkipSecureVerify, OfflineParam, AgreePrivacyStatement, WarningParam, AuthEncrypt}
	BoolValueList            = []string{util.TrueStr, util.FalseStr}
	DelegatingAuthentication = []string{AgDomainId, AgDomainName, AgName}
	AgAuthentication         = []string{AgDomainId, AgDomainName, AgName, SourceProfile}
	AkSkAuthentication       = []string{AccessKeyOldParam, SecretKeyOldParam, SecurityTokenOldParam}
	AccountAuthentication    = []string{UserNameOldParam, PasswordOldParam, DomainOldParam}
	TokenAuthentication      = []string{XAuthTokenOldParam}
	SsoAuthentication        = []string{SsoStartUrl, SsoRegion, SsoAccountName, SsoPermissionSetName}
	DeaParams                = []string{LocalDea}
	OperateValueList         = []string{Login, Logout}
)

var (
	ConfigureInitRegExp = map[string]string{
		ProjectIdOldParam: projectIdRegexp,
		DomainIdOldParam:  domainIdRegexp,
	}

	ConfigureOperationHelpMap = map[string]func(io.Writer){
		InitOperation:      configureInitHelp,
		SetOperation:       configureSetHelp,
		ShowOperation:      configureShowHelp,
		ListOperation:      configureListHelp,
		DeleteOperation:    configureDeleteHelp,
		TestOperation:      configureTestHelp,
		ClearOperation:     configureClearHelp,
		SsoOperation:       configureSsoHelp,
		RotateKeyOperation: configureRotateKeyHelp,
	}

	AKSKConfigureParamMessage = map[string]string{
		AccessKeyOldParam: "Access Key ID [required]: ",
		SecretKeyOldParam: "Secret Access Key [required]: ",
		RegionOldParam:    "Region: ",
	}

	ReservedParamLib = map[string]string{
		RegionOldParam:         RegionParam,
		AccessKeyOldParam:      AccessKeyParam,
		SecretKeyOldParam:      SecretKeyParam,
		UserNameOldParam:       UserNameParam,
		PasswordOldParam:       PasswordParam,
		DomainOldParam:         DomainParam,
		DomainIdOldParam:       DomainIdParam,
		ProjectIdOldParam:      ProjectIdParam,
		ProfileOldParam:        ProfileParam,
		ModeOldParam:           ModeParam,
		JsonInputOldParam:      JsonInputParam,
		LangOldParam:           LangParam,
		SecurityTokenOldParam:  SecurityTokenParam,
		OutputColsOldParam:     OutputColsParam,
		OutputRowsOldParam:     OutputRowsParam,
		OutputNumOldParam:      util.OutputNumParam,
		XAuthTokenOldParam:     XAuthTokenParam,
		ReadTimeoutOldParam:    ReadTimeoutParam,
		ConnectTimeoutOldParam: ConnectTimeoutParam,
		RetryCountOldParam:     RetryCountParam,
		JsonFilterOldParam:     JsonFilterParam,
		CustomOldParam:         CustomParam,
		CustomKeyOldParam:      CustomKeyParam,
	}

	configureParamsLen = map[string]int{
		AccessKeyOldParam:     20,
		SecretKeyOldParam:     40,
		SecurityTokenOldParam: 12744,
		XAuthTokenOldParam:    32000,
		ProfileOldParam:       64,
	}

	LogCheckOperations = map[string]func(paramKey string, paramValue *common.InputParam) error{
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
		ModeParam:             GetCheckModeList,
		LangParam:             GetLangList,
		CustomParam:           GetBoolValueList,
		SkipSecureVerify:      GetBoolValueList,
		OutputParam:           GetOutputFormatList,
		util.OutputNumParam:   GetBoolValueList,
		OfflineParam:          GetBoolValueList,
		AgreePrivacyStatement: GetBoolValueList,
		AuthEncrypt:           GetBoolValueList,
		WarningParam:          GetBoolValueList,
		LocalDea:              util.GetDeaList,
	}

	TimeoutMap = map[string]time.Duration{
		ReadTimeoutOldParam:    DefaultReadTimeout * time.Second,
		ConnectTimeoutOldParam: DefaultConnectTimeout * time.Second,
	}
)
