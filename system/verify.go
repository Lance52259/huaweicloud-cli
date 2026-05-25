// Package system
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2026. All rights reserved.
package system

import (
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

// 校验系统命令的operation是否合法
func checkMultiCmdInput(cmd *model.Command, allowOperations []string) bool {
	if cmd.Operation == util.NullString {
		if !cmd.GetHelp() {
			util.Errorln(util.UseTagError(util.GetMessage(util.MSG_OPERATION_NO_ERROR)))
		}
		return false
	}
	if !util.IsElemInSliceIgnoreCase(cmd.Operation, allowOperations) {
		util.Errorln(util.UseTagError(util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_ERROR, cmd.Operation)))
		return false
	}
	return true
}

func getParamMapAndCheck(ctx *model.Context) error {
	validParamMap, ok := model.GetSystemParamMap()[ctx.Command.Service]
	if !ok {
		// 表示此系统命令参数无需校验
		return nil
	}
	validParamsFunc, ok := validParamMap[ctx.Command.Operation]
	if !ok {
		return nil
	}
	validParams := validParamsFunc()
	if err := checkSystemParamKey(ctx.InputParams, validParams); err != nil {
		return err
	}
	// 因为入参的混乱,即有可能包含cli-xx和xx的任何数据,在此时对入参进行清理和归整
	return checkSystemParamValue(ctx, validParams)
}

// 校验系统级命令的参数是否是该命令允许输入的参数；同时校验参数是否输入了多种指定output类型的参数
func checkSystemParamKey(inputParams common.InputParams, sysParam []string) error {
	if len(sysParam) == 0 {
		if len(inputParams) > 0 {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, model.BuildInvalidParamMess(inputParams)))
		}
		return nil
	}
	var flag bool
	for inputParamKey, inputParamValue := range inputParams {
		flag = false
		for _, param := range sysParam {
			// 若参数等于系统参数或带cli-前缀的系统参数
			if inputParamKey == param {
				flag = true
				break
			}
			cliParam, ok := config.ReservedParamLib[param]
			if ok && inputParamKey == cliParam {
				flag = true
				break
			}
		}
		if !flag {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, inputParamKey))
		}
		if inputParamValue.Value != util.NullString {
			continue
		}
		cliUserKey, ok := config.ReservedParamLib[inputParamKey]
		if !ok {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, inputParamKey))
		}
		cliUserValue, ok := inputParams[cliUserKey]
		if !ok {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, inputParamKey))
		} else if cliUserValue.Value == util.NullString {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, cliUserKey))
		}
	}
	return nil
}
