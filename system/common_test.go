// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package system

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"testing"
)

func TestCheckSystemParamValue_set(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn,
		ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{})
	ctx.Command.Operation = config.SetOperation
	err := checkSystemParamValue(ctx, config.ConfigureSetParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_PARAM_NO_ERROR)))

	ctx.InputParams[config.ModeWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err = checkSystemParamValue(ctx, config.ConfigureSetParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		config.ModeWithCli, util.BracketSliceToString(config.ModeList))))

	ctx.InputParams[config.ModeWithCli] = &meta.UserParamValue{Value: "AKSK", HasParsed: true}
	ctx.InputParams[config.AccessKeyWithCli] = &meta.UserParamValue{Value: "TESTACCESSKEYIDXXX01", HasParsed: true}
	err = checkSystemParamValue(ctx, config.ConfigureSetParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR,
		config.AccessKeyWithCli+util.Comma+config.SecretKeyWithCli)))

	ctx.InputParams[config.SecretKeyWithCli] = &meta.UserParamValue{Value: "Test", HasParsed: true}
	err = checkSystemParamValue(ctx, config.ConfigureSetParams)
	assert.Nil(t, err)

	ctx.InputParams[config.SecurityTokenWithCli] = &meta.UserParamValue{Value: "TestSecretTokenWithClixxxxxXXXXXXXXXXXX01", HasParsed: true}
	err = checkSystemParamValue(ctx, config.ConfigureSetParams)
	assert.Nil(t, err)

	ctx.InputParams[config.ModeWithCli] = &meta.UserParamValue{Value: "token", HasParsed: true}
	err = checkSystemParamValue(ctx, config.ConfigureSetParams)
	assert.Nil(t, err)

	ctx.InputParams[config.XAuthTokenWithCli] = &meta.UserParamValue{Value: "tokenXXX", HasParsed: true}
	err = checkSystemParamValue(ctx, config.ConfigureSetParams)
	assert.Nil(t, err)

	ctx.InputParams[config.LangWithCli] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err = checkSystemParamValue(ctx, config.ConfigureSetParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		config.LangWithCli, util.BracketSliceToString(util.LangList))))

	ctx.InputParams[config.LangWithCli].Value = util.LangCn
	ctx.InputParams[config.CustomFlag] = &meta.UserParamValue{Value: util.TrueStr, HasParsed: true}
	err = checkSystemParamValue(ctx, config.ConfigureSetParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithTwoParam(util.MSG_CONFIG_CUSTOM_FLICT_WITH_OTHER_PARAMS_ERROR, config.CustomFlag, config.ProfileField)))

	ctx.InputParams[config.ProfileField] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err = checkSystemParamValue(ctx, config.ConfigureSetParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithTwoParam(util.MSG_CONFIG_CUSTOM_FLICT_WITH_OTHER_PARAMS_ERROR, config.CustomFlag, config.ProfileField)))

	ctx.InputParams[config.CustomFlag] = &meta.UserParamValue{Value: util.FalseStr, HasParsed: true}
	ctx.InputParams[config.CustomKey] = &meta.UserParamValue{Value: util.FalseStr, HasParsed: true}
	err = checkSystemParamValue(ctx, config.ConfigureSetParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithTwoParam(util.MSG_CUSTOM_MUST_BE_TRUE_WHEN_CUSTOM_KEY_INPUTED_ERROR, config.CustomKey, config.CustomFlag)))
}

func TestCheckSystemParamValue_agency(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn,
		ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{})
	ctx.Command.Operation = config.SetOperation
	ctx.InputParams[config.AgencyName] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err := checkSystemParamValue(ctx, config.ConfigureSetParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR,
		config.AgencyDomainId+util.RefSeparator+config.AgencyDomainName+util.Comma+config.AgencyName)))

	ctx.InputParams[config.AgencyDomainName] = &meta.UserParamValue{Value: "test", HasParsed: true}
	ctx.InputParams[config.SourceProfile] = &meta.UserParamValue{Value: "test", HasParsed: true}
	err = checkSystemParamValue(ctx, config.ConfigureSetParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test")))
}

func TestCheckSystemParamValue_list(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn,
		ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{})
	ctx.InputParams = meta.UserParams{
		config.ProfileFieldWithCli: &meta.UserParamValue{Value: "test", HasParsed: true},
		config.CustomFlag:          &meta.UserParamValue{Value: util.TrueStr, HasParsed: true}}
	ctx.Command.Operation = config.ListOperation
	err := checkSystemParamValue(ctx, config.ConfigureListParams)
	assert.Nil(t, err)
	ctx.InputParams[config.QueryWithCli] = &meta.UserParamValue{Value: "custom.test", HasParsed: true, IsCustom: true}
	err = checkSystemParamValue(ctx, config.ConfigureListParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, config.QueryWithCli, util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))))
}

func TestCheckTimeout(t *testing.T) {
	result := checkTimeout(config.ReadTimeout, config.ReadTimeout, &meta.UserParamValue{Value: "5", HasParsed: true})
	assert.Nil(t, result)
	result = checkTimeout(config.ReadTimeout, config.ReadTimeout, &meta.UserParamValue{Value: "-80", HasParsed: true})
	assert.NotNil(t, result)
	result = checkTimeout(config.ReadTimeout, config.ReadTimeout, &meta.UserParamValue{Value: "0", HasParsed: true})
	assert.NotNil(t, result)
	result = checkTimeout(config.ReadTimeout, config.ReadTimeout, &meta.UserParamValue{Value: "abc", HasParsed: true})
	assert.NotNil(t, result)
	result = checkTimeout(config.ConnectTimeout, config.ConnectTimeout, &meta.UserParamValue{Value: "5", HasParsed: true})
	assert.Nil(t, result)
	result = checkTimeout(config.ConnectTimeout, config.ConnectTimeout, &meta.UserParamValue{Value: "-50", HasParsed: true})
	assert.NotNil(t, result)
	result = checkTimeout(config.ConnectTimeout, config.ConnectTimeout, &meta.UserParamValue{Value: "0", HasParsed: true})
	assert.NotNil(t, result)
	result = checkTimeout(config.ConnectTimeout, config.ConnectTimeout, &meta.UserParamValue{Value: "abc", HasParsed: true})
	assert.NotNil(t, result)
}

func setCustomProfileAndAddCustomParamForTest(paramMap meta.UserParams, profileName string) (*config.Configuration, error) {
	configuration, err := config.CreateConfiguration()

	if err != nil {
		return configuration, err
	}
	err = config.ModifyConfiguration(configuration, profileName, paramMap)
	if err != nil {
		return configuration, err
	}
	profile, exist := configuration.GetProfile(profileName)
	if !exist {
		return configuration, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName))

	}
	if profile.CustomParam == nil {
		profile.CustomParam = config.Customs{}
	}
	paramValue, err := profile.SetEncryptCustomValue("aa", []byte("test"))
	if err != nil {
		return configuration, err
	}
	profile.CustomParam["aa"] = &config.CustomValue{Value: paramValue, IsEncrypted: true}
	profile.CustomParam["bb"] = &config.CustomValue{Value: "test", IsEncrypted: false}
	configuration.Profiles[0] = profile
	return configuration, nil
}

func TestCheckParams(t *testing.T) {
	param := meta.UserParams{config.Mode: &meta.UserParamValue{Value: "test"}}
	command := model.InitCommand()
	command.Conf.ConfigureErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
	err := checkParams(command, param, config.ConfigureSetParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		config.Mode, util.BracketSliceToString(config.ModeList))))

	param[config.Mode].Value = string(meta.AkSk)
	param[config.AccessKey] = &meta.UserParamValue{Value: "custom.ak", IsCustom: true}
	err = checkParams(command, param, config.ConfigureSetParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR,
		"access-key", util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))))

	paramMap := meta.UserParams{
		config.ProfileField: &meta.UserParamValue{Value: "testCustom", HasParsed: true},
		config.AccessKey:    &meta.UserParamValue{Value: "TESTACCESSKEYIDXXX01", HasParsed: true},
		config.SecretKey:    &meta.UserParamValue{Value: "TestSecretKeyIDxxxxxxxxxxxXXXXXXXXXXXX01", HasParsed: true}}
	configuration, err := setCustomProfileAndAddCustomParamForTest(paramMap, "testCustom")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	command.Conf.ConfigureErr = nil
	command.Conf.Configuration = configuration
	err = checkParams(command, param, config.ConfigureSetParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithFourParam(util.MSG_CUSTOM_PARAM_CAN_NOT_FIND_IN_PROFILE_ERROR, "testCustom",
			config.AccessKey, util.CliShortName, "testCustom")))

	param[config.AccessKey].Value = "custom.aa"
	err = checkParams(command, param, config.ConfigureSetParams)
	assert.Nil(t, err)

	delete(param, config.AccessKey)
	param[config.RetryCount] = &meta.UserParamValue{Value: "custom.bb", IsCustom: true}
	err = checkParams(command, param, config.ConfigureSetParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR,
		config.RetryCount, fmt.Sprintf("Min.: %d; max.: %d", config.MinRetryCount, config.MaxRetryCount))))
}

func TestCheckSysParamValueValid(t *testing.T) {
	param := &meta.UserParamValue{Value: "test"}
	err := checkSysParamValueValid(config.Lang, config.LangWithCli, param)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		config.LangWithCli, util.BracketSliceToString(util.LangList))))

	err = checkSysParamValueValid(config.ConnectTimeout, config.ConnectTimeoutWithCli, param)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR,
		config.ConnectTimeoutWithCli, fmt.Sprintf("Min.: %d", config.MinTimeout))))

	err = checkSysParamValueValid(config.MaxFileSize, config.MaxFileSize, param)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, config.MaxFileSize)))

	err = checkSysParamValueValid(config.SystemProjectId, config.SystemProjectIdWithCli, param)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR,
		config.SystemProjectIdWithCli, util.GetSupportUrl(util.AuthSupport))))

	param = &meta.UserParamValue{Value: "TESTACCESSKEYIDNUM0102"}
	err = checkSysParamValueValid(config.AccessKey, config.AccessKeyWithCli, param)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIGURE_PARAM_ERROR,
		config.AccessKeyWithCli, "20")))

	param = &meta.UserParamValue{Value: "12"}
	err = checkSysParamValueValid(config.RetryCount, config.RetryCountWithCli, param)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR,
		config.RetryCountWithCli, fmt.Sprintf("Min.: %d; max.: %d", config.MinRetryCount, config.MaxRetryCount))))

	err = checkSysParamValueValid(config.ReadTimeout, config.ReadTimeoutWithCli, param)
	assert.Nil(t, err)

	param = &meta.UserParamValue{Value: util.TrueStr}
	err = checkSysParamValueValid(config.SkipSecureVerify, config.SecretKeyWithCli, param)
	assert.Nil(t, err)

	param = &meta.UserParamValue{Value: "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"}
	err = checkSysParamValueValid(config.SecretKey, config.SecretKeyWithCli, param)
	assert.Nil(t, err)

	param = &meta.UserParamValue{Value: "3"}
	err = checkSysParamValueValid(config.RetryCount, config.RetryCountWithCli, param)
	assert.Nil(t, err)

	err = checkSysParamValueValid(config.MaxFileNum, config.MaxFileNum, param)
	assert.Nil(t, err)

	param = &meta.UserParamValue{Value: "387356xxxxxxxxxxxxxxxxxxxxe81228"}
	err = checkSysParamValueValid(config.DomainId, config.DomainIdWithCli, param)
	assert.Nil(t, err)
}
