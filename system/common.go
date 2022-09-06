// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package system

import (
	"archive/zip"
	"compress/gzip"
	"fmt"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"os"
	"regexp"
	"strconv"
)

// 定义zip/tar.gz解压时的方法
type zipDate interface {
	setGReader(gr *gzip.Reader)
	setZReader(zr *zip.ReadCloser)
	unZip() error
	unGzip() error
}

type zipReader struct {
	// zip解压后的reader
	zReader *zip.ReadCloser
	// tar.gz解压后的reader
	gReader *gzip.Reader
}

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
func checkSystemParamValue(context *model.Context, sysParam []string) error {
	userParams := context.InputParams
	isSetOperate := context.Command.Operation == config.SetOperation
	if isSetOperate && len(sysParam) > 0 && len(userParams) == 0 {
		return util.UseTagError(util.GetMessage(util.MSG_PARAM_NO_ERROR))
	}
	if err := checkParams(context.Command, userParams, sysParam); err != nil {
		return err
	}
	customFlagKey, flagValue := config.GetReservedParamValue(userParams, config.CustomFlag)
	if isSetOperate && flagValue.Value == util.TrueStr {
		// 当已输入--cli-custom=true时，不能传入除profile之外的参数
		profileFieldKey, _ := config.GetReservedParamValue(userParams, config.ProfileField)
		if profileFieldKey != util.NullString {
			if len(userParams) > 2 {
				return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_CUSTOM_FLICT_WITH_OTHER_PARAMS_ERROR, customFlagKey, profileFieldKey))
			}
		} else if len(userParams) > 1 {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_CUSTOM_FLICT_WITH_OTHER_PARAMS_ERROR, customFlagKey, config.ProfileField))
		}
	} else if flagValue.Value == util.FalseStr {
		// 当命令中有--cli-custom-key=xx时，--cli-custom的取值必须为true
		customParamKey, _ := config.GetReservedParamValue(userParams, config.CustomKey)
		if customParamKey != util.NullString {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CUSTOM_MUST_BE_TRUE_WHEN_CUSTOM_KEY_INPUTED_ERROR, customParamKey, customFlagKey))
		}
	}
	// AK/SK必须同时传入
	if config.AnyTargetParamExist(config.AkSkAuthentication, userParams) {
		if err := config.AllParamForAkSkExist(userParams); err != nil {
			return util.UseTagError(err)
		}
	}
	if config.AnyTargetParamExist(config.DelegatingAuthentication, userParams) {
		if err := config.AllParamForAgencyExist(userParams); err != nil {
			return util.UseTagError(err)
		}
	}
	sourceProfileKey, sourceProfileName := config.GetReservedParamValue(userParams, config.SourceProfile)
	if sourceProfileKey != util.NullString {
		_, err := config.SourceProfileValid(context.Command.Conf, userParams, sourceProfileName.Value)
		return err
	}
	return nil
}

func checkParams(command *model.Command, userParams meta.UserParams, sysParam []string) error {
	var err error
	for _, standardParam := range sysParam {
		paramKey, userParamValue := config.GetReservedParamAndDeleteRedundant(userParams, standardParam)
		if paramKey == util.NullString {
			continue
		}
		if !userParamValue.IsCustom {
			err = checkSysParamValueValid(standardParam, paramKey, userParamValue)
			if err != nil {
				return util.UseTagError(err)
			}
			continue
		}
		err = command.GetSystemCommandCustomProfile(userParams)
		if err != nil {
			return util.ResetErrorMessage(err, util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, paramKey, err.Error()))
		}
		err = config.GetCustomParamValue(*(command.Conf.CustomProfile), paramKey, userParamValue)
		if err != nil {
			return err
		}
		userParams[paramKey] = userParamValue
		err = checkSysParamValueValid(standardParam, paramKey, userParamValue)
		if err != nil {
			return util.UseTagError(err)
		}
	}
	return nil
}

// 校验系统参数的值是否合法
func checkSysParamValueValid(standardParam, paramKey string, userParamValue *meta.UserParamValue) error {
	var allowValues []string
	var hasAllowValue bool
	if standardParamWithCli, ok := config.ReservedParamLib[standardParam]; ok {
		allowValues, hasAllowValue = config.SystemParamValue[standardParamWithCli]
	} else {
		allowValues, hasAllowValue = config.SystemParamValue[standardParam]
	}
	if hasAllowValue && !util.IsElemInSlice(userParamValue.Value, allowValues) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, paramKey, util.BracketSliceToString(allowValues)))
	}

	if err := config.CheckParamLen(standardParam, paramKey, userParamValue.Value); err != nil {
		return err
	}
	if err := checkTimeout(standardParam, paramKey, userParamValue); err != nil {
		return err
	}

	if standardParam == config.RetryCount {
		if _, err := config.CheckRetryCount(paramKey, userParamValue); err != nil {
			return err
		}
	}
	if operationFunc, ok := config.LogCheckOperations[standardParam]; ok {
		if err := operationFunc(paramKey, userParamValue); err != nil {
			return err
		}
	}
	if regExp, ok := config.ConfigureInitRegExp[standardParam]; ok {
		if isMatch, err := regexp.MatchString(regExp, userParamValue.Value); err != nil || !isMatch {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, paramKey, config.SupportAuthUrl))
		}
	}
	return nil
}

func checkTimeout(standardParam, paramKey string, userParamValue *meta.UserParamValue) error {
	if standardParam == config.ReadTimeout || standardParam == config.ConnectTimeout {
		timeout, err := strconv.Atoi(userParamValue.Value)
		if err != nil || timeout <= 0 {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, fmt.Sprintf("Min.: %d", config.MinTimeout)))
		}
		userParamValue.IntValue = timeout
	}
	return nil
}
