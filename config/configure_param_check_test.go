// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package config

import (
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "strconv"
    "testing"
)

func TestCheckAKSKLen(t *testing.T) {
    err := checkAKSKLen(AccessKey, []byte("xx"))
    assert.Nil(t, err)
    err = checkAKSKLen(SecretKey, []byte("TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"))
    assert.Nil(t, err)

    err = checkAKSKLen(AccessKey, []byte("TESTACCESSKEYIDNUM01xx"))
    assert.NotNil(t, err)
    err = checkAKSKLen(SecretKey, []byte("xTESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"))
    assert.NotNil(t, err)
}

func TestCheckSystemParamValue(t *testing.T) {
    params := meta.UserParams{}
    err := CheckSystemParamValue(params, ConfigureSetParams, true)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_PARAM_NO_ERROR)))

    params[ModeWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = CheckSystemParamValue(params, ConfigureSetParams, true)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, ModeWithCli, BracketSliceToString(ModeList))))

    params[ModeWithCli] = &meta.UserParamValue{Value: "AKSK", HasParsed: true}
    params[AccessKeyWithCli] = &meta.UserParamValue{Value: "TESTACCESSKEYIDXXX01", HasParsed: true}
    err = CheckSystemParamValue(params, ConfigureSetParams, true)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AccessKeyWithCli+util.Comma+SecretKeyWithCli)))

    params[SecretKeyWithCli] = &meta.UserParamValue{Value: "Test", HasParsed: true}
    err = CheckSystemParamValue(params, ConfigureSetParams, true)
    assert.Nil(t, err)

    params[SecretKeyWithCli] = &meta.UserParamValue{Value: "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01", HasParsed: true}
    err = CheckSystemParamValue(params, ConfigureSetParams, true)
    assert.Nil(t, err)

    params[ModeWithCli] = &meta.UserParamValue{Value: "token", HasParsed: true}
    err = CheckSystemParamValue(params, ConfigureSetParams, true)
    assert.Nil(t, err)

    params[XAuthTokenWithCli] = &meta.UserParamValue{Value: "tokenXXX", HasParsed: true}
    err = CheckSystemParamValue(params, ConfigureSetParams, true)
    assert.Nil(t, err)

    params[AgencyName] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = CheckSystemParamValue(params, ConfigureSetParams, true)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AgencyDomainId+util.RefSeparator+AgencyDomainName+util.Comma+AgencyName)))

    params[AgencyDomainName] = &meta.UserParamValue{Value: "test", HasParsed: true}
    params[SourceProfile] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = CheckSystemParamValue(params, ConfigureSetParams, true)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test")))

    params[LangWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = CheckSystemParamValue(params, ConfigureSetParams, true)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, LangWithCli, BracketSliceToString(LangList))))

    params[LangWithCli] = &meta.UserParamValue{Value: util.LangCn, HasParsed: true}
    params[CustomFlag] = &meta.UserParamValue{Value: util.TrueStr, HasParsed: true}
    err = CheckSystemParamValue(params, ConfigureSetParams, true)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_CUSTOM_FLICT_WITH_OTHER_PARAMS_ERROR, CustomFlag, ProfileField)))

    delete(params, SourceProfile)
    err = CheckSystemParamValue(params, ConfigureSetParams, false)
    assert.Nil(t, err)

    params[ProfileField] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = CheckSystemParamValue(params, ConfigureSetParams, true)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_CUSTOM_FLICT_WITH_OTHER_PARAMS_ERROR, CustomFlag, ProfileField)))

    params[CustomFlag] = &meta.UserParamValue{Value: util.FalseStr, HasParsed: true}
    params[customKey] = &meta.UserParamValue{Value: util.FalseStr, HasParsed: true}
    err = CheckSystemParamValue(params, ConfigureSetParams, true)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CUSTOM_MUST_BE_TRUE_WHEN_CUSTOM_KEY_INPUTED_ERROR, customKey, CustomFlag)))
}

func TestCheckTimeout(t *testing.T) {
    result := checkTimeout(ReadTimeout, ReadTimeout, &meta.UserParamValue{Value: "5", HasParsed: true})
    assert.Nil(t, result)
    result = checkTimeout(ReadTimeout, ReadTimeout, &meta.UserParamValue{Value: "-80", HasParsed: true})
    assert.NotNil(t, result)
    result = checkTimeout(ReadTimeout, ReadTimeout, &meta.UserParamValue{Value: "0", HasParsed: true})
    assert.NotNil(t, result)
    result = checkTimeout(ReadTimeout, ReadTimeout, &meta.UserParamValue{Value: "abc", HasParsed: true})
    assert.NotNil(t, result)
    result = checkTimeout(ConnectTimeout, ConnectTimeout, &meta.UserParamValue{Value: "5", HasParsed: true})
    assert.Nil(t, result)
    result = checkTimeout(ConnectTimeout, ConnectTimeout, &meta.UserParamValue{Value: "-50", HasParsed: true})
    assert.NotNil(t, result)
    result = checkTimeout(ConnectTimeout, ConnectTimeout, &meta.UserParamValue{Value: "0", HasParsed: true})
    assert.NotNil(t, result)
    result = checkTimeout(ConnectTimeout, ConnectTimeout, &meta.UserParamValue{Value: "abc", HasParsed: true})
    assert.NotNil(t, result)
}

func TestCheckRetryCount(t *testing.T) {
    value, result := CheckRetryCount(RetryCountWithCli, &meta.UserParamValue{Value: "1", HasParsed: true})
    assert.Equal(t, 1, value)
    assert.Nil(t, result)
    value, result = CheckRetryCount(RetryCountWithCli, &meta.UserParamValue{Value: "6", HasParsed: true})
    assert.Equal(t, 6, value)
    assert.NotNil(t, result)
    value, result = CheckRetryCount(RetryCount, &meta.UserParamValue{Value: "-1", HasParsed: true})
    assert.Equal(t, -1, value)
    assert.NotNil(t, result)
    value, result = CheckRetryCount(RetryCountWithCli, &meta.UserParamValue{Value: "aa", HasParsed: true})
    assert.Equal(t, 0, value)
    assert.NotNil(t, result)
}

func TestCheckConfigureFormat(t *testing.T) {
    var paramMap meta.UserParams
    CheckConfigureFormat(paramMap)
    assert.True(t, true)
    configuration, err := CreateConfiguration()
    assert.Nil(t, err)
    if err == nil {
        err = saveConfiguration(configuration)
        assert.Nil(t, err)
        if err == nil {
            CheckConfigureFormat(paramMap)
            util.RemovePath(meta.ConfigPath, meta.RootsFilePath, meta.RootKeyPath)
        }
    }
}

func TestCheckParams(t *testing.T) {
    param := meta.UserParams{
        Mode: &meta.UserParamValue{Value: "test"},
    }
    err := checkParams(param, ConfigureSetParams)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, Mode, BracketSliceToString(ModeList))))

    param[Mode].Value = string(meta.AkSk)
    param[AccessKey] = &meta.UserParamValue{Value: "custom.ak", IsCustom: true}
    err = checkParams(param, ConfigureSetParams)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, "access-key", util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))))

    _, err = setCustomProfileAndAddCustomParamForTest()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = checkParams(param, ConfigureSetParams)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CUSTOM_PARAM_CAN_NOT_FIND_IN_PROFILE_ERROR, "testCustom", AccessKey, util.CliShortName, "testCustom")))

    param[AccessKey].Value = "custom.aa"
    err = checkParams(param, ConfigureSetParams)
    assert.Nil(t, err)

    delete(param, AccessKey)
    param[RetryCount] = &meta.UserParamValue{Value: "custom.bb", IsCustom: true}
    err = checkParams(param, ConfigureSetParams)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCount, fmt.Sprintf("Min.: %d; max.: %d", MinRetryCount, MaxRetryCount))))
    util.RemovePath(meta.ConfigPath, meta.RootsFilePath, meta.RootKeyPath)
}

func TestCheckSysParamValueValid(t *testing.T) {
    param := &meta.UserParamValue{Value: "test"}
    err := checkSysParamValueValid(Lang, LangWithCli, param)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, LangWithCli, BracketSliceToString(LangList))))

    err = checkSysParamValueValid(ConnectTimeout, ConnectTimeoutWithCli, param)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, ConnectTimeoutWithCli, fmt.Sprintf("Min.: %d", MinTimeout))))

    err = checkSysParamValueValid(MaxFileSize, MaxFileSize, param)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, MaxFileSize)))

    err = checkSysParamValueValid(SystemProjectId, SystemProjectIdWithCli, param)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, SystemProjectIdWithCli, SupportAuthUrl)))

    param = &meta.UserParamValue{Value: "TESTACCESSKEYIDNUM0102"}
    err = checkSysParamValueValid(AccessKey, AccessKeyWithCli, param)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIGURE_PARAM_ERROR, AccessKeyWithCli, strconv.Itoa(configureParamsLen[AccessKey]))))

    param = &meta.UserParamValue{Value: "12"}
    err = checkSysParamValueValid(RetryCount, RetryCountWithCli, param)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCountWithCli, fmt.Sprintf("Min.: %d; max.: %d", MinRetryCount, MaxRetryCount))))

    err = checkSysParamValueValid(ReadTimeout, ReadTimeoutWithCli, param)
    assert.Nil(t, err)

    param = &meta.UserParamValue{Value: util.TrueStr}
    err = checkSysParamValueValid(SkipSecureVerify, SecretKeyWithCli, param)
    assert.Nil(t, err)

    param = &meta.UserParamValue{Value: "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"}
    err = checkSysParamValueValid(SecretKey, SecretKeyWithCli, param)
    assert.Nil(t, err)

    param = &meta.UserParamValue{Value: "3"}
    err = checkSysParamValueValid(RetryCount, RetryCountWithCli, param)
    assert.Nil(t, err)

    err = checkSysParamValueValid(MaxFileNum, MaxFileNum, param)
    assert.Nil(t, err)

    param = &meta.UserParamValue{Value: "387356xxxxxxxxxxxxxxxxxxxxe81228"}
    err = checkSysParamValueValid(DomainId, DomainIdWithCli, param)
    assert.Nil(t, err)
}
