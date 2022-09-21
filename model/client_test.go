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

func TestBuildSkipSecureVerify(t *testing.T) {
	command := &Command{
		IsAutoComplete: true,
		Conf:           &config.Conf{ConfigureErr: errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))},
	}
	err := BuildSkipSecureVerify(command, meta.UserParams{})
	assert.Nil(t, err)
	assert.True(t, ClientSkipSecureVerify.isSkipSecureVerify)
	inputCmd := meta.UserParams{
		config.ProfileField:     &meta.UserParamValue{Value: "profileName", HasParsed: true},
		config.SkipSecureVerify: &meta.UserParamValue{Value: "aa", HasParsed: true},
		config.SecretKey:        &meta.UserParamValue{Value: "secretKey", HasParsed: true},
	}
	err = BuildSkipSecureVerify(command, inputCmd)
	assert.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
	assert.Len(t, inputCmd, 3)
	assert.Nil(t, ClientSkipSecureVerify.skipSecureVerifyParam)
	assert.NotNil(t, ClientSkipSecureVerify.profileParam)
	assert.Nil(t, ClientSkipSecureVerify.cliProfileParam)
	command.IsAutoComplete = false
	ClientSkipSecureVerify.profileParam = nil
	err = BuildSkipSecureVerify(command, inputCmd)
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

func TestVerificationSkipSecureVerify(t *testing.T) {
	ClientSkipSecureVerify = &SkipSecureVerify{}
	flag, err := verificationSkipSecureVerify()
	assert.Nil(t, err)
	assert.True(t, flag)

	ClientSkipSecureVerify.command = InitCommand()
	ClientSkipSecureVerify.command.IsAutoComplete = true
	ClientSkipSecureVerify.command.Conf.ConfigureErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName))
	ClientSkipSecureVerify.isHandled = true
	flag, err = verificationSkipSecureVerify()
	assert.Nil(t, err)
	assert.False(t, flag)

	ClientSkipSecureVerify.isHandled = false
	flag, err = verificationSkipSecureVerify()
	assert.True(t, ClientSkipSecureVerify.isHandled)
	assert.Nil(t, err)
	assert.True(t, flag)

	ClientSkipSecureVerify.isHandled = false
	ClientSkipSecureVerify.cliProfileParam = &meta.UserParamValue{Value: "noProfileForSkipSecureVerify", HasParsed: true}
	flag, err = verificationSkipSecureVerify()
	assert.True(t, ClientSkipSecureVerify.isHandled)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName)))
	assert.True(t, flag)

	ClientSkipSecureVerify.command.Conf.CustomProfile = &config.Profile{SkipSecureVerify: util.TrueStr}
	ClientSkipSecureVerify.isHandled = false
	flag, err = verificationSkipSecureVerify()
	assert.True(t, ClientSkipSecureVerify.isHandled)
	assert.Nil(t, err)
	assert.True(t, flag)

	ClientSkipSecureVerify.isHandled = false
	ClientSkipSecureVerify.skipSecureVerifyParam = &meta.UserParamValue{Value: util.FalseStr, HasParsed: true}
	util.Environment = util.CnEnv
	flag, err = verificationSkipSecureVerify()
	assert.True(t, ClientSkipSecureVerify.isHandled)
	assert.Nil(t, err)
	assert.False(t, flag)

	ClientSkipSecureVerify.isHandled = false
	ClientSkipSecureVerify.skipSecureVerifyParam.Value = util.TrueStr
	util.Environment = util.BetaEnv
	flag, err = verificationSkipSecureVerify()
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

	ClientSkipSecureVerify.cliProfileParam = &meta.UserParamValue{Value: "setProfileForCommandByParam", HasParsed: true}
	flag, err = setProfileForCommandByParam()
	assert.NotNil(t, err)
	assert.False(t, flag)

	paramMap := meta.UserParams{
		config.ProfileField: &meta.UserParamValue{Value: "setProfileForCommandByParam", HasParsed: true},
		config.AccessKey:    &meta.UserParamValue{Value: "TESTACCESSKEYIDXXX01", HasParsed: true},
		config.SecretKey:    &meta.UserParamValue{Value: "TESTSECRETACCESSKEYIDXXX01", HasParsed: true}}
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
		cliProfileParam: &meta.UserParamValue{Value: "test"},
		profileParam:    &meta.UserParamValue{ParamType: meta.SysAndApiTypeParam},
	}
	promptProfilePriority()
	assert.Equal(t, meta.ApiTypeParam, ClientSkipSecureVerify.profileParam.ParamType)
}
