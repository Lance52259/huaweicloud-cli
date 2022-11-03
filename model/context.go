// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"strings"
)

// 初始化空context和其各参数集合
func InitializeNewCLIContext() *Context {
	return &Context{
		InputParams:    make(meta.InputParams),
		Options:        make(meta.InputParams),
		PathParams:     make(meta.InputParams),
		QueryParams:    make(meta.InputParams),
		HeaderParams:   make(meta.InputParams),
		FormData:       make(meta.InputParams),
		CookieParams:   make(meta.InputParams),
		AuthParams:     make(meta.InputParams),
		BodyParams:     make(meta.InputParams),
		Command:        InitCommand(),
		DebugRequest:   meta.CLIRequest{Headers: meta.InputParams{}, Cookie: meta.InputParams{}},
		ProjectIdParam: &meta.InputParamValue{},
		DomainIdParam:  &meta.InputParamValue{},
	}
}

// 初始化空Command和其Conf属性
func InitCommand() *Command {
	return &Command{Conf: &config.Conf{Offline: config.GetOfflineByRegion(), Language: config.GetLangByZone()}}
}

// 构建调用中间服务的API时专用的Context
func InitializeMiddleContext(conf *config.Conf, profile *config.Profile) *Context {
	return &Context{
		InputParams:    make(meta.InputParams),
		FormData:       make(meta.InputParams),
		CookieParams:   make(meta.InputParams),
		AuthParams:     make(meta.InputParams),
		BodyParams:     make(meta.InputParams),
		Options:        make(meta.InputParams),
		PathParams:     make(meta.InputParams),
		QueryParams:    make(meta.InputParams),
		HeaderParams:   make(meta.InputParams),
		Command:        &Command{Conf: conf, Profile: profile},
		DebugRequest:   meta.CLIRequest{Headers: meta.InputParams{}, Cookie: meta.InputParams{}},
		ProjectIdParam: &meta.InputParamValue{},
		DomainIdParam:  &meta.InputParamValue{}}
}

func GetCliRequestFromCtx(ctx *Context) meta.CLIRequest {
	cliRequest := ctx.Command.Definition.Request
	if cliRequest.Headers == nil {
		cliRequest.Headers = make(meta.InputParams)
	}
	if cliRequest.Cookie == nil {
		cliRequest.Cookie = make(meta.InputParams)
	}
	ctx.DebugRequest = cliRequest
	return cliRequest
}

// 校验用户是否已经使用jsonInput传入参数
func (ctx *Context) HaveParsedJsonInput() bool {
	return ctx.Command != nil && ctx.Command.JsonInputInfo != nil && ctx.Command.JsonInputInfo.JsonContent != nil
}

// 判断当前参数是否是数组类型的参数
func ParamTypeIsItem(paramType string) bool {
	return strings.HasPrefix(paramType, string(ArrayType))
}

// 将参数中最后一个字段为数组的索引转为模板中的N
func ReplaceLastDigits(srcString string) string {
	lastField := srcString[strings.LastIndex(srcString, util.Separator)+1:]
	if util.IsDigits(lastField) {
		return srcString[:strings.LastIndex(srcString, util.Separator)+1] + util.ParamArray
	}
	return srcString
}

// 若command的customProfile属性为空，则向其设置
func (c *Command) SetCustomProfile(options meta.InputParams) error {
	if c.Conf != nil && c.Conf.CustomProfile != nil {
		return nil
	}
	profileKey, profileName := config.GetReservedParamValue(options, config.ProfileField)
	if len(profileKey) > 0 {
		return config.GetCustomProfileByProfileName(c.Conf, profileName, profileKey)
	}
	return config.LoadCurrentProfile(c.Conf)
}

// 在transformInputParam方法之前根据当前命令行的参数获取profile
func (c *Command) SetApiCustomProfile(params meta.InputParams, paramKey string) error {
	if c.Conf != nil && c.Conf.CustomProfile != nil {
		return nil
	}
	var profileKey string
	var profileName *meta.InputParamValue
	if paramKey == config.ProfileFieldWithCli || paramKey == config.ProfileField {
		// 如果当前入参是profile或者cli-profile，不必再提示“优先使用xxx”，但此时可能是在解析作为api参数的profile，故还是要按优先级处理
		profileKey, profileName = config.GetReservedParamValue(params, config.ProfileField)
	} else {
		profileKey, profileName = config.GetReservedParamValueAndWarning(params, config.ProfileField)
	}
	if profileKey != util.NullString {
		return c.GetApiCommandCustomProfileByParam(profileName, profileKey)
	}
	return config.LoadCurrentProfile(c.Conf)
}

func (c *Command) GetApiCommandCustomProfileByParam(profileName *meta.InputParamValue, profileKey string) error {
	if profileKey == config.ProfileFieldWithCli {
		return config.GetCustomProfileByProfileName(c.Conf, profileName, profileKey)
	}
	if profileName.ParamType == util.NullString {
		if c.IsAutoComplete || c.IsHelp {
			// 自动补全时,无cli-profile参数的情况下,直接返回当前接口中的profile值
			return config.GetCustomProfileByProfileName(c.Conf, profileName, profileKey)
		}
		_, customizeBodyApi := IsSpecialServiceApi(c.Service, c.Operation)
		if !customizeBodyApi {
			profileName.ParamType = meta.SysAndApiTypeParam
			// 非特殊接口则不询问用户参数位置归属,直接根据profile的名称返回profile的值
			return config.GetCustomProfileByProfileName(c.Conf, profileName, profileKey)
		}
		if err := IsInCustomizeBody(profileName, config.ProfileField, customizeBodyApi); err != nil {
			return err
		}
	}
	if profileName.ParamType == meta.SystemTypeParam || profileName.ParamType == meta.SysAndApiTypeParam {
		return config.GetCustomProfileByProfileName(c.Conf, profileName, profileKey)
	} else {
		return config.LoadCurrentProfile(c.Conf)
	}
}

// 执行系统命令时，获取用于解析用户custom参数的配置项
func (c *Command) GetSystemCommandCustomProfile(inputParams meta.InputParams) error {
	profileKey, profileName := config.GetReservedParamAndDeleteRedundant(inputParams, config.ProfileField)
	if profileKey != util.NullString {
		return config.GetCustomProfileByProfileName(c.Conf, profileName, profileKey)
	}
	return config.LoadCurrentProfile(c.Conf)
}
