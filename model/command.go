// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package model

import (
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"net/http"
	"strconv"
	"strings"
	"time"
)

// 对iam服务做特殊处理
func (c *Command) SetServiceCustomOperation() {
	if !strings.EqualFold(c.Service, IamServer) {
		return
	}
	operations := []string{"KeystoneCreateUserTokenByPassword", "KeystoneCreateAgencyToken", "KeystoneCreateUserTokenByPasswordAndMFA"}
	if util.IsElemInSliceIgnoreCase(strings.Split(c.Operation, util.RefSeparator)[0], operations) {
		c.HandleAfterRequest = IamPrintToken
	}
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
		result = "{\"response_body\":" + result + ",\"response_header\":" + string(headerByte) + "}"
		util.ProcessOutput(result, cliCtx.Command.Output, cliCtx.Write)
	}
}

// true代表timeout的值是从命令行输入的参数中获取
func setTimeoutByCondition(ctx *Context, standardTimeoutParam string) (*meta.InputParam, error) {
	timeoutKey, timeoutValue := config.GetReservedParamValueAndWarning(ctx.InputParams, standardTimeoutParam)
	if timeoutKey == util.NullString {
		return &meta.InputParam{}, nil
	}
	timeoutValue.ParamPosition = meta.SysAndApiPosParam
	err := ctx.ParseCustomParamValue(timeoutValue, timeoutKey)
	if err != nil {
		return &meta.InputParam{}, err
	}
	err = setTimeout(timeoutKey, standardTimeoutParam, timeoutValue)
	return timeoutValue, err
}

func setTimeout(paramName, standardTimeoutParam string, value *meta.InputParam) error {
	timeout, err := strconv.Atoi(value.Value)
	if err != nil || timeout <= 0 {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramName, fmt.Sprintf("Min.: %d", config.MinTimeout)))
	}
	config.TimeoutMap[standardTimeoutParam] = time.Duration(timeout) * time.Second
	return nil
}

// 校验参数的格式是否合法；同时预处理readTimeout和connectTimeout的值:默认cli-xxx优先处理
func CheckTimeoutParams(ctx *Context) error {
	// 设置readTimeout的值
	readTimeoutInCommand, err := setTimeoutByCondition(ctx, config.ReadTimeout)
	if err != nil {
		return err
	}
	// 设置connectTimeout的值
	connectTimeoutInCommand, err := setTimeoutByCondition(ctx, config.ConnectTimeout)
	if err != nil {
		return err
	}

	if readTimeoutInCommand.Value != util.NullString && connectTimeoutInCommand.Value != util.NullString {
		util.CLIDebug(fmt.Sprintf("Read and connection timeouts are %ss and %ss respectively.", ValueForDebug(readTimeoutInCommand), ValueForDebug(connectTimeoutInCommand)))
		return nil
	}
	return getTimeoutFromConfigure(ctx, readTimeoutInCommand, connectTimeoutInCommand)
}

func getTimeoutFromConfigure(context *Context, readTimeoutInCommand, connectTimeoutInCommand *meta.InputParam) error {
	err := context.Command.SetApiCustomProfile(context.InputParams, config.ReadTimeout)
	if err != nil {
		profileKey, _ := config.GetReservedParamValue(context.InputParams, config.ProfileField)
		if profileKey == util.NullString && (config.NoConfigExistError(err.Error()) || config.NoProfileExistError(err.Error())) {
			util.CLIDebug(fmt.Sprintf("Read and connection timeouts are %gs and %gs respectively.", config.TimeoutMap[config.ReadTimeout].Seconds(), config.TimeoutMap[config.ConnectTimeout].Seconds()))
			return nil
		}
		return err
	}
	// 从配置文件中取值
	if readTimeoutInCommand.Value == util.NullString && context.Command.Conf.CustomProfile.ReadTimeout > 0 {
		config.TimeoutMap[config.ReadTimeout] = time.Duration(context.Command.Conf.CustomProfile.ReadTimeout) * time.Second
		readTimeoutInCommand.Value = strconv.Itoa(context.Command.Conf.CustomProfile.ReadTimeout)
	}
	if connectTimeoutInCommand.Value == util.NullString && context.Command.Conf.CustomProfile.ConnectTimeout > 0 {
		config.TimeoutMap[config.ConnectTimeout] = time.Duration(context.Command.Conf.CustomProfile.ConnectTimeout) * time.Second
		connectTimeoutInCommand.Value = strconv.Itoa(context.Command.Conf.CustomProfile.ConnectTimeout)
	}
	util.CLIDebug(fmt.Sprintf("Read and connection timeouts are %ss and %ss respectively.", ValueForDebug(readTimeoutInCommand), ValueForDebug(connectTimeoutInCommand)))
	return nil
}
