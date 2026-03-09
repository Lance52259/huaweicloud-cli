// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2026. All rights reserved.
package cli

import (
	"errors"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"strings"
)

// BuildCLIContext 构建Context对象：处理参数存放位置和profile信息
func BuildCLIContext(ctx *model.Context, regionValue *common.InputParam) error {
	err := isJsonInput(ctx)
	if err != nil {
		return err
	}
	if err = ctx.TransformInputParams(); err != nil {
		return err
	}
	if err = checkRequiredParam(ctx); err != nil {
		return err
	}
	ctx.Command.Output = config.BuildInitOutputInfo()
	if err = config.CheckAndSetOutputParams(ctx.Command.Output, ctx.Options); err != nil {
		return err
	}
	if err = setProfile(ctx, regionValue); err != nil {
		return err
	}
	ctx.Command.Wait, err = buildWaitInfo(ctx.Options)
	if err != nil {
		return err
	}
	return checkRetryCount(ctx)
}

// 调用目标API前校验retryCount是否合法
func checkRetryCount(ctx *model.Context) error {
	// 是否需要赋值重试次数
	retryCountKey, retryCountValue := config.GetReservedParamValue(ctx.Options, config.RetryCountOldParam)
	if retryCountKey == util.NullString {
		return config.IsValidRetryCount(config.RetryCountParam, ctx.Command.Profile.RetryCount)
	}
	retryCount, err := config.CheckRetryCount(retryCountKey, retryCountValue)
	if err == nil {
		ctx.Command.Profile.RetryCount = retryCount
	}
	return err
}

func getInputProjectId(ctx *model.Context) (systemProjectIdKey string, systemProjectIdValue string, err error) {
	// 从jsonInput获取project_id,project-id
	systemProjectIdKey, systemProjectIdValue = getJsonInputProjectId(ctx)
	if systemProjectIdKey != util.NullString {
		if systemProjectIdValue == util.NullString {
			err = util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, systemProjectIdKey))
			return
		}
		if err = executionWhenCustomInJsonInput(ctx, systemProjectIdValue, false); err != nil {
			err = util.UseTagError(err)
			return
		}
		ctx.PathParams[model.ApiParamProjectId] = &common.InputParam{Value: systemProjectIdValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
		ctx.ProjectIdParam = &common.InputParam{Value: systemProjectIdValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
		return
	}
	// 从命令行获取project_id,cli-project-id,project-id
	inputProjectId, ok := ctx.AuthParams[model.ApiParamProjectId]
	if ctx.Command.HasProjectIdParam && ok {
		ctx.ProjectIdParam = inputProjectId
		systemProjectIdKey = model.ApiParamProjectId
		systemProjectIdValue = inputProjectId.Value
		return
	}
	projectIdKey, projectIdValue := config.GetReservedParamValue(ctx.AuthParams, config.ProjectIdOldParam)
	if projectIdKey != util.NullString {
		ctx.ProjectIdParam = projectIdValue
		systemProjectIdKey = projectIdKey
		systemProjectIdValue = projectIdValue.Value
		return
	}
	return
}

func getJsonInputProjectId(ctx *model.Context) (projectIdKey string, projectIdValue string) {
	if !ctx.HaveParsedJsonInput() || ctx.Command.JsonInputInfo.Content.Path == nil {
		return
	}
	for paramKey, paramValue := range ctx.Command.JsonInputInfo.Content.Path {
		if _, ok := paramValue.([]interface{}); ok {
			continue
		}
		val, err := util.InterfaceToString(paramKey, paramValue)
		if err != nil {
			continue
		}
		if paramKey == model.ApiParamProjectId {
			projectIdKey = paramKey
			projectIdValue = val
			return
		} else if paramKey == config.ProjectIdOldParam {
			projectIdKey = paramKey
			projectIdValue = val
		}
	}
	return
}

func needSetAuthTypeMode(authMode common.AuthMode) bool {
	return authMode == common.AkSk || authMode == common.Sso
}

func buildAuthMode(ctx *model.Context, cliRequest *model.CLIRequest) error {
	cliRequest.AuthMode = make([]common.AuthMode, len(cliRequest.HostList))
	if !strings.EqualFold("iotda", ctx.Command.Service) || !needSetAuthTypeMode(ctx.Command.Profile.AuthMode) {
		for i := range cliRequest.AuthMode {
			cliRequest.AuthMode[i] = ctx.Command.Profile.AuthMode
		}
		return nil
	}
	// iotda服务用户指定是否需要使用衍生AKSK的Auth方式，此处校验参数值是否正确
	authTypeKey, authTypeValue := config.GetReservedParamValue(ctx.Options, config.AuthTypeParam)
	if authTypeValue.Value != util.NullString && authTypeValue.Value != model.DerivedSignAuthType {
		return errors.New(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, authTypeKey, model.DerivedSignAuthType))
	}
	ctx.Command.Profile.AuthType = authTypeValue.Value
	for i := range cliRequest.AuthMode {
		if ctx.Command.Profile.AuthMode == common.AkSk && authTypeValue.Value == model.DerivedSignAuthType {
			cliRequest.AuthMode[i] = common.DerivedAkSk
		} else {
			cliRequest.AuthMode[i] = ctx.Command.Profile.AuthMode
		}
	}
	return nil
}

func buildRequest(ctx *model.Context, cliRequest *model.CLIRequest, regionValue *common.InputParam) error {
	// HostList,Path,Query三个参数可能会出现在debug信息中，故同时构造ctx.debugRequest的此三部分参数；其余信息只会出现在dryRun中，故只处理dryRun的情形
	buildEndpointAndHostList(ctx, cliRequest)
	var err error
	if err = buildPath(ctx, cliRequest, regionValue); err != nil {
		return util.UseTagError(err)
	}
	if err = buildQuery(ctx, cliRequest); err != nil {
		return util.UseTagError(err)
	}
	if err = buildRequestBody(ctx, cliRequest); err != nil {
		return err
	}
	if err = buildFormData(ctx, cliRequest); err != nil {
		return err
	}
	if err = buildHeader(ctx, cliRequest); err != nil {
		return util.UseTagError(err)
	}
	if err = buildCookie(ctx, cliRequest); err != nil {
		return util.UseTagError(err)
	}

	cliRequest.Scheme = model.HttpsScheme
	if err = buildAuthMode(ctx, cliRequest); err != nil {
		return util.UseTagError(err)
	}
	if ctx.Command.Profile.AuthMode == common.XAuthToken {
		return nil
	}
	if ctx.Command.Profile.AuthMode == common.AkSk {
		if config.IsGlobalService {
			return addDomainIdHeader(ctx, cliRequest)
		}
		addProjectIdHeader(ctx, cliRequest, regionValue)
	}
	return nil
}

// 全局服务的AK/SK模式时，请求头添加 "X-Domain-Id"
func addDomainIdHeader(ctx *model.Context, cliRequest *model.CLIRequest) error {
	// 当云服务API本身包含"X-Domain-Id"参数时，不再自动赋值，避免原参数值被覆盖
	if domainHeader, ok := cliRequest.Headers[HeaderXDomainId]; ok && domainHeader != nil && domainHeader.Value != util.NullString {
		return nil
	}
	// 当云服务API不经过IAM时，请求头不必添加 "X-Domain-Id"
	if !cliRequest.XApiExplorerAuth {
		return nil
	}
	if ctx.DomainIdParam != nil && ctx.DomainIdParam.Value != util.NullString {
		cliRequest.Headers[HeaderXDomainId] = ctx.DomainIdParam
		return nil
	}
	if ctx.Command.Profile.DomainId == util.NullString {
		setDomainIdByRemote(ctx)
	}
	if ctx.Command.Profile.DomainId != util.NullString {
		cliRequest.Headers[HeaderXDomainId] = &common.InputParam{Value: ctx.Command.Profile.DomainId, IsCustom: false, IsEncrypt: false, HasParsed: true}
		return nil
	}
	return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_GLOBAL_MUST_ERROR, util.CliShortName))
}

// 非全局服务的AK/SK模式时，请求头添加 "X-Project-Id"
func addProjectIdHeader(ctx *model.Context, cliRequest *model.CLIRequest, regionValue *common.InputParam) {
	// 当云服务API本身包含"X-Project-Id"参数时，不再自动赋值，避免原参数值被覆盖
	if projectHeader, ok := cliRequest.Headers[HeaderXProjectId]; ok && projectHeader != nil && projectHeader.Value != util.NullString {
		return
	}
	// 当云服务API不经过IAM时，请求头不必添加 "X-Project-Id"
	if !cliRequest.XApiExplorerAuth {
		return
	}
	if ctx.ProjectIdParam != nil && ctx.ProjectIdParam.Value != util.NullString {
		cliRequest.Headers[HeaderXProjectId] = ctx.ProjectIdParam
		return
	}
	// 已指定X-Project-Id请求头参数时，直接使用用户指定参数
	_, projectIdValue := config.GetReservedParamValue(ctx.Options, config.XProjectIdParam)
	if projectIdValue.Value != util.NullString {
		cliRequest.Headers[HeaderXProjectId] = &common.InputParam{Value: projectIdValue.Value, IsCustom: false, IsEncrypt: false, HasParsed: true}
		return
	}

	if !ctx.Command.HasProjectIdParam {
		setProjectIdByRemote(ctx, regionValue)
	}
	if ctx.Command.Profile.ProjectId != util.NullString {
		cliRequest.Headers[HeaderXProjectId] = &common.InputParam{Value: ctx.Command.Profile.ProjectId, IsCustom: false, IsEncrypt: false, HasParsed: true}
	}
}

func constructCLIRequest(ctx *model.Context, regionValue *common.InputParam) (model.CLIRequest, error) {
	cliRequest := model.GetCliRequestFromCtx(ctx)
	err := buildRequest(ctx, &cliRequest, regionValue)
	return cliRequest, err
}

func buildInputParams(command *model.Command, inputParams []string) (common.InputParams, error) {
	params := make(common.InputParams, len(inputParams))
	for _, param := range inputParams {
		paramKey, paramValue := getParamKeyAndValue(param)
		if paramKey == util.NullString {
			return params, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_FORMAT_ERROR, param))
		}
		if paramValue == util.NullString {
			if strings.EqualFold(paramKey, util.ParamPrefix+util.Help) {
				command.SetHelp(true)
			} else if strings.EqualFold(paramKey, util.ParamPrefix+util.Skeleton) {
				command.SetSkeleton(true)
			}
		}
		if command.GetAutoComplete() {
			paramValue = util.UnquoteValue(paramValue)
		}
		params[paramKey] = &common.InputParam{Value: paramValue, IsCustom: config.IsCustom(paramValue)}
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
		// 参数为"--key=value"的类型,按照规则分为key、value,2的含义为去掉字符串开始的"--"
		if (idx > 2) && (idx < len(param)-1) {
			paramKey = param[2:idx]
			paramValue = param[idx+1:]
		} else if idx == len(param)-1 {
			paramKey = param[2:idx]
		}
	}
	return
}
