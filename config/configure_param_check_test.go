// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package config

import (
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "path/filepath"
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
    assert.Equal(t, util.UseError.FormatError(util.GetMessage(util.MSG_PARAM_NO_ERROR)), err)

    params[ModeWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = CheckSystemParamValue(params, ConfigureSetParams, true)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, ModeWithCli, BracketSliceToString(ModeList))))

    params[ModeWithCli] = &meta.UserParamValue{Value: "AKSK", HasParsed: true}
    params[AccessKeyWithCli] = &meta.UserParamValue{Value: "TESTACCESSKEYIDXXX01", HasParsed: true}
    err = CheckSystemParamValue(params, ConfigureSetParams, true)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AccessKeyWithCli+util.Comma+SecretKeyWithCli)))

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

    params[LangWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = CheckSystemParamValue(params, ConfigureSetParams, true)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, LangWithCli, BracketSliceToString(LangList))))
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

func TestCheckOutputFormatParams(t *testing.T) {
    outputInfo := BuildInitOutputInfo()
    outputValues := map[string]string{
        OutputWithCli: "aa",
    }
    err := CheckOutputFormatParams(outputValues, outputInfo)
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, util.OutputWithCli, BracketSliceToString(OutputFormatList)))

    outputValues[OutputWithCli] = "json"
    outputValues[OutputRows] = "vpcs"
    err = CheckOutputFormatParams(outputValues, outputInfo)
    assert.Nil(t, err)

    outputValues[OutputRows] = ""
    outputValues[OutputCols] = "id"
    outputValues[JsonFilter] = "vpcs[1]"
    outputValues[OutputNum] = "false"
    err = CheckOutputFormatParams(outputValues, outputInfo)
    assert.EqualError(t, err, util.GetMessage(util.MSG_NUM_ONLY_IN_TABLE_ERROR))

    outputValues[OutputCols] = ""
    outputValues[OutputWithCli] = "table"
    err = CheckOutputFormatParams(outputValues, outputInfo)
    assert.Nil(t, err)

    outputValues[OutputNum] = "aa"
    err = CheckOutputFormatParams(outputValues, outputInfo)
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, outputInfo.TableNumKey, BracketSliceToString(BoolValueList)))

    outputValues[OutputWithCli] = "tsv"
    err = CheckOutputFormatParams(outputValues, outputInfo)
    assert.EqualError(t, err, util.GetMessage(util.MSG_NUM_ONLY_IN_TABLE_ERROR))

    outputValues[OutputNum] = "true"
    err = CheckOutputFormatParams(outputValues, outputInfo)
    assert.EqualError(t, err, util.GetMessage(util.MSG_NUM_ONLY_IN_TABLE_ERROR))
}

func TestCheckConfigureFormat(t *testing.T) {
    assert.Nil(t, meta.SetDefaultPath())
    var paramMap meta.UserParams
    configPath := filepath.Join(meta.GetRootPath(), configFile)
    util.RemovePath(configPath)
    CheckConfigureFormat(paramMap)
    assert.True(t, true)
    configuration, err := CreateConfiguration()
    assert.Nil(t, err)
    if err == nil {
        err = saveConfiguration(configuration)
        assert.Nil(t, err)
        if err == nil {
            CheckConfigureFormat(paramMap)
            util.RemovePath(configPath)
        }
    }
}
