// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/config"
	"hwcloudcli/model"
	"hwcloudcli/util"
)

func TestConvertArProfileToAKSKProfile_NoAssumeRoleProfile(t *testing.T) {
	ctx, err := prepareContextForArProfileForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Profile.Region = "test"
	ctx.Command.Conf.CustomProfile = &config.Profile{}
	tempProfile := *(ctx.Command.Conf.CustomProfile)
	ctx.Command.Profile = &tempProfile

	ctx.Command.Profile.AuthMode = common.AkSk
	err = convertArProfileToAKSKProfile(ctx)
	assert.Nil(t, err)
}

func TestConvertArProfileToAKSKProfile_ValidProfile(t *testing.T) {
	ctx, err := prepareContextForArProfileForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Profile.Region = "test"
	ctx.Command.Conf.CustomProfile = &config.Profile{ProfileName: "test"}
	tempProfile := *(ctx.Command.Conf.CustomProfile)
	ctx.Command.Profile = &tempProfile

	ctx.Command.Profile.AuthMode = common.AssumeRole
	err = convertArProfileToAKSKProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_AGENCY_PARAM_MISSED_ERROR,
		util.GetMessageWithThreeParam(util.MSG_SPECIFIED_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, "test",
			string(common.AssumeRole), config.CliAgDomainId+util.RefSeparator+
				config.CliAgDomainName+util.Comma+config.CliAgName+util.Comma+config.CliSourceProfile))))
}

func TestConvertArProfileToAKSKProfile_NoSourceProfile(t *testing.T) {
	ctx, err := prepareContextForArProfileForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Profile.Region = "test"
	ctx.Command.Conf.CustomProfile = &config.Profile{ProfileName: "testAssumeRole", Region: "cn-north-7",
		AgencyDomainId: "testDomainIdValueForNormalLength", AgencyName: "TEST", CliSourceProfile: "testSourceProfile"}
	tempProfile := *(ctx.Command.Conf.CustomProfile)
	ctx.Command.Profile = &tempProfile

	ctx.Command.Profile.AuthMode = common.AssumeRole
	err = convertArProfileToAKSKProfile(ctx)
	util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_PROFILE_NOT_EXIST_ERROR, "testSourceProfile")))
}

func TestConvertArProfileToAKSKProfile(t *testing.T) {
	ctx, err := prepareContextForArProfileForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Conf.CustomProfile = &config.Profile{ProfileName: "testAssumeRole", Region: "cn-north-7",
		AgencyDomainId: "testDomainIdValueForNormalLength", AgencyName: "TEST",
		AgencyDomainName: "testDomainName", CliSourceProfile: "testSourceProfile"}
	tempProfile := *(ctx.Command.Conf.CustomProfile)
	ctx.Command.Profile = &tempProfile
	ctx.Command.Profile.AuthMode = common.AssumeRole

	paramMap := common.InputParams{
		config.ModeOldParam:       &common.InputParam{Value: string(common.XAuthToken), HasParsed: true},
		config.XAuthTokenOldParam: &common.InputParam{Value: "test", HasParsed: true},
	}
	tempCtx, err := prepareConfigureWithProfileForTest(paramMap, nil, "testSourceProfile")
	if err != nil {
		return
	}
	ctx.Command.Conf.Configuration = tempCtx.Command.Conf.Configuration
	ctx.Command.Conf.CustomProfile.AgencyDomainName = "test"
	err = convertArProfileToAKSKProfile(ctx)
	assert.NotNil(t, err)
	if err != nil {
		if cliErr, ok := err.(util.CliErrorType); ok {
			assert.Contains(t, cliErr.GetErrorMessage(), util.OpenApiError)
		} else {
			assert.Fail(t, fmt.Sprintf("expected CliErrorType, got %T", err))
		}
	}
	assert.Len(t, ctx.AuthParams, 3)
}

func prepareContextForArProfileForTest() (*model.Context, error) {
	ctx, err := prepareContextForTest(&config.Profile{})
	if err != nil {
		return ctx, err
	}
	ctx.Options = common.InputParams{config.CliProfile: &common.InputParam{Value: "test", HasParsed: true}}
	ctx.AuthParams = common.InputParams{
		config.CliAgDomainName: &common.InputParam{Value: "test", HasParsed: true},
		config.CliAgName:       &common.InputParam{Value: "test", HasParsed: true}}
	return ctx, nil
}

func TestObtainAssumeRoleAKSK(t *testing.T) {
	ctx, err := prepareContextForArProfileForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ctx.Command.Conf.CustomProfile = &config.Profile{ProfileName: "testAssumeRole", Region: "cn-north-7",
		AgencyDomainId: "testDomainIdValueForNormalLength", AgencyName: "TEST", CliSourceProfile: "testSourceProfile"}
	tempProfile := *(ctx.Command.Conf.CustomProfile)
	ctx.Command.Profile = &tempProfile
	ctx.Command.Profile.AuthMode = common.AssumeRole

	sourceProfileMap := common.InputParams{
		config.ModeOldParam:       &common.InputParam{Value: string(common.XAuthToken), HasParsed: true},
		config.XAuthTokenOldParam: &common.InputParam{Value: "test", HasParsed: true},
	}
	confCtx, err := prepareConfigureWithProfileForTest(sourceProfileMap, nil, "testSourceProfile")
	if err != nil {
		return
	}
	ctx.Command.Conf.CustomProfile.AgencyDomainName = "test"
	err = obtainAssumeRoleAKSK(ctx, confCtx.Command.Conf.Configuration.Profiles[0])
	assert.NotNil(t, err)
	if err != nil {
		if cliErr, ok := err.(util.CliErrorType); ok {
			assert.Contains(t, cliErr.GetErrorMessage(), util.OpenApiError)
		} else {
			assert.Fail(t, fmt.Sprintf("expected CliErrorType, got %T", err))
		}
	}
}

func TestPrepareObtainAssumeRoleAKSKParam(t *testing.T) {
	authParamMap := make(map[string]*common.InputParam)
	authParamMap[config.CliAgName] = &common.InputParam{Value: "testAgencyName", IsCustom: false, IsEncrypt: false, HasParsed: true}
	authParamMap[config.CliAgDomainName] = &common.InputParam{Value: "testAgencyDomainName", IsCustom: false, IsEncrypt: false, HasParsed: true}
	ctx, err := prepareContextForArProfileForTest()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	err = prepareObtainAssumeRoleAKSKParam(ctx, authParamMap)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Len(t, ctx.BodyParams, 3)
	assert.Equal(t, "CreateTemporaryAccessKeyByAgency/v3", ctx.Command.Operation)
	assert.Equal(t, "/v3.0/OS-CREDENTIAL/securitytokens", ctx.Command.Request.Path)
	assert.Equal(t, "POST", ctx.Command.Request.Method)
}

func TestGetAssumeRoleAKFromResponse_ResponseNil(t *testing.T) {
	agProfile := &config.Profile{}
	responseBodyMap := map[string]interface{}{}
	err := getAssumeRoleAKFromResponse(responseBodyMap, agProfile)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_GET_ASSUME_ROLE_AGENCY_CREDENTIAL_FAILED_ERROR)))
}

func TestGetAssumeRoleAKFromResponse_CredentialNotMap(t *testing.T) {
	agProfile := &config.Profile{}
	responseBodyMap := map[string]interface{}{}
	responseBodyMap = map[string]interface{}{"credential": "2021-10-08T10:48:22.542000Z"}
	err := getAssumeRoleAKFromResponse(responseBodyMap, agProfile)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_GET_ASSUME_ROLE_AGENCY_CREDENTIAL_FAILED_ERROR)))
}

func TestGetAssumeRoleAKFromResponse_CredentialNoAKSK(t *testing.T) {
	agProfile := &config.Profile{}
	responseBodyMap := map[string]interface{}{}
	responseBodyMap = map[string]interface{}{"credential": map[string]interface{}{"expires_at": "2021-10-08T10:48:22.542000Z"}}
	err := getAssumeRoleAKFromResponse(responseBodyMap, agProfile)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_GET_ASSUME_ROLE_AGENCY_CREDENTIAL_FAILED_ERROR)))
}

func TestGetAssumeRoleAKFromResponse_AKSKNoString(t *testing.T) {
	agProfile := &config.Profile{}
	responseBodyMap := map[string]interface{}{}
	responseBodyMap = map[string]interface{}{"credential": map[string]interface{}{"access": 123}}
	err := getAssumeRoleAKFromResponse(responseBodyMap, agProfile)
	util.EqualError(t, err, fmt.Sprint(util.OpenApiError, util.GetMessage(util.MSG_GET_ASSUME_ROLE_AGENCY_CREDENTIAL_FAILED_ERROR)))
}

// TestGetAssumeRoleAKFromResponse 验证从 AssumeRole 响应解析 AK/SK 并以明文存入 profile
func TestGetAssumeRoleAKFromResponse(t *testing.T) {
	agProfile := &config.Profile{}
	responseBodyMap := map[string]interface{}{}
	responseBodyMap = map[string]interface{}{
		"credential": map[string]interface{}{
			"access":        "SensitiveAK",
			"secret":        "SensitiveSK",
			"securitytoken": "SensitiveST"}}
	err := getAssumeRoleAKFromResponse(responseBodyMap, agProfile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, sk, st, err := agProfile.GetAKSKSecToken()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.Equal(t, "SensitiveAK", string(ak))
	assert.Equal(t, "SensitiveSK", string(sk))
	assert.Equal(t, "SensitiveST", string(st))
}

func TestGetAssumeRoleAKFromResponse_CredBytesPassedToProfile(t *testing.T) {
	agProfile := &config.Profile{}
	responseBodyMap := map[string]interface{}{
		"credential": map[string]interface{}{
			"access":        "SensitiveAK",
			"secret":        "SensitiveSK",
			"securitytoken": "SensitiveST"}}
	err := getAssumeRoleAKFromResponse(responseBodyMap, agProfile)
	assert.Nil(t, err)

	ak, sk, st, err := agProfile.GetAKSKSecToken()
	assert.Nil(t, err)
	assert.Equal(t, "SensitiveAK", string(ak))
	assert.Equal(t, "SensitiveSK", string(sk))
	assert.Equal(t, "SensitiveST", string(st))
}

// TestParseAKSKFromRsp_NilResponse 验证 parseAKSKFromRsp 在响应为 nil 时返回 MSG_RESPONSE_EMPTY_ERROR
func TestParseAKSKFromRsp_NilResponse(t *testing.T) {
	agProfile := &config.Profile{}
	err := parseAKSKFromRsp(nil, agProfile)
	assert.ErrorContains(t, err, util.GetMessage(util.MSG_RESPONSE_EMPTY_ERROR))
}

// TestParseAKSKFromRsp_Success 验证 parseAKSKFromRsp 在成功响应下解析 AKSK
func TestParseAKSKFromRsp_Success(t *testing.T) {
	agProfile := &config.Profile{}
	rsp := &http.Response{
		StatusCode: 200,
		Body: io.NopCloser(bytes.NewBufferString(
			`{"credential": {"access": "AK", "secret": "SK", "securitytoken": "ST"}}`)),
	}
	err := parseAKSKFromRsp(rsp, agProfile)
	assert.Nil(t, err)
	if err != nil {
		return
	}
	ak, sk, st, gerr := agProfile.GetAKSKSecToken()
	assert.Nil(t, gerr)
	if gerr != nil {
		return
	}
	assert.Equal(t, "AK", string(ak))
	assert.Equal(t, "SK", string(sk))
	assert.Equal(t, "ST", string(st))
}

// TestParseAKSKFromRsp_BodyInvalidJSON 验证 parseAKSKFromRsp 在成功状态码下 body 非 JSON 时报错
func TestParseAKSKFromRsp_BodyInvalidJSON(t *testing.T) {
	agProfile := &config.Profile{}
	rsp := &http.Response{
		StatusCode: 200,
		Body:       io.NopCloser(bytes.NewBufferString("not a json")),
	}
	err := parseAKSKFromRsp(rsp, agProfile)
	assert.NotNil(t, err)
	if cliErr, ok := err.(util.CliErrorType); ok {
		assert.Contains(t, cliErr.GetErrorMessage(), string(util.OpenApiError))
	} else {
		assert.Failf(t, "unexpected error type", "got %T, expected util.CliErrorType", err)
	}
	assert.Contains(t, err.Error(), "invalid character")
}

// TestParseAKSKFromRsp_FailedStatusNoBody 验证 parseAKSKFromRsp 在非 2xx 且 Body 为 nil 时的错误
func TestParseAKSKFromRsp_FailedStatusNoBody(t *testing.T) {
	agProfile := &config.Profile{}
	rsp := &http.Response{StatusCode: 500, Body: nil}
	err := parseAKSKFromRsp(rsp, agProfile)
	assert.NotNil(t, err)
	if cliErr, ok := err.(util.CliErrorType); ok {
		assert.Contains(t, cliErr.GetErrorMessage(), string(util.OpenApiError))
	} else {
		assert.Failf(t, "unexpected error type", "got %T, expected util.CliErrorType", err)
	}
	assert.Contains(t, err.Error(), "API response status code is 500")
}

// TestParseAKSKFromRsp_FailedStatusWithBody 验证 parseAKSKFromRsp 在非 2xx 且 Body 有内容时的错误
func TestParseAKSKFromRsp_FailedStatusWithBody(t *testing.T) {
	agProfile := &config.Profile{}
	rsp := &http.Response{
		StatusCode: 400,
		Body:       io.NopCloser(bytes.NewBufferString(`{"error": "bad request"}`)),
	}
	err := parseAKSKFromRsp(rsp, agProfile)
	assert.NotNil(t, err)
	if cliErr, ok := err.(util.CliErrorType); ok {
		assert.Contains(t, cliErr.GetErrorMessage(), string(util.OpenApiError))
	} else {
		assert.Failf(t, "unexpected error type", "got %T, expected util.CliErrorType", err)
	}
	assert.Contains(t, err.Error(), "bad request")
}
