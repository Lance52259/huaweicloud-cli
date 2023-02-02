// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package util

import (
	"container/list"
	"github.com/sirupsen/logrus"
	"reflect"
)

// 表格一列显示数据的属性
type Column struct {
	Name    string    `yaml:"column"`
	Label   string    `yaml:"label"`
	ColPath string    `yaml:"colPath"`
	Align   AlignMode `yaml:"align"`
	Width   int       `yaml:"width"`
	Max     int       `yaml:"max"`
}

type OutputInfo struct {
	OutputFormat     string
	JsonFilterKey    string
	TableRowsKey     string
	TableColsKey     string
	TableNumKey      string
	Fields           []string // 表格化输出指定的字段
	FilterExpression string   // 表格化输出指定的层级
	QueryOutput      *Output  // table/json/tsv输出相关的信息
}

type Output struct {
	Format    string
	Query     string
	RowNumber string
}

type RowDefinition struct {
	cols   *list.List     // 表格的列属性
	value  interface{}    // 待打印的数据
	num    int            // 行值
	colLen map[string]int // 各列的列宽
}

type ColDefinition struct {
	cols  *list.List  // 表格的列属性
	value interface{} // 待打印的数据
	count int         // 总行数
	path  string      // 待打印的层级
}

const (
	betaEnv   = "beta"
	cnEnv     = "prod"
	gammaEnv  = "gamma"
	g42Env    = "g42"
	eCloudEnv = "ecloud"
	caeEnv    = "cae"
	intlEnv   = "intl"
)

var SupportBaseUrl string

var (
	Environment       = betaEnv
	RequestHeaderLang = RequestHeaderCn
	CliShortName      = "hcloud"
	CliName           = "KooCLI"
	CliVersion        = "0.1"
	CliLogFileName    = "%s.log"
	IsMutual          = false // 是否是无交互模式
)

type AlignMode int

const (
	alignLeft AlignMode = iota
	AlignCentre
	alignRight
)

const (
	TrueStr             = "true"
	FalseStr            = "false"
	TableNum            = "No."
	EqualSign           = "="
	ParamPrefix         = "--"
	ArraySuffix         = ".[N]"
	AnonymousString     = "****"
	Asterisk            = "*"
	ParamArray          = "[N]"
	ParamObject         = "{*}"
	Separator           = "."
	NewlineSeparator    = "\n"
	Comma               = ","
	Colon               = ":"
	AtSign              = "@"
	Semicolon           = ";"
	RefSeparator        = "/"
	ParamOnePrefix      = "-"
	ParamTypeNonFlag    = "!"
	NullString          = ""
	OneSpaceStr         = " "
	SpaceStr            = "  "
	FourSpaceStr        = "    "
	binarySuffix        = ".exe"
	pathEnvironmentVar  = "PATH"
	ParamDebug          = "--debug"
	ParamDryRun         = "--dryrun"
	ParamInteractive    = "--interactive"
	MaxUploadFileSize   = int64(5 << 22) // 20MB
	MaxMetadataFileSize = int64(5 << 20) // 5MB
	maxInputCommandLen  = int(1 << 14)   // 16KB
	CompLine            = "COMP_LINE"
	CompPoint           = "COMP_POINT"
	Tabs                = "\t"
	VerticalLine        = "|"
	LeftBracket         = "["
	RightBracket        = "]"
	NoSpaceToWritStr    = "no space left on device"
	LangCn              = "cn"
	LangEn              = "en"
	cliOld              = ".%s.exe.old"
	ParamWithEmptyValue = "$"
	SecurityTokenHeader = "X-Security-Token"
	RawFormat           = "raw"
	TableFormat         = "table"
	TsvFormat           = "tsv"
	JsonFormat          = "json"
	OutputWithCli       = "cli-output"
	QueryWithCli        = "cli-query"
	NumberWithCli       = "cli-output-num"
)

const (
	HeaderContentType       = "content-type"
	HeaderHost              = "Host"
	DerivedBasicDateFormat  = "20060102T150405Z"
	BasicDateFormat         = "20060102150405"
	HeaderContentSha256     = "X-Sdk-Content-Sha256"
	DerivationAlgorithm     = "V11-HMAC-SHA256"
	DerivedDateFormat       = "20060102"
	HeaderAuth              = "Authorization"
	InfoLevel               = "info"
	WarningLevel            = "warning"
	ErrorLevel              = "error"
	CliLogConfigName        = "logConfig.json"
	saveAllFiles            = 0
	SwaggerThreeSimpleStyle = "simple"
	SwaggerThreeLabelStyle  = "label"
	SwaggerThreeMatrixStyle = "matrix"
	SwaggerThreeFormStyle   = "form"
	specialEnvFlag          = "STACK"
	cloudShellValue         = "cloudshell"
	hcloudToolkitValue      = "hcloud-toolkit"
	DefaultFileSizeValue    = 20
	DotCom                  = ".com"
	dotCn                   = ".cn"
	SpaceUrlEncodeStr       = "%20"
)

type responseError struct {
	codes    []string
	messages []string
}

var (
	levelMap = map[int]logrus.Level{
		4: logrus.InfoLevel,
		3: logrus.WarnLevel,
		2: logrus.ErrorLevel,
	}
	LangList             = []string{LangCn, LangEn}
	fileContentTypes     = []string{"application/zip", "application/octet-stream", "application/x-msdownload"}
	errorCodeSlice       = []string{"error_code", "Code", "errorCode", "errCode"}
	errorMessageSlice    = []string{"error_msg", "errMsg", "message", "errorMessage", "externalMessage", "error_message"}
	blackUploadFileExt   = []string{".asp", ".aspx", ".php", ".jsp", ".cer", ".asa", ".sh", ".exe"}
	getLineColsAndValues = map[reflect.Kind]func(*OutputInfo, interface{}, int) (string, error){
		reflect.Map:     getMapKind,
		reflect.Array:   getArrayKind,
		reflect.Slice:   getArrayKind,
		reflect.String:  getBasicKind,
		reflect.Int:     getBasicKind,
		reflect.Int8:    getBasicKind,
		reflect.Int16:   getBasicKind,
		reflect.Int32:   getBasicKind,
		reflect.Int64:   getBasicKind,
		reflect.Bool:    getBasicKind,
		reflect.Float32: getBasicKind,
		reflect.Float64: getBasicKind,
		reflect.Uint8:   getBasicKind,
	}
)

const (
	CollectionFormatCSV   string = "csv"
	collectionFormatSSV   string = "ssv"
	collectionFormatTSV   string = "tsv"
	collectionFormatPipes string = "pipes"
)

type supportDocument map[string]string

type supportDocUsage int

const (
	HomeSupport supportDocUsage = iota
	DownloadSupport
	JsonInputSupport
	AuthSupport
)

var (
	CollectionFormat = map[string]string{
		CollectionFormatCSV:   Comma,
		collectionFormatSSV:   OneSpaceStr,
		collectionFormatTSV:   Tabs,
		collectionFormatPipes: VerticalLine,
	}
	StyleMap = map[string]string{
		SwaggerThreeSimpleStyle: Comma,
		SwaggerThreeLabelStyle:  Separator,
	}

	SupportDocUrlMap = map[supportDocUsage]supportDocument{
		HomeSupport: {
			betaEnv:   "/productdesc-hcli/hcli_01.html",
			gammaEnv:  "/productdesc-hcli/hcli_01.html",
			cnEnv:     "/productdesc-hcli/hcli_01.html",
			intlEnv:   "/productdesc-hcli/hcli_01.html",
			g42Env:    "/hcli_01.html",
			eCloudEnv: "/61776",
			caeEnv:    "/hcli_01.html",
		},
		DownloadSupport: {
			betaEnv:   "/qs-hcli/hcli_02_003.html",
			gammaEnv:  "/qs-hcli/hcli_02_003.html",
			cnEnv:     "/qs-hcli/hcli_02_003.html",
			intlEnv:   "/qs-hcli/hcli_02_003.html",
			g42Env:    "/hcli_02_003.html",
			eCloudEnv: "/61781",
			caeEnv:    "/hcli_02_003.html",
		},
		JsonInputSupport: {
			betaEnv:   "/usermanual-hcli/hcli_05_12.html",
			gammaEnv:  "/usermanual-hcli/hcli_05_12.html",
			cnEnv:     "/usermanual-hcli/hcli_05_12.html",
			intlEnv:   "/usermanual-hcli/hcli_05_12.html",
			g42Env:    "/hcli_05_12.html",
			eCloudEnv: "/61955",
			caeEnv:    "/hcli_05_12.html",
		},
		AuthSupport: {
			betaEnv:   "/usermanual-hcli/hcli_09.html",
			gammaEnv:  "/usermanual-hcli/hcli_09.html",
			cnEnv:     "/usermanual-hcli/hcli_09.html",
			intlEnv:   "/usermanual-hcli/hcli_09.html",
			g42Env:    "/hcli_09.html",
			eCloudEnv: "/61970",
			caeEnv:    "/hcli_09.html",
		},
	}
)

const (
	GetMethod     = "GET"
	PostMethod    = "POST"
	PutMethod     = "PUT"
	PatchMethod   = "PATCH"
	DeleteMethod  = "DELETE"
	HeadMethod    = "HEAD"
	OptionsMethod = "OPTIONS"
	TraceMethod   = "TRACE"
)

const (
	XLanguage       = "X-language"
	RequestHeaderCn = "zh-cn"
	RequestHeaderEn = "en-us"
)
