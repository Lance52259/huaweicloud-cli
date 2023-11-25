// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package config

import (
	"fmt"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"strconv"
)

func CheckParamLen(name, actualName string, paramValue []byte) error {
	if maxLen, ok := configureParamsLen[name]; ok {
		if len(paramValue) > maxLen {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIGURE_PARAM_ERROR, actualName, strconv.Itoa(maxLen)))
		}
	}
	return nil
}

// 校验cli-source-profile的配置项是否存在,是否与命令中或默认配置项同名
func SourceProfileValid(conf *Conf, paramMap common.InputParams, sourceProfileName string) (Profile, error) {
	var sourceProfile Profile
	if conf.GetErr != nil {
		if NoConfigExistError(conf.GetErr.Error()) {
			return sourceProfile, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, sourceProfileName))
		}
		return sourceProfile, conf.GetErr
	}
	profileFieldKey, profileFieldName := GetReservedParamValue(paramMap, ProfileOldParam)
	if profileFieldKey == util.NullString {
		profileFieldName.Value = conf.Configuration.CurrentProfile
	}
	if profileFieldName.Value == sourceProfileName {
		return sourceProfile, util.UseTagError(util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_ITSELF_ERROR))
	}
	var ok bool
	sourceProfile, ok = conf.Configuration.GetProfile(sourceProfileName)
	if !ok {
		return sourceProfile, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, sourceProfileName))
	}
	if sourceProfile.AuthMode == common.Agency {
		return sourceProfile, util.UseTagError(util.GetMessageWithOneParam(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_AGENCY_MODE_ERROR, sourceProfileName))
	}
	return sourceProfile, sourceProfile.IsValid()
}

// 校验retryCount参数是否合法
func CheckRetryCount(paramKey string, paramValue *common.InputParam) (int, error) {
	retryCount, err := strconv.Atoi(paramValue.Value)
	if err != nil {
		return retryCount, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount)))
	}
	return retryCount, IsValidRetryCount(paramKey, retryCount)
}

// 校验retryCount参数是否合法
func IsValidRetryCount(paramKey string, retryCount int) error {
	if retryCount < minRetryCount || retryCount > maxRetryCount {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount)))
	}
	return nil
}

// 已知存在AKSK相关参数的情况下,检查与AKSK模式相关的参数是否输入完整
func AllParamForAkSkExist(paramMap common.InputParams) error {
	akName, _ := GetReservedParamValue(paramMap, AccessKeyOldParam)
	skName, _ := GetReservedParamValue(paramMap, SecretKeyOldParam)
	if akName == util.NullString || skName == util.NullString {
		if akName == util.NullString {
			akName = AccessKeyParam
		}
		if skName == util.NullString {
			skName = SecretKeyParam
		}
		if stName, _ := GetReservedParamValue(paramMap, SecurityTokenOldParam); stName != util.NullString {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, akName+util.Comma+skName+util.Comma+stName))
		}
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, akName+util.Comma+skName))
	}
	return nil
}

// 已知存在SSO相关参数的情况下,检查与SSO模式相关的参数是否输入完整
func AllParamForSsoExist(paramMap common.InputParams) error {
	suName, _ := GetReservedParamValue(paramMap, SsoStartUrl)
	srName, _ := GetReservedParamValue(paramMap, SsoRegion)
	if suName == util.NullString || srName == util.NullString {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, SsoStartUrl+util.Comma+SsoRegion))
	}
	return nil
}

// 已知存在委托相关参数的情况下,检查与委托模式相关的参数(不包含SourceProfile)是否输入完整
func AllParamForAgExist(paramMap common.InputParams) error {
	agDomainIdKey, _ := GetReservedParamValue(paramMap, AgDomainId)
	agDomainNameKey, _ := GetReservedParamValue(paramMap, AgDomainName)
	agNameKey, _ := GetReservedParamValue(paramMap, AgName)
	if (agDomainIdKey == util.NullString && agDomainNameKey == util.NullString) || agNameKey == util.NullString {
		if sourceProfileName, _ := GetReservedParamValue(paramMap, SourceProfile); sourceProfileName != util.NullString {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile))
		}
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName))
	}
	return nil
}
