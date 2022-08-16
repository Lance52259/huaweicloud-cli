// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"regexp"
	"strings"
)

// 构建Context对象：处理参数存放位置和profile信息
func BuildCLIContext(ctx *model.Context, regionValue *meta.UserParamValue) error {
	err := ctx.TransformInputParams(ctx.InputParams)
	if err != nil {
		return err
	}
	if err := checkAndSetOutputParams(ctx.Command, ctx.Options); err != nil {
		return err
	}

	err = setProfile(ctx, regionValue)
	if err != nil {
		return err
	}

	// 是否需要赋值重试次数
	retryCountKey, retryCountValue := config.GetReservedParamValue(ctx.Options, config.RetryCount)
	if len(retryCountKey) > 0 {
		retryCountInt, err := config.CheckRetryCount(retryCountKey, retryCountValue)
		if err != nil {
			return util.UseTagError(err)
		}
		ctx.Command.Profile.RetryCount = retryCountInt
	}

	return nil
}

func getInputProjectId(ctx *model.Context) (string, string, error) {
	// 从jsonInput获取project_id,project-id
	systemProjectIdKey, systemProjectIdValue := getJsonInputProjectId(ctx)
	if systemProjectIdKey != util.NullString {
		if systemProjectIdValue == util.NullString {
			return systemProjectIdKey, systemProjectIdValue, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, systemProjectIdKey))
		}
		err := executionWhenCustomInJsonInput(ctx, systemProjectIdValue, false)
		if err != nil {
			return systemProjectIdKey, systemProjectIdValue, util.UseTagError(err)
		}
		ctx.PathParams[model.UserProjectId] = &meta.UserParamValue{Value: systemProjectIdValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
		ctx.ProjectIdParam = &meta.UserParamValue{Value: systemProjectIdValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
		return systemProjectIdKey, systemProjectIdValue, nil
	}
	// 从命令行获取project_id,cli-project-id,project-id
	userParamValue, ok := ctx.AuthParams[model.UserProjectId]
	if ctx.Command.HasProjectIdParam && ok {
		ctx.ProjectIdParam = userParamValue
		return model.UserProjectId, userParamValue.Value, nil
	}
	projectIdKey, projectIdValue := config.GetReservedParamValue(ctx.AuthParams, config.SystemProjectId)
	if projectIdKey != util.NullString {
		ctx.ProjectIdParam = projectIdValue
		return projectIdKey, projectIdValue.Value, nil
	}
	return systemProjectIdKey, systemProjectIdValue, nil
}

func getJsonInputProjectId(ctx *model.Context) (string, string) {
	var projectIdKey, projectIdValue string
	if !ctx.HaveParsedJsonInput() || ctx.Command.JsonInputInfo.Content.Path == nil {
		return projectIdKey, projectIdValue
	}
	for paramKey, paramValue := range ctx.Command.JsonInputInfo.Content.Path {
		if _, ok := paramValue.([]interface{}); ok {
			continue
		}
		val, err := util.InterfaceToString(paramKey, paramValue)
		if err != nil {
			continue
		}
		if paramKey == model.UserProjectId {
			return paramKey, val
		} else if paramKey == config.SystemProjectId {
			projectIdKey = paramKey
			projectIdValue = val
		}
	}
	return projectIdKey, projectIdValue
}

func buildAuthMode(ctx *model.Context, cliRequest *meta.CLIRequest) {
	// obs服务只支持特定AKSK模式
	if strings.EqualFold(model.ObsServer, ctx.Command.Service) {
		cliRequest.AuthMode = meta.ObsAkSk
		return
	}
	// iotda服务用户指定endpoint时需要使用衍生AKSK认证方式
	if strings.EqualFold("iotda", ctx.Command.Service) && ctx.Command.Profile.AuthMode == meta.AkSk {
		host := cliRequest.Endpoint
		if host == util.NullString {
			host = cliRequest.Host
		}
		if isMatch, err := regexp.MatchString(iotdaBasicRegexp, host); err != nil || !isMatch {
			cliRequest.AuthMode = meta.DerivedAkSk
			return
		}
	}
	cliRequest.AuthMode = ctx.Command.Profile.AuthMode
}

func buildRequest(ctx *model.Context, cliRequest *meta.CLIRequest, regionValue *meta.UserParamValue) (err error) {
	// Host,Path,Query三个参数可能会出现在debug信息中，故同时构造ctx.debugRequest的此三部分参数；其余信息只会出现在dryRun中，故只处理dryRun的情形
	buildEndpoint(ctx, cliRequest)
	buildHost(ctx, cliRequest)

	err = buildPath(ctx, cliRequest, regionValue)
	if err != nil {
		return util.UseTagError(err)
	}

	err = buildQuery(ctx, cliRequest)
	if err != nil {
		return util.UseTagError(err)
	}
	err = buildRequestBody(ctx, cliRequest)
	if err != nil {
		return
	}

	err = buildFormData(ctx, cliRequest)
	if err != nil {
		return
	}

	err = buildHeader(ctx, cliRequest)
	if err != nil {
		return util.UseTagError(err)
	}

	err = buildCookie(ctx, cliRequest)
	if err != nil {
		return util.UseTagError(err)
	}

	cliRequest.Scheme = model.TagHttps
	buildAuthMode(ctx, cliRequest)
	if ctx.Command.Profile.AuthMode == meta.XAuthToken {
		return nil
	}

	if config.IsGlobalService {
		return addDomainIdHeader(ctx, cliRequest)
	}

	addProjectIdHeader(ctx, cliRequest, regionValue)
	return nil
}

// 全局服务的AK/SK模式时，请求头添加 "X-Domain-Id"
func addDomainIdHeader(ctx *model.Context, cliRequest *meta.CLIRequest) error {
	// 当云服务API本身包含"X-Domain-Id"参数时，不再自动赋值，避免原参数值被覆盖
	if domainHeader, ok := cliRequest.Headers[xDomainId]; ok && domainHeader != nil && domainHeader.Value != util.NullString {
		return nil
	}
	// 当云服务API不需要使用IAM认证时，请求头无需添加 "X-Domain-Id"
	if !cliRequest.XApiExplorerAuth {
		return nil
	}
	if ctx.DomainIdParam != nil && ctx.DomainIdParam.Value != util.NullString {
		cliRequest.Headers[xDomainId] = ctx.DomainIdParam
		return nil
	}
	if ctx.Command.Profile.DomainId == util.NullString {
		setDomainIdByRemote(ctx)
	}
	if ctx.Command.Profile.DomainId != util.NullString {
		cliRequest.Headers[xDomainId] = &meta.UserParamValue{Value: ctx.Command.Profile.DomainId, IsCustom: false, IsEncrypt: false, HasParsed: true}
		return nil
	}
	return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_GLOBAL_MUST_ERROR, util.CliShortName))
}

// 非全局服务的AK/SK模式时，请求头添加 "X-Project-Id"
func addProjectIdHeader(ctx *model.Context, cliRequest *meta.CLIRequest, regionValue *meta.UserParamValue) {
	// 当云服务API本身包含"X-Project-Id"参数时，不再自动赋值，避免原参数值被覆盖
	if projectHeader, ok := cliRequest.Headers[xProjectId]; ok && projectHeader != nil && projectHeader.Value != util.NullString {
		return
	}
	// 当云服务API不需要使用IAM认证时，请求头无需添加 "X-Project-Id"
	if !cliRequest.XApiExplorerAuth {
		return
	}
	if ctx.ProjectIdParam != nil && ctx.ProjectIdParam.Value != util.NullString {
		cliRequest.Headers[xProjectId] = ctx.ProjectIdParam
		return
	}
	if !ctx.Command.HasProjectIdParam {
		setProjectIdByRemote(ctx, regionValue)
	}
	if ctx.Command.Profile.ProjectId != util.NullString {
		cliRequest.Headers[xProjectId] = &meta.UserParamValue{Value: ctx.Command.Profile.ProjectId, IsCustom: false, IsEncrypt: false, HasParsed: true}
	}
}

func constructCLIRequest(ctx *model.Context, regionValue *meta.UserParamValue) (meta.CLIRequest, error) {
	var cliRequest meta.CLIRequest
	var err error
	cliRequest = model.GetCliRequestFromCtx(ctx)
	err = buildRequest(ctx, &cliRequest, regionValue)
	return cliRequest, err
}

// 赋值support正确的文档地址以及隐私声明的文档地址
func SetSupportAndPrivacyStatement(lang string) {
	if config.IsInternational() {
		if lang == util.LangCn && strings.Contains(config.SupportBaseUrl, util.RequestHeaderEn) {
			config.SupportBaseUrl = strings.ReplaceAll(config.SupportBaseUrl, util.RequestHeaderEn, util.RequestHeaderCn)
			privacyStatementUrl = strings.ReplaceAll(privacyStatementUrl, util.RequestHeaderEn, util.RequestHeaderCn)
		} else if lang == util.LangEn && strings.Contains(config.SupportBaseUrl, util.RequestHeaderCn) {
			config.SupportBaseUrl = strings.ReplaceAll(config.SupportBaseUrl, util.RequestHeaderCn, util.RequestHeaderEn)
			privacyStatementUrl = strings.ReplaceAll(privacyStatementUrl, util.RequestHeaderCn, util.RequestHeaderEn)
		}
	}
	if config.IsG42Environment() {
		supportHomeUrl = config.SupportBaseUrl + "/hcli_01.html"
		model.SupportJsonInputUrl = config.SupportBaseUrl + "/hcli_05_12.html"
		config.SupportAuthUrl = config.SupportBaseUrl + "/hcli_09.html"
	} else {
		supportHomeUrl = config.SupportBaseUrl + "/productdesc-hcli/hcli_01.html"
		model.SupportJsonInputUrl = config.SupportBaseUrl + "/usermanual-hcli/hcli_05_12.html"
		config.SupportAuthUrl = config.SupportBaseUrl + "/usermanual-hcli/hcli_09.html"
	}
}

func parseInputParamToUserParams(command *model.Command, inputParams []string) (meta.UserParams, error) {
	userParams := make(meta.UserParams, len(inputParams))
	for _, param := range inputParams {
		paramKey, paramValue := getParamKeyAndValue(param)
		if paramKey == util.NullString {
			return userParams, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_FORMAT_ERROR, param))
		}
		if strings.EqualFold(paramKey, model.ParamHelp) && paramValue == util.NullString {
			command.IsHelp = true
		}
		if command.IsAutoComplete {
			paramValue = util.UnquoteValue(paramValue)
		}
		userParams[paramKey] = &meta.UserParamValue{Value: paramValue, IsCustom: config.IsCustom(paramValue)}
	}
	return userParams, nil
}

// 仅对于已确定的以“--”开头的入参,使用“=”切分,取key与value值
func getParamKeyAndValue(param string) (paramKey, paramValue string) {
	if model.IsNoValueParam(param) {
		return param, util.NullString
	}
	if model.IsParam(param) {
		idx := strings.Index(param, util.EqualSign)
		if (idx > 2) && (idx < len(param)-1) {
			paramKey = param[2:idx]
			paramValue = param[idx+1:]
		} else if idx == len(param)-1 {
			paramKey = param[2:idx]
		}
	}
	return
}
