// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"bytes"
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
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
		util.NoteWithOutLineWrap(write, fmt.Sprintf("  %-26s", util.ParamPrefix+param))
		if val, ok := reservedParamOptions[param]; ok {
			util.WritePrint(write, "%s\n", val)
		} else {
			util.WritePrint(write, "%s\n", param)
		}
	}
}

// 构建不同站点支持的系统参数
func getSysParams() []string {
	if util.IsElemInSlice(util.Station, util.NoSupportAccountStation) {
		// 移动云不支持account认证相关参数
		return []string{config.Help, config.Debug, config.DryRun, config.Interactive, config.RegionWithCli, config.EndpointWithCli,
			config.AccessKeyWithCli, config.SecretKeyWithCli, config.XAuthTokenWithCli, config.SecurityTokenWithCli, config.DomainIdWithCli, config.SystemProjectIdWithCli,
			config.ProfileFieldWithCli, config.ModeWithCli, config.JsonInputWithCli, config.ConnectTimeoutWithCli,
			config.ReadTimeoutWithCli, config.RetryCountWithCli, config.Output, config.Query, config.OutputNumWithCli,
			config.SkipSecureVerify, config.AgDomainId, config.AgDomainName, config.AgName, config.SourceProfile}
	}
	return []string{config.Help, config.Debug, config.DryRun, config.Interactive, config.RegionWithCli, config.EndpointWithCli,
		config.AccessKeyWithCli, config.SecretKeyWithCli, config.XAuthTokenWithCli, config.SecurityTokenWithCli,
		config.UserNameWithCli, config.PasswordWithCli, config.DomainWithCli, config.DomainIdWithCli, config.SystemProjectIdWithCli,
		config.ProfileFieldWithCli, config.ModeWithCli, config.JsonInputWithCli, config.ConnectTimeoutWithCli,
		config.ReadTimeoutWithCli, config.RetryCountWithCli, config.Output, config.Query, config.OutputNumWithCli,
		config.SkipSecureVerify, config.AgDomainId, config.AgDomainName, config.AgName, config.SourceProfile}
}

// 提示可用服务列表
func displayAvailableServices(ctx *model.Context) {
	util.WritePrint(ctx.Write, "%s\n", util.GetMessage(util.MSG_AVAILABLE_SERVICES_TIPS))
	serviceDefinitionList, err := getAllServices(ctx.Command.Conf.Configuration.Offline)
	if err != nil {
		util.Errorln(err)
		return
	}
	services := removeDupService(serviceDefinitionList)
	sort.Strings(services)
	if err = sliceColumnPrint(services); err != nil {
		for _, service := range services {
			util.WritePrint(ctx.Write, "%s%s\n", util.SpaceStr, service)
		}
	}
}

// 系统级帮助信息
func SystemHelp(ctx *model.Context) {
	config.ShowCliInfo(ctx.Write)
	if !ctx.Command.IsHelp {
		printLogo(ctx.Write)
	}
	tip := util.GetMessage(util.MSG_USAGE_TIPS)
	command := util.SpaceStr + util.CliShortName + " [options] <service> <operation> [--param1=paramValue1 --param2=paramValue2  ...]"
	simple := util.GetMessage(util.MSG_SIMPLE_TIPS)
	simpleDetail := util.SpaceStr + util.CliShortName + " ECS NovaListServers --cli-region=xxx"
	util.WritePrint(ctx.Write, "%s\n%s\n\n%s\n%s\n\n", tip, command, simple, simpleDetail)

	if ctx.Command.IsHelp {
		optionHelp(ctx.Write, ctx.Command.IsHelp)
		util.WritePrint(ctx.Write, "\n%s\n", util.GetMessage(util.MSG_SYSTEM_COMMAND_TIPS))
		for _, systemCommandSuggest := range buildSystemCommandSuggest() {
			util.NoteWithOutLineWrap(ctx.Write, fmt.Sprintf("  %-20s", systemCommandSuggest.Text))
			util.WritePrint(ctx.Write, fmt.Sprintf("%s\n", systemCommandSuggest.Description))
		}
		util.WritePrint(ctx.Write, util.NewlineSeparator)
		displayAvailableServices(ctx)
	} else {
		util.WritePrint(ctx.Write, "%s\n", util.GetMessage(util.MSG_SYSTEM_COMMAND_TIPS))
		util.NoteWrite(ctx.Write, util.SpaceStr+strings.Join(getSysCommandByEnv(), util.OneSpaceStr+util.VerticalLine+util.OneSpaceStr)+util.NewlineSeparator)
		optionHelp(ctx.Write, ctx.Command.IsHelp)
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

func getSysCommandByEnv() []string {
	newSystemCommand := systemCommand
	// 只有中国站支持template命令
	if util.IsElemInSlice(util.Station, util.SupportTemplateStation) {
		newSystemCommand = append(systemCommand, model.TemplateOperate)
	}

	// 仅中国站、国际站、G42支持obs命令 所有环境的交互模式下均不支持obs命令
	if util.IsElemInSlice(util.Station, util.SupportObsStation) && !util.InteractiveMode {
		newSystemCommand = append(newSystemCommand, model.ObsOperate)
	}

	return newSystemCommand
}

func getUsage(param meta.InnerParam, serviceCategory, symbol string) string {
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
			if !strings.HasSuffix(desc, symbol) {
				buffer.WriteString(symbol)
			}
			buffer.WriteString(additionalInfoForUsage(param))
		} else {
			buffer.WriteString(util.FourSpaceStr)
			buffer.WriteString(desc)
		}
		usage.WriteString(buffer.String())
		if index < len(usageArr)-1 {
			usage.WriteString(util.NewlineSeparator)
		}
	}
	paramUsage := usage.String()
	if isNeedChangeDescription(param, serviceCategory) {
		if paramUsage != util.NullString && !strings.HasSuffix(paramUsage, symbol) {
			paramUsage += symbol
		}
		paramUsage += getRegionOrProjectUsage(config.SystemProjectIdWithCli)
	}
	return paramUsage
}

// 给参数的描述信息添加附加信息:以 [ax|bx|cx] 格式列举参数的枚举取值;当参数名称中有数组占位符或自定义参数的占位符时,提示参数的输入格式
func additionalInfoForUsage(param meta.InnerParam) string {
	message := util.NullString
	if len(param.EnumValue) > 0 {
		message += util.LeftBracket
		for index, enum := range param.EnumValue {
			enum, err := util.InterfaceToString(param.ParamName, enum)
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
	if strings.Contains(param.ParamName, util.ParamObject) || strings.Contains(param.ParamName, util.ParamArray) {
		formatStr := util.NullString
		splits := strings.Split(param.ParamName, util.Separator)
		objectIndex := 1
		for index, split := range splits {
			if split == util.ParamObject {
				formatStr += objectParamPlaceholder + strconv.Itoa(objectIndex)
				objectIndex++
			} else if split == util.ParamArray {
				formatStr += "1"
			} else {
				formatStr += split
			}
			if index < len(splits)-1 {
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

func getRequired(param *meta.InnerParam) string {
	if param.Required {
		return "required"
	}
	return "optional"
}

func getRegionOrProjectUsage(name string) string {
	if name == config.SystemProjectIdWithCli {
		return util.GetMessage(util.MSG_PROJECT_ID_TIPS)
	}
	return util.GetMessage(util.MSG_REGION_ID_TIPS)
}

// 当operation无效时给出关联性的提示
func AssociationService(write io.Writer, cmd *model.Command, operations *meta.OperationList) {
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

type ParamSlice []meta.InnerParam

// 返回长度值
func (p ParamSlice) Len() int {
	return len(p)
}

// 重写交换方法
func (p ParamSlice) Swap(i, j int) {
	p[i], p[j] = p[j], p[i]
}

// 重写排序方法
func (p ParamSlice) Less(i, j int) bool {
	if p[i].Required && p[j].Required {
		return p[i].ParamName < p[j].ParamName
	}

	if p[i].Required {
		return true
	}

	if p[j].Required {
		return false
	}

	return p[i].ParamName < p[j].ParamName
}

// 最新版本的API不带 version 标志,旧的API带上version标志 例如 createInstance 有三个版本
// 最新的为 createInstance， 旧版本分别为createInstanceV2, createInstanceV1
func getApiDefinition(apiDefMap map[string]interface{}) (*meta.ApiDefinition, error) {
	if isOpenApiV3(apiDefMap) {
		return parseAndReturnApiDefinitionV3(apiDefMap)
	}
	return parseAndReturnApiDefinitionV2(apiDefMap)
}

// 校验反序列化的apiDefinition数据是否可用
func apiDefinitionValid(fileCache *meta.FileCache) bool {
	if fileCache.IsExpired() {
		return false
	}
	return fileCache.Data.(*meta.ApiDefinition).CLIVersion >= util.NullString
}

// 根据接口名，语言拼接本地yaml文件的文件名
func getYamlName(operation []string, isMultiple, offlineFlag bool) (string, error) {
	if isMultiple {
		if len(operation) < MultiOpsStandardLen {
			// 如果服务是多版本服务，则接口调用时必须传入版本信息
			return util.NullString, util.UseTagError(util.GetMessage(util.MSG_NO_API_VERSION_ERROR))
		}
		// 只有"多版本服务"的文件名才需要拼接版本号；若给"非多版本服务"拼接了版本号,反而无法拿到对应文件
		// 入参的版本中可能存在“:”, 不能把“:”作为文件名的一部分，所以将版本信息的“:”全部替换
		if offlineFlag {
			return fmt.Sprintf("%s_%s_origin_%s.yaml", operation[0], strings.ReplaceAll(operation[1], util.Colon, util.AtSign), getLangFormHeaderLang()), nil
		}
		return fmt.Sprintf("%s_%s_%s.yaml", operation[0], strings.ReplaceAll(operation[1], util.Colon, util.AtSign), getLangFormHeaderLang()), nil
	}
	if offlineFlag {
		return fmt.Sprintf("%s_origin_%s.yaml", operation[0], getLangFormHeaderLang()), nil
	}
	return fmt.Sprintf("%s_%s.yaml", operation[0], getLangFormHeaderLang()), nil
}

func getLangFormHeaderLang() string {
	if util.RequestHeaderLang == util.RequestHeaderEn {
		return util.LangEn
	}
	return util.LangCn
}

func isOpenApiV3(resultMap map[string]interface{}) bool {
	versionStr, ok := resultMap[model.VersionOperate].(string)
	if !ok {
		return false
	}
	return strings.Split(versionStr, util.Separator)[0] == openApiV3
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
		printOperationDescription(cmd.Definition.Description, write)
		printOperationMethod(cmd.Definition.Request.Method, write)
		printOperationParams(cmd, write)
	}
}
