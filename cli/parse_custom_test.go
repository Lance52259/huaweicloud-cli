// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "testing"
)

func TestParseCustomParamValue(t *testing.T) {
    SetInnerFlag()
    assert.Nil(t, meta.SetDefaultPath())
    context := initializeNewCLIContext()
    prepareAkSkProfileForTest()
    userParams := meta.UserParams{
        config.ProfileFieldWithCli: &meta.UserParamValue{Value: "testTime01", HasParsed: true},
    }
    paramValue := &meta.UserParamValue{Value: "aa"}
    err := parseCustomParamValue(paramValue, context.command, userParams, "test")
    assert.Nil(t, err)
    assert.Equal(t, "aa", paramValue.Value)

    paramValue = &meta.UserParamValue{Value: "custom.aa", IsCustom: true}
    err = parseCustomParamValue(paramValue, context.command, userParams, "test")
    assert.NotNil(t, err)
    assert.Equal(t, "testTime01", context.command.customProfile.ProfileName)

    deletePrepareAkSkProfileForTest()
}

func TestGetApiCommandCustomProfile(t *testing.T) {
    prepareAkSkProfileForTest()
    command := Command{}
    userParams := meta.UserParams{
        config.ProfileFieldWithCli: &meta.UserParamValue{Value: "testTime01", HasParsed: true},
    }
    profile, err := getApiCommandCustomProfile(command, userParams, "test")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "testTime01", profile.ProfileName)

    userParams = meta.UserParams{
        config.ProfileField: &meta.UserParamValue{Value: "testTime02", HasParsed: true},
    }
    profile, err = getApiCommandCustomProfile(command, userParams, "test")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "testTime02", profile.ProfileName)

    deletePrepareAkSkProfileForTest()
}

func TestExecutionWhenCustomInJsonInput(t *testing.T) {
    context := initializeNewCLIContext()
    err := executionWhenCustomInJsonInput(context, "xx", false)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    err = executionWhenCustomInJsonInput(context, "custom1.xx", true)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    context.confirmCustomJsonInput = true
    err = executionWhenCustomInJsonInput(context, "custom.xx", false)
    assert.Nil(t, err)
    if err != nil {
        return
    }
}

func TestValueForDryRun(t *testing.T) {
    tempDryRunMode := util.DryRunMode
    util.DryRunMode = true
    result := valueForDryRun(&meta.UserParamValue{Value: "xx", IsEncrypt: true})
    assert.Equal(t, util.AnonymousString, result)

    result = valueForDryRun(&meta.UserParamValue{Value: "xx", IsEncrypt: false})
    assert.Equal(t, "xx", result)

    util.DryRunMode = false
    result = valueForDryRun(&meta.UserParamValue{Value: "xx", IsEncrypt: true})
    assert.Equal(t, "xx", result)

    util.DryRunMode = tempDryRunMode
}

func TestValueForDebug(t *testing.T) {
    result := valueForDebug(&meta.UserParamValue{Value: "xx", IsEncrypt: true})
    assert.Equal(t, util.AnonymousString, result)

    result = valueForDryRun(&meta.UserParamValue{Value: "xx", IsEncrypt: false})
    assert.Equal(t, "xx", result)
}
