// Package system
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2024. All rights reserved.
package system

import (
	"hwcloudcli/config"
	"hwcloudcli/util"
	"io"
)

// 输出meta命令的帮助信息
func metaCmdHelp(write io.Writer) {
	metaCommand := util.CliShortName + " meta <operation>"
	config.FormatPrintOperationHelp(write, util.GetMessage(util.MSG_META_USAGE_TIPS), metaCommand, config.MetaCmd)
}

// meta命令级帮助信息
func metaOperationHelp(operation string, write io.Writer) {
	if operationFunc, ok := metaOperationHelpMap[operation]; ok {
		operationFunc(write)
	}
}

// 打印meta clear命令的帮助信息
func metaClearHelp(write io.Writer) {
	metaClearTip := util.GetMessage(util.MSG_META_CLEAR_USAGE_TIPS)
	metaClearCommand := util.CliShortName + " meta clear"
	config.FormatPrintWithOutParamHelp(write, metaClearTip, metaClearCommand)
}

// 打印meta download命令的帮助信息
func metaDownloadHelp(write io.Writer) {
	metaDownloadTip := util.GetMessage(util.MSG_META_DOWNLOAD_USAGE_TIPS)
	metaDownloadCommand := util.CliShortName + " meta download [--" + config.ProfileParam + "=profileName --" + config.SkipSecureVerify + "=false]"
	config.FormatPrintHasParamHelp(write, metaDownloadTip, metaDownloadCommand)
	reservedParamOptions := config.GetSysParamDescTip()
	for _, param := range config.GetMetaDownloadParams() {
		if standardParamWithCli, ok := config.ReservedParamLib[param]; ok {
			param = standardParamWithCli
		}
		config.PrintOptionalParamTipWhenHelp(write, param, reservedParamOptions)
	}
}

// update命令的帮助信息
func updateOperationHelp(write io.Writer) {
	updateCommand := util.CliShortName + " update [--" + config.ProfileParam + "=profileName --" + config.SkipSecureVerify + "=false]"
	config.FormatPrintHasParamHelp(write, util.GetMessageWithOneParam(util.MSG_UPDATE_USAGE_TIPS, util.CliName), updateCommand)
	reservedParamOptions := config.GetSysParamDescTip()
	for _, param := range config.GetUpdateParams() {
		if standardParamWithCli, ok := config.ReservedParamLib[param]; ok {
			param = standardParamWithCli
		}
		config.PrintOptionalParamTipWhenHelp(write, param, reservedParamOptions)
	}
}

// 打印version命令的帮助信息
func versionOperationHelp(write io.Writer) {
	versionCommand := util.CliShortName + " version"
	config.FormatPrintWithOutParamHelp(write, util.GetMessage(util.MSG_VERSION_USAGE_TIPS), versionCommand)
}

// 自动补全帮助信息
func autoCompleteHelp(write io.Writer) {
	completeDescription := util.GetMessage(util.MSG_AUTO_COMPLETE_HELP_TIPS)
	completeCommand := util.CliShortName + " auto-complete <operation>"
	config.FormatPrintOperationHelp(write, completeDescription, completeCommand, config.CompleteCmd)
}

// 自动补全级命令帮助信息
func autoCompleteOperationHelp(operation string, write io.Writer) {
	if operationFunc, ok := autoCompleteOperationHelpMap[operation]; ok {
		operationFunc(write)
	}
}

func autoCompleteOnHelp(write io.Writer) {
	completeOnDescription := util.GetMessage(util.MSG_AUTO_COMPLETE_ON_USAGE_TIPS)
	completeOnCommand := util.CliShortName + " auto-complete on"
	config.FormatPrintWithOutParamHelp(write, completeOnDescription, completeOnCommand)
}

func autoCompleteOffHelp(write io.Writer) {
	completeOffDescription := util.GetMessage(util.MSG_AUTO_COMPLETE_OFF_USAGE_TIPS)
	completeOffCommand := util.CliShortName + " auto-complete off"
	config.FormatPrintWithOutParamHelp(write, completeOffDescription, completeOffCommand)
}

// 模板帮助信息
func templateHelp(write io.Writer) {
	templateDescription := util.GetMessage(util.MSG_TEMPLATE_HELP_TIPS)
	templateCommand := util.CliShortName + " template <operation> --param1=value1 ..."
	config.FormatPrintOperationHelp(write, templateDescription, templateCommand, config.TemplateCmd)
}

// 模板子命令的帮助信息
func templateOperationHelp(operation string, write io.Writer) {
	if operationFunc, ok := templateOperationHelpMap[operation]; ok {
		operationFunc(write)
	}
}

func templateListHelp(write io.Writer) {
	templateListDescription := util.GetMessage(util.MSG_TEMPLATE_LIST_USAGE_TIPS)
	templateListCommand := util.CliShortName + " template list [--cli-output=table --cli-query=templates]"
	config.FormatPrintHasParamHelp(write, templateListDescription, templateListCommand)
	printTemplateParamHelp(write, config.GetTemplateListParams())
}

func templateDownloadHelp(write io.Writer) {
	templateDownloadDescription := util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_USAGE_TIPS)
	templateDownloadCommand := util.CliShortName + " template download --template-id=templateId [--download-path=downloadPath]"
	config.FormatPrintHasParamHelp(write, templateDownloadDescription, templateDownloadCommand)
	printTemplateParamHelp(write, config.GetTemplateDownloadParams())
}

// 打印template命令帮助信息中的参数
func printTemplateParamHelp(write io.Writer, templateParams []string) {
	reservedParamOptions := config.GetSysParamDescTip()
	for _, param := range templateParams {
		if util.IsElemInSlice(param, config.GetExpiredParams()) {
			continue
		}
		if paramWithCli, ok := config.ReservedParamLib[param]; ok {
			param = paramWithCli
		}
		if param == config.TemplateId {
			util.WritePrint(write, "  --%v\n    required    string    %v\n", param, reservedParamOptions[param])
		} else if util.IsElemInSlice(param, config.BoolTypeParams) {
			util.WritePrint(write, "  --%v\n    optional    bool      %v\n", param, reservedParamOptions[param])
		} else if util.IsElemInSlice(param, config.IntTypeParams) {
			util.WritePrint(write, "  --%v\n    optional    int       %v\n", param, reservedParamOptions[param])
		} else {
			util.WritePrint(write, "  --%v\n    optional    string    %v\n", param, reservedParamOptions[param])
		}
	}
}

// LogOperationHelp 日志帮助信息
func LogOperationHelp(write io.Writer) {
	logCommand := util.CliShortName + " log <operation>"
	config.FormatPrintOperationHelp(write, util.GetMessage(util.MSG_LOG_HELP_TIPS), logCommand, config.LogCmd)
}

// LogDetailOperationHelp 日志命令级帮助信息
func LogDetailOperationHelp(operation string, write io.Writer) {
	if operationFunc, ok := logOperationHelpMap[operation]; ok {
		operationFunc(write)
		return
	}
}

func logSetHelp(write io.Writer) {
	logSetTip := util.GetMessage(util.MSG_LOG_SET_USAGE_TIPS)
	logSetCommand := util.CliShortName + " log set --level=info --param1=value1 ..."
	config.FormatPrintHasParamHelp(write, logSetTip, logSetCommand)
	reservedParamOptions := config.GetSysParamDescTip()
	for _, param := range config.GetLogSetParams() {
		if util.IsElemInSlice(param, config.IntTypeParams) {
			util.WritePrint(write, "  --%v\n    optional    int       %v\n", param, reservedParamOptions[param])
		} else {
			util.WritePrint(write, "  --%v\n    optional    string    %v\n", param, reservedParamOptions[param])
		}
	}
}

func logShowHelp(write io.Writer) {
	logShowTip := util.GetMessage(util.MSG_LOG_SHOW_USAGE_TIPS)
	logShowCommand := util.CliShortName + " log show"
	config.FormatPrintWithOutParamHelp(write, logShowTip, logShowCommand)
}
