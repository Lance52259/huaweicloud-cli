// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package system

import (
	"bytes"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"strconv"
	"testing"
	"time"
)

func TestDoConfigureCmd(t *testing.T) {
	util.RemovePath(meta.ConfigPath)
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn},
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{})
	ctx.Write = write
	DoConfigureCmd(ctx)
	ctx.Command.Service = model.ConfigureOperate
	ctx.Command.Operation = config.SetOperation
	ctx.InputParams = meta.InputParams{"cli-profile": &meta.InputParam{Value: "test", HasParsed: true},
		config.AccessKeyWithCli: &meta.InputParam{Value: "testAK", HasParsed: true},
		config.SecretKeyWithCli: &meta.InputParam{Value: "testSK", HasParsed: true},
		"aa":                    &meta.InputParam{Value: "bb", HasParsed: true}}
	DoConfigureCmd(ctx)
	err := ctx.Command.SetCustomProfile(nil)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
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

	err = ctx.Command.SetCustomProfile(meta.InputParams{config.ProfileFieldWithCli: &meta.InputParam{Value: "test",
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
KooCLI Version 0.1 Copyright(C) 2020-` + strconv.Itoa(time.Now().Year()) + ` www.huaweicloud.com

Description:
  ` + util.GetMessage(util.MSG_CONFIG_SHOW_USAGE_TIP) + `

Usage:
  ` + util.CliShortName + ` configure show [--cli-profile=profileName --cli-output=table --cli-query=[name,mode,accessKeyId,secretAccessKey]]

Params:
  --cli-profile
    optional    string    ` + util.GetMessage(util.MSG_PROFILE_WITH_DEFAULT_USAGE_TIP) + `
  --cli-custom
    optional    bool      ` + util.GetMessage(util.MSG_CUSTOM_PARAM_FLAG_USAGE_TIP) + `
  --cli-output
    optional    string    ` + util.GetMessageWithOneParam(util.MSG_OUTPUT_FORMAT_USAGE_TIP, util.BracketSliceToString(config.OutputFormatList)) + `
  --cli-query
    optional    string    ` + util.GetMessage(util.MSG_QUERY_USAGE_TIP) + `
  --cli-output-num
    optional    string    ` + util.GetMessage(util.MSG_OUTPUT_NUM_USAGE_TIP) + `
`

func TestDoConfigureCmdHelp(t *testing.T) {
	ctx := model.InitializeNewCLIContext()
	ctx.Write = write
	ctx.Command = &model.Command{Service: model.ConfigureOperate}
	DoConfigureCmd(ctx)
	expect := util.GetMessage(util.MSG_CONFIG_HELP_TIP) + "\n\nUsage:\n  " + util.CliShortName + " configure <operation> --param1=value1 ..."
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

func prepareConfigForTest() *model.Context {
	ctx := model.InitializeMiddleContext(&config.Conf{
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{})
	ctx.Command.Service = model.ConfigureOperate
	ctx.Command.Operation = config.SetOperation
	ctx.InputParams = meta.InputParams{config.ProfileFieldWithCli: &meta.InputParam{Value: "test", HasParsed: true},
		config.XAuthTokenWithCli: &meta.InputParam{Value: "1", HasParsed: true}}
	util.RemovePath(meta.ConfigPath)
	DoConfigureCmd(ctx)
	return ctx
}

func TestDoConfigureCmd_set(t *testing.T) {
	ctx := model.InitializeMiddleContext(&config.Conf{Configuration: &config.Configuration{Offline: util.FalseStr, Language: util.LangCn},
		GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, &config.Profile{})
	ctx.Write = write
	ctx.Command.Service = model.ConfigureOperate
	ctx.Command.Operation = config.SetOperation
	ctx.InputParams = meta.InputParams{config.ProfileFieldWithCli: &meta.InputParam{Value: "test", HasParsed: true},
		config.XAuthTokenWithCli: &meta.InputParam{Value: "1", HasParsed: true}}
	util.RemovePath(meta.ConfigPath)
	DoConfigureCmd(ctx)
	assert.Equal(t, "token", ctx.InputParams[config.ModeWithCli].Value)
	delete(ctx.InputParams, config.ModeWithCli)

	err := ctx.Command.SetCustomProfile(meta.InputParams{config.ProfileFieldWithCli: &meta.InputParam{Value: "test", HasParsed: true}})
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
	util.RemovePath(meta.ConfigPath)
}

func TestDoConfigureCmd_list_show(t *testing.T) {
	ctx := prepareConfigForTest()
	ctx.Write = write
	ctx.Command.Operation = config.ListOperation
	ctx.InputParams = meta.InputParams{}
	DoConfigureCmd(ctx)
	except := "{\n  \"language\": \"" + util.GetOsLang() + "\",\n  \"offline\": \"false\",\n  \"agreePrivacy\": \"false\",\n  \"warning\": \"true\",\n  \"current\": \"test\",\n  \"profiles\": [\n    {\n      \"name\": \"test\",\n      \"mode\": \"token\",\n      \"accessKeyId\": \"\",\n      \"secretAccessKey\": \"\",\n      \"securityToken\": \"\",\n      \"xAuthToken\": \"****\",\n      \"expiresAt\": \"\",\n      \"region\": \"\",\n      \"projectId\": \"\",\n      \"domainId\": \"\",\n      \"skipSecureVerify\": \"true\",\n      \"readTimeout\": 10,\n      \"connectTimeout\": 5,\n      \"retryCount\": 0,\n      \"agencyDomainId\": \"\",\n      \"agencyDomainName\": \"\",\n      \"agencyName\": \"\",\n      \"sourceProfile\": \"\"\n    }\n  ]\n}\n"
	assert.Equal(t, except, ctx.Write.(*bytes.Buffer).String())

	ctx.Write.(*bytes.Buffer).Reset()
	ctx.Command.Operation = config.ShowOperation
	ctx.InputParams = meta.InputParams{config.ProfileFieldWithCli: &meta.InputParam{Value: "test", HasParsed: true}}
	DoConfigureCmd(ctx)
	except = "{\n  \"name\": \"test\",\n  \"mode\": \"token\",\n  \"accessKeyId\": \"\",\n  \"secretAccessKey\": \"\",\n  \"securityToken\": \"\",\n  \"xAuthToken\": \"****\",\n  \"expiresAt\": \"\",\n  \"region\": \"\",\n  \"projectId\": \"\",\n  \"domainId\": \"\",\n  \"skipSecureVerify\": \"true\",\n  \"readTimeout\": 10,\n  \"connectTimeout\": 5,\n  \"retryCount\": 0,\n  \"agencyDomainId\": \"\",\n  \"agencyDomainName\": \"\",\n  \"agencyName\": \"\",\n  \"sourceProfile\": \"\"\n}\n"
	assert.Equal(t, except, ctx.Write.(*bytes.Buffer).String())
	write.Reset()
	util.RemovePath(meta.ConfigPath)
}

func TestDoConfigureCmd_test(t *testing.T) {
	ctx := prepareConfigForTest()
	ctx.Command.Operation = config.TestOperation
	ctx.InputParams = meta.InputParams{}
	DoConfigureCmd(ctx)
	util.RemovePath(meta.ConfigPath)
}

func TestDoConfigureCmd_delete(t *testing.T) {
	ctx := prepareConfigForTest()
	ctx.Command.Operation = config.DeleteOperation
	ctx.InputParams = meta.InputParams{config.ProfileFieldWithCli: &meta.InputParam{Value: "test", HasParsed: true}}
	DoConfigureCmd(ctx)
	conf, err := config.GetConfiguration()
	assert.Nil(t, err)
	assert.Equal(t, util.FalseStr, conf.AgreePrivacy)
	assert.Empty(t, conf.CurrentProfile)
	assert.Len(t, conf.Profiles, 0)
}

func TestDoConfigureCmd_clear(t *testing.T) {
	ctx := prepareConfigForTest()
	ctx.Command.Operation = config.ClearOperation
	ctx.InputParams = meta.InputParams{}
	DoConfigureCmd(ctx)
}
