// Copyright (c) Huawei Technologies Co., Ltd. 2022-2023. All rights reserved.
package model

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/util"
	"net/http"
	"testing"
	"time"
)

func TestSetServiceCustomOperation(t *testing.T) {
	cmd := NewCommand()
	cmd.Service = IamServer
	cmd.Operation = "KeystoneCreateUserTokenByPassword"
	cmd.SetServiceCustomOperation()
	assert.NotNil(t, cmd.HandleAfterRequest)

	cmd = NewCommand()
	cmd.Operation = "KeystoneValidateToken"
	cmd.SetServiceCustomOperation()
	assert.Nil(t, cmd.HandleAfterRequest)
}

func TestIamPrintToken(t *testing.T) {
	ctx := NewContext()
	ctx.Command.Output = &util.OutputInfo{OutputFormat: "raw", JsonFilterKey: config.JsonFilterOldParam, FilterExpression: "response_body.error_code"}
	result := `{"error_msg":"The throttling threshold has been reached: policy ip over ratelimit,limit:5,time:5 second","error_code":"APIGW.03test","request_id":"test"}`
	response := &http.Response{Header: map[string][]string{config.XAuthTokenOldParam: {"test"}}}
	IamPrintToken(result, response, ctx)
	ctx.Command.Output.FilterExpression = "response_header.X-Auth-Token"
	IamPrintToken(result, response, ctx)
	ctx.Command.Output.FilterExpression = "response_body.error_code,response_header.X-Auth-Token"
	IamPrintToken(result, response, ctx)
}

func TestSetTimeoutByCondition(t *testing.T) {
	ctx := NewContext()
	isConnectTimeoutFromCommand, err := setTimeoutByCondition(ctx, config.ConnectTimeoutOldParam)
	assert.Nil(t, err)
	assert.Len(t, isConnectTimeoutFromCommand.Value, 0)
	ctx.InputParams[config.ConnectTimeoutOldParam] = &common.InputParam{Value: "1", HasParsed: true}
	isConnectTimeoutFromCommand, err = setTimeoutByCondition(ctx, config.ConnectTimeoutOldParam)
	assert.Nil(t, err)
	assert.True(t, isConnectTimeoutFromCommand.Value != util.NullString)
	ctx.InputParams[config.ConnectTimeoutOldParam] = &common.InputParam{Value: "-1", HasParsed: true}
	_, err = setTimeoutByCondition(ctx, config.ConnectTimeoutOldParam)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, config.ConnectTimeoutOldParam, fmt.Sprintf("Min.: %d", config.MinTimeout))))
}

func parseInputParamToMapForTest(input []string) common.InputParams {
	params := common.InputParams{}
	for _, v := range input {
		paramKey, paramValue := GetParamDetail(v)
		params[paramKey] = &common.InputParam{Value: paramValue, HasParsed: true}
	}
	return params
}

func prepareAkSkProfilesForTest() (*Context, error) {
	var ctx *Context
	conf := &config.Conf{}
	conf.CreateConfiguration()
	if conf.GetErr != nil {
		return ctx, conf.GetErr
	}
	profileParam := common.InputParams{
		config.AccessKeyOldParam:      &common.InputParam{Value: "TESTAK", HasParsed: true},
		config.SecretKeyOldParam:      &common.InputParam{Value: "testSK", HasParsed: true},
		config.ReadTimeoutOldParam:    &common.InputParam{Value: "5", HasParsed: true},
		config.ConnectTimeoutOldParam: &common.InputParam{Value: "6", HasParsed: true},
	}
	err := config.ModifyProfile(conf.Configuration, "testTime01", profileParam)
	if err != nil {
		return ctx, err
	}
	profileParam[config.ReadTimeoutOldParam].Value = "7"
	profileParam[config.ConnectTimeoutOldParam].Value = "8"
	if err = config.ModifyProfile(conf.Configuration, "testTime02", profileParam); err != nil {
		return ctx, err
	}
	return NewMiddleContext(conf, nil), nil
}

func TestCheckTimeoutParams(t *testing.T) {
	ctx := NewContext()
	ctx.InputParams = parseInputParamToMapForTest([]string{"--cli-profile=testTime", "--read-timeout=1", "--connect-timeout=2"})
	err := CheckTimeoutParams(ctx)
	assert.Nil(t, err)
	assert.Equal(t, 1*time.Second, config.TimeoutMap[config.ReadTimeoutOldParam])
	assert.Equal(t, 2*time.Second, config.TimeoutMap[config.ConnectTimeoutOldParam])

	ctx.InputParams = parseInputParamToMapForTest([]string{"--cli-read-timeout=3", "--cli-connect-timeout=4"})
	ctx.Command.Conf = &config.Conf{}
	err = CheckTimeoutParams(ctx)
	assert.Nil(t, err)
	assert.Equal(t, 3*time.Second, config.TimeoutMap[config.ReadTimeoutOldParam])
	assert.Equal(t, 4*time.Second, config.TimeoutMap[config.ConnectTimeoutOldParam])

	cmd := []string{"--read-timeout=1", "--connect-timeout=2", "--cli-read-timeout=3", "--cli-connect-timeout=4"}
	ctx.InputParams = parseInputParamToMapForTest(cmd)
	ctx.Command.Conf.CustomProfile = nil
	err = CheckTimeoutParams(ctx)
	assert.Nil(t, err)
	assert.Equal(t, 3*time.Second, config.TimeoutMap[config.ReadTimeoutOldParam])
	assert.Equal(t, 4*time.Second, config.TimeoutMap[config.ConnectTimeoutOldParam])

	ctx, err = prepareAkSkProfilesForTest()
	assert.Nil(t, err)
	ctx.InputParams = parseInputParamToMapForTest([]string{"--profile=testTime01", "--cli-read-timeout=3", "--cli-connect-timeout=4"})
	ctx.Command.Conf.CustomProfile = nil
	err = CheckTimeoutParams(ctx)
	assert.Nil(t, err)
	assert.Equal(t, 3*time.Second, config.TimeoutMap[config.ReadTimeoutOldParam])
	assert.Equal(t, 4*time.Second, config.TimeoutMap[config.ConnectTimeoutOldParam])

	ctx.InputParams = common.InputParams{config.ProfileOldParam: &common.InputParam{Value: "testTime01", HasParsed: true}}
	ctx.Command.Conf.CustomProfile = nil
	err = CheckTimeoutParams(ctx)
	assert.Nil(t, err)
	assert.Equal(t, 5*time.Second, config.TimeoutMap[config.ReadTimeoutOldParam])
	assert.Equal(t, 6*time.Second, config.TimeoutMap[config.ConnectTimeoutOldParam])

	ctx.InputParams = parseInputParamToMapForTest([]string{"--profile=testTime01", "--cli-profile=testTime02"})
	ctx.Command.Conf.CustomProfile = nil
	err = CheckTimeoutParams(ctx)
	assert.Nil(t, err)
	assert.Equal(t, 7*time.Second, config.TimeoutMap[config.ReadTimeoutOldParam])
	assert.Equal(t, 8*time.Second, config.TimeoutMap[config.ConnectTimeoutOldParam])
}
