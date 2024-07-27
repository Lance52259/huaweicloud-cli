// Package system
// Copyright (c) Huawei Technologies Co., Ltd. 2022-2024. All rights reserved.
package system

import (
	"fmt"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"os"
	"regexp"
	"strconv"
)

// 更新时，处理解压逻辑的zip结构体
type updateZip struct {
	readers   zipReader
	mdPath    string
	cliPath   string
	fileMode  os.FileMode
	totalSize int64
}

// 下载离线metadata时，处理解压逻辑的zip结构体
type metadataZip struct {
	readers   zipReader
	dstPath   string
	totalSize int64
}

// 校验系统命令的入参的value值是否规范
func checkSystemParamValue(ctx *model.Context, allowParams []string) error {
	var err error
	inputParams := ctx.InputParams
	isSetOperate := ctx.Command.Operation == config.SetOperation
	if isSetOperate && len(allowParams) > 0 && len(inputParams) == 0 {
		return util.UseTagError(util.GetMessage(util.MSG_PARAM_NO_ERROR))
	}
	if err = checkParams(ctx.Command, inputParams, allowParams); err != nil {
		return err
	}
	if err = checkConflictCustomFlag(inputParams, isSetOperate); err != nil {
		return err
	}
	if err = checkGroupedAuthParams(inputParams); err != nil {
		return err
	}
	sourceProfileKey, sourceProfileName := config.GetReservedParamValue(inputParams, config.SourceProfile)
	if sourceProfileKey != util.NullString {
		_, err = config.SourceProfileValid(ctx.Command.Conf, inputParams, sourceProfileName.Value)
		return err
	}
	return nil
}

// 校验成组使用的认证参数是否成组传入
func checkGroupedAuthParams(params common.InputParams) error {
	// AK/SK必须同时传入
	if config.AnyTargetParamExist(config.AkSkAuthentication, params) {
		if err := config.AllParamForAkSkExist(params); err != nil {
			return err
		}
	}
	if config.AnyTargetParamExist(config.DelegatingAuthentication, params) {
		if err := config.AllParamForAgExist(params); err != nil {
			return err
		}
	}
	// cli-sso-start-url/cli-sso-region必须同时传入
	if config.AnyTargetParamExist([]string{config.SsoStartUrl, config.SsoRegion}, params) {
		if err := config.AllParamForSsoExist(params); err != nil {
			return err
		}
	}
	return nil
}

// 校验--cli-custom参数存在的场景，是否有冲突参数
func checkConflictCustomFlag(params common.InputParams, isSetOperate bool) error {
	customFlagKey, flagValue := config.GetReservedParamValue(params, config.CustomOldParam)
	if isSetOperate && flagValue.Value == util.TrueStr {
		// 当已输入--cli-custom=true时，不能传入除--cli-profile之外的参数
		if profileFieldKey, _ := config.GetReservedParamValue(params, config.ProfileOldParam); profileFieldKey != util.NullString {
			if len(params) > 2 {
				return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_CUSTOM_FLICT_WITH_OTHER_PARAMS_ERROR, customFlagKey, profileFieldKey))
			}
		} else if len(params) > 1 {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_CUSTOM_FLICT_WITH_OTHER_PARAMS_ERROR, customFlagKey, config.ProfileParam))
		}
	} else if flagValue.Value == util.FalseStr {
		// 当命令中有--cli-custom-key=xx时，--cli-custom的取值必须为true
		customParamKey, _ := config.GetReservedParamValue(params, config.CustomKeyOldParam)
		if customParamKey != util.NullString {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CUSTOM_MUST_BE_TRUE_WHEN_CUSTOM_KEY_INPUTED_ERROR, customParamKey, customFlagKey))
		}
	}
	return nil
}

func checkParams(command *model.Command, inputParams common.InputParams, allowParams []string) error {
	var err error
	for _, standardParam := range allowParams {
		paramKey, paramValue := config.GetReservedParamAndDeleteRedundant(inputParams, standardParam)
		if paramKey == util.NullString {
			continue
		}
		if !paramValue.IsCustom {
			err = checkSysParamValueValid(standardParam, paramKey, paramValue)
			if err != nil {
				return util.UseTagError(err)
			}
			continue
		}
		if err = command.GetSystemCommandCustomProfile(inputParams); err != nil {
			return util.ResetErrorMessage(err, util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, paramKey, err.Error()))
		}
		if err = config.GetCustomParamValue(*(command.Conf.CustomProfile), paramKey, paramValue); err != nil {
			return err
		}
		inputParams[paramKey] = paramValue
		if err = checkSysParamValueValid(standardParam, paramKey, paramValue); err != nil {
			return util.UseTagError(err)
		}
	}
	return nil
}

// 校验系统参数的值是否合法
func checkSysParamValueValid(standardParam, paramKey string, paramValue *common.InputParam) error {
	param := standardParam
	if standardParamWithCli, ok := config.ReservedParamLib[standardParam]; ok {
		param = standardParamWithCli
	}
	allowFunc, ok := config.SystemParamValue[param]
	if ok {
		allowValues := allowFunc()
		if !util.IsElemInSlice(paramValue.Value, allowValues) {
			if param == config.ModeParam {
				return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, paramKey, util.BracketJoined(config.GetShowModeList())))
			}
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, paramKey, util.BracketJoined(allowValues)))
		}
	}

	if err := config.CheckParamLen(standardParam, paramKey, []byte(paramValue.Value)); err != nil {
		return err
	}
	if err := checkTimeout(standardParam, paramKey, paramValue); err != nil {
		return err
	}

	if standardParam == config.RetryCountOldParam {
		if _, err := config.CheckRetryCount(paramKey, paramValue); err != nil {
			return err
		}
	}
	if operationFunc, ok := config.LogCheckOperations[standardParam]; ok {
		if err := operationFunc(paramKey, paramValue); err != nil {
			return err
		}
	}
	if regExp, ok := config.ConfigureInitRegExp[standardParam]; ok {
		if isMatch, err := regexp.MatchString(regExp, paramValue.Value); err != nil || !isMatch {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, paramKey, util.GetSupportUrl(util.AuthSupport)))
		}
	}
	return nil
}

func checkTimeout(standardParam, paramKey string, paramValue *common.InputParam) error {
	if standardParam == config.ReadTimeoutOldParam || standardParam == config.ConnectTimeoutOldParam {
		timeout, err := strconv.Atoi(paramValue.Value)
		if err != nil || timeout <= 0 {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, fmt.Sprintf("Min.: %d", config.MinTimeout)))
		}
	}
	return nil
}
