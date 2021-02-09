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
    key, err := util.GenerateRandomData(util.WorkCrypterLen)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    anonymousProfile.SetConfiguration(&config.Configuration{Crypter: key, Nonce: nonceStr})
    config.IsGlobalService = true
    paramSlice, err := replaceExchangeTokenParam(false, anonymousProfile)
    assert.NotNil(t, err)
    assert.Equal(t, 1, len(paramSlice))
    err = anonymousProfile.SetEncryptToken("abcd")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    paramSlice, err = replaceExchangeTokenParam(false, anonymousProfile)
    assert.Nil(t, err)
    assert.Equal(t, 2, len(paramSlice))

    paramSlice, err = replaceExchangeTokenParam(true, anonymousProfile)
    assert.Nil(t, err)
    assert.Equal(t, 2, len(paramSlice))

    config.IsGlobalService = false
    paramSlice, err = replaceExchangeTokenParam(true, anonymousProfile)
    assert.NotNil(t, err)
    assert.Equal(t, 2, len(paramSlice))

    paramSlice, err = replaceExchangeTokenParam(false, anonymousProfile)
    assert.NotNil(t, err)
    assert.Equal(t, 2, len(paramSlice))

    err = anonymousProfile.SetProjectId(userProjectId, "projectIdxxxxxxxxxxxxxxxxxxxx001")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    paramSlice, err = replaceExchangeTokenParam(true, anonymousProfile)
    assert.Nil(t, err)
    assert.Equal(t, 3, len(paramSlice))

    paramSlice, err = replaceExchangeTokenParam(false, anonymousProfile)
    assert.NotNil(t, err)
    assert.Equal(t, 2, len(paramSlice))

    anonymousProfile.Region = "cn-north-7"
    paramSlice, err = replaceExchangeTokenParam(true, anonymousProfile)
    assert.Nil(t, err)
    assert.Equal(t, 3, len(paramSlice))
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

func TestBuildExchangeTokenCtx(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    regionParam1 := config.IsGlobalService
    anonymousProfile := config.Profile{
        AuthMode:  meta.XAuthToken,
        ProjectId: "projectIdxxxxxxxxxxxxxxxxxxxx001",
        Region:    "cn-north-7",
    }
    key, err := util.GenerateRandomData(util.WorkCrypterLen)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    anonymousProfile.SetConfiguration(&config.Configuration{Crypter: key, Nonce: nonceStr})
    err = anonymousProfile.SetEncryptToken("abcd")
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
    InnerRequestFlag = true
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
    anonymousProfile := config.Profile{
        AuthMode: meta.XAuthToken,
    }
    key, err := util.GenerateRandomData(util.WorkCrypterLen)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    anonymousProfile.SetConfiguration(&config.Configuration{Crypter: key, Nonce: nonceStr})
    err = anonymousProfile.SetEncryptToken("abcd")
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

func TestCreateAndSetAnonymousProfile(t *testing.T) {
    cliContext := &Context{command: &Command{hasProjectIdParam: true}}
    option := []string{"--cli-profile=test"}
    authParam := []string{"--cli-access-key=TESTACCESSKEYIDNUM01", "--cli-secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"}
    cliContext.options = option
    cliContext.authParams = authParam

    err := createAndSetAnonymousProfile(cliContext, &config.Profile{})
    assert.NotNil(t, err)

    expectProfile := &config.Profile{
        AuthMode:        meta.AkSk,
        AccessKeyId:     "x",
        SecretAccessKey: "xxx",
    }

    cliContext.options = []string{}
    err = createAndSetAnonymousProfile(cliContext, &config.Profile{})
    assert.Nil(t, err)
    assert.Equal(t, expectProfile.AuthMode, cliContext.profile.AuthMode)
}

func TestGetInputProjectId(t *testing.T) {
    cmd := []string{"hcloud", "xx", "--project-id=xxx"}
    command := Command{hasProjectIdParam: true}
    ctx := &Context{command: &command}
    key, value := getInputProjectId(ctx, cmd)
    assert.Equal(t, "xxx", value)
    assert.Equal(t, "project-id", key)

    cmd = []string{"hcloud", "xxx", "--cli-region=xxx"}
    key, value = getInputProjectId(ctx, cmd)
    assert.Equal(t, util.NullString, value)
    assert.Equal(t, util.NullString, key)

    cmd = []string{"hcloud", "xxx", "--cli-project-id=test01", "--project-id=test02"}
    key, value = getInputProjectId(ctx, cmd)
    assert.Equal(t, "test01", value)
    assert.Equal(t, "cli-project-id", key)

    cmd = []string{"hcloud", "xxx", "--project_id=test01", "--cli-project-id=test02"}
    key, value = getInputProjectId(ctx, cmd)
    assert.Equal(t, "test01", value)
    assert.Equal(t, "project_id", key)

    cmd = []string{"hcloud", "xxx", "--project_id=test01", "--cli-project-id=test02", "--project-id=test03"}
    key, value = getInputProjectId(ctx, cmd)
    assert.Equal(t, "test01", value)
    assert.Equal(t, "project_id", key)

    pathJsonInput := map[string]string{"project-id": "test04"}
    jsonInput := &JsonInputMap{Path: pathJsonInput}
    ctx.jsonInput = jsonInput
    key, value = getInputProjectId(ctx, cmd)
    assert.Equal(t, "test04", value)
    assert.Equal(t, "project-id", key)

    pathJsonInput["project_id"] = "test05"
    ctx.jsonInput.Path = pathJsonInput
    key, value = getInputProjectId(ctx, cmd)
    assert.Equal(t, "test05", value)
    assert.Equal(t, "project_id", key)
}

func TestGetProjectIdFromRemote(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    profile := &config.Profile{
        AuthMode:        meta.AkSk,
        AccessKeyId:     "x",
        SecretAccessKey: "xxx",
        Region:          "xxx",
    }
    setDomainIdByRemote(profile)
    assert.Equal(t, util.NullString, profile.ProjectId)
}

func TestGetDomainIdFromRemote(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    profile := &config.Profile{
        AuthMode:        meta.AkSk,
        AccessKeyId:     "x",
        SecretAccessKey: "xxx",
        Region:          "xxx",
    }
    setDomainIdByRemote(profile)
    assert.Equal(t, util.NullString, profile.DomainId)
}
