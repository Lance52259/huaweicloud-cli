// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"strconv"
	"testing"
	"time"
)

var paramMap = meta.InputParams{
	ProfileField:    &meta.InputParamValue{Value: "test", HasParsed: true},
	Mode:            &meta.InputParamValue{Value: string(meta.AkSk), HasParsed: true},
	AccessKey:       &meta.InputParamValue{Value: "TESTACCESSKEYIDVALUE", HasParsed: true},
	SecretKey:       &meta.InputParamValue{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true},
	Region:          &meta.InputParamValue{Value: "cn-north-1", HasParsed: true},
	SystemProjectId: &meta.InputParamValue{Value: "testProjectIdValueOfNormalLength", HasParsed: true},
}

func TestProfile_IsValid(t *testing.T) {
	p := &Profile{ProfileName: "test", AccessKeyId: "AccessKeyId", SecretAccessKey: "SecretAccessKey"}
	err := p.IsValid()
	assert.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_CONFIG_PROFILE_INVALID_ERROR, p.ProfileName, util.CliShortName, p.ProfileName))

	p.AuthMode = meta.AkSk
	err = p.IsValid()
	assert.Nil(t, err)

	p = &Profile{AuthMode: meta.AkSk, AccessKeyId: "AccessKeyId"}
	err = p.IsValid()
	assert.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName, string(meta.AkSk), AccessKeyWithCli+util.Comma+SecretKeyWithCli))

	p = &Profile{AuthMode: meta.AkSk, SecretAccessKey: "SecretAccessKey"}
	err = p.IsValid()
	assert.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName, string(meta.AkSk), AccessKeyWithCli+util.Comma+SecretKeyWithCli))

	p = &Profile{AuthMode: meta.XAuthToken, XAuthToken: "XAuthToken"}
	err = p.IsValid()
	assert.Nil(t, err)

	p = &Profile{AuthMode: meta.XAuthToken}
	err = p.IsValid()
	assert.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName, string(meta.XAuthToken), XAuthTokenWithCli))

	p = &Profile{AuthMode: meta.ObsAkSk}
	err = p.IsValid()
	assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, ModeWithCli, util.BracketSliceToString(ModeList)))

	p = &Profile{AuthMode: meta.Agency}
	err = p.IsValid()
	assert.EqualError(t, err, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName, string(meta.Agency), AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile))

	p = &Profile{AuthMode: meta.Agency, AgencyDomainName: "test", AgencyName: "test01", SourceProfile: "test"}
	err = p.IsValid()
	assert.Nil(t, err)

	p = &Profile{AuthMode: meta.EcsAgency}
	err = p.IsValid()
	assert.Nil(t, err)

	p = &Profile{AccessKeyId: "AccessKeyId", SecretAccessKey: "SecretAccessKey"}
	err = p.IsValid()
	assert.NotNil(t, err)
}

func TestProfile_GetEncryptToken(t *testing.T) {
	paramMap := meta.InputParams{
		ProfileField: &meta.InputParamValue{Value: "test", HasParsed: true},
		XAuthToken:   &meta.InputParamValue{Value: "1", HasParsed: true},
		Mode:         &meta.InputParamValue{Value: string(meta.XAuthToken), HasParsed: true},
	}
	customProfile, err := createCustomProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err := customProfile.GetEncryptToken()
	assert.Nil(t, err)
	assert.Equal(t, "1", string(token))
}

func TestProfile_GetEncryptSecurityToken(t *testing.T) {
	paramMap := meta.InputParams{
		ProfileFieldWithCli:    &meta.InputParamValue{Value: "test", HasParsed: true},
		ModeWithCli:            &meta.InputParamValue{Value: string(meta.XAuthToken), HasParsed: true},
		SecurityTokenWithCli:   &meta.InputParamValue{Value: "testSecurityToken", HasParsed: true},
		XAuthTokenWithCli:      &meta.InputParamValue{Value: "XAuthToken", HasParsed: true},
		RegionWithCli:          &meta.InputParamValue{Value: "cn-north-1", HasParsed: true},
		SystemProjectIdWithCli: &meta.InputParamValue{Value: "testProjectIdValueOfNormalLength", HasParsed: true},
	}
	configuration, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = ModifyConfiguration(configuration, "test", paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, AccessKeyWithCli+util.Comma+SecretKeyWithCli+util.Comma+SecurityTokenWithCli)))

	paramMap[AccessKeyWithCli] = &meta.InputParamValue{Value: "TESTACCESSKEYIDVALUE", HasParsed: true}
	paramMap[SecretKeyWithCli] = &meta.InputParamValue{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true}
	err = ModifyConfiguration(configuration, "test", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &Conf{Configuration: configuration}
	err = GetProfile(conf, paramMap[ProfileFieldWithCli].Value)
	assert.Nil(t, err)
	st, err := conf.CustomProfile.GetEncryptSecurityToken()
	assert.Nil(t, err)
	assert.Equal(t, paramMap[SecurityTokenWithCli].Value, string(st))
}

func TestProfile_IsAKSKValid(t *testing.T) {
	p := &Profile{
		ProfileName:     "test",
		AuthMode:        meta.AkSk,
		AccessKeyId:     "AccessKeyId",
		SecretAccessKey: "SecretAccessKey",
		Region:          "cn-north-1",
	}
	assert.True(t, p.IsAKSKValid())
}

func TestProfile_GetEncryptSecretAccessKey(t *testing.T) {
	customProfile, err := createCustomProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk, err := customProfile.GetEncryptSecretAccessKey()
	assert.Nil(t, err)
	assert.Equal(t, paramMap[SecretKey].Value, string(sk))

	customProfile.SecretAccessKey = util.NullString
	sk, err = customProfile.GetEncryptSecretAccessKey()
	assert.Nil(t, err)
	assert.Nil(t, sk)

	customProfile.SecretAccessKey = "TestTheText"
	_, err = customProfile.GetEncryptSecretAccessKey()
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR, util.CliShortName))
}

func TestProfile_GetEncryptAccessKeyId(t *testing.T) {
	customProfile, err := createCustomProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, err := customProfile.GetEncryptAccessKeyId()
	assert.Nil(t, err)
	assert.Equal(t, paramMap[AccessKey].Value, string(ak))
	util.RemovePath(meta.ConfigPath)
	customProfile.AccessKeyId = util.NullString
	ak, err = customProfile.GetEncryptAccessKeyId()
	assert.Nil(t, err)
	assert.Nil(t, ak)
}

func TestProfile_SetEncryptSecretAccessKey(t *testing.T) {
	customProfile, err := createCustomProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = customProfile.SetEncryptAkAndSk(AccessKey, SecretKey, []byte("TESTACCESSKEYIDVALUE"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	sK, err := customProfile.GetEncryptSecretAccessKey()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sK))
}

func createCustomProfileForTest(paramMap meta.InputParams) (*Profile, error) {
	conf := &Conf{}
	err := createConfigForTest(conf, paramMap)
	if err != nil {
		return nil, nil
	}
	err = GetProfile(conf, paramMap[ProfileField].Value)
	if err != nil {
		return nil, nil
	}
	return conf.CustomProfile, err
}

func TestProfile_SetEncryptAccessKeyId(t *testing.T) {
	customProfile, err := createCustomProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = customProfile.SetEncryptAkAndSk(AccessKey, SecretKey, []byte("TESTACCESSKEYVALUE01"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK, err := customProfile.GetEncryptAccessKeyId()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYVALUE01", string(aK))
}

func TestProfile_setEncryptSecurityToken(t *testing.T) {
	paramMap := meta.InputParams{
		ProfileField:    &meta.InputParamValue{Value: "test", HasParsed: true},
		Mode:            &meta.InputParamValue{Value: string(meta.AkSk), HasParsed: true},
		SecurityToken:   &meta.InputParamValue{Value: "testSecurityToken", HasParsed: true},
		Region:          &meta.InputParamValue{Value: "cn-north-1", HasParsed: true},
		AccessKey:       &meta.InputParamValue{Value: "TESTACCESSKEYIDVALUE", HasParsed: true},
		SecretKey:       &meta.InputParamValue{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true},
		SystemProjectId: &meta.InputParamValue{Value: "testProjectIdValueOfNormalLength", HasParsed: true},
	}
	customProfile, err := createCustomProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st, err := customProfile.GetEncryptSecurityToken()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testSecurityToken", string(st))
	err = customProfile.SetEncryptSecurityToken(SecurityToken, []byte("testSecurityToken1"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st, err = customProfile.GetEncryptSecurityToken()
	assert.Nil(t, err)
	assert.Equal(t, "testSecurityToken1", string(st))
}

func TestProfile_SetEncryptToken(t *testing.T) {
	paramMap := meta.InputParams{
		ProfileField: &meta.InputParamValue{Value: "test", HasParsed: true},
		Mode:         &meta.InputParamValue{Value: string(meta.XAuthToken), HasParsed: true},
		XAuthToken:   &meta.InputParamValue{Value: "token", HasParsed: true},
	}
	customProfile, err := createCustomProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	err = customProfile.SetEncryptToken(XAuthToken, []byte("tokenNew"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err := customProfile.GetEncryptToken()
	assert.Nil(t, err)
	assert.Equal(t, "tokenNew", string(token))
}

func TestSetExpiredTime(t *testing.T) {
	profile := Profile{ProfileName: DefaultProfile}
	profile.setExpiredTime(time.Now().Format(time.RFC3339Nano))
	time.Sleep(time.Nanosecond)
	assert.True(t, time.Now().Format(time.RFC3339Nano) > profile.ExpiresAt)
}

func TestSetDomainId(t *testing.T) {
	profile := Profile{ProfileName: DefaultProfile}
	err := profile.SetDomainId(DomainId, "testDomainIdValueForNormalLength")
	assert.Nil(t, err)
	assert.Equal(t, "testDomainIdValueForNormalLength", profile.DomainId)
	err = profile.SetDomainId(DomainId, "123")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, DomainId, util.GetSupportUrl(util.AuthSupport))))
	util.Environment = "ecloud"
	err = profile.SetDomainId(DomainId, "123")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR_FOR_ECLOUD, DomainId)))
	util.Environment = "beta"
}

func TestSetReadTimeout(t *testing.T) {
	profile := Profile{ProfileName: DefaultProfile}
	err := profile.setReadTimeout(ReadTimeout, util.NullString)
	assert.Nil(t, err)
	assert.Equal(t, DefaultReadTimeout, profile.ReadTimeout)

	err = profile.setReadTimeout(ReadTimeout, "test")
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, ReadTimeout))

	err = profile.setReadTimeout(ReadTimeout, "13")
	assert.Nil(t, err)
	assert.Equal(t, 13, profile.ReadTimeout)
}

func TestSetConnectTimeout(t *testing.T) {
	profile := Profile{ProfileName: DefaultProfile}
	err := profile.setConnectTimeout(ConnectTimeout, util.NullString)
	assert.Nil(t, err)
	assert.Equal(t, DefaultConnectTimeout, profile.ConnectTimeout)

	err = profile.setConnectTimeout(ConnectTimeout, "test")
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, ConnectTimeout))

	err = profile.setConnectTimeout(ConnectTimeout, "13")
	assert.Nil(t, err)
	assert.Equal(t, 13, profile.ConnectTimeout)
}

func TestSetSkpSecureVerify(t *testing.T) {
	profile := Profile{ProfileName: DefaultProfile}
	err := profile.SetSkpSecureVerify(SecretKeyWithCli, util.NullString)
	assert.Nil(t, err)

	err = profile.SetSkpSecureVerify(SecretKeyWithCli, "test")
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, SecretKeyWithCli, util.BracketSliceToString(BoolValueList)))

	err = profile.SetSkpSecureVerify(SecretKeyWithCli, util.TrueStr)
	util.EqualError(t, err, util.GetMessage(util.MSG_INVALID_PARAMETER))

	profile.SkipSecureVerify = util.TrueStr
	err = profile.SetSkpSecureVerify(SecretKeyWithCli, util.FalseStr)
	assert.Nil(t, err)
	assert.Equal(t, util.FalseStr, profile.SkipSecureVerify)
}

func TestGetProfileEncryptAKSKSecToken(t *testing.T) {
	paramMap[SecurityToken] = &meta.InputParamValue{Value: "testtesttesttesttest", HasParsed: true}
	customProfile, err := createCustomProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, sk, stk, err := customProfile.GetProfileEncryptAKSKSecToken()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(ak))
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
	assert.Equal(t, "testtesttesttesttest", string(stk))

	tempErr := util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR, util.CliShortName)
	customProfile.SecurityToken = "test"
	_, _, _, err = customProfile.GetProfileEncryptAKSKSecToken()
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecurityTokenWithCli, tempErr))

	customProfile.SecretAccessKey = "test"
	_, _, _, err = customProfile.GetProfileEncryptAKSKSecToken()
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecretKeyWithCli, tempErr))

	customProfile.AccessKeyId = "test"
	_, _, _, err = customProfile.GetProfileEncryptAKSKSecToken()
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, AccessKeyWithCli, tempErr))
}

func TestSetRetryCount(t *testing.T) {
	profile := Profile{ProfileName: DefaultProfile}
	retryCountParamValue := &meta.InputParamValue{Value: util.NullString}
	err := profile.SetRetryCount(RetryCountWithCli, retryCountParamValue)
	assert.Nil(t, err)
	assert.Equal(t, minRetryCount, profile.RetryCount)

	retryCountParamValue.Value = util.TrueStr
	err = profile.SetRetryCount(RetryCount, retryCountParamValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCount, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))

	retryCountParamValue.Value = strconv.Itoa(minRetryCount - 1)
	err = profile.SetRetryCount(RetryCount, retryCountParamValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCount, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))

	retryCountParamValue.Value = strconv.Itoa(maxRetryCount + 1)
	err = profile.SetRetryCount(RetryCount, retryCountParamValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCount, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))

	retryCountParamValue.Value = strconv.Itoa(maxRetryCount)
	err = profile.SetRetryCount(RetryCount, retryCountParamValue)
	assert.Nil(t, err)
	assert.Equal(t, maxRetryCount, profile.RetryCount)
	assert.Equal(t, maxRetryCount, retryCountParamValue.IntValue)
}

func TestSetProjectId(t *testing.T) {
	profile := Profile{ProfileName: DefaultProfile}
	err := profile.SetProjectId(SystemProjectId, util.NullString)
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, profile.ProjectId)

	err = profile.SetProjectId(SystemProjectId, paramMap[SystemProjectId].Value[2:])
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, SystemProjectId, util.GetSupportUrl(util.AuthSupport))))

	util.Environment = "ecloud"
	err = profile.SetProjectId(SystemProjectId, paramMap[SystemProjectId].Value[2:])
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR_FOR_ECLOUD, SystemProjectId)))
	util.Environment = "beta"

	err = profile.SetProjectId(SystemProjectId, paramMap[SystemProjectId].Value)
	assert.Nil(t, err)
	assert.Equal(t, paramMap[SystemProjectId].Value, profile.ProjectId)
}

func TestGetProjectId(t *testing.T) {
	profile := Profile{ProfileName: DefaultProfile}
	res, err := profile.GetProjectId()
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, res)

	configuration, err := CreateConfiguration()
	assert.Nil(t, err)
	profile.config = configuration
	cryptData, err := util.AesEncrypt([]byte(paramMap[SystemProjectId].Value), []byte(configuration.Crypter), []byte(configuration.Nonce), util.GCM)
	assert.Nil(t, err)
	profile.ProjectId = util.Base64Encode(cryptData)
	res, err = profile.GetProjectId()
	assert.Nil(t, err)
	assert.Equal(t, paramMap[SystemProjectId].Value, res)

	profile.ProjectId = "test"
	res, err = profile.GetProjectId()
	assert.Equal(t, util.NullString, res)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_DESTROYED_ERROR, util.CliShortName))
}

func TestSetAndGetEncryptCustomValue(t *testing.T) {
	profile := Profile{ProfileName: DefaultProfile}
	res, err := profile.GetEncryptCustomValue(util.NullString)
	assert.Nil(t, err)
	assert.Nil(t, res)

	configuration, err := CreateConfiguration()
	assert.Nil(t, err)
	profile.config = configuration
	eEncrypt, err := profile.SetEncryptCustomValue("tk", []byte(util.NullString))
	assert.Nil(t, err)
	res, err = profile.GetEncryptCustomValue(util.NullString)
	assert.Nil(t, err)
	assert.Nil(t, res)
	eEncrypt, err = profile.SetEncryptCustomValue("tk", []byte("test"))
	assert.Nil(t, err)
	res, err = profile.GetEncryptCustomValue(eEncrypt)
	assert.Nil(t, err)
	assert.Equal(t, "test", string(res))

	res, err = profile.GetEncryptCustomValue("TestTheText")
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR, util.CliShortName))
}
