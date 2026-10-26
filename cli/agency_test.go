// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

// TestBuildEcsAgProfile 验证 buildEcsAgProfile 在无效请求协议下返回错误和空 profile
func TestBuildEcsAgProfile(t *testing.T) {
	originUrl := ecsAgencyAKSKUrl
	ecsAgencyAKSKUrl = ""
	defer func() { ecsAgencyAKSKUrl = originUrl }()
	profile, err := buildEcsAgProfile()
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR,
		util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString))))
	assert.True(t, len(profile.AccessKeyId) == 0)
	assert.True(t, len(profile.SecretAccessKey) == 0)
}

func TestGetEcsAgTempAKSK(t *testing.T) {
	originUrl := ecsAgencyAKSKUrl
	ecsAgencyAKSKUrl = ""
	defer func() { ecsAgencyAKSKUrl = originUrl }()
	profile := &config.Profile{}
	err := getEcsAgTempAKSK(profile)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_GET_ECS_AGENCY_CREDENTIAL_RESPONSE_ERROR,
		util.GetMessageWithOneParam(util.MSG_INVALID_REQUEST_PROTOCOL_ERROR, util.NullString))))
	assert.True(t, len(profile.AccessKeyId) == 0)
	assert.True(t, len(profile.SecretAccessKey) == 0)
}

// TestGetAgCredentialFromResponse 验证 getAgCredFromResponse 解析 ECS agency 凭证响应并设置 V2 临时配置
func TestGetAgCredentialFromResponse(t *testing.T) {
	agProfile := &config.Profile{}
	responseBodyMap := map[string]interface{}{}
	err := getAgCredFromResponse(responseBodyMap, agProfile)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR)))

	responseBodyMap = map[string]interface{}{"credential": "2021-10-08T10:48:22.542000Z"}
	err = getAgCredFromResponse(responseBodyMap, agProfile)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR)))

	responseBodyMap = map[string]interface{}{"credential": map[string]interface{}{"expires_at": "2021-10-08T10:48:22.542000Z"}}
	err = getAgCredFromResponse(responseBodyMap, agProfile)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR)))

	responseBodyMap = map[string]interface{}{"credential": map[string]interface{}{"access": 123}}
	err = getAgCredFromResponse(responseBodyMap, agProfile)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_GET_ECS_AGENCY_CREDENTIAL_FAILED_ERROR)))

	responseBodyMap = map[string]interface{}{
		"credential": map[string]interface{}{
			"access":        "TestAK",
			"secret":        "TestSK",
			"securitytoken": "TestSecurityToken"}}
	err = getAgCredFromResponse(responseBodyMap, agProfile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, sk, st, err := agProfile.GetAKSKSecToken()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "TestAK", string(ak))
	assert.Equal(t, "TestSK", string(sk))
	assert.Equal(t, "TestSecurityToken", string(st))
}

func TestGetAgCredFromResponse_CredBytesPassedToProfile(t *testing.T) {
	agProfile := &config.Profile{}
	responseBodyMap := map[string]interface{}{
		"credential": map[string]interface{}{
			"access":        "SensitiveAK",
			"secret":        "SensitiveSK",
			"securitytoken": "SensitiveST"}}
	err := getAgCredFromResponse(responseBodyMap, agProfile)
	assert.Nil(t, err)

	ak, sk, st, err := agProfile.GetAKSKSecToken()
	assert.Nil(t, err)
	assert.Equal(t, "SensitiveAK", string(ak))
	assert.Equal(t, "SensitiveSK", string(sk))
	assert.Equal(t, "SensitiveST", string(st))
}

func TestBuildProfileByAg(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{Region: "cn-north-7"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.HasProjectIdParam = true
	ctx.Options = common.InputParams{config.ProfileParam: &common.InputParam{Value: "test", HasParsed: true}}
	ctx.AuthParams = common.InputParams{config.AgDomainName: &common.InputParam{Value: "test", HasParsed: true}}
	err = buildProfileByAg(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, config.AgDomainId+util.RefSeparator+config.AgDomainName+util.Comma+config.AgName)))

	ctx.AuthParams[config.AgName] = &common.InputParam{Value: "test", HasParsed: true}
	ctx.Options[config.ModeParam] = &common.InputParam{Value: "test", HasParsed: true}
	err = buildProfileByAg(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_MODE_NOT_MATCH_OTHER_AUTH_PARAMS_ERROR, string(common.Agency), config.ModeParam, string(common.Agency))))
}

func TestBuildProfileByAg_SourceProfile(t *testing.T) {
	ctx, err := prepareContextForAgProfileForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Options[config.ProfileParam] = &common.InputParam{Value: "testA", HasParsed: true}
	ctx.AuthParams[config.SourceProfile] = &common.InputParam{Value: "testCreateAndSetProfileByAg", HasParsed: true}
	ctx.AuthParams[config.UserNameParam] = &common.InputParam{Value: "test", HasParsed: true}
	err = buildProfileByAg(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_SPECIFY_WITH_OTHERS_ERROR)))

	delete(ctx.AuthParams, config.UserNameParam)
	err = buildProfileByAg(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testCreateAndSetProfileByAg")))
}

// mockIamAuthFailure 将 IAM 请求指向本地 mock 服务，使其返回包含指定 message 的 401 错误。
// 通过覆盖全局变量 iamApiHost 实现 host 替换（buildIamCommand 在 iamApiHost 为空时才会按 region 重新获取 host）。
// 测试结束时自动恢复 iamApiHost / ClientSkipSecureVerify 的全局状态。
func mockIamAuthFailure(t *testing.T, message string) {
	t.Helper()
	mock := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		if _, err := w.Write([]byte(`{"error":{"message":"` + message + `"}}`)); err != nil {
			util.CLIDebug("Failed to write IAM auth mock response. Cause: " + err.Error())
		}
	}))
	t.Cleanup(mock.Close)
	origHostList, origSkip := iamApiHost, model.ClientSkipSecureVerify
	iamApiHost = []string{strings.TrimPrefix(mock.URL, "https://")}
	model.ClientSkipSecureVerify = &model.SkipSecureVerify{}
	model.ClientSkipSecureVerify.SetIsSkpSecureVerify(true)
	// 请求失败时错误响应体可能被写入共享的全局 write buffer,需一并清理,避免污染后续测试断言
	t.Cleanup(func() {
		iamApiHost, model.ClientSkipSecureVerify = origHostList, origSkip
		write.Reset()
	})
}

func TestBuildProfileByAg_AKSK(t *testing.T) {
	ctx, err := prepareContextForAgProfileForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.AuthParams[config.AccessKeyParam] = &common.InputParam{Value: "test", HasParsed: true}
	err = buildProfileByAg(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, config.AccessKeyParam+util.Comma+config.SecretKeyParam)))

	ctx.AuthParams[config.SecretKeyParam] = &common.InputParam{Value: "test", HasParsed: true}
	err = buildProfileByAg(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, config.RegionParam)))

	ctx.Command.Profile.Region = "cn-north-7"
	mockIamAuthFailure(t, "Incorrect IAM authentication information")
	err = buildProfileByAg(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Incorrect IAM authentication information")
	}
}

func TestBuildProfileByAg_Account(t *testing.T) {
	ctx, err := prepareContextForAgProfileForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.AuthParams[config.UserNameParam] = &common.InputParam{Value: "test", HasParsed: true}
	err = buildProfileByAg(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR,
		config.UserNameParam+util.Comma+config.PasswordParam+util.Comma+config.DomainParam)))

	ctx.AuthParams[config.PasswordParam] = &common.InputParam{Value: "test", HasParsed: true}
	ctx.AuthParams[config.DomainParam] = &common.InputParam{Value: "test", HasParsed: true}
	mockIamAuthFailure(t, "Unauthorized")
	err = buildProfileByAg(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Unauthorized")
	}
}

func TestCreateAndSetProfileByAg_Token(t *testing.T) {
	ctx, err := prepareContextForAgProfileForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Profile.Region = "cn-north-7"
	ctx.AuthParams[config.XAuthTokenParam] = &common.InputParam{Value: "test", HasParsed: true}
	mockIamAuthFailure(t, "Incorrect IAM authentication information")
	err = buildProfileByAg(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Incorrect IAM authentication information")
	}
}

func TestBuildProfileByAg_Profile(t *testing.T) {
	ctx, err := prepareContextForAgProfileForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Profile.Region = "cn-north-7"
	ctx.Command.Conf.CustomProfile = &config.Profile{SourceProfile: "testBB"}
	err = buildProfileByAg(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testBB")))
}

func TestBuildTempAgProfile(t *testing.T) {
	ctx, err := prepareContextForAgProfileForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = buildTempAgProfile(ctx)
	assert.Nil(t, err)
	if err != nil {
		return
	}

	ctx.Options[config.ModeOldParam] = &common.InputParam{Value: "test", HasParsed: true}
	err = buildTempAgProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithThreeParam(util.MSG_MODE_NOT_MATCH_OTHER_AUTH_PARAMS_ERROR, string(common.Agency), config.ModeOldParam, string(common.Agency))))
	delete(ctx.AuthParams, config.AgName)
	err = buildTempAgProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, config.AgDomainId+util.RefSeparator+config.AgDomainName+util.Comma+config.AgName)))
}

func TestGetAgToken(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{Region: "test"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	test := common.InputParam{Value: "test", HasParsed: true}
	err = getAgToken(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)))

	ctx.AuthParams[config.XAuthTokenOldParam] = &test
	mockIamAuthFailure(t, "Incorrect IAM authentication information")
	err = getAgToken(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Incorrect IAM authentication information")
	}

	ctx.AuthParams[config.UserNameOldParam] = &test
	ctx.AuthParams[config.PasswordOldParam] = &test
	ctx.AuthParams[config.DomainOldParam] = &test
	mockIamAuthFailure(t, "Unauthorized")
	err = getAgToken(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Unauthorized")
	}

	ctx.AuthParams[config.AccessKeyOldParam] = &test
	ctx.AuthParams[config.SecretKeyOldParam] = &test
	mockIamAuthFailure(t, "Incorrect IAM authentication information")
	err = getAgToken(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Incorrect IAM authentication information")
	}

	ctx.AuthParams[config.SourceProfile] = &test
	err = getAgToken(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_SPECIFY_WITH_OTHERS_ERROR)))
}

func prepareConfigureWithProfileForTest(paramMap common.InputParams, profile *config.Profile, profileNames ...string) (*model.Context, error) {
	ctx, err := prepareContextForTest(profile)
	if err != nil {
		return ctx, err
	}
	for _, profileName := range profileNames {
		if err = config.ModifyProfile(ctx.Command.Conf.Configuration, profileName, paramMap); err != nil {
			return ctx, err
		}
	}
	return ctx, nil
}

func prepareContextForTest(profile *config.Profile) (*model.Context, error) {
	conf := &config.Conf{}
	conf.CreateConfiguration()
	if conf.GetErr == nil {
		conf.Configuration.Language = util.LangCn
		if profile != nil {
			profile.SetConfiguration(conf.Configuration)
		}
		return model.NewMiddleContext(conf, profile), nil
	}
	return nil, conf.GetErr
}

func TestGetAgTokenBySourceProfile_ParamError(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{Region: "test"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.AuthParams[config.AccessKeyOldParam] = &common.InputParam{Value: "test", HasParsed: true}
	err = getAgTokenBySourceProfile(ctx, "test01")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessage(util.MSG_SOURCE_PROFILE_CAN_NOT_SPECIFY_WITH_OTHERS_ERROR)))
}

func TestGetAgTokenBySourceProfile_ProfileNotExist(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{Region: "test"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = getAgTokenBySourceProfile(ctx, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test")))
}

func TestGetAgTokenBySourceProfile_NoAgencyParam(t *testing.T) {
	paramMap := common.InputParams{
		config.ModeOldParam:      &common.InputParam{Value: string(common.AkSk), HasParsed: true},
		config.AccessKeyOldParam: &common.InputParam{Value: "testAk", HasParsed: true},
		config.SecretKeyOldParam: &common.InputParam{Value: "testSk", HasParsed: true},
		config.RegionOldParam:    &common.InputParam{Value: "cn-north-1", HasParsed: true},
		config.ProjectIdOldParam: &common.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true}}
	ctx, err := prepareConfigureWithProfileForTest(paramMap, &config.Profile{Region: "test"}, "test", "test01")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = getAgTokenBySourceProfile(ctx, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR,
		string(common.Agency), "test01", "cli-agency-domain-id/cli-agency-domain-name")))

	ctx.Command.Conf.CustomProfile = &config.Profile{AgencyDomainName: "test", ProfileName: "test01"}
	err = getAgTokenBySourceProfile(ctx, "test")
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(common.Agency), "test01", config.AgName)))
}

func TestGetAgTokenBySourceProfile(t *testing.T) {
	paramMap := common.InputParams{
		config.ModeParam:      &common.InputParam{Value: string(common.AkSk), HasParsed: true},
		config.AccessKeyParam: &common.InputParam{Value: "testAk", HasParsed: true},
		config.SecretKeyParam: &common.InputParam{Value: "testSk", HasParsed: true},
	}
	ctx, err := prepareConfigureWithProfileForTest(paramMap, &config.Profile{Region: "test"}, "test", "test01")
	ctx.Command.Conf.CustomProfile = &config.Profile{AgencyDomainName: "test", ProfileName: "test01", AgencyName: "test", AgencyDomainId: "test"}
	mockIamAuthFailure(t, "Incorrect IAM authentication information")
	err = getAgTokenBySourceProfile(ctx, "test")
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Incorrect IAM authentication information")
	}
	ctx.AuthParams[config.AgDomainName] = &common.InputParam{Value: "test", HasParsed: true}
	mockIamAuthFailure(t, "Incorrect IAM authentication information")
	err = getAgTokenBySourceProfile(ctx, "test")
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Incorrect IAM authentication information")
	}
}

func TestGetAgTokenByAkSk(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{Region: "test"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	test := common.InputParam{Value: "test", HasParsed: true}
	err = getAgTokenByAkSk(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, "cli-access-key,cli-secret-key")))

	ctx.AuthParams[config.AccessKeyOldParam] = &test
	ctx.AuthParams[config.SecretKeyOldParam] = &test
	mockIamAuthFailure(t, "Incorrect IAM authentication information")
	err = getAgTokenByAkSk(ctx)
	assert.NotNil(t, err)
	if err != nil {
		assert.Contains(t, err.Error(), "Incorrect IAM authentication information")
	}
}

func TestGetAgTokenByAccount(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{Region: "test"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	test := common.InputParam{Value: "test", HasParsed: true}
	err = getAgTokenByAccount(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithOneParam(util.MSG_CONFIG_PARAM_MUST_COMBINE_ERROR, "cli-username,cli-password,cli-domain")))

	ctx.AuthParams[config.UserNameOldParam] = &test
	ctx.AuthParams[config.PasswordOldParam] = &test
	ctx.AuthParams[config.DomainOldParam] = &test
	err = getAgTokenByAccount(ctx)
	assert.NotNil(t, err)
	if err != nil {
		if cliErr, ok := err.(util.CliErrorType); ok {
			assert.Contains(t, cliErr.GetErrorMessage(), util.OpenApiError)
		} else {
			assert.Fail(t, fmt.Sprintf("expected CliErrorType, got %T", err))
		}
	}
}

func TestGetAgTokenByToken(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{Region: "test"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	test := common.InputParam{Value: "test", HasParsed: true}
	err = getAgTokenByToken(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(common.XAuthToken), config.XAuthTokenParam)))

	ctx.AuthParams[config.XAuthTokenOldParam] = &test
	ctx.Command.Profile.Region = "cn-north-7"
	err = getAgTokenByToken(ctx)
	assert.NotNil(t, err)
	if err != nil {
		if cliErr, ok := err.(util.CliErrorType); ok {
			assert.Contains(t, cliErr.GetErrorMessage(), util.OpenApiError)
		} else {
			assert.Fail(t, fmt.Sprintf("expected CliErrorType, got %T", err))
		}
	}
}

func TestGetAgTokenByProfile(t *testing.T) {
	ctx, err := prepareContextForTest(&config.Profile{Region: "test"})
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = getAgTokenByProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILES_NOT_EXIST_ERROR, util.CliShortName)))

	paramMap := common.InputParams{
		config.ModeOldParam:  &common.InputParam{Value: string(common.Agency), HasParsed: true},
		config.SourceProfile: &common.InputParam{Value: "test01", HasParsed: true},
		config.AgName:        &common.InputParam{Value: "test", HasParsed: true},
		config.AgDomainName:  &common.InputParam{Value: "test", HasParsed: true},
	}
	ctx, err = prepareConfigureWithProfileForTest(paramMap, &config.Profile{Region: "test"}, "test")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = getAgTokenByProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test01")))

	ctx.Options[config.ProfileOldParam] = &common.InputParam{Value: "test", HasParsed: true}
	err = getAgTokenByProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "test01")))

	ctx.Command.Conf.CustomProfile = &config.Profile{ProfileName: "test01"}
	err = getAgTokenByProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(common.Agency), "test01", config.SourceProfile)))

	err = getAgTokenByProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError,
		util.GetMessageWithThreeParam(util.MSG_PARAM_CANNOT_BE_EMPTY_WHEN_AUTH_MODE_ASSUMED_ERROR, string(common.Agency), "test01", config.SourceProfile)))
}

func TestObtainAgencyTokenFromRemote(t *testing.T) {
	ctx, err := prepareContextForAgProfileForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	profile := config.Profile{ProfileName: "testAg", Region: "cn-north-7",
		AgencyDomainId: "testDomainIdValueForNormalLength", AgencyName: "TEST", SourceProfile: "testTK"}
	token, err := obtainAgencyTokenFromRemote(ctx, profile)
	assert.Len(t, token, 0)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "build request host failed")))

	ctx.Command.Request = model.CLIRequest{Body: []string{"testBody"}, HostList: []string{"testHost"}}
	token, err = obtainAgencyTokenFromRemote(ctx, profile)
	assert.Len(t, token, 0)
	util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_ACCESS_TARGET_API_FAILED_ERROR,
		`missing protocol scheme`)))
}

func TestConvertAgProfileToTokenProfile(t *testing.T) {
	ctx, err := prepareContextForAgProfileForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Profile.Region = "test"
	ctx.Command.Conf.CustomProfile = &config.Profile{ProfileName: "testAg", Region: "cn-north-7",
		AgencyDomainId: "testDomainIdValueForNormalLength", AgencyName: "TEST", SourceProfile: "testTK"}
	tempProfile := *(ctx.Command.Conf.CustomProfile)
	ctx.Command.Profile = &tempProfile

	ctx.Command.Profile.AuthMode = common.Agency
	err = convertAgProfileToTokenProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testTK")))

	paramMap := common.InputParams{
		config.ModeOldParam:       &common.InputParam{Value: string(common.XAuthToken), HasParsed: true},
		config.XAuthTokenOldParam: &common.InputParam{Value: "test", HasParsed: true},
		config.ProjectIdOldParam:  &common.InputParam{Value: "testProjectIdValueOfNormalLength", HasParsed: true},
	}
	tempCtx, err := prepareConfigureWithProfileForTest(paramMap, nil, "testTK")
	if err != nil {
		return
	}
	ctx.Command.Conf.Configuration = tempCtx.Command.Conf.Configuration
	ctx.Command.Conf.CustomProfile.AgencyDomainName = "test"
	err = convertAgProfileToTokenProfile(ctx)
	assert.NotNil(t, err)
	if err != nil {
		if cliErr, ok := err.(util.CliErrorType); ok {
			assert.Contains(t, cliErr.GetErrorMessage(), util.OpenApiError)
		} else {
			assert.Fail(t, fmt.Sprintf("expected CliErrorType, got %T", err))
		}
	}
}

func TestBuildGlobalScopeForAgToken(t *testing.T) {
	params := common.InputParams{
		config.AgDomainId:   &common.InputParam{Value: "testA", HasParsed: true},
		config.AgDomainName: &common.InputParam{Value: "testB", HasParsed: true},
	}
	targetParams := common.InputParams{}
	buildGlobalScopeForAgToken(params, targetParams)
	assert.Len(t, targetParams, 2)
}
