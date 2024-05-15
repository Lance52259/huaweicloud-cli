// Copyright (c) Huawei Technologies Co., Ltd. 2020-2024. All rights reserved.
package config

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"hwcloudcli/common"
	"hwcloudcli/util"
	"strconv"
	"testing"
	"time"
)

func buildConfigParamMap() common.InputParams {
	return common.InputParams{
		ProfileOldParam:   &common.InputParam{Value: "test", HasParsed: true},
		ModeOldParam:      &common.InputParam{Value: string(common.AkSk), HasParsed: true},
		AccessKeyOldParam: &common.InputParam{Value: "TESTACCESSKEYIDVALUE", HasParsed: true},
		SecretKeyOldParam: &common.InputParam{Value: "testSecretAccessKeyIdValueOfNormalLength", HasParsed: true},
		RegionOldParam:    &common.InputParam{Value: "cn-north-1", HasParsed: true},
		ProjectIdOldParam: &common.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true},
	}
}

func TestProfile_IsValid(t *testing.T) {
	p := &Profile{ProfileName: "test", AccessKeyId: "AccessKeyId", SecretAccessKey: "SecretAccessKey"}
	err := p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_PROFILE_INVALID_ERROR, p.ProfileName, util.CliShortName, p.ProfileName)))

	p.AuthMode = common.AkSk
	err = p.IsValid()
	assert.Nil(t, err)

	p = &Profile{AuthMode: common.AkSk, AccessKeyId: "AccessKeyId"}
	err = p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		p.ProfileName, string(common.AkSk), AccessKeyParam+util.Comma+SecretKeyParam)))

	p = &Profile{AuthMode: common.AkSk, SecretAccessKey: "SecretAccessKey"}
	err = p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		p.ProfileName, string(common.AkSk), AccessKeyParam+util.Comma+SecretKeyParam)))

	p = &Profile{AuthMode: common.XAuthToken, XAuthToken: "XAuthToken"}
	err = p.IsValid()
	assert.Nil(t, err)

	p = &Profile{AuthMode: common.XAuthToken}
	err = p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		p.ProfileName, string(common.XAuthToken), XAuthTokenParam)))

	p = &Profile{AuthMode: "test"}
	err = p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		ModeParam, util.BracketJoined(GetShowModeList()))))
	util.Station = "cn"

	p = &Profile{AuthMode: common.Agency}
	err = p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.UseTagError(util.GetMessageWithOneParam(util.MSG_AGENCY_PARAM_MISSED_ERROR,
		util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName,
			string(common.Agency), AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile)))))

	p = &Profile{AuthMode: common.Agency, AgencyDomainName: "test", AgencyName: "test01", SourceProfile: "test"}
	err = p.IsValid()
	assert.Nil(t, err)

	p = &Profile{AuthMode: common.EcsAgency}
	err = p.IsValid()
	assert.Nil(t, err)

	p = &Profile{ProfileName: "test", AccessKeyId: "AccessKeyId", SecretAccessKey: "SecretAccessKey"}
	err = p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_PROFILE_INVALID_ERROR,
		"test", util.CliShortName, "test")))
}

func TestProfile_IsAKSKValid(t *testing.T) {
	p := &Profile{
		ProfileName:     "test",
		AuthMode:        common.AkSk,
		AccessKeyId:     "AccessKeyId",
		SecretAccessKey: "SecretAccessKey",
		Region:          "cn-north-1",
	}
	assert.True(t, p.isAKSKValid())
}

func createProfileForTest(authEncrypt string, paramMap common.InputParams) (Profile, error) {
	var p Profile
	var got bool
	c, err := createConfigurationForTest(authEncrypt, paramMap)
	if err != nil {
		return p, nil
	}
	profileName, ok := paramMap[ProfileParam]
	if !ok {
		profileName, _ = paramMap[ProfileOldParam]
	}
	p, got = c.GetProfile(profileName.Value)
	if !got {
		return p, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value))
	}
	return p, nil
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
	err := profile.SetAuthMode(ModeParam, util.NullString)
	assert.Nil(t, err)
	assert.Empty(t, profile.AuthMode)

	err = profile.SetAuthMode(ModeParam, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		ModeParam, util.BracketJoined(GetShowModeList()))))
	assert.Empty(t, profile.AuthMode)

	err = profile.SetAuthMode(ModeParam, string(common.AkSk))
	assert.Nil(t, err)
	assert.Equal(t, common.AkSk, profile.AuthMode)
}

func TestSetDomainId(t *testing.T) {
	profile := Profile{ProfileName: DefaultStr}
	err := profile.SetDomainId(DomainIdOldParam, "testDomainIdValueForNormalLength")
	assert.Nil(t, err)
	assert.Equal(t, "testDomainIdValueForNormalLength", profile.DomainId)
	err = profile.SetDomainId(DomainIdOldParam, "123")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR,
		DomainIdOldParam, util.GetSupportUrl(util.AuthSupport))))
}

func TestSetReadTimeout(t *testing.T) {
	profile := Profile{ProfileName: DefaultStr}
	err := profile.setReadTimeout(ReadTimeoutOldParam, util.NullString)
	assert.Nil(t, err)
	assert.Equal(t, DefaultReadTimeout, profile.ReadTimeout)

	err = profile.setReadTimeout(ReadTimeoutOldParam, "test")
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, ReadTimeoutOldParam))

	err = profile.setReadTimeout(ReadTimeoutOldParam, "13")
	assert.Nil(t, err)
	assert.Equal(t, 13, profile.ReadTimeout)
}

func TestSetConnectTimeout(t *testing.T) {
	profile := Profile{ProfileName: DefaultStr}
	err := profile.setConnectTimeout(ConnectTimeoutOldParam, util.NullString)
	assert.Nil(t, err)
	assert.Equal(t, DefaultConnectTimeout, profile.ConnectTimeout)

	err = profile.setConnectTimeout(ConnectTimeoutOldParam, "test")
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, ConnectTimeoutOldParam))

	err = profile.setConnectTimeout(ConnectTimeoutOldParam, "13")
	assert.Nil(t, err)
	assert.Equal(t, 13, profile.ConnectTimeout)
}

func TestSetSkpSecureVerify(t *testing.T) {
	profile := Profile{ProfileName: DefaultStr}
	err := profile.SetSkpSecureVerify(SecretKeyParam, util.NullString, true)
	assert.Nil(t, err)

	err = profile.SetSkpSecureVerify(SecretKeyParam, "test", true)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		SecretKeyParam, util.BracketJoined(BoolValueList))))

	err = profile.SetSkpSecureVerify(SecretKeyParam, util.TrueStr, true)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INVALID_PARAMETER)))

	profile.SkipSecureVerify = util.TrueStr
	err = profile.SetSkpSecureVerify(SecretKeyParam, util.FalseStr, true)
	assert.Nil(t, err)
	assert.Equal(t, util.FalseStr, profile.SkipSecureVerify)
}

func TestSetRetryCount(t *testing.T) {
	profile := Profile{ProfileName: DefaultStr}
	retryCountParamValue := &common.InputParam{Value: util.NullString}
	err := profile.SetRetryCount(RetryCountParam, retryCountParamValue)
	assert.Nil(t, err)
	assert.Equal(t, minRetryCount, profile.RetryCount)

	retryCountParamValue.Value = util.TrueStr
	err = profile.SetRetryCount(RetryCountOldParam, retryCountParamValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCountOldParam, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))

	retryCountParamValue.Value = strconv.Itoa(minRetryCount - 1)
	err = profile.SetRetryCount(RetryCountOldParam, retryCountParamValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCountOldParam, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))

	retryCountParamValue.Value = strconv.Itoa(maxRetryCount + 1)
	err = profile.SetRetryCount(RetryCountOldParam, retryCountParamValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCountOldParam, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))

	retryCountParamValue.Value = strconv.Itoa(maxRetryCount)
	err = profile.SetRetryCount(RetryCountOldParam, retryCountParamValue)
	assert.Nil(t, err)
	assert.Equal(t, maxRetryCount, profile.RetryCount)
	assert.Equal(t, "5", retryCountParamValue.Value)
}

func TestSetProjectId(t *testing.T) {
	profile := Profile{ProfileName: DefaultStr}
	err := profile.SetProjectId(ProjectIdOldParam, util.NullString)
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, profile.ProjectId)
	inputParams := buildConfigParamMap()
	err = profile.SetProjectId(ProjectIdOldParam, inputParams[ProjectIdOldParam].Value[2:])
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, ProjectIdOldParam, util.GetSupportUrl(util.AuthSupport))))

	err = profile.SetProjectId(ProjectIdOldParam, inputParams[ProjectIdOldParam].Value)
	assert.Nil(t, err)
	assert.Equal(t, inputParams[ProjectIdOldParam].Value, profile.ProjectId)
}

func TestGetProjectId(t *testing.T) {
	profile := Profile{ProfileName: DefaultStr}
	res, err := profile.GetProjectId()
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, res)

	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	profile.config = c
	cryptData, err := util.GetDeaEncryptor(c.LocalDea).Encrypt([]byte("testProjectIdValueOfNormalLength"), []byte(c.Crypter), []byte(c.Nonce))
	assert.Nil(t, err)
	profile.ProjectId = base64Encode(cryptData)
	res, err = profile.GetProjectId()
	assert.Nil(t, err)
	assert.Equal(t, "testProjectIdValueOfNormalLength", res)

	profile.ProjectId = "test"
	res, err = profile.GetProjectId()
	assert.Equal(t, util.NullString, res)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
		util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName))))
}

func TestSetAndGetEncryptCustomValue(t *testing.T) {
	profile := Profile{ProfileName: DefaultStr}
	res, err := profile.GetEncryptCustomValue(util.NullString)
	assert.Nil(t, err)
	assert.Nil(t, res)

	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	profile.config = c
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
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
		util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName))))
}

func TestSetKeyAndNonceByDea_Intl(t *testing.T) {
	p := &Profile{Region: "test"}
	err := p.SetKeyAndNonceByDea(util.IntlDea, util.TrueStr)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, p.config)
	assert.Equal(t, len(p.config.Nonce), len(p.config.Crypter))
	err = p.SetAkAndSk(AccessKeyParam, SecretKeyParam, []byte("test"), []byte("test"))
	assert.Nil(t, err)
}

func TestSetKeyAndNonceByDea_Gm(t *testing.T) {
	p := &Profile{Region: "test"}
	err := p.SetKeyAndNonceByDea(util.GMDea, util.TrueStr)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, p.config)
	assert.Equal(t, len(p.config.Nonce), len(p.config.Crypter)*2)
	err = p.SetAkAndSk(AccessKeyParam, SecretKeyParam, []byte("test"), []byte("test"))
	assert.Nil(t, err)
}

func TestPurifyAuthValue(t *testing.T) {
	profile := Profile{ProfileName: DefaultStr, XAuthToken: "tk", AuthMode: common.XAuthToken}
	err := profile.purifyAuthValue()
	assert.Nil(t, err)
	assert.Equal(t, util.AnonymousString, profile.XAuthToken)

	profile.AuthMode = common.AkSk
	profile.AccessKeyId = "testAK"
	profile.SecretAccessKey = "testSK"
	profile.config = &configuration{AuthEncrypt: util.TrueStr}
	err = profile.purifyAuthValue()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
		util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName))))

	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	profile.config = c
	err = profile.SetAkAndSk(AccessKeyOldParam, SecretKeyOldParam, []byte(profile.AccessKeyId), []byte(profile.SecretAccessKey))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = profile.SetSecToken(SecurityTokenOldParam, []byte("testSecurityToken"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = profile.purifyAuthValue()
	assert.Nil(t, err)
	assert.Equal(t, util.AnonymousString, profile.SecretAccessKey)
	assert.Equal(t, util.AnonymizePartial([]byte(profile.AccessKeyId)), profile.AccessKeyId)
}

func TestPurifyAuthValue_Sso(t *testing.T) {
	p := Profile{ProfileName: DefaultStr, XAuthToken: "tk", AuthMode: common.XAuthToken}
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.config = c
	p.SsoAuth = &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: util.NullString, ExpiresAt: util.NullString}}
	err = p.purifyAuthValue()
	assert.Nil(t, err)
	assert.Nil(t, p.SsoAuth)

	p.SsoAuth = &SsoAuth{AccessTokenResult: nil}
	err = p.purifyAuthValue()
	assert.Nil(t, err)
	assert.Nil(t, p.SsoAuth)

	p.SsoAuth = &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: "test_access_token", ExpiresAt: fmt.Sprint(time.Now().Unix())},
		ClientIdAndSecret: &ClientIdAndSecret{ClientId: "test_client_id"},
		AccountId:         "test_account_id",
		AgencyUrn:         "test_agency_urn",
	}
	err = p.purifyAuthValue()
	assert.Nil(t, err)
	assert.Equal(t, util.AnonymousString, p.SsoAuth.AccessTokenResult.AccessToken)
	assert.Contains(t, p.SsoAuth.AccessTokenResult.ExpiresAt, strconv.Itoa(time.Now().Year())+util.ParamOnePrefix)
	assert.Nil(t, p.SsoAuth.ClientIdAndSecret)
	assert.Equal(t, "test_account_id", p.SsoAuth.AccountId)
	assert.Equal(t, "test_agency_urn", p.SsoAuth.AgencyUrn)
}
