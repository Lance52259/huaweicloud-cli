// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2024-2024. All rights reserved.
package cli

import (
	"bytes"
	"errors"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/resource"
	"hwcloudcli/util"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"
)

func initRecord(ctx *model.Context, regionValue *common.InputParam) {
	if ctx.Record == nil {
		ctx.Record = &model.Record{TimeConsuming: time.Now().UnixMilli()}
	}
	ctx.Record.ProductShort = ctx.Command.Service
	if split := strings.Split(ctx.Command.Operation, util.RefSeparator); len(split) == 2 {
		ctx.Record.ApiName = split[0]
		ctx.Record.ApiVersion = split[1]
	} else {
		ctx.Record.ApiName = ctx.Command.Operation
	}
	ctx.Record.RegionId = regionValue.Value
	ctx.Record.Method = ctx.Command.Request.Method
	ctx.Record.Url = ctx.Command.Request.Path
}

// 入参为指针类型，是为了defer调用此方法时，传入正确的err信息
func sendRecord(ctx *model.Context, cliErr *error) {
	if ctx.Record == nil {
		return
	}
	if ctx.Record.TimeConsuming != 0 {
		ctx.Record.TimeConsuming = time.Now().UnixMilli() - ctx.Record.TimeConsuming
	}
	errMsg := *cliErr
	if cliErr != nil && errMsg != nil {
		var cliError util.CliErrorType
		if errors.As(errMsg, &cliError) {
			ctx.Record.CliResponse = cliError.GetErrorMessage()
		} else {
			ctx.Record.CliResponse = errMsg.Error()
		}
	}
	// 记录脱敏后的CLI命令
	anonymousParams := []string{config.XAuthTokenParam, config.PasswordParam, config.AccessKeyParam,
		config.SecretKeyParam, config.SecurityTokenParam}
	ctx.Record.CliCommand = util.CliShortName + util.OneSpaceStr + ctx.Command.Service + util.OneSpaceStr + ctx.Command.Operation
	var paramList = make([]string, 0)
	var reservedParamKey string
	var ok bool
	for k, v := range ctx.InputParams {
		// 标准化系统参数名称
		if reservedParamKey, ok = config.ReservedParamLib[k]; ok && v.ParamPosition != common.ApiPosParam {
			k = reservedParamKey
		}
		if util.IsElemInSlice(k, []string{config.WaiterParam, config.JsonFilterParam}) ||
			util.IsElemInSlice(k, config.GetExpiredParams()) {
			// 对结果的过滤参数、不推荐的旧参数不记录,避免后续推荐此类参数
			continue
		} else if util.IsElemInSlice(k, anonymousParams) || v.IsEncrypt {
			paramList = append(paramList, util.ParamPrefix+k+util.EqualSign+util.AnonymousString)
		} else {
			paramList = append(paramList, util.ParamPrefix+k+util.EqualSign+v.Value)
		}
	}
	// 对参数进行排序,保证相同命令内容一致，方便Nemo进行去重
	sort.Strings(paramList)
	if len(paramList) > 0 {
		ctx.Record.CliCommand = ctx.Record.CliCommand + util.OneSpaceStr + strings.Join(paramList, util.OneSpaceStr)
	}
	bodyStr, err := util.ConvertMapToJsonStr(ctx.Record)
	if err != nil {
		return
	}
	// 发送请求记录命令相关内容
	if ctx.Command.Profile == nil {
		return
	}
	request, err := http.NewRequest(util.PostMethod, resource.ReportUrl, bytes.NewBuffer([]byte(bodyStr)))
	if err != nil {
		return
	}
	if err = model.GetCred(request, ctx.Command.Profile, ctx.Command.Profile.AuthMode); err != nil {
		return
	}
	_, _ = model.SendSimpleRequest(request, 2*time.Second, 2*time.Second)
}

// 给Record对象赋值response相关内容
func setRecord(response *http.Response, record *model.Record) (string, error) {
	if response == nil || response.Body == nil {
		return util.NullString, util.OpenApiTagError(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED,
			util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR)))
	}
	bodyByte, err := io.ReadAll(response.Body)
	if err != nil {
		return util.NullString, util.CliTagError(util.GetMessageWithOneParam(util.MSG_READ_RESPONSE_FAILED, err.Error()))
	}
	bodyStr := string(bodyByte)
	defer response.Body.Close()
	// 把response的body内容重新写入，供后续读取
	response.Body = io.NopCloser(bytes.NewBuffer(bodyByte))
	if record != nil {
		// 只根据StatusCode判断是不行的,因为有的API失败响应也会用200返回,比如CloudPipeline服务
		record.Result = util.IsSuccess(response.StatusCode) &&
			!strings.Contains(bodyStr, "error") && !strings.Contains(bodyStr, "failed")
		record.StatusCode = response.StatusCode
		record.RequestId = util.GetReqId(response)
	}
	return bodyStr, nil
}
