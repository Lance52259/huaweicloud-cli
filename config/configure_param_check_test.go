// Copyright (c) Huawei Technologies Co., Ltd. 2021-2023. All rights reserved.
package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"testing"
)

func TestCheckAKSKLen(t *testing.T) {
	err := CheckParamLen(AccessKey, AccessKey, []byte("xx"))
	assert.Nil(t, err)
	err = CheckParamLen(SecretKey, SecretKey, []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)

	err = CheckParamLen(AccessKey, AccessKey, []byte("TESTACCESSKEYIDVALUE1"))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIGURE_PARAM_ERROR, AccessKey, "20")))
	err = CheckParamLen(SecretKey, SecretKey, []byte("testSecretAccessKeyIdValueOfNormalLength1"))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIGURE_PARAM_ERROR, SecretKey, "40")))
}

func TestCheckRetryCount(t *testing.T) {
	value, err := CheckRetryCount(RetryCountWithCli, &common.InputParam{Value: "1", HasParsed: true})
	assert.Equal(t, 1, value)
	assert.Nil(t, err)
	value, err = CheckRetryCount(RetryCountWithCli, &common.InputParam{Value: "6", HasParsed: true})
	assert.Equal(t, 6, value)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCountWithCli, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))
	value, err = CheckRetryCount(RetryCount, &common.InputParam{Value: "aa", HasParsed: true})
	assert.Equal(t, 0, value)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCount, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))
}

func TestIsValidRetryCount(t *testing.T) {
	err := IsValidRetryCount(RetryCountWithCli, 1)
	assert.Nil(t, err)
	err = IsValidRetryCount(RetryCountWithCli, 6)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCountWithCli, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))
	err = IsValidRetryCount(RetryCount, -1)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCount, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))
}

func TestAllParamForAkSkExist(t *testing.T) {
	inputParams := common.InputParams{}
	err := AllParamForAkSkExist(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AccessKeyWithCli+util.Comma+SecretKeyWithCli))))

	inputParams[AccessKey] = &common.InputParam{Value: "test", HasParsed: true}
	err = AllParamForAkSkExist(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AccessKey+util.Comma+SecretKeyWithCli)))

	inputParams[AccessKeyWithCli] = &common.InputParam{Value: "test", HasParsed: true}
	err = AllParamForAkSkExist(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AccessKeyWithCli+util.Comma+SecretKeyWithCli))))

	inputParams[SecretKeyWithCli] = &common.InputParam{Value: "test", HasParsed: true}
	err = AllParamForAkSkExist(inputParams)
	assert.Nil(t, err)
}

func TestAllParamForSsoExist(t *testing.T) {
	inputParams := common.InputParams{SsoStartUrl: &common.InputParam{Value: "test", HasParsed: true}}
	err := AllParamForSsoExist(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, SsoStartUrl+util.Comma+SsoRegion))))

	inputParams[SsoRegion] = &common.InputParam{Value: "test", HasParsed: true}
	err = AllParamForSsoExist(inputParams)
	assert.Nil(t, err)
}

func TestAllParamForAgExist(t *testing.T) {
	inputParams := common.InputParams{
		AgDomainId: &common.InputParam{Value: "test", HasParsed: true},
	}
	err := AllParamForAgExist(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName)))

	inputParams[SourceProfile] = &common.InputParam{Value: "test", HasParsed: true}
	err = AllParamForAgExist(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile)))

	inputParams[AgName] = &common.InputParam{Value: "test", HasParsed: true}
	err = AllParamForAgExist(inputParams)
	assert.Nil(t, err)
}
