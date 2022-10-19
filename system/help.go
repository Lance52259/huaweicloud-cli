// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package system

import (
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
)

// 输出meta命令的帮助信息
func metaCmdHelp(write io.Writer) {
	config.ShowCliInfo(write)
	completeTip := util.GetMessage(util.MSG_META_USAGE_TIP)
	completeCommand := util.CliShortName + " meta <operation>"
	fmt.Fprint(write, config.FormatPrint(config.FormatWithOperations, completeTip, completeCommand, config.AvailableOperation))
	for _, command := range config.MetaCmd {
		util.NoteWrite(write, util.SpaceStr+command)
	}
}

// meta命令级帮助信息
func metaOperationHelp(operation string, write io.Writer) {
	config.ShowCliInfo(write)
	util.WritePrint(write, "%s%s\n", config.Description, util.Colon)
	if operationFunc, ok := metaOperationHelpMap[operation]; ok {
		operationFunc(write)
	}
}

// 打印meta clear命令的帮助信息
func metaClearHelp(write io.Writer) {
	metaClearTip := util.GetMessage(util.MSG_META_CLEAR_USAGE_TIP)
	metaClearCommand := util.CliShortName + " meta clear"
	fmt.Fprint(write, config.FormatPrintWithOutParam(metaClearTip, metaClearCommand))
}

// 打印meta download命令的帮助信息
func metaDownloadHelp(write io.Writer) {
	metaDownloadTip := util.GetMessage(util.MSG_META_DOWNLOAD_USAGE_TIP)
	metaDownloadCommand := util.CliShortName + " meta download [--" + config.ProfileFieldWithCli + "=profileName --" + config.SkipSecureVerify + "=false]"
	fmt.Fprint(write, config.FormatPrint(config.FormatWithParams, metaDownloadTip, metaDownloadCommand, config.Params))
	reservedParamOptions := config.GetSysParamDescTip()
	for _, param := range config.MetaDownloadParams {
		if standardParamWithCli, ok := config.ReservedParamLib[param]; ok {
			param = standardParamWithCli
		}
		config.PrintCliParamTipWhenHelp(write, param, reservedParamOptions)
	}
}

// update命令的帮助信息
func updateOperationHelp(ctx *model.Context) {
	config.ShowCliInfo(ctx.Write)
	util.WritePrint(ctx.Write, "%s%s\n", config.Description, util.Colon)
	updateTip := util.GetMessageWithOneParam(util.MSG_UPDATE_USAGE_TIP, util.CliName)
	updateCommand := util.CliShortName + " update [--" + config.ProfileFieldWithCli + "=profileName --" + config.SkipSecureVerify + "=false]"
	fmt.Fprint(ctx.Write, config.FormatPrint(config.FormatWithParams, updateTip, updateCommand, config.Params))
	reservedParamOptions := config.GetSysParamDescTip()
	for _, param := range config.UpdateParams {
		if standardParamWithCli, ok := config.ReservedParamLib[param]; ok {
			param = standardParamWithCli
		}
		config.PrintCliParamTipWhenHelp(ctx.Write, param, reservedParamOptions)
	}
}

// 打印version命令的帮助信息
func versionOperationHelp(ctx *model.Context) {
	config.ShowCliInfo(ctx.Write)
	util.WritePrint(ctx.Write, "%s%s\n", config.Description, util.Colon)
	versionTip := util.GetMessage(util.MSG_VERSION_USAGE_TIP)
	fmt.Fprint(ctx.Write, config.FormatPrintWithOutParam(versionTip, fmt.Sprintf("%s version", util.CliShortName)))
}

// 自动补全级命令帮助信息
func autoCompleteOperationHelp(operation string, write io.Writer) {
	config.ShowCliInfo(write)
	util.WritePrint(write, "%s%s\n", config.Description, util.Colon)
	if operationFunc, ok := autoCompleteOperationHelpMap[operation]; ok {
		operationFunc(write)
	}
}

func autoCompleteOnHelp(write io.Writer) {
	completeOnTip := util.GetMessage(util.MSG_AUTO_COMPLETE_ON_USAGE_TIP)
	completeOnCommand := util.CliShortName + " auto-complete on"
	fmt.Fprint(write, config.FormatPrintWithOutParam(completeOnTip, completeOnCommand))
}

func autoCompleteOffHelp(write io.Writer) {
	completeOffTip := util.GetMessage(util.MSG_AUTO_COMPLETE_OFF_USAGE_TIP)
	completeOffCommand := util.CliShortName + " auto-complete off"
	fmt.Fprint(write, config.FormatPrintWithOutParam(completeOffTip, completeOffCommand))
}

// 模板帮助信息
func templateHelp(write io.Writer) {
	config.ShowCliInfo(write)
	templateTip := util.GetMessage(util.MSG_TEMPLATE_HELP_TIP)
	templateCommand := util.CliShortName + " template <operation> --param1=value1 ..."
	fmt.Fprint(write, config.FormatPrint(config.FormatWithOperations, templateTip, templateCommand, config.AvailableOperation))
	for _, cmd := range config.TemplateCmd {
		util.NoteWrite(write, util.SpaceStr+cmd)
	}
}

// 模板子命令的帮助信息
func templateOperationHelp(operation string, write io.Writer) {
	config.ShowCliInfo(write)
	util.WritePrint(write, "%s%s\n", config.Description, util.Colon)
	if operationFunc, ok := templateOperationHelpMap[operation]; ok {
		operationFunc(write)
	}
}

func templateListHelp(write io.Writer) {
	templateListTip := util.GetMessage(util.MSG_TEMPLATE_LIST_USAGE_TIP)
	templateListCommand := util.CliShortName + " template list [--cli-output=table --cli-query=templates]"
	fmt.Fprint(write, config.FormatPrint(config.FormatWithParams, templateListTip, templateListCommand, config.Params))
	printTemplateParamHelp(write, config.TemplateListParams)
}

// 打印template命令帮助信息中的参数
func printTemplateParamHelp(write io.Writer, templateParams []string) {
	reservedParamOptions := config.GetSysParamDescTip()
	for _, param := range templateParams {
		if util.IsElemInSlice(param, config.ExpiredParams) {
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

func templateDownloadHelp(write io.Writer) {
	templateDownloadTip := util.GetMessage(util.MSG_TEMPLATE_DOWNLOAD_USAGE_TIP)
	templateDownloadCommand := util.CliShortName + " template download --template-id=templateId [--download-path=downloadPath]"
	fmt.Fprint(write, config.FormatPrint(config.FormatWithParams, templateDownloadTip, templateDownloadCommand, config.Params))
	printTemplateParamHelp(write, config.TemplateDownloadParams)
}
