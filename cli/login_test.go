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
    param, err := buildAuthScopeParam(true, paramMap, profile)
    assert.NotNil(t, err)
    assert.Equal(t, util.NullString, param)

    profile.ProjectId = "xxx"
    param, err = buildAuthScopeParam(true, paramMap, profile)
    assert.Nil(t, err)
    assert.Equal(t, getParamByFormat(paramMap[config.SystemProjectId], "xxx"), param)

    profile.ProjectId = util.NullString
    param, err = buildAuthScopeParam(false, paramMap, profile)
    assert.NotNil(t, err)
    assert.Equal(t, util.NullString, param)

    profile.Region = "xxx"
    param, err = buildAuthScopeParam(false, paramMap, profile)
    assert.Nil(t, err)
    assert.Equal(t, getParamByFormat(paramMap[config.Region], "xxx"), param)
}

func TestReplaceParam(t *testing.T) {
    input := []string{"hcloud", "login", "--cli-username=xxx", "--cli-password=xxx", "--cli-domain=xxx"}
    anonymousProfile := &config.Profile{}
    config.IsGlobalService = true
    paramSlice, err := replaceObtainTokenParam(input, false, anonymousProfile)
    assert.Nil(t, err)
    expect := []string{"--auth.identity.methods=password", "--auth.identity.password.user.name=xxx", "--auth.identity.password.user.password=xxx",
        "--auth.identity.password.user.domain.name=xxx"}
    assert.ElementsMatch(t, expect, paramSlice)

    paramSlice, err = replaceObtainTokenParam(input, true, anonymousProfile)
    assert.Nil(t, err)
    expect = []string{"--auth.identity.methods=password", "--auth.identity.password.user.name=xxx", "--auth.identity.password.user.password=xxx",
        "--auth.identity.password.user.domain.name=xxx"}
    assert.ElementsMatch(t, expect, paramSlice)

    config.IsGlobalService = false
    paramSlice, err = replaceObtainTokenParam(input, false, anonymousProfile)
    assert.NotNil(t, err)
    expect = []string{"--auth.identity.methods=password", "--auth.identity.password.user.name=xxx", "--auth.identity.password.user.password=xxx",
        "--auth.identity.password.user.domain.name=xxx"}
    assert.ElementsMatch(t, expect, paramSlice)

    anonymousProfile.Region = "xxx"
    paramSlice, err = replaceObtainTokenParam(input, false, anonymousProfile)
    assert.Nil(t, err)
    expect = []string{"--auth.identity.methods=password", "--auth.identity.password.user.name=xxx", "--auth.identity.password.user.password=xxx",
        "--auth.identity.password.user.domain.name=xxx", "--auth.scope.project.name=xxx"}
    assert.ElementsMatch(t, expect, paramSlice)
    anonymousProfile.Region = util.NullString
    paramSlice, err = replaceObtainTokenParam(input, true, anonymousProfile)
    assert.NotNil(t, err)
    expect = []string{"--auth.identity.methods=password", "--auth.identity.password.user.name=xxx", "--auth.identity.password.user.password=xxx",
        "--auth.identity.password.user.domain.name=xxx"}
    assert.ElementsMatch(t, expect, paramSlice)

    anonymousProfile.ProjectId = "xxx"
    paramSlice, err = replaceObtainTokenParam(input, true, anonymousProfile)
    assert.Nil(t, err)
    expect = []string{"--auth.identity.methods=password", "--auth.identity.password.user.name=xxx", "--auth.identity.password.user.password=xxx",
        "--auth.identity.password.user.domain.name=xxx", "--auth.scope.project.id=xxx"}
    assert.ElementsMatch(t, expect, paramSlice)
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
    err = anonymousProfile.SetEncryptToken("abcd")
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
    input := []string{"hcloud", "HWCloudCliTest", "AddResource", "--offset=1", "--cli-username=xxx", "--cli-password=xxx", "--cli-domain=xxx", "--cli-region=xxx"}
    profile := &config.Profile{}
    var ctx = &Context{profile: profile}
    err := getUserAuthParam(input, true, ctx)
    assert.NotNil(t, err)
    profile.ProjectId = "xxx"
    err = getUserAuthParam(input, true, ctx)
    assert.Nil(t, err)
    profile.ProjectId = util.NullString
    err = getUserAuthParam(input, false, ctx)
    assert.NotNil(t, err)
    profile.Region = "xxx"
    err = getUserAuthParam(input, false, ctx)
    assert.Nil(t, err)
}

func prepareProfileForTest(anonymousProfile *config.Profile) error {
    err := setConfigKeyAndNonce(anonymousProfile)
    if err != nil {
        return err
    }
    return anonymousProfile.SetEncryptToken("abcd")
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
    err := prepareProfileForTest(&anonymousProfile)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    config.IsGlobalService = false
    var ctx = &Context{profile: &anonymousProfile}
    err = buildExchangeTokenCtx(true, ctx)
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
    ctx := &Context{}
    cmd := &Command{}
    def := &meta.ApiDefinition{}

    cmd.definition = def
    ctx.command = cmd
    ctx.inputParams = []string{"hcloud", "HWCloudCliTest", "AddResource", "--offset=1", "--cli-username=xxx", "--cli-password=xxx", "--cli-domain=xxx", "--cli-region=xxx"}
    result, err := processUserAuth(ctx)
    assert.NotNil(t, err)
    assert.Equal(t, util.NullString, result)
}

func TestExchangeCurrentToken(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    regionParam1 := config.IsGlobalService
    anonymousProfile := config.Profile{AuthMode: meta.XAuthToken}
    err := prepareProfileForTest(&anonymousProfile)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    config.IsGlobalService = false
    err = exchangeCurrentToken(true, &anonymousProfile)
    assert.NotNil(t, err)
    encryptToken1, err := anonymousProfile.GetEncryptToken()
    assert.Nil(t, err)
    assert.Equal(t, "abcd", encryptToken1)
    config.IsGlobalService = regionParam1
}

func TestCreateAndSetProfileWithAKSK(t *testing.T) {
    cliContext := &Context{command: &Command{hasProjectIdParam: true}}
    option := []string{"--cli-profile=test"}
    authParam := []string{"--cli-access-key=TESTACCESSKEYIDNUM01", "--cli-secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"}
    cliContext.options = option
    cliContext.authParams = authParam

    err := createAndSetProfileWithAKSK(cliContext, &config.Profile{})
    assert.NotNil(t, err)

    expectProfile := &config.Profile{
        AuthMode:        meta.AkSk,
        AccessKeyId:     "x",
        SecretAccessKey: "xxx",
    }

    cliContext.options = []string{}
    err = createAndSetProfileWithAKSK(cliContext, &config.Profile{})
    assert.Nil(t, err)
    assert.Equal(t, expectProfile.AuthMode, cliContext.profile.AuthMode)
}

func TestCreateAndSetProfileWithUsername(t *testing.T) {
    cliContext := &Context{}
    inputParam := []string{"hcloud", "HWCloudCliTest", "--offset=1", "--cli-domain=xxx", "--cli-username=x", "--cli-password=xx", "--cli-region=x", "--project_id=xxx"}
    cliContext.inputParams = inputParam
    profile := &config.Profile{Region: "x", ProjectId: "xxx"}
    err := createAndSetProfileWithUsername(cliContext, profile)
    assert.NotNil(t, err)
}

func TestCreateAndSetProfileWithToken(t *testing.T) {
    ctx := &Context{
        authParams: []string{"--X-Auth-Token=token1"},
        command: &Command{
            hasProjectIdParam: true,
        },
    }
    profile := &config.Profile{Region: "cn-north-7", ProjectId: "123456"}
    assert.Nil(t, createAndSetProfileWithToken(ctx, profile))
    assert.True(t, len(ctx.profile.XAuthToken) > 0)
    assert.Equal(t, "cn-north-7", ctx.profile.Region)
    assert.Equal(t, "123456", ctx.profile.ProjectId)

    profile = &config.Profile{}
    ctx.command.hasProjectIdParam = false
    ctx.authParams = []string{"--cli-x-auth-token=token2"}
    assert.Nil(t, createAndSetProfileWithToken(ctx, profile))
    assert.True(t, len(ctx.profile.XAuthToken) > 0)
    assert.Equal(t, meta.XAuthToken, ctx.profile.AuthMode)

    ctx.options = []string{"--cli-profile=default", "--profile=aoding"}
    assert.NotNil(t, createAndSetProfileWithToken(ctx, profile))
}

func TestBuildTempInputTokenProfile(t *testing.T) {
    ctx := &Context{
        authParams: []string{"--X-Auth-Token=token"},
        command: &Command{
            hasProjectIdParam: true,
        },
    }
    profile := &config.Profile{}
    err := buildTempInputTokenProfile(ctx, profile)
    assert.Nil(t, err)
    assert.True(t, len(profile.XAuthToken) > 0)
    assert.Equal(t, meta.XAuthToken, profile.AuthMode)

    ctx.authParams = []string{"--X-Auth-Token=", "--cli-x-auth-token=token"}
    err = buildTempInputTokenProfile(ctx, profile)
    assert.Nil(t, err)
    assert.True(t, len(profile.XAuthToken) > 0)
    assert.Equal(t, meta.XAuthToken, profile.AuthMode)

    ctx.authParams = []string{"--X-Auth-Token=token"}
    ctx.options = []string{"--profile=ss"}
    err = buildTempInputTokenProfile(ctx, profile)
    assert.NotNil(t, err)
}

func TestBuildTempAKSKProfile(t *testing.T) {
    ctx := &Context{
        authParams: []string{"--access-key=SPCGX", "--secret-key=Eugxxos"},
        command: &Command{
            hasProjectIdParam: true,
        },
    }
    profile := &config.Profile{}
    err := buildTempAKSKProfile(ctx, profile)
    assert.Nil(t, err)
    assert.Equal(t, meta.AkSk, profile.AuthMode)
    assert.True(t, len(profile.AccessKeyId) > 0)
    assert.True(t, len(profile.SecretAccessKey) > 0)
    assert.Len(t, profile.SecurityToken, 0)

    ctx.authParams = []string{"--access-key=SPCGX", "--secret-key=Eugxxos", "--security-token=ggpj"}
    err = buildTempAKSKProfile(ctx, profile)
    assert.Nil(t, err)
    assert.Equal(t, meta.AkSk, profile.AuthMode)
    assert.True(t, len(profile.AccessKeyId) > 0)
    assert.True(t, len(profile.SecretAccessKey) > 0)
    assert.True(t, len(profile.SecurityToken) > 0)

    ctx.authParams = []string{"--access-key=SPCGX", "--security-token=ggpj"}
    err = buildTempAKSKProfile(ctx, profile)
    assert.NotNil(t, err)

    ctx.authParams = []string{"--access-key=SPCGX", "--secret-key=Eugxxos", "--security-token=ggpj"}
    ctx.options = []string{"--profile=ss"}
    err = buildTempAKSKProfile(ctx, profile)
    assert.NotNil(t, err)
}
