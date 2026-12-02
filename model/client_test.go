// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package model

import (
	"errors"
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"testing"
	"time"
)

func TestBuildSkpSecureVerify(t *testing.T) {
	cmd := NewCommand()
	cmd.Conf = &config.Conf{GetErr: errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	cmd.SetAutoComplete(true)
	err := BuildSkpSecureVerify(cmd, common.InputParams{})
	assert.Nil(t, err)
	assert.False(t, ClientSkipSecureVerify.isSkipSecureVerify)
	inputCmd := common.InputParams{
		config.ProfileOldParam:     &common.InputParam{Value: "testProfileName", HasParsed: true},
		config.CliSkipSecureVerify: &common.InputParam{Value: "testSkip", HasParsed: true},
		config.SecretKeyOldParam:   &common.InputParam{Value: "testSK", HasParsed: true},
	}
	err = BuildSkpSecureVerify(cmd, inputCmd)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	assert.Len(t, inputCmd, 3)
	assert.Nil(t, ClientSkipSecureVerify.skipSecureVerifyParam)
	assert.NotNil(t, ClientSkipSecureVerify.profileParam)
	assert.Nil(t, ClientSkipSecureVerify.cliProfileParam)
	cmd.SetAutoComplete(false)
	ClientSkipSecureVerify.profileParam = nil
	err = BuildSkpSecureVerify(cmd, inputCmd)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, config.CliSkipSecureVerify, util.BracketJoined(config.BoolValueList))))
	assert.Len(t, inputCmd, 3)
	assert.NotNil(t, ClientSkipSecureVerify.profileParam)
	assert.Nil(t, ClientSkipSecureVerify.cliProfileParam)
	ClientSkipSecureVerify = &CliSkipSecureVerify{}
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

	util.Environment = "test"
	result, err = BuildHttpClient(3, 4)
	assert.Nil(t, err)
	assert.Equal(t, time.Duration(3), result.Timeout)
	util.Environment = "beta"
}

func TestVerificationSkpSecureVerify(t *testing.T) {
	ClientSkipSecureVerify = &CliSkipSecureVerify{}
	flag, err := verificationSkpSecureVerify(false)
	assert.Nil(t, err)
	assert.False(t, flag)

	ClientSkipSecureVerify.command = NewMiddleCommand(&config.Conf{}, nil)
	ClientSkipSecureVerify.command.SetAutoComplete(true)
	ClientSkipSecureVerify.command.Conf.GetErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	ClientSkipSecureVerify.isHandled = true
	flag, err = verificationSkpSecureVerify(false)
	assert.Nil(t, err)
	assert.False(t, flag)

	ClientSkipSecureVerify.isHandled = false
	flag, err = verificationSkpSecureVerify(false)
	assert.True(t, ClientSkipSecureVerify.isHandled)
	assert.Nil(t, err)
	assert.False(t, flag)

	ClientSkipSecureVerify.isHandled = false
	ClientSkipSecureVerify.cliProfileParam = &common.InputParam{Value: "noProfileForSkipSecureVerify", HasParsed: true}
	flag, err = verificationSkpSecureVerify(false)
	assert.True(t, ClientSkipSecureVerify.isHandled)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	assert.False(t, flag)

	ClientSkipSecureVerify.command.Conf.CustomProfile = &config.Profile{CliSkipSecureVerify: util.TrueStr}
	ClientSkipSecureVerify.isHandled = false
	flag, err = verificationSkpSecureVerify(false)
	assert.True(t, ClientSkipSecureVerify.isHandled)
	assert.Nil(t, err)
	assert.True(t, flag)

	ClientSkipSecureVerify.isHandled = false
	ClientSkipSecureVerify.skipSecureVerifyParam = &common.InputParam{Value: util.FalseStr, HasParsed: true}
	util.Environment = "prod"
	flag, err = verificationSkpSecureVerify(false)
	assert.True(t, ClientSkipSecureVerify.isHandled)
	assert.Nil(t, err)
	assert.False(t, flag)

	ClientSkipSecureVerify.isHandled = false
	ClientSkipSecureVerify.skipSecureVerifyParam.Value = util.TrueStr
	util.Environment = "beta"
	flag, err = verificationSkpSecureVerify(false)
	assert.True(t, ClientSkipSecureVerify.isHandled)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INVALID_PARAMETER)))
	assert.False(t, flag)
}

func TestVerificationSkpSecureVerify_configure(t *testing.T) {
	ClientSkipSecureVerify = &CliSkipSecureVerify{}
	flag, err := verificationSkpSecureVerify(true)
	assert.Nil(t, err)
	assert.False(t, flag)

	ClientSkipSecureVerify.command = NewMiddleCommand(&config.Conf{}, nil)
	ClientSkipSecureVerify.command.SetAutoComplete(true)
	ClientSkipSecureVerify.command.Conf.GetErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	ClientSkipSecureVerify.isHandled = true
	flag, err = verificationSkpSecureVerify(true)
	assert.Nil(t, err)
	assert.False(t, flag)

	ClientSkipSecureVerify.isHandled = false
	flag, err = verificationSkpSecureVerify(true)
	assert.True(t, ClientSkipSecureVerify.isHandled)
	assert.Nil(t, err)
	assert.False(t, flag)

	ClientSkipSecureVerify.isHandled = false
	ClientSkipSecureVerify.cliProfileParam = &common.InputParam{Value: "noProfileForSkipSecureVerify", HasParsed: true}
	flag, err = verificationSkpSecureVerify(true)
	assert.True(t, ClientSkipSecureVerify.isHandled)
	assert.Nil(t, err)
	assert.False(t, flag)

	ClientSkipSecureVerify.command.Conf.CustomProfile = &config.Profile{CliSkipSecureVerify: util.TrueStr}
	ClientSkipSecureVerify.isHandled = false
	flag, err = verificationSkpSecureVerify(true)
	assert.True(t, ClientSkipSecureVerify.isHandled)
	assert.Nil(t, err)
	assert.True(t, flag)

	ClientSkipSecureVerify.isHandled = false
	ClientSkipSecureVerify.skipSecureVerifyParam = &common.InputParam{Value: util.FalseStr, HasParsed: true}
	util.Environment = "prod"
	flag, err = verificationSkpSecureVerify(true)
	assert.True(t, ClientSkipSecureVerify.isHandled)
	assert.Nil(t, err)
	assert.False(t, flag)

	ClientSkipSecureVerify.isHandled = false
	ClientSkipSecureVerify.skipSecureVerifyParam.Value = util.TrueStr
	util.Environment = "beta"
	flag, err = verificationSkpSecureVerify(true)
	assert.True(t, ClientSkipSecureVerify.isHandled)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INVALID_PARAMETER)))
	assert.False(t, flag)
}

func prepareCommandTest(paramMap common.InputParams, profile *config.Profile, profileNames ...string) (*Command, error) {
	var cmd *Command
	conf := &config.Conf{}
	conf.CreateConfiguration()
	if conf.GetErr != nil {
		return cmd, conf.GetErr
	}
	var err error
	for _, profileName := range profileNames {
		if err = config.ModifyProfile(conf.Configuration, profileName, paramMap); err != nil {
			return cmd, err
		}
	}
	cmd = NewMiddleCommand(conf, profile)
	return cmd, nil
}

func TestSetProfileForCommandByParam(t *testing.T) {
	ClientSkipSecureVerify = &CliSkipSecureVerify{command: NewMiddleCommand(&config.Conf{GetErr: util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}, nil)}
	flag, err := setProfileForCommandByParam()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	assert.True(t, flag)

	ClientSkipSecureVerify.cliProfileParam = &common.InputParam{Value: "setProfileForCommandByParam", HasParsed: true}
	flag, err = setProfileForCommandByParam()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	assert.False(t, flag)

	paramMap := common.InputParams{
		config.AccessKeyOldParam: &common.InputParam{Value: "TESTACCESSKEYVALUE01", HasParsed: true},
		config.SecretKeyOldParam: &common.InputParam{Value: "TESTSECRETACCESSKEYIDXXX01", HasParsed: true}}
	ClientSkipSecureVerify.command, err = prepareCommandTest(paramMap, nil, "setProfileForCommandByParam")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	flag, err = setProfileForCommandByParam()
	assert.Nil(t, err)
	assert.False(t, flag)

	ClientSkipSecureVerify.command.Conf.GetErr = util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))
	ClientSkipSecureVerify.cliProfileParam = nil
	flag, err = setProfileForCommandByParam()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName)))
	assert.True(t, flag)
}

func TestPromptProfilePriority(t *testing.T) {
	ClientSkipSecureVerify = &CliSkipSecureVerify{
		cliProfileParam: &common.InputParam{Value: "test"},
		profileParam:    &common.InputParam{ParamPosition: common.SysAndApiPosParam},
	}
	promptProfilePriority()
	assert.Equal(t, common.ApiPosParam, ClientSkipSecureVerify.profileParam.ParamPosition)
}
