// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2021-2026. All rights reserved.
package config

import (
	"fmt"
	"io"
	"strconv"
	"time"

	"hwcloudcli/common"
	"hwcloudcli/util"
)

// GetShowModeList 根据站点信息构造需要展示的cli-mode列表
func GetShowModeList() []string {
	var showModeList []string
	if util.IsElemInSlice(util.Station, util.NoShowPkiTokenStation) {
		// 华为云、G42云不展示token、委托认证模式
		showModeList = []string{string(common.AkSk), string(common.EcsAgency)}
	} else {
		showModeList = []string{string(common.AkSk), string(common.XAuthToken), string(common.Agency), string(common.EcsAgency)}
	}
	if util.IsElemInSlice(util.Station, util.SupportSsoStation) {
		// G42云支持SSO模式
		showModeList = append(showModeList, string(common.Sso))
	}
	if util.IsElemInSlice(util.Station, util.SupportAssumeRoleStation) {
		// 华为云中国站、国际站支持AssumeRole模式
		showModeList = append(showModeList, string(common.AssumeRole))
	}
	return showModeList
}

// GetCheckModeList 根据站点信息构造支持的cli-mode列表
func GetCheckModeList() []string {
	var checkModeList []string
	checkModeList = []string{string(common.AkSk), string(common.XAuthToken), string(common.Agency), string(common.EcsAgency)}
	if util.IsElemInSlice(util.Station, util.SupportSsoStation) {
		// G42云支持SSO模式
		checkModeList = append(checkModeList, string(common.Sso))
	}
	if util.IsElemInSlice(util.Station, util.SupportAssumeRoleStation) {
		// 中国站、国际站支持assume role认证方式
		checkModeList = append(checkModeList, string(common.AssumeRole))
	}
	return checkModeList
}

// GetOutputFormatList 返回支持的OutputFormat列表
func GetOutputFormatList() []string {
	return []string{util.JsonFormat, util.TableFormat, util.TsvFormat}
}

// GetBoolValueList 返回Bool类型值的列表
func GetBoolValueList() []string {
	return []string{util.TrueStr, util.FalseStr}
}

// GetLevelList 返回支持的日志级别列表
func GetLevelList() []string {
	return []string{util.InfoLevel, util.WarningLevel, util.ErrorLevel}
}

// GetLangList 返回支持的语言列表
func GetLangList() []string {
	return []string{util.LangCn, util.LangEn}
}

func getConfigParamDescTip() map[string]string {
	return map[string]string{ProfileParam: util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIPS),
		ModeParam:             util.GetMessageWithOneParam(util.MSG_MODE_USAGE_TIPS, util.BracketJoined(GetShowModeList())),
		RegionParam:           util.GetMessage(util.MSG_REGION_USAGE_TIPS),
		ProjectIdParam:        util.GetMessage(util.MSG_PROJECTID_USAGE_TIPS),
		XProjectIdParam:       util.GetMessage(util.MSG_PROJECTID_HEADER_USAGE_TIPS),
		AccessKeyParam:        util.GetMessageWithOneParam(util.MSG_ACCESSKEY_USAGE_TIPS, util.CliShortName),
		SecretKeyParam:        util.GetMessageWithOneParam(util.MSG_SECRETKEY_USAGE_TIPS, util.CliShortName),
		DomainIdParam:         util.GetMessage(util.MSG_DOMAINID_USAGE_TIPS),
		LangParam:             util.GetMessageWithOneParam(util.MSG_LANG_USAGE_TIPS, util.BracketJoined(GetLangList())),
		SecurityTokenParam:    util.GetMessage(util.MSG_SECURITY_TOKEN_USAGE_TIPS),
		XAuthTokenParam:       util.GetMessage(util.MSG_X_AUTH_TOKEN_USAGE_TIPS),
		ReadTimeoutParam:      util.GetMessageWithTwoParam(util.MSG_READ_TIMEOUT_USAGE_TIPS, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultReadTimeout)),
		ConnectTimeoutParam:   util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_USAGE_TIPS, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultConnectTimeout)),
		RetryCountParam:       util.GetMessageWithThreeParam(util.MSG_RETRY_COUNT_USAGE_TIPS, strconv.Itoa(minRetryCount), strconv.Itoa(maxRetryCount), strconv.Itoa(minRetryCount)),
		LocalDea:              util.GetMessageWithOneParam(util.MSG_LOCAL_DEA_USAGE_TIPS, util.BracketJoined(util.GetDeaList())),
		SsoStartUrl:           util.GetMessage(util.MSG_SSO_START_URL_TIPS),
		SsoRegion:             util.GetMessage(util.MSG_SSO_REGION_TIPS),
		SsoAccountName:        util.GetMessage(util.MSG_SSO_ACCOUNT_NAME_TIPS),
		SsoPermissionSetName:  util.GetMessage(util.MSG_SSO_PERMISSION_SET_NAME_TIPS),
		AuthEncrypt:           util.GetMessageWithTwoParam(util.MSG_AUTH_ENCRYPT_USAGE_TIPS, util.BracketJoined(BoolValueList), util.TrueStr),
		AgDomainId:            util.GetMessage(util.MSG_AGENCY_DOMAIN_ID_USAGE_TIPS),
		AgDomainName:          util.GetMessage(util.MSG_AGENCY_DOMAIN_NAME_USAGE_TIPS),
		AgName:                util.GetMessage(util.MSG_AGENCY_NAME_USAGE_TIPS),
		SourceProfile:         util.GetMessage(util.MSG_SOURCE_PROFILE_USAGE_TIPS),
		CustomParam:           util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIPS, util.BracketJoined(BoolValueList)),
		CustomKeyParam:        util.GetMessage(util.MSG_CUSTOM_PARAM_KEY_USAGE_TIPS),
		SkipSecureVerify:      util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIPS, util.BracketJoined(BoolValueList)),
		AgreePrivacyStatement: util.GetMessageWithOneParam(util.MSG_AGREE_PRIVACY_STATEMENT_USAGE_TIPS, util.BracketJoined(BoolValueList)),
		OfflineParam:          util.GetMessageWithOneParam(util.MSG_OFFLINE_USAGE_TIPS, util.BracketJoined(BoolValueList)),
		WarningParam:          util.GetMessageWithOneParam(util.MSG_WARNING_USAGE_TIPS, util.BracketJoined(BoolValueList)),
		Operate:               util.GetMessageWithTwoParam(util.MSG_OPERATE_USAGE_TIPS, util.BracketJoined(OperateValueList), Login),
	}
}

// GetSysParamDescTip 返回CLI系统参数的描述信息列表
func GetSysParamDescTip() map[string]string {
	sysParamDescTip := map[string]string{
		util.Debug: util.GetMessage(util.MSG_DEBUG_USAGE_TIPS), util.Help: util.GetMessage(util.MSG_HELP_USAGE_TIPS),
		Interactive:         util.GetMessage(util.MSG_INTERACTIVE_USAGE_TIPS),
		EndpointParam:       util.GetMessage(util.MSG_ENDPOINT_USAGE_TIPS),
		AuthTypeParam:       util.GetMessage(util.MSG_AUTH_TYPE_USAGE_TIPS),
		JsonInputParam:      util.GetMessage(util.MSG_JSONINPUT_USAGE_TIPS),
		OutputColsParam:     util.GetMessage(util.MSG_OUTPUT_COLS_USAGE_TIPS),
		OutputRowsParam:     util.GetMessage(util.MSG_OUTPUT_ROWS_USAGE_TIPS),
		util.OutputNumParam: util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIPS),
		UserNameParam:       util.GetMessage(util.MSG_USERNAME_USAGE_TIPS),
		PasswordParam:       util.GetMessage(util.MSG_PASSWORD_USAGE_TIPS),
		DomainParam:         util.GetMessage(util.MSG_DOMAIN_USAGE_TIPS),
		util.DryRun:         util.GetMessage(util.MSG_DRYRUN_USAGE_TIPS),
		Level:               util.GetMessageWithOneParam(util.MSG_LOG_LEVEL_USAGE_TIPS, util.BracketJoined(GetLevelList())),
		MaxFileSize:         util.GetMessageWithThreeParam(util.MSG_LOG_MAX_FILE_SIZE_USAGE_TIPS, strconv.Itoa(MinFileSizeValue), strconv.Itoa(MaxFileSizeValue), strconv.Itoa(util.DefaultFileSizeValue)),
		MaxFileNum:          util.GetMessageWithOneParam(util.MSG_LOG_MAX_FILE_NUM_USAGE_TIPS, strconv.Itoa(util.DefaultFileNumValue)),
		RetentionPeriod:     util.GetMessage(util.MSG_LOG_RETENTION_PERIOD_USAGE_TIPS),
		JsonFilterParam:     util.GetMessage(util.MSG_JSON_FILTER_USAGE_TIPS),
		TemplateId:          util.GetMessage(util.MSG_TEMPLATE_ID_USAGE_TIPS),
		DownloadPath:        util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_PATH_USAGE_TIPS),
		OutputParam:         util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIPS, util.BracketJoined(GetOutputFormatList())),
		util.QueryParam:     util.GetMessage(util.MSG_QUERY_USAGE_TIPS),
		WaiterParam:         util.GetMessage(util.MSG_PARAM_WAITER_TIPS),
		util.Skeleton:       util.GetMessage(util.MSG_JSON_SKELETON_USAGE_TIPS),
	}
	for param, tips := range getConfigParamDescTip() {
		sysParamDescTip[param] = tips
	}
	return sysParamDescTip
}

// IsKeyEmpty 判断map中某个键是否存在及它的值是否为空
func IsKeyEmpty(paramMap map[string]string, targetParam string) bool {
	paramValue, ok := paramMap[targetParam]
	return !ok || paramValue == util.NullString
}

// AnyTargetParamExist 查看传入的参数中是否有目标参数中的任何一个
func AnyTargetParamExist(targetParam []string, certParams common.InputParams) bool {
	for _, v := range targetParam {
		reservedParamKey, _ := GetReservedParamValue(certParams, v)
		if reservedParamKey != util.NullString {
			return true
		}
	}
	return false
}

// GetReservedParamValueAndWarning 从map中获取cli系统参数的值,带cli-前缀的优先,cli-xx和xx同时存在时,提示cli-xx优先使用
func GetReservedParamValueAndWarning(paramMap common.InputParams, param string) (string, *common.InputParam) {
	paramValue, hasParam := paramMap[param]
	paramWithCli, ok := ReservedParamLib[param]
	if ok {
		cliUserParamValue, hasCliParam := paramMap[paramWithCli]
		if hasCliParam {
			if !hasParam {
				return paramWithCli, cliUserParamValue
			}

			if paramValue.ParamPosition != common.ApiPosParam {
				util.Warnln(util.GetMessageWithFourParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIPS, paramWithCli, param, paramWithCli, util.CliName))
			}
			paramValue.ParamPosition = common.ApiPosParam
			return paramWithCli, cliUserParamValue
		}
	}
	if hasParam {
		return param, paramValue
	}
	return util.NullString, &common.InputParam{}
}

// GetReservedParamValue 从map中获取cli系统参数的值,带cli-前缀的优先
func GetReservedParamValue(paramMap common.InputParams, param string) (string, *common.InputParam) {
	reservedParamKey, ok := ReservedParamLib[param]
	if ok {
		paramValue, ok := paramMap[reservedParamKey]
		if ok {
			return reservedParamKey, paramValue
		}
	}
	if paramValue, ok := paramMap[param]; ok {
		return param, paramValue
	}
	return util.NullString, &common.InputParam{}
}

// GetReservedParamAndDeleteRedundant 获取入参中的目标系统参数值和其对应的参数名,带cli-前缀的优先;cli-xx和xx同时存在时,提示cli-xx优先使用,同时从map中删除xx
func GetReservedParamAndDeleteRedundant(paramMap common.InputParams, param string) (string, *common.InputParam) {
	paramValue, hasParam := paramMap[param]
	paramWithCli, ok := ReservedParamLib[param]
	if ok {
		cliUserParamValue, hasCliParam := paramMap[paramWithCli]
		if hasCliParam {
			if hasParam && paramValue.ParamPosition != common.ApiPosParam {
				paramValue.ParamPosition = common.ApiPosParam
				util.Warnln(util.GetMessageWithFourParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIPS, paramWithCli, param, paramWithCli, util.CliName))
				delete(paramMap, param)
			}
			return paramWithCli, cliUserParamValue
		}
	}
	if hasParam {
		return param, paramValue
	}
	return util.NullString, &common.InputParam{}
}

// FormatPrintWithOutParamHelp 打印无参数系统命令的help信息,如configure init/version/log show等
func FormatPrintWithOutParamHelp(write io.Writer, description string, command string) {
	ShowCliInfo(write)
	util.WritePrint(write, "%s\n%s\n\n%s\n%s\n", Description+util.Colon,
		util.SpaceStr+description, Usage+util.Colon, util.SpaceStr+command)
}

// FormatPrintHasParamHelp 打印有参数系统命令的help信息,如configure set/configure sso等
func FormatPrintHasParamHelp(write io.Writer, description string, command string) {
	ShowCliInfo(write)
	util.WritePrint(write, "%s\n%s\n\n%s\n%s\n", Description+util.Colon,
		util.SpaceStr+description, Usage+util.Colon, util.SpaceStr+command)
	util.WritePrint(write, util.NewlineSeparator+Params+util.Colon+util.NewlineSeparator)
}

// FormatPrintOperationHelp 返回各Operation的help信息,如configure/version/update/log等
func FormatPrintOperationHelp(write io.Writer, description string, command string, subcommandList []string) {
	FormatPrintWithOutParamHelp(write, description, command)
	if len(subcommandList) == 0 {
		return
	}
	util.WritePrint(write, util.NewlineSeparator+AvailableOperation+util.Colon+util.NewlineSeparator)
	for _, cmd := range subcommandList {
		util.NoteWrite(write, util.SpaceStr+cmd)
	}
}

func configureInitHelp(write io.Writer) {
	configureInitCommand := util.CliShortName + " configure init"
	FormatPrintWithOutParamHelp(write, util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIPS), configureInitCommand)
}

func GetNonParams() []string {
	return []string{}
}

func GetTemplateListParams() []string {
	return []string{ProfileOldParam, SkipSecureVerify, OutputParam, util.QueryParam, OutputRowsOldParam,
		OutputColsOldParam, OutputNumOldParam, JsonFilterOldParam, ReadTimeoutOldParam, ConnectTimeoutOldParam}
}

func GetTemplateDownloadParams() []string {
	return []string{TemplateId, DownloadPath, ProfileOldParam, SkipSecureVerify, ReadTimeoutOldParam, ConnectTimeoutOldParam}
}

func GetUpdateParams() []string {
	return []string{SkipSecureVerify, ProfileOldParam, ReadTimeoutOldParam, ConnectTimeoutOldParam}
}

func GetMetaDownloadParams() []string {
	return []string{SkipSecureVerify, ProfileOldParam, ReadTimeoutOldParam, ConnectTimeoutOldParam}
}

// GetLogSetParams 根据不同的station获取对应的用于log set命令的参数
func GetLogSetParams() []string {
	return []string{Level, MaxFileSize, MaxFileNum, RetentionPeriod}
}

func configureSsoHelp(write io.Writer) {
	configureSsoCommand := util.CliShortName + " configure sso"
	FormatPrintHasParamHelp(write, util.GetMessage(util.MSG_CONFIG_SSO_USAGE_TIPS), configureSsoCommand)
	configureHelpParamPrint(GetConfigureSsoParams(), write)
}

// GetConfigureSsoParams 根据不同的station获取对应的用于configure sso命令的参数
func GetConfigureSsoParams() []string {
	return []string{Operate, SkipSecureVerify, ProfileOldParam, ReadTimeoutOldParam, ConnectTimeoutOldParam}
}

func configureSetHelp(write io.Writer) {
	configureSetCommand := util.CliShortName + " configure set --cli-profile=profileName --param1=value1 ..."
	FormatPrintHasParamHelp(write, util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIPS), configureSetCommand)
	configureHelpParamPrint(GetConfigureSetParams(), write)
}

// GetConfigureSetParams 根据不同的station获取对应的用于configure set命令的参数
func GetConfigureSetParams() []string {
	configureSetParams := []string{ProfileOldParam, ModeOldParam, RegionOldParam, AccessKeyOldParam, SecretKeyOldParam, XAuthTokenOldParam, SecurityTokenOldParam,
		LangOldParam, ProjectIdOldParam, DomainIdOldParam, CustomOldParam, ReadTimeoutOldParam, ConnectTimeoutOldParam, RetryCountOldParam, SkipSecureVerify,
		AgDomainName, AgDomainId, AgName, SourceProfile, OfflineParam, WarningParam, AuthEncrypt}
	configureSetParams = addPrivacyParamByStation(configureSetParams)
	configureSetParams = AddDeaParamByStation(configureSetParams)
	return AddSsoParamByStation(configureSetParams)
}

// 根据不同的station添加是否同意隐私声明相关参数
func addPrivacyParamByStation(params []string) []string {
	if !util.IsElemInSlice(util.Station, util.NoNeedAgreePrivacyStatementStation) {
		// 添加是否同意隐私声明相关参数
		return append(params, AgreePrivacyStatement)
	}
	return params
}

// AddDeaParamByStation 根据不同的station添加dea相关参数
func AddDeaParamByStation(params []string) []string {
	if util.IsElemInSlice(util.Station, util.SupportGMStation) {
		// 中国站添加dea相关参数
		return append(params, DeaParams...)
	}
	return params
}

// AddSsoParamByStation 根据不同的station添加Sso相关参数
func AddSsoParamByStation(params []string) []string {
	if util.IsElemInSlice(util.Station, util.SupportSsoStation) {
		// 中国站、G42添加Sso相关参数
		return append(params, SsoAuthentication...)
	}
	return params
}

func configureListHelp(write io.Writer) {
	configureListCommand := util.CliShortName + " configure list [--cli-output=table --cli-query=profiles]"
	FormatPrintHasParamHelp(write, util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIPS), configureListCommand)
	configureHelpParamPrint(GetConfigureListParams(), write)
}

// GetConfigureListParams 根据不同的station获取对应的用于configure list命令的参数
func GetConfigureListParams() []string {
	return []string{CustomOldParam, OutputParam, util.QueryParam, OutputRowsOldParam, OutputColsOldParam, OutputNumOldParam, JsonFilterOldParam}
}

func configureShowHelp(write io.Writer) {
	configureShowCommand := util.CliShortName + " configure show [--cli-profile=profileName --cli-output=table --cli-query=[name,mode,accessKeyId,secretAccessKey]]"
	FormatPrintHasParamHelp(write, util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIPS), configureShowCommand)
	configureHelpParamPrint(GetConfigureShowParams(), write)
}

// GetConfigureShowParams 根据不同的station获取对应的用于configure show命令的参数
func GetConfigureShowParams() []string {
	return []string{ProfileOldParam, CustomOldParam, OutputParam, util.QueryParam, OutputRowsOldParam, OutputColsOldParam, OutputNumOldParam, JsonFilterOldParam}
}

func configureDeleteHelp(write io.Writer) {
	configureDeleteCommand := util.CliShortName + " configure delete --cli-profile=profileName"
	FormatPrintHasParamHelp(write, util.GetMessage(util.MSG_CONFIG_DELETE_USAGE_TIPS), configureDeleteCommand)
	reservedParamOptions := GetSysParamDescTip()
	for _, param := range GetConfigureDeleteParams() {
		if standardParamWithCli, ok := ReservedParamLib[param]; ok {
			param = standardParamWithCli
		}
		if param == ProfileParam {
			util.WritePrint(write, "  --%v\n    required    string    %v\n", param, util.GetMessage(util.MSG_PROFILE_USAGE_TIPS))
		} else if util.IsElemInSlice(param, BoolTypeParams) {
			util.WritePrint(write, "  --%v\n    optional    bool      %v\n", param, reservedParamOptions[param])
		} else {
			util.WritePrint(write, "  --%v\n    optional    string    %v\n", param, reservedParamOptions[param])
		}
	}
}

// GetConfigureDeleteParams 根据不同的station获取对应的用于configure delete命令的参数
func GetConfigureDeleteParams() []string {
	return []string{ProfileOldParam, CustomOldParam, CustomKeyOldParam}
}

func configureTestHelp(write io.Writer) {
	FormatPrintWithOutParamHelp(write, util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIPS), util.CliShortName+" configure test")
}

func configureClearHelp(write io.Writer) {
	configureDeleteAllCommand := util.CliShortName + " configure clear"
	FormatPrintWithOutParamHelp(write, util.GetMessage(util.MSG_CONFIG_CLEAR_USAGE_TIPS), configureDeleteAllCommand)
}

func configureRotateKeyHelp(write io.Writer) {
	configureRotateKeyCommand := util.CliShortName + " configure rotate-key"
	FormatPrintWithOutParamHelp(write, util.GetMessage(util.MSG_V2_ROTATE_KEY_USAGE_TIPS), configureRotateKeyCommand)
}

func configureHelpParamPrint(params []string, write io.Writer) {
	for _, param := range params {
		if util.IsElemInSlice(param, GetExpiredParams()) {
			continue
		}
		if standardParamWithCli, ok := ReservedParamLib[param]; ok {
			param = standardParamWithCli
		}
		PrintOptionalParamTipWhenHelp(write, param, GetSysParamDescTip())
	}
}

func GetExpiredParams() []string {
	expiredParams := []string{OutputRowsOldParam, OutputColsOldParam, JsonFilterOldParam, OutputRowsParam, OutputColsParam, JsonFilterParam}
	if util.IsElemInSlice(util.Station, util.NoShowPkiTokenStation) {
		expiredParams = append(expiredParams, []string{XAuthTokenOldParam, XAuthTokenParam, UserNameOldParam, PasswordOldParam, DomainOldParam,
			UserNameParam, PasswordParam, DomainParam}...)
		// AssumeRole模式需要委托的参数
		if !util.IsElemInSlice(util.Station, util.SupportAssumeRoleStation) {
			expiredParams = append(expiredParams, AgAuthentication...)

		}
	}
	return expiredParams
}

// PrintOptionalParamTipWhenHelp 输出系统命令的参数列表的帮助信息
func PrintOptionalParamTipWhenHelp(write io.Writer, param string, reservedParamOptions map[string]string) {
	if util.IsElemInSlice(param, IntTypeParams) {
		util.WritePrint(write, "  --%v\n    optional    int       %v\n", param, reservedParamOptions[param])
	} else if util.IsElemInSlice(param, BoolTypeParams) {
		util.WritePrint(write, "  --%v\n    optional    bool      %v\n", param, reservedParamOptions[param])
	} else {
		util.WritePrint(write, "  --%v\n    optional    string    %v\n", param, reservedParamOptions[param])
	}
}

// ConfigureOperationHelp configure的各Operation命令的帮助信息
func ConfigureOperationHelp(operation string, write io.Writer) {
	if operationFunc, ok := ConfigureOperationHelpMap[operation]; ok {
		operationFunc(write)
		return
	}
}

// ConfigureHelp configure帮助信息
func ConfigureHelp(write io.Writer) {
	configureCommand := util.CliShortName + " configure <operation> --param1=value1 ..."
	FormatPrintOperationHelp(write, util.GetMessage(util.MSG_CONFIG_HELP_TIPS), configureCommand, GetConfigureCmd())
}

// GetConfigureCmd 根据不同的station获取configure命令支持的Operation
func GetConfigureCmd() []string {
	configureCmd := []string{InitOperation, SetOperation, ListOperation, ShowOperation,
		DeleteOperation, TestOperation, ClearOperation, RotateKeyOperation}
	if util.IsElemInSlice(util.Station, util.SupportSsoStation) {
		configureCmd = append(configureCmd, SsoOperation)
	}
	return configureCmd
}

// ShowCliInfo 打印版权信息
func ShowCliInfo(write io.Writer) {
	util.WritePrint(write, "\n%s\n\n", fmt.Sprintf(trademark, util.CliName, util.CliVersion, getCopyright()))
}

func getCopyright() string {
	// 俄电、AX云不打印Copyright
	if util.IsElemInSlice(util.Station, util.NoNeedCopyrightStation) {
		return util.NullString
	}
	// 定义当前年份
	year := time.Now().Year()
	beginYear, ok := util.OnLineYearMap[util.Station]
	if !ok {
		beginYear = year
	}
	return fmt.Sprintf("Copyright(C) %d-%d %s", beginYear, year, stationEndpoint)
}
