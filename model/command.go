// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io/ioutil"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// 对obs服务和iam服务做特殊处理
func (c *Command) SetServiceCustomOperation() {
	switch strings.ToLower(c.Service) {
	case IamServer:
		initIamOperation(c)
	case ObsServer:
		initObsOperation(c)
	}
}

func obsReadFile(cliContext *Context, cliRequest *meta.CLIRequest) error {
	paramValue, ok := cliContext.PathParams[objectName]
	if !ok {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, objectName))
	}
	realPath, err := util.CheckUploadFileSize(paramValue.Value, objectName, util.MaxUploadFileSize)
	if err != nil {
		return err
	}
	_, filename, err := util.GetFileDirAndName(realPath)
	if err != nil {
		return err
	}
	cliRequest.ContentType, ok = config.ContentTypeMap[strings.ToLower(filepath.Ext(filename))]
	if !ok {
		cliRequest.ContentType = TagApplicationJson
	}
	jsonBytes, err := ioutil.ReadFile(realPath)
	if err != nil {
		if os.IsPermission(err) {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_READ_PARAM_FILE_PERMISSION_ERROR, objectName))
		}
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_READ_PARAM_FILE_ERROR, objectName, err.Error()))
	}
	cliRequest.Body = jsonBytes
	return nil
}

func obsSaveFile(result string, response *http.Response, cliContext *Context) error {
	ProcessOutput(result, cliContext)
	paramValue, ok := cliContext.PathParams[objectName]
	if !ok {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, objectName))
	}
	return util.DownloadFileToLocal(paramValue.Value, response.Body)
}

func initIamOperation(command *Command) {
	operations := []string{"KeystoneCreateUserTokenByPassword", "KeystoneCreateAgencyToken", "KeystoneCreateUserTokenByPasswordAndMFA"}
	if util.IsElemInSliceIgnoreCase(strings.Split(command.Operation, util.RefSeparator)[0], operations) {
		command.HandleAfterRequest = IamPrintToken
	}
}

func initObsOperation(command *Command) {
	splits := strings.Split(command.Operation, util.RefSeparator)
	if strings.EqualFold(splits[0], "GetObject") {
		command.HandleAfterRequest = obsSaveFile
	} else if strings.EqualFold(splits[0], "PutObject") {
		command.HandleBeforeRequest = obsReadFile
	}
}

func IamPrintToken(result string, response *http.Response, cliContext *Context) error {
	headerByte, err := util.ToEscapeByte(response.Header)
	if err != nil {
		util.Errorln(util.CliTagError(util.GetMessage(util.MSG_PARSE_RESPONSE_FAILED)))
		for k, v := range response.Header {
			fmt.Println(k + config.Colon + util.OneSpaceStr + strings.Join(v, util.Semicolon))
		}
		util.PrintPrettyJson(cliContext.Command.Output, result, nil)
	} else {
		result = "{\"response_body\":" + result + ",\"response_header\":" + string(headerByte) + "}"
		ProcessOutput(result, cliContext)
	}
	return nil
}

// true代表timeout的值是从命令行输入的参数中获取
func setTimeoutByCondition(context *Context, standardTimeoutParam string) (*meta.UserParamValue, error) {
	timeoutKey, timeoutValue := config.GetReservedParamValueAndWarning(context.InputParams, standardTimeoutParam, context.Command.IsAutoComplete)
	if timeoutKey == util.NullString {
		return &meta.UserParamValue{}, nil
	}
	timeoutValue.ParamType = meta.SysAndApiTypeParam
	err := context.ParseCustomParamValue(timeoutValue, timeoutKey)
	if err != nil {
		return &meta.UserParamValue{}, err
	}
	err = setTimeout(timeoutKey, standardTimeoutParam, timeoutValue)
	return timeoutValue, err
}

func setTimeout(paramName, standardTimeoutParam string, value *meta.UserParamValue) error {
	timeout, err := strconv.Atoi(value.Value)
	if err != nil || timeout <= 0 {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramName, fmt.Sprintf("Min.: %d", config.MinTimeout)))
	}
	config.TimeoutMap[standardTimeoutParam] = time.Duration(timeout) * time.Second
	value.IntValue = timeout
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

func getTimeoutFromConfigure(context *Context, readTimeoutInCommand, connectTimeoutInCommand *meta.UserParamValue) error {
	err := context.Command.SetApiCustomProfile(context.InputParams, config.ReadTimeout)
	if err != nil {
		profileKey, _ := config.GetReservedParamValue(context.InputParams, config.ProfileField)
		if profileKey == util.NullString && config.NoConfigExistError(err.Error()) {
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
