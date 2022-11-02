// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"strings"
)

// 当检测到jsonInput文件中有custom参数时，由用户确认是否继续解析和执行当前命令
func executionWhenCustomInJsonInput(ctx *model.Context, val string, isBodyParam bool) error {
	if ctx.ConfirmCustomJsonInput {
		return nil
	}
	if isBodyParam {
		if !strings.Contains(val, config.CustomPrefix) {
			return nil
		}
	} else {
		if !config.IsCustom(val) {
			return nil
		}
	}
	util.WarnWithOutLineWrap(util.GetMessageWithOneParam(util.MSG_CAN_NOT_USE_CUSTOM_IN_JSONINPUT_TIP, ctx.Command.JsonInputInfo.JsonKey))
	flag, err := util.ReadUserConfirm()
	if err != nil {
		return util.UseTagError(util.GetMessage(util.MSG_INVALID_PARAMETER))
	}
	if !flag {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CUSTOM_PARAM_KEY_NOT_ALLOW_ERROR, ctx.Command.JsonInputInfo.JsonKey))
	}
	ctx.ConfirmCustomJsonInput = true
	return nil
}

// dryRun模式下构造请求体时，对敏感/加密custom参数匿名处理
func valueForDryRun(param *meta.InputParamValue) string {
	if isDryRun() && param.IsEncrypt {
		return util.AnonymizeAll()
	}
	return param.Value
}

// 参数值为空对象时，构造请求体，根据其内容返回构造body时的值
func valueForBlank(paramValue *meta.InputParamValue, vt simplifyValueType) interface{} {
	if isDryRun() && paramValue.IsEncrypt {
		return util.AnonymizeAll()
	}
	switch vt {
	case blankString:
		return util.NullString
	case blankMap:
		return blankMapValue
	case blackArr:
		return blankArrValue
	}
	return paramValue.Value
}
