// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2026. All rights reserved.
package cli

import (
	"bytes"
	"fmt"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
	"io"
	"sort"
	"strconv"
	"strings"
)

func optionHelp(write io.Writer, flag bool) {
	params := commonOptionsForHelp
	if flag {
		params = getSysParams()
		util.WritePrint(write, "%s\n", util.GetMessage(util.MSG_OPTIONS_TIPS))
	} else {
		util.WritePrint(write, "%s\n", util.GetMessage(util.MSG_COMMON_OPTIONS_TIPS))
	}
	reservedParamOptions := config.GetSysParamDescTip()

	for _, param := range params {
		if util.IsElemInSlice(param, config.GetExpiredParams()) {
			continue
		}
		val, ok := reservedParamOptions[param]
		if !ok {
			val = param
		}
		for i, m := range strings.Split(val, util.NewlineSeparator) {
			if i == 0 {
				util.NoteWithOutLineWrap(write, fmt.Sprintf("  %-26s", util.ParamPrefix+param))
			} else {
				util.NoteWithOutLineWrap(write, fmt.Sprintf("  %-26s", util.NullString))
			}
			util.WritePrint(write, "%s\n", m)
		}
	}
}

// 构建不同站点支持的系统参数
func getSysParams() []string {
	if util.IsElemInSlice(util.Station, util.NoSupportAccountStation) {
		// 移动云不支持account认证相关参数
		return []string{util.Help, util.Debug, util.DryRun, util.Skeleton, config.Interactive, config.RegionParam,
			config.EndpointParam, config.AccessKeyParam, config.SecretKeyParam, config.XAuthTokenParam,
			config.SecurityTokenParam, config.DomainIdParam, config.ProjectIdParam,
			config.ProfileParam, config.ModeParam, config.JsonInputParam, config.ConnectTimeoutParam,
			config.ReadTimeoutParam, config.RetryCountParam, config.OutputParam, util.QueryParam, util.OutputNumParam,
			config.SkipSecureVerify, config.AgDomainId, config.AgDomainName, config.AgName, config.SourceProfile,
			config.WaiterParam, config.AuthTypeParam, config.XProjectIdParam}
	}
	return []string{util.Help, util.Debug, util.DryRun, util.Skeleton, config.Interactive, config.RegionParam,
		config.EndpointParam, config.AccessKeyParam, config.SecretKeyParam, config.XAuthTokenParam,
		config.SecurityTokenParam, config.UserNameParam, config.PasswordParam, config.DomainParam, config.DomainIdParam,
		config.ProjectIdParam, config.ProfileParam, config.ModeParam, config.JsonInputParam, config.ConnectTimeoutParam,
		config.ReadTimeoutParam, config.RetryCountParam, config.OutputParam, util.QueryParam, util.OutputNumParam,
		config.SkipSecureVerify, config.AgDomainId, config.AgDomainName, config.AgName, config.SourceProfile,
		config.WaiterParam, config.AuthTypeParam, config.XProjectIdParam}
}

// 提示可用服务列表
func displayAvailableServices(ctx *model.Context) {
	util.WritePrint(ctx.Write, "%s\n", util.GetMessage(util.MSG_AVAILABLE_SERVICES_TIPS))
	serviceDefinitionList, err := resource.GetAllServices(ctx.Command.Conf.Configuration.Offline)
	if err != nil {
		util.Errorln(err)
		return
	}
	services := removeDupService(serviceDefinitionList)
	sort.Strings(services)
	if err = sliceColumnPrint(services); err != nil {
		for _, serviceStr := range services {
			util.WritePrint(ctx.Write, "%s%s\n", util.SpaceStr, serviceStr)
		}
	}
}

// SystemHelp 系统级帮助信息
func SystemHelp(ctx *model.Context) {
	config.ShowCliInfo(ctx.Write)
	if !ctx.Command.GetHelp() {
		printLogo(ctx.Write)
	}
	tip := util.GetMessage(util.MSG_USAGE_TIPS)
	command := util.SpaceStr + util.CliShortName + " [options] <service> <operation> [--param1=paramValue1 --param2=paramValue2  ...]"
	simple := util.GetMessage(util.MSG_SIMPLE_TIPS)
	simpleDetail := util.SpaceStr + util.CliShortName + " ECS NovaListServers --cli-region=xxx"
	util.WritePrint(ctx.Write, "%s\n%s\n\n%s\n%s\n\n", tip, command, simple, simpleDetail)

	if ctx.Command.GetHelp() {
		optionHelp(ctx.Write, ctx.Command.GetHelp())
		util.WritePrint(ctx.Write, "\n%s\n", util.GetMessage(util.MSG_SYSTEM_COMMAND_TIPS))
		for _, systemCommandSuggest := range buildSystemCommandSuggest() {
			util.NoteWithOutLineWrap(ctx.Write, fmt.Sprintf("  %-20s", systemCommandSuggest.Text))
			util.WritePrint(ctx.Write, fmt.Sprintf("%s\n", systemCommandSuggest.Description))
		}
		util.WritePrint(ctx.Write, util.NewlineSeparator)
		displayAvailableServices(ctx)
	} else {
		util.WritePrint(ctx.Write, "%s\n", util.GetMessage(util.MSG_SYSTEM_COMMAND_TIPS))
		util.NoteWrite(ctx.Write, util.SpaceStr+strings.Join(model.GetSysCommand(), util.OneSpaceStr+util.VerticalLine+util.OneSpaceStr)+util.NewlineSeparator)
		optionHelp(ctx.Write, ctx.Command.GetHelp())
		util.WritePrint(ctx.Write, "%s", util.NewlineSeparator)
		displayAvailableServices(ctx)
		util.WritePrint(ctx.Write, "%s", util.NewlineSeparator)
		util.InfoWrite(ctx.Write, util.GetMessageWithOneParam(util.MSG_CONFIGURE_INIT_FIRST_TIPS, util.CliShortName))
		util.WritePrint(ctx.Write, "%s", util.NewlineSeparator)
		util.InfoWrite(ctx.Write, util.GetMessageWithThreeParam(util.MSG_CLI_HELP_TIPS, util.CliShortName, util.CliName, util.CliShortName))
	}
	util.InfoWrite(ctx.Write, fmt.Sprintf("\n%s\n", util.GetMessageWithOneParam(util.MSG_GET_MORE_INFORMATION_TIPS, util.GetSupportUrl(util.HomeSupport))))
}

// 打印logo
func printLogo(write io.Writer) {
	if printLogoFunc, ok := util.PrintLogoFuncMap[util.Station]; ok {
		printLogoFunc(write)
	}
}

// 判断句尾是否有句号
func hasEndSymbol(line string) bool {
	return strings.HasSuffix(line, util.Separator) || strings.HasSuffix(line, "。")
}

func getUsage(param common.InnerParam, serviceCategory, symbol string) string {
	usageArr := strings.Split(strings.Trim(param.Usage, util.NewlineSeparator), util.NewlineSeparator)
	var usage bytes.Buffer
	var buffer bytes.Buffer
	for index, desc := range usageArr {
		buffer.Reset()
		desc = strings.TrimSpace(desc)
		if desc == util.NullString || desc == ">" {
			continue
		}
		if index == 0 {
			buffer.WriteString(desc)
			if !hasEndSymbol(desc) {
				buffer.WriteString(symbol)
			}
			buffer.WriteString(additionalInfoForUsage(param))
		} else {
			buffer.WriteString(util.FourSpaceStr + desc)
		}
		usage.WriteString(buffer.String())
		if index < len(usageArr)-1 {
			usage.WriteString(util.NewlineSeparator)
		}
	}
	paramUsage := usage.String()
	if isNeedChangeDescription(param, serviceCategory) {
		if paramUsage != util.NullString && !hasEndSymbol(paramUsage) {
			paramUsage += symbol
		}
		paramUsage += getRegionOrProjectUsage(config.ProjectIdParam)
	}
	return paramUsage
}

// 给参数的描述信息添加附加信息:以 [ax|bx|cx] 格式列举参数的枚举取值;当参数名称中有数组占位符或自定义参数的占位符时,提示参数的输入格式
func additionalInfoForUsage(param common.InnerParam) string {
	message := util.NullString
	name := param.GetParamName()
	if len(param.EnumValue) > 0 {
		message += util.LeftBracket
		for index, enum := range param.EnumValue {
			enum, err := util.InterfaceToString(name, enum)
			if err != nil {
				continue
			}
			message += enum
			if index < len(param.EnumValue)-1 {
				message += util.VerticalLine
			}
		}
		message += util.RightBracket
	}
	if util.IsElemInSlice(util.ParamObject, param.Name) || util.IsElemInSlice(util.ParamArray, param.Name) {
		formatStr := util.NullString
		objectIndex := 1
		for index, split := range param.Name {
			if split == util.ParamObject {
				formatStr += objectParamPlaceholder + strconv.Itoa(objectIndex)
				objectIndex++
			} else if split == util.ParamArray {
				formatStr += itemInitIndex
			} else {
				formatStr += split
			}
			if index < len(param.Name)-1 {
				formatStr += util.Separator
			}
		}
		if message != util.NullString {
			return message + util.OneSpaceStr + util.GetMessageWithOneParam(util.MSG_PARAM_OBJECT_FORMAT_TIPS, formatStr)
		}
		return util.GetMessageWithOneParam(util.MSG_PARAM_OBJECT_FORMAT_TIPS, formatStr)
	}
	return message
}

func getRequired(param common.InnerParam) string {
	if param.Required {
		return "required"
	}
	return "optional"
}

func getRegionOrProjectUsage(name string) string {
	if name == config.ProjectIdParam {
		return util.GetMessage(util.MSG_PROJECT_ID_TIPS)
	}
	return util.GetMessage(util.MSG_REGION_ID_TIPS)
}

// AssociationService 当operation无效时给出关联性的提示
func AssociationService(write io.Writer, cmd *model.Command, operations *resource.OperationList) {
	if operations == nil || operations.ApiList == nil || len(operations.ApiList) == 0 {
		return
	}
	split := strings.Split(cmd.Operation, util.RefSeparator)
	var serviceParamSlice []string
	for apiName, opeDef := range operations.ApiList {
		if !strings.Contains(apiName, strings.ToLower(split[0])) {
			continue
		}
		if !cmd.IsMultipleVersion {
			serviceParamSlice = append(serviceParamSlice, opeDef.Name)
			continue
		}
		if len(opeDef.Versions) <= 1 {
			serviceParamSlice = append(serviceParamSlice, opeDef.Name)
		} else {
			for _, version := range opeDef.Versions {
				serviceParamSlice = append(serviceParamSlice, combApiAndVersion(opeDef.Name, version))
			}
		}

	}
	if len(serviceParamSlice) > 0 {
		fmt.Printf("%s\n\n", util.GetMessage(util.MSG_ASSOCIATION_OPERATIONS_TIPS))
		sort.Strings(serviceParamSlice)
		err := sliceColumnPrint(serviceParamSlice)
		if err != nil {
			for _, serviceParam := range serviceParamSlice {
				util.NoteWrite(write, util.SpaceStr+serviceParam)
			}
		}
		util.Infoln(fmt.Sprintf("\n%s", util.GetMessageWithTwoParam(util.MSG_OPERATION_HELP_TIPS, util.CliShortName, cmd.Service)))
		return
	}
	util.Infoln(util.GetMessageWithTwoParam(util.MSG_SERVICE_HELP_TIPS, util.CliShortName, cmd.Service))
}

func printHelpInfo(cmd *model.Command, write io.Writer) {
	config.ShowCliInfo(write)
	if cmd.Service == util.NullString {
		return
	}
	if cmd.Operation == util.NullString {
		// service帮助信息
		printServiceUsage(cmd.Service, write)
		printServiceInfo(cmd.Service, write)
		printServiceOperations(cmd, write)
	} else {
		// operation帮助信息
		printServiceInfo(cmd.Service, write)
		printOperationDescription(cmd.Description, write)
		printOperationMethod(cmd.Request.Method, write)
		printOperationParams(cmd, write)
	}
}

func generateSkeletonInfo(cmd *model.Command) {
	if cmd.Service == util.NullString || cmd.Operation == util.NullString {
		return
	}
	if err := cmd.GenerateApiSkeleton(); err != nil {
		util.Errorln(err)
	}
}
