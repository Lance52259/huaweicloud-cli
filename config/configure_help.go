// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package config

import (
    "bytes"
    "fmt"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io"
    "os"
    "strconv"
    "strings"
)

// 返回CLI系统参数的描述信息列表
func GetSysParamDescTip() map[string]string {
    return map[string]string{
        ProfileFieldWithCli:    util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIP),
        ModeWithCli:            util.GetMessageWithOneParam(util.MSG_MODE_USAGE_TIP, BracketSliceToString(ModeList)),
        Debug:                  util.GetMessage(util.MSG_DEBUG_USAGE_TIP),
        Interactive:            util.GetMessage(util.MSG_INTERACTIVE_USAGE_TIP),
        RegionWithCli:          util.GetMessage(util.MSG_REGION_USAGE_TIP),
        SystemProjectIdWithCli: util.GetMessage(util.MSG_PROJECTID_USAGE_TIP),
        Help:                   util.GetMessage(util.MSG_HELP_USAGE_TIP),
        JsonInputWithCli:       util.GetMessage(util.MSG_JSONINPUT_USAGE_TIP),
        OutputColsWithCli:      util.GetMessage(util.MSG_OUTPUT_COLS_USAGE_TIP),
        OutputRowsWithCli:      util.GetMessage(util.MSG_OUTPUT_ROWS_USAGE_TIP),
        OutputNumWithCli:       util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIP),
        AccessKeyWithCli:       util.GetMessageWithOneParam(util.MSG_OUTPUT_ACCESSKEY_USAGE_TIP, util.CliShortName),
        SecretKeyWithCli:       util.GetMessageWithOneParam(util.MSG_OUTPUT_SECRETKEY_USAGE_TIP, util.CliShortName),
        UserNameWithCli:        util.GetMessage(util.MSG_OUTPUT_USERNAME_USAGE_TIP),
        PasswordWithCli:        util.GetMessage(util.MSG_OUTPUT_PASSWORD_USAGE_TIP),
        DomainWithCli:          util.GetMessage(util.MSG_OUTPUT_DOMAIN_USAGE_TIP),
        DomainIdWithCli:        util.GetMessage(util.MSG_OUTPUT_DOMAINID_USAGE_TIP),
        LangWithCli:            util.GetMessageWithOneParam(util.MSG_LANG_USAGE_TIP, BracketSliceToString(LangList)),
        SecurityTokenWithCli:   util.GetMessage(util.MSG_SECURITY_TOKEN_USAGE_TIP),
        XAuthTokenWithCli:      util.GetMessage(util.MSG_X_AUTH_TOKEN_USAGE_TIP),
        ReadTimeoutWithCli:     util.GetMessageWithTwoParam(util.MSG_READ_TIMEOUT_USAGE_TIP, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultReadTimeout)),
        ConnectTimeoutWithCli:  util.GetMessageWithTwoParam(util.MSG_CONNECT_TIMEOUT_USAGE_TIP, strconv.Itoa(MinTimeout), strconv.Itoa(DefaultConnectTimeout)),
        DryRun:                 util.GetMessage(util.MSG_DRYRUN_USAGE_TIP),
        RetryCountWithCli:      util.GetMessageWithThreeParam(util.MSG_RETRY_COUNT_USAGE_TIP, strconv.Itoa(MinRetryCount), strconv.Itoa(MaxRetryCount), strconv.Itoa(MinRetryCount)),
        Level:                  util.GetMessageWithOneParam(util.MSG_LOG_LEVEL_USAGE_TIP, BracketSliceToString(LevelList)),
        MaxFileSize:            util.GetMessage(util.MSG_LOG_MAX_FILE_SIZE_USAGE_TIP),
        MaxFileNum:             util.GetMessage(util.MSG_LOG_MAX_FILE_NUM_USAGE_TIP),
        RetentionPeriod:        util.GetMessage(util.MSG_LOG_RETENTION_PERIOD_USAGE_TIP),
        JsonFilterWithCli:      util.GetMessage(util.MSG_JSON_FILTER_USAGE_TIP),
        TemplateId:             util.GetMessage(util.MSG_TEMPLATE_ID_USAGE_TIP),
        DownloadPath:           util.GetMessage(util.MSG_TEMPLATE_DOWNLOADPATH_USAGE_TIP),
        CustomFlagWithCli:      util.GetMessage(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIP),
        CustomKeyWithCli:       util.GetMessage(util.MSG_CUSTOM_PARAM_KEY_USAGE_TIP),
        SkipSecureVerify:       util.GetMessage(util.MSG_SKIP_SECURE_VERIFY_USAGE_TIP),
        OutputWithCli:          util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIP, BracketSliceToString(OutputFormatList)),
        QueryWithCli:           util.GetMessage(util.MSG_QUERY_USAGE_TIP),
        AgencyDomainId:         util.GetMessage(util.MSG_AGENCY_DOMAIN_ID_USAGE_TIP),
        AgencyDomainName:       util.GetMessage(util.MSG_AGENCY_DOMAIN_NAME_USAGE_TIP),
        AgencyName:             util.GetMessage(util.MSG_AGENCY_NAME_USAGE_TIP),
        SourceProfile:          util.GetMessage(util.MSG_SOURCE_PROFILE_USAGE_TIP),
        Offline:                util.GetMessageWithOneParam(util.MSG_OFFLINE_USAGE_TIP, BracketSliceToString(OfflineList)),
    }
}

// 将字符串数组转为[aa|bb|cc]格式的字符串
func BracketSliceToString(list []string) string {
    var buffer bytes.Buffer
    buffer.WriteString(util.LeftBracket)
    buffer.WriteString(strings.Join(list, util.VerticalLine))
    buffer.WriteString(util.RightBracket)
    return buffer.String()
}

// 判断是否存在该路径
func IsPathExist(paths ...string) bool {
    for _, path := range paths {
        if _, err := os.Stat(path); !os.IsNotExist(err) {
            if err != nil {
                util.CLIDebug("Failed to check whether the file path exists.")
            }
            return true
        }
    }
    return false
}

// 判断map中某个key是否存在及它的值是否为空
func IsKeyEmpty(paramMap map[string]string, targetParam string) bool {
    paramValue, ok := paramMap[targetParam]
    return !ok || paramValue == util.NullString
}

// 查看传入的参数中是否有目标参数中的任何一个
func AnyTargetParamExist(targetParam []string, authParams meta.UserParams) bool {
    for _, v := range targetParam {
        reservedParamKey, _ := GetReservedParamValue(authParams, v)
        if reservedParamKey != util.NullString {
            return true
        }
    }
    return false
}

// 从map中获取cli系统参数的值,带cli-前缀的优先,cli-xx和xx同时存在时,提示cli-xx优先使用
func GetReservedParamValueAndWarning(paramMap meta.UserParams, param string, isAutoComplete bool) (string, *meta.UserParamValue) {
    userParamValue, hasParam := paramMap[param]
    paramWithCli, ok := ReservedParamLib[param]
    if ok {
        cliUserParamValue, hasCliParam := paramMap[paramWithCli]
        if hasCliParam {
            if !hasParam {
                return paramWithCli, cliUserParamValue
            }

            if userParamValue.ParamType != meta.ApiTypeParam {
                util.Warnln(util.GetMessageWithFourParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIP, paramWithCli, param, paramWithCli, util.CliName))
            }
            userParamValue.ParamType = meta.ApiTypeParam
            return paramWithCli, cliUserParamValue
        }
    }
    if hasParam {
        return param, userParamValue
    }
    return util.NullString, &meta.UserParamValue{}
}

// 从map中获取cli系统参数的值,带cli-前缀的优先
func GetReservedParamValue(paramMap meta.UserParams, param string) (string, *meta.UserParamValue) {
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
    return util.NullString, &meta.UserParamValue{}
}

// 获取入参中的目标系统参数值和其对应的key,带cli-前缀的优先;cli-xx和xx同时存在时,提示cli-xx优先使用,同时从map中删除xx
func getReservedParamAndDeleteRedundant(paramMap meta.UserParams, param string) (string, *meta.UserParamValue) {
    userParamValue, hasParam := paramMap[param]
    paramWithCli, ok := ReservedParamLib[param]
    if ok {
        cliUserParamValue, hasCliParam := paramMap[paramWithCli]
        if hasCliParam {
            if hasParam && userParamValue.ParamType != meta.ApiTypeParam {
                userParamValue.ParamType = meta.ApiTypeParam
                util.Warnln(util.GetMessageWithFourParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIP, paramWithCli, param, paramWithCli, util.CliName))
                delete(paramMap, param)
            }
            return paramWithCli, cliUserParamValue
        }
    }
    if hasParam {
        return param, userParamValue
    }
    return util.NullString, &meta.UserParamValue{}
}

func FormatPrintWithOutParam(tip, command string) string {
    return fmt.Sprintf(formatWithOutParam, util.SpaceStr+tip, Usage+Colon, util.SpaceStr+command)
}

func FormatPrint(format, tip, command, prompt string) string {
    if strings.EqualFold(prompt, Params) {
        return fmt.Sprintf(format, util.SpaceStr+tip, Usage+Colon, util.SpaceStr+command, prompt+Colon)
    }
    return fmt.Sprintf(format, Description+Colon, util.SpaceStr+tip, Usage+Colon, util.SpaceStr+command, AvailableOperation+Colon)

}

func configureInitHelp(write io.Writer) {
    configureInitTip := util.GetMessage(util.MSG_CONFIG_INIT_USAGE_TIP)
    configureInitCommand := util.CliShortName + " configure init"
    fmt.Fprint(write, FormatPrintWithOutParam(configureInitTip, configureInitCommand))
}

func configureSetHelp(write io.Writer) {
    configureSetTip := util.GetMessage(util.MSG_CONFIG_SET_USAGE_TIP)
    configureSetCommand := util.CliShortName + " configure set --cli-profile=profileName --param1=value1 ..."
    util.WritePrint(write, FormatPrint(FormatWithParams, configureSetTip, configureSetCommand, Params))
    configureHelpParamPrint(ConfigureSetParams, write)
}

func configureListHelp(write io.Writer) {
    configureListTip := util.GetMessage(util.MSG_CONFIG_LIST_USAGE_TIP)
    configureListCommand := util.CliShortName + " configure list [--cli-output=table --cli-query=profiles]"
    util.WritePrint(write, FormatPrint(FormatWithParams, configureListTip, configureListCommand, Params))
    configureHelpParamPrint(ConfigureListParams, write)
}

func configureShowHelp(write io.Writer) {
    configureShowTip := util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP)
    configureShowCommand := util.CliShortName + " configure show [--cli-profile=profileName --cli-output=table --cli-query=[name,mode,accessKeyId,secretAccessKey]]"
    fmt.Fprint(write, FormatPrint(FormatWithParams, configureShowTip, configureShowCommand, Params))
    configureHelpParamPrint(ConfigureShowParams, write)
}

func configureDeleteHelp(write io.Writer) {
    configureDeleteTip := util.GetMessage(util.MSG_CONFIG_DELETE_USAGE_TIP)
    configureDeleteCommand := util.CliShortName + " configure delete --cli-profile=profileName"
    fmt.Fprint(write, FormatPrint(FormatWithParams, configureDeleteTip, configureDeleteCommand, Params))
    reservedParamOptions := GetSysParamDescTip()
    for _, param := range ConfigureDeleteParams {
        if standardParamWithCli, ok := ReservedParamLib[param]; ok {
            param = standardParamWithCli
        }
        if param == ProfileFieldWithCli {
            util.WritePrint(write, "  --%v\n    required    string    %v\n", param, util.GetMessage(util.MSG_PROFILE_USAGE_TIP))
        } else if util.IsElemInSlice(param, BoolTypeParams) {
            util.WritePrint(write, "  --%v\n    optional    bool      %v\n", param, reservedParamOptions[param])
        } else {
            util.WritePrint(write, "  --%v\n    optional    string    %v\n", param, reservedParamOptions[param])
        }
    }
}

func configureTestHelp(write io.Writer) {
    configureTestTip := util.GetMessage(util.MSG_CONFIG_TEST_USAGE_TIP)
    configureTestCommand := util.CliShortName + " configure test"
    fmt.Fprint(write, FormatPrintWithOutParam(configureTestTip, configureTestCommand))
}

func configureClearHelp(write io.Writer) {
    configureDeleteAllTip := util.GetMessage(util.MSG_CONFIG_CLEAR_USAGE_TIP)
    configureDeleteAllCommand := util.CliShortName + " configure clear"
    fmt.Fprint(write, FormatPrintWithOutParam(configureDeleteAllTip, configureDeleteAllCommand))
}

func configureHelpParamPrint(params []string, write io.Writer) {
    reservedParamOptions := GetSysParamDescTip()
    for _, param := range params {
        if util.IsElemInSlice(param, ExpiredParams) {
            continue
        }
        if standardParamWithCli, ok := ReservedParamLib[param]; ok {
            param = standardParamWithCli
        }

        // g42环境暂不支持在线模式，执行help命令时屏蔽cli-offline参数
        if param == Offline && IsG42Environment() {
            continue
        }

        PrintCliParamTipWhenHelp(write, param, reservedParamOptions)
    }
}

// 输出系统命令的参数列表的帮助信息
func PrintCliParamTipWhenHelp(write io.Writer, param string, reservedParamOptions map[string]string) {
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
    util.WritePrint(write, "%s%s\n", Description, Colon)
    if operationFunc, ok := ConfigureOperationHelpMap[operation]; ok {
        operationFunc(write)
        return
    }
}

// configure帮助信息
func ConfigureHelp(write io.Writer) {
    ShowCliInfo(write)
    configureTip := util.GetMessage(util.MSG_CONFIG_HELP_TIP)
    configureCommand := util.CliShortName + " configure <operation> --param1=value1 ..."
    fmt.Fprint(write, FormatPrint(FormatWithOperations, configureTip, configureCommand, AvailableOperation))
    for _, cmd := range ConfigureCmd {
        util.NoteWrite(write, util.SpaceStr+cmd)
    }
}

// 打印版权信息
func ShowCliInfo(write io.Writer) {
    if IsG42Environment() {
        util.WritePrint(write, "\n%s\n\n", fmt.Sprintf(trademark, util.CliName, util.CliVersion, "g42cloud"))
    } else {
        util.WritePrint(write, "\n%s\n\n", fmt.Sprintf(trademark, "KooCLI(Koo Command Line Interface)", util.CliVersion, "huaweicloud"))
    }
}

// 返回是否为伙伴云环境
func IsG42Environment() bool {
    return meta.Environment == meta.G42GammaEnvironment
}
