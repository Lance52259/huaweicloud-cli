// Copyright (c) Huawei Technologies Co., Ltd. 2021-2022. All rights reserved.
package config

import (
    "errors"
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "testing"
)

func TestSetCustomParam(t *testing.T) {
    userParams := meta.UserParams{ProfileFieldWithCli: &meta.UserParamValue{Value: "testCustom01", HasParsed: true}}
    setCustomParam(userParams)
    assert.False(t, util.IsPathExist(meta.ConfigPath))

    err := setCustomProfileForTest()
    assert.Nil(t, err)
    defer util.RemovePath(meta.RootKeyPath, meta.RootsFilePath, meta.ConfigPath)
    setCustomParam(userParams)
    _, err = GetProfile(userParams[ProfileFieldWithCli].Value)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, userParams[ProfileFieldWithCli].Value)))

    userParams[ProfileFieldWithCli].Value = "testCustom"
    setCustomParam(userParams)
    localConf, err := GetConfiguration()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    profile, ok := localConf.GetProfile(userParams[ProfileFieldWithCli].Value)
    assert.True(t, ok)
    assert.Nil(t, profile.CustomParam)

    setCustomParam(meta.UserParams{})
    localConf, err = GetConfiguration()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    profile, ok = localConf.GetProfile(localConf.CurrentProfile)
    assert.True(t, ok)
    assert.Nil(t, profile.CustomParam)

    util.RemovePath(meta.RootKeyPath)
    setCustomParam(userParams)
    localConf, err = GetConfiguration()
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR, util.CliShortName)))
}

func setCustomProfileForTest() error {
    deleteCustomProfileForTest()
    paramMap := meta.UserParams{
        ProfileField: &meta.UserParamValue{Value: "testCustom", HasParsed: true},
        AccessKey:    &meta.UserParamValue{Value: "TESTACCESSKEYIDXXX01", HasParsed: true},
        SecretKey:    &meta.UserParamValue{Value: "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01", HasParsed: true},
    }
    _, err := Set(paramMap)
    return err
}

func deleteCustomProfileForTest() {
    userParams := meta.UserParams{ProfileFieldWithCli: &meta.UserParamValue{Value: "testCustom", HasParsed: true}}
    Delete(userParams)
}

func addCustomParamForTest() (Configuration, error) {
    configuration, err := GetConfiguration()
    if err != nil {
        return configuration, err
    }
    profile, err := GetProfile("testCustom")
    if err != nil {
        return configuration, err
    }
    if profile.CustomParam == nil {
        profile.CustomParam = Customs{}
    }
    paramValue, err := profile.SetEncryptCustomValue("aa", "test")
    if err != nil {
        return configuration, err
    }
    profile.CustomParam["aa"] = &CustomValue{Value: paramValue, IsEncrypted: true}
    profile.CustomParam["bb"] = &CustomValue{Value: "test", IsEncrypted: false}
    configuration.modifyProfile(profile)
    err = saveConfiguration(configuration)
    if err != nil {
        return configuration, err
    }
    return configuration, nil
}

func setCustomProfileAndAddCustomParamForTest() (Configuration, error) {
    err := setCustomProfileForTest()
    if err != nil {
        return Configuration{}, err
    }
    return addCustomParamForTest()
}

func TestDeleteProfileCustomParam(t *testing.T) {
    configuration, err := setCustomProfileAndAddCustomParamForTest()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    defer deleteCustomProfileForTest()
    deleteProfileCustomParam(configuration, "test", "aa")
    localConf, err := GetConfiguration()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, len(localConf.Profiles), len(configuration.Profiles))
    assert.Equal(t, localConf.CurrentProfile, configuration.CurrentProfile)

    deleteProfileCustomParam(configuration, "testCustom", "test")
    localConf, err = GetConfiguration()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, len(localConf.Profiles), len(configuration.Profiles))
    assert.Equal(t, localConf.CurrentProfile, configuration.CurrentProfile)

    deleteProfileCustomParam(configuration, "testCustom", "aa")
    profile, err := GetProfile("testCustom")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    _, ok := profile.CustomParam["aa"]
    assert.False(t, ok)

    deleteProfileCustomParam(configuration, "testCustom", util.NullString)
    profile, err = GetProfile("testCustom")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Nil(t, profile.CustomParam)
}

func TestGetCustomParamValue(t *testing.T) {
    _, err := setCustomProfileAndAddCustomParamForTest()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    customValue := &meta.UserParamValue{Value: "custom.test"}
    err = GetCustomParamValue(Profile{CustomParam: nil, ProfileName: "test"}, "rr", customValue)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CUSTOM_PARAM_CAN_NOT_FIND_IN_PROFILE_ERROR, "test", "rr", util.CliShortName, "test")))

    profile, err := GetProfile("testCustom")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = GetCustomParamValue(profile, "rr", customValue)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithFourParam(util.MSG_CUSTOM_PARAM_CAN_NOT_FIND_IN_PROFILE_ERROR, "testCustom", "rr", util.CliShortName, "testCustom")))

    customValue = &meta.UserParamValue{Value: "custom.bb"}
    err = GetCustomParamValue(profile, "rr", customValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "test", customValue.Value)

    customValue = &meta.UserParamValue{Value: "custom.aa"}
    err = GetCustomParamValue(profile, "rr", customValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "test", customValue.Value)
    assert.True(t, customValue.IsEncrypt)
    deleteCustomProfileForTest()
}

func TestProcessSensitiveCustomValue(t *testing.T) {
    _, err := setCustomProfileAndAddCustomParamForTest()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    profile, err := GetProfile("testCustom")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = processSensitiveCustomValue(&profile)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, util.AnonymousString, profile.CustomParam["aa"].Value)
    assert.Equal(t, "test", profile.CustomParam["bb"].Value)
    deleteCustomProfileForTest()
}

func TestIsCustom(t *testing.T) {
    isCustom := IsCustom("test")
    assert.False(t, isCustom)

    isCustom = IsCustom("custom.test")
    assert.True(t, isCustom)

    isCustom = IsCustom("a.custom.test")
    assert.False(t, isCustom)

    isCustom = IsCustom("Custom.test")
    assert.False(t, isCustom)
}

func TestGetSystemCommandCustomProfile(t *testing.T) {
    userParams := meta.UserParams{
        ProfileFieldWithCli: &meta.UserParamValue{Value: "custom.testCustom"},
        ProfileField:        &meta.UserParamValue{Value: "custom.testCustom"},
    }
    _, err := getSystemCommandCustomProfile(userParams)
    assert.NotNil(t, err)
    assert.Len(t, userParams, 1)
}

func TestGetCustomProfileByProfileName(t *testing.T) {
    _, err := setCustomProfileAndAddCustomParamForTest()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    profileName := &meta.UserParamValue{Value: "custom.testCustom"}
    _, err = GetCustomProfileByProfileName(ProfileFieldWithCli, profileName)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value)))

    profileName = &meta.UserParamValue{Value: util.NullString}
    _, err = GetCustomProfileByProfileName(ProfileFieldWithCli, profileName)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, ProfileFieldWithCli)))

    profileName = &meta.UserParamValue{Value: "testCustom"}
    _, err = GetCustomProfileByProfileName(ProfileFieldWithCli, profileName)
    assert.Nil(t, err)

    profileName = &meta.UserParamValue{Value: "testCustom", IsCustom: true}
    _, err = GetCustomProfileByProfileName(ProfileFieldWithCli, profileName)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_PROFILE_VALUE_CAN_NOT_BE_CUSTOM_PARAM_ERROR)))
    deleteCustomProfileForTest()
}

func TestHandleEOFErr(t *testing.T) {
    HandleEOFErr(errors.New("Interrupt"))
    HandleEOFErr(errors.New("error"))
    assert.True(t, true)
}
