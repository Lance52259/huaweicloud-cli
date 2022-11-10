// Copyright (c) Huawei Technologies Co., Ltd. 2022-2022. All rights reserved.
package model

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"net/http"
	"testing"
	"time"
)

func TestSetServiceCustomOperation(t *testing.T) {
	cmd := Command{Operation: "KeystoneCreateUserTokenByPassword"}
	cmd.SetServiceCustomOperation()
	assert.NotNil(t, cmd.HandleAfterRequest)

	cmd = Command{Operation: "KeystoneValidateToken"}
	cmd.SetServiceCustomOperation()
	assert.Nil(t, cmd.HandleAfterRequest)
}

func TestIamPrintToken(t *testing.T) {
	ctx := InitializeNewCLIContext()
	ctx.Command.Output = &util.OutputInfo{OutputFormat: "raw", JsonFilterKey: "json-filter", FilterExpression: "response_body.error_code"}
	result := "{\"error_msg\":\"The throttling threshold has been reached: policy ip over ratelimit,limit:5,time:5 second\",\"error_code\":\"APIGW.03test\",\"request_id\":\"test\"}"
	response := &http.Response{Header: map[string][]string{config.XAuthToken: {"test"}}}
	IamPrintToken(result, response, ctx)
	ctx.Command.Output.FilterExpression = "response_header.X-Auth-Token"
	IamPrintToken(result, response, ctx)
	ctx.Command.Output.FilterExpression = "response_body.error_code,response_header.X-Auth-Token"
	IamPrintToken(result, response, ctx)
}

func TestSetTimeoutByCondition(t *testing.T) {
	context := InitializeNewCLIContext()
	isConnectTimeoutFromCommand, err := setTimeoutByCondition(context, config.ConnectTimeout)
	assert.Nil(t, err)
	assert.Len(t, isConnectTimeoutFromCommand.Value, 0)
	context.InputParams[config.ConnectTimeout] = &meta.InputParamValue{Value: "1", HasParsed: true}
	isConnectTimeoutFromCommand, err = setTimeoutByCondition(context, config.ConnectTimeout)
	assert.Nil(t, err)
	assert.True(t, isConnectTimeoutFromCommand.Value != util.NullString)
	context.InputParams[config.ConnectTimeout] = &meta.InputParamValue{Value: "-1", HasParsed: true}
	_, err = setTimeoutByCondition(context, config.ConnectTimeout)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, config.ConnectTimeout, fmt.Sprintf("Min.: %d", config.MinTimeout))))
}

func parseInputParamToMapForTest(input []string) meta.InputParams {
	params := meta.InputParams{}
	for _, v := range input {
		paramKey, paramValue := GetParamDetail(v)
		params[paramKey] = &meta.InputParamValue{Value: paramValue, HasParsed: true}
	}
	return params
}

func prepareAkSkProfileForTest() (*config.Configuration, error) {
	cmd := []string{util.ParamPrefix + config.ProfileFieldWithCli + util.EqualSign + "testTime01", util.ParamPrefix + config.AccessKey + util.EqualSign + "TESTAK", util.ParamPrefix + config.SecretKey + util.EqualSign + "testSK", util.ParamPrefix + config.ReadTimeout + util.EqualSign + "5", util.ParamPrefix + config.ConnectTimeout + util.EqualSign + "6"}
	inputParams := parseInputParamToMapForTest(cmd)
	configuration, err := config.CreateConfiguration()
	if err != nil {
		return nil, err
	}
	err = config.ModifyConfiguration(configuration, "testTime01", inputParams)
	if err != nil {
		return nil, err
	}
	cmd = []string{util.ParamPrefix + config.ProfileFieldWithCli + util.EqualSign + "testTime02", util.ParamPrefix + config.AccessKey + util.EqualSign + "TESTAK", util.ParamPrefix + config.SecretKey + util.EqualSign + "testSK", util.ParamPrefix + config.ReadTimeout + util.EqualSign + "7", util.ParamPrefix + config.ConnectTimeout + util.EqualSign + "8"}
	inputParams = parseInputParamToMapForTest(cmd)
	err = config.ModifyConfiguration(configuration, "testTime02", inputParams)
	if err != nil {
		return nil, err
	}
	return configuration, err
}

func TestCheckTimeoutParams(t *testing.T) {
	context := InitializeNewCLIContext()
	context.InputParams = parseInputParamToMapForTest([]string{"--cli-profile=testTime", "--read-timeout=1", "--connect-timeout=2"})
	err := CheckTimeoutParams(context)
	assert.Nil(t, err)
	assert.Equal(t, 1*time.Second, config.TimeoutMap[config.ReadTimeout])
	assert.Equal(t, 2*time.Second, config.TimeoutMap[config.ConnectTimeout])

	context.InputParams = parseInputParamToMapForTest([]string{"--cli-read-timeout=3", "--cli-connect-timeout=4"})
	context.Command.Conf.CustomProfile = nil
	err = CheckTimeoutParams(context)
	assert.Nil(t, err)
	assert.Equal(t, 3*time.Second, config.TimeoutMap[config.ReadTimeout])
	assert.Equal(t, 4*time.Second, config.TimeoutMap[config.ConnectTimeout])

	cmd := []string{"--read-timeout=1", "--connect-timeout=2", "--cli-read-timeout=3", "--cli-connect-timeout=4"}
	context.InputParams = parseInputParamToMapForTest(cmd)
	context.Command.Conf.CustomProfile = nil
	err = CheckTimeoutParams(context)
	assert.Nil(t, err)
	assert.Equal(t, 3*time.Second, config.TimeoutMap[config.ReadTimeout])
	assert.Equal(t, 4*time.Second, config.TimeoutMap[config.ConnectTimeout])

	configuration, err := prepareAkSkProfileForTest()
	assert.Nil(t, err)
	context.Command.Conf.Configuration = configuration
	context.InputParams = parseInputParamToMapForTest([]string{"--profile=testTime01", "--cli-read-timeout=3", "--cli-connect-timeout=4"})
	context.Command.Conf.CustomProfile = nil
	err = CheckTimeoutParams(context)
	assert.Nil(t, err)
	assert.Equal(t, 3*time.Second, config.TimeoutMap[config.ReadTimeout])
	assert.Equal(t, 4*time.Second, config.TimeoutMap[config.ConnectTimeout])

	context.InputParams = meta.InputParams{config.ProfileField: &meta.InputParamValue{Value: "testTime01", HasParsed: true}}
	context.Command.Conf.CustomProfile = nil
	err = CheckTimeoutParams(context)
	assert.Nil(t, err)
	assert.Equal(t, 5*time.Second, config.TimeoutMap[config.ReadTimeout])
	assert.Equal(t, 6*time.Second, config.TimeoutMap[config.ConnectTimeout])

	context.InputParams = parseInputParamToMapForTest([]string{"--profile=testTime01", "--cli-profile=testTime02"})
	context.Command.Conf.CustomProfile = nil
	err = CheckTimeoutParams(context)
	assert.Nil(t, err)
	assert.Equal(t, 7*time.Second, config.TimeoutMap[config.ReadTimeout])
	assert.Equal(t, 8*time.Second, config.TimeoutMap[config.ConnectTimeout])
}
