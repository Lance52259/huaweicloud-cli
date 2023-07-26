// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"fmt"
	"github.com/c-bata/go-prompt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"io"
	"os"
	"strconv"
	"strings"
	"time"
)

type Complete struct {
	CurrentArgs string
	Args        []string
	Parameter   []string
}

// 进行命令自动补全
func (complete *Complete) AutoCompletion(ctx *model.Context) []prompt.Suggest {
	util.DebugMode = false
	util.WarnMode = false
	args := complete.Args
	currentArgs := complete.CurrentArgs
	var resultList []prompt.Suggest

	// 校验参数是否重复及各参数的格式是否合法
	if !checkCompParamFormatAndDup(complete.Parameter, complete.CurrentArgs) {
		return resultList
	}
	ctx.Command.IsAutoComplete = true
	ctx.Write = os.Stdout
	if len(args) == 2 {
		ctx.Command.Service = args[0]
		ctx.Command.Operation = args[1]
	} else if len(args) == 1 {
		ctx.Command.Service = args[0]
	}
	// 构建ClientSkpSecureVerify便于后续处理
	inputParams, err := buildInputParams(ctx.Command, complete.Parameter)
	if err != nil {
		return resultList
	}
	ctx.InputParams = inputParams
	if needSkpParam(ctx.Command) {
		if err = model.BuildSkpSecureVerify(ctx.Command, ctx.InputParams); err != nil {
			return resultList
		}
	}
	config.TimeoutMap[config.ReadTimeout] = time.Second
	config.TimeoutMap[config.ConnectTimeout] = 500 * time.Millisecond

	if len(args) >= 1 {
		return complete.serviceAutoComplete(ctx)
	}

	params := buildSysParams()
	// 校验当前已输入系统参数的合法性
	if !complete.checkSysParamLegal(ctx, params) {
		return resultList
	}
	if strings.Contains(currentArgs, util.EqualSign) {
		// 有等号时补全参数的value
		return complete.completeSysParamValues(ctx.Command)
	} else if strings.HasPrefix(currentArgs, util.ParamOnePrefix) {
		// 补全系统参数
		return complete.getSysCommandPromptSuggest(ctx, params)
	}
	// 获取所有服务
	if serviceDefinitionList, err := getAllServices(ctx.Command.Conf.Configuration.Offline); err == nil {
		resultList = removeDupServiceSuggest(serviceDefinitionList)
	}
	resultList = append(resultList, buildSystemCommandSuggest()...)
	sortPromptSuggest(resultList)
	return resultList
}

// 待补全的参数，优先取其带cli-前缀的格式
func withCliFirst(param string) string {
	if paramWithCli, ok := config.ReservedParamLib[param]; ok {
		return paramWithCli
	}
	return param
}

// 构建不同站点对应的系统参数
func buildSysParams() []string {
	if util.IsElemInSlice(util.Station, util.NoSupportAccountStation) {
		// 移动云不支持account认证相关参数
		return OptionsLibNoAccountForHelp
	} else if util.IsElemInSlice(util.Station, util.NoShowPkiTokenStation) {
		// 华为云、G42云不展示account、token、委托认证相关参数
		return config.AddDeaParamByStation(OptionsLibNoPkiTokenForHelp)
	}
	return OptionsLibForHelp
}

// 补全系统命令参数时不重复提示已输入参数
func (complete *Complete) getSysCommandPromptSuggest(ctx *model.Context, paramCommand []string) []prompt.Suggest {
	var suggestList []prompt.Suggest
	var flag bool
	if ctx.Command.IsHelp {
		return suggestList
	}
	needSkpCustomFlag := needSkpCustomFlagParam(ctx.Command)
	reservedParamOptions := config.GetSysParamDescTip()
	for _, suggestParam := range paramCommand {
		if util.IsElemInSlice(suggestParam, config.ExpiredParams) {
			continue
		}
		suggestParam = withCliFirst(suggestParam)
		if needSkpCustomFlag && suggestParam == config.CustomFlagWithCli {
			continue
		}
		for inputParamKey, inputParamValue := range ctx.InputParams {
			if isConflictParam(inputParamKey, inputParamValue.Value, suggestParam) {
				flag = true
				break
			}
		}
		if flag {
			flag = false
			continue
		}
		// 如果是configure delete命令,cli-profile为必填参数,此时参数的Description要与其他命令区分
		if suggestParam == config.ProfileFieldWithCli && isProfileFieldRequired(ctx.Command) {
			suggestList = append(suggestList, prompt.Suggest{Text: util.ParamPrefix + suggestParam, Description: util.GetMessage(util.MSG_PROFILE_USAGE_TIP)})
			continue
		}
		if paramDescription, ok := reservedParamOptions[suggestParam]; ok {
			suggestList = append(suggestList, prompt.Suggest{Text: util.ParamPrefix + suggestParam, Description: paramDescription})
		}
	}
	return suggestList
}

// 若当前待提示的参数是cli-profile,且当前命令是configure delete,则cli-profile提示信息特殊处理
func isProfileFieldRequired(autoCompleteCommand *model.Command) bool {
	return autoCompleteCommand.Service == model.ConfigureOperate && autoCompleteCommand.Operation == config.DeleteOperation
}

// 若当前是交互模式,且命令是configure set,则不提示cli-custom参数.因为该参数缺省为“--cli-custom=false”,若提示用户可能赋值为true,可能会出现交互式中无法退出的问题
func needSkpCustomFlagParam(autoCompleteCommand *model.Command) bool {
	return util.InteractiveMode && autoCompleteCommand.Service == model.ConfigureOperate && autoCompleteCommand.Operation == config.SetOperation
}

// 判断当前参数与待补全的参数是否相等
func isTheSameParam(inputParam, param string) bool {
	if strings.EqualFold(param, util.Yes) {
		return strings.EqualFold(inputParam, param)
	}
	if model.IsNoValueParam(util.ParamPrefix + param) {
		return strings.EqualFold(inputParam, util.ParamPrefix+param)
	}
	return inputParam == param
}

func PrintAutoComplete(w io.Writer, services []prompt.Suggest, currentArgs string) {
	if len(services) == 0 {
		return
	}
	for _, service := range services {
		if !strings.HasPrefix(strings.ToLower(service.Text), strings.ToLower(currentArgs)) {
			continue
		}
		if strings.Contains(currentArgs, util.EqualSign) {
			if split := strings.Split(service.Text, util.EqualSign); len(split) > 1 {
				util.WritePrint(w, "%s\n", split[1])
			}
		} else {
			util.WritePrint(w, "%s\n", service.Text)
		}
	}
}

func PrintAutoCompleteForToolKit(w io.Writer, services []prompt.Suggest, currentArgs string) {
	if len(services) == 0 {
		return
	}
	var newServices []prompt.Suggest
	for _, service := range services {
		if !strings.HasPrefix(strings.ToLower(service.Text), strings.ToLower(currentArgs)) {
			continue
		}
		if strings.Contains(currentArgs, util.EqualSign) {
			if split := strings.Split(service.Text, util.EqualSign); len(split) > 1 {
				newServices = append(newServices, prompt.Suggest{Text: split[1], Description: service.Description})
			}
		} else {
			newServices = append(newServices, service)
		}
	}
	jsonStr, err := util.ToEscapeByte(newServices)
	if err == nil {
		util.WritePrint(w, "%s\n", string(jsonStr))
	}
}

// 自动补全系统命令或服务接口参数
func (complete *Complete) serviceAutoComplete(ctx *model.Context) []prompt.Suggest {
	if ctx.Command.Service == util.NullString {
		return nil
	}
	// 获取系统命令及参数
	sysCommands := getSysCommandByEnv()
	if util.IsElemInSlice(strings.ToLower(ctx.Command.Service), sysCommands) {
		return complete.getSystemParam(ctx)
	}
	// 获取服务及接口参数
	return complete.getServiceParameter(ctx)
}

// 获取系统命令或参数
func (complete *Complete) getSystemParam(ctx *model.Context) []prompt.Suggest {
	ctx.Command.Service = strings.ToLower(ctx.Command.Service)
	if ctx.Command.Operation == util.NullString {
		if ctx.Command.Service == model.UpdateOperate {
			return complete.completeUpdateParam(ctx)
		} else if systemOperationSuggest, ok := systemOperationSuggests[ctx.Command.Service]; ok {
			if complete.checkSysParamLegalWhenOnlyService(ctx) {
				return systemOperationSuggest()
			}
		}
	} else {
		return complete.getSystemCommandParam(ctx)
	}
	return []prompt.Suggest{}
}

// 校验和补全update命令的参数
func (complete *Complete) completeUpdateParam(ctx *model.Context) []prompt.Suggest {
	// 校验当前已输入的update命令参数的合法性
	if !complete.checkSysParamLegal(ctx, config.UpdateParams) {
		return nil
	}
	if strings.Contains(complete.CurrentArgs, util.EqualSign) {
		return complete.completeSysParamValues(ctx.Command)
	}
	return complete.getSysCommandPromptSuggest(ctx, config.UpdateParams)
}

// 获取configure/log/template/meta的相关参数
func (complete *Complete) getSystemCommandParam(ctx *model.Context) []prompt.Suggest {
	ctx.Command.Operation = strings.ToLower(ctx.Command.Operation)
	if paramList, ok := model.SystemParamMap[ctx.Command.Service]; ok {
		sysParameter, ok := paramList[ctx.Command.Operation]
		if !ok || sysParameter == nil {
			return []prompt.Suggest{}
		}
		// 如果是华为云、G42云configure set 不展示account、token、委托认证相关参数
		if ctx.Command.Service == model.ConfigureOperate && ctx.Command.Operation == config.SetOperation && util.IsElemInSlice(util.Station, util.NoShowPkiTokenStation) {
			sysParameter = config.AddDeaParamByStation(config.ConfigureSetParamsNoPkiToken)
		}

		// 校验当前已输入的configure/log/template/meta命令参数的合法性
		if !complete.checkSysParamLegal(ctx, sysParameter) {
			return []prompt.Suggest{}
		}
		if strings.Contains(complete.CurrentArgs, util.EqualSign) {
			return complete.completeSysParamValues(ctx.Command)
		}
		return complete.getSysCommandPromptSuggest(ctx, sysParameter)
	}
	return []prompt.Suggest{}
}

// 根据当前系统参数判断是否要补全参数的value值
func (complete *Complete) completeSysParamValues(autoCompleteCommand *model.Command) []prompt.Suggest {
	var paramSlice []prompt.Suggest
	if !model.IsParam(complete.CurrentArgs) {
		return paramSlice
	}
	idx := strings.Index(complete.CurrentArgs, util.EqualSign)
	if idx <= 2 {
		return paramSlice
	}
	// configure set 命令在交互模式下不提示custom参数
	needSkpCustomFlag := needSkpCustomFlagParam(autoCompleteCommand)
	currentParamKey := complete.CurrentArgs[2:idx]
	paramSlice, _ = buildSysParamValueSuggest(autoCompleteCommand.Conf, currentParamKey, needSkpCustomFlag, meta.InputParams{})
	sortPromptSuggest(paramSlice)
	return paramSlice
}

// 补全系统参数的value值，例如：--level，--cli-lang，--cli-mode，--cli-custom，--cli-profile, cli-output-num
func buildSysParamValueSuggest(conf *config.Conf, currentParamKey string, isSkpCustomFlag bool, inputParams meta.InputParams) ([]prompt.Suggest, bool) {
	paramSlice := make([]prompt.Suggest, 0)
	if sysParamValue, ok := config.SystemParamValue[currentParamKey]; ok {
		// 华为云、G42云不展示token、委托认证模式
		if currentParamKey == config.ModeWithCli {
			sysParamValue = config.GetCliModeList()
		}
		if isSkpCustomFlag && currentParamKey == config.CustomFlagWithCli {
			paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(util.FalseStr)})
			return paramSlice, true
		}
		for _, value := range sysParamValue {
			paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(value)})
		}
		return paramSlice, true
	}
	if currentParamKey != config.ProfileFieldWithCli {
		return paramSlice, false
	}
	if conf.GetErr != nil || len(conf.Configuration.Profiles) == 0 {
		return paramSlice, true
	}

	if regionId := projectIdIsPrompted(inputParams); regionId != util.NullString {
		return []prompt.Suggest{{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(regionId)}}, true
	}

	for _, pf := range conf.Configuration.Profiles {
		paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(pf.ProfileName)})
	}
	return paramSlice, true
}

// 获取服务接口或参数
func (complete *Complete) getServiceParameter(ctx *model.Context) []prompt.Suggest {
	argsLen := len(complete.Args)
	ctx.Command.Service = strings.ToLower(complete.Args[0])
	serviceParamSlice := make([]prompt.Suggest, 0)
	// 获取region的值
	regionValue, _, err := getRegionForYaml(ctx)
	if err == nil {
		buildTempProfile(ctx, regionValue)
	}
	if argsLen == 1 {
		if isServiceValid(ctx.Command) != nil {
			return serviceParamSlice
		}
		operations, err := getServiceOperations(ctx.Command)
		if err != nil {
			return serviceParamSlice
		}
		serviceParamSlice = getParamSuggests(operations)
	} else if argsLen == 2 {
		serviceParamSlice = complete.getServiceParam(ctx)
	}
	sortPromptSuggest(serviceParamSlice)
	return serviceParamSlice
}

// 拼接api接口名和版本号
func combApiAndVersion(apiName string, version string) string {
	return apiName + util.RefSeparator + version
}

// 获取服务参数列表
func (complete *Complete) getServiceParam(ctx *model.Context) []prompt.Suggest {
	var paramSlice []prompt.Suggest
	if err := isServiceValid(ctx.Command); err != nil {
		return paramSlice
	}
	if _, err := isOperationValid(ctx.Command); err != nil {
		return paramSlice
	}
	endpointList, err := getServiceEndpoints(ctx.Command)
	if err != nil {
		return paramSlice
	}
	if model.IsParam(complete.CurrentArgs) {
		paramKey, paramValue := model.GetParamDetail(complete.CurrentArgs)
		if len(paramValue) > 0 {
			ctx.InputParams[paramKey] = &meta.InputParam{Value: paramValue, IsCustom: config.IsCustom(paramValue)}
		}
	}
	currentRegionValue, currentRegionKey, _ := getRegionForYaml(ctx)
	if checkRegionAndAssignHost(ctx.Command, endpointList, currentRegionValue.Value, currentRegionKey) != nil {
		return complete.completeRegionValue(currentRegionKey, currentRegionValue.Value, getRegionsFromEndpoints(endpointList))
	}
	ctx.Command.Definition, err = getApiDetails(ctx.Command)
	if err != nil {
		return paramSlice
	}
	// yaml不以region区分,则无法从中获取Host,需要手动赋值来自于endpoints的autoCompleteCommand.HostList
	ctx.Command.Definition.Request.HostList = ctx.Command.HostList
	// 输入等号时提示参数值
	if strings.Contains(complete.CurrentArgs, util.EqualSign) {
		return complete.completeParamValues(ctx, currentRegionValue)
	}
	if ctx.Command.IsHelp {
		return paramSlice
	}
	// 校验参数合法性；非必要参数不展示；纯数组类型参数直接提示数字
	return complete.getApiParamPrompts(ctx, paramSlice)
}

// 当前region不正确时，提示正确的region值
func (complete *Complete) completeRegionValue(regionKey, regionValue string, allowRegions []string) []prompt.Suggest {
	var paramSlice []prompt.Suggest
	// 当错误的region值来自于cli-region时,且complete.CurrentArgs不是“--cli-region=”,说明region存在于complete.Parameter中，无法挽回，故不再提示任何内容；
	// 若complete.CurrentArgs为“--cli-region=”,会因为参数重复而终止提示；
	if regionKey == config.RegionWithCli && paramRegionWithCli+util.EqualSign+regionValue != complete.CurrentArgs {
		return paramSlice
	}
	promptRegionKey := paramRegionEqual
	/* 以下情况,提示region的正确取值时,参数名为“--cli-region”:
	   1. 命令行中已输入“--cli-region=正确的region值的一部分”
	   2. 已存在“--region=错误的region值” (此处用于保证:命令中已输入“--region=错误的region值”的情况下,继续输入“--r”的时候,不会再次提示“--region”参数)
	   3. 命令中未输入region参数且配置项的region值不正确时
	*/
	if regionKey == config.RegionWithCli || (regionKey == config.Region && len(complete.Parameter) >= 1) ||
		strings.HasPrefix(paramRegionWithCli+util.EqualSign, complete.CurrentArgs) {
		promptRegionKey = paramRegionWithCli + util.EqualSign
	}
	for _, value := range allowRegions {
		paramSlice = append(paramSlice, prompt.Suggest{Text: promptRegionKey + strconv.Quote(value)})
	}
	return paramSlice
}

// 自动补全当前参数的value值
func (complete *Complete) completeParamValues(compCtx *model.Context, regionValue *meta.InputParam) []prompt.Suggest {
	var paramSlice []prompt.Suggest
	if compCtx.Command == nil || !model.IsParam(complete.CurrentArgs) {
		return paramSlice
	}
	idx := strings.Index(complete.CurrentArgs, util.EqualSign)
	if idx <= 2 {
		return paramSlice
	}
	currentParamKey := complete.CurrentArgs[2:idx]
	if currentParamKey == config.Region || currentParamKey == config.RegionWithCli {
		if regionId := projectIdIsPrompted(compCtx.InputParams); regionId != util.NullString {
			return []prompt.Suggest{{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(regionId)}}
		}
		regionList, err := getServiceRegions(compCtx.Command)
		if err == nil {
			for _, value := range regionList {
				paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + currentParamKey + util.EqualSign + strconv.Quote(value)})
			}
		}
		return paramSlice
	}
	if compCtx.Command.IsHelp {
		return paramSlice
	}

	if paramSlice, matched := buildSysParamValueSuggest(compCtx.Command.Conf, currentParamKey, false, compCtx.InputParams); matched {
		return paramSlice
	}
	if compCtx.Command.Definition == nil || len(compCtx.Command.Definition.Params) == 0 {
		return paramSlice
	}
	for _, param := range compCtx.Command.Definition.Params {
		if model.IsTotalMatch(model.GetMatchType(param, currentParamKey)) {
			if completeProjectID(compCtx.Command.ServiceCategory, param) {
				return completeProjectIDValue(compCtx, regionValue)
			}
			return getParamValueFromYaml(param, complete.CurrentArgs[:idx+1])
		}
	}
	return paramSlice
}

// 根据当前命令中的内容判断project_id的值是否来自于交互式提示
func projectIdIsPrompted(params meta.InputParams) string {
	if len(promptProjectIDs) == 0 {
		return util.NullString
	}
	projectValue, ok := params[model.UserProjectId]
	if !ok {
		// 若当前命令行中无project_id参数，清空已获取的project列表
		promptProjectIDs = map[string]string{}
		return util.NullString
	}
	regionId, ok := promptProjectIDs[util.UnquoteValue(projectValue.Value)]
	if ok {
		return regionId
	}
	return util.NullString
}

// 仅交互式模式下支持补全projectID值
func completeProjectID(serviceCategory string, innerParam meta.InnerParam) bool {
	return util.InteractiveMode && innerParam.Position == string(model.Path) && innerParam.ParamName == model.UserProjectId &&
		!isSpecialCategory(serviceCategory)
}

// 自动补全projectID值
func completeProjectIDValue(compCtx *model.Context, regionValue *meta.InputParam) []prompt.Suggest {
	var paramSlice []prompt.Suggest
	promptProjectIDs = map[string]string{}
	err := buildPromptProjectIdProfile(compCtx, regionValue)
	if err != nil || compCtx.Command.Profile == nil || compCtx.Command.Profile.IsValid() != nil {
		return paramSlice
	}
	projectIds := GetProjectIdsFromRemote(compCtx, regionValue)
	for projectId, projectName := range projectIds {
		paramSlice = append(paramSlice, prompt.Suggest{Text: util.ParamPrefix + model.UserProjectId + util.EqualSign + strconv.Quote(projectId), Description: "ProjectName: " + projectName})
		promptProjectIDs[projectId] = regionValue.Value
	}
	return paramSlice
}

// 根据用户入参构建用于获取项目id的配置项
func buildPromptProjectIdProfile(compCtx *model.Context, regionValue *meta.InputParam) error {
	if compCtx.Command.Profile != nil && compCtx.Command.Profile.IsValid() == nil {
		return nil
	}
	getProjectIdCtx := model.InitializeMiddleContext(compCtx.Command.Conf, &config.Profile{Region: regionValue.Value})
	getProjectIdCtx.Command.HasProjectIdParam = true
	getProjectIdCtx.Command.IsAutoComplete = true
	if err := buildCtxParam(compCtx, getProjectIdCtx); err != nil {
		return err
	}
	if err := buildTempProfileByParams(getProjectIdCtx); err != nil {
		return err
	}
	compCtx.Command.Profile = getProjectIdCtx.Command.Profile
	return nil
}

// 将入参的profile，mode放到获取project的context的option参数中；将Auth参数放到Ctx.AuthParams中，方便后续分情况处理
func buildCtxParam(compCtx, getProjectIdCtx *model.Context) error {
	var err error
	options := []string{config.ProfileField, config.Mode}
	for index, reservedParams := range [][]string{options, model.CertifyReservedParams} {
		for _, param := range reservedParams {
			paramKey, paramValue := config.GetReservedParamValue(compCtx.InputParams, param)
			if paramKey == util.NullString {
				continue
			}
			paramValue.Value = util.UnquoteValue(paramValue.Value)
			err = compCtx.ParseCustomParamValue(paramValue, paramKey)
			if err != nil {
				return err
			}
			if paramValue.Value == util.NullString {
				continue
			}
			if index == 0 {
				getProjectIdCtx.Options[paramKey] = paramValue
			} else if index == 1 {
				getProjectIdCtx.AuthParams[paramKey] = paramValue
			}
		}
	}
	return nil
}

// 自动补全时提示参数的value值选项，包括：bool类型，枚举类型，默认值
func getParamValueFromYaml(param meta.InnerParam, paramKey string) []prompt.Suggest {
	if param.ParamType == string(model.BooleanType) {
		return []prompt.Suggest{{Text: paramKey + util.FalseStr}, {Text: paramKey + util.TrueStr}}
	}
	var paramSlice []prompt.Suggest
	if len(param.EnumValue) > 0 {
		for _, value := range param.EnumValue {
			enumStr, err := util.InterfaceToString(param.ParamName, value)
			if err != nil {
				continue
			}
			paramSlice = append(paramSlice, prompt.Suggest{Text: paramKey + strconv.Quote(enumStr)})
		}
		sortPromptSuggest(paramSlice)
		return paramSlice
	}
	if param.Default != nil {
		if param.ParamType == string(model.StringType) || param.ParamType == string(model.ArrayStringType) {
			if defaultStr, ok := param.Default.(string); ok {
				return append(paramSlice, prompt.Suggest{Text: paramKey + strconv.Quote(defaultStr)})
			}
		} else {
			return append(paramSlice, prompt.Suggest{Text: paramKey + fmt.Sprint(param.Default)})
		}
	}
	return paramSlice
}

func isNeedChangeDescription(param meta.InnerParam, category string) bool {
	if param.ParamName == config.SystemProjectId {
		return true
	}
	return param.ParamName == model.UserProjectId && param.Position == string(model.Path) && !isSpecialCategory(category)
}

// bash环境获取命令行输入信息
func ParseAutoCompletionForBash() *Complete {
	return ParseCompletion(os.Getenv(util.CompLine), os.Getenv(util.CompPoint))
}

// 解析命令行输入信息并对参数做预处理
func ParseCompletion(line, point string) *Complete {
	if line == util.NullString {
		return nil
	}

	compPoint, err := strconv.Atoi(point)

	if err != nil {
		return nil
	}

	if compPoint >= len(line) {
		compPoint = len(line)
	}

	args := parseLineForAutoCompletion(line, compPoint)
	allArgsLen := len(args)
	if allArgsLen == 0 {
		return nil
	} else if allArgsLen == 1 {
		return &Complete{}
	}
	current := args[allArgsLen-1]
	args = args[:allArgsLen-1]

	// 将args中以"-"为前缀的参数放至参数列表
	var paramArgs []string
	for i := allArgsLen - 2; i >= 0; i-- {
		if strings.HasPrefix(args[i], util.ParamOnePrefix) {
			paramArgs = append(paramArgs, args[i])
			args = append(args[:i], args[i+1:]...)
		}
	}
	// 去除命令行中的cli name
	args = args[1:]
	return &Complete{
		CurrentArgs: current,
		Args:        args,
		Parameter:   paramArgs,
	}
}

// 解析命令行信息
func parseLineForAutoCompletion(line string, point int) []string {
	var param []rune
	args := make([]string, 0)
	var inQuote bool
	for index, char := range line[:point] {
		switch char {
		case ' ', '\t':
			if inQuote {
				param = append(param, char)
				continue
			}
			if len(param) != 0 {
				args = append(args, string(param))
			}
			param = nil
		case '"':
			param = append(param, char)
			if index == 1 && line[index-1] == '\\' {
				continue
			} else if index > 1 && line[index-1] == '\\' && line[index-2] != '\\' {
				continue
			}
			inQuote = !inQuote
		default:
			param = append(param, char)
		}
	}
	return append(args, string(param))
}
