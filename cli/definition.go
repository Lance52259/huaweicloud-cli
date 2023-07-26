// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"github.com/c-bata/go-prompt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
)

const (
	// 服务名称
	meetingServer = "Meeting"
	// 接口名称
	getAccountTokenApi     = "KeystoneCreateUserTokenByPassword/v3"
	exchangeTokenApi       = "KeystoneCreateScopedToken/v3"
	getAgTokenApi          = "KeystoneCreateAgencyToken/v3"
	pathDomainId           = "domain_id"
	xDomainId              = "X-Domain-Id"
	xProjectId             = "X-Project-Id"
	typeStr                = "type"
	inStr                  = "in"
	maxWaitLoop            = 60 // 5 * 60,  300 seconds, almost 5 minutes
	addSign                = "&"
	regionHelpStr          = "--cli-region\n    required\tstring\t"
	minLength              = "minLength"
	maxLength              = "maxLength"
	pattern                = "pattern"
	minItems               = "minItems"
	maxItems               = "maxItems"
	maximum                = "maximum"
	minimum                = "minimum"
	openApiV3              = "3"
	itemInitIndex          = "1"
	MultiOpsStandardLen    = 2
	groupsStr              = "groups"
	objectParamPlaceholder = "key"
)

var (
	ecsAgencyAKSKUrl   string
	defaultIamHost     string
	apiExplorerDomain  string
	apiDiagnosisDomain string
	servicesUrl        string
	versionListUrl     string
	apiListUrl         string
	endPointsUrl       string
	apiUrl             string
	iamApiHost         []string
	consoleUrl         string
	errCenterSolUrl    string // 接口调用失败时，获取解决方案列表
	apiDiagnosisSolUrl string
	apiParamRefChain   []string // 记录解析api参数过程中的参数调用链，防止参数循环引用
)

const (
	service model.CmdType = "SERVICE"
)

var (
	ResultMap            = make(map[string]interface{})
	hiddenParams         = []string{config.XAuthToken, model.Authorization, model.Date, util.HeaderContentType}
	denyAkSkHiddenParams = []string{config.XAuthToken, model.Date, util.HeaderContentType}
	denyAkSkService      = []string{meetingServer}
	numberTypeList       = []string{string(model.IntegerType), string(model.NumberType), string(model.FloatType)}
	arrayParamType       = []string{string(model.StringType), string(model.IntegerType), string(model.ObjectType),
		string(model.NumberType), string(model.FloatType), string(model.BooleanType)}
)

var (
	parseParamKeyAndValue = map[string]func(upItem map[string]interface{}, currentKey, paramKey string, paramValue *meta.InputParam, innerParam meta.InnerParam) error{
		string(model.StringType):    parseStringAndFile,
		string(model.FileParamType): parseStringAndFile,
		string(model.IntegerType):   parseInteger,
		string(model.NumberType):    parseNumberAndFloat,
		string(model.FloatType):     parseNumberAndFloat,
		string(model.BooleanType):   parseBoolean,
	}

	cmdOperations = map[string]func(ctx *model.Context){
		model.VersionOperate:      system.ShowVersion,
		model.UpdateOperate:       system.UpdateCli,
		model.MetaOperate:         system.OperatorMeta,
		model.ConfigureOperate:    system.DoConfigureCmd,
		model.AutoCompleteOperate: system.DoAutoCompleteCmd,
		model.LogOperate:          system.DoLogCmd,
		model.TemplateOperate:     system.DoTemplate,
	}

	systemOperationSuggests = map[string]func() []prompt.Suggest{
		model.ConfigureOperate:    buildConfigureOperateSuggests,
		model.AutoCompleteOperate: buildAutoCompleteOperateSuggests,
		model.LogOperate:          buildLogOperateMap,
		model.TemplateOperate:     buildTemplateOperateSuggests,
		model.MetaOperate:         buildMetaOperateSuggests,
	}

	simplifyTypeMap = map[string]simplifyValueType{
		util.NullString: blankString,
		"{}":            blankMap,
		"[]":            blackArr,
	}
)

const (
	tagPaths                = "paths"
	tagConsumes             = "consumes"
	tagGroupId              = "group_id"
	tagEnum                 = "enum"
	tagBasePath             = "base_path"
	tagXApiExplorerAuth     = "x-apiexplorer-auth"
	tagParameters           = "parameters"
	tagRequestBody          = "requestBody"
	tagContent              = "content"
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
	iotdaBasicRegexp        = "^[a-z][a-z0-9-]+(\\.[a-z]{2,}-[a-z]+-\\d{1,2})?\\.(my)?(huaweicloud|myhwclouds).(com|cn)"
)

const (
	paramRegionWithCli  = "--cli-region"
	paramRegionEqual    = "--region="
	promptDefaultMaxNum = 10
	maxParamPrintCount  = 10
)

const (
	xmlContentType = "application/xml"
)

var (
	allAuthentication = []string{config.AgDomainId, config.AgDomainName, config.AgName,
		config.SourceProfile, config.AccessKey, config.SecretKey, config.SecurityToken, config.UserName, config.Password,
		config.Domain, config.XAuthToken}
	systemCommand = []string{model.ConfigureOperate, model.UpdateOperate, model.MetaOperate, model.VersionOperate,
		model.AutoCompleteOperate, model.LogOperate}
	requestMethodList = []string{util.GetMethod, util.PostMethod, util.PutMethod, util.PatchMethod, util.DeleteMethod,
		util.HeadMethod, util.OptionsMethod, util.TraceMethod}
	reqAuthHeader     = []string{config.XAuthToken, util.HeaderAuth, util.HeaderSecurityToken}
	OptionsLibForHelp = []string{config.Help, config.Debug, config.DryRun, config.Interactive, config.RegionWithCli, config.EndpointWithCli,
		config.AccessKeyWithCli, config.SecretKeyWithCli, config.XAuthTokenWithCli, config.SecurityTokenWithCli,
		config.UserNameWithCli, config.PasswordWithCli, config.DomainWithCli, config.DomainIdWithCli, config.SystemProjectIdWithCli,
		config.ProfileFieldWithCli, config.ModeWithCli, config.JsonInputWithCli, config.ConnectTimeoutWithCli,
		config.ReadTimeoutWithCli, config.RetryCountWithCli, config.OutputWithCli, config.QueryWithCli, config.OutputNumWithCli,
		config.SkipSecureVerify, config.AgDomainId, config.AgDomainName, config.AgName, config.SourceProfile, config.Warning}
	OptionsLibNoAccountForHelp = []string{config.Help, config.Debug, config.DryRun, config.Interactive, config.RegionWithCli, config.EndpointWithCli,
		config.AccessKeyWithCli, config.SecretKeyWithCli, config.XAuthTokenWithCli, config.SecurityTokenWithCli, config.DomainIdWithCli, config.SystemProjectIdWithCli,
		config.ProfileFieldWithCli, config.ModeWithCli, config.JsonInputWithCli, config.ConnectTimeoutWithCli,
		config.ReadTimeoutWithCli, config.RetryCountWithCli, config.OutputWithCli, config.QueryWithCli, config.OutputNumWithCli,
		config.SkipSecureVerify, config.AgDomainId, config.AgDomainName, config.AgName, config.SourceProfile, config.Warning}
	OptionsLibNoPkiTokenForHelp = []string{config.Help, config.Debug, config.DryRun, config.Interactive, config.RegionWithCli, config.EndpointWithCli,
		config.AccessKeyWithCli, config.SecretKeyWithCli, config.SecurityTokenWithCli, config.DomainIdWithCli, config.SystemProjectIdWithCli,
		config.ProfileFieldWithCli, config.ModeWithCli, config.JsonInputWithCli, config.ConnectTimeoutWithCli,
		config.ReadTimeoutWithCli, config.RetryCountWithCli, config.OutputWithCli, config.QueryWithCli, config.OutputNumWithCli,
		config.SkipSecureVerify, config.Warning}
	commonOptionsForHelp = []string{config.Help, config.Debug, config.Interactive}
)

type simplifyValue struct {
	valueType        simplifyValueType
	transformedValue blankValue
}

type simplifyValueType int

const (
	blankString simplifyValueType = iota
	blankMap
	blackArr
	customInterface
	customString
)

type blankValue interface{}

var (
	blankMapValue blankValue = make(map[string]interface{}, 0)
	blankArrValue blankValue = make([]interface{}, 0)
)

type errorSolutions struct {
	source           string
	solName          string
	productShortName string
	totalSolLen      int
	filteredSols     []interface{}
}
