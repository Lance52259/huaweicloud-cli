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
	err := CheckParamLen(AccessKeyOldParam, AccessKeyOldParam, []byte("xx"))
	assert.Nil(t, err)
	err = CheckParamLen(SecretKeyOldParam, SecretKeyOldParam, []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)

	err = CheckParamLen(AccessKeyOldParam, AccessKeyOldParam, []byte("TESTACCESSKEYIDVALUE1"))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIGURE_PARAM_ERROR, AccessKeyOldParam, "20")))
	err = CheckParamLen(SecretKeyOldParam, SecretKeyOldParam, []byte("testSecretAccessKeyIdValueOfNormalLength1"))
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIGURE_PARAM_ERROR, SecretKeyOldParam, "40")))
}

func TestCheckRetryCount(t *testing.T) {
	value, err := CheckRetryCount(RetryCountParam, &common.InputParam{Value: "1", HasParsed: true})
	assert.Equal(t, 1, value)
	assert.Nil(t, err)
	value, err = CheckRetryCount(RetryCountParam, &common.InputParam{Value: "6", HasParsed: true})
	assert.Equal(t, 6, value)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCountParam, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))
	value, err = CheckRetryCount(RetryCountOldParam, &common.InputParam{Value: "aa", HasParsed: true})
	assert.Equal(t, 0, value)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCountOldParam, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))
}

func TestIsValidRetryCount(t *testing.T) {
	err := IsValidRetryCount(RetryCountParam, 1)
	assert.Nil(t, err)
	err = IsValidRetryCount(RetryCountParam, 6)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCountParam, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))
	err = IsValidRetryCount(RetryCountOldParam, -1)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCountOldParam, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))
}

func TestAllParamForAkSkExist(t *testing.T) {
	inputParams := common.InputParams{}
	err := AllParamForAkSkExist(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AccessKeyParam+util.Comma+SecretKeyParam))))

	inputParams[AccessKeyOldParam] = &common.InputParam{Value: "test", HasParsed: true}
	err = AllParamForAkSkExist(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AccessKeyOldParam+util.Comma+SecretKeyParam)))

	inputParams[AccessKeyParam] = &common.InputParam{Value: "test", HasParsed: true}
	err = AllParamForAkSkExist(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AccessKeyParam+util.Comma+SecretKeyParam))))

	inputParams[SecretKeyParam] = &common.InputParam{Value: "test", HasParsed: true}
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
