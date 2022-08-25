// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package system

import (
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

// 校验系统命令的operation是否合法
func checkMultiCmdInput(command *model.Command, allowOperations []string) bool {
	if command.Operation == util.NullString {
		if !command.IsHelp {
			util.Errorln(util.UseTagError(util.GetMessage(util.MSG_OPERATION_NO_ERROR)))
		}
		return false
	}
	if !util.IsElemInSliceIgnoreCase(command.Operation, allowOperations) {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_ERROR, command.Operation)))
		return false
	}
	return true
}

func getParamMapAndCheck(ctx *model.Context) error {
	validParamMap, ok := model.SystemParamMap[ctx.Command.Service]
	if !ok {
		return nil
	}
	validParams, ok := validParamMap[ctx.Command.Operation]
	if !ok {
		return nil
	}
	if err := checkSystemParamKey(ctx.InputParams, validParams); err != nil {
		return err
	}
	// 因为入参的混乱,即有可能包含cli-xx和xx的任何数据,在此时对入参进行清理和归整
	return checkSystemParamValue(ctx, validParams)
}

// 校验系统级命令的参数是否是该命令允许输入的参数；同时校验参数是否输入了多种指定output类型的参数
func checkSystemParamKey(userParams meta.UserParams, sysParam []string) error {
	if len(sysParam) == 0 {
		if len(userParams) > 0 {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, model.BuildInvalidParamMess(userParams)))
		}
		return nil
	}
	var flag bool
	for paramKey, userParamValue := range userParams {
		flag = false
		for _, param := range sysParam {
			// 若参数等于系统参数或带cli-前缀的系统参数
			if paramKey == param {
				flag = true
				break
			}
			cliParam, ok := config.ReservedParamLib[param]
			if ok && paramKey == cliParam {
				flag = true
				break
			}
		}
		if !flag {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, paramKey))
		}
		if userParamValue.Value != util.NullString {
			continue
		}
		cliUserKey, ok := config.ReservedParamLib[paramKey]
		if !ok {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey))
		}
		cliUserValue, ok := userParams[cliUserKey]
		if !ok {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey))
		} else if cliUserValue.Value == util.NullString {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, cliUserKey))
		}
	}
	return nil
}
