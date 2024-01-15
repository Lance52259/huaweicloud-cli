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
	"net/http"
	"sort"
	"strings"
	"time"
)

// 给Record对象赋值调用API的相关信息
func setApiMsg(ctx *model.Context, regionValue *common.InputParam) {
	if !util.IsElemInSlice(util.Station, util.NeedRecordStation) || ctx.Record == nil {
		return
	}
	ctx.Record.ProductShort = ctx.Command.Service
	// split长度为2时,表示该API有版本号,需分别记录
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
	if !util.IsElemInSlice(util.Station, util.NeedRecordStation) || ctx.Record == nil {
		return
	}
	if ctx.Record.TimeConsuming != 0 {
		ctx.Record.TimeConsuming = time.Now().UnixMilli() - ctx.Record.TimeConsuming
	}
	setCliResponse(ctx.Record, cliErr)
	setCliCommand(ctx)
	bodyStr, err := util.ConvertMapToJsonStr(ctx.Record)

	if err != nil {
		return
	}
	// 发送请求记录命令相关内容不展示期间的debug信息,命令执行最后记录,无需备份原始的DebugMode
	// 发送请求记录命令相关内容不记录日志，命令执行最后记录,无需备份原始的CliLog
	util.DebugMode = false
	util.CliLog = nil
	if ctx.Command.Profile == nil {
		return
	}
	req, err := http.NewRequest(util.PostMethod, resource.ReportUrl, bytes.NewBuffer([]byte(bodyStr)))
	if err != nil || model.GetCred(req, ctx.Command.Profile, ctx.Command.Profile.AuthMode) != nil {
		return
	}
	model.SendSimpleRequest(req, time.Second, time.Second)
}

func setCliResponse(record *model.Record, cliErr *error) {
	if record == nil {
		return
	}
	if cliErr == nil {
		return
	}
	errMsg := *cliErr
	if errMsg == nil {
		return
	}
	var cliError util.CliErrorType
	if errors.As(errMsg, &cliError) {
		record.CliResponse = cliError.GetErrorMessage()
	} else {
		record.CliResponse = errMsg.Error()
	}
}

// 给Record对象赋值response相关内容
func setApiResponse(rsp *http.Response, record *model.Record, bodyStr string) {
	if !util.IsElemInSlice(util.Station, util.NeedRecordStation) || record == nil {
		return
	}
	// 只根据StatusCode判断是不行的,因为有的API失败响应也会用200返回,比如CloudPipeline服务
	record.Result = util.IsSuccess(rsp.StatusCode) &&
		!strings.Contains(strings.ToLower(bodyStr), "error") &&
		!strings.Contains(strings.ToLower(bodyStr), "fail")
	record.StatusCode = rsp.StatusCode
	record.RequestId = util.GetReqId(rsp)
}

// 给Record对象赋值CLI命令行信息
func setCliCommand(ctx *model.Context) {
	// 记录脱敏后的CLI命令
	ctx.Record.CliCommand = util.CliShortName + util.OneSpaceStr + ctx.Command.Service + util.OneSpaceStr + ctx.Command.Operation
	var paramList = make([]string, 0)
	var reservedParamKey string
	var ok bool
	for k, v := range ctx.InputParams {
		// 标准化系统参数名称
		if reservedParamKey, ok = config.ReservedParamLib[k]; ok && v.ParamPosition != common.ApiPosParam {
			k = reservedParamKey
		}
		if v.ParamPosition != common.ApiPosParam && util.IsElemInSlice(k, []string{config.WaiterParam, config.JsonFilterParam}) ||
			util.IsElemInSlice(k, config.GetExpiredParams()) {
			// 对结果的过滤参数、不推荐的旧参数不记录,避免后续推荐此类参数
			continue
		} else if (v.ParamPosition != common.ApiPosParam && util.IsElemInSlice(k, anonymousParams)) || v.IsEncrypt {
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
}
