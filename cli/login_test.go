package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net/http"
    "sort"
    "testing"
)

func TestIsContainProject(t *testing.T) {
    cmd := []string{"hcloud", "xx", "--project-id=xxx"}
    _, result, value := isContainProject(cmd)
    assert.True(t, result)
    assert.Equal(t, "xxx", value)

    cmd = []string{"hcloud", "xxx", "--region=xxx"}
    _, result, value = isContainProject(cmd)
    assert.False(t, result)
    assert.Equal(t, "", value)

    cmd = []string{"hcloud", "xxx", "--project_id=xxx"}
    _, result, value = isContainProject(cmd)
    assert.True(t, result)
    assert.Equal(t, "xxx", value)

    cmd = []string{"hcloud", "xxx", "--project_id=111", "--project-id=2222"}
    _, result, value = isContainProject(cmd)
    assert.True(t, result)
    assert.Equal(t, "2222", value)
}

func TestGetParamByFormat(t *testing.T) {
    result := getParamByFormat("region", "xxx")
    assert.Equal(t, "--region=xxx", result)
}

func TestIsDomainToken(t *testing.T) {
    paramMap := make(map[string]string)
    paramMap[scopeDomain] = "xxx"
    result := isDomainToken(true, "domain", paramMap)
    assert.False(t, result)

    result = isDomainToken(false, "domain", paramMap)
    assert.True(t, result)

    result = isDomainToken(false, "test", paramMap)
    assert.False(t, result)

    paramMap[scopeDomain] = config.NullString
    result = isDomainToken(false, "domain", paramMap)
    assert.False(t, result)

    result = isDomainToken(false, "test", paramMap)
    assert.False(t, result)
}

func TestBuildUserAuthMap(t *testing.T) {
    expectParamMap := make(map[string]string)
    expectParamMap[config.UserName] = "auth.identity.password.user.name"
    expectParamMap[config.Password] = "auth.identity.password.user.password"
    expectParamMap[config.Domain] = "auth.identity.password.user.domain.name"
    expectParamMap[scopeDomain] = "auth.scope.domain.name"
    expectParamMap[config.Region] = "region"
    expectParamMap[config.SystemProjectId] = "auth.scope.project.id"

    targetParamMap := make(map[string]string)
    buildUserAuthMap(targetParamMap)
    assert.Equal(t, expectParamMap, targetParamMap)
}

func TestReplaceParam(t *testing.T) {
    var paramSlice []string
    input := []string{"hcloud", "login", "--username=xxx", "--password=xxx", "--domain=xxx", "--region=xxx"}

    paramSlice, err := replaceParam(input, paramSlice)
    expect := []string{"--auth.identity.password.user.name=xxx", "--auth.identity.password.user.password=xxx",
        "--auth.identity.password.user.domain.name=xxx", "--auth.scope.domain.name=xxx", "--region=xxx"}

    assert.Nil(t, err)
    sort.Strings(paramSlice)
    sort.Strings(expect)
    assert.Equal(t, expect, paramSlice)
}

func TestGetUserAuthParam(t *testing.T) {
    input := []string{"hcloud", "ecs", "ListServersDetails", "--offset=1", "--username=xxx", "--password=xxx", "--domain=xxx", "--region=xxx"}

    var ctx = &Context{}
    err := getUserAuthParam(input, ctx)
    assert.Nil(t, err)
}

func TestGetToken(t *testing.T) {
    resp := &http.Response{}
    resp.StatusCode = 401

    token, err := getToken(resp)
    assert.NotNil(t, err)
    assert.Equal(t, config.NullString, token)
}

func TestProcessUserAuth(t *testing.T) {
    InnerRequestFlag = true
    ctx := &Context{}
    cmd := &Command{}
    def := &meta.ApiDefinition{}

    cmd.definition = def
    ctx.command = cmd
    ctx.inputParams = []string{"hcloud", "ecs", "ListServersDetails", "--offset=1", "--username=xxx", "--password=xxx", "--domain=xxx", "--region=xxx"}
    result, err := processUserAuth(ctx)
    assert.NotNil(t, err)
    assert.Equal(t, config.NullString, result)
}

func TestReplaceExchangeTokenParam(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    anonymousProfile := config.Profile{
        AuthMode:     meta.XAuthToken,
        OutputFormat: config.RawFormat,
    }
    anonymousProfile.SetConfiguration(&config.Configuration{Crypter: util.GenerateCryptKey()})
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

func TestGetExchangeUserAuthParam(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    regionParam1 := config.IsGlobalService
    anonymousProfile := config.Profile{
        AuthMode:     meta.XAuthToken,
        OutputFormat: config.RawFormat,
        ProjectId:    "projectIdxxxxxxxxxxxxxxxxxxxx001",
        Region:       "cn-north-7",
    }
    anonymousProfile.SetConfiguration(&config.Configuration{Crypter: util.GenerateCryptKey()})
    anonymousProfile.SetEncryptToken("abcd")
    config.IsGlobalService = false
    var ctx = &Context{}
    err := getExchangeUserAuthParam(anonymousProfile, ctx, true)
    assert.Nil(t, err)
    config.IsGlobalService = regionParam1
}

func TestExchangeCurrentToken(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    regionParam1 := config.IsGlobalService
    anonymousProfile := config.Profile{
        AuthMode:     meta.XAuthToken,
        OutputFormat: config.RawFormat,
    }
    anonymousProfile.SetConfiguration(&config.Configuration{Crypter: util.GenerateCryptKey()})
    anonymousProfile.SetEncryptToken("abcd")
    serviceCmd := []string{
        "--project-id=projectIdxxxxxxxxxxxxxxxxxxxx001",
        "--region=cn-north-7",
    }
    tmpDef := meta.ApiDefinition{
        HasProjectIdParam: true,
    }
    tmpCommand := Command{definition: &tmpDef,}
    cliContext := Context{
        inputParams: serviceCmd,
        command:     &tmpCommand,
    }
    config.IsGlobalService = false
    targetProfile, err := exchangeCurrentToken(anonymousProfile, &cliContext)
    assert.NotNil(t, err)
    assert.True(t, targetProfile.GetEncryptToken() == anonymousProfile.GetEncryptToken())
    config.IsGlobalService = regionParam1
}
