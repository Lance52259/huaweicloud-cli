// Package model
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2024. All rights reserved.
package model

import (
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"strings"
	"time"
)

// NewContext 初始化空Context和其各参数集合
func NewContext() *Context {
	return &Context{
		InputParams:    make(common.InputParams),
		Options:        make(common.InputParams),
		PathParams:     make(common.InputParams),
		QueryParams:    make(common.InputParams),
		HeaderParams:   make(common.InputParams),
		FormData:       make(common.InputParams),
		CookieParams:   make(common.InputParams),
		AuthParams:     make(common.InputParams),
		BodyParams:     make(common.InputParams),
		Command:        NewCommand(),
		Record:         NewRecord(),
		DebugRequest:   CLIDebugRequest{HostList: make([]string, 0)},
		ProjectIdParam: &common.InputParam{},
		DomainIdParam:  &common.InputParam{},
	}
}

// NewRecord 初始化空Record和命令开始时间
func NewRecord() *Record {
	if !util.IsElemInSlice(util.Station, util.NeedRecordStation) {
		return nil
	}
	return &Record{TimeConsuming: time.Now().UnixMilli()}
}

// NewMiddleContext 构建调用中间服务的API时专用的Context
func NewMiddleContext(conf *config.Conf, profile *config.Profile) *Context {
	return &Context{
		InputParams:    make(common.InputParams),
		FormData:       make(common.InputParams),
		CookieParams:   make(common.InputParams),
		AuthParams:     make(common.InputParams),
		BodyParams:     make(common.InputParams),
		Options:        make(common.InputParams),
		PathParams:     make(common.InputParams),
		QueryParams:    make(common.InputParams),
		HeaderParams:   make(common.InputParams),
		Command:        NewMiddleCommand(conf, profile),
		DebugRequest:   CLIDebugRequest{HostList: []string{}},
		ProjectIdParam: &common.InputParam{},
		DomainIdParam:  &common.InputParam{}}
}

func GetCliRequestFromCtx(ctx *Context) CLIRequest {
	cliRequest := ctx.Command.Request
	if cliRequest.Headers == nil {
		cliRequest.Headers = make(common.InputParams)
	}
	if cliRequest.Cookie == nil {
		cliRequest.Cookie = make(common.InputParams)
	}
	return cliRequest
}

// HaveParsedJsonInput 校验用户是否已经使用jsonInput传入参数
func (ctx *Context) HaveParsedJsonInput() bool {
	return ctx.Command != nil && ctx.Command.JsonInputInfo != nil && ctx.Command.JsonInputInfo.Content != nil
}

// IsArrayParamType 判断当前参数是否是数组类型的参数
func IsArrayParamType(paramType string) bool {
	return strings.HasPrefix(paramType, string(ArrayType))
}

// ReplaceLastDigits 将参数中最后一个字段为数组的索引转为模板中的N
func ReplaceLastDigits(srcString string) string {
	lastField := srcString[strings.LastIndex(srcString, util.Separator)+1:]
	if util.IsDigits(lastField) {
		return srcString[:strings.LastIndex(srcString, util.Separator)+1] + util.ParamArray
	}
	return srcString
}

// SetCustomProfile 若command的customProfile属性为空，则向其设置
func (c *Command) SetCustomProfile(options common.InputParams) error {
	if c.Conf != nil && c.Conf.CustomProfile != nil {
		return nil
	}
	profileKey, profileName := config.GetReservedParamValue(options, config.ProfileOldParam)
	if len(profileKey) > 0 {
		return config.GetCustomProfileByProfileName(c.Conf, profileName, profileKey)
	}
	return c.Conf.LoadCurrentProfile()
}

// SetApiCustomProfile 在transformInputParam方法之前根据当前命令行的参数获取profile
func (c *Command) SetApiCustomProfile(params common.InputParams, paramKey string) error {
	if c.Conf != nil && c.Conf.CustomProfile != nil {
		return nil
	}
	var profileKey string
	var profileName *common.InputParam
	if paramKey == config.ProfileParam || paramKey == config.ProfileOldParam {
		// 如果当前入参是profile或者cli-profile，不必再提示“优先使用xxx”，但此时可能是在解析作为api参数的profile，故还是要按优先级处理
		profileKey, profileName = config.GetReservedParamValue(params, config.ProfileOldParam)
	} else {
		profileKey, profileName = config.GetReservedParamValueAndWarning(params, config.ProfileOldParam)
	}
	if profileKey != util.NullString {
		return c.GetApiCommandCustomProfileByParam(profileName, profileKey)
	}
	return c.Conf.LoadCurrentProfile()
}

func (c *Command) GetApiCommandCustomProfileByParam(profileName *common.InputParam, profileKey string) error {
	if profileKey == config.ProfileParam {
		return config.GetCustomProfileByProfileName(c.Conf, profileName, profileKey)
	}
	if profileName.ParamPosition == util.NullString {
		if c.GetAutoComplete() || c.GetHelp() {
			// 自动补全时,无cli-profile参数的情况下,直接返回当前接口中的profile值
			return config.GetCustomProfileByProfileName(c.Conf, profileName, profileKey)
		}
		_, customizeBodyApi := IsSpecialServiceApi(c.Service, c.Operation)
		if !customizeBodyApi {
			profileName.ParamPosition = common.SysAndApiPosParam
			// 非特殊接口则不询问用户参数位置归属,直接根据profile的名称返回profile的值
			return config.GetCustomProfileByProfileName(c.Conf, profileName, profileKey)
		}
		if err := IsInCustomizeBody(profileName, config.ProfileOldParam, customizeBodyApi); err != nil {
			return err
		}
	}
	if profileName.ParamPosition == common.SystemPosParam || profileName.ParamPosition == common.SysAndApiPosParam {
		return config.GetCustomProfileByProfileName(c.Conf, profileName, profileKey)
	} else {
		return c.Conf.LoadCurrentProfile()
	}
}

// GetSystemCommandCustomProfile 执行系统命令时，获取用于解析用户custom参数的配置项
func (c *Command) GetSystemCommandCustomProfile(inputParams common.InputParams) error {
	if c.Conf != nil && c.Conf.CustomProfile != nil {
		return nil
	}
	profileKey, profileName := config.GetReservedParamAndDeleteRedundant(inputParams, config.ProfileOldParam)
	if profileKey != util.NullString {
		return config.GetCustomProfileByProfileName(c.Conf, profileName, profileKey)
	}
	return c.Conf.LoadCurrentProfile()
}
