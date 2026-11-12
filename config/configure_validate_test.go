// Copyright (c) 2026 Huawei Technologies Co., Ltd.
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
	value, err := CheckRetryCount(CliRetryCount, &common.InputParam{Value: "1", HasParsed: true})
	assert.Equal(t, 1, value)
	assert.Nil(t, err)
	value, err = CheckRetryCount(CliRetryCount, &common.InputParam{Value: "6", HasParsed: true})
	assert.Equal(t, 6, value)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, CliRetryCount, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))
	value, err = CheckRetryCount(RetryCountOldParam, &common.InputParam{Value: "aa", HasParsed: true})
	assert.Equal(t, 0, value)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCountOldParam, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))
}

func TestIsValidRetryCount(t *testing.T) {
	err := IsValidRetryCount(CliRetryCount, 1)
	assert.Nil(t, err)
	err = IsValidRetryCount(CliRetryCount, 6)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, CliRetryCount, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))
	err = IsValidRetryCount(RetryCountOldParam, -1)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCountOldParam, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))
}

func TestCheckNewSet_SsoModeMissingParameter(t *testing.T) {
	paramMap := common.InputParams{CliSsoStartUrl: &common.InputParam{Value: "test", HasParsed: true}}
	err := checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, CliSsoStartUrl+util.Comma+CliSsoRegion)))
}

func TestCheckNewSet_Sso(t *testing.T) {
	paramMap := common.InputParams{CliSsoStartUrl: &common.InputParam{Value: "test", HasParsed: true},
		CliSsoRegion: &common.InputParam{Value: "test", HasParsed: true}}
	err := checkNewSet(paramMap)
	assert.Nil(t, err)
}

func TestCheckNewSet_NoSsoParamButModeIsSso(t *testing.T) {
	paramMap := common.InputParams{
		CliAgDomainId: &common.InputParam{Value: "test_ag_domain_id", HasParsed: true},
		CliAgName:     &common.InputParam{Value: "test_ag_name", HasParsed: true},
		ModeOldParam:  &common.InputParam{Value: string(common.Sso), HasParsed: true}}
	err := checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(common.Sso), CliSsoStartUrl+util.Comma+CliSsoRegion)))
}

func TestCheckNewSet_MissingAkSkParameterAndModeIsToken(t *testing.T) {
	paramMap := common.InputParams{
		CliProfile:       &common.InputParam{Value: "test", HasParsed: true},
		CliMode:          &common.InputParam{Value: string(common.XAuthToken), HasParsed: true},
		CliSecurityToken: &common.InputParam{Value: "testSecurityToken", HasParsed: true},
		CliXAuthToken:    &common.InputParam{Value: "XAuthToken", HasParsed: true},
	}
	err := checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		CliAccessKey+util.Comma+CliSecretKey+util.Comma+CliSecurityToken)))
}

func TestCheckNewSet_NoAuthParam(t *testing.T) {
	paramMap := common.InputParams{}
	err := checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_OR_TOKEN_MUST_ERROR,
		util.BracketJoined([]string{string(common.AkSk), string(common.Sso), string(common.AssumeRole)}))))
}

func TestCheckNewSet_AgencyModeMissingParameter(t *testing.T) {
	paramMap := common.InputParams{CliAgDomainId: &common.InputParam{Value: "testDomainIdValueForNormalLength", HasParsed: true}}
	err := checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		CliAgDomainId+util.RefSeparator+CliAgDomainName+util.Comma+CliAgName)))
}

func TestCheckNewSet_AssumeRoleMode(t *testing.T) {
	paramMap := common.InputParams{
		CliAgDomainId:    &common.InputParam{Value: "testDomainIdValueForNormalLength", HasParsed: true},
		CliAgName:        &common.InputParam{Value: "test", HasParsed: true},
		CliSourceProfile: &common.InputParam{Value: "test", HasParsed: true}}
	err := checkNewSet(paramMap)
	assert.Nil(t, err)
	assert.Equal(t, string(common.AssumeRole), paramMap[CliMode].Value)
}

func TestCheckNewSet_AgencyModeNoParameter(t *testing.T) {
	paramMap := common.InputParams{ModeOldParam: &common.InputParam{Value: string(common.Agency), HasParsed: true}}
	err := checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		string(common.Agency), CliAgDomainId+util.RefSeparator+CliAgDomainName+util.Comma+CliAgName+util.Comma+CliSourceProfile)))
}

func TestCheckNewSet_AssumeRoleModeNoParameter(t *testing.T) {
	paramMap := common.InputParams{ModeOldParam: &common.InputParam{Value: string(common.AssumeRole), HasParsed: true}}
	err := checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		string(common.AssumeRole), CliAgDomainId+util.RefSeparator+CliAgDomainName+util.Comma+CliAgName+util.Comma+CliSourceProfile)))
}

func TestCheckNewSet_AkSkModeMissingParameter(t *testing.T) {
	paramMap := common.InputParams{CliAccessKey: &common.InputParam{Value: "TestAK", HasParsed: true}}
	err := checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		CliAccessKey+util.Comma+CliSecretKey)))
}

func TestCheckNewSet_AkSkMode(t *testing.T) {
	paramMap := common.InputParams{
		CliAccessKey: &common.InputParam{Value: "TestAK", HasParsed: true},
		CliSecretKey: &common.InputParam{Value: "TestSK", HasParsed: true}}
	err := checkNewSet(paramMap)
	assert.Nil(t, err)
	assert.Equal(t, string(common.AkSk), paramMap[CliMode].Value)
}

func TestCheckNewSet_AkSkModeNoParameter(t *testing.T) {
	paramMap := common.InputParams{ModeOldParam: &common.InputParam{Value: string(common.AkSk), HasParsed: true}}
	err := checkNewSet(paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		string(common.AkSk), CliAccessKey+util.Comma+CliSecretKey)))
}

func TestCheckNewSet_TokenMode(t *testing.T) {
	paramMap := common.InputParams{CliXAuthToken: &common.InputParam{Value: "TestToken", HasParsed: true}}
	err := checkNewSet(paramMap)
	assert.Nil(t, err)
	assert.Equal(t, string(common.XAuthToken), paramMap[CliMode].Value)
}

func TestCheckNewSet_TokenModeNoParameter(t *testing.T) {
	paramMap := common.InputParams{CliMode: &common.InputParam{Value: string(common.XAuthToken), HasParsed: true}}
	util.EqualError(t, checkNewSet(paramMap), fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		string(common.XAuthToken), CliXAuthToken)))
}

func TestCheckNewSet_EcsAgencyMode(t *testing.T) {
	paramMap := common.InputParams{CliMode: &common.InputParam{Value: string(common.EcsAgency), HasParsed: true}}
	err := checkNewSet(paramMap)
	assert.Nil(t, err)
	assert.Equal(t, string(common.EcsAgency), paramMap[CliMode].Value)
}

func TestAllParamForAkSkExist(t *testing.T) {
	inputParams := common.InputParams{}
	err := AllParamForAkSkExist(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, CliAccessKey+util.Comma+CliSecretKey))))

	inputParams[AccessKeyOldParam] = &common.InputParam{Value: "test", HasParsed: true}
	err = AllParamForAkSkExist(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AccessKeyOldParam+util.Comma+CliSecretKey)))

	inputParams[CliAccessKey] = &common.InputParam{Value: "test", HasParsed: true}
	err = AllParamForAkSkExist(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, CliAccessKey+util.Comma+CliSecretKey))))

	inputParams[CliSecretKey] = &common.InputParam{Value: "test", HasParsed: true}
	err = AllParamForAkSkExist(inputParams)
	assert.Nil(t, err)
}

func TestAllParamForSsoExist(t *testing.T) {
	inputParams := common.InputParams{CliSsoStartUrl: &common.InputParam{Value: "test", HasParsed: true}}
	err := AllParamForSsoExist(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, CliSsoStartUrl+util.Comma+CliSsoRegion))))

	inputParams[CliSsoRegion] = &common.InputParam{Value: "test", HasParsed: true}
	err = AllParamForSsoExist(inputParams)
	assert.Nil(t, err)
}

func TestAllParamForAgExist(t *testing.T) {
	inputParams := common.InputParams{
		CliAgDomainId: &common.InputParam{Value: "test", HasParsed: true},
	}
	err := AllParamForAgExist(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, CliAgDomainId+util.RefSeparator+CliAgDomainName+util.Comma+CliAgName)))

	inputParams[CliSourceProfile] = &common.InputParam{Value: "test", HasParsed: true}
	err = AllParamForAgExist(inputParams)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, CliAgDomainId+util.RefSeparator+CliAgDomainName+util.Comma+CliAgName+util.Comma+CliSourceProfile)))

	inputParams[CliAgName] = &common.InputParam{Value: "test", HasParsed: true}
	err = AllParamForAgExist(inputParams)
	assert.Nil(t, err)
}

func TestIsKeyEmpty(t *testing.T) {
	paramMap := make(map[string]string)
	paramMap[ProfileOldParam] = "test"
	paramMap[ModeOldParam] = string(common.AkSk)
	result := IsKeyEmpty(paramMap, ModeOldParam)
	assert.False(t, result)
	result = IsKeyEmpty(paramMap, OutputRowsOldParam)
	assert.True(t, result)
}

func TestGetReservedParamValueAndWarning(t *testing.T) {
	testParams := common.InputParams{
		CliProfile:      &common.InputParam{Value: "custom.testCustom", HasParsed: true},
		ProfileOldParam: &common.InputParam{Value: "testCustom", HasParsed: true},
	}
	paramKey, paramValue := GetReservedParamValueAndWarning(testParams, ProfileOldParam)
	assert.Equal(t, CliProfile, paramKey)
	assert.Equal(t, "custom.testCustom", paramValue.Value)

	testParams = common.InputParams{
		CliProfile:     &common.InputParam{Value: "custom.testCustom", HasParsed: true},
		RegionOldParam: &common.InputParam{Value: "testCustom", HasParsed: true},
	}
	paramKey, paramValue = GetReservedParamValueAndWarning(testParams, RegionOldParam)
	assert.Equal(t, RegionOldParam, paramKey)
	assert.Equal(t, "testCustom", paramValue.Value)

	paramKey, paramValue = GetReservedParamValueAndWarning(testParams, ProjectIdOldParam)
	assert.Equal(t, util.NullString, paramKey)
	assert.Equal(t, util.NullString, paramValue.Value)

	paramKey, paramValue = GetReservedParamValueAndWarning(testParams, ProfileOldParam)
	assert.Equal(t, CliProfile, paramKey)
	assert.Equal(t, "custom.testCustom", paramValue.Value)
}

func TestGetReservedParamAndDeleteRedundant(t *testing.T) {
	testParams := common.InputParams{
		CliProfile:      &common.InputParam{Value: "custom.testCustom", HasParsed: true},
		ProfileOldParam: &common.InputParam{Value: "testCustom", HasParsed: true},
	}
	paramKey, paramValue := GetReservedParamAndDeleteRedundant(testParams, ProfileOldParam)
	assert.Equal(t, CliProfile, paramKey)
	assert.Equal(t, "custom.testCustom", paramValue.Value)
	assert.Len(t, testParams, 1)
}
