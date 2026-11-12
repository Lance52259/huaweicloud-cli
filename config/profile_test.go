// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/util"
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
	p := Profile{SsoParam: &SsoParam{StartUrl: "test", CliSsoRegion: "test", AccountName: "test", PermissionSetName: "test"}}
	p.setSsoParams("start_url", "sso_region", "account_name", "permission_set_name")
	assert.Equal(t, "start_url", p.SsoParam.StartUrl)
	assert.Equal(t, "sso_region", p.SsoParam.CliSsoRegion)
	assert.Equal(t, "account_name", p.SsoParam.AccountName)
	assert.Equal(t, "permission_set_name", p.SsoParam.PermissionSetName)
}

func TestSetSsoParams_Sso_Param_And_Profile_Not_Nil(t *testing.T) {
	p := Profile{SsoParam: &SsoParam{StartUrl: "test", CliSsoRegion: "test", AccountName: "test", PermissionSetName: "test"}}
	p.setSsoParams("start_url", "sso_region", "account_name", "permission_set_name")
	assert.Equal(t, "start_url", p.SsoParam.StartUrl)
	assert.Equal(t, "sso_region", p.SsoParam.CliSsoRegion)
	assert.Equal(t, "account_name", p.SsoParam.AccountName)
	assert.Equal(t, "permission_set_name", p.SsoParam.PermissionSetName)
}

func TestSetAuthMode(t *testing.T) {
	p := Profile{}
	err := p.SetAuthMode(CliMode, util.NullString)
	assert.Nil(t, err)
	assert.Empty(t, p.AuthMode)

	err = p.SetAuthMode(CliMode, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		CliMode, util.BracketJoined(GetShowModeList()))))
	assert.Empty(t, p.AuthMode)

	err = p.SetAuthMode(CliMode, string(common.AkSk))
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
	err := p.SetSkpSecureVerify(CliSecretKey, util.NullString, true)
	assert.Nil(t, err)

	err = p.SetSkpSecureVerify(CliSecretKey, "test", true)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_ENUM_UNSUPPORT_ERROR,
		CliSecretKey, util.BracketJoined(BoolValueList))))

	err = p.SetSkpSecureVerify(CliSecretKey, util.TrueStr, true)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_INVALID_PARAMETER)))

	p.CliSkipSecureVerify = util.TrueStr
	err = p.SetSkpSecureVerify(CliSecretKey, util.FalseStr, true)
	assert.Nil(t, err)
	assert.Equal(t, util.FalseStr, p.CliSkipSecureVerify)
}

func TestSetRetryCount(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	retryCountParamValue := &common.InputParam{Value: util.NullString}
	err := p.SetRetryCount(CliRetryCount, retryCountParamValue)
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

// TestGetProjectId 验证 GetProjectId 直接返回明文 ProjectId 字段
func TestGetProjectId(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	res, err := p.GetProjectId()
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, res)

	p.ProjectId = "testProjectIdValueOfNormalLength"
	res, err = p.GetProjectId()
	assert.Nil(t, err)
	assert.Equal(t, "testProjectIdValueOfNormalLength", res)
}

// TestGetCustomValueNull 验证 GetCustomValue 对 NullString 返回 nil
func TestGetCustomValueNull(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	res, err := p.GetCustomValue(util.NullString)
	assert.Nil(t, err)
	assert.Nil(t, res)
}

// TestSetCustomValueNull 验证 SetCustomValue 对空值返回 NullString
func TestSetCustomValueNull(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	c := createTestConfiguration()
	p.config = c
	customValue, err := p.SetCustomValue([]byte(util.NullString))
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, customValue)
}

// TestSetCustomValue 验证 SetCustomValue 返回原文（明文存储）
func TestSetCustomValue(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	c := createTestConfiguration()
	p.config = c
	customValue, err := p.SetCustomValue([]byte("test"))
	assert.Nil(t, err)
	assert.Equal(t, "test", customValue)
}

// TestSetAkAndSkPlaintext 验证 SetAkAndSk 直接以明文存储 AK/SK
func TestSetAkAndSkPlaintext(t *testing.T) {
	p := &Profile{Region: "test"}
	c := createTestConfiguration()
	p.SetConfiguration(c)
	err := p.SetAkAndSk([]byte("ak-plaintext"), []byte("sk-plaintext"))
	assert.Nil(t, err)
	assert.Equal(t, "ak-plaintext", p.AccessKeyId)
	assert.Equal(t, "sk-plaintext", p.SecretAccessKey)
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
				CliAgDomainId+util.RefSeparator+CliAgDomainName+util.Comma+CliAgName+util.Comma+CliSourceProfile)))))
}

func TestProfile_IsAgValid_No_Agency_Name_And_Has_Source_Profile(t *testing.T) {
	p := &Profile{
		ProfileName:      "test",
		AgencyDomainId:   "AgencyDomainId",
		CliSourceProfile: "CliSourceProfile",
		AuthMode:         common.Agency,
	}
	err := p.isAgValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.UseTagError(util.GetMessageWithOneParam(util.MSG_AGENCY_PARAM_MISSED_ERROR,
			util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName,
				string(common.Agency), CliAgDomainId+util.RefSeparator+CliAgDomainName+util.Comma+CliAgName)))))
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
				string(common.Agency), CliSourceProfile)))))
}

func TestProfile_IsAgValid_Has_Agency_Name_And_Has_Source_Profile(t *testing.T) {
	p := &Profile{
		ProfileName:      "test",
		AgencyDomainId:   "AgencyDomainId",
		AgencyName:       "AgencyName",
		CliSourceProfile: "CliSourceProfile",
		AuthMode:         common.Agency,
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
				CliAgDomainId+util.RefSeparator+CliAgDomainName+util.Comma+CliAgName+util.Comma+CliSourceProfile)))))
}

func TestProfile_IsSsoValid_True(t *testing.T) {
	p := &Profile{
		SsoParam: &SsoParam{
			StartUrl:     "TestStartUrl",
			CliSsoRegion: "TestSsoRegion",
		}}
	assert.True(t, p.isSsoValid())
}

func TestProfile_IsSsoValid_Sso_Param_Nil(t *testing.T) {
	p := &Profile{}
	assert.False(t, p.isSsoValid())
}

func TestProfile_IsSsoValid_Sso_Param_Not_Nil_And_No_Start_Url(t *testing.T) {
	p := &Profile{SsoParam: &SsoParam{
		CliSsoRegion: "TestSsoRegion",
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
		CliMode, util.BracketJoined(GetShowModeList()))))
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
		p.ProfileName, string(common.AkSk), CliAccessKey+util.Comma+CliSecretKey)))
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
		p.ProfileName, string(common.XAuthToken), CliXAuthToken)))
}

func TestProfile_IsValid_Agency_Auth_Mode_Error(t *testing.T) {
	p := &Profile{AuthMode: common.Agency}
	err := p.IsValid()
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.UseTagError(util.GetMessageWithOneParam(util.MSG_AGENCY_PARAM_MISSED_ERROR,
		util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, p.ProfileName,
			string(common.Agency), CliAgDomainId+util.RefSeparator+CliAgDomainName+util.Comma+CliAgName+util.Comma+CliSourceProfile)))))
}

func TestProfile_IsValid_Agency_Auth_Mode_Successful(t *testing.T) {
	p := &Profile{AuthMode: common.Agency, AgencyDomainName: "test", AgencyName: "test01", CliSourceProfile: "test"}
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

// TestPurifyAuthValue_Ak_Sk_Successful 验证 purifyAuthValue 成功脱敏 AK/SK/SecurityToken
func TestPurifyAuthValue_Ak_Sk_Successful(t *testing.T) {
	p := Profile{ProfileName: DefaultStr, AccessKeyId: "testAK", SecretAccessKey: "testSK", AuthMode: common.AkSk}
	c := createTestConfiguration()
	p.config = c
	err := p.SetAkAndSk([]byte(p.AccessKeyId), []byte(p.SecretAccessKey))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = p.SetSecToken([]byte("testSecurityToken"))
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

func TestResetSsoAccountAndAgency_SsoAuthNil(t *testing.T) {
	p := Profile{ProfileName: DefaultStr}
	assert.NotPanics(t, func() {
		p.resetSsoAccountAndAgency()
	})
	assert.Nil(t, p.SsoAuth)
}

var tokenParamMap = common.InputParams{
	ProfileOldParam:    &common.InputParam{Value: "test", HasParsed: true},
	XAuthTokenOldParam: &common.InputParam{Value: "testToken", HasParsed: true},
	ModeOldParam:       &common.InputParam{Value: string(common.XAuthToken), HasParsed: true},
}

func createProfileForTest(paramMap common.InputParams) (Profile, error) {
	var p Profile
	var got bool
	profileName, ok := paramMap[CliProfile]
	if !ok {
		profileName, ok = paramMap[ProfileOldParam]
	}
	if !ok || profileName == nil {
		return p, util.UseTagError(util.GetMessageWithOneParam(util.MSG_PARAM_MISSING_ERROR, ProfileOldParam))
	}
	c, err := createConfigurationForTest(paramMap)
	if err != nil {
		return p, err
	}
	p, got = c.GetProfile(profileName.Value)
	if !got {
		return p, util.UseTagError(util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, profileName.Value))
	}
	return p, nil
}

func TestGetToken(t *testing.T) {
	p, err := createProfileForTest(tokenParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err := p.GetToken()
	assert.Nil(t, err)
	assert.Equal(t, "testToken", string(token))
}

func TestGetToken_Plaintext(t *testing.T) {
	p, err := createProfileForTest(tokenParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err := p.GetToken()
	assert.Nil(t, err)
	assert.Equal(t, "testToken", string(token))
	assert.Equal(t, "testToken", p.XAuthToken)
}

func TestSetToken(t *testing.T) {
	p, err := createProfileForTest(tokenParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err := p.GetToken()
	assert.Nil(t, err)
	assert.Equal(t, "testToken", string(token))
	err = p.SetToken([]byte("tokenNew"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	token, err = p.GetToken()
	assert.Nil(t, err)
	assert.Equal(t, "tokenNew", string(token))
}

func TestSetToken_Plaintext(t *testing.T) {
	p, err := createProfileForTest(tokenParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testToken", p.XAuthToken)
	err = p.SetToken([]byte("tokenNew"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "tokenNew", p.XAuthToken)
}

func TestSetAkAndSk(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = p.SetAkAndSk([]byte("test_ak"), []byte("test_sk"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK := p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "test_ak", string(aK))
	sk := p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "test_sk", string(sk))
}

func TestSetAk(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK := p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(aK))
	err = p.setAK([]byte("TESTACCESSKEYVALUE01"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK = p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYVALUE01", string(aK))
}

func TestSetAk_NullString(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK := p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(aK))
	err = p.setAK([]byte(util.NullString))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	aK = p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(aK))
}

func TestSetAk_Plaintext(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "TESTACCESSKEYIDVALUE", p.AccessKeyId)
	err = p.setAK([]byte("TESTACCESSKEYVALUE01"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "TESTACCESSKEYVALUE01", p.AccessKeyId)
}

func TestSetSk(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk := p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
	err = p.setSK([]byte("testSecretAccessKeyIdValueOfNormalLen001"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk = p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLen001", string(sk))
}

func TestSetSk_NullString(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk := p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
	err = p.setSK([]byte(util.NullString))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk = p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
}

func TestSetSk_Plaintext(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", p.SecretAccessKey)
	err = p.setSK([]byte("testSecretAccessKeyIdValueOfNormalLen001"))
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLen001", p.SecretAccessKey)
}

func TestSetSecToken(t *testing.T) {
	paramMap := buildConfigParamMap()
	paramMap[SecurityTokenOldParam] = &common.InputParam{Value: "testSecurityToken", HasParsed: true}
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st := p.getSecToken()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testSecurityToken", string(st))
	err = p.SetSecToken([]byte("testSecurityToken1"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st = p.getSecToken()
	assert.Nil(t, err)
	assert.Equal(t, "testSecurityToken1", string(st))
}

func TestSetSecToken_NullString(t *testing.T) {
	paramMap := buildConfigParamMap()
	paramMap[SecurityTokenOldParam] = &common.InputParam{Value: "test", HasParsed: true}
	profile, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st := profile.getSecToken()
	assert.Equal(t, "test", string(st))
	err = profile.SetSecToken([]byte(util.NullString))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st = profile.getSecToken()
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, string(st))
}

func TestSetSecToken_Plaintext(t *testing.T) {
	paramMap := buildConfigParamMap()
	paramMap[SecurityTokenOldParam] = &common.InputParam{Value: "testSecurityToken", HasParsed: true}
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testSecurityToken", p.SecurityToken)
	err = p.SetSecToken([]byte("testSecurityToken1"))
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testSecurityToken1", p.SecurityToken)
}

func TestGetAKSKSecToken(t *testing.T) {
	inputParams := buildConfigParamMap()
	inputParams[SecurityTokenOldParam] = &common.InputParam{Value: "test", HasParsed: true}
	p, err := createProfileForTest(inputParams)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, sk, stk, err := p.GetAKSKSecToken()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(ak))
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
	assert.Equal(t, "test", string(stk))
}

func TestGetAK(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak := p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(ak))
}

func TestGetAK_Plaintext(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak := p.getAK()
	assert.Nil(t, err)
	assert.Equal(t, "TESTACCESSKEYIDVALUE", string(ak))
	assert.Equal(t, "TESTACCESSKEYIDVALUE", p.AccessKeyId)
}

func TestGetAK_NullString(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.AccessKeyId = ""
	ak := p.getAK()
	assert.Nil(t, err)
	assert.Nil(t, ak)
}

func TestGetSK(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk := p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
}

func TestGetSK_Plaintext(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	sk := p.getSK()
	assert.Nil(t, err)
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", string(sk))
	assert.Equal(t, "testSecretAccessKeyIdValueOfNormalLength", p.SecretAccessKey)
}

func TestGetSK_NullString(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.SecretAccessKey = ""
	sk := p.getSK()
	assert.Nil(t, err)
	assert.Nil(t, sk)
}

func TestGetSecToken(t *testing.T) {
	paramMap := buildConfigParamMap()
	paramMap[CliSecurityToken] = &common.InputParam{Value: "testSecurityToken", HasParsed: true}
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st := p.getSecToken()
	assert.Nil(t, err)
	assert.Equal(t, "testSecurityToken", string(st))
}

func TestGetSecToken_Plaintext(t *testing.T) {
	paramMap := buildConfigParamMap()
	paramMap[CliSecurityToken] = &common.InputParam{Value: "testSecurityToken", HasParsed: true}
	p, err := createProfileForTest(paramMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st := p.getSecToken()
	assert.Nil(t, err)
	assert.Equal(t, "testSecurityToken", string(st))
	assert.Equal(t, "testSecurityToken", p.SecurityToken)
}

func TestGetSecToken_NullString(t *testing.T) {
	p, err := createProfileForTest(buildConfigParamMap())
	assert.Nil(t, err)
	if err != nil {
		return
	}
	st := p.getSecToken()
	assert.Nil(t, err)
	assert.Nil(t, st)
}

func TestCheckOldAkSk(t *testing.T) {
	c := createTestConfiguration()
	profile := Profile{ProfileName: DefaultStr}
	profile.config = c
	err := profile.SetAkAndSk([]byte("TESTACCESSKEYIDNUM01"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	err = profile.checkOldAkSk([]byte("TESTACCESSKEYIDVALUE"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	err = profile.checkOldAkSk([]byte("TESTACCESSKEYIDVALUE"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
	err = profile.checkOldAkSk([]byte("TEST"), []byte("testSecretAccessKeyIdValueOfNormalLength"))
	assert.Nil(t, err)
}

// TestSetAccessTokenResult 验证 SetAccessTokenResult 存储和更新 access token
func TestSetAccessTokenResult(t *testing.T) {
	c := createTestConfiguration()
	p := Profile{ProfileName: DefaultStr, config: c}
	err := p.SetAccessTokenResult(nil)
	assert.Nil(t, err)

	accessTokenResult := &AccessTokenResult{ExpiresAt: "1"}
	err = p.SetAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	assert.Equal(t, "1", p.SsoAuth.AccessTokenResult.ExpiresAt)

	p.SsoAuth.AccessTokenResult = nil
	accessTokenResult.ExpiresAt = "2"
	err = p.SetAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	assert.Equal(t, "2", p.SsoAuth.AccessTokenResult.ExpiresAt)

	accessTokenResult.ExpiresAt = "3"
	err = p.SetAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	assert.Equal(t, "3", p.SsoAuth.AccessTokenResult.ExpiresAt)

	accessTokenResult.AccessToken = "test"
	err = p.SetAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	at, err := p.GetAccessToken()
	assert.Nil(t, err)
	assert.Equal(t, "test", string(at))
}

// TestGetAccessToken 验证 GetAccessToken 返回 access token
func TestGetAccessToken(t *testing.T) {
	c := createTestConfiguration()
	p := Profile{ProfileName: DefaultStr, config: c}
	accessTokenResult := &AccessTokenResult{AccessToken: "test"}
	err := p.SetAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	at, err := p.GetAccessToken()
	assert.Nil(t, err)
	assert.Equal(t, "test", string(at))

	p.SsoAuth.AccessTokenResult.AccessToken = ""
	at, err = p.GetAccessToken()
	assert.Nil(t, err)
	assert.Len(t, at, 0)
}

// TestGetAccessToken_Plaintext 验证 GetAccessToken 直接返回明文 token
func TestGetAccessToken_Plaintext(t *testing.T) {
	c := createTestConfiguration()
	p := Profile{ProfileName: DefaultStr, config: c}
	accessTokenResult := &AccessTokenResult{AccessToken: "test"}
	err := p.SetAccessTokenResult(accessTokenResult)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	at, err := p.GetAccessToken()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "test", string(at))
}

// TestSetStsToken_NullString 验证 SetStsToken 在空值输入时不创建 SsoAuth
func TestSetStsToken_NullString(t *testing.T) {
	c := createTestConfiguration()
	p := Profile{ProfileName: "DefaultStr", config: c}
	err := p.SetStsToken([]byte(util.NullString), []byte(util.NullString), []byte(util.NullString), util.NullString)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Nil(t, p.SsoAuth)
}

// TestSetStsToken 验证 SetStsToken 存储 STS token 并正确读取
func TestSetStsToken(t *testing.T) {
	c := createTestConfiguration()
	p := Profile{ProfileName: "DefaultStr", config: c}
	err := p.SetStsToken([]byte("akMsg"), []byte("skMsg"), []byte("stMsg"), "300")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, sk, st, err := p.GetStsToken()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, p.SsoAuth.StsToken)
	if p.SsoAuth.StsToken != nil {
		assert.Equal(t, "300", p.SsoAuth.StsToken.ExpiresAt)
		assert.Equal(t, "akMsg", string(ak))
		assert.Equal(t, "skMsg", string(sk))
		assert.Equal(t, "stMsg", string(st))
	}
}

// TestSetStsToken_PlainText 验证 SetStsToken 在明文模式下直接存储明文 STS token
func TestSetStsToken_PlainText(t *testing.T) {
	c := createTestConfiguration()
	p := Profile{ProfileName: DefaultStr, config: c}
	err := p.SetStsToken([]byte("testAk"), []byte("testSk"), []byte("testSt"), "600")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "testAk", p.SsoAuth.StsToken.AccessKeyId)
	assert.Equal(t, "testSk", p.SsoAuth.StsToken.SecretAccessKey)
	assert.Equal(t, "testSt", p.SsoAuth.StsToken.SecurityToken)
	assert.Equal(t, "600", p.SsoAuth.StsToken.ExpiresAt)
}

// TestGetStsToken 验证 GetStsToken 返回 STS token
func TestGetStsToken(t *testing.T) {
	c := createTestConfiguration()
	p := Profile{ProfileName: DefaultStr, config: c}
	ak, sk, st, err := p.GetStsToken()
	assert.Len(t, ak, 0)
	assert.Len(t, sk, 0)
	assert.Len(t, st, 0)

	err = p.SetStsToken([]byte("ak"), []byte("sk"), []byte("st"), "600")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, sk, st, err = p.GetStsToken()
	assert.Nil(t, err)
	assert.Equal(t, []byte("ak"), ak)
	assert.Equal(t, []byte("sk"), sk)
	assert.Equal(t, []byte("st"), st)
	assert.Equal(t, "600", p.SsoAuth.StsToken.ExpiresAt)
}

// TestGetStsToken_PlainText 验证 GetStsToken 在明文模式下直接返回明文 STS token
func TestGetStsToken_PlainText(t *testing.T) {
	c := createTestConfiguration()
	p := Profile{ProfileName: DefaultStr, config: c}
	err := p.SetStsToken([]byte("akTest"), []byte("skTest"), []byte("stTest"), "600")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, sk, st, err := p.GetStsToken()
	assert.Nil(t, err)
	assert.Equal(t, []byte("akTest"), ak)
	assert.Equal(t, []byte("skTest"), sk)
	assert.Equal(t, []byte("stTest"), st)
	assert.Equal(t, "600", p.SsoAuth.StsToken.ExpiresAt)
}
