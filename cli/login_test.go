// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
    "bytes"
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "io/ioutil"
    "net/http"
    "strconv"
    "strings"
    "testing"
)

func TestBuildAccountTokenMap(t *testing.T) {
    expectParamMap := map[string]string{
        config.UserName:        "auth.identity.password.user.name",
        config.Password:        "auth.identity.password.user.password",
        config.Domain:          "auth.identity.password.user.domain.name",
        config.SystemProjectId: "auth.scope.project.id",
        config.Region:          "auth.scope.project.name",
    }
    targetParamMap := make(map[string]string)
    buildAccountTokenMap(targetParamMap)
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
    delete(expect, domainNameScope)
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
    err := config.SetConfigKeyAndNonce(anonymousProfile)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    config.IsGlobalService = true
    paramSlice, err := replaceExchangeTokenParam(false, false, anonymousProfile)
    assert.NotNil(t, err)
    assert.Len(t, paramSlice, 1)
    err = anonymousProfile.SetEncryptToken(config.XAuthToken, []byte("abcd"))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    paramSlice, err = replaceExchangeTokenParam(false, false, anonymousProfile)
    assert.Nil(t, err)
    assert.Len(t, paramSlice, 2)

    paramSlice, err = replaceExchangeTokenParam(true, false, anonymousProfile)
    assert.Nil(t, err)
    assert.Len(t, paramSlice, 2)

    config.IsGlobalService = false
    paramSlice, err = replaceExchangeTokenParam(true, false, anonymousProfile)
    assert.NotNil(t, err)
    assert.Len(t, paramSlice, 2)

    paramSlice, err = replaceExchangeTokenParam(false, false, anonymousProfile)
    assert.NotNil(t, err)
    assert.Len(t, paramSlice, 2)

    err = anonymousProfile.SetProjectId(userProjectId, "projectIdxxxxxxxxxxxxxxxxxxxx001")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    paramSlice, err = replaceExchangeTokenParam(true, false, anonymousProfile)
    assert.Nil(t, err)
    assert.Len(t, paramSlice, 3)

    paramSlice, err = replaceExchangeTokenParam(false, false, anonymousProfile)
    assert.NotNil(t, err)
    assert.Len(t, paramSlice, 2)

    anonymousProfile.Region = "cn-north-7"
    paramSlice, err = replaceExchangeTokenParam(true, false, anonymousProfile)
    assert.Nil(t, err)
    assert.Len(t, paramSlice, 3)
}

func TestGetAccountAuthParam(t *testing.T) {
    input := []string{"--offset=1", "--cli-username=xxx", "--cli-password=xxx", "--cli-domain=xxx", "--cli-region=xxx"}
    context := initializeNewCLIContext()
    context.profile = &config.Profile{}
    authParams := parseInputUserParamToMap(input)
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    err := getAccountAuthParam(authParams, true, context, regionValue)
    assert.NotNil(t, err)
    context.profile.ProjectId = "xxx"
    err = getAccountAuthParam(authParams, true, context, regionValue)
    assert.Nil(t, err)
    context.profile.ProjectId = util.NullString
    err = getAccountAuthParam(authParams, false, context, regionValue)
    assert.NotNil(t, err)
    context.profile.Region = "xxx"
    err = getAccountAuthParam(authParams, false, context, regionValue)
    assert.Nil(t, err)
}

func prepareTokenProfileForTest(anonymousProfile *config.Profile) error {
    err := config.SetConfigKeyAndNonce(anonymousProfile)
    if err != nil {
        return err
    }
    return anonymousProfile.SetEncryptToken(config.XAuthToken, []byte("abcd"))
}

func TestBuildExchangeTokenCtx(t *testing.T) {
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
    err = buildExchangeTokenCtx(true, false, ctx, regionValue)
    assert.Nil(t, err)
    config.IsGlobalService = regionParam1
}

func TestGetToken(t *testing.T) {
    _, err := getToken(nil)
    assert.EqualError(t, err, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "response is null.")).Error())

    resp := &http.Response{StatusCode: 200, Header: http.Header{xSubjectToken: []string{util.NullString}}}
    _, err = getToken(resp)
    assert.EqualError(t, err, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "there is no token in the response header.")).Error())

    resp.Header[xSubjectToken][0] = "test"
    token, err := getToken(resp)
    assert.Nil(t, err)
    assert.Equal(t, "test", resp.Header[xSubjectToken][0])

    resp.StatusCode = 401
    token, err = getToken(resp)
    assert.EqualError(t, err, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "API response status code is "+strconv.Itoa(resp.StatusCode))).Error())
    assert.Equal(t, util.NullString, token)

    temp := "\"error_msg\": \"Orchestration error: Invalid query parameter: offset, number required\""
    resp.Body = ioutil.NopCloser(bytes.NewBuffer([]byte(temp)))
    token, err = getToken(resp)
    assert.EqualError(t, err, util.OpenApiError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, temp)).Error())
    assert.Equal(t, util.NullString, token)
}

func TestProcessAccountAuth(t *testing.T) {
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    inputCmd := []string{util.CliShortName, "HWCloudCliTest", "AddResource", "--offset=1", "--cli-username=xxx", "--cli-password=xxx", "--cli-domain=xxx", "--cli-region=xxx"}
    command, userParams, err := buildInputParamMapAndCommand(inputCmd)
    assert.Nil(t, err)
    if err != nil {
        util.Errorln(err)
        return
    }
    context := initializeNewCLIContext()
    _, err = processAccountAuth(context, regionValue)
    assert.EqualError(t, err, util.CliError.FormatError(util.GetMessageWithOneParam(util.MSG_AUTH_FAILED_ERROR, "failed to obtain API details")).Error())

    context.command = command
    context.inputParams = userParams
    context.command.definition = &meta.ApiDefinition{}
    result, err := processAccountAuth(context, regionValue)
    assert.NotNil(t, err)
    assert.Equal(t, util.NullString, result)
}

func TestExchangeCurrentToken(t *testing.T) {
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    regionParam1 := config.IsGlobalService
    anonymousProfile := config.Profile{AuthMode: meta.XAuthToken}
    err := prepareTokenProfileForTest(&anonymousProfile)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    config.IsGlobalService = false
    err = exchangeCurrentToken(true, false, &anonymousProfile, regionValue)
    assert.NotNil(t, err)
    encryptToken1, err := anonymousProfile.GetEncryptToken()
    assert.Nil(t, err)
    assert.Equal(t, "abcd", string(encryptToken1))
    config.IsGlobalService = regionParam1
}

func TestCreateAndSetProfileByAKSK(t *testing.T) {
    cliContext := initializeNewCLIContext()
    cliContext.command.hasProjectIdParam = true
    cliContext.options = meta.UserParams{config.ProfileFieldWithCli: &meta.UserParamValue{Value: "test", HasParsed: true}}
    cliContext.authParams = meta.UserParams{
        config.AccessKeyWithCli: &meta.UserParamValue{Value: "TESTACCESSKEYIDNUM01", HasParsed: true},
        config.SecretKeyWithCli: &meta.UserParamValue{Value: "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", HasParsed: true},
    }
    profile := &config.Profile{}
    err := createAndSetProfileByAKSK(cliContext, profile)
    assert.Nil(t, err)
    assert.Equal(t, meta.AuthMode(AKSKAuthMode), profile.AuthMode)

    expectProfile := &config.Profile{
        AuthMode:        meta.AkSk,
        AccessKeyId:     "x",
        SecretAccessKey: "xxx",
    }

    cliContext.options = meta.UserParams{}
    err = createAndSetProfileByAKSK(cliContext, &config.Profile{})
    assert.Nil(t, err)
    assert.Equal(t, expectProfile.AuthMode, cliContext.profile.AuthMode)
}

func TestCreateAndSetProfileByAccount(t *testing.T) {
    cliContext := initializeNewCLIContext()
    inputParam := []string{util.CliShortName, "HWCloudCliTest", "--offset=1", "--cli-domain=xxx", "--cli-username=x", "--cli-password=xx", "--cli-region=x", "--project_id=xxx"}
    command, userParams, err := buildInputParamMapAndCommand(inputParam)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    cliContext.inputParams = userParams
    cliContext.command = command
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    profile := &config.Profile{Region: "x", ProjectId: "xxx"}
    err = createAndSetProfileByAccount(cliContext, profile, regionValue)
    assert.NotNil(t, err)
}

func TestCreateAndSetProfileByToken(t *testing.T) {
    ctx := initializeNewCLIContext()
    ctx.command.hasProjectIdParam = true
    profile := &config.Profile{Region: "cn-north-7", ProjectId: "123456"}
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    ctx.options = meta.UserParams{config.Mode: &meta.UserParamValue{Value: AKSKAuthMode, HasParsed: true}}
    err := createAndSetProfileByToken(ctx, profile, regionValue)
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithThreeParam(util.MSG_MODE_CANNOT_DIFFERENT_WITH_OTHERS_ERROR, string(meta.XAuthToken), config.Mode, string(meta.XAuthToken))).Error())
    delete(ctx.options, config.Mode)

    ctx.authParams = meta.UserParams{config.XAuthToken: &meta.UserParamValue{Value: "token1", HasParsed: true}}
    assert.Nil(t, createAndSetProfileByToken(ctx, profile, regionValue))
    assert.True(t, len(ctx.profile.XAuthToken) > 0)
    assert.Equal(t, "cn-north-7", ctx.profile.Region)
    assert.Equal(t, "123456", ctx.profile.ProjectId)

    profile = &config.Profile{}
    ctx.command.hasProjectIdParam = false
    ctx.authParams = meta.UserParams{config.XAuthTokenWithCli: &meta.UserParamValue{Value: "token2", HasParsed: true}}
    assert.Nil(t, createAndSetProfileByToken(ctx, profile, regionValue))
    assert.True(t, len(ctx.profile.XAuthToken) > 0)
    assert.Equal(t, meta.XAuthToken, ctx.profile.AuthMode)

    ctx.options = meta.UserParams{
        config.ProfileFieldWithCli: &meta.UserParamValue{Value: "default", HasParsed: true},
        config.ProfileField:        &meta.UserParamValue{Value: "aoding", HasParsed: true},
    }
    assert.Nil(t, createAndSetProfileByToken(ctx, profile, regionValue))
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
        config.SecurityTokenWithCli: &meta.UserParamValue{Value: "Eugxxos", HasParsed: true},
    }
    ctx.command.hasProjectIdParam = true
    profile := &config.Profile{}
    err := buildTempAKSKProfile(ctx, profile)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, config.AccessKeyWithCli+util.Comma+config.SecretKeyWithCli+util.Comma+config.SecurityTokenWithCli)))

    ctx.authParams[config.AccessKeyWithCli] = &meta.UserParamValue{Value: "ggpj", HasParsed: true}
    ctx.authParams[config.SecretKeyWithCli] = &meta.UserParamValue{Value: "ggpj", HasParsed: true}
    err = buildTempAKSKProfile(ctx, profile)
    assert.Nil(t, err)
    assert.Equal(t, meta.AkSk, profile.AuthMode)
    assert.True(t, len(profile.AccessKeyId) > 0)
    assert.True(t, len(profile.SecretAccessKey) > 0)
    assert.True(t, len(profile.SecurityToken) > 0)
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

func TestBuildIAMApiCommand(t *testing.T) {
    iamCommand := &Command{service: iamServer, operation: getAccountTokenApi, isAutoComplete: util.InteractiveMode,
        definition: &meta.ApiDefinition{Request: meta.CLIRequest{
            Scheme: tagHttps, Host: "xxx.xxxxx.com", XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8",
        }}}
    err := buildIAMApiCommand(iamCommand, getAccountTokenApi)
    assert.Nil(t, err)
    assert.Equal(t, "/v3/auth/tokens", iamCommand.definition.Request.Path)
    assert.Equal(t, util.PostMethod, iamCommand.definition.Request.Method)
    iamCommand.operation = getDomainIdApi
    err = buildIAMApiCommand(iamCommand, getDomainIdApi)
    assert.Nil(t, err)
    assert.Equal(t, "/v3/auth/domains", iamCommand.definition.Request.Path)
    assert.Equal(t, util.GetMethod, iamCommand.definition.Request.Method)
    iamCommand.operation = getProjectIdApi
    err = buildIAMApiCommand(iamCommand, getProjectIdApi)
    assert.Nil(t, err)
    assert.Equal(t, "/v3/projects", iamCommand.definition.Request.Path)
    assert.Equal(t, util.GetMethod, iamCommand.definition.Request.Method)
    iamCommand.operation = createProjectIdApi
    err = buildIAMApiCommand(iamCommand, createProjectIdApi)
    assert.Nil(t, err)
    assert.Equal(t, "/v3/projects", iamCommand.definition.Request.Path)
    assert.Equal(t, util.PostMethod, iamCommand.definition.Request.Method)
    iamCommand.operation = listRegionsApi
    err = buildIAMApiCommand(iamCommand, listRegionsApi)
    assert.Nil(t, err)
    assert.Equal(t, "/v3/regions", iamCommand.definition.Request.Path)
    assert.Equal(t, util.GetMethod, iamCommand.definition.Request.Method)
    iamCommand.operation = defaultRegionValue
    err = buildIAMApiCommand(iamCommand, defaultRegionValue)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, defaultRegionValue)))
}

func TestBuildIAMCommand(t *testing.T) {
    iamContext := initializeNewCLIContext()
    iamContext.command = &Command{service: iamServer, operation: getAccountTokenApi, isAutoComplete: util.InteractiveMode,
        definition: &meta.ApiDefinition{Request: meta.CLIRequest{
            Scheme: tagHttps, Host: "xxx.xxxxx.com", XApiExplorerAuth: true, ContentType: "application/json;charset=UTF-8",
        }}}
    currentRegion := &meta.UserParamValue{Value: defaultRegionValue, IsCustom: false, IsEncrypt: false, HasParsed: true}
    err := buildIAMCommand(getAccountTokenApi, iamContext, currentRegion)
    assert.Nil(t, err)
    assert.Equal(t, "/v3/auth/tokens", iamContext.command.definition.Request.Path)
    assert.Equal(t, util.PostMethod, iamContext.command.definition.Request.Method)
    split := strings.Split(iamContext.command.definition.Request.Host, util.Separator)
    assert.Len(t, split, 4)
    assert.Equal(t, iamServer, split[0])
    assert.Equal(t, defaultRegionValue, split[1])
    assert.Equal(t, "myhuaweicloud", split[2])
    iamContext.command.operation = getDomainIdApi
    err = buildIAMCommand(getDomainIdApi, iamContext, currentRegion)
    assert.Nil(t, err)
    assert.Equal(t, "/v3/auth/domains", iamContext.command.definition.Request.Path)
    assert.Equal(t, util.GetMethod, iamContext.command.definition.Request.Method)
    iamContext.command.operation = getProjectIdApi
    err = buildIAMCommand(getProjectIdApi, iamContext, currentRegion)
    assert.Nil(t, err)
    assert.Equal(t, "/v3/projects", iamContext.command.definition.Request.Path)
    assert.Equal(t, util.GetMethod, iamContext.command.definition.Request.Method)
    iamContext.command.operation = createProjectIdApi
    err = buildIAMCommand(createProjectIdApi, iamContext, currentRegion)
    assert.Nil(t, err)
    assert.Equal(t, "/v3/projects", iamContext.command.definition.Request.Path)
    assert.Equal(t, util.PostMethod, iamContext.command.definition.Request.Method)
    iamContext.command.operation = listRegionsApi
    err = buildIAMCommand(listRegionsApi, iamContext, currentRegion)
    assert.Nil(t, err)
    assert.Equal(t, "/v3/regions", iamContext.command.definition.Request.Path)
    assert.Equal(t, util.GetMethod, iamContext.command.definition.Request.Method)
    iamContext.command.operation = defaultRegionValue
    err = buildIAMCommand(defaultRegionValue, iamContext, currentRegion)
    assert.NotNil(t, err)
    assert.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithOneParam(util.MSG_OPERATION_INVALID_NOTIP_ERROR, defaultRegionValue)))
}

func TestGetCredential(t *testing.T) {
    request, err := http.NewRequest(util.GetMethod, "test", bytes.NewBuffer([]byte(util.NullString)))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    conf, err := config.CreateConfiguration()
    assert.Nil(t, err)
    if err != nil {
        return
    }
    profile := config.CreateProfile(config.DefaultProfile)
    profile.SetConfiguration(&conf)
    err = getCredential(request, &profile, meta.XAuthToken, "debugRequestHost")
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_PROFILE_AUTH_MODE_PARAM_EMPTY_ERROR, string(meta.XAuthToken), config.XAuthTokenWithCli)).Error())

    profile.XAuthToken = "tk"
    err = getCredential(request, &profile, meta.XAuthToken, "debugRequestHost")
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.XAuthToken, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR, util.CliShortName))).Error())

    err = profile.SetEncryptToken(config.XAuthToken, []byte("tk"))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = getCredential(request, &profile, meta.XAuthToken, "debugRequestHost")
    assert.Nil(t, err)

    profile.AccessKeyId = "tk"
    err = getCredential(request, &profile, meta.ObsAkSk, "debugRequestHost")
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.AccessKey, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR, util.CliShortName))).Error())

    err = getCredential(request, &profile, meta.AkSk, "debugRequestHost")
    assert.EqualError(t, err, util.UseError.FormatError(util.GetMessageWithTwoParam(util.MSG_INVALID_PROFILE_VALUE_ERROR, config.AccessKey, util.GetMessageWithOneParam(util.MSG_READ_CONFIG_CONFIGURATION_TAMPER_ERROR, util.CliShortName))).Error())

    err = profile.SetEncryptAkAndSk(config.AccessKey, config.SecretKey, []byte("ak"), []byte("sk"))
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = getCredential(request, &profile, meta.ObsAkSk, "debugRequestHost")
    assert.Nil(t, err)

    err = getCredential(request, &profile, meta.AkSk, "debugRequestHost")
    assert.Nil(t, err)

    err = getCredential(request, &profile, util.NullString, "debugRequestHost")
    assert.Nil(t, err)
}
