// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package cli

import (
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/system"
	"hwcloudcli/util"
	"regexp"
	"strings"
)

// 构建Context对象：处理参数存放位置和profile信息
func BuildCLIContext(ctx *model.Context, regionValue *meta.InputParam) error {
	err := ctx.TransformInputParams()
	if err != nil {
		return err
	}
	ctx.Command.Output = config.BuildInitOutputInfo()
	if err = config.CheckAndSetOutputParams(ctx.Command.Output, ctx.Options); err != nil {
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
		ctx.PathParams[model.UserProjectId] = &meta.InputParam{Value: systemProjectIdValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
		ctx.ProjectIdParam = &meta.InputParam{Value: systemProjectIdValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
		return systemProjectIdKey, systemProjectIdValue, nil
	}
	// 从命令行获取project_id,cli-project-id,project-id
	inputProjectId, ok := ctx.AuthParams[model.UserProjectId]
	if ctx.Command.HasProjectIdParam && ok {
		ctx.ProjectIdParam = inputProjectId
		return model.UserProjectId, inputProjectId.Value, nil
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
	if !ctx.HaveParsedJsonInput() || ctx.Command.JsonInputInfo.JsonContent.Path == nil {
		return projectIdKey, projectIdValue
	}
	for paramKey, paramValue := range ctx.Command.JsonInputInfo.JsonContent.Path {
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
	cliRequest.AuthMode = make([]meta.AuthMode, len(cliRequest.HostList))
	if !strings.EqualFold("iotda", ctx.Command.Service) || ctx.Command.Profile.AuthMode != meta.AkSk {
		for i := range cliRequest.AuthMode {
			cliRequest.AuthMode[i] = ctx.Command.Profile.AuthMode
		}
		return
	}
	// iotda服务用户指定endpoint时需要使用衍生AKSK的Auth方式
	for i, host := range cliRequest.HostList {
		if isMatch, err := regexp.MatchString(iotdaBasicRegexp, host); err != nil || !isMatch {
			cliRequest.AuthMode[i] = meta.DerivedAkSk
		} else {
			cliRequest.AuthMode[i] = ctx.Command.Profile.AuthMode
		}
	}
}

func buildRequest(ctx *model.Context, cliRequest *meta.CLIRequest, regionValue *meta.InputParam) (err error) {
	// HostList,Path,Query三个参数可能会出现在debug信息中，故同时构造ctx.debugRequest的此三部分参数；其余信息只会出现在dryRun中，故只处理dryRun的情形
	buildEndpointAndHostList(ctx, cliRequest)
	if err = buildPath(ctx, cliRequest, regionValue); err != nil {
		return util.UseTagError(err)
	}
	if err = buildQuery(ctx, cliRequest); err != nil {
		return util.UseTagError(err)
	}
	if err = buildRequestBody(ctx, cliRequest); err != nil {
		return
	}
	if err = buildFormData(ctx, cliRequest); err != nil {
		return
	}
	if err = buildHeader(ctx, cliRequest); err != nil {
		return util.UseTagError(err)
	}
	if err = buildCookie(ctx, cliRequest); err != nil {
		return util.UseTagError(err)
	}

	cliRequest.Scheme = model.TagHttps
	buildAuthMode(ctx, cliRequest)
	if ctx.Command.Profile.AuthMode == meta.XAuthToken {
		return nil
	}
	if ctx.Command.Profile.AuthMode == meta.AkSk {
		if config.IsGlobalService {
			return addDomainIdHeader(ctx, cliRequest)
		}
		addProjectIdHeader(ctx, cliRequest, regionValue)
	}
	return nil
}

// 全局服务的AK/SK模式时，请求头添加 "X-Domain-Id"
func addDomainIdHeader(ctx *model.Context, cliRequest *meta.CLIRequest) error {
	// 当云服务API本身包含"X-Domain-Id"参数时，不再自动赋值，避免原参数值被覆盖
	if domainHeader, ok := cliRequest.Headers[xDomainId]; ok && domainHeader != nil && domainHeader.Value != util.NullString {
		return nil
	}
	// 当云服务API不经过IAM时，请求头不必添加 "X-Domain-Id"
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
		cliRequest.Headers[xDomainId] = &meta.InputParam{Value: ctx.Command.Profile.DomainId, IsCustom: false, IsEncrypt: false, HasParsed: true}
		return nil
	}
	return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_GLOBAL_MUST_ERROR, util.CliShortName))
}

// 非全局服务的AK/SK模式时，请求头添加 "X-Project-Id"
func addProjectIdHeader(ctx *model.Context, cliRequest *meta.CLIRequest, regionValue *meta.InputParam) {
	// 当云服务API本身包含"X-Project-Id"参数时，不再自动赋值，避免原参数值被覆盖
	if projectHeader, ok := cliRequest.Headers[xProjectId]; ok && projectHeader != nil && projectHeader.Value != util.NullString {
		return
	}
	// 当云服务API不经过IAM时，请求头不必添加 "X-Project-Id"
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
		cliRequest.Headers[xProjectId] = &meta.InputParam{Value: ctx.Command.Profile.ProjectId, IsCustom: false, IsEncrypt: false, HasParsed: true}
	}
}

func constructCLIRequest(ctx *model.Context, regionValue *meta.InputParam) (meta.CLIRequest, error) {
	cliRequest := model.GetCliRequestFromCtx(ctx)
	err := buildRequest(ctx, &cliRequest, regionValue)
	return cliRequest, err
}

// 赋值support正确的文档链接以及隐私声明的文档链接
func SetSupportAndPrivacyStatement(lang string) {
	// 判断站点是否支持双语，需要按需切换语言
	if util.IsElemInSlice(util.Station, util.ChangeSupportUrlStation) {
		if lang == util.LangCn && strings.Contains(util.SupportBaseUrl, util.RequestHeaderEn) {
			util.SupportBaseUrl = strings.ReplaceAll(util.SupportBaseUrl, util.RequestHeaderEn, util.RequestHeaderCn)
			util.PrivacyStatementUrl = strings.ReplaceAll(util.PrivacyStatementUrl, util.RequestHeaderEn, util.RequestHeaderCn)
		} else if lang == util.LangEn && strings.Contains(util.SupportBaseUrl, util.RequestHeaderCn) {
			util.SupportBaseUrl = strings.ReplaceAll(util.SupportBaseUrl, util.RequestHeaderCn, util.RequestHeaderEn)
			util.PrivacyStatementUrl = strings.ReplaceAll(util.PrivacyStatementUrl, util.RequestHeaderCn, util.RequestHeaderEn)
		}
	}
}

// 赋值APIE以及OBS相关请求地址
func SetDependencyRequestUrl() error {
	if !isAllowReqUrl(apiExplorerDomain) {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_HOST_ERROR, apiExplorerDomain))
	}
	servicesUrl = apiExplorerDomain + "/v4/products?online_cli=true"
	versionListUrl = apiExplorerDomain + "/v2/versions"
	apiListUrl = apiExplorerDomain + "/v3/apis"
	if util.IsElemInSlice(util.Station, util.SupportV2GroupsStation) {
		endPointsUrl = apiExplorerDomain + "/v2/groups"
	} else {
		endPointsUrl = apiExplorerDomain + "/v1/groups"
	}

	apiUrl = apiExplorerDomain + "/v4/apis/detail"
	errCenterSolUrl = apiExplorerDomain + "/v2/errors"
	apiDiagnosisSolUrl = apiDiagnosisDomain + "/v1/raw-solutions"
	// beta环境的obs地址特殊，暂不校验
	if !util.IsBetaEnvironment() && !isAllowReqUrl(system.DepositoryUrl) {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_HOST_ERROR, system.DepositoryUrl))
	}
	system.CliToolUrl = system.DepositoryUrl + "/cli/"
	system.OriginRepoUrl = system.DepositoryUrl + "/openapi-metadata/"
	return nil
}

func isAllowReqUrl(reqUrl string) bool {
	// 伙伴云暂不校验
	if !util.IsElemInSlice(util.Station, util.NeedCheckUrlStation) {
		return true
	}
	// 校验请求协议与地址
	return strings.HasPrefix(reqUrl, model.TagHttps) &&
		(strings.HasSuffix(reqUrl, "huaweicloud.com") || strings.HasSuffix(reqUrl, "huawei.com"))
}

func buildInputParams(command *model.Command, inputParams []string) (meta.InputParams, error) {
	params := make(meta.InputParams, len(inputParams))
	for _, param := range inputParams {
		paramKey, paramValue := getParamKeyAndValue(param)
		if paramKey == util.NullString {
			return params, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_FORMAT_ERROR, param))
		}
		if strings.EqualFold(paramKey, model.ParamHelp) && paramValue == util.NullString {
			command.IsHelp = true
		}
		if command.IsAutoComplete {
			paramValue = util.UnquoteValue(paramValue)
		}
		params[paramKey] = &meta.InputParam{Value: paramValue, IsCustom: config.IsCustom(paramValue)}
	}
	return params, nil
}

// 仅对于已确定的以“--”开头的入参,使用“=”切分,取paramKey与paramValue值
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
