// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package config

import (
	"fmt"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"strconv"
)

func CheckParamLen(name, actualName string, paramValue []byte) error {
	if keyLen, ok := configureParamsLen[name]; ok {
		if len(paramValue) > keyLen {
			return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_CONFIGURE_PARAM_ERROR, actualName, strconv.Itoa(keyLen)))
		}
	}
	return nil
}

// 校验cli-source-profile的配置项是否存在,是否与命令中或默认配置项同名
func SourceProfileValid(conf *Conf, paramMap meta.UserParams, sourceProfileName string) (Profile, error) {
	var sourceProfile Profile
	if conf.ConfigureErr != nil {
		if NoConfigExistError(conf.ConfigureErr.Error()) {
			return sourceProfile, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, sourceProfileName))
		}
		return sourceProfile, conf.ConfigureErr
	}
	profileFieldKey, profileFieldName := GetReservedParamValue(paramMap, ProfileField)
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
	if sourceProfile.AuthMode == meta.Agency {
		return sourceProfile, util.UseTagError(util.GetMessageWithOneParam(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_AGENCY_MODE_ERROR, sourceProfileName))
	}
	if err := sourceProfile.IsValid(); err != nil {
		return sourceProfile, util.UseTagError(err)
	}
	return sourceProfile, nil
}

// 校验retryCount参数是否合法
func CheckRetryCount(paramKey string, userParamValue *meta.UserParamValue) (int, error) {
	retryCount, err := strconv.Atoi(userParamValue.Value)
	if err != nil || retryCount < minRetryCount || retryCount > maxRetryCount {
		return retryCount, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount)))
	}
	userParamValue.IntValue = retryCount
	return retryCount, nil
}

// 检查配置文件格式是否正确
func CheckConfigureFormat(conf *Conf, paramMap meta.UserParams) {
	if conf.ConfigureErr != nil {
		util.Errorln(conf.ConfigureErr)
		return
	}
	util.Infoln(util.GetMessage(util.MSG_CONFIG_TEST_SUCCESS))
	util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_TEST_SUCCESS))
}
