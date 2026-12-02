// Package config
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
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

// SourceProfileValid 校验cli-source-profile的配置项是否存在,是否与命令中或默认配置项同名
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
	if sourceProfile.AuthMode == common.Agency || sourceProfile.AuthMode == common.AssumeRole {
		return sourceProfile, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_SOURCE_PROFILE_CAN_NOT_BE_AGENCY_MODE_ERROR,
			string(sourceProfile.AuthMode), sourceProfileName))
	}
	return sourceProfile, sourceProfile.IsValid()
}

// CheckRetryCount 校验retryCount参数是否合法
func CheckRetryCount(paramKey string, paramValue *common.InputParam) (int, error) {
	retryCount, err := strconv.Atoi(paramValue.Value)
	if err != nil {
		return retryCount, util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount)))
	}
	return retryCount, IsValidRetryCount(paramKey, retryCount)
}

// IsValidRetryCount 校验retryCount参数是否合法
func IsValidRetryCount(paramKey string, retryCount int) error {
	if retryCount < minRetryCount || retryCount > maxRetryCount {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount)))
	}
	return nil
}

// 新增配置项时，校验输入的Auth参数是否完整；是否符合指定的cli-mode的要求
func checkNewSet(paramMap common.InputParams) error {
	_, modeValue := GetReservedParamValue(paramMap, ModeOldParam)
	agExist := AnyTargetParamExist(AgAuthentication, paramMap)
	akSkExist := AnyTargetParamExist(AkSkAuthentication, paramMap)
	tkExist := AnyTargetParamExist(TokenAuthentication, paramMap)
	ssoExist := AnyTargetParamExist(SsoAuthentication, paramMap)
	if agExist {
		if err := AllParamForAgExist(paramMap); err != nil {
			return err
		}
		autoSetMode(paramMap, common.AssumeRole)
	} else if err := checkAgModeParam(modeValue); err != nil {
		return err
	}
	if ssoExist {
		if err := AllParamForSsoExist(paramMap); err != nil {
			return err
		}
		autoSetMode(paramMap, common.Sso)
	} else if err := checkSsoModeParam(modeValue); err != nil {
		return err
	}
	if akSkExist {
		if err := AllParamForAkSkExist(paramMap); err != nil {
			return err
		}
		autoSetMode(paramMap, common.AkSk)
	} else if err := checkAkSkModeParam(modeValue); err != nil {
		return err
	}
	if tkExist {
		autoSetMode(paramMap, common.XAuthToken)
	} else if err := checkTkModeParam(modeValue); err != nil {
		return err
	}
	if noneAuthAndNotEcsAgency(agExist, akSkExist, tkExist, ssoExist, modeValue) {
		modeList := GetShowModeList()
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_OR_TOKEN_MUST_ERROR,
			util.BracketJoined(removeEcsAgency(modeList))))
	}
	return nil
}

// checkAgModeParam 指定Agency/AssumeRole模式但未输入委托参数时返回错误
func checkAgModeParam(modeValue *common.InputParam) error {
	if modeValue.Value == string(common.Agency) || modeValue.Value == string(common.AssumeRole) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(modeValue.Value), CliAgDomainId+util.RefSeparator+CliAgDomainName+util.Comma+CliAgName+util.Comma+CliSourceProfile))
	}
	return nil
}

// checkSsoModeParam 指定Sso模式但未输入SSO参数时返回错误
func checkSsoModeParam(modeValue *common.InputParam) error {
	if modeValue.Value == string(common.Sso) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(common.Sso),
			CliSsoStartUrl+util.Comma+CliSsoRegion))
	}
	return nil
}

// checkAkSkModeParam 指定AKSK模式但未输入AK/SK参数时返回错误
func checkAkSkModeParam(modeValue *common.InputParam) error {
	if modeValue.Value == string(common.AkSk) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(common.AkSk),
			CliAccessKey+util.Comma+CliSecretKey))
	}
	return nil
}

// checkTkModeParam 指定Token模式但未输入Token参数时返回错误
func checkTkModeParam(modeValue *common.InputParam) error {
	if modeValue.Value == string(common.XAuthToken) {
		return util.UseTagError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(common.XAuthToken), CliXAuthToken))
	}
	return nil
}

// noneAuthAndNotEcsAgency 未输入任何认证参数且未指定EcsAgency模式
func noneAuthAndNotEcsAgency(agExist, akSkExist, tkExist, ssoExist bool, modeValue *common.InputParam) bool {
	return !(agExist || akSkExist || tkExist || ssoExist) && modeValue.Value != string(common.EcsAgency)
}

// removeEcsAgency 从模式列表中移除EcsAgency
func removeEcsAgency(modeList []string) []string {
	for i := 0; i < len(modeList); i++ {
		if modeList[i] == string(common.EcsAgency) {
			return append(modeList[:i], modeList[i+1:]...)
		}
	}
	return modeList
}

// AllParamForAkSkExist 已知存在AKSK相关参数的情况下,检查与AKSK模式相关的参数是否输入完整
func AllParamForAkSkExist(paramMap common.InputParams) error {
	akName, _ := GetReservedParamValue(paramMap, AccessKeyOldParam)
	skName, _ := GetReservedParamValue(paramMap, SecretKeyOldParam)
	if akName == util.NullString || skName == util.NullString {
		if akName == util.NullString {
			akName = CliAccessKey
		}
		if skName == util.NullString {
			skName = CliSecretKey
		}
		if stName, _ := GetReservedParamValue(paramMap, SecurityTokenOldParam); stName != util.NullString {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, akName+util.Comma+skName+util.Comma+stName))
		}
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, akName+util.Comma+skName))
	}
	return nil
}

// AllParamForSsoExist 已知存在SSO相关参数的情况下,检查与SSO模式相关的参数是否输入完整
func AllParamForSsoExist(paramMap common.InputParams) error {
	suName, _ := GetReservedParamValue(paramMap, CliSsoStartUrl)
	srName, _ := GetReservedParamValue(paramMap, CliSsoRegion)
	if suName == util.NullString || srName == util.NullString {
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, CliSsoStartUrl+util.Comma+CliSsoRegion))
	}
	return nil
}

// AllParamForAgExist 已知存在委托相关参数的情况下,检查与委托模式相关的参数(不包含SourceProfile)是否输入完整
func AllParamForAgExist(paramMap common.InputParams) error {
	agDomainIdKey, _ := GetReservedParamValue(paramMap, CliAgDomainId)
	agDomainNameKey, _ := GetReservedParamValue(paramMap, CliAgDomainName)
	agNameKey, _ := GetReservedParamValue(paramMap, CliAgName)
	if (agDomainIdKey == util.NullString && agDomainNameKey == util.NullString) || agNameKey == util.NullString {
		if sourceProfileName, _ := GetReservedParamValue(paramMap, CliSourceProfile); sourceProfileName != util.NullString {
			return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, CliAgDomainId+util.RefSeparator+CliAgDomainName+util.Comma+CliAgName+util.Comma+CliSourceProfile))
		}
		return util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, CliAgDomainId+util.RefSeparator+CliAgDomainName+util.Comma+CliAgName))
	}
	return nil
}

// IsKeyEmpty 判断map中某个键是否存在及它的值是否为空
func IsKeyEmpty(paramMap map[string]string, targetParam string) bool {
	paramValue, ok := paramMap[targetParam]
	return !ok || paramValue == util.NullString
}

// AnyTargetParamExist 查看传入的参数中是否有目标参数中的任何一个
func AnyTargetParamExist(targetParam []string, certParams common.InputParams) bool {
	for _, v := range targetParam {
		reservedParamKey, _ := GetReservedParamValue(certParams, v)
		if reservedParamKey != util.NullString {
			return true
		}
	}
	return false
}

// GetReservedParamValueAndWarning 从map中获取cli系统参数的值,带cli-前缀的优先,cli-xx和xx同时存在时,提示cli-xx优先使用
func GetReservedParamValueAndWarning(paramMap common.InputParams, param string) (string, *common.InputParam) {
	paramValue, hasParam := paramMap[param]
	paramWithCli, ok := ReservedParamLib[param]
	if ok {
		cliUserParamValue, hasCliParam := paramMap[paramWithCli]
		if hasCliParam {
			if !hasParam {
				return paramWithCli, cliUserParamValue
			}

			if paramValue.ParamPosition != common.ApiPosParam {
				util.Warnln(util.GetMessageWithFourParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIPS, paramWithCli, param, paramWithCli, util.CliFullName))
			}
			paramValue.ParamPosition = common.ApiPosParam
			return paramWithCli, cliUserParamValue
		}
	}
	if hasParam {
		return param, paramValue
	}
	return util.NullString, &common.InputParam{}
}

// GetReservedParamValue 从map中获取cli系统参数的值,带cli-前缀的优先
func GetReservedParamValue(paramMap common.InputParams, param string) (string, *common.InputParam) {
	reservedParamKey, ok := ReservedParamLib[param]
	if ok {
		paramValue, ok := paramMap[reservedParamKey]
		if ok {
			return reservedParamKey, paramValue
		}
	}
	if paramValue, ok := paramMap[param]; ok {
		return param, paramValue
	}
	return util.NullString, &common.InputParam{}
}

// GetReservedParamAndDeleteRedundant 获取入参中的目标系统参数值和其对应的参数名,带cli-前缀的优先;cli-xx和xx同时存在时,提示cli-xx优先使用,同时从map中删除xx
func GetReservedParamAndDeleteRedundant(paramMap common.InputParams, param string) (string, *common.InputParam) {
	paramValue, hasParam := paramMap[param]
	paramWithCli, ok := ReservedParamLib[param]
	if ok {
		cliUserParamValue, hasCliParam := paramMap[paramWithCli]
		if hasCliParam {
			if hasParam && paramValue.ParamPosition != common.ApiPosParam {
				paramValue.ParamPosition = common.ApiPosParam
				util.Warnln(util.GetMessageWithFourParam(util.MSG_INPUT_RESERVED_PARAM_PRIORITY_TIPS, paramWithCli, param, paramWithCli, util.CliFullName))
				delete(paramMap, param)
			}
			return paramWithCli, cliUserParamValue
		}
	}
	if hasParam {
		return param, paramValue
	}
	return util.NullString, &common.InputParam{}
}
