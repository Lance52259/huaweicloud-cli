// Package common
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2026. All rights reserved.
package common

var (
	RootPath                   string
	LogPath                    string
	MetadataPath               string
	ConfigPath                 string
	ConfigExtPath              string
	ConfigUnrecoverablePath    string
	ConfigExtUnrecoverablePath string
	V1CipherFilePath           string
	V1RootFolderPath           string
)

const (
	TimeRecordFile             = "timeRecord.json"
	logPathName                = "log"
	configFile                 = "config.json"
	configExtFile              = "config_ext.json"
	configUnrecoverableFile    = "config_unrecoverable.json"
	configExtUnrecoverableFile = "config_ext_unrecoverable.json"
	v1CipherFile               = "cipher.json"
	v1RootDir                  = "root"
	MetaOrigin                 = "metaOrigin"
	JsonSuffix                 = ".json"
	BckSuffix                  = ".bck"
	ApiPosParam                = "api"
	SystemPosParam             = "sys"
	SysAndApiPosParam          = "both"
	CommonFormat               = "common"
	PasswordFormat             = "password"
)

type AuthMode string

const (
	AkSk        AuthMode = "AKSK"
	DerivedAkSk AuthMode = "DerivedAkSk"
	XAuthToken  AuthMode = "token"
	Agency      AuthMode = "agency"
	EcsAgency   AuthMode = "ecsAgency"
	Sso         AuthMode = "SSO"
	AssumeRole  AuthMode = "AssumeRole"
)

type InputParam struct {
	InputKey        []string       // 用户入参的参数名
	Value           string         // 用户入参的参数值
	IsCustom        bool           // 用户入参的参数值是否使用custom
	IsEncrypt       bool           // 用户入参的custom参数值是否加密
	HasParsed       bool           // 标识此用户入参的参数值是否已经解析了
	ParamPosition   string         // 标识此参数的位置:系统参数(sys),Api参数(api),或(both),避免前后重复询问
	MatchedApiType  ParamMatchType // 标识此参数是完全匹配还是部分匹配
	MatchedApiParam InnerParam     // 标识此参数匹配到的api参数
}

type InputParams map[string]*InputParam

type ParamMatchType int

const (
	NotMatched ParamMatchType = iota // 将未match的状态放在最上面，作为初始值
	TotalMatched
	PartialMatched
)
