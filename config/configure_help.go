// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package config

import (
	"fmt"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io"
	"strconv"
	"strings"
)

// 根据站点信息构造需要展示的cli-mode列表
func GetShowModeList() []string {
	var showModeList []string
	if util.IsElemInSlice(util.Station, util.NoShowPkiTokenStation) {
		// 华为云、G42云不展示token、委托认证模式
		showModeList = []string{string(meta.AkSk), string(meta.EcsAgency)}
	} else {
		showModeList = []string{string(meta.AkSk), string(meta.XAuthToken), string(meta.Agency), string(meta.EcsAgency)}
	}
	if util.IsElemInSlice(util.Station, util.SupportSsoStation) {
		// 华为云、G42云不展示token、委托认证模式
		showModeList = append(showModeList, string(meta.Sso))
	}
	return showModeList
}

func GetCheckModeList() []string {
	var checkModeList []string
	checkModeList = []string{string(meta.AkSk), string(meta.XAuthToken), string(meta.Agency), string(meta.EcsAgency)}
	if util.IsElemInSlice(util.Station, util.SupportSsoStation) {
		// 华为云、G42云不展示token、委托认证模式
		checkModeList = append(checkModeList, string(meta.Sso))
	}
	return checkModeList
}

// 返回支持的OutputFormat列表
func GetOutputFormatList() []string {
	return []string{util.JsonFormat, util.TableFormat, util.TsvFormat}
}

// 返回Bool类型值的列表
func GetBoolValueList() []string {
	return []string{util.TrueStr, util.FalseStr}
}

// 返回支持的日志级别列表
func GetLevelList() []string {
	return []string{util.InfoLevel, util.WarningLevel, util.ErrorLevel}
}

// 返回支持的语言列表
func GetLangList() []string {
	return []string{util.LangCn, util.LangEn}
}

// 返回CLI系统参数的描述信息列表
func GetSysParamDescTip() map[string]string {
	return map[string]string{
		ProfileFieldWithCli:    util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIPS),
		ModeWithCli:            util.GetMessageWithOneParam(util.MSG_MODE_USAGE_TIPS, util.BracketJoined(GetShowModeList())),
		Debug:                  util.GetMessage(util.MSG_DEBUG_USAGE_TIPS),
		Interactive:            util.GetMessage(util.MSG_INTERACTIVE_USAGE_TIPS),
		RegionWithCli:          util.GetMessage(util.MSG_REGION_USAGE_TIPS),
		EndpointWithCli:        util.GetMessage(util.MSG_ENDPOINT_USAGE_TIPS),
		SystemProjectIdWithCli: util.GetMessage(util.MSG_PROJECTID_USAGE_TIPS),
		Help:                   util.GetMessage(util.MSG_HELP_USAGE_TIPS),
		JsonInputWithCli:       util.GetMessage(util.MSG_JSONINPUT_USAGE_TIPS),
		OutputColsWithCli:      util.GetMessage(util.MSG_OUTPUT_COLS_USAGE_TIPS),
		OutputRowsWithCli:      util.GetMessage(util.MSG_OUTPUT_ROWS_USAGE_TIPS),
		OutputNumWithCli:       util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIPS),
		AccessKeyWithCli:       util.GetMessageWithOneParam(util.MSG_ACCESSKEY_USAGE_TIPS, util.CliShortName),
		SecretKeyWithCli:       util.GetMessageWithOneParam(util.MSG_SECRETKEY_USAGE_TIPS, util.CliShortName),
		UserNameWithCli:        util.GetMessage(util.MSG_USERNAME_USAGE_TIPS),
		PasswordWithCli:        util.GetMessage(util.MSG_PASSWORD_USAGE_TIPS),
		DomainWithCli:          util.GetMessage(util.MSG_DOMAIN_USAGE_TIPS),
		DomainIdWithCli:        util.GetMessage(util.MSG_DOMAINID_USAGE_TIPS),
		LangWithCli:            util.GetMessageWithOneParam(util.MSG_LANG_USAGE_TIPS, util.BracketJoined(GetLangList())),
		SecurityTokenWithCli:   util.GetMessage(util.MSG_SECURITY_TOKEN_USAGE_TIPS),
		XAuthTokenWithCli:      util.GetMessage(util.MSG_X_AUTH_TOKEN_USAGE_TIPS),
		ReadTimeoutWithCli:     util.GetMessageWithTwoParam(util.MSG_READ_TIMEOUT_USAGE_TIPS, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultReadTimeout)),
		ConnectTimeoutWithCli:  util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_USAGE_TIPS, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultConnectTimeout)),
		DryRun:                 util.GetMessage(util.MSG_DRYRUN_USAGE_TIPS),
		RetryCountWithCli:      util.GetMessageWithThreeParam(util.MSG_RETRY_COUNT_USAGE_TIPS, strconv.Itoa(minRetryCount), strconv.Itoa(maxRetryCount), strconv.Itoa(minRetryCount)),
		Level:                  util.GetMessageWithOneParam(util.MSG_LOG_LEVEL_USAGE_TIPS, util.BracketJoined(GetLevelList())),
		MaxFileSize:            util.GetMessageWithThreeParam(util.MSG_LOG_MAX_FILE_SIZE_USAGE_TIPS, strconv.Itoa(MinFileSizeValue), strconv.Itoa(MaxFileSizeValue), strconv.Itoa(util.DefaultFileSizeValue)),
		MaxFileNum:             util.GetMessageWithOneParam(util.MSG_LOG_MAX_FILE_NUM_USAGE_TIPS, strconv.Itoa(util.DefaultFileNumValue)),
		RetentionPeriod:        util.GetMessage(util.MSG_LOG_RETENTION_PERIOD_USAGE_TIPS),
		JsonFilterWithCli:      util.GetMessage(util.MSG_JSON_FILTER_USAGE_TIPS),
		TemplateId:             util.GetMessage(util.MSG_TEMPLATE_ID_USAGE_TIPS),
		DownloadPath:           util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_PATH_USAGE_TIPS),
		CustomFlagWithCli:      util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIPS, util.BracketJoined(BoolValueList)),
		CustomKeyWithCli:       util.GetMessage(util.MSG_CUSTOM_PARAM_KEY_USAGE_TIPS),
		SkipSecureVerify:       util.GetMessageWithOneParam(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIPS, util.BracketJoined(BoolValueList)),
		Output:                 util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIPS, util.BracketJoined(GetOutputFormatList())),
		Query:                  util.GetMessage(util.MSG_QUERY_USAGE_TIPS),
		AgDomainId:             util.GetMessage(util.MSG_AGENCY_DOMAIN_ID_USAGE_TIPS),
		AgDomainName:           util.GetMessage(util.MSG_AGENCY_DOMAIN_NAME_USAGE_TIPS),
		AgName:                 util.GetMessage(util.MSG_AGENCY_NAME_USAGE_TIPS),
		SourceProfile:          util.GetMessage(util.MSG_SOURCE_PROFILE_USAGE_TIPS),
		AgreePrivacyStatement:  util.GetMessageWithOneParam(util.MSG_AGREE_PRIVACY_STATEMENT_USAGE_TIPS, util.BracketJoined(BoolValueList)),
		Offline:                util.GetMessageWithOneParam(util.MSG_OFFLINE_USAGE_TIPS, util.BracketJoined(BoolValueList)),
		Warning:                util.GetMessageWithOneParam(util.MSG_WARNING_USAGE_TIPS, util.BracketJoined(BoolValueList)),
		LocalDea:               util.GetMessageWithOneParam(util.MSG_LOCAL_DEA_USAGE_TIPS, util.BracketJoined(util.GetDeaList())),
		SsoStartUrl:            util.GetMessage(util.MSG_SSO_START_URL_TIPS),
		SsoRegion:              util.GetMessage(util.MSG_SSO_REGION_TIPS),
		SsoScope:               util.GetMessage(util.MSG_SSO_SCOPE_TIPS)}
}

// 判断map中某个键是否存在及它的值是否为空
func IsKeyEmpty(paramMap map[string]string, targetParam string) bool {
	paramValue, ok := paramMap[targetParam]
	return !ok || paramValue == util.NullString
}

// 查看传入的参数中是否有目标参数中的任何一个
func AnyTargetParamExist(targetParam []string, certParams meta.InputParams) bool {
	for _, v := range targetParam {
		reservedParamKey, _ := GetReservedParamValue(certParams, v)
		if reservedParamKey != util.NullString {
			return true
		}
	}
	return false
}

// 从map中获取cli系统参数的值,带cli-前缀的优先,cli-xx和xx同时存在时,提示cli-xx优先使用
func GetReservedParamValueAndWarning(paramMap meta.InputParams, param string) (string, *meta.InputParam) {
	paramValue, hasParam := paramMap[param]
	paramWithCli, ok := ReservedParamLib[param]
	if ok {
		cliUserParamValue, hasCliParam := paramMap[paramWithCli]
		if hasCliParam {
			if !hasParam {
				return paramWithCli, cliUserParamValue
			}

			if paramValue.ParamPosition != meta.ApiPosParam {
				util.Warnln(util.GetMessageWithFourParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIPS, paramWithCli, param, paramWithCli, util.CliName))
			}
			paramValue.ParamPosition = meta.ApiPosParam
			return paramWithCli, cliUserParamValue
		}
	}
	if hasParam {
		return param, paramValue
	}
	return util.NullString, &meta.InputParam{}
}

// 从map中获取cli系统参数的值,带cli-前缀的优先
func GetReservedParamValue(paramMap meta.InputParams, param string) (string, *meta.InputParam) {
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
	return util.NullString, &meta.InputParam{}
}

// 获取入参中的目标系统参数值和其对应的参数名,带cli-前缀的优先;cli-xx和xx同时存在时,提示cli-xx优先使用,同时从map中删除xx
func GetReservedParamAndDeleteRedundant(paramMap meta.InputParams, param string) (string, *meta.InputParam) {
	paramValue, hasParam := paramMap[param]
	paramWithCli, ok := ReservedParamLib[param]
	if ok {
		cliUserParamValue, hasCliParam := paramMap[paramWithCli]
		if hasCliParam {
			if hasParam && paramValue.ParamPosition != meta.ApiPosParam {
				paramValue.ParamPosition = meta.ApiPosParam
				util.Warnln(util.GetMessageWithFourParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIPS, paramWithCli, param, paramWithCli, util.CliName))
				delete(paramMap, param)
			}
			return paramWithCli, cliUserParamValue
		}
	}
	if hasParam {
		return param, paramValue
	}
	return util.NullString, &meta.InputParam{}
}

func FormatPrintWithOutParam(tip, command string) string {
	return fmt.Sprintf(formatWithOutParam, util.SpaceStr+tip, Usage+util.Colon, util.SpaceStr+command)
}

func FormatPrint(format, tip, command, prompt string) string {
	if strings.EqualFold(prompt, Params) {
		return fmt.Sprintf(format, util.SpaceStr+tip, Usage+util.Colon, util.SpaceStr+command, prompt+util.Colon)
	}
	return fmt.Sprintf(format, Description+util.Colon, util.SpaceStr+tip, Usage+util.Colon, util.SpaceStr+command, AvailableOperation+util.Colon)
}

func configureInitHelp(write io.Writer) {
	configureInitCommand := util.CliShortName + " configure init"
	util.WritePrint(write, FormatPrintWithOutParam(util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIPS), configureInitCommand))
}

func GetNonParams() []string {
	return []string{}
}

func GetTemplateListParams() []string {
	return []string{ProfileField, SkipSecureVerify, util.OutputWithCli, util.QueryWithCli, OutputRows, OutputCols, OutputNum, JsonFilter, ReadTimeout, ConnectTimeout}
}

func GetTemplateDownloadParams() []string {
	return []string{TemplateId, DownloadPath, ProfileField, SkipSecureVerify, ReadTimeout, ConnectTimeout}
}

func GetUpdateParams() []string {
	return []string{SkipSecureVerify, ProfileField, ReadTimeout, ConnectTimeout}
}

func GetMetaDownloadParams() []string {
	return []string{SkipSecureVerify, ProfileField, ReadTimeout, ConnectTimeout}
}

func configureSsoHelp(write io.Writer) {
	configureSsoCommand := util.CliShortName + " configure sso"
	util.WritePrint(write, FormatPrint(FormatWithParams, util.GetMessage(util.MSG_CONFIG_SSO_USAGE_TIPS), configureSsoCommand, Params))
	configureHelpParamPrint(GetConfigureSsoParams(), write)
}

// 根据不同的station获取对应的用于configure sso命令的参数
func GetConfigureSsoParams() []string {
	return []string{SkipSecureVerify, ProfileField, ReadTimeout, ConnectTimeout}
}

func configureSetHelp(write io.Writer) {
	configureSetCommand := util.CliShortName + " configure set --cli-profile=profileName --param1=value1 ..."
	util.WritePrint(write, FormatPrint(FormatWithParams, util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIPS), configureSetCommand, Params))
	configureHelpParamPrint(GetConfigureSetParams(), write)
}

// 根据不同的station获取对应的用于configure set命令的参数
func GetConfigureSetParams() []string {
	configureSetParams := []string{ProfileField, Mode, Region, AccessKey, SecretKey, XAuthToken, SecurityToken,
		Lang, SystemProjectId, DomainId, CustomFlag, ReadTimeout, ConnectTimeout, RetryCount, SkipSecureVerify,
		AgDomainName, AgDomainId, AgName, SourceProfile, Offline, AgreePrivacyStatement, Warning}
	configureSetParams = AddDeaParamByStation(configureSetParams)
	return AddSsoParamByStation(configureSetParams)
}

// 根据不同的station添加dea相关参数
func AddDeaParamByStation(params []string) []string {
	if util.IsElemInSlice(util.Station, util.SupportGMStation) {
		// 中国站添加dea相关参数
		return append(params, DeaParams...)
	}
	return params
}

// 根据不同的station添加Sso相关参数
func AddSsoParamByStation(params []string) []string {
	if util.IsElemInSlice(util.Station, util.SupportSsoStation) {
		// 中国站、G42添加Sso相关参数
		return append(params, SsoAuthentication...)
	}
	return params
}

func configureListHelp(write io.Writer) {
	configureListCommand := util.CliShortName + " configure list [--cli-output=table --cli-query=profiles]"
	util.WritePrint(write, FormatPrint(FormatWithParams, util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIPS), configureListCommand, Params))
	configureHelpParamPrint(GetConfigureListParams(), write)
}

// 根据不同的station获取对应的用于configure list命令的参数
func GetConfigureListParams() []string {
	return []string{CustomFlag, util.OutputWithCli, util.QueryWithCli, OutputRows, OutputCols, OutputNum, JsonFilter}
}

func configureShowHelp(write io.Writer) {
	configureShowCommand := util.CliShortName + " configure show [--cli-profile=profileName --cli-output=table --cli-query=[name,mode,accessKeyId,secretAccessKey]]"
	util.WritePrint(write, FormatPrint(FormatWithParams, util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIPS), configureShowCommand, Params))
	configureHelpParamPrint(GetConfigureShowParams(), write)
}

// 根据不同的station获取对应的用于configure show命令的参数
func GetConfigureShowParams() []string {
	return []string{ProfileField, CustomFlag, util.OutputWithCli, util.QueryWithCli, OutputRows, OutputCols, OutputNum, JsonFilter}
}

func configureDeleteHelp(write io.Writer) {
	configureDeleteTip := util.GetMessage(util.MSG_CONFIG_DELETE_USAGE_TIPS)
	configureDeleteCommand := util.CliShortName + " configure delete --cli-profile=profileName"
	util.WritePrint(write, FormatPrint(FormatWithParams, configureDeleteTip, configureDeleteCommand, Params))
	reservedParamOptions := GetSysParamDescTip()
	for _, param := range GetConfigureDeleteParams() {
		if standardParamWithCli, ok := ReservedParamLib[param]; ok {
			param = standardParamWithCli
		}
		if param == ProfileFieldWithCli {
			util.WritePrint(write, "  --%v\n    required    string    %v\n", param, util.GetMessage(util.MSG_PROFILE_USAGE_TIPS))
		} else if util.IsElemInSlice(param, BoolTypeParams) {
			util.WritePrint(write, "  --%v\n    optional    bool      %v\n", param, reservedParamOptions[param])
		} else {
			util.WritePrint(write, "  --%v\n    optional    string    %v\n", param, reservedParamOptions[param])
		}
	}
}

// 根据不同的station获取对应的用于configure delete命令的参数
func GetConfigureDeleteParams() []string {
	return []string{ProfileField, CustomFlag, CustomKey}
}

func configureTestHelp(write io.Writer) {
	configureTestTip := util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIPS)
	configureTestCommand := util.CliShortName + " configure test"
	util.WritePrint(write, FormatPrintWithOutParam(configureTestTip, configureTestCommand))
}

func configureClearHelp(write io.Writer) {
	configureDeleteAllTip := util.GetMessage(util.MSG_CONFIG_CLEAR_USAGE_TIPS)
	configureDeleteAllCommand := util.CliShortName + " configure clear"
	util.WritePrint(write, FormatPrintWithOutParam(configureDeleteAllTip, configureDeleteAllCommand))
}

func configureHelpParamPrint(params []string, write io.Writer) {
	reservedParamOptions := GetSysParamDescTip()
	for _, param := range params {
		if util.IsElemInSlice(param, GetExpiredParams()) {
			continue
		}
		if standardParamWithCli, ok := ReservedParamLib[param]; ok {
			param = standardParamWithCli
		}

		PrintOptionalParamTipWhenHelp(write, param, reservedParamOptions)
	}
}

func GetExpiredParams() []string {
	expiredParams := []string{OutputRows, OutputCols, JsonFilter, OutputRowsWithCli, OutputColsWithCli, JsonFilterWithCli}
	if util.IsElemInSlice(util.Station, util.NoShowPkiTokenStation) {
		expiredParams = append(expiredParams, AgAuthentication...)
		expiredParams = append(expiredParams, []string{XAuthToken, XAuthTokenWithCli}...)
		expiredParams = append(expiredParams, []string{UserName, Password, Domain, UserNameWithCli, PasswordWithCli, DomainWithCli}...)
	}
	return expiredParams
}

// 输出系统命令的参数列表的帮助信息
func PrintOptionalParamTipWhenHelp(write io.Writer, param string, reservedParamOptions map[string]string) {
	if util.IsElemInSlice(param, IntTypeParams) {
		util.WritePrint(write, "  --%v\n    optional    int       %v\n", param, reservedParamOptions[param])
	} else if util.IsElemInSlice(param, BoolTypeParams) {
		util.WritePrint(write, "  --%v\n    optional    bool      %v\n", param, reservedParamOptions[param])
	} else {
		util.WritePrint(write, "  --%v\n    optional    string    %v\n", param, reservedParamOptions[param])
	}
}

// configure级命令的帮助信息
func ConfigureOperationHelp(operation string, write io.Writer) {
	ShowCliInfo(write)
	util.WritePrint(write, "%s%s\n", Description, util.Colon)
	if operationFunc, ok := ConfigureOperationHelpMap[operation]; ok {
		operationFunc(write)
		return
	}
}

// configure帮助信息
func ConfigureHelp(write io.Writer) {
	ShowCliInfo(write)
	configureCommand := util.CliShortName + " configure <operation> --param1=value1 ..."
	util.WritePrint(write, FormatPrint(FormatWithOperations, util.GetMessage(util.MSG_CONFIG_HELP_TIPS), configureCommand, AvailableOperation))
	for _, cmd := range GetConfigureCmd() {
		util.NoteWrite(write, util.SpaceStr+cmd)
	}
}

// 根据不同的station添加dea相关参数
func GetConfigureCmd() []string {
	configureCmd := []string{InitOperation, SetOperation, ListOperation, ShowOperation, DeleteOperation, TestOperation, ClearOperation}
	if util.IsElemInSlice(util.Station, util.SupportSsoStation) {
		configureCmd = append(configureCmd, SsoOperation)
	}
	return configureCmd
}

// 打印版权信息
func ShowCliInfo(write io.Writer) {
	util.WritePrint(write, "\n%s\n\n", fmt.Sprintf(trademark, util.CliName, util.CliVersion, getCopyright()))
}

func getCopyright() string {
	if copyright, ok := util.CopyrightMap[util.Station]; ok {
		return copyright
	}
	return util.NullString
}
