// Package model
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package model

import (
	"fmt"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// SetServiceCustomOperation 对iam服务做特殊处理
func (c *Command) SetServiceCustomOperation() {
	if !strings.EqualFold(c.Service, IamServer) {
		return
	}
	operations := []string{"KeystoneCreateUserTokenByPassword", "KeystoneCreateAgencyToken", "KeystoneCreateUserTokenByPasswordAndMFA"}
	if util.IsElemInSliceIgnoreCase(strings.Split(c.Operation, util.RefSeparator)[0], operations) {
		c.HandleAfterRequest = IamPrintToken
	}
}

// NewCommand 初始化空Command和其各参数集合
func NewCommand() *Command {
	return &Command{cmdScenarios: &cmdScenarios{}}
}

// NewMiddleCommand 构建调用中间服务的API时专用的Command
func NewMiddleCommand(conf *config.Conf, profile *config.Profile) *Command {
	return &Command{cmdScenarios: &cmdScenarios{}, Conf: conf, Profile: profile}
}

func IamPrintToken(result string, response *http.Response, cliCtx *Context) {
	headerByte, err := util.ToEscapeByte(response.Header)
	if err != nil {
		util.Warnln(util.CliTagError(util.GetMessage(util.MSG_PARSE_RESPONSE_FAILED)))
		for k, v := range response.Header {
			fmt.Println(k + util.Colon + util.OneSpaceStr + strings.Join(v, util.Semicolon))
		}
		util.UnicodeAndPrintPrettyJson(cliCtx.Write, result)
	} else {
		util.ProcessOutput(fmt.Sprintf(`{"response_body":%s,"response_header":%s}`, result,
			string(headerByte)), cliCtx.Command.Output, cliCtx.Write)
	}
}

// true代表timeout的值是从命令行输入的参数中获取
func setTimeoutByCondition(ctx *Context, standardTimeoutParam string) (*common.InputParam, error) {
	timeoutKey, timeoutValue := config.GetReservedParamValueAndWarning(ctx.InputParams, standardTimeoutParam)
	if timeoutKey == util.NullString {
		return &common.InputParam{}, nil
	}
	timeoutValue.ParamPosition = common.SysAndApiPosParam
	err := ctx.ParseCustomParamValue(timeoutValue, timeoutKey)
	if err != nil {
		return &common.InputParam{}, err
	}
	err = setTimeout(timeoutKey, standardTimeoutParam, timeoutValue)
	return timeoutValue, err
}

func setTimeout(paramName, standardTimeoutParam string, value *common.InputParam) error {
	timeout, err := strconv.Atoi(value.Value)
	if err != nil || timeout <= 0 {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramName, fmt.Sprintf("Min.: %d", config.MinTimeout)))
	}
	config.TimeoutMap[standardTimeoutParam] = time.Duration(timeout) * time.Second
	return nil
}

// CheckTimeoutParams 校验参数的格式是否合法；同时预处理readTimeout和connectTimeout的值:默认cli-xxx优先处理
func CheckTimeoutParams(ctx *Context) error {
	// 设置readTimeout的值
	readTimeoutInCommand, err := setTimeoutByCondition(ctx, config.ReadTimeoutOldParam)
	if err != nil {
		return err
	}
	// 设置connectTimeout的值
	connectTimeoutInCommand, err := setTimeoutByCondition(ctx, config.ConnectTimeoutOldParam)
	if err != nil {
		return err
	}

	if readTimeoutInCommand.Value != util.NullString && connectTimeoutInCommand.Value != util.NullString {
		util.CLIDebug(fmt.Sprintf("Read and connection timeouts are %ss and %ss respectively.", ValueForDebug(readTimeoutInCommand), ValueForDebug(connectTimeoutInCommand)))
		return nil
	}
	return getTimeoutFromConfigure(ctx, readTimeoutInCommand, connectTimeoutInCommand)
}

func getTimeoutFromConfigure(ctx *Context, readTimeoutInCommand, connectTimeoutInCommand *common.InputParam) error {
	err := ctx.Command.SetApiCustomProfile(ctx.InputParams, config.ReadTimeoutOldParam)
	if err != nil {
		profileKey, _ := config.GetReservedParamValue(ctx.InputParams, config.ProfileOldParam)
		if profileKey == util.NullString && (config.NoConfigExistError(err.Error()) || config.NoProfileExistError(err.Error())) {
			util.CLIDebug(fmt.Sprintf("Read and connection timeouts are %gs and %gs respectively.", config.TimeoutMap[config.ReadTimeoutOldParam].Seconds(), config.TimeoutMap[config.ConnectTimeoutOldParam].Seconds()))
			return nil
		}
		return err
	}
	// 从配置文件中取值
	if readTimeoutInCommand.Value == util.NullString && ctx.Command.Conf.CustomProfile.ReadTimeout > 0 {
		config.TimeoutMap[config.ReadTimeoutOldParam] = time.Duration(ctx.Command.Conf.CustomProfile.ReadTimeout) * time.Second
		readTimeoutInCommand.Value = strconv.Itoa(ctx.Command.Conf.CustomProfile.ReadTimeout)
	}
	if connectTimeoutInCommand.Value == util.NullString && ctx.Command.Conf.CustomProfile.ConnectTimeout > 0 {
		config.TimeoutMap[config.ConnectTimeoutOldParam] = time.Duration(ctx.Command.Conf.CustomProfile.ConnectTimeout) * time.Second
		connectTimeoutInCommand.Value = strconv.Itoa(ctx.Command.Conf.CustomProfile.ConnectTimeout)
	}
	util.CLIDebug(fmt.Sprintf("Read and connection timeouts are %ss and %ss respectively.", ValueForDebug(readTimeoutInCommand), ValueForDebug(connectTimeoutInCommand)))
	return nil
}

func (c *Command) SetHelp(flag bool) {
	c.cmdScenarios.Help = flag
}

func (c *Command) SetAutoComplete(flag bool) {
	c.cmdScenarios.Autocomplete = flag
}

func (c *Command) SetSkeleton(flag bool) {
	c.cmdScenarios.Skeleton = flag
}

func (c *Command) GetHelp() bool {
	return c.cmdScenarios.Help
}

func (c *Command) GetAutoComplete() bool {
	return c.cmdScenarios.Autocomplete
}

func (c *Command) GetSkeleton() bool {
	return c.cmdScenarios.Skeleton
}
