// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net/http"
    "testing"
)

func TestGetParamByFormat(t *testing.T) {
    result := getParamByFormat("cli-region", "xxx")
    assert.Equal(t, "--cli-region=xxx", result)
}

func TestBuildUserAuthMap(t *testing.T) {
    expectParamMap := map[string]string{
        config.UserName:        "auth.identity.password.user.name",
        config.Password:        "auth.identity.password.user.password",
        config.Domain:          "auth.identity.password.user.domain.name",
        config.SystemProjectId: "auth.scope.project.id",
        config.Region:          "auth.scope.project.name",
    }
    targetParamMap := make(map[string]string)
    buildUserAuthMap(targetParamMap)
    assert.Equal(t, expectParamMap, targetParamMap)
}

func TestBuildExchangeTokenMap(t *testing.T) {
    expectParamMap := map[string]string{
        config.XAuthToken:      "auth.identity.token.id",
        config.Region:          "auth.scope.project.name",
        config.SystemProjectId: "auth.scope.project.id",
    }
    targetParamMap := make(map[string]string)
    buildExchangeTokenMap(targetParamMap)
    assert.Equal(t, expectParamMap, targetParamMap)
}

func TestIsDomainToken(t *testing.T) {
    paramMap := make(map[string]string)
    paramMap["scope_domain"] = "xxx"
    config.IsGlobalService = true
    result := isDomainToken("domain")
    assert.True(t, result)

    result = isDomainToken("test")
    assert.False(t, result)

    config.IsGlobalService = false
    result = isDomainToken("domain")
    assert.False(t, result)

    result = isDomainToken("test")
    assert.False(t, result)
}

func TestBuildAuthScopeParam(t *testing.T) {
    paramMap := make(map[string]string)
    buildExchangeTokenMap(paramMap)
    profile := &config.Profile{}
    params := meta.UserParams{}
    err := buildAuthScopeParam(params, true, paramMap, profile)
    assert.NotNil(t, err)
    assert.Len(t, params, 0)

    profile.ProjectId = "xxx"
    err = buildAuthScopeParam(params, true, paramMap, profile)
    assert.Nil(t, err)
    assert.Len(t, params, 1)
    assert.Equal(t, "xxx", params[paramMap[config.SystemProjectId]].Value)

    profile.ProjectId = util.NullString
    params = meta.UserParams{}
    err = buildAuthScopeParam(params, false, paramMap, profile)
    assert.NotNil(t, err)

    profile.Region = "xxx"
    params = meta.UserParams{}
    err = buildAuthScopeParam(params, false, paramMap, profile)
    assert.Nil(t, err)
    assert.Equal(t, "xxx", params[paramMap[config.Region]].Value)
}

func parseInputUserParamToMap(input []string) meta.UserParams {
    authParam := meta.UserParams{}
    for _, v := range input {
        paramKey, paramValue := getParamDetail(v)
        authParam[paramKey] = &meta.UserParamValue{Value: paramValue, HasParsed: true}
    }
    return authParam
}

func TestReplaceParam(t *testing.T) {
    anonymousProfile := &config.Profile{}
    config.IsGlobalService = true
    authParam := parseInputUserParamToMap([]string{"--cli-username=xxx", "--cli-password=xxx", "--cli-domain=xxx"})
    paramSlice, err := replaceObtainTokenParam(authParam, false, anonymousProfile)
    assert.Nil(t, err)
    expect := meta.UserParams{"auth.identity.methods": &meta.UserParamValue{Value: "password", HasParsed: true},
        "auth.identity.password.user.name":        &meta.UserParamValue{Value: "xxx", HasParsed: true},
        "auth.identity.password.user.password":    &meta.UserParamValue{Value: "xxx", HasParsed: true},
        "auth.identity.password.user.domain.name": &meta.UserParamValue{Value: "xxx", HasParsed: true}}
    assert.Equal(t, expect, paramSlice)

    paramSlice, err = replaceObtainTokenParam(authParam, true, anonymousProfile)
    assert.Nil(t, err)
    assert.Equal(t, expect, paramSlice)

    config.IsGlobalService = false
    paramSlice, err = replaceObtainTokenParam(authParam, false, anonymousProfile)
    assert.NotNil(t, err)
    assert.Equal(t, expect, paramSlice)

    anonymousProfile.Region = "xxx"
    paramSlice, err = replaceObtainTokenParam(authParam, false, anonymousProfile)
    assert.Nil(t, err)
    expect["auth.scope.project.name"] = &meta.UserParamValue{Value: "xxx", HasParsed: true}
    assert.Equal(t, expect, paramSlice)

    anonymousProfile.Region = util.NullString
    paramSlice, err = replaceObtainTokenParam(authParam, true, anonymousProfile)
    assert.NotNil(t, err)
    delete(expect, "auth.scope.project.name")
    assert.Equal(t, expect, paramSlice)

    anonymousProfile.ProjectId = "xxx"
    paramSlice, err = replaceObtainTokenParam(authParam, true, anonymousProfile)
    assert.Nil(t, err)
    expect["auth.scope.project.id"] = &meta.UserParamValue{Value: "xxx", HasParsed: true}
    assert.Equal(t, expect, paramSlice)
}

func TestReplaceExchangeTokenParam(t *testing.T) {
    anonymousProfile := &config.Profile{}
    err := setConfigKeyAndNonce(anonymousProfile)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    config.IsGlobalService = true
    paramSlice, err := replaceExchangeTokenParam(false, anonymousProfile)
    assert.NotNil(t, err)
    assert.Len(t, paramSlice, 1)
    err = anonymousProfile.SetEncryptToken(config.XAuthToken, "abcd")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    paramSlice, err = replaceExchangeTokenParam(false, anonymousProfile)
    assert.Nil(t, err)
    assert.Len(t, paramSlice, 2)

    paramSlice, err = replaceExchangeTokenParam(true, anonymousProfile)
    assert.Nil(t, err)
    assert.Len(t, paramSlice, 2)

    config.IsGlobalService = false
    paramSlice, err = replaceExchangeTokenParam(true, anonymousProfile)
    assert.NotNil(t, err)
    assert.Len(t, paramSlice, 2)

    paramSlice, err = replaceExchangeTokenParam(false, anonymousProfile)
    assert.NotNil(t, err)
    assert.Len(t, paramSlice, 2)

    err = anonymousProfile.SetProjectId(userProjectId, "projectIdxxxxxxxxxxxxxxxxxxxx001")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    paramSlice, err = replaceExchangeTokenParam(true, anonymousProfile)
    assert.Nil(t, err)
    assert.Len(t, paramSlice, 3)

    paramSlice, err = replaceExchangeTokenParam(false, anonymousProfile)
    assert.NotNil(t, err)
    assert.Len(t, paramSlice, 2)

    anonymousProfile.Region = "cn-north-7"
    paramSlice, err = replaceExchangeTokenParam(true, anonymousProfile)
    assert.Nil(t, err)
    assert.Len(t, paramSlice, 3)
}

func TestGetUserAuthParam(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    input := []string{"--offset=1", "--cli-username=xxx", "--cli-password=xxx", "--cli-domain=xxx", "--cli-region=xxx"}
    context := initializeNewCLIContext()
    context.profile = &config.Profile{}
    authParams := parseInputUserParamToMap(input)
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    err := getUserAuthParam(authParams, true, context, regionValue)
    assert.NotNil(t, err)
    context.profile.ProjectId = "xxx"
    err = getUserAuthParam(authParams, true, context, regionValue)
    assert.Nil(t, err)
    context.profile.ProjectId = util.NullString
    err = getUserAuthParam(authParams, false, context, regionValue)
    assert.NotNil(t, err)
    context.profile.Region = "xxx"
    err = getUserAuthParam(authParams, false, context, regionValue)
    assert.Nil(t, err)
}

func prepareTokenProfileForTest(anonymousProfile *config.Profile) error {
    err := setConfigKeyAndNonce(anonymousProfile)
    if err != nil {
        return err
    }
    return anonymousProfile.SetEncryptToken(config.XAuthToken, "abcd")
}

func TestBuildExchangeTokenCtx(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    regionParam1 := config.IsGlobalService
    anonymousProfile := config.Profile{
        AuthMode:  meta.XAuthToken,
        ProjectId: "projectIdxxxxxxxxxxxxxxxxxxxx001",
        Region:    "cn-north-7",
    }
    err := prepareTokenProfileForTest(&anonymousProfile)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    config.IsGlobalService = false
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    ctx := initializeNewCLIContext()
    ctx.profile = &anonymousProfile
    err = buildExchangeTokenCtx(true, ctx, regionValue)
    assert.Nil(t, err)
    config.IsGlobalService = regionParam1
}

func TestGetToken(t *testing.T) {
    resp := &http.Response{}
    resp.StatusCode = 401

    token, err := getToken(resp)
    assert.NotNil(t, err)
    assert.Equal(t, util.NullString, token)
}

func TestProcessUserAuth(t *testing.T) {
    util.InnerRequestFlag = true
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    inputCmd := []string{"hcloud", "HWCloudCliTest", "AddResource", "--offset=1", "--cli-username=xxx", "--cli-password=xxx", "--cli-domain=xxx", "--cli-region=xxx"}
    command, userParams, err := buildInputParamMapAndCommand(inputCmd)
    assert.Nil(t, err)
    if err != nil {
        util.Errorln(err)
        return
    }
    context := initializeNewCLIContext()
    context.command = command
    context.inputParams = userParams
    context.command.definition = &meta.ApiDefinition{}
    result, err := processUserAuth(context, regionValue)
    assert.NotNil(t, err)
    assert.Equal(t, util.NullString, result)
}

func TestExchangeCurrentToken(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    regionParam1 := config.IsGlobalService
    anonymousProfile := config.Profile{AuthMode: meta.XAuthToken}
    err := prepareTokenProfileForTest(&anonymousProfile)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    config.IsGlobalService = false
    err = exchangeCurrentToken(true, &anonymousProfile, regionValue)
    assert.NotNil(t, err)
    encryptToken1, err := anonymousProfile.GetEncryptToken()
    assert.Nil(t, err)
    assert.Equal(t, "abcd", encryptToken1)
    config.IsGlobalService = regionParam1
}

func TestCreateAndSetProfileWithAKSK(t *testing.T) {
    cliContext := initializeNewCLIContext()
    cliContext.command.hasProjectIdParam = true
    cliContext.options = meta.UserParams{config.ProfileFieldWithCli: &meta.UserParamValue{Value: "test", HasParsed: true}}
    cliContext.authParams = meta.UserParams{
        config.AccessKeyWithCli: &meta.UserParamValue{Value: "TESTACCESSKEYIDNUM01", HasParsed: true},
        config.SecretKeyWithCli: &meta.UserParamValue{Value: "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", HasParsed: true},
    }
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    profile := &config.Profile{}
    err := createAndSetProfileWithAKSK(cliContext, profile, regionValue)
    assert.Nil(t, err)
    assert.Equal(t, meta.AuthMode(AKSKAuthMode), profile.AuthMode)

    expectProfile := &config.Profile{
        AuthMode:        meta.AkSk,
        AccessKeyId:     "x",
        SecretAccessKey: "xxx",
    }

    cliContext.options = meta.UserParams{}
    err = createAndSetProfileWithAKSK(cliContext, &config.Profile{}, regionValue)
    assert.Nil(t, err)
    assert.Equal(t, expectProfile.AuthMode, cliContext.profile.AuthMode)
}

func TestCreateAndSetProfileWithUsername(t *testing.T) {
    cliContext := initializeNewCLIContext()
    inputParam := []string{"hcloud", "HWCloudCliTest", "--offset=1", "--cli-domain=xxx", "--cli-username=x", "--cli-password=xx", "--cli-region=x", "--project_id=xxx"}
    command, userParams, err := buildInputParamMapAndCommand(inputParam)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    cliContext.inputParams = userParams
    cliContext.command = command
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    profile := &config.Profile{Region: "x", ProjectId: "xxx"}
    err = createAndSetProfileWithUsername(cliContext, profile, regionValue)
    assert.NotNil(t, err)
}

func TestCreateAndSetProfileWithToken(t *testing.T) {
    ctx := initializeNewCLIContext()
    ctx.authParams = meta.UserParams{config.XAuthToken: &meta.UserParamValue{Value: "token1", HasParsed: true}}
    ctx.command.hasProjectIdParam = true
    profile := &config.Profile{Region: "cn-north-7", ProjectId: "123456"}
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    assert.Nil(t, createAndSetProfileWithToken(ctx, profile, regionValue))
    assert.True(t, len(ctx.profile.XAuthToken) > 0)
    assert.Equal(t, "cn-north-7", ctx.profile.Region)
    assert.Equal(t, "123456", ctx.profile.ProjectId)

    profile = &config.Profile{}
    ctx.command.hasProjectIdParam = false
    ctx.authParams = meta.UserParams{config.XAuthTokenWithCli: &meta.UserParamValue{Value: "token2", HasParsed: true}}
    assert.Nil(t, createAndSetProfileWithToken(ctx, profile, regionValue))
    assert.True(t, len(ctx.profile.XAuthToken) > 0)
    assert.Equal(t, meta.XAuthToken, ctx.profile.AuthMode)

    ctx.options = meta.UserParams{
        config.ProfileFieldWithCli: &meta.UserParamValue{Value: "default", HasParsed: true},
        config.ProfileField:        &meta.UserParamValue{Value: "aoding", HasParsed: true},
    }
    assert.Nil(t, createAndSetProfileWithToken(ctx, profile, regionValue))
    assert.True(t, len(ctx.profile.XAuthToken) > 0)
    assert.Equal(t, meta.XAuthToken, ctx.profile.AuthMode)
}

func TestBuildTempInputTokenProfile(t *testing.T) {
    ctx := initializeNewCLIContext()
    ctx.authParams = meta.UserParams{config.XAuthToken: &meta.UserParamValue{Value: "token", HasParsed: true}}
    ctx.command.hasProjectIdParam = true
    profile := &config.Profile{}
    err := buildTempInputTokenProfile(ctx, profile)
    assert.Nil(t, err)
    assert.True(t, len(profile.XAuthToken) > 0)
    assert.Equal(t, meta.XAuthToken, profile.AuthMode)

    ctx.authParams = meta.UserParams{
        config.XAuthToken:        &meta.UserParamValue{Value: util.NullString, HasParsed: true},
        config.XAuthTokenWithCli: &meta.UserParamValue{Value: "token", HasParsed: true},
    }
    err = buildTempInputTokenProfile(ctx, profile)
    assert.Nil(t, err)
    assert.True(t, len(profile.XAuthToken) > 0)
    assert.Equal(t, meta.XAuthToken, profile.AuthMode)

    ctx.authParams = meta.UserParams{config.XAuthToken: &meta.UserParamValue{Value: "token", HasParsed: true}}
    ctx.options = meta.UserParams{config.ProfileField: &meta.UserParamValue{Value: "ss", HasParsed: true}}
    err = buildTempInputTokenProfile(ctx, profile)
    assert.Nil(t, err)
    assert.True(t, len(profile.XAuthToken) > 0)
    assert.Equal(t, meta.XAuthToken, profile.AuthMode)
}

func TestBuildTempAKSKProfile(t *testing.T) {
    ctx := initializeNewCLIContext()
    ctx.authParams = meta.UserParams{
        config.AccessKey: &meta.UserParamValue{Value: "SPCGX", HasParsed: true},
        config.SecretKey: &meta.UserParamValue{Value: "Eugxxos", HasParsed: true},
    }
    ctx.command.hasProjectIdParam = true
    profile := &config.Profile{}
    err := buildTempAKSKProfile(ctx, profile)
    assert.Nil(t, err)
    assert.Equal(t, meta.AkSk, profile.AuthMode)
    assert.True(t, len(profile.AccessKeyId) > 0)
    assert.True(t, len(profile.SecretAccessKey) > 0)
    assert.Len(t, profile.SecurityToken, 0)

    ctx.authParams[config.SecurityToken] = &meta.UserParamValue{Value: "ggpj", HasParsed: true}
    err = buildTempAKSKProfile(ctx, profile)
    assert.Nil(t, err)
    assert.Equal(t, meta.AkSk, profile.AuthMode)
    assert.True(t, len(profile.AccessKeyId) > 0)
    assert.True(t, len(profile.SecretAccessKey) > 0)
    assert.True(t, len(profile.SecurityToken) > 0)

    delete(ctx.authParams, config.SecretKey)
    err = buildTempAKSKProfile(ctx, profile)
    assert.NotNil(t, err)

    ctx.authParams[config.SecurityToken] = &meta.UserParamValue{Value: "ggpj", HasParsed: true}
    ctx.options[config.ProfileField] = &meta.UserParamValue{Value: "ss", HasParsed: true}
    err = buildTempAKSKProfile(ctx, profile)
    assert.NotNil(t, err)
}

func TestGetIamToken(t *testing.T) {
    authParam := meta.UserParams{
        config.UserName: &meta.UserParamValue{Value: "xxx", HasParsed: true},
        config.Password: &meta.UserParamValue{Value: "yyy", HasParsed: true},
        config.Domain:   &meta.UserParamValue{Value: "zzz", HasParsed: true},
    }
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    profile := &config.Profile{ProfileName: "test", Region: defaultRegionValue, ProjectId: "rrr"}
    err := getIamToken(authParam, true, profile, regionValue)
    assert.NotNil(t, err)
}
