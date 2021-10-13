// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "testing"
)

var (
    commonServiceCmd = []string{
        "hcloud",
        "HWCloudCliTest",
        "CreateDCSInstance/v1",
        "--project_id=06057688bxxxxxxxxxxfc01fb35c740d",
        "--mountain=HuaShan",
        "--region=br-iaas-odin1",
        "--marker=dea077a2-2454-xxxx-xxxx-4bcf29bbc04f",
        "--capacity=1",
        "--access-key=TESTACCESSKEYIDNUM01",
        "--secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
    }

    tempServiceCmd = []string{
        "hcloud",
        "HWCloudCliTest",
        "CreateAmberServers",
        "--cli-region=br-iaas-odin1",
        "--project_id=2b31ed520xxxxxxebedb6e57xxxxxxxx",
        "--identity.methods.1=password",
        "--identity.amber_array_info.async_invoke_request.test01=test01value",
        "--identity.amber_array_info.nics.1.subnet_id=157ee789-03ea-45b1-a698-76c92660dd83",
    }
)

func TestNewCLIContext(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()

    serviceCmd := append(tempServiceCmd, "--access-key=TESTACCESSKEYIDNUM01",
        "--secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", "--retry-count=4")
    context, _, err := getContextForTest(serviceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, context.bodyParams, 3)
    assert.Equal(t, config.Password, context.bodyParams["identity.methods.1"].Value)
    assert.Equal(t, "test01value", context.bodyParams["identity.amber_array_info.async_invoke_request.test01"].Value)
    assert.Equal(t, "157ee789-03ea-45b1-a698-76c92660dd83", context.bodyParams["identity.amber_array_info.nics.1.subnet_id"].Value)

    pathParam := meta.UserParams{userProjectId: &meta.UserParamValue{Value: "2b31ed520xxxxxxebedb6e57xxxxxxxx", HasParsed: true}}
    assert.Equal(t, pathParam, context.pathParams)

    assert.Len(t, context.options, 2)
    assert.Equal(t, "br-iaas-odin1", context.options[config.RegionWithCli].Value)
    assert.Equal(t, "4", context.options[config.RetryCount].Value)

    assert.Len(t, context.authParams, 3)
    assert.Equal(t, "TESTACCESSKEYIDNUM01", context.authParams[config.AccessKey].Value)
    assert.Equal(t, "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", context.authParams[config.SecretKey].Value)
    assert.Equal(t, "2b31ed520xxxxxxebedb6e57xxxxxxxx", context.authParams[userProjectId].Value)
    assert.True(t, useAnonymousProfile([]string{config.AccessKey, config.SecretKey}, context.authParams))
}

func TestPutParamToCtxByPosition(t *testing.T) {
    ctx := initializeNewCLIContext()
    err := ctx.putParamToCtxByPosition(option, config.UserName, &meta.UserParamValue{Value: "bb", HasParsed: true})
    assert.Nil(t, err)
    assert.Len(t, ctx.authParams, 1)
    err = ctx.putParamToCtxByPosition(option, userProjectId, &meta.UserParamValue{Value: "cc", HasParsed: true})
    assert.Nil(t, err)
    assert.Len(t, ctx.authParams, 2)
    err = ctx.putParamToCtxByPosition(body, config.Mode, &meta.UserParamValue{Value: "AKSK", HasParsed: true})
    assert.Nil(t, err)
    assert.Len(t, ctx.bodyParams, 1)
    assert.Len(t, ctx.options, 0)
    err = ctx.putParamToCtxByPosition("aaa", "test", &meta.UserParamValue{Value: "AKSK", HasParsed: true})
    assert.NotNil(t, err)
}

func TestIsAuthParamWithCli(t *testing.T) {
    authParam, authParamWithCli := isAuthParamWithCli("aa")
    assert.False(t, authParam)
    assert.False(t, authParamWithCli)
    authParam, authParamWithCli = isAuthParamWithCli(config.UserName)
    assert.True(t, authParam)
    assert.False(t, authParamWithCli)
    authParam, authParamWithCli = isAuthParamWithCli(config.UserNameWithCli)
    assert.True(t, authParam)
    assert.True(t, authParamWithCli)
    authParam, authParamWithCli = isAuthParamWithCli(config.Mode)
    assert.False(t, authParam)
    assert.False(t, authParamWithCli)
}

func prepareContextForTest(commandStr []string) (*Context, error) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    command, userParams, err := buildInputParamMapAndCommand(commandStr)
    if err != nil {
        return nil, err
    }
    region, err := constructCommand(command, userParams)
    if err != nil {
        return nil, err
    }
    context := initializeCLIContext(command, nil, userParams)
    err = NewCLIContext(context, region)
    return context, err
}

func TestUseAnonymousProfile(t *testing.T) {
    ctx, err := prepareContextForTest(commonServiceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, ctx.authParams, 3)
    assert.Equal(t, "TESTACCESSKEYIDNUM01", ctx.authParams[config.AccessKey].Value)
    assert.Equal(t, "06057688bxxxxxxxxxxfc01fb35c740d", ctx.authParams[userProjectId].Value)
    assert.Equal(t, "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", ctx.authParams[config.SecretKey].Value)
    assert.True(t, useAnonymousProfile([]string{"access-key", "secret-key"}, ctx.authParams))
}

func TestUseAnonymousParamCheck(t *testing.T) {
    ctx, err := prepareContextForTest(commonServiceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    checked := useAnonymousParamCheck(ctx.authParams)
    assert.Equal(t, "username,password,domain", checked)
}

func TestGetInputJsonFile(t *testing.T) {
    ctx := initializeNewCLIContext()
    err := ctx.getInputJsonFile()
    assert.Nil(t, err)
    ctx.command.jsonInputInfo = &jsonInputInfo{key: config.JsonInputWithCli, value: "aa.bb.txt", content: &JsonInputMap{}}
    err = ctx.getInputJsonFile()
    assert.NotNil(t, err)
}

func TestGetInputProjectId(t *testing.T) {
    context := initializeNewCLIContext()
    context.command = &Command{hasProjectIdParam: true}
    context.authParams = meta.UserParams{config.SystemProjectId: &meta.UserParamValue{Value: "xxx", HasParsed: true}}

    key, value, err := context.getInputProjectId()
    assert.Nil(t, err)
    assert.Equal(t, "xxx", value)
    assert.Equal(t, "project-id", key)

    context.authParams = meta.UserParams{config.DomainId: &meta.UserParamValue{Value: "xxx", HasParsed: true}}
    key, value, err = context.getInputProjectId()
    assert.Nil(t, err)
    assert.Equal(t, util.NullString, value)
    assert.Equal(t, util.NullString, key)

    context.authParams = meta.UserParams{
        config.SystemProjectIdWithCli: &meta.UserParamValue{Value: "test01", HasParsed: true},
        config.SystemProjectId:        &meta.UserParamValue{Value: "test02", HasParsed: true}}
    key, value, err = context.getInputProjectId()
    assert.Nil(t, err)
    assert.Equal(t, "test01", value)
    assert.Equal(t, "cli-project-id", key)

    context.authParams = meta.UserParams{
        userProjectId:                 &meta.UserParamValue{Value: "test01", HasParsed: true},
        config.SystemProjectIdWithCli: &meta.UserParamValue{Value: "test02", HasParsed: true}}
    key, value, err = context.getInputProjectId()
    assert.Nil(t, err)
    assert.Equal(t, "test01", value)
    assert.Equal(t, "project_id", key)

    context.authParams = meta.UserParams{
        userProjectId:                 &meta.UserParamValue{Value: "test01", HasParsed: true},
        config.SystemProjectIdWithCli: &meta.UserParamValue{Value: "test02", HasParsed: true},
        config.SystemProjectId:        &meta.UserParamValue{Value: "test03", HasParsed: true}}
    key, value, err = context.getInputProjectId()
    assert.Nil(t, err)
    assert.Equal(t, "test01", value)
    assert.Equal(t, "project_id", key)

    context.command.jsonInputInfo = &jsonInputInfo{key: config.JsonInput, value: "xx", content: &JsonInputMap{Path: map[string]interface{}{config.SystemProjectId: "test04"}}}
    context.authParams = meta.UserParams{}
    key, value, err = context.getInputProjectId()
    assert.Nil(t, err)
    assert.Equal(t, "test04", value)
    assert.Equal(t, "project-id", key)

    context.command.jsonInputInfo.content.Path[userProjectId] = "test05"
    key, value, err = context.getInputProjectId()
    assert.Nil(t, err)
    assert.Equal(t, "test05", value)
    assert.Equal(t, "project_id", key)
}

func TestGetJsonInputProjectId(t *testing.T) {
    context := initializeNewCLIContext()
    key, value := context.getJsonInputProjectId()
    assert.Equal(t, util.NullString, key)
    assert.Equal(t, util.NullString, value)

    context.command = &Command{
        jsonInputInfo: &jsonInputInfo{
            key: config.JsonInput, value: "xx", content: &JsonInputMap{Path: map[string]interface{}{config.SystemProjectId: "test01"}}}}
    key, value = context.getJsonInputProjectId()
    assert.Equal(t, "project-id", key)
    assert.Equal(t, "test01", value)

    context.command.jsonInputInfo.content.Path[userProjectId] = "test02"
    key, value = context.getJsonInputProjectId()
    assert.Equal(t, "project_id", key)
    assert.Equal(t, "test02", value)
}

func TestGetAuthMode(t *testing.T) {
    command := &Command{service: "obs"}
    ctx := &Context{command: command}
    authMode := ctx.getAuthMode()
    assert.Equal(t, meta.ObsAkSk, authMode)
    profile := &config.Profile{AuthMode: meta.AkSk}
    ctx.profile = profile
    ctx.command.service = "iam"
    authMode = ctx.getAuthMode()
    assert.Equal(t, meta.AkSk, authMode)
}

func TestAddDomainIdHeader(t *testing.T) {
    contextTemp := initializeNewCLIContext()
    contextTemp.profile = &config.Profile{DomainId: util.NullString}
    contextTemp.domainIdParam = &meta.UserParamValue{Value: "TESTxxxxxxxxxxxxxxxxxxxxxxDOMAINID", HasParsed: true}
    cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    err := contextTemp.addDomainIdHeader(cliRequest, regionValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, cliRequest.Headers, 1)

    delete(cliRequest.Headers, xDomainId)
    contextTemp.domainIdParam = &meta.UserParamValue{Value: util.NullString, HasParsed: true}
    err = contextTemp.addDomainIdHeader(cliRequest, regionValue)
    assert.NotNil(t, err)
    assert.Len(t, cliRequest.Headers, 0)

    contextTemp.profile.DomainId = "TESTxxxxxxxxxxxxxxxxxxxxxxDOMAINID"
    err = contextTemp.addDomainIdHeader(cliRequest, regionValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, cliRequest.Headers, 1)
}

func TestAddProjectIdHeader(t *testing.T) {
    ctx, err := prepareContextForTest(commonServiceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    config.IsGlobalService = true
    regionValue := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    cliRequest, _ := ctx.constructCLIRequest(regionValue)
    config.IsGlobalService = false
    ctx.command.hasProjectIdParam = true
    err = ctx.profile.SetProjectId(config.SystemProjectId, "38xxxxxxxxxxxxxxxxxxxxxxxxxxxx28")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    ctx.addProjectIdHeader(&cliRequest, regionValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, cliRequest.Headers, 1)
}

func TestTransformParam(t *testing.T) {
    tempParamLab := ParamsLib
    paramValue := &meta.UserParamValue{Value: "xxxx", HasParsed: true}
    context := initializeNewCLIContext()
    err := context.transformParam(config.UserNameWithCli, paramValue, true)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, context.authParams, 1)
    assert.Equal(t, "xxxx", context.authParams[config.UserNameWithCli].Value)

    ParamsLib = []meta.InnerParam{
        {ParamName: "test", Required: true, Position: paramPositionBody, ParamType: string(stringType)},
    }
    err = context.transformParam("test", paramValue, false)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, context.bodyParams, 1)
    assert.Equal(t, "xxxx", context.bodyParams["test"].Value)

    paramValue.ParamType = meta.SysAndApiTypeParam
    ParamsLib = []meta.InnerParam{
        {ParamName: config.UserName, Required: true, Position: paramPositionHeader, ParamType: string(stringType)},
    }
    err = context.transformParam(config.UserName, paramValue, true)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, context.headerParams, 1)
    assert.Len(t, context.authParams, 2)
    assert.Equal(t, "xxxx", context.headerParams[config.UserName].Value)

    ParamsLib = tempParamLab
}

func TestGetOutPutParamsFromSlice(t *testing.T) {
    paramSlice := []string{
        "--cli-output-rows=ListAllMyBucketsResult.Buckets.Bucket",
        "--cli-output-cols=response_header.X-Subject-Token",
        "--output-num=false",
    }
    tableParam := getOutPutParamsFromSlice(paramSlice)
    assert.True(t, len(tableParam[0]) > 0)
    assert.True(t, len(tableParam[1]) > 0)
    assert.True(t, len(tableParam[2]) > 0)
    paramSlice = []string{
        "--output-rows=ListAllMyBucketsResult.Buckets.Bucket",
        "--cli-output-num=false",
    }
    tableParam = getOutPutParamsFromSlice(paramSlice)
    assert.True(t, len(tableParam[0]) > 0)
    assert.True(t, len(tableParam[1]) == 0)
    assert.True(t, len(tableParam[2]) > 0)
}

func TestCheckIsReservedParam(t *testing.T) {
    cliReservedParam, nonCliReservedParam := checkIsReservedParam("aa")
    assert.False(t, cliReservedParam)
    assert.False(t, nonCliReservedParam)
    cliReservedParam, nonCliReservedParam = checkIsReservedParam(config.UserNameWithCli)
    assert.True(t, cliReservedParam)
    assert.False(t, nonCliReservedParam)
    cliReservedParam, nonCliReservedParam = checkIsReservedParam(config.UserName)
    assert.False(t, cliReservedParam)
    assert.True(t, nonCliReservedParam)
}

func TestCheckIsParamObject(t *testing.T) {
    paramMach, containsParamObject := checkIsParamObject("aa", "bb")
    assert.False(t, paramMach)
    assert.False(t, containsParamObject)
    paramMach, containsParamObject = checkIsParamObject(util.ParamObject, "bb")
    assert.True(t, paramMach)
    assert.True(t, containsParamObject)
    paramMach, containsParamObject = checkIsParamObject("aa.[N].{*}.bb", "aa.[N].aa.bb")
    assert.True(t, paramMach)
    assert.True(t, containsParamObject)
    paramMach, containsParamObject = checkIsParamObject("aa.[N].aa.bb", "aa.[N].cc.bb")
    assert.False(t, paramMach)
    assert.False(t, containsParamObject)
}

func TestCheckNeedAskUser(t *testing.T) {
    askUser := checkNeedAskUser(util.ParamObject, false, true)
    assert.False(t, askUser)
    askUser = checkNeedAskUser("aa.[N].aa.bb", false, false)
    assert.False(t, askUser)
    askUser = checkNeedAskUser("aa.[N].{*}.bb", false, true)
    assert.False(t, askUser)
    askUser = checkNeedAskUser(config.UserName, true, false)
    assert.True(t, askUser)
    askUser = checkNeedAskUser(config.UserName, false, false)
    assert.False(t, askUser)
}

func TestIsSpecialServiceApi(t *testing.T) {
    isSpecialServerApi, isCustomizeBodyApi := isSpecialServiceApi("RDS", "CreateInstance/v3")
    assert.True(t, isSpecialServerApi)
    assert.False(t, isCustomizeBodyApi)

    isSpecialServerApi, isCustomizeBodyApi = isSpecialServiceApi("Meeting", "ShowMeetingFileList/v1")
    assert.True(t, isSpecialServerApi)
    assert.True(t, isCustomizeBodyApi)

    isSpecialServerApi, isCustomizeBodyApi = isSpecialServiceApi("meeting", "showmeetingfilelist")
    assert.True(t, isSpecialServerApi)
    assert.True(t, isCustomizeBodyApi)

    isSpecialServerApi, isCustomizeBodyApi = isSpecialServiceApi("Meeting", "ShowMeeting")
    assert.False(t, isSpecialServerApi)
    assert.False(t, isCustomizeBodyApi)

    isSpecialServerApi, isCustomizeBodyApi = isSpecialServiceApi("Meeting", "ShowMeetingFileList/v3")
    assert.False(t, isSpecialServerApi)
    assert.False(t, isCustomizeBodyApi)
}

func TestGetReservedItemValueByName(t *testing.T) {
    paramSlice := []string{"--cli-region=aa", "--region=aaa", "--bb=bb"}
    targetValue, targetKey := getReservedItemValueByName(paramSlice, config.Region)
    assert.Equal(t, config.RegionWithCli, targetKey)
    assert.Equal(t, "aa", targetValue)
    paramSlice = []string{"--region=aaa", "--bb=bb"}
    targetValue, targetKey = getReservedItemValueByName(paramSlice, config.Region)
    assert.Equal(t, config.Region, targetKey)
    assert.Equal(t, "aaa", targetValue)
}

func TestIsContainReservedParam(t *testing.T) {
    standardParamKey := isContainReservedParam(config.PasswordWithCli, authReservedCommand)
    assert.Equal(t, config.Password, standardParamKey)
    standardParamKey = isContainReservedParam("aa", authReservedCommand)
    assert.Equal(t, util.NullString, standardParamKey)

}

func TestParseCliInputParam(t *testing.T) {
    cmd := []string{"--profile=test", "--mode=token", "--X-Auth-Token=1"}
    command := &Command{service: "configure", operation: "set"}
    paramMap, err := parseInputParamToUserParams(command, cmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "1", paramMap[config.XAuthToken].Value)
    assert.Equal(t, "token", paramMap[config.Mode].Value)
    assert.Equal(t, "test", paramMap[config.ProfileField].Value)

    cmd = []string{"--cli-mode=token", "--cli-x-auth-token=1"}
    paramMap, err = parseInputParamToUserParams(command, cmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Equal(t, "1", paramMap[config.XAuthTokenWithCli].Value)
    assert.Equal(t, "token", paramMap[config.ModeWithCli].Value)
}

func TestCheckAuthTypes(t *testing.T) {
    ctx := &Context{}
    assert.Nil(t, ctx.checkAuthTypes())

    ctx.authParams = meta.UserParams{config.XAuthTokenWithCli: &meta.UserParamValue{Value: "token", HasParsed: true}}
    assert.Nil(t, ctx.checkAuthTypes())

    ctx.authParams = meta.UserParams{
        config.XAuthToken: &meta.UserParamValue{Value: "token", HasParsed: true},
        config.UserName:   &meta.UserParamValue{Value: "name", HasParsed: true},
        config.Password:   &meta.UserParamValue{Value: "word", HasParsed: true},
        config.Domain:     &meta.UserParamValue{Value: "domain", HasParsed: true},
        config.AccessKey:  &meta.UserParamValue{Value: "ak", HasParsed: true},
    }
    err := ctx.checkAuthTypes()
    assert.NotNil(t, err)
    if assert.Error(t, err) {
        assert.Contains(t, err.Error(), "token")
        assert.Contains(t, err.Error(), "account")
        assert.Contains(t, err.Error(), "AKSK")
    }
    ctx.authParams = meta.UserParams{
        config.XAuthToken:        &meta.UserParamValue{Value: "token", HasParsed: true},
        config.XAuthTokenWithCli: &meta.UserParamValue{Value: "cliToken", HasParsed: true},
        config.AccessKey:         &meta.UserParamValue{Value: "ak", HasParsed: true},
        config.SecretKeyWithCli:  &meta.UserParamValue{Value: "sk", HasParsed: true},
    }
    err = ctx.checkAuthTypes()
    assert.NotNil(t, err)
    if assert.Error(t, err) {
        assert.Contains(t, err.Error(), "token")
        assert.Contains(t, err.Error(), "AKSK")
    }
}

func TestCheckAndAddSysPlusApiParamToCtx(t *testing.T) {
    context := initializeNewCLIContext()
    param := meta.InnerParam{ParamName: config.UserName, Required: true, ParamType: string(stringType), Position: paramPositionQuery}
    paramValue := &meta.UserParamValue{Value: "xxx", HasParsed: true}
    err := context.checkAndAddSysPlusApiParamToCtx(config.UserName, paramValue, param, false, true)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, context.authParams, 1)
    assert.Len(t, context.queryParams, 1)
    assert.True(t, paramValue.IsEncrypt)

    param = meta.InnerParam{ParamName: "username.{*}.bb", Required: true, ParamType: string(stringType), Position: paramPositionHeader, EnumValue: []interface{}{"ww", "yy"}}
    paramValue = &meta.UserParamValue{Value: "xxx", HasParsed: true}
    err = context.checkAndAddSysPlusApiParamToCtx("username.aa.bb", paramValue, param, true, false)
    assert.NotNil(t, err)

    paramValue = &meta.UserParamValue{Value: "ww", HasParsed: true}
    err = context.checkAndAddSysPlusApiParamToCtx("username.aa.bb", paramValue, param, false, false)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, context.headerParams, 1)
    assert.Len(t, context.options, 1)
}

func TestCheckHasCliReservedParam(t *testing.T) {
    cliRegionValue := &meta.UserParamValue{Value: "testA", HasParsed: true}
    regionValue := &meta.UserParamValue{Value: "testA", HasParsed: true}
    userParamMap := meta.UserParams{
        config.RegionWithCli: cliRegionValue,
        config.Region:        regionValue,
    }
    checkHasCliReservedParam(userParamMap, config.Region, regionValue)
    assert.Equal(t, meta.ApiTypeParam, regionValue.ParamType)

    userProjectValue := &meta.UserParamValue{Value: "testA", HasParsed: true}
    userParamMap = meta.UserParams{
        userProjectId: userProjectValue,
    }
    checkHasCliReservedParam(userParamMap, userProjectId, userProjectValue)
    assert.Equal(t, util.NullString, userProjectValue.ParamType)
}

func TestSetProfile(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    context := Context{
        command: &Command{hasProjectIdParam: true},
        authParams: meta.UserParams{
            config.AccessKey: &meta.UserParamValue{Value: "test", HasParsed: true},
        }}
    region := &meta.UserParamValue{Value: defaultRegionValue, HasParsed: true}
    err := context.setProfile(region)
    assert.NotNil(t, err)
    fmt.Println(err.Error())

    context.authParams[config.SecretKey] = &meta.UserParamValue{Value: "test", HasParsed: true}
    err = context.setProfile(region)
    assert.Nil(t, err)
    if err != nil {
        return
    }

    context.authParams = meta.UserParams{config.UserName: &meta.UserParamValue{Value: "test", HasParsed: true},
        config.Password: &meta.UserParamValue{Value: "test", HasParsed: true},
        config.Domain:   &meta.UserParamValue{Value: "test", HasParsed: true},}
    err = context.setProfile(region)
    assert.NotNil(t, err)
    fmt.Println(err.Error())

    context.authParams = meta.UserParams{config.XAuthToken: &meta.UserParamValue{Value: "test", HasParsed: true},
        config.DomainId: &meta.UserParamValue{Value: "domainIdxxxxxxxxxxxxxxxxxxxxx001", HasParsed: true}}
    context.command.hasDomainIdParam = true
    err = context.setProfile(region)
    assert.Nil(t, err)
    if err != nil {
        return
    }
}
