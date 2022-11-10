// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package system

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"testing"
)

func TestDoConfigureCmd(t *testing.T) {
	util.RemovePath(meta.ConfigPath)
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn,
		ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{})
	ctx.Write = write
	DoConfigureCmd(ctx)
	ctx.Command.Service = model.ConfigureOperate
	ctx.Command.Operation = config.SetOperation
	ctx.InputParams = meta.InputParams{"cli-profile": &meta.InputParamValue{Value: "test", HasParsed: true},
		config.AccessKeyWithCli: &meta.InputParamValue{Value: "testAK", HasParsed: true},
		config.SecretKeyWithCli: &meta.InputParamValue{Value: "testSK", HasParsed: true},
		"aa":                    &meta.InputParamValue{Value: "bb", HasParsed: true}}
	DoConfigureCmd(ctx)
	err := ctx.Command.SetCustomProfile(nil)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName)))
	delete(ctx.InputParams, "aa")
	ctx.Command.Operation = config.SetOperation
	DoConfigureCmd(ctx)
	err = ctx.Command.SetCustomProfile(nil)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, ctx.Command.Conf.CustomProfile)
	conf, err := config.GetConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}

	expectProfile := config.Profile{ProfileName: "test", AuthMode: "AKSK", AccessKeyId: "testAK", SecretAccessKey: "testSK",
		SkipSecureVerify: util.TrueStr, ConnectTimeout: 5, ReadTimeout: 10}
	expectProfile.SetConfiguration(conf)
	err = expectProfile.SetEncryptAkAndSk(config.AccessKeyWithCli, config.SecretKeyWithCli,
		[]byte(expectProfile.AccessKeyId), []byte(expectProfile.SecretAccessKey))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	expectProfile.SetConfiguration(nil)
	ctx.Command.Conf.CustomProfile.SetConfiguration(nil)
	assert.Equal(t, expectProfile, *(ctx.Command.Conf.CustomProfile))

	err = ctx.Command.SetCustomProfile(meta.InputParams{config.ProfileFieldWithCli: &meta.InputParamValue{Value: "test",
		IsCustom: false, IsEncrypt: false, HasParsed: true}})
	assert.Nil(t, err)
	if err == nil {
		ctx.Command.Conf.CustomProfile.SetConfiguration(nil)
		assert.Equal(t, expectProfile, *(ctx.Command.Conf.CustomProfile))
	}
	util.RemovePath(meta.ConfigPath)
	ctx.Write.(*bytes.Buffer).Reset()
}

var DoConfigureCmdExpect = `
KooCLI(Koo Command Line Interface) Version ` + util.CliVersion + util.OneSpaceStr + util.KooCLICopyright + `

Description:
  查询指定配置项

Usage:
  ` + util.CliShortName + ` configure show [--cli-profile=profileName --cli-output=table --cli-query=[name,mode,accessKeyId,secretAccessKey]]

Params:
  --cli-profile
    optional    string    指定配置项,缺省时使用默认配置项
  --cli-custom
    optional    bool      是否操作custom参数
  --cli-output
    optional    string    响应数据的输出格式[json|table|tsv]
  --cli-query
    optional    string    筛选响应数据的JMESPath路径
  --cli-output-num
    optional    string    table输出时,是否打印行号
`

func TestDoConfigureCmdHelp(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Write = write
	ctx.Command = &model.Command{Service: model.ConfigureOperate}
	DoConfigureCmd(ctx)
	expect := "配置管理,进行配置项添加、删除和修改等操作\n\nUsage:\n  " + util.CliShortName + " configure <operation> --param1=value1 ..."
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), expect)
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command.IsHelp = true
	DoConfigureCmd(ctx)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), expect)
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command.Operation = "selp"
	ctx.Command.IsHelp = false
	DoConfigureCmd(ctx)
	assert.Contains(t, ctx.Write.(*bytes.Buffer).String(), expect)
	ctx.Write.(*bytes.Buffer).Reset()

	ctx.Command.Operation = "show"
	ctx.Command.IsHelp = true
	DoConfigureCmd(ctx)
	assert.Equal(t, DoConfigureCmdExpect, ctx.Write.(*bytes.Buffer).String())
	ctx.Write.(*bytes.Buffer).Reset()
}

func TestDoConfigureCmd_set_delete(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Offline: util.FalseStr, Language: util.LangCn,
		ConfigureErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{})
	ctx.Write = write
	ctx.Command.Service = model.ConfigureOperate
	ctx.Command.Operation = config.SetOperation
	ctx.InputParams = meta.InputParams{config.ProfileFieldWithCli: &meta.InputParamValue{Value: "test", HasParsed: true},
		config.XAuthTokenWithCli: &meta.InputParamValue{Value: "1", HasParsed: true}}
	util.RemovePath(meta.ConfigPath)
	DoConfigureCmd(ctx)
	assert.Equal(t, "token", ctx.InputParams[config.ModeWithCli].Value)
	delete(ctx.InputParams, config.ModeWithCli)

	err := ctx.Command.SetCustomProfile(meta.InputParams{config.ProfileFieldWithCli: &meta.InputParamValue{Value: "test", HasParsed: true}})
	assert.Nil(t, err)
	expectProfile := config.Profile{
		ProfileName: "test", AuthMode: "token", XAuthToken: "1", ConnectTimeout: 5, ReadTimeout: 10, SkipSecureVerify: util.TrueStr}
	expectProfile.SetConfiguration(ctx.Command.Conf.Configuration)
	err = expectProfile.SetEncryptToken(config.XAuthTokenWithCli, []byte(expectProfile.XAuthToken))
	assert.Nil(t, err)
	expectProfile.SetConfiguration(nil)
	ctx.Command.Conf.CustomProfile.SetConfiguration(nil)
	profile := *(ctx.Command.Conf.CustomProfile)
	assert.Equal(t, expectProfile, profile)
	ctx.Command.Conf.CustomProfile = nil

	ctx.Command.Operation = config.DeleteOperation
	delete(ctx.InputParams, config.XAuthTokenWithCli)
	DoConfigureCmd(ctx)
	err = ctx.Command.SetCustomProfile(meta.InputParams{config.ProfileFieldWithCli: &meta.InputParamValue{Value: "test", HasParsed: true}})
	assert.NotNil(t, err)
	assert.Nil(t, ctx.Command.Conf.CustomProfile)
	util.RemovePath(meta.ConfigPath)
	ctx.Write.(*bytes.Buffer).Reset()
}
