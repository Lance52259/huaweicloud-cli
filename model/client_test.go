// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"testing"
	"time"
)

func TestBuildSkpSecureVerify(t *testing.T) {
	command := &Command{
		IsAutoComplete: true,
		Conf:           &config.Conf{ConfigureErr: errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))},
	}
	err := BuildSkpSecureVerify(command, meta.InputParams{})
	assert.Nil(t, err)
	assert.True(t, ClientSkipSecureVerify.isSkipSecureVerify)
	inputCmd := meta.InputParams{
		config.ProfileField:     &meta.InputParamValue{Value: "testProfileName", HasParsed: true},
		config.SkipSecureVerify: &meta.InputParamValue{Value: "testSkip", HasParsed: true},
		config.SecretKey:        &meta.InputParamValue{Value: "testSK", HasParsed: true},
	}
	err = BuildSkpSecureVerify(command, inputCmd)
	assert.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
	assert.Len(t, inputCmd, 3)
	assert.Nil(t, ClientSkipSecureVerify.skipSecureVerifyParam)
	assert.NotNil(t, ClientSkipSecureVerify.profileParam)
	assert.Nil(t, ClientSkipSecureVerify.cliProfileParam)
	command.IsAutoComplete = false
	ClientSkipSecureVerify.profileParam = nil
	err = BuildSkpSecureVerify(command, inputCmd)
	assert.NotNil(t, err)
	assert.Len(t, inputCmd, 2)
	assert.NotNil(t, ClientSkipSecureVerify.profileParam)
	assert.Nil(t, ClientSkipSecureVerify.cliProfileParam)
	ClientSkipSecureVerify = &SkipSecureVerify{}
}

func TestIsConnectError(t *testing.T) {
	statusCode := 401
	assert.False(t, isConnectError(statusCode))

	statusCode = 503
	assert.True(t, isConnectError(statusCode))
}

func TestBuildHttpClient(t *testing.T) {
	result, err := BuildHttpClient(3, 4)
	assert.Nil(t, err)
	assert.Equal(t, time.Duration(3), result.Timeout)

	temp := util.Environment
	util.Environment = "test"
	result, err = BuildHttpClient(3, 4)
	assert.Nil(t, err)
	assert.Equal(t, time.Duration(3), result.Timeout)
	util.Environment = temp
}

func TestVerificationSkpSecureVerify(t *testing.T) {
	ClientSkipSecureVerify = &SkipSecureVerify{}
	flag, err := verificationSkpSecureVerify()
	assert.Nil(t, err)
	assert.True(t, flag)

	ClientSkipSecureVerify.command = InitCommand()
	ClientSkipSecureVerify.command.IsAutoComplete = true
	ClientSkipSecureVerify.command.Conf.ConfigureErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
	ClientSkipSecureVerify.isHandled = true
	flag, err = verificationSkpSecureVerify()
	assert.Nil(t, err)
	assert.False(t, flag)

	ClientSkipSecureVerify.isHandled = false
	flag, err = verificationSkpSecureVerify()
	assert.True(t, ClientSkipSecureVerify.isHandled)
	assert.Nil(t, err)
	assert.True(t, flag)

	ClientSkipSecureVerify.isHandled = false
	ClientSkipSecureVerify.cliProfileParam = &meta.InputParamValue{Value: "noProfileForSkipSecureVerify", HasParsed: true}
	flag, err = verificationSkpSecureVerify()
	assert.True(t, ClientSkipSecureVerify.isHandled)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName)))
	assert.True(t, flag)

	ClientSkipSecureVerify.command.Conf.CustomProfile = &config.Profile{SkipSecureVerify: util.TrueStr}
	ClientSkipSecureVerify.isHandled = false
	flag, err = verificationSkpSecureVerify()
	assert.True(t, ClientSkipSecureVerify.isHandled)
	assert.Nil(t, err)
	assert.True(t, flag)

	ClientSkipSecureVerify.isHandled = false
	ClientSkipSecureVerify.skipSecureVerifyParam = &meta.InputParamValue{Value: util.FalseStr, HasParsed: true}
	util.Environment = "prod"
	flag, err = verificationSkpSecureVerify()
	assert.True(t, ClientSkipSecureVerify.isHandled)
	assert.Nil(t, err)
	assert.False(t, flag)

	ClientSkipSecureVerify.isHandled = false
	ClientSkipSecureVerify.skipSecureVerifyParam.Value = util.TrueStr
	util.Environment = "beta"
	flag, err = verificationSkpSecureVerify()
	assert.True(t, ClientSkipSecureVerify.isHandled)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INVALID_PARAMETER)))
	assert.True(t, flag)
}

func TestSetProfileForCommandByParam(t *testing.T) {
	ClientSkipSecureVerify = &SkipSecureVerify{command: InitCommand()}
	ClientSkipSecureVerify.command.Conf.ConfigureErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
	flag, err := setProfileForCommandByParam()
	assert.NotNil(t, err)
	assert.True(t, flag)

	ClientSkipSecureVerify.cliProfileParam = &meta.InputParamValue{Value: "setProfileForCommandByParam", HasParsed: true}
	flag, err = setProfileForCommandByParam()
	assert.NotNil(t, err)
	assert.False(t, flag)

	paramMap := meta.InputParams{
		config.ProfileField: &meta.InputParamValue{Value: "setProfileForCommandByParam", HasParsed: true},
		config.AccessKey:    &meta.InputParamValue{Value: "TESTACCESSKEYVALUE01", HasParsed: true},
		config.SecretKey:    &meta.InputParamValue{Value: "TESTSECRETACCESSKEYIDXXX01", HasParsed: true}}
	configuration, err := config.CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = config.ModifyConfiguration(configuration, "setProfileForCommandByParam", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ClientSkipSecureVerify.command.Conf.Configuration = configuration
	ClientSkipSecureVerify.command.Conf.ConfigureErr = nil
	flag, err = setProfileForCommandByParam()
	assert.Nil(t, err)
	assert.False(t, flag)

	ClientSkipSecureVerify.command.Conf.Configuration = &config.Configuration{}
	ClientSkipSecureVerify.command.Conf.ConfigureErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
	ClientSkipSecureVerify.cliProfileParam = nil
	flag, err = setProfileForCommandByParam()
	assert.NotNil(t, err)
	assert.True(t, flag)
}

func TestPromptProfilePriority(t *testing.T) {
	ClientSkipSecureVerify = &SkipSecureVerify{
		cliProfileParam: &meta.InputParamValue{Value: "test"},
		profileParam:    &meta.InputParamValue{ParamType: meta.SysAndApiTypeParam},
	}
	promptProfilePriority()
	assert.Equal(t, meta.ApiTypeParam, ClientSkipSecureVerify.profileParam.ParamType)
}
