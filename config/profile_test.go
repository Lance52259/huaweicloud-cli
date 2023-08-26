// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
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
	ProfileField:    &meta.InputParam{Value: "test", HasParsed: true},
	Mode:            &meta.InputParam{Value: string(meta.AkSk), HasParsed: true},
	AccessKey:       &meta.InputParam{Value: "TESTACCESSKEYIDVALUE", HasParsed: true},
	SecretKey:       &meta.InputParam{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true},
	Region:          &meta.InputParam{Value: "cn-north-1", HasParsed: true},
	SystemProjectId: &meta.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true},
}

func TestProfile_IsValid(t *testing.T) {
	p := &Profile{ProfileName: "test", AccessKeyId: "AccessKeyId", SecretAccessKey: "SecretAccessKey"}
	err := p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_PROFILE_INVALID_ERROR, p.ProfileName, util.CliShortName, p.ProfileName)))

	p.AuthMode = meta.AkSk
	err = p.IsValid()
	assert.Nil(t, err)

	p = &Profile{AuthMode: meta.AkSk, AccessKeyId: "AccessKeyId"}
	err = p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		p.ProfileName, string(meta.AkSk), AccessKeyWithCli+util.Comma+SecretKeyWithCli)))

	p = &Profile{AuthMode: meta.AkSk, SecretAccessKey: "SecretAccessKey"}
	err = p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		p.ProfileName, string(meta.AkSk), AccessKeyWithCli+util.Comma+SecretKeyWithCli)))

	p = &Profile{AuthMode: meta.XAuthToken, XAuthToken: "XAuthToken"}
	err = p.IsValid()
	assert.Nil(t, err)

	p = &Profile{AuthMode: meta.XAuthToken}
	err = p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		p.ProfileName, string(meta.XAuthToken), XAuthTokenWithCli)))

	p = &Profile{AuthMode: "test"}
	err = p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, ModeWithCli, util.BracketJoined(GetShowModeList()))))
	util.Station = "cn"

	p = &Profile{AuthMode: meta.Agency}
	err = p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.UseTagError(util.GetMessageWithOneParam(util.MSG_AGENCY_PARAM_MISSED_ERROR,
		util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName,
			string(meta.Agency), AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile)))))

	p = &Profile{AuthMode: meta.Agency, AgencyDomainName: "test", AgencyName: "test01", SourceProfile: "test"}
	err = p.IsValid()
	assert.Nil(t, err)

	p = &Profile{AuthMode: meta.EcsAgency}
	err = p.IsValid()
	assert.Nil(t, err)

	p = &Profile{ProfileName: "test", AccessKeyId: "AccessKeyId", SecretAccessKey: "SecretAccessKey"}
	err = p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_PROFILE_INVALID_ERROR,
		"test", util.CliShortName, "test")))
}

func TestProfile_GetEncryptToken(t *testing.T) {
	paramMap := meta.InputParams{
		ProfileField: &meta.InputParam{Value: "test", HasParsed: true},
		XAuthToken:   &meta.InputParam{Value: "1", HasParsed: true},
		Mode:         &meta.InputParam{Value: string(meta.XAuthToken), HasParsed: true},
	}
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err := p.GetEncryptToken()
	assert.Nil(t, err)
	assert.Equal(t, "1", string(token))
}

func TestProfile_GetEncryptSecurityToken(t *testing.T) {
	paramMap := meta.InputParams{
		ProfileFieldWithCli:    &meta.InputParam{Value: "test", HasParsed: true},
		ModeWithCli:            &meta.InputParam{Value: string(meta.XAuthToken), HasParsed: true},
		SecurityTokenWithCli:   &meta.InputParam{Value: "testSecurityToken", HasParsed: true},
		XAuthTokenWithCli:      &meta.InputParam{Value: "XAuthToken", HasParsed: true},
		RegionWithCli:          &meta.InputParam{Value: "cn-north-1", HasParsed: true},
		SystemProjectIdWithCli: &meta.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true},
	}
	configuration, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	_, err = ModifyProfile(configuration, "test", paramMap)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, AccessKeyWithCli+util.Comma+SecretKeyWithCli+util.Comma+SecurityTokenWithCli)))

	paramMap[AccessKeyWithCli] = &meta.InputParam{Value: "TESTACCESSKEYIDVALUE", HasParsed: true}
	paramMap[SecretKeyWithCli] = &meta.InputParam{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true}
	_, err = ModifyProfile(configuration, "test", paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	conf := &Conf{Configuration: configuration}
	err = conf.GetProfileByConf(paramMap[ProfileFieldWithCli].Value)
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
	assert.True(t, p.isAKSKValid())
}

func TestProfile_GetEncryptSecretAccessKey(t *testing.T) {
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk, err := p.GetEncryptSecretAccessKey()
	assert.Nil(t, err)
	assert.Equal(t, paramMap[SecretKey].Value, string(sk))

	p.SecretAccessKey = util.NullString
	sk, err = p.GetEncryptSecretAccessKey()
	assert.Nil(t, err)
	assert.Nil(t, sk)

	p.SecretAccessKey = "TestTheText"
	_, err = p.GetEncryptSecretAccessKey()
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName)))
}

func TestProfile_GetEncryptAccessKeyId(t *testing.T) {
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, err := p.GetEncryptAccessKeyId()
	assert.Nil(t, err)
	assert.Equal(t, paramMap[AccessKey].Value, string(ak))
	util.RemovePath(meta.ConfigPath)
	p.AccessKeyId = util.NullString
	ak, err = p.GetEncryptAccessKeyId()
	assert.Nil(t, err)
	assert.Nil(t, ak)
}

func TestProfile_SetEncryptSecretAccessKey(t *testing.T) {
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = p.SetEncryptAkAndSk(AccessKey, SecretKey, []byte("TESTACCESSKEYIDVALUE"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	sK, err := p.GetEncryptSecretAccessKey()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sK))
}

func createProfileForTest(paramMap meta.InputParams) (Profile, error) {
	var p Profile
	var got bool
	c, err := createConfigurationForTest(paramMap)
	if err != nil {
		return p, nil
	}
	profileName, ok := paramMap[ProfileFieldWithCli]
	if !ok {
		profileName, _ = paramMap[ProfileField]
	}
	p, got = c.GetProfile(profileName.Value)
	if !got {
		return p, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value))
	}
	return p, nil
}

func TestProfile_SetEncryptAccessKeyId(t *testing.T) {
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = p.SetEncryptAkAndSk(AccessKey, SecretKey, []byte("TESTACCESSKEYVALUE01"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK, err := p.GetEncryptAccessKeyId()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYVALUE01", string(aK))
}

func TestProfile_setEncryptSecurityToken(t *testing.T) {
	paramMap := meta.InputParams{
		ProfileField:    &meta.InputParam{Value: "test", HasParsed: true},
		Mode:            &meta.InputParam{Value: string(meta.AkSk), HasParsed: true},
		SecurityToken:   &meta.InputParam{Value: "testSecurityToken", HasParsed: true},
		Region:          &meta.InputParam{Value: "cn-north-1", HasParsed: true},
		AccessKey:       &meta.InputParam{Value: "TESTACCESSKEYIDVALUE", HasParsed: true},
		SecretKey:       &meta.InputParam{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true},
		SystemProjectId: &meta.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true},
	}
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st, err := p.GetEncryptSecurityToken()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testSecurityToken", string(st))
	err = p.SetEncryptSecurityToken(SecurityToken, []byte("testSecurityToken1"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st, err = p.GetEncryptSecurityToken()
	assert.Nil(t, err)
	assert.Equal(t, "testSecurityToken1", string(st))
}

func TestProfile_SetEncryptToken(t *testing.T) {
	paramMap := meta.InputParams{
		ProfileField: &meta.InputParam{Value: "test", HasParsed: true},
		Mode:         &meta.InputParam{Value: string(meta.XAuthToken), HasParsed: true},
		XAuthToken:   &meta.InputParam{Value: "token", HasParsed: true},
	}
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	err = p.SetEncryptToken(XAuthToken, []byte("tokenNew"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err := p.GetEncryptToken()
	assert.Nil(t, err)
	assert.Equal(t, "tokenNew", string(token))
}

func TestSetExpiredTime(t *testing.T) {
	p := Profile{}
	p.setExpiredTime(util.NullString)
	assert.Equal(t, util.NullString, p.ExpiresAt)

	p.setExpiredTime("test")
	assert.Equal(t, "test", p.ExpiresAt)

	p.setExpiredTime(util.NullString)
	assert.Equal(t, "test", p.ExpiresAt)
}

func TestSetRegion(t *testing.T) {
	profile := Profile{}
	profile.setRegion(util.NullString)
	assert.Equal(t, util.NullString, profile.Region)
	profile.setRegion("test")
	assert.Equal(t, "test", profile.Region)
}

func TestSetProfileName(t *testing.T) {
	profile := Profile{}
	profile.setProfileName(util.NullString)
	assert.Equal(t, util.NullString, profile.Region)
	profile.setProfileName("test")
	assert.Equal(t, "test", profile.ProfileName)
}

func TestSetAuthMode(t *testing.T) {
	profile := Profile{}
	err := profile.SetAuthMode(ModeWithCli, util.NullString)
	assert.Nil(t, err)
	assert.Empty(t, profile.AuthMode)

	err = profile.SetAuthMode(ModeWithCli, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, ModeWithCli, util.BracketJoined(GetShowModeList()))))
	assert.Empty(t, profile.AuthMode)

	err = profile.SetAuthMode(ModeWithCli, string(meta.AkSk))
	assert.Nil(t, err)
	assert.Equal(t, meta.AkSk, profile.AuthMode)
}

func TestSetDomainId(t *testing.T) {
	profile := Profile{ProfileName: DefaultProfile}
	err := profile.SetDomainId(DomainId, "testDomainIdValueForNormalLength")
	assert.Nil(t, err)
	assert.Equal(t, "testDomainIdValueForNormalLength", profile.DomainId)
	err = profile.SetDomainId(DomainId, "123")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, DomainId, util.GetSupportUrl(util.AuthSupport))))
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
	err := profile.SetSkpSecureVerify(SecretKeyWithCli, util.NullString, true)
	assert.Nil(t, err)

	err = profile.SetSkpSecureVerify(SecretKeyWithCli, "test", true)
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR, SecretKeyWithCli, util.BracketJoined(BoolValueList)))

	err = profile.SetSkpSecureVerify(SecretKeyWithCli, util.TrueStr, true)
	util.EqualError(t, err, util.GetMessage(util.MSG_INVALID_PARAMETER))

	profile.SkipSecureVerify = util.TrueStr
	err = profile.SetSkpSecureVerify(SecretKeyWithCli, util.FalseStr, true)
	assert.Nil(t, err)
	assert.Equal(t, util.FalseStr, profile.SkipSecureVerify)
}

func TestGetProfileEncryptAKSKSecToken(t *testing.T) {
	paramMap[SecurityToken] = &meta.InputParam{Value: "testtesttesttesttest", HasParsed: true}
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, sk, stk, err := p.GetProfileEncryptAKSKSecToken()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(ak))
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
	assert.Equal(t, "testtesttesttesttest", string(stk))

	tempErr := util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName))
	p.SecurityToken = "test"
	_, _, _, err = p.GetProfileEncryptAKSKSecToken()
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecurityTokenWithCli, tempErr))

	p.SecretAccessKey = "test"
	_, _, _, err = p.GetProfileEncryptAKSKSecToken()
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, SecretKeyWithCli, tempErr))

	p.AccessKeyId = "test"
	_, _, _, err = p.GetProfileEncryptAKSKSecToken()
	util.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, AccessKeyWithCli, tempErr))
}

func TestSetRetryCount(t *testing.T) {
	profile := Profile{ProfileName: DefaultProfile}
	retryCountParamValue := &meta.InputParam{Value: util.NullString}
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
	assert.Equal(t, "5", retryCountParamValue.Value)
}

func TestSetProjectId(t *testing.T) {
	profile := Profile{ProfileName: DefaultProfile}
	err := profile.SetProjectId(SystemProjectId, util.NullString)
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, profile.ProjectId)

	err = profile.SetProjectId(SystemProjectId, paramMap[SystemProjectId].Value[2:])
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, SystemProjectId, util.GetSupportUrl(util.AuthSupport))))

	err = profile.SetProjectId(SystemProjectId, paramMap[SystemProjectId].Value)
	assert.Nil(t, err)
	assert.Equal(t, paramMap[SystemProjectId].Value, profile.ProjectId)
}

func TestGetProjectId(t *testing.T) {
	profile := Profile{ProfileName: DefaultProfile}
	res, err := profile.GetProjectId()
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, res)

	c, err := CreateConfiguration()
	assert.Nil(t, err)
	profile.config = c
	cryptData, err := util.GetDeaEncryptor(c.LocalDea).Encrypt([]byte(paramMap[SystemProjectId].Value), []byte(c.Crypter), []byte(c.Nonce))
	assert.Nil(t, err)
	profile.ProjectId = base64Encode(cryptData)
	res, err = profile.GetProjectId()
	assert.Nil(t, err)
	assert.Equal(t, paramMap[SystemProjectId].Value, res)

	profile.ProjectId = "test"
	res, err = profile.GetProjectId()
	assert.Equal(t, util.NullString, res)
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName)))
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
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName)))
}

func TestSetConfigKeyAndNonceByDea_Intl(t *testing.T) {
	p := &Profile{Region: "test"}
	err := p.SetKeyAndNonceByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, p.config)
	assert.Equal(t, len(p.config.Nonce), len(p.config.Crypter))
	err = p.SetEncryptAkAndSk(AccessKeyWithCli, SecretKeyWithCli, []byte("test"), []byte("test"))
	assert.Nil(t, err)
}

func TestSetConfigKeyAndNonceByDea_Gm(t *testing.T) {
	p := &Profile{Region: "test"}
	err := p.SetKeyAndNonceByDea(util.GMDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, p.config)
	assert.Equal(t, len(p.config.Nonce), len(p.config.Crypter)*2)
	err = p.SetEncryptAkAndSk(AccessKeyWithCli, SecretKeyWithCli, []byte("test"), []byte("test"))
	assert.Nil(t, err)
}

func TestProcessSensitiveValue(t *testing.T) {
	profile := Profile{ProfileName: DefaultProfile, XAuthToken: "tk", AuthMode: meta.XAuthToken}
	err := profile.purifyAuthValue()
	assert.Nil(t, err)
	assert.Equal(t, util.AnonymousString, profile.XAuthToken)

	profile.AuthMode = meta.AkSk
	profile.AccessKeyId = "testAK"
	profile.SecretAccessKey = "testSK"
	err = profile.purifyAuthValue()
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR, util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName)))

	conf, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	profile.config = conf
	err = profile.SetEncryptAkAndSk(AccessKey, SecretKey, []byte(profile.AccessKeyId), []byte(profile.SecretAccessKey))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = profile.SetEncryptSecurityToken(SecurityToken, []byte("testSecurityToken"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = profile.purifyAuthValue()
	assert.Nil(t, err)
	assert.Equal(t, util.AnonymousString, profile.SecretAccessKey)
	assert.Equal(t, util.AnonymizePartial([]byte(profile.AccessKeyId)), profile.AccessKeyId)
}

func TestProcessSensitiveValue_Sso(t *testing.T) {
	profile := Profile{ProfileName: DefaultProfile, XAuthToken: "tk", AuthMode: meta.XAuthToken}
	conf, err := CreateConfiguration()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	profile.config = conf
	profile.SsoAuth = &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: "test_access_token", ExpireAt: fmt.Sprint(time.Now().Unix())},
		ClientIdAndSecret: &ClientIdAndSecret{ClientId: "test_client_id"},
		AccountId:         "test_account_id",
		AgencyUrn:         "test_agency_urn",
	}
	err = profile.purifyAuthValue()
	assert.Nil(t, err)
	assert.Equal(t, util.AnonymousString, profile.SsoAuth.AccessTokenResult.AccessToken)
	assert.Contains(t, profile.SsoAuth.AccessTokenResult.ExpireAt, strconv.Itoa(time.Now().Year())+util.ParamOnePrefix)
	assert.Empty(t, profile.SsoAuth.ClientIdAndSecret)
	assert.Equal(t, "test_account_id", profile.SsoAuth.AccountId)
	assert.Equal(t, "test_agency_urn", profile.SsoAuth.AgencyUrn)
}
