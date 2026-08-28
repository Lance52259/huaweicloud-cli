// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2026. All rights reserved.
package config

import (
	"io"
	"time"

	"hwcloudcli/common"
	"hwcloudcli/crypto/v2"
	"hwcloudcli/securekey"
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
	expiresAt              = "expires_at"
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
	}

	TimeoutMap = map[string]time.Duration{
		ReadTimeoutOldParam:    DefaultReadTimeout * time.Second,
		ConnectTimeoutOldParam: DefaultConnectTimeout * time.Second,
	}
)

type Conf struct {
	Configuration *configuration
	CustomProfile *Profile
	GetErr        error
}

type Profile struct {
	ProfileName      string          `json:"name"`
	AuthMode         common.AuthMode `json:"mode"`
	AccessKeyId      SecureBytes     `json:"accessKeyId"`
	SecretAccessKey  SecureBytes     `json:"secretAccessKey"`
	SecurityToken    SecureBytes     `json:"securityToken"`
	XAuthToken       SecureBytes     `json:"xAuthToken,omitempty"`
	ExpiresAt        string          `json:"expiresAt,omitempty"`
	Region           string          `json:"region"`
	ProjectId        string          `json:"projectId"`
	DomainId         string          `json:"domainId"`
	SkipSecureVerify string          `json:"skipSecureVerify"`
	ReadTimeout      int             `json:"readTimeout"`
	ConnectTimeout   int             `json:"connectTimeout"`
	RetryCount       int             `json:"retryCount"`
	AgencyDomainId   string          `json:"agencyDomainId,omitempty"`
	AgencyDomainName string          `json:"agencyDomainName,omitempty"`
	AgencyName       string          `json:"agencyName,omitempty"`
	SourceProfile    string          `json:"sourceProfile,omitempty"`
	CustomParam      Customs         `json:"customParam,omitempty"`
	SsoParam         *SsoParam       `json:"ssoParam,omitempty"`
	SsoAuth          *SsoAuth        `json:"ssoAuth,omitempty"`
	AuthType         string          `json:"authType,omitempty"`
	config           *configuration
}

type SsoParam struct {
	StartUrl          string `json:"startUrl,omitempty"`
	SsoRegion         string `json:"ssoRegion,omitempty"`
	AccountName       string `json:"accountName,omitempty"`
	PermissionSetName string `json:"permissionSetName,omitempty"`
}

type Customs map[string]*CustomValue

type CustomValue struct {
	Value       string `json:"value"`
	IsEncrypted bool   `json:"isEncrypted"`
}

type SsoAuth struct {
	ClientIdAndSecret *ClientIdAndSecret `json:"clientIdAndSecret,omitempty"`
	AccessTokenResult *AccessTokenResult `json:"accessTokenResult,omitempty"`
	AccountId         string             `json:"accountId,omitempty"`
	AgencyUrn         string             `json:"agencyUrn,omitempty"`
	StsToken          *StsToken          `json:"stsToken,omitempty"`
}

type StsToken struct {
	AccessKeyId     SecureBytes `json:"accessKeyId,omitempty"`
	SecretAccessKey SecureBytes `json:"secretAccessKey,omitempty"`
	SecurityToken   SecureBytes `json:"securityToken,omitempty"`
	ExpiresAt       string      `json:"expiresAt,omitempty"`
}

type ClientIdAndSecret struct {
	ClientId     SecureBytes `json:"clientId,omitempty"`
	ClientSecret SecureBytes `json:"clientSecret,omitempty"`
	ExpiresAt    string      `json:"expiresAt,omitempty"`
}

type AccessTokenResult struct {
	AccessToken SecureBytes `json:"accessToken,omitempty"`
	ExpiresAt   string      `json:"expiresAt,omitempty"`
}

type configuration struct {
	Crypter              string                  `json:"crypter,omitempty"`
	AuthEncrypt          string                  `json:"authEncrypt,omitempty"`
	Language             string                  `json:"language"`
	Offline              string                  `json:"offline"`
	AgreePrivacy         string                  `json:"agreePrivacy,omitempty"`
	Warning              string                  `json:"warning"`
	CurrentProfile       string                  `json:"current,omitempty"`
	Profiles             []Profile               `json:"profiles,omitempty"`
	ConfigVersion        string                  `json:"configVersion,omitempty"`
	MasterKeySource      string                  `json:"masterKeySource,omitempty"`
	EncryptAlgorithm     string                  `json:"encryptAlgorithm,omitempty"`
	MasterPasswordParams *V2MasterPasswordParams `json:"masterPasswordParams,omitempty"`
	v2CryptKey           []byte
	v2Algorithm          v2.EncryptAlgorithm
}

type V2Config struct {
	ConfigVersion        string                  `json:"configVersion"`
	LocalDea             string                  `json:"localDea,omitempty"`
	Crypter              string                  `json:"crypter,omitempty"`
	MasterKeySource      string                  `json:"masterKeySource"`
	EncryptAlgorithm     string                  `json:"encryptAlgorithm,omitempty"`
	MasterPasswordParams *V2MasterPasswordParams `json:"masterPasswordParams,omitempty"`
	Language             string                  `json:"language"`
	Offline              string                  `json:"offline"`
	Current              string                  `json:"current,omitempty"`
	Profiles             []V2Profile             `json:"profiles,omitempty"`
}

type V2Profile struct {
	Name            string      `json:"name"`
	Mode            string      `json:"mode"`
	AccessKeyId     SecureBytes `json:"accessKeyId"`
	SecretAccessKey SecureBytes `json:"secretAccessKey"`
	SecurityToken   SecureBytes `json:"securityToken"`
	Region          string      `json:"region"`
	XAuthToken      SecureBytes `json:"xAuthToken,omitempty"`
	ExpiresAt       string      `json:"expiresAt,omitempty"`
}

type V2MasterPasswordParams struct {
	Salt    string `json:"salt"`
	Time    int    `json:"time"`
	Memory  int    `json:"memory"`
	Threads int    `json:"threads"`
}

type V2ConfigManager struct {
	masterKeyMgr *securekey.MasterKeyManager
	loader       *LoaderV2
	saver        *SaverV2
	extLoader    *LoaderV2Ext
	extSaver     *SaverV2Ext
}

type InitParams struct {
	AccessKeyId     SecureBytes
	SecretAccessKey SecureBytes
	SecurityToken   SecureBytes
	Region          string
	Algorithm       v2.EncryptAlgorithm
	MasterKeySource string
	MasterPassword  string
}

type LoadResult struct {
	Config    *V2Config
	ExtConfig *V2ExtConfig
	CryptKey  []byte
}

type V2ExtConfig struct {
	ConfigVersion string         `json:"configVersion"`
	AgreePrivacy  string         `json:"agreePrivacy,omitempty"`
	Warning       string         `json:"warning,omitempty"`
	Profiles      []V2ExtProfile `json:"profiles,omitempty"`
}

type V2ExtProfile struct {
	Name             string    `json:"name"`
	SkipSecureVerify string    `json:"skipSecureVerify"`
	ReadTimeout      int       `json:"readTimeout"`
	ConnectTimeout   int       `json:"connectTimeout"`
	RetryCount       int       `json:"retryCount"`
	ProjectId        string    `json:"projectId"`
	DomainId         string    `json:"domainId"`
	AgencyDomainId   string    `json:"agencyDomainId,omitempty"`
	AgencyDomainName string    `json:"agencyDomainName,omitempty"`
	AgencyName       string    `json:"agencyName,omitempty"`
	SourceProfile    string    `json:"sourceProfile,omitempty"`
	CustomParam      Customs   `json:"customParam,omitempty"`
	SsoParam         *SsoParam `json:"ssoParam,omitempty"`
	SsoAuth          *SsoAuth  `json:"ssoAuth,omitempty"`
	AuthType         string    `json:"authType,omitempty"`
}
