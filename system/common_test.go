// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package system

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"testing"
)

func TestCheckSystemParamValue_set(t *testing.T) {
	ctx := model.NewMiddleContext(&config.Conf{
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{})
	ctx.Command.Operation = config.SetOperation
	err := checkSystemParamValue(ctx, config.GetConfigureSetParams())
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_PARAM_NO_ERROR)))

	ctx.InputParams[config.ModeWithCli] = &common.InputParam{Value: "test", HasParsed: true}
	err = checkSystemParamValue(ctx, config.GetConfigureSetParams())
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		config.ModeWithCli, util.BracketJoined(config.GetShowModeList()))))

	ctx.InputParams[config.ModeWithCli] = &common.InputParam{Value: string(common.AkSk), HasParsed: true}
	ctx.InputParams[config.AccessKeyWithCli] = &common.InputParam{Value: "TESTACCESSKEYIDVALUE", HasParsed: true}
	err = checkSystemParamValue(ctx, config.GetConfigureSetParams())
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		config.AccessKeyWithCli+util.Comma+config.SecretKeyWithCli)))

	ctx.InputParams[config.SecretKeyWithCli] = &common.InputParam{Value: "Test", HasParsed: true}
	err = checkSystemParamValue(ctx, config.GetConfigureSetParams())
	assert.Nil(t, err)

	ctx.InputParams[config.SecurityTokenWithCli] = &common.InputParam{Value: "testSecretTokenValue", HasParsed: true}
	err = checkSystemParamValue(ctx, config.GetConfigureSetParams())
	assert.Nil(t, err)

	ctx.InputParams[config.ModeWithCli] = &common.InputParam{Value: "token", HasParsed: true}
	err = checkSystemParamValue(ctx, config.GetConfigureSetParams())
	assert.Nil(t, err)

	ctx.InputParams[config.XAuthTokenWithCli] = &common.InputParam{Value: "testToken", HasParsed: true}
	err = checkSystemParamValue(ctx, config.GetConfigureSetParams())
	assert.Nil(t, err)

	ctx.InputParams[config.LangWithCli] = &common.InputParam{Value: "test", HasParsed: true}
	err = checkSystemParamValue(ctx, config.GetConfigureSetParams())
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		config.LangWithCli, util.BracketJoined(config.GetLangList()))))

	ctx.InputParams[config.LangWithCli].Value = util.LangCn
	ctx.InputParams[config.CustomFlag] = &common.InputParam{Value: util.TrueStr, HasParsed: true}
	err = checkSystemParamValue(ctx, config.GetConfigureSetParams())
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithTwoParam(util.MSG_CONFIG_CUSTOM_FLICT_WITH_OTHER_PARAMS_ERROR, config.CustomFlag, config.ProfileFieldWithCli)))

	ctx.InputParams[config.ProfileField] = &common.InputParam{Value: "test", HasParsed: true}
	err = checkSystemParamValue(ctx, config.GetConfigureSetParams())
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithTwoParam(util.MSG_CONFIG_CUSTOM_FLICT_WITH_OTHER_PARAMS_ERROR, config.CustomFlag, config.ProfileField)))

	ctx.InputParams[config.CustomFlag] = &common.InputParam{Value: util.FalseStr, HasParsed: true}
	ctx.InputParams[config.CustomKey] = &common.InputParam{Value: util.FalseStr, HasParsed: true}
	err = checkSystemParamValue(ctx, config.GetConfigureSetParams())
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithTwoParam(util.MSG_CUSTOM_MUST_BE_TRUE_WHEN_CUSTOM_KEY_INPUTED_ERROR, config.CustomKey, config.CustomFlag)))
}

func TestCheckSystemParamValue_ag(t *testing.T) {
	ctx := model.NewMiddleContext(&config.Conf{
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{})
	ctx.Command.Operation = config.SetOperation
	ctx.InputParams = common.InputParams{config.AccessKeyWithCli: &common.InputParam{Value: "test", HasParsed: true}}
	err := checkSystemParamValue(ctx, config.GetConfigureSetParams())
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		config.AccessKeyWithCli+util.Comma+config.SecretKeyWithCli)))

	ctx.InputParams = common.InputParams{config.AgName: &common.InputParam{Value: "test", HasParsed: true}}
	err = checkSystemParamValue(ctx, config.GetConfigureSetParams())
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		config.AgDomainId+util.RefSeparator+config.AgDomainName+util.Comma+config.AgName)))

	ctx.InputParams[config.AgDomainName] = &common.InputParam{Value: "test", HasParsed: true}
	ctx.InputParams[config.SourceProfile] = &common.InputParam{Value: "test", HasParsed: true}
	err = checkSystemParamValue(ctx, config.GetConfigureSetParams())
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test")))
}

func TestCheckSystemParamValue_list(t *testing.T) {
	ctx := model.NewMiddleContext(&config.Conf{
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{})
	ctx.InputParams = common.InputParams{
		config.ProfileFieldWithCli: &common.InputParam{Value: "test", HasParsed: true},
		config.CustomFlag:          &common.InputParam{Value: util.TrueStr, HasParsed: true}}
	ctx.Command.Operation = config.ListOperation
	err := checkSystemParamValue(ctx, config.GetConfigureListParams())
	assert.Nil(t, err)
	ctx.InputParams[util.Query] = &common.InputParam{Value: "custom.test", HasParsed: true, IsCustom: true}
	err = checkSystemParamValue(ctx, config.GetConfigureListParams())
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR, util.Query, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))))
}

func TestCheckGroupedAuthParams(t *testing.T) {
	inputParams := common.InputParams{}
	err := checkGroupedAuthParams(inputParams)
	assert.Nil(t, err)

	inputParams[config.AccessKeyWithCli] = &common.InputParam{Value: "test", HasParsed: true}
	err = checkGroupedAuthParams(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		config.AccessKeyWithCli+util.Comma+config.SecretKeyWithCli))))

	inputParams[config.SecretKeyWithCli] = &common.InputParam{Value: "test", HasParsed: true}
	err = checkGroupedAuthParams(inputParams)
	assert.Nil(t, err)

	inputParams[config.AgName] = &common.InputParam{Value: "test", HasParsed: true}
	err = checkGroupedAuthParams(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		config.AgDomainId+util.RefSeparator+config.AgDomainName+util.Comma+config.AgName)))
	delete(inputParams, config.AgName)
	inputParams[config.SsoStartUrl] = &common.InputParam{Value: "test", HasParsed: true}
	err = checkGroupedAuthParams(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.UseTagError(
		util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, config.SsoStartUrl+util.Comma+config.SsoRegion))))

	inputParams[config.SsoRegion] = &common.InputParam{Value: "test", HasParsed: true}
	err = checkGroupedAuthParams(inputParams)
	assert.Nil(t, err)
}

func TestCheckTimeout(t *testing.T) {
	result := checkTimeout(config.ReadTimeout, config.ReadTimeout, &common.InputParam{Value: "5", HasParsed: true})
	assert.Nil(t, result)
	result = checkTimeout(config.ReadTimeout, config.ReadTimeout, &common.InputParam{Value: "-80", HasParsed: true})
	assert.NotNil(t, result)
	result = checkTimeout(config.ReadTimeout, config.ReadTimeout, &common.InputParam{Value: "0", HasParsed: true})
	assert.NotNil(t, result)
	result = checkTimeout(config.ReadTimeout, config.ReadTimeout, &common.InputParam{Value: "abc", HasParsed: true})
	assert.NotNil(t, result)
	result = checkTimeout(config.ConnectTimeout, config.ConnectTimeout, &common.InputParam{Value: "5", HasParsed: true})
	assert.Nil(t, result)
	result = checkTimeout(config.ConnectTimeout, config.ConnectTimeout, &common.InputParam{Value: "-50", HasParsed: true})
	assert.NotNil(t, result)
	result = checkTimeout(config.ConnectTimeout, config.ConnectTimeout, &common.InputParam{Value: "0", HasParsed: true})
	assert.NotNil(t, result)
	result = checkTimeout(config.ConnectTimeout, config.ConnectTimeout, &common.InputParam{Value: "abc", HasParsed: true})
	assert.NotNil(t, result)
}

func setCustomCustomProfileTest(paramMap common.InputParams, profileName string) (*model.Command, error) {
	conf := &config.Conf{}
	conf.CreateConfiguration()
	if conf.GetErr != nil {
		return nil, conf.GetErr
	}

	if err := config.ModifyProfile(conf.Configuration, profileName, paramMap); err != nil {
		return nil, err
	}
	profile, exist := conf.Configuration.GetProfile(profileName)
	if !exist {
		return nil, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName))

	}
	if profile.CustomParam == nil {
		profile.CustomParam = config.Customs{}
	}
	paramValue, err := profile.SetEncryptCustomValue("aa", []byte("test"))
	if err != nil {
		return nil, err
	}
	profile.CustomParam["aa"] = &config.CustomValue{Value: paramValue, IsEncrypted: true}
	profile.CustomParam["bb"] = &config.CustomValue{Value: "test", IsEncrypted: false}
	conf.Configuration.Profiles[0] = profile
	return model.NewMiddleCommand(conf, nil), nil
}

func TestCheckParams(t *testing.T) {
	param := common.InputParams{config.Mode: &common.InputParam{Value: "test"}}
	command := model.NewMiddleCommand(&config.Conf{}, nil)
	command.Conf.GetErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	err := checkParams(command, param, config.GetConfigureSetParams())
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		config.Mode, util.BracketJoined(config.GetShowModeList()))))

	util.Station = "fe"
	err = checkParams(command, param, config.GetConfigureSetParams())
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		config.Mode, util.BracketJoined(config.GetShowModeList()))))
	util.Station = "cn"

	param[config.Mode].Value = string(common.AkSk)
	param[config.AccessKey] = &common.InputParam{Value: "custom.ak", IsCustom: true}
	err = checkParams(command, param, config.GetConfigureSetParams())
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CUSTOM_PARAM_PARSE_ERROR,
		config.AccessKey, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))))

	paramMap := common.InputParams{
		config.ProfileField: &common.InputParam{Value: "testCustom", HasParsed: true},
		config.AccessKey:    &common.InputParam{Value: "TESTACCESSKEYVALUE01", HasParsed: true},
		config.SecretKey:    &common.InputParam{Value: "testSecretAccessKeyValueOfNormalLength01", HasParsed: true}}
	command, err = setCustomCustomProfileTest(paramMap, "testCustom")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = checkParams(command, param, config.GetConfigureSetParams())
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithFourParam(util.MSG_CUSTOM_PARAM_CAN_NOT_FIND_IN_PROFILE_ERROR, "testCustom",
			config.AccessKey, util.CliShortName, "testCustom")))

	param[config.AccessKey].Value = "custom.aa"
	err = checkParams(command, param, config.GetConfigureSetParams())
	assert.Nil(t, err)

	delete(param, config.AccessKey)
	param[config.RetryCount] = &common.InputParam{Value: "custom.bb", IsCustom: true}
	err = checkParams(command, param, config.GetConfigureSetParams())
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR,
		config.RetryCount, "Min.: 0; max.: 5")))
}

func TestCheckSysParamValueValid(t *testing.T) {
	param := &common.InputParam{Value: "test"}
	err := checkSysParamValueValid(config.Lang, config.LangWithCli, param)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		config.LangWithCli, util.BracketJoined(config.GetLangList()))))

	err = checkSysParamValueValid(config.ConnectTimeout, config.ConnectTimeoutWithCli, param)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR,
		config.ConnectTimeoutWithCli, fmt.Sprintf("Min.: %d", config.MinTimeout))))

	err = checkSysParamValueValid(config.MaxFileSize, config.MaxFileSize, param)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_SHOULD_BE_INT_ERROR, config.MaxFileSize)))

	err = checkSysParamValueValid(config.SystemProjectId, config.SystemProjectIdWithCli, param)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR,
		config.SystemProjectIdWithCli, util.GetSupportUrl(util.AuthSupport))))

	param = &common.InputParam{Value: "TESTACCESSKEYIDVALUE1"}
	err = checkSysParamValueValid(config.AccessKey, config.AccessKeyWithCli, param)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIGURE_PARAM_ERROR,
		config.AccessKeyWithCli, "20")))

	param = &common.InputParam{Value: "12"}
	err = checkSysParamValueValid(config.RetryCount, config.RetryCountWithCli, param)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR,
		config.RetryCountWithCli, "Min.: 0; max.: 5")))

	err = checkSysParamValueValid(config.ReadTimeout, config.ReadTimeoutWithCli, param)
	assert.Nil(t, err)

	param = &common.InputParam{Value: util.TrueStr}
	err = checkSysParamValueValid(config.SkipSecureVerify, config.SecretKeyWithCli, param)
	assert.Nil(t, err)

	param = &common.InputParam{Value: "testSecretAccessKeyIdValueOfNormalLength"}
	err = checkSysParamValueValid(config.SecretKey, config.SecretKeyWithCli, param)
	assert.Nil(t, err)

	param = &common.InputParam{Value: "3"}
	err = checkSysParamValueValid(config.RetryCount, config.RetryCountWithCli, param)
	assert.Nil(t, err)

	err = checkSysParamValueValid(config.MaxFileNum, config.MaxFileNum, param)
	assert.Nil(t, err)

	param = &common.InputParam{Value: "testDomainIdValueForNormalLength"}
	err = checkSysParamValueValid(config.DomainId, config.DomainIdWithCli, param)
	assert.Nil(t, err)
}
