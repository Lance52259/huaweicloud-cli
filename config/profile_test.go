// Copyright (c) Huawei Technologies Co., Ltd. 2020-2026. All rights reserved.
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
	p := Profile{}
	p.setRegion(util.NullString)
	assert.Equal(t, util.NullString, p.Region)
	p.setRegion("test")
	assert.Equal(t, "test", p.Region)
}

func TestSetProfileName(t *testing.T) {
	p := Profile{}
	p.setProfileName(util.NullString)
	assert.Equal(t, util.NullString, p.Region)
	p.setProfileName("test")
	assert.Equal(t, "test", p.ProfileName)
}

func TestSetSsoParams_Null_String(t *testing.T) {
	p := Profile{}
	p.setSsoParams(util.NullString, util.NullString, util.NullString, util.NullString)
	assert.Nil(t, p.SsoParam)
}

func TestSetSsoParams_Sso_Param_Not_Nil(t *testing.T) {
	p := Profile{SsoParam: &SsoParam{StartUrl: "test", SsoRegion: "test", AccountName: "test", PermissionSetName: "test"}}
	p.setSsoParams("start_url", "sso_region", "account_name", "permission_set_name")
	assert.Equal(t, "start_url", p.SsoParam.StartUrl)
	assert.Equal(t, "sso_region", p.SsoParam.SsoRegion)
	assert.Equal(t, "account_name", p.SsoParam.AccountName)
	assert.Equal(t, "permission_set_name", p.SsoParam.PermissionSetName)
}

func TestSetSsoParams_Sso_Param_And_Profile_Not_Nil(t *testing.T) {
	p := Profile{SsoParam: &SsoParam{StartUrl: "test", SsoRegion: "test", AccountName: "test", PermissionSetName: "test"}}
	p.setSsoParams("start_url", "sso_region", "account_name", "permission_set_name")
	assert.Equal(t, "start_url", p.SsoParam.StartUrl)
	assert.Equal(t, "sso_region", p.SsoParam.SsoRegion)
	assert.Equal(t, "account_name", p.SsoParam.AccountName)
	assert.Equal(t, "permission_set_name", p.SsoParam.PermissionSetName)
}

func TestSetAuthMode(t *testing.T) {
	p := Profile{}
	err := p.SetAuthMode(ModeParam, util.NullString)
	assert.Nil(t, err)
	assert.Empty(t, p.AuthMode)

	err = p.SetAuthMode(ModeParam, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		ModeParam, util.BracketJoined(GetShowModeList()))))
	assert.Empty(t, p.AuthMode)

	err = p.SetAuthMode(ModeParam, string(common.AkSk))
	assert.Nil(t, err)
	assert.Equal(t, common.AkSk, p.AuthMode)
}

func TestSetDomainId(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	err := p.SetDomainId(DomainIdOldParam, "testDomainIdValueForNormalLength")
	assert.Nil(t, err)
	assert.Equal(t, "testDomainIdValueForNormalLength", p.DomainId)
	err = p.SetDomainId(DomainIdOldParam, "123")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR,
		DomainIdOldParam, util.GetSupportUrl(util.AuthSupport))))
}

func TestSetReadTimeout(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	err := p.setReadTimeout(ReadTimeoutOldParam, util.NullString)
	assert.Nil(t, err)
	assert.Equal(t, DefaultReadTimeout, p.ReadTimeout)

	err = p.setReadTimeout(ReadTimeoutOldParam, "test")
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, ReadTimeoutOldParam))

	err = p.setReadTimeout(ReadTimeoutOldParam, "13")
	assert.Nil(t, err)
	assert.Equal(t, 13, p.ReadTimeout)
}

func TestSetConnectTimeout(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	err := p.setConnectTimeout(ConnectTimeoutOldParam, util.NullString)
	assert.Nil(t, err)
	assert.Equal(t, DefaultConnectTimeout, p.ConnectTimeout)

	err = p.setConnectTimeout(ConnectTimeoutOldParam, "test")
	util.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_PARAMETER_CONVERSION_ERROR, ConnectTimeoutOldParam))

	err = p.setConnectTimeout(ConnectTimeoutOldParam, "13")
	assert.Nil(t, err)
	assert.Equal(t, 13, p.ConnectTimeout)
}

func TestSetSkpSecureVerify(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	err := p.SetSkpSecureVerify(SecretKeyParam, util.NullString, true)
	assert.Nil(t, err)

	err = p.SetSkpSecureVerify(SecretKeyParam, "test", true)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		SecretKeyParam, util.BracketJoined(BoolValueList))))

	err = p.SetSkpSecureVerify(SecretKeyParam, util.TrueStr, true)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INVALID_PARAMETER)))

	p.SkipSecureVerify = util.TrueStr
	err = p.SetSkpSecureVerify(SecretKeyParam, util.FalseStr, true)
	assert.Nil(t, err)
	assert.Equal(t, util.FalseStr, p.SkipSecureVerify)
}

func TestSetRetryCount(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	retryCountParamValue := &common.InputParam{Value: util.NullString}
	err := p.SetRetryCount(RetryCountParam, retryCountParamValue)
	assert.Nil(t, err)
	assert.Equal(t, minRetryCount, p.RetryCount)

	retryCountParamValue.Value = util.TrueStr
	err = p.SetRetryCount(RetryCountOldParam, retryCountParamValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCountOldParam, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))

	retryCountParamValue.Value = strconv.Itoa(minRetryCount - 1)
	err = p.SetRetryCount(RetryCountOldParam, retryCountParamValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCountOldParam, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))

	retryCountParamValue.Value = strconv.Itoa(maxRetryCount + 1)
	err = p.SetRetryCount(RetryCountOldParam, retryCountParamValue)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, RetryCountOldParam, fmt.Sprintf("Min.: %d; max.: %d", minRetryCount, maxRetryCount))))

	retryCountParamValue.Value = strconv.Itoa(maxRetryCount)
	err = p.SetRetryCount(RetryCountOldParam, retryCountParamValue)
	assert.Nil(t, err)
	assert.Equal(t, maxRetryCount, p.RetryCount)
	assert.Equal(t, "5", retryCountParamValue.Value)
}

func TestSetProjectId(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	err := p.SetProjectId(ProjectIdOldParam, util.NullString)
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, p.ProjectId)
	inputParams := buildConfigParamMap()
	err = p.SetProjectId(ProjectIdOldParam, inputParams[ProjectIdOldParam].Value[2:])
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, ProjectIdOldParam, util.GetSupportUrl(util.AuthSupport))))

	err = p.SetProjectId(ProjectIdOldParam, inputParams[ProjectIdOldParam].Value)
	assert.Nil(t, err)
	assert.Equal(t, inputParams[ProjectIdOldParam].Value, p.ProjectId)
}

func TestGetProjectId(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	res, err := p.GetProjectId()
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, res)

	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	p.config = c
	cryptData, err := util.GetDeaEncryptor(c.LocalDea).Encrypt([]byte("testProjectIdValueOfNormalLength"), []byte(c.Crypter), []byte(c.Nonce))
	assert.Nil(t, err)
	p.ProjectId = base64Encode(cryptData)
	res, err = p.GetProjectId()
	assert.Nil(t, err)
	assert.Equal(t, "testProjectIdValueOfNormalLength", res)

	p.ProjectId = "test"
	res, err = p.GetProjectId()
	assert.Equal(t, util.NullString, res)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
		util.GetMessageWithOneParam(util.MSG_CONFIG_DESTROYED_ERROR, util.CliShortName))))
}

func TestGetEncryptCustomValue_NullString(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	res, err := p.GetEncryptCustomValue(util.NullString)
	assert.Nil(t, err)
	assert.Nil(t, res)
}

func TestGetEncryptCustomValue_Not_NullString(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	p.config = c
	value, err := p.SetEncryptCustomValue("tk", []byte("test"))
	assert.Nil(t, err)
	res, err := p.GetEncryptCustomValue(value)
	assert.Nil(t, err)
	assert.Equal(t, []byte("test"), res)
}

func TestGetEncryptCustomValue_Error(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	res, err := p.GetEncryptCustomValue("TestTheText")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
		util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName))))
	assert.Nil(t, res)
}

func TestSetEncryptCustomValue_NullString(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	p.config = c
	eEncrypt, err := p.SetEncryptCustomValue("tk", []byte(util.NullString))
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, eEncrypt)
}

func TestSetEncryptCustomValue_Not_NullString(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	p.config = c
	eEncrypt, err := p.SetEncryptCustomValue("tk", []byte("test"))
	assert.Nil(t, err)
	res, err := p.GetEncryptCustomValue(eEncrypt)
	assert.Nil(t, err)
	assert.Equal(t, "test", string(res))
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

func TestProfile_IsAKSKValid_True(t *testing.T) {
	p := &Profile{
		ProfileName:     "test",
		AuthMode:        common.AkSk,
		AccessKeyId:     "AccessKeyId",
		SecretAccessKey: "SecretAccessKey",
	}
	assert.True(t, p.isAKSKValid())
}

func TestProfile_IsAKSKValid_False(t *testing.T) {
	p := &Profile{
		ProfileName: "test",
		AuthMode:    common.AkSk,
		AccessKeyId: "AccessKeyId",
	}
	assert.False(t, p.isAKSKValid())
}

func TestProfile_IsAgValid_No_Agency_Name_And_No_Source_Profile(t *testing.T) {
	p := &Profile{
		ProfileName:    "test",
		AgencyDomainId: "AgencyDomainId",
		AuthMode:       common.Agency,
	}
	err := p.isAgValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.UseTagError(util.GetMessageWithOneParam(util.MSG_AGENCY_PARAM_MISSED_ERROR,
			util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName, string(common.Agency),
				AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile)))))
}

func TestProfile_IsAgValid_No_Agency_Name_And_Has_Source_Profile(t *testing.T) {
	p := &Profile{
		ProfileName:    "test",
		AgencyDomainId: "AgencyDomainId",
		SourceProfile:  "SourceProfile",
		AuthMode:       common.Agency,
	}
	err := p.isAgValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.UseTagError(util.GetMessageWithOneParam(util.MSG_AGENCY_PARAM_MISSED_ERROR,
			util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName,
				string(common.Agency), AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName)))))
}

func TestProfile_IsAgValid_Has_Agency_Name_And_No_Source_Profile(t *testing.T) {
	p := &Profile{
		ProfileName:    "test",
		AgencyDomainId: "AgencyDomainId",
		AgencyName:     "AgencyName",
		AuthMode:       common.Agency,
	}
	err := p.isAgValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.UseTagError(util.GetMessageWithOneParam(util.MSG_AGENCY_PARAM_MISSED_ERROR,
			util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName,
				string(common.Agency), SourceProfile)))))
}

func TestProfile_IsAgValid_Has_Agency_Name_And_Has_Source_Profile(t *testing.T) {
	p := &Profile{
		ProfileName:    "test",
		AgencyDomainId: "AgencyDomainId",
		AgencyName:     "AgencyName",
		SourceProfile:  "SourceProfile",
		AuthMode:       common.Agency,
	}
	err := p.isAgValid()
	assert.Nil(t, err)
}

func TestProfile_IsAgValid_AssumeRoleMode(t *testing.T) {
	p := &Profile{
		ProfileName:    "test",
		AgencyDomainId: "AgencyDomainId",
		AuthMode:       common.AssumeRole,
	}
	err := p.isAgValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.UseTagError(util.GetMessageWithOneParam(util.MSG_AGENCY_PARAM_MISSED_ERROR,
			util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName, string(common.AssumeRole),
				AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile)))))
}

func TestProfile_IsSsoValid_True(t *testing.T) {
	p := &Profile{
		SsoParam: &SsoParam{
			StartUrl:  "TestStartUrl",
			SsoRegion: "TestSsoRegion",
		}}
	assert.True(t, p.isSsoValid())
}

func TestProfile_IsSsoValid_Sso_Param_Nil(t *testing.T) {
	p := &Profile{}
	assert.False(t, p.isSsoValid())
}

func TestProfile_IsSsoValid_Sso_Param_Not_Nil_And_No_Start_Url(t *testing.T) {
	p := &Profile{SsoParam: &SsoParam{
		SsoRegion: "TestSsoRegion",
	}}
	assert.False(t, p.isSsoValid())
}

func TestProfile_IsValid_No_Auth_Mode(t *testing.T) {
	p := &Profile{ProfileName: "test", AccessKeyId: "AccessKeyId", SecretAccessKey: "SecretAccessKey"}
	err := p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_PROFILE_INVALID_ERROR, p.ProfileName, util.CliShortName, p.ProfileName)))
}

func TestProfile_IsValid_Error_Auth_Mode(t *testing.T) {
	p := &Profile{AuthMode: "test"}
	err := p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		ModeParam, util.BracketJoined(GetShowModeList()))))
}

func TestProfile_IsValid_Ak_Sk_Auth_Mode_Successful(t *testing.T) {
	p := &Profile{ProfileName: "test", AccessKeyId: "AccessKeyId", SecretAccessKey: "SecretAccessKey"}
	p.AuthMode = common.AkSk
	err := p.IsValid()
	assert.Nil(t, err)
}

func TestProfile_IsValid_Ak_Sk_Auth_Mode_Error(t *testing.T) {
	p := &Profile{AuthMode: common.AkSk, AccessKeyId: "AccessKeyId"}
	err := p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		p.ProfileName, string(common.AkSk), AccessKeyParam+util.Comma+SecretKeyParam)))
}

func TestProfile_IsValid_XAuthToken_Auth_Mode_Successful(t *testing.T) {
	p := &Profile{AuthMode: common.XAuthToken, XAuthToken: "XAuthToken"}
	err := p.IsValid()
	assert.Nil(t, err)
}

func TestProfile_IsValid_XAuthToken_Auth_Mode_Error(t *testing.T) {
	p := &Profile{AuthMode: common.XAuthToken}
	err := p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR,
		p.ProfileName, string(common.XAuthToken), XAuthTokenParam)))
}

func TestProfile_IsValid_Agency_Auth_Mode_Error(t *testing.T) {
	p := &Profile{AuthMode: common.Agency}
	err := p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.UseTagError(util.GetMessageWithOneParam(util.MSG_AGENCY_PARAM_MISSED_ERROR,
		util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName,
			string(common.Agency), AgDomainId+util.RefSeparator+AgDomainName+util.Comma+AgName+util.Comma+SourceProfile)))))
}

func TestProfile_IsValid_Agency_Auth_Mode_Successful(t *testing.T) {
	p := &Profile{AuthMode: common.Agency, AgencyDomainName: "test", AgencyName: "test01", SourceProfile: "test"}
	err := p.IsValid()
	assert.Nil(t, err)
}

func TestProfile_IsValid_Ecs_Agency_Auth_Mode(t *testing.T) {
	p := &Profile{AuthMode: common.EcsAgency}
	err := p.IsValid()
	assert.Nil(t, err)
}

func TestPurifyAuthValue_XAuthToken(t *testing.T) {
	p := Profile{ProfileName: DefaultStr, XAuthToken: "tk", AuthMode: common.XAuthToken}
	err := p.purifyAuthValue()
	assert.Nil(t, err)
	assert.Equal(t, util.AnonymousString, p.XAuthToken)
}

func TestPurifyAuthValue_Ak_Sk_Error(t *testing.T) {
	p := Profile{ProfileName: DefaultStr, AccessKeyId: "testAK", SecretAccessKey: "testSK", AuthMode: common.AkSk}
	p.config = &configuration{AuthEncrypt: util.TrueStr}
	err := p.purifyAuthValue()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_READ_FILE_ERROR,
		util.GetMessageWithOneParam(util.MSG_CONFIG_TAMPER_ERROR, util.CliShortName))))
}

func TestPurifyAuthValue_Ak_Sk_Successful(t *testing.T) {
	p := Profile{ProfileName: DefaultStr, AccessKeyId: "testAK", SecretAccessKey: "testSK", AuthMode: common.AkSk}
	c, err := createConfigurationByDea(util.IntlDea)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.config = c
	err = p.SetAkAndSk(AccessKeyOldParam, SecretKeyOldParam, []byte(p.AccessKeyId), []byte(p.SecretAccessKey))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = p.SetSecToken(SecurityTokenOldParam, []byte("testSecurityToken"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = p.purifyAuthValue()
	assert.Nil(t, err)
	assert.Equal(t, util.AnonymousString, p.SecretAccessKey)
	assert.Equal(t, util.AnonymizePartial([]byte(p.AccessKeyId)), p.AccessKeyId)
}

func TestPurifyAuthValue_Sso_Access_Token_Not_Nil(t *testing.T) {
	p := Profile{SsoAuth: &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: util.NullString, ExpiresAt: util.NullString}}}
	err := p.purifyAuthValue()
	assert.Nil(t, err)
	assert.Nil(t, p.SsoAuth)
}

func TestPurifyAuthValue_Sso_Access_Token_Nil(t *testing.T) {
	p := Profile{SsoAuth: &SsoAuth{AccessTokenResult: nil}}
	err := p.purifyAuthValue()
	assert.Nil(t, err)
	assert.Nil(t, p.SsoAuth)
}

func TestPurifyAuthValue_Sso_ClientId_And_Secret_Not_Nil(t *testing.T) {
	p := Profile{SsoAuth: &SsoAuth{AccessTokenResult: &AccessTokenResult{AccessToken: "test_access_token", ExpiresAt: fmt.Sprint(time.Now().Unix())},
		ClientIdAndSecret: &ClientIdAndSecret{ClientId: "test_client_id"},
		AccountId:         "test_account_id",
		AgencyUrn:         "test_agency_urn",
	}}
	err := p.purifyAuthValue()
	assert.Nil(t, err)
	assert.Equal(t, util.AnonymousString, p.SsoAuth.AccessTokenResult.AccessToken)
	assert.Contains(t, p.SsoAuth.AccessTokenResult.ExpiresAt, strconv.Itoa(time.Now().Year())+util.ParamOnePrefix)
	assert.Nil(t, p.SsoAuth.ClientIdAndSecret)
	assert.Equal(t, "test_account_id", p.SsoAuth.AccountId)
	assert.Equal(t, "test_agency_urn", p.SsoAuth.AgencyUrn)
}

func TestResetSsoAllAuth_Sso_Auth_Is_Null(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	p.ResetSsoAllAuth()
	assert.Nil(t, p.SsoAuth)
}

func TestResetSsoAllAuth_Sso_Auth_Client_Id_And_Secret_Valid(t *testing.T) {
	p := Profile{ProfileName: DefaultStr, SsoAuth: &SsoAuth{ClientIdAndSecret: &ClientIdAndSecret{
		ClientId:     "test",
		ClientSecret: "test",
		ExpiresAt:    strconv.Itoa(int(time.Now().Unix() - 600))}, AccountId: "test"}}
	p.ResetSsoAllAuth()
	assert.Nil(t, p.SsoAuth)
}

func TestResetSsoAllAuth_Sso_Auth_Client_Id_And_Secret_No_Valid(t *testing.T) {
	p := Profile{ProfileName: DefaultStr, SsoAuth: &SsoAuth{ClientIdAndSecret: &ClientIdAndSecret{
		ClientId:     "test",
		ClientSecret: "test",
		ExpiresAt:    strconv.Itoa(int(time.Now().Unix() + 600))},
		AccessTokenResult: &AccessTokenResult{AccessToken: "testToken"},
		StsToken:          &StsToken{AccessKeyId: "testId", SecretAccessKey: "testSecret"},
		AccountId:         "testId", AgencyUrn: "testUrn"}}
	p.ResetSsoAllAuth()
	assert.NotNil(t, p.SsoAuth.ClientIdAndSecret)
	assert.Nil(t, p.SsoAuth.AccessTokenResult)
	assert.Nil(t, p.SsoAuth.StsToken)
	assert.Equal(t, util.NullString, p.SsoAuth.AccountId)
	assert.Equal(t, util.NullString, p.SsoAuth.AgencyUrn)
}

func TestResetSsoAccountAndAgency(t *testing.T) {
	p := Profile{ProfileName: DefaultStr, SsoAuth: &SsoAuth{
		AccessTokenResult: &AccessTokenResult{AccessToken: "testToken"},
		StsToken:          &StsToken{AccessKeyId: "testId", SecretAccessKey: "testSecret"},
		AccountId:         "testId", AgencyUrn: "testUrn"}}
	p.resetSsoAccountAndAgency()
	assert.NotNil(t, p.SsoAuth.AccessTokenResult)
	assert.Nil(t, p.SsoAuth.StsToken)
	assert.Equal(t, util.NullString, p.SsoAuth.AccountId)
	assert.Equal(t, util.NullString, p.SsoAuth.AgencyUrn)
}
