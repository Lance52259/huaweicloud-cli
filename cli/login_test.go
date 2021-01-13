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

func TestGetInputProjectId(t *testing.T) {
    cmd := []string{"hcloud", "xx", "--project-id=xxx"}
    command := Command{hasProjectIdParam: true}
    ctx := &Context{command: &command}
    value := getInputProjectId(ctx, cmd)
    assert.Equal(t, "xxx", value)

    cmd = []string{"hcloud", "xxx", "--cli-region=xxx"}
    value = getInputProjectId(ctx, cmd)
    assert.Equal(t, "", value)

    cmd = []string{"hcloud", "xxx", "--cli-project-id=test01", "--project-id=test02"}
    value = getInputProjectId(ctx, cmd)
    assert.Equal(t, "test01", value)

    cmd = []string{"hcloud", "xxx", "--project_id=test01", "--cli-project-id=test02"}
    value = getInputProjectId(ctx, cmd)
    assert.Equal(t, "test01", value)

    cmd = []string{"hcloud", "xxx", "--project_id=test01", "--cli-project-id=test02", "--project-id=test03"}
    value = getInputProjectId(ctx, cmd)
    assert.Equal(t, "test01", value)

    pathJsonInput := map[string]string{"project-id": "test04"}
    jsonInput := &JsonInputMap{Path: pathJsonInput}
    ctx.jsonInput = jsonInput
    value = getInputProjectId(ctx, cmd)
    assert.Equal(t, "test04", value)

    pathJsonInput["project_id"] = "test05"
    ctx.jsonInput.Path = pathJsonInput
    value = getInputProjectId(ctx, cmd)
    assert.Equal(t, "test05", value)
}

func TestGetParamByFormat(t *testing.T) {
    result := getParamByFormat("cli-region", "xxx")
    assert.Equal(t, "--cli-region=xxx", result)
}

func TestIsDomainToken(t *testing.T) {
    paramMap := make(map[string]string)
    paramMap[scopeDomain] = "xxx"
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

func TestBuildUserAuthMap(t *testing.T) {
    expectParamMap := map[string]string{
        config.UserName:        "auth.identity.password.user.name",
        config.Password:        "auth.identity.password.user.password",
        config.Domain:          "auth.identity.password.user.domain.name",
        scopeDomain:            "auth.scope.domain.name",
        config.SystemProjectId: "auth.scope.project.id",
    }
    targetParamMap := make(map[string]string)
    buildUserAuthMap(targetParamMap)
    assert.Equal(t, expectParamMap, targetParamMap)
}

func TestReplaceParam(t *testing.T) {
    input := []string{"hcloud", "login", "--cli-username=xxx", "--cli-password=xxx", "--cli-domain=xxx", "--cli-region=xxx"}

    config.IsGlobalService = true
    paramSlice := replaceParam(input, false, "xxx")
    expect := []string{"--auth.identity.methods=password", "--auth.identity.password.user.name=xxx", "--auth.identity.password.user.password=xxx",
        "--auth.identity.password.user.domain.name=xxx", "--auth.scope.domain.name=xxx"}
    assert.ElementsMatch(t, expect, paramSlice)

    paramSlice = replaceParam(input, true, "xxx")
    expect = []string{"--auth.identity.methods=password", "--auth.identity.password.user.name=xxx", "--auth.identity.password.user.password=xxx",
        "--auth.identity.password.user.domain.name=xxx", "--auth.scope.domain.name=xxx"}
    assert.ElementsMatch(t, expect, paramSlice)

    config.IsGlobalService = false
    paramSlice = replaceParam(input, false, "xxx")
    expect = []string{"--auth.identity.methods=password", "--auth.identity.password.user.name=xxx", "--auth.identity.password.user.password=xxx",
        "--auth.identity.password.user.domain.name=xxx"}
    assert.ElementsMatch(t, expect, paramSlice)

    paramSlice = replaceParam(input, true, "")
    expect = []string{"--auth.identity.methods=password", "--auth.identity.password.user.name=xxx", "--auth.identity.password.user.password=xxx",
        "--auth.identity.password.user.domain.name=xxx"}
    assert.ElementsMatch(t, expect, paramSlice)

    paramSlice = replaceParam(input, true, "xxx")
    expect = []string{"--auth.identity.methods=password", "--auth.identity.password.user.name=xxx", "--auth.identity.password.user.password=xxx",
        "--auth.identity.password.user.domain.name=xxx", "--auth.scope.project.id=xxx"}
    assert.ElementsMatch(t, expect, paramSlice)
}

func TestGetUserAuthParam(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    input := []string{"hcloud", "HWCloudCliTest", "AddResource", "--offset=1", "--cli-username=xxx", "--cli-password=xxx", "--cli-domain=xxx", "--cli-region=xxx"}
    var ctx = &Context{profile: &config.Profile{}}
    err := getUserAuthParam(input, true, ctx)
    assert.Nil(t, err)

    err = getUserAuthParam(input, false, ctx)
    assert.Nil(t, err)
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

func TestReplaceExchangeTokenParam(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    anonymousProfile := config.Profile{
        AuthMode: meta.XAuthToken,
    }
    key, err := util.GenerateRandomData(util.WorkCrypterLen)
    assert.Nil(t, err)
    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
    assert.Nil(t, err)
    anonymousProfile.SetConfiguration(&config.Configuration{Crypter: key, Nonce: nonceStr})
    anonymousProfile.SetEncryptToken("abcd")
    paramSlice, err := replaceExchangeTokenParam(true, false, anonymousProfile)
    assert.Nil(t, err)
    assert.Equal(t, 2, len(paramSlice))

    paramSlice, err = replaceExchangeTokenParam(false, true, anonymousProfile)
    assert.NotNil(t, err)
    assert.Equal(t, 2, len(paramSlice))

    err = anonymousProfile.SetProjectId("projectIdxxxxxxxxxxxxxxxxxxxx001")
    assert.Nil(t, err)
    paramSlice, err = replaceExchangeTokenParam(false, true, anonymousProfile)
    assert.Nil(t, err)
    assert.Equal(t, 3, len(paramSlice))

    anonymousProfile.Region = "cn-north-7"
    paramSlice, err = replaceExchangeTokenParam(false, false, anonymousProfile)
    assert.Nil(t, err)
    assert.Equal(t, 4, len(paramSlice))
}

func TestBuildExchangeTokenCtx(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    regionParam1 := config.IsGlobalService
    anonymousProfile := config.Profile{
        AuthMode:  meta.XAuthToken,
        ProjectId: "projectIdxxxxxxxxxxxxxxxxxxxx001",
        Region:    "cn-north-7",
    }
    key, err := util.GenerateRandomData(util.WorkCrypterLen)
    assert.Nil(t, err)
    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
    assert.Nil(t, err)
    anonymousProfile.SetConfiguration(&config.Configuration{Crypter: key, Nonce: nonceStr})
    anonymousProfile.SetEncryptToken("abcd")
    config.IsGlobalService = false
    var ctx = &Context{profile: &anonymousProfile}
    err = buildExchangeTokenCtx(true, ctx)
    assert.Nil(t, err)
    config.IsGlobalService = regionParam1
}

func TestExchangeCurrentToken(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    regionParam1 := config.IsGlobalService
    anonymousProfile := config.Profile{
        AuthMode: meta.XAuthToken,
    }
    key, err := util.GenerateRandomData(util.WorkCrypterLen)
    assert.Nil(t, err)
    nonceStr, err := util.GenerateRandomData(util.WorkCrypterLen)
    assert.Nil(t, err)
    anonymousProfile.SetConfiguration(&config.Configuration{Crypter: key, Nonce: nonceStr})
    anonymousProfile.SetEncryptToken("abcd")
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

    err := createAndSetAnonymousProfile(cliContext, "", "")
    assert.NotNil(t, err)

    expectProfile := &config.Profile{
        AuthMode:        meta.AkSk,
        AccessKeyId:     "x",
        SecretAccessKey: "xxx",
    }

    cliContext.options = []string{}
    err = createAndSetAnonymousProfile(cliContext, "", "")
    assert.Nil(t, err)
    assert.Equal(t, expectProfile.AuthMode, cliContext.profile.AuthMode)
}

func TestGetProjectIdFromRemote(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    profile := config.Profile{
        AuthMode:        meta.AkSk,
        AccessKeyId:     "x",
        SecretAccessKey: "xxx",
        Region:          "xxx",
    }
    projectId := getProjectIdFromRemote(profile)
    assert.Equal(t, util.NullString, projectId)
}

func TestGetDomainIdFromRemote(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    profile := config.Profile{
        AuthMode:        meta.AkSk,
        AccessKeyId:     "x",
        SecretAccessKey: "xxx",
        Region:          "xxx",
    }
    domainId := getDomainIdFromRemote(profile)
    assert.Equal(t, util.NullString, domainId)
}
