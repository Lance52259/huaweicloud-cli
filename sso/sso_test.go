// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package sso

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/AlecAivazis/survey/v2"
	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

func TestMain(m *testing.M) {
	_ = common.SetCliNameAndDefaultPath()
	tempDir, err := os.MkdirTemp("", "hcloud-test-*")
	if err != nil {
		panic(err)
	}
	common.RootPath = tempDir
	common.ConfigPath = filepath.Join(tempDir, "config.json")
	code := m.Run()
	if err := os.RemoveAll(tempDir); err != nil {
		fmt.Fprintf(os.Stderr, "cleanup temp dir failed: %v\n", err)
	}
	os.Exit(code)
}

func TestBuildSsoEndpointWithRegion(t *testing.T) {
	identityCenterUrl = "oidc.%s.myhuaweicloud.com"
	buildSsoEndpointWithRegion("test_region")
	assert.Equal(t, "oidc.test_region.myhuaweicloud.com", identityCenterRegionUrl)
	identityCenterUrl = util.NullString
	identityCenterRegionUrl = util.NullString
}

func TestGetSsoAuth_Other_GetErr(t *testing.T) {
	conf := &config.Conf{GetErr: errors.New("error test")}
	GetSsoAuth(conf, nil)
	assert.Nil(t, conf.Configuration)
	assert.Nil(t, conf.CustomProfile)
}

func TestGetSsoAuth_Config_Not_Exist_Error(t *testing.T) {
	conf := &config.Conf{GetErr: errors.New(util.GetMessageWithOneParam(util.MSG_CONFIG_NOT_EXIST_ERROR, util.CliShortName))}
	GetSsoAuth(conf, nil)
	assert.NotNil(t, conf.Configuration)
	assert.Equal(t, util.TrueStr, conf.Configuration.Warning)
	assert.Equal(t, util.FalseStr, conf.Configuration.AgreePrivacy)
	assert.Nil(t, conf.CustomProfile)
}

func TestGetSsoAuth_GetErr_And_Configuration_Is_Nil(t *testing.T) {
	conf := &config.Conf{GetErr: nil, Configuration: nil}
	GetSsoAuth(conf, nil)
	assert.Nil(t, conf.Configuration.Profiles)
	assert.Nil(t, conf.CustomProfile)
}

func TestGetSsoAuth_GetErr_Is_Nil_And_Configuration_Not_Nil(t *testing.T) {
	conf := &config.Conf{GetErr: nil, Configuration: nil}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	GetSsoAuth(conf, nil)
	assert.Nil(t, conf.Configuration.Profiles)
	assert.Nil(t, conf.CustomProfile)
}

func TestBuildAccountIdQue(t *testing.T) {
	accountIds := map[string]string{"accountId1": "user1"}
	accountIdQue := buildAccountIdQue(accountIds)
	expected := &survey.Select{
		Message: "Choose account name:",
		Options: []string{"accountId1"},
	}
	if assert.Len(t, accountIdQue, 1) {
		assert.Equal(t, "accountName", accountIdQue[0].Name)
		assert.Equal(t, expected, accountIdQue[0].Prompt)
	}
}

func TestBuildPermissionSetNameQue(t *testing.T) {
	permissionSetNames := map[string]string{"agencyUrn1": "permissionSetName1"}
	permissionSetQue := buildPermissionSetNameQue(permissionSetNames)
	expected := &survey.Select{
		Message: "Choose permission set name:",
		Options: []string{"agencyUrn1"},
	}
	if assert.Len(t, permissionSetQue, 1) {
		assert.Equal(t, "permissionSetName", permissionSetQue[0].Name)
		assert.Equal(t, expected, permissionSetQue[0].Prompt)
	}
}

func TestGetSsoToken(t *testing.T) {
	p := &config.Profile{
		ProfileName: "test",
		SsoAuth: &config.SsoAuth{
			ClientIdAndSecret: &config.ClientIdAndSecret{},
			AccessTokenResult: &config.AccessTokenResult{}},
	}
	err := getSsoToken(p)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	}
}

func TestGetStsTokenBySso(t *testing.T) {
	now := time.Now().Unix()
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}

	p, _ := conf.Configuration.GetProfile("test")
	p.AuthMode = common.AkSk
	err := GetStsTokenBySso(conf, &p)
	assert.Nil(t, err)

	p.AuthMode = common.Sso
	err = GetStsTokenBySso(conf, &p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_NO_SSO_LOGIN_ERROR, p.ProfileName, util.CliShortName, p.ProfileName)))

	p.SsoAuth = &config.SsoAuth{
		StsToken:          &config.StsToken{AccessKeyId: "ak", SecretAccessKey: "sk", SecurityToken: "st", ExpiresAt: fmt.Sprint(now + 600)},
		AccessTokenResult: &config.AccessTokenResult{AccessToken: "st", ExpiresAt: "test"}}
	err = GetStsTokenBySso(conf, &p)
	assert.Nil(t, err)

	p.SsoAuth.StsToken.ExpiresAt = fmt.Sprint(now - 600)
	err = GetStsTokenBySso(conf, &p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_NO_SSO_LOGIN_ERROR, p.ProfileName, util.CliShortName, p.ProfileName)))

	p.SsoAuth = &config.SsoAuth{AccessTokenResult: &config.AccessTokenResult{AccessToken: "test_access_token", ExpiresAt: fmt.Sprint(now - 600)}}
	err = GetStsTokenBySso(conf, &p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_CONFIG_SSO_LOGIN_EXPIRED_ERROR, util.CliShortName, p.ProfileName)))

	err = p.SetAccessTokenResult(&config.AccessTokenResult{AccessToken: "test_access_token", ExpiresAt: fmt.Sprint(now + 600)})
	p.SsoAuth.AccountId = "test_account_id"
	p.SsoAuth.AgencyUrn = "test_agency_urn"
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = GetStsTokenBySso(conf, &p)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	}

	p.ExpiresAt = fmt.Sprint(now - 600)
	err = GetStsTokenBySso(conf, &p)
	if assert.NotNil(t, err) {
		assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	}
}

func TestGetStsTokenBySso_No_Account_Id_And_No_Account_Name(t *testing.T) {
	nowTime := time.Now().Unix()
	testConf := &config.Conf{}
	testConf.CreateConfiguration()
	assert.Nil(t, testConf.GetErr)
	if testConf.GetErr != nil {
		return
	}
	p, _ := testConf.Configuration.GetProfile("test")
	p.AuthMode = common.Sso
	err := p.SetAccessTokenResult(&config.AccessTokenResult{AccessToken: "test_access_token", ExpiresAt: fmt.Sprint(nowTime + 600)})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = GetStsTokenBySso(testConf, &p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_NO_SSO_LOGIN_ERROR,
		p.ProfileName, util.CliShortName, p.ProfileName)))
}

func TestGetStsTokenBySso_No_Account_Id_Has_Account_Name(t *testing.T) {
	testConf := &config.Conf{}
	testConf.CreateConfiguration()
	assert.Nil(t, testConf.GetErr)
	if testConf.GetErr != nil {
		return
	}
	testProfile, _ := testConf.Configuration.GetProfile("test")
	testProfile.AuthMode = common.Sso
	err := testProfile.SetAccessTokenResult(&config.AccessTokenResult{
		AccessToken: "test_access_token", ExpiresAt: fmt.Sprint(time.Now().Unix() + 600)})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	testProfile.SsoParam = &config.SsoParam{AccountName: "test_account_name"}
	err = GetStsTokenBySso(testConf, &testProfile)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_SSO_PARAM_WRONG_ERROR,
		testProfile.ProfileName, "AccountName", testProfile.SsoParam.AccountName)))
}

func TestGetStsTokenBySso_No_Agency_Urn_And_No_Permission_Set_Name(t *testing.T) {
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	p, _ := conf.Configuration.GetProfile("test")
	p.AuthMode = common.Sso
	err := p.SetAccessTokenResult(&config.AccessTokenResult{
		AccessToken: "test_access_token", ExpiresAt: fmt.Sprint(time.Now().Unix() + 600)})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.SsoAuth.AccountId = "test_account_id"
	err = GetStsTokenBySso(conf, &p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_CONFIG_NO_SSO_LOGIN_ERROR,
		p.ProfileName, util.CliShortName, p.ProfileName)))
}

func TestGetStsTokenBySso_No_Agency_Urn_Has_Permission_Set_Name(t *testing.T) {
	now := time.Now().Unix()
	testConf := &config.Conf{}
	testConf.CreateConfiguration()
	assert.Nil(t, testConf.GetErr)
	if testConf.GetErr != nil {
		return
	}
	p, _ := testConf.Configuration.GetProfile("test")
	p.AuthMode = common.Sso
	err := p.SetAccessTokenResult(&config.AccessTokenResult{AccessToken: "test_access_token", ExpiresAt: fmt.Sprint(now + 600)})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.SsoAuth.AccountId = "test_account_id"
	p.SsoParam = &config.SsoParam{PermissionSetName: "test_permission_name"}
	err = GetStsTokenBySso(testConf, &p)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_SSO_PARAM_WRONG_ERROR,
		p.ProfileName, "PermissionSetName", p.SsoParam.PermissionSetName)))
}

func TestValidateBrowserURL(t *testing.T) {
	assert.Nil(t, validateBrowserURL("https://myhuaweicloud.com/login.html#"))
	assert.Nil(t, validateBrowserURL("https://oidc.cn-north-7.myhuaweicloud.com/login.html?locale=zh#"))

	assert.NotNil(t, validateBrowserURL("http://myhuaweicloud.com"))
	assert.NotNil(t, validateBrowserURL("javascript:alert(1)"))
	assert.NotNil(t, validateBrowserURL(""))
	assert.NotNil(t, validateBrowserURL("https://"))
	assert.NotNil(t, validateBrowserURL("not-a-url"))
	assert.NotNil(t, validateBrowserURL("ftp://myhuaweicloud.com/file"))

	assert.Nil(t, validateBrowserURL("https://x&calc.exe"))
}

func TestCheckSsoOperate(t *testing.T) {
	result, err := checkSsoOperate(common.InputParams{})
	assert.Nil(t, err)
	assert.Equal(t, util.NullString, result)

	paramMap := common.InputParams{
		config.CliOperate: &common.InputParam{Value: config.Login, HasParsed: true},
	}
	result, err = checkSsoOperate(paramMap)
	assert.Nil(t, err)
	assert.Equal(t, config.Login, result)

	paramMap = common.InputParams{
		config.CliOperate: &common.InputParam{Value: "invalidOperate", HasParsed: true},
	}
	result, err = checkSsoOperate(paramMap)
	assert.NotNil(t, err)
	assert.Equal(t, util.NullString, result)
	if cliErr, ok := err.(util.CliErrorType); ok {
		assert.Contains(t, cliErr.GetErrorMessage(), util.UseError)
	}
}

func TestVisitBrowser_InvalidURL(t *testing.T) {
	msg := visitBrowser("not-a-valid-url")
	assert.NotEmpty(t, msg)

	msg = visitBrowser("")
	assert.NotEmpty(t, msg)
}

func TestSsoLogout(t *testing.T) {
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	p, _ := conf.Configuration.GetProfile("test")
	p.AuthMode = common.Sso
	p.SsoAuth = &config.SsoAuth{
		AccessTokenResult: &config.AccessTokenResult{AccessToken: "test", ExpiresAt: "123"},
	}
	ssoLogout(conf, &p)
	assert.Nil(t, p.SsoAuth)
}

func TestObtainDeviceCodeFromRsp_UrlValidation(t *testing.T) {
	rsp := &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString(
		`{"device_code": "dc123","verification_uri_complete": "http://invalid.com","expires_in": 600}`))}
	dc, err := obtainDeviceCodeFromRsp(rsp)
	assert.NotNil(t, err)
	assert.Nil(t, dc)

	rsp.Body = io.NopCloser(bytes.NewBufferString(
		`{"device_code": "dc123","verification_uri_complete": "https://oidc.cn-north-7.myhuaweicloud.com/login.html#","expires_in": 600}`))
	dc, err = obtainDeviceCodeFromRsp(rsp)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "dc123", dc.DeviceCode)
	assert.Contains(t, dc.VerificationUri, "login.html?locale=")
	assert.Greater(t, dc.ExpireAt, time.Now().Unix())
	assert.InDelta(t, dc.ExpireAt, time.Now().Unix()+600, 5)
}

func TestObtainDeviceCodeFromRsp_MissingDeviceCode(t *testing.T) {
	rsp := &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString(
		`{"verification_uri_complete": "https://test.com","expires_in": 600}`))}
	dc, err := obtainDeviceCodeFromRsp(rsp)
	assert.NotNil(t, err)
	assert.Nil(t, dc)
}

func TestObtainDeviceCodeFromRsp_MissingExpiresIn(t *testing.T) {
	rsp := &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString(
		`{"device_code": "dc123","verification_uri_complete": "https://test.com"}`))}
	dc, err := obtainDeviceCodeFromRsp(rsp)
	assert.NotNil(t, err)
	assert.Nil(t, dc)
}

func TestObtainDeviceCodeFromRsp_EmptyDeviceCode(t *testing.T) {
	rsp := &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewBufferString(
		`{"device_code": "","verification_uri_complete": "https://test.com","expires_in": 600}`))}
	dc, err := obtainDeviceCodeFromRsp(rsp)
	assert.NotNil(t, err)
	assert.Nil(t, dc)
}

func TestGetStsTokenAndAssignment_ParseErrors(t *testing.T) {
	now := time.Now().Unix()
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	p, _ := conf.Configuration.GetProfile("test")
	p.AuthMode = common.Sso
	err := p.SetAccessTokenResult(&config.AccessTokenResult{AccessToken: "test_at", ExpiresAt: fmt.Sprint(now + 600)})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.SsoAuth.AccountId = "test_aid"
	p.SsoAuth.AgencyUrn = "test_urn"

	err = getStsTokenAndAssignment(&p, []byte("test_at"))
	assert.NotNil(t, err)
	assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
}

func TestGetSsoToken_WithClientIdAndSecret(t *testing.T) {
	p := &config.Profile{
		ProfileName: "test",
		SsoAuth: &config.SsoAuth{
			ClientIdAndSecret: &config.ClientIdAndSecret{
				ClientId:     "test_client_id",
				ClientSecret: "test_client_secret",
				ExpiresAt:    fmt.Sprint(time.Now().Unix() + 600),
			},
			AccessTokenResult: &config.AccessTokenResult{},
		},
		SsoParam: &config.SsoParam{
			StartUrl:     "https://test.com",
			CliSsoRegion: "cn-north-7",
		},
	}
	identityCenterUrl = "oidc.%s.myhuaweicloud.com"
	buildSsoEndpointWithRegion("test_region")
	err := getSsoToken(p)
	assert.NotNil(t, err)
	assert.Contains(t, err.(util.CliErrorType).GetErrorMessage(), util.OpenApiError)
	identityCenterUrl = util.NullString
	identityCenterRegionUrl = util.NullString
}

func TestGetSsoAuth_Logout(t *testing.T) {
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}

	ssoProfile := config.Profile{
		ProfileName: "testSSO",
		AuthMode:    common.Sso,
		SsoParam: &config.SsoParam{
			StartUrl:     "https://test.com",
			CliSsoRegion: "cn-north-7",
		},
		SsoAuth: &config.SsoAuth{
			AccessTokenResult: &config.AccessTokenResult{AccessToken: "test", ExpiresAt: "123"},
		},
	}
	conf.Configuration.Profiles = append(conf.Configuration.Profiles, ssoProfile)

	paramMap := common.InputParams{
		config.ProfileOldParam: &common.InputParam{Value: "testSSO", HasParsed: true},
		config.CliOperate:      &common.InputParam{Value: config.Logout, HasParsed: true},
	}

	GetSsoAuth(conf, paramMap)
}

func TestGetSsoAuth_LoginWithProfile(t *testing.T) {
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}

	ssoProfile := config.Profile{
		ProfileName: "testSSO",
		AuthMode:    common.Sso,
		SsoParam: &config.SsoParam{
			StartUrl:     "https://test.com",
			CliSsoRegion: "cn-north-7",
		},
		SsoAuth: &config.SsoAuth{
			ClientIdAndSecret: &config.ClientIdAndSecret{
				ClientId:     "test_id",
				ClientSecret: "test_secret",
				ExpiresAt:    fmt.Sprint(time.Now().Unix() + 600),
			},
			AccessTokenResult: &config.AccessTokenResult{},
		},
	}
	conf.Configuration.Profiles = append(conf.Configuration.Profiles, ssoProfile)

	paramMap := common.InputParams{
		config.ProfileOldParam: &common.InputParam{Value: "testSSO", HasParsed: true},
	}

	identityCenterUrl = "oidc.%s.myhuaweicloud.com"
	buildSsoEndpointWithRegion("cn-north-7")

	GetSsoAuth(conf, paramMap)

	identityCenterUrl = util.NullString
	identityCenterRegionUrl = util.NullString
}

func TestGetSsoAuth_InvalidOperate(t *testing.T) {
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}

	paramMap := common.InputParams{
		config.CliOperate: &common.InputParam{Value: "invalidOperate", HasParsed: true},
	}

	GetSsoAuth(conf, paramMap)
}

func TestGetAccountToken_Timeout(t *testing.T) {
	p := &config.Profile{
		SsoAuth: &config.SsoAuth{
			ClientIdAndSecret: &config.ClientIdAndSecret{
				ClientId:     "test",
				ClientSecret: "test",
				ExpiresAt:    fmt.Sprint(time.Now().Unix() + 600),
			},
		},
		SsoParam: &config.SsoParam{
			StartUrl: "https://test.com",
		},
	}
	deviceCode := &DeviceCode{
		DeviceCode:      "test",
		VerificationUri: "https://test.com",
		ExpireAt:        time.Now().Unix() - 1, // Already expired
	}
	result, err := getAccountToken(p, deviceCode, "test msg")
	assert.NotNil(t, err)
	assert.Nil(t, result)
}

func TestVisitBrowser_ValidUrl(t *testing.T) {
	msg := visitBrowser("https://127.0.0.1:1/test")
	assert.NotEmpty(t, msg)
}

func TestGetSsoAuth_LoginWithProfileAndNoProfileParam(t *testing.T) {
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}

	ssoProfile := config.Profile{
		ProfileName: "testSSO2",
		AuthMode:    common.Sso,
		SsoParam: &config.SsoParam{
			StartUrl:     "https://test.com",
			CliSsoRegion: "cn-north-7",
		},
		SsoAuth: &config.SsoAuth{
			ClientIdAndSecret: &config.ClientIdAndSecret{
				ClientId:     "test_id",
				ClientSecret: "test_secret",
				ExpiresAt:    fmt.Sprint(time.Now().Unix() + 600),
			},
			AccessTokenResult: &config.AccessTokenResult{},
		},
	}
	conf.Configuration.Profiles = append(conf.Configuration.Profiles, ssoProfile)
	conf.Configuration.CurrentProfile = "testSSO2"

	paramMap := common.InputParams{
		config.CliProfile: &common.InputParam{Value: "testSSO2", HasParsed: true},
	}

	identityCenterUrl = "oidc.%s.myhuaweicloud.com"
	buildSsoEndpointWithRegion("cn-north-7")

	GetSsoAuth(conf, paramMap)

	identityCenterUrl = util.NullString
	identityCenterRegionUrl = util.NullString
}

func TestGetAccountToken_RequestFails(t *testing.T) {
	p := &config.Profile{
		SsoAuth: &config.SsoAuth{
			ClientIdAndSecret: &config.ClientIdAndSecret{
				ClientId:     "test",
				ClientSecret: "test",
				ExpiresAt:    fmt.Sprint(time.Now().Unix() + 600),
			},
		},
		SsoParam: &config.SsoParam{
			StartUrl: "https://test.com",
		},
	}
	deviceCode := &DeviceCode{
		DeviceCode:      "test",
		VerificationUri: "https://test.com",
		ExpireAt:        time.Now().Unix() + 10, // Not expired yet
	}
	identityCenterUrl = "oidc.%s.myhuaweicloud.com"
	buildSsoEndpointWithRegion("test_region")
	result, err := getAccountToken(p, deviceCode, "test msg")
	assert.NotNil(t, err)
	assert.Nil(t, result)
	identityCenterUrl = util.NullString
	identityCenterRegionUrl = util.NullString
}

func TestSsoLogout_SaveError(t *testing.T) {
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	p, _ := conf.Configuration.GetProfile("test")
	p.AuthMode = common.Sso
	p.SsoAuth = &config.SsoAuth{
		AccessTokenResult: &config.AccessTokenResult{AccessToken: "test", ExpiresAt: "123"},
	}

	originalConfigPath := common.ConfigPath
	common.ConfigPath = "/nonexistent/path/to/config.json"
	defer func() { common.ConfigPath = originalConfigPath }()

	ssoLogout(conf, &p)
}

func TestGetSsoAuth_SaveError(t *testing.T) {
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}

	ssoProfile := config.Profile{
		ProfileName: "testSSO3",
		AuthMode:    common.Sso,
		SsoParam: &config.SsoParam{
			StartUrl:     "https://test.com",
			CliSsoRegion: "cn-north-7",
		},
		SsoAuth: &config.SsoAuth{
			ClientIdAndSecret: &config.ClientIdAndSecret{
				ClientId:     "test_id",
				ClientSecret: "test_secret",
				ExpiresAt:    fmt.Sprint(time.Now().Unix() + 600),
			},
			AccessTokenResult: &config.AccessTokenResult{},
		},
	}
	conf.Configuration.Profiles = append(conf.Configuration.Profiles, ssoProfile)

	paramMap := common.InputParams{
		config.ProfileOldParam: &common.InputParam{Value: "testSSO3", HasParsed: true},
	}

	identityCenterUrl = "oidc.%s.myhuaweicloud.com"
	buildSsoEndpointWithRegion("cn-north-7")

	originalConfigPath := common.ConfigPath
	common.ConfigPath = "/nonexistent/path/to/config.json"
	defer func() {
		common.ConfigPath = originalConfigPath
		identityCenterUrl = util.NullString
		identityCenterRegionUrl = util.NullString
	}()

	GetSsoAuth(conf, paramMap)
}

func TestGetStsTokenAndAssignment_WithLocalServer(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		fmt.Fprint(w, `{"agency_credentials":{"access_key_id":"test_aki","secret_access_key":"test_sa","session_token":"test_st","expiration":9999.9}}`)
	}))
	defer server.Close()

	cmd := model.NewMiddleCommand(&config.Conf{}, nil)
	model.BuildSkpSecureVerify(cmd, common.InputParams{})
	defer func() { model.ClientSkipSecureVerify = nil }()

	identityCenterPortalUrl = strings.TrimPrefix(server.URL, "https://")
	defer func() { identityCenterPortalUrl = "" }()

	now := time.Now().Unix()
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	p, _ := conf.Configuration.GetProfile("test")
	p.AuthMode = common.Sso
	err := p.SetAccessTokenResult(&config.AccessTokenResult{AccessToken: "test_at", ExpiresAt: fmt.Sprint(now + 600)})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.SsoAuth.AccountId = "test_aid"
	p.SsoAuth.AgencyUrn = "test_urn"

	_, err = sendRequestForStsToken([]byte("test_at"), "test_aid", "test_urn")
	if err == nil {
		err = getStsTokenAndAssignment(&p, []byte("test_at"))
		assert.Nil(t, err)
	}
}

func TestGetStsTokenAndAssignment_MissingFields(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		fmt.Fprint(w, `{"agency_credentials":{"secret_access_key":"test_sa","session_token":"test_st","expiration":9999.9}}`)
	}))
	defer server.Close()

	_buildSkipSecureVerifyForTest(t)

	identityCenterPortalUrl = strings.TrimPrefix(server.URL, "https://")
	defer func() { identityCenterPortalUrl = "" }()

	now := time.Now().Unix()
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	p, _ := conf.Configuration.GetProfile("test")
	p.AuthMode = common.Sso
	err := p.SetAccessTokenResult(&config.AccessTokenResult{AccessToken: "test_at", ExpiresAt: fmt.Sprint(now + 600)})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.SsoAuth.AccountId = "test_aid"
	p.SsoAuth.AgencyUrn = "test_urn"

	stsTokenMap, err := sendRequestForStsToken([]byte("test_at"), "test_aid", "test_urn")
	if err == nil && stsTokenMap != nil {
		err = getStsTokenAndAssignment(&p, []byte("test_at"))
		assert.NotNil(t, err) // Should fail because access_key_id is missing
	}
}

func TestGetAccountId_WrongAccountName(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		fmt.Fprint(w, `{"account_list":[{"account_id":"test_aid","account_name":"test_account"}]}`)
	}))
	defer server.Close()

	_buildSkipSecureVerifyForTest(t)

	identityCenterPortalUrl = strings.TrimPrefix(server.URL, "https://")
	defer func() { identityCenterPortalUrl = "" }()

	p := &config.Profile{
		AuthMode: common.Sso,
		SsoParam: &config.SsoParam{
			AccountName:  "wrong_account",
			StartUrl:     "https://test.com",
			CliSsoRegion: "cn-north-7",
		},
		SsoAuth: &config.SsoAuth{},
	}

	_, err := sendRequestForAccountId([]byte("test_at"))
	if err == nil {
		err = getAccountId(p, []byte("test_at"))
		assert.NotNil(t, err)
	}
}

func TestGetAgencyUrn_WrongPermissionSet(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		fmt.Fprint(w, `{"agency_list":[{"permission_set_name":"test_ps","agency_urn":"test_urn"}]}`)
	}))
	defer server.Close()

	_buildSkipSecureVerifyForTest(t)

	identityCenterPortalUrl = strings.TrimPrefix(server.URL, "https://")
	defer func() { identityCenterPortalUrl = "" }()

	p := &config.Profile{
		AuthMode: common.Sso,
		SsoParam: &config.SsoParam{
			PermissionSetName: "wrong_ps",
			StartUrl:          "https://test.com",
			CliSsoRegion:      "cn-north-7",
		},
		SsoAuth: &config.SsoAuth{},
	}

	_, err := sendRequestForPermissionSetName([]byte("test_at"), "test_aid")
	if err == nil {
		err = getAgencyUrn(p, []byte("test_at"), "test_aid")
		assert.NotNil(t, err)
	}
}

func TestGetAccountId_Success(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		fmt.Fprint(w, `{"account_list":[{"account_id":"test_aid","account_name":"test_account"}]}`)
	}))
	defer server.Close()

	_buildSkipSecureVerifyForTest(t)

	identityCenterPortalUrl = strings.TrimPrefix(server.URL, "https://")
	defer func() { identityCenterPortalUrl = "" }()

	p := &config.Profile{
		AuthMode: common.Sso,
		SsoParam: &config.SsoParam{
			AccountName:  "test_account",
			StartUrl:     "https://test.com",
			CliSsoRegion: "cn-north-7",
		},
		SsoAuth: &config.SsoAuth{},
	}

	_, err := sendRequestForAccountId([]byte("test_at"))
	if err == nil {
		err = getAccountId(p, []byte("test_at"))
		assert.Nil(t, err)
		assert.Equal(t, "test_aid", p.SsoAuth.AccountId)
	}
}

func TestGetAgencyUrn_Success(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		fmt.Fprint(w, `{"agency_list":[{"permission_set_name":"test_ps","agency_urn":"test_urn"}]}`)
	}))
	defer server.Close()

	_buildSkipSecureVerifyForTest(t)

	identityCenterPortalUrl = strings.TrimPrefix(server.URL, "https://")
	defer func() { identityCenterPortalUrl = "" }()

	p := &config.Profile{
		AuthMode: common.Sso,
		SsoParam: &config.SsoParam{
			PermissionSetName: "test_ps",
			StartUrl:          "https://test.com",
			CliSsoRegion:      "cn-north-7",
		},
		SsoAuth: &config.SsoAuth{},
	}

	_, err := sendRequestForPermissionSetName([]byte("test_at"), "test_aid")
	if err == nil {
		err = getAgencyUrn(p, []byte("test_at"), "test_aid")
		assert.Nil(t, err)
		assert.Equal(t, "test_urn", p.SsoAuth.AgencyUrn)
	}
}

func TestGetStsTokenAndAssignment_Success(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(200)
		fmt.Fprint(w, `{"agency_credentials":{"access_key_id":"test_aki","secret_access_key":"test_sa","session_token":"test_st","expiration":9999.9}}`)
	}))
	defer server.Close()

	_buildSkipSecureVerifyForTest(t)

	identityCenterPortalUrl = strings.TrimPrefix(server.URL, "https://")
	defer func() { identityCenterPortalUrl = "" }()

	now := time.Now().Unix()
	conf := &config.Conf{}
	conf.CreateConfiguration()
	assert.Nil(t, conf.GetErr)
	if conf.GetErr != nil {
		return
	}
	p, _ := conf.Configuration.GetProfile("test")
	p.AuthMode = common.Sso
	err := p.SetAccessTokenResult(&config.AccessTokenResult{AccessToken: "test_at", ExpiresAt: fmt.Sprint(now + 600)})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	p.SsoAuth.AccountId = "test_aid"
	p.SsoAuth.AgencyUrn = "test_urn"

	_, err = sendRequestForStsToken([]byte("test_at"), "test_aid", "test_urn")
	if err == nil {
		err = getStsTokenAndAssignment(&p, []byte("test_at"))
		assert.Nil(t, err)
		if err == nil {
			assert.NotNil(t, p.SsoAuth.StsToken)
			assert.Equal(t, "test_aki", p.SsoAuth.StsToken.AccessKeyId)
		}
	}
}

func _buildSkipSecureVerifyForTest(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("y\n")); err != nil {
		t.Fatal(err)
	}
	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	oldStdin := os.Stdin
	os.Stdin = r
	defer func() {
		os.Stdin = oldStdin
		if err := r.Close(); err != nil {
			t.Fatal(err)
		}
	}()

	cmd := model.NewMiddleCommand(&config.Conf{}, nil)
	params := common.InputParams{
		config.CliSkipSecureVerify: &common.InputParam{Value: util.TrueStr, HasParsed: true},
	}
	model.BuildSkpSecureVerify(cmd, params)
	t.Cleanup(func() { model.ClientSkipSecureVerify = nil })
}
