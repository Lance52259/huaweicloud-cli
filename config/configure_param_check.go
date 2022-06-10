// Copyright (c) Huawei Technologies Co., Ltd. 2021-2021. All rights reserved.
package config

import (
    "fmt"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "regexp"
    "strconv"
    "strings"
)

func checkAKSKLen(name string, inputStr []byte) error {
    if name == AccessKey && len(inputStr) > configureParamsLen[AccessKey] {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIGURE_PARAM_ERROR, name, strconv.Itoa(configureParamsLen[AccessKey])))
    }
    if name == SecretKey && len(inputStr) > configureParamsLen[SecretKey] {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIGURE_PARAM_ERROR, name, strconv.Itoa(configureParamsLen[SecretKey])))
    }
    return nil
}

// 校验系统命令的入参的value值是否规范
func CheckSystemParamValue(userParams meta.UserParams, sysParam []string, isSetOperate bool) error {
    if isSetOperate && len(sysParam) > 0 && len(userParams) == 0 {
        return util.UseError.FormatError(util.GetMessage(util.MSG_PARAM_NO_ERROR))
    }
    if err := checkParams(userParams, sysParam); err != nil {
        return err
    }
    customFlagKey, flagValue := GetReservedParamValue(userParams, CustomFlag)
    if isSetOperate && flagValue.Value == util.TrueStr {
        // 当已输入--custom=true时，不能传入除profile之外的参数
        profileFieldKey, _ := GetReservedParamValue(userParams, ProfileField)
        if profileFieldKey != util.NullString {
            if len(userParams) > 2 {
                return util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_CONFIG_CUSTOM_FLICT_WITH_OTHER_PARAMS_ERROR, customFlagKey, profileFieldKey))
            }
        } else if len(userParams) > 1 {
            return util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_CONFIG_CUSTOM_FLICT_WITH_OTHER_PARAMS_ERROR, customFlagKey, ProfileField))
        }
    } else if flagValue.Value == util.FalseStr {
        // 当命令中有--custom-key=xx时，--custom的取值必须为true
        customParamKey, _ := GetReservedParamValue(userParams, customKey)
        if customParamKey != util.NullString {
            return util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_CUSTOM_MUST_BE_TRUE_WHEN_CUSTOM_KEY_INPUTED_ERROR, customParamKey, customFlagKey))
        }
    }
    // AK/SK必须同时传入
    if AnyTargetParamExist(AkSkAuthentication, userParams) {
        if err := AllParamForAkSkExist(userParams); err != nil {
            return util.UseError.FormatError(err)
        }
    }
    if AnyTargetParamExist(DelegatingAuthentication, userParams) {
        if err := AllParamForAgencyExist(userParams); err != nil {
            return util.UseError.FormatError(err)
        }
    }
    sourceProfileKey, sourceProfileName := GetReservedParamValue(userParams, SourceProfile)
    if sourceProfileKey != util.NullString {
        _, err := SourceProfileValid(userParams, sourceProfileName.Value)
        return err
    }
    return nil
}

func checkParams(userParams meta.UserParams, sysParam []string) error {
    var profile *Profile
    var err error
    for _, standardParam := range sysParam {
        paramKey, userParamValue := getReservedParamAndDeleteRedundant(userParams, standardParam)
        if paramKey == util.NullString {
            continue
        }
        if !userParamValue.IsCustom {
            err = checkSysParamValueValid(standardParam, paramKey, userParamValue)
            if err != nil {
                return util.UseError.FormatError(err.Error())
            }
            continue
        }
        if profile == nil {
            customProfile, err := getSystemCommandCustomProfile(userParams)
            if err != nil {
                return InjectTwoMessageForExistError(err.Error(), util.MSG_CUSTOM_PARAM_PARSE_ERROR, paramKey)
            }
            profile = &customProfile
        }
        err = GetCustomParamValue(*profile, paramKey, userParamValue)
        if err != nil {
            return err
        }
        userParams[paramKey] = userParamValue
        err = checkSysParamValueValid(standardParam, paramKey, userParamValue)
        if err != nil {
            return util.UseError.FormatError(err.Error())
        }
    }
    return nil
}

// 校验系统参数的值是否合法
func checkSysParamValueValid(standardParam, paramKey string, userParamValue *meta.UserParamValue) error {
    var allowValues []string
    var hasAllowValue bool
    if standardParamWithCli, ok := ReservedParamLib[standardParam]; ok {
        allowValues, hasAllowValue = SystemParamValue[standardParamWithCli]
    } else {
        allowValues, hasAllowValue = SystemParamValue[standardParam]
    }
    if hasAllowValue && !util.IsElemInSlice(userParamValue.Value, allowValues) {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, paramKey, BracketSliceToString(allowValues)))
    }
    if keyLen, ok := configureParamsLen[standardParam]; ok {
        if len(userParamValue.Value) > keyLen {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIGURE_PARAM_ERROR, paramKey, strconv.Itoa(keyLen)))
        }
    }
    if err := checkTimeout(standardParam, paramKey, userParamValue); err != nil {
        return err
    }

    if standardParam == RetryCount {
        if _, err := CheckRetryCount(paramKey, userParamValue); err != nil {
            return err
        }
    }
    if operationFunc, ok := LogCheckOperations[standardParam]; ok {
        err := operationFunc(paramKey, userParamValue)
        if err != nil {
            return err
        }
    }
    if regExp, ok := ConfigureInitRegExp[standardParam]; ok {
        if isMatch, err := regexp.MatchString(regExp, userParamValue.Value); err != nil || !isMatch {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, paramKey, SupportAuthUrl))
        }
    }
    return nil
}

func checkTimeout(standardParam, paramKey string, userParamValue *meta.UserParamValue) error {
    if standardParam == ReadTimeout || standardParam == ConnectTimeout {
        timeout, err := strconv.Atoi(userParamValue.Value)
        if err != nil || timeout <= 0 {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, fmt.Sprintf("Min.: %d", MinTimeout)))
        }
        userParamValue.IntValue = timeout
    }
    return nil
}

// 校验retryCount参数是否合法
func CheckRetryCount(paramKey string, userParamValue *meta.UserParamValue) (int, error) {
    retryCount, err := strconv.Atoi(userParamValue.Value)
    if err != nil || retryCount < MinRetryCount || retryCount > MaxRetryCount {
        return retryCount, fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, paramKey, fmt.Sprintf("Min.: %d; max.: %d", MinRetryCount, MaxRetryCount)))
    }
    userParamValue.IntValue = retryCount
    return retryCount, nil
}

func CheckOutputFormatParams(outputValues map[string]string, outputInfo *util.OutputInfo) error {
    if len(outputValues[OutputRows]) != 0 || len(outputValues[OutputCols]) != 0 {
        if len(outputValues[JsonFilter]) == 0 {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_CLI_OUTPUT_FIRST_TIP, outputInfo.TableRowsKey+util.RefSeparator+outputInfo.TableColsKey))
        } else {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_CLI_OUTPUT_FIRST_TIP, outputInfo.JsonFilterKey+util.RefSeparator+outputInfo.TableRowsKey+util.RefSeparator+outputInfo.TableColsKey))
        }
    } else {
        if len(outputValues[JsonFilter]) != 0 {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_CLI_OUTPUT_FIRST_TIP, outputInfo.JsonFilterKey))
        }
    }

    if !util.IsElemInSlice(outputValues[util.OutputWithCli], OutputFormatList) {
        return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, util.OutputWithCli, BracketSliceToString(OutputFormatList)))
    }
    if len(outputValues[OutputNum]) != 0 {
        if outputValues[util.OutputWithCli] != util.TableFormat {
            return fmt.Errorf(util.GetMessage(util.MSG_NUM_ONLY_IN_TABLE_ERROR))
        }
        if !util.IsElemInSlice(outputValues[OutputNum], BoolValueList) {
            return fmt.Errorf(util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, outputInfo.TableNumKey, util.LeftBracket+strings.Join(BoolValueList, util.VerticalLine)+util.RightBracket))
        }
    }
    return nil
}

// 检查配置文件格式是否正确
func CheckConfigureFormat(paramMap meta.UserParams) {
    _, err := GetConfiguration()
    if err != nil {
        util.Errorln(err)
        return
    }
    util.Infoln(util.GetMessage(util.MSG_CONFIG_TEST_SUCCESS))
    util.CliLogInfo(util.GetMessage(util.MSG_CONFIG_TEST_SUCCESS))
}
