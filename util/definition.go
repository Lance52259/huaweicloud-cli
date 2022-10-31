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

type SimplifyValue struct {
	ValueType        SimplifyValueType
	TransformedValue BlankValue
}

type SimplifyValueType int

const (
	BlankString SimplifyValueType = iota
	BlankMap
	BlackArr
	CustomInterface
	CustomString
)

type BlankValue interface {}

var (
	BlankMapValue BlankValue = make(map[string]interface{}, 0)
	BlankArrValue BlankValue = make([]interface{}, 0)
)

type OutputInfo struct {
	OutputFormat     string
	JsonFilterKey    string
	TableRowsKey     string
	TableColsKey     string
	TableNumKey      string
	Fields           []string // 表格化输出指定的字段
	FilterExpression string   // 表格化输出指定的层级
	QueryOutput      *Output  // 输出相关的信息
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
	intlEnv   = "intl"
)

var SupportBaseUrl string

var (
	Environment        = betaEnv
	RequestHeaderLang  = RequestHeaderCn
	CliShortName       = "hcloud"
	CliName            = "KooCLI"
	CliVersion         = "0.1"
	CliLogFileName     = "%s.log"
	errorCenterBaseUrl = ""
	IsMutual           = false // 是否是无交互模式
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
	obsAuthPrefix           = "OBS"
	headerDate              = "Date"
	headerDateLower         = "date"
	headerDateObs           = "x-obs-date"
	HeaderContentType       = "content-type"
	HeaderHost              = "Host"
	DerivedBasicDateFormat  = "20060102T150405Z"
	BasicDateFormat         = "20060102150405"
	HeaderContentSha256     = "X-Sdk-Content-Sha256"
	DerivationAlgorithm     = "V11-HMAC-SHA256"
	DerivedDateFormat       = "20060102"
	headerContentMd5        = "content-md5"
	HeaderAuth              = "Authorization"
	headerPrefixObs         = "x-obs-"
	headerPrefixMetaObs     = "x-obs-meta-"
	HeaderStsTokenObs       = "x-obs-security-token"
	obsHostPrefix           = "obs"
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

var (
	levelMap = map[int]logrus.Level{
		4: logrus.InfoLevel,
		3: logrus.WarnLevel,
		2: logrus.ErrorLevel,
	}
	LangList             = []string{LangCn, LangEn}
	fileContentTypes     = []string{"application/zip", "application/octet-stream", "application/x-msdownload"}
	ErrorCodeSlice       = []string{"error_code", "error.code", "Error.Code", "errorCode", "errCode", "errorcode", "error.error_code", "details.code", "badRequest.code", "code"}
	blackUploadFileExt   = []string{".asp", ".aspx", ".php", ".jsp", ".cer", ".asa", ".sh", ".exe"}
	getLineColsAndValues = map[reflect.Kind]func(*OutputInfo, interface{}, int){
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
			betaEnv:  "/productdesc-hcli/hcli_01.html",
			gammaEnv: "/productdesc-hcli/hcli_01.html",
			cnEnv:    "/productdesc-hcli/hcli_01.html",
			intlEnv:  "/productdesc-hcli/hcli_01.html",
			g42Env:   "/hcli_01.html",
		},
		DownloadSupport: {
			betaEnv:  "/qs-hcli/hcli_02_003.html",
			gammaEnv: "/qs-hcli/hcli_02_003.html",
			cnEnv:    "/qs-hcli/hcli_02_003.html",
			intlEnv:  "/qs-hcli/hcli_02_003.html",
			g42Env:   "/hcli_02_003.html",
		},
		JsonInputSupport: {
			betaEnv:  "/usermanual-hcli/hcli_05_12.html",
			gammaEnv: "/usermanual-hcli/hcli_05_12.html",
			cnEnv:    "/usermanual-hcli/hcli_05_12.html",
			intlEnv:  "/usermanual-hcli/hcli_05_12.html",
			g42Env:   "/hcli_05_12.html",
		},
		AuthSupport: {
			betaEnv:  "/usermanual-hcli/hcli_09.html",
			gammaEnv: "/usermanual-hcli/hcli_09.html",
			cnEnv:    "/usermanual-hcli/hcli_09.html",
			intlEnv:  "/usermanual-hcli/hcli_09.html",
			g42Env:   "/hcli_09.html",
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

const (
	KooCLICopyright    = "Copyright(C) 2020-2022 www.huaweicloud.com"
	G42CLICopyright    = "Copyright(C) 2022-2022 www.g42cloud.com"
	ECloudCLICopyright = "Copyright(C) 2022-2022 ecloud.10086.cn"
)
