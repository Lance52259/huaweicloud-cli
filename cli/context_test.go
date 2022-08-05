// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package cli

import (
    "archive/zip"
    "compress/gzip"
    "errors"
    "fmt"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "os"
    "path/filepath"
    "testing"
)

var (
    commonServiceCmd = append([]string{
        util.CliShortName,
        "HWCloudCliTest",
        "ImportApiIntoApiGroup/v1",
        "--project_id=06057688bxxxxxxxxxxfc01fb35c740d",
        "--access-key=TESTACCESSKEYIDNUM01",
        "--secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
        "--cli-region=br-iaas-odin1",
    }, paramsForTestBuildBody...)
)

func TestNewCLIContext(t *testing.T) {
    serviceCmd := append(commonServiceCmd, "--retry-count=a")
    context, _, err := getContextForTest(serviceCmd)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_OUT_OF_RANGE_ERROR, config.RetryCount, fmt.Sprintf("Min.: %d; max.: %d", config.MinRetryCount, config.MaxRetryCount))))

    serviceCmd = append(commonServiceCmd, "--output-rows=")
    context, _, err = getContextForTest(serviceCmd)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.OutputRows)))

    serviceCmd = append(commonServiceCmd, "--output-rows= ")
    context, _, err = getContextForTest(serviceCmd)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_INVALID_ERROR, config.OutputRows)))

    serviceCmd = []string{"hcloud", "vpc", "listvpcs", "--project-id=06057688bxxxxxxxxxxfc01fb35c740da", "--cli-region=br-iaas-odin1"}
    context, _, err = getContextForTest(serviceCmd)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_CONFIGURATION_NOT_EXIST_ERROR, util.CliShortName)))

    serviceCmd = append(commonServiceCmd, "--cli-retry-count=4")
    context, _, err = getContextForTest(serviceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, context.bodyParams, 26)
    assert.Equal(t, "rrr", context.bodyParams["paths.aaaPaths1.bbbPaths2.security.1.fffSecurity11.2"].Value)
    assert.Equal(t, "true", context.bodyParams["paths.aaaPaths1.bbbPaths2.responses.qqqResponses1.ipv6_enable"].Value)
    assert.Equal(t, meta.UserParams{}, context.pathParams)
    assert.Equal(t, meta.UserParams{}, context.queryParams)
    assert.Equal(t, meta.UserParams{}, context.headerParams)
    assert.Len(t, context.options, 2)
    assert.Equal(t, "br-iaas-odin1", context.options[config.RegionWithCli].Value)
    assert.Equal(t, "4", context.options[config.RetryCountWithCli].Value)
    assert.Len(t, context.authParams, 3)
    assert.Equal(t, "TESTACCESSKEYIDNUM01", context.authParams[config.AccessKey].Value)
    assert.Equal(t, "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", context.authParams[config.SecretKey].Value)
    assert.Equal(t, "06057688bxxxxxxxxxxfc01fb35c740d", context.authParams[userProjectId].Value)
    assert.True(t, config.AnyTargetParamExist([]string{config.AccessKey, config.SecretKey}, context.authParams))
}

func TestPutParamToCtxByPosition(t *testing.T) {
    ctx := initializeNewCLIContext()
    paramKey := "status"
    paramValue := meta.UserParamValue{Value: "test", HasParsed: true}
    err := ctx.putParamToCtxByPosition(body, paramKey, &meta.UserParamValue{Value: util.NullString, HasParsed: true})
    assert.Nil(t, err)
    assert.Equal(t, util.ParamWithEmptyValue, ctx.bodyParams[paramKey].Value)

    err = ctx.putParamToCtxByPosition(query, paramKey, &meta.UserParamValue{Value: util.NullString, HasParsed: true})
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, paramKey)))

    err = ctx.putParamToCtxByPosition(query, paramKey, &paramValue)
    assert.Nil(t, err)
    assert.Len(t, ctx.queryParams, 1)
    assert.Equal(t, paramValue.Value, ctx.queryParams[paramKey].Value)

    err = ctx.putParamToCtxByPosition(option, config.UserName, &paramValue)
    assert.Nil(t, err)
    assert.Len(t, ctx.authParams, 1)
    assert.Equal(t, paramValue.Value, ctx.authParams[config.UserName].Value)

    err = ctx.putParamToCtxByPosition(option, config.Region, &paramValue)
    assert.Nil(t, err)
    assert.Len(t, ctx.options, 1)
    assert.Equal(t, paramValue.Value, ctx.options[config.Region].Value)

    err = ctx.putParamToCtxByPosition(path, userProjectId, &paramValue)
    assert.Nil(t, err)
    assert.Len(t, ctx.authParams, 2)
    assert.Equal(t, paramValue.Value, ctx.authParams[userProjectId].Value)
    assert.Equal(t, paramValue.Value, ctx.pathParams[userProjectId].Value)

    err = ctx.putParamToCtxByPosition(path, paramKey, &paramValue)
    assert.Nil(t, err)
    assert.Len(t, ctx.pathParams, 2)
    assert.Equal(t, paramValue.Value, ctx.pathParams[paramKey].Value)

    err = ctx.putParamToCtxByPosition(header, config.Lang, &paramValue)
    assert.Nil(t, err)
    assert.Len(t, ctx.headerParams, 1)
    assert.Equal(t, paramValue.Value, ctx.headerParams[config.Lang].Value)

    err = ctx.putParamToCtxByPosition(cookie, paramKey, &paramValue)
    assert.Nil(t, err)
    assert.Len(t, ctx.cookieParams, 1)
    assert.Equal(t, paramValue.Value, ctx.cookieParams[paramKey].Value)

    err = ctx.putParamToCtxByPosition(formData, paramKey, &paramValue)
    assert.Nil(t, err)
    assert.Len(t, ctx.formData, 1)
    assert.Equal(t, paramValue.Value, ctx.formData[paramKey].Value)

    err = ctx.putParamToCtxByPosition("test", paramKey, &paramValue)
    util.EqualError(t, err, fmt.Sprint(util.CliError, util.GetMessageWithTwoParam(util.MSG_PARAM_INVALID_POSITION_ERROR, paramKey, "test")))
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
    command, userParams, err := buildInputParamMapAndCommand(commandStr)
    if err != nil {
        return nil, err
    }
    region, regionIndex, err := getRegionForYaml(command, userParams)
    if err != nil {
        return nil, err
    }

    err = constructCommand(command, region, regionIndex)
    if err != nil {
        return nil, err
    }
    context := initializeCLIContext(command, nil, userParams)
    err = NewCLIContext(context, region)
    return context, err
}

func TestAccountAnonymousProfile(t *testing.T) {
    ctx, err := prepareContextForTest(commonServiceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, ctx.authParams, 3)
    assert.Equal(t, "TESTACCESSKEYIDNUM01", ctx.authParams[config.AccessKey].Value)
    assert.Equal(t, "06057688bxxxxxxxxxxfc01fb35c740d", ctx.authParams[userProjectId].Value)
    assert.Equal(t, "TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", ctx.authParams[config.SecretKey].Value)
    assert.True(t, config.AnyTargetParamExist([]string{"access-key", "secret-key"}, ctx.authParams))
}

func TestAllParamForAccountExist(t *testing.T) {
    ctx, err := prepareContextForTest(commonServiceCmd)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = allParamForAccountExist(ctx.authParams)
    assert.NotNil(t, err)
}

func TestGetInputJsonFile(t *testing.T) {
    ctx := initializeNewCLIContext()
    err := ctx.getInputJsonFile()
    assert.Nil(t, err)

    ctx.command.jsonInputInfo = &jsonInputInfo{key: config.JsonInputWithCli, value: "test.txt", content: &JsonInputMap{}}
    err = ctx.getInputJsonFile()
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_INCORRECT_FILE_TYPE_ERROR, ctx.command.jsonInputInfo.key, meta.JsonSuffix)))

    filePath := filepath.Join(meta.RootPath, "test.json")
    ctx.command.jsonInputInfo.value = filePath
    err = ctx.getInputJsonFile()
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_FILE_CANNOT_FIND_ERROR, config.JsonInputWithCli)))

    err = os.MkdirAll(filePath, 0600)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = ctx.getInputJsonFile()
    assert.Contains(t, err.Error(), "读取cli-jsonInput参数文件失败")
    util.RemovePath(filePath)

    err = os.WriteFile(filePath, []byte( "test"), 0600)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    defer util.RemovePath(filePath)
    err = ctx.getInputJsonFile()
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_JSONINPUT_FILE_PARSE_ERROR, ctx.command.jsonInputInfo.key)))

    err = os.WriteFile(filePath, []byte("{}"), 0600)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = ctx.getInputJsonFile()
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_JSONINPUT_FORMAT_ERROR, ctx.command.jsonInputInfo.key, supportJsonInputUrl)))

    content := `{"formData":{"image_file":"images(1).jpg","attributes":"0,1,2,3"}}`
    err = os.WriteFile(filePath, []byte(content), 0600)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    err = ctx.getInputJsonFile()
    assert.Nil(t, err)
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
    cliRequest := &meta.CLIRequest{}
    ctx.buildAuthMode(cliRequest)
    assert.Equal(t, meta.ObsAkSk, cliRequest.AuthMode)

    profile := &config.Profile{AuthMode: meta.XAuthToken}
    ctx.profile = profile
    ctx.command.service = "iam"
    ctx.buildAuthMode(cliRequest)
    assert.Equal(t, meta.XAuthToken, cliRequest.AuthMode)

    ctx.command.service = "iotda"
    ctx.buildAuthMode(cliRequest)
    assert.Equal(t, meta.XAuthToken, cliRequest.AuthMode)

    profile.AuthMode = meta.AkSk
    ctx.buildAuthMode(cliRequest)
    assert.Equal(t, meta.DerivedAkSk, cliRequest.AuthMode)

    cliRequest.Host = "iotda.cn-north-7.myhuaweicloud.com"
    ctx.buildAuthMode(cliRequest)
    assert.Equal(t, meta.AkSk, cliRequest.AuthMode)
}

func TestAddDomainIdHeader(t *testing.T) {
    contextTemp := initializeNewCLIContext()
    contextTemp.profile = &config.Profile{DomainId: util.NullString}
    contextTemp.domainIdParam = &meta.UserParamValue{Value: "TESTxxxxxxxxxxxxxxxxxxxxxxDOMAINID", HasParsed: true}
    cliRequest := &meta.CLIRequest{Headers: meta.UserParams{}, Cookie: meta.UserParams{}}
    regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
    err := contextTemp.addDomainIdHeader(cliRequest, regionValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, cliRequest.Headers, 0)

    cliRequest.XApiExplorerAuth = true
    err = contextTemp.addDomainIdHeader(cliRequest, regionValue)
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
    regionValue := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
    cliRequest, _ := ctx.constructCLIRequest(regionValue)
    config.IsGlobalService = false
    ctx.command.hasProjectIdParam = true
    err = ctx.profile.SetProjectId(config.SystemProjectId, "38xxxxxxxxxxxxxxxxxxxxxxxxxxxx28")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    cliRequest.XApiExplorerAuth = false
    ctx.addProjectIdHeader(&cliRequest, regionValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, cliRequest.Headers, 0)

    cliRequest.XApiExplorerAuth = true
    ctx.addProjectIdHeader(&cliRequest, regionValue)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, cliRequest.Headers, 1)
}

func TestTransformParam(t *testing.T) {
    paramValue := &meta.UserParamValue{Value: "xxxx", HasParsed: true}
    context := initializeNewCLIContext()
    err := context.transformParam(config.UserNameWithCli, paramValue, true)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, context.authParams, 1)
    assert.Equal(t, "xxxx", context.authParams[config.UserNameWithCli].Value)

    context.command.definition = &meta.ApiDefinition{Params: []meta.InnerParam{
        {ParamName: "test", Required: true, Position: paramPositionBody, ParamType: string(stringType)},
    }}
    err = context.transformParam("test", paramValue, false)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.Len(t, context.bodyParams, 1)
    assert.Equal(t, "xxxx", context.bodyParams["test"].Value)

    paramValue.ParamType = meta.SysAndApiTypeParam
    context.command.definition.Params = []meta.InnerParam{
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

func TestIsContainReservedParam(t *testing.T) {
    standardParamKey := isContainReservedParam(config.PasswordWithCli, authReservedParams)
    assert.Equal(t, config.Password, standardParamKey)
    standardParamKey = isContainReservedParam("aa", authReservedParams)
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

func TestCheckSingleAuthParamGroup(t *testing.T) {
    ctx := &Context{}
    assert.Nil(t, ctx.checkSingleAuthParamGroup())

    ctx.authParams = meta.UserParams{config.XAuthTokenWithCli: &meta.UserParamValue{Value: "token", HasParsed: true}}
    assert.Nil(t, ctx.checkSingleAuthParamGroup())

    ctx.authParams = meta.UserParams{
        config.XAuthToken: &meta.UserParamValue{Value: "token", HasParsed: true},
        config.UserName:   &meta.UserParamValue{Value: "name", HasParsed: true},
        config.Password:   &meta.UserParamValue{Value: "word", HasParsed: true},
        config.Domain:     &meta.UserParamValue{Value: "domain", HasParsed: true},
        config.AccessKey:  &meta.UserParamValue{Value: "ak", HasParsed: true},
    }
    err := ctx.checkSingleAuthParamGroup()
    assert.NotNil(t, err)
    if assert.Error(t, err) {
        assert.Contains(t, err.Error(), "Token")
        assert.Contains(t, err.Error(), "Account")
        assert.Contains(t, err.Error(), "AKSK")
    }
    ctx.authParams = meta.UserParams{
        config.XAuthToken:        &meta.UserParamValue{Value: "token", HasParsed: true},
        config.XAuthTokenWithCli: &meta.UserParamValue{Value: "cliToken", HasParsed: true},
        config.AccessKey:         &meta.UserParamValue{Value: "ak", HasParsed: true},
        config.SecretKeyWithCli:  &meta.UserParamValue{Value: "sk", HasParsed: true},
    }
    err = ctx.checkSingleAuthParamGroup()
    assert.NotNil(t, err)
    if assert.Error(t, err) {
        assert.Contains(t, err.Error(), "Token")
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
    context := Context{
        command: &Command{hasProjectIdParam: true},
        authParams: meta.UserParams{
            config.AccessKey: &meta.UserParamValue{Value: "test", HasParsed: true},
        }}
    region := &meta.UserParamValue{Value: "cn-north-7", HasParsed: true}
    err := context.setProfile(region)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_CONFIG_AKSK_MUST_ERROR, config.AccessKey+util.Comma+config.SecretKeyWithCli)))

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
    assert.Contains(t, err.Error(), "认证失败")

    context.authParams = meta.UserParams{config.XAuthToken: &meta.UserParamValue{Value: "test", HasParsed: true},
        config.DomainId: &meta.UserParamValue{Value: "domainIdxxxxxxxxxxxxxxxxxxxxx001", HasParsed: true}}
    context.command.hasDomainIdParam = true
    err = context.setProfile(region)
    assert.Nil(t, err)

    context.authParams[config.DomainId].Value = "test"
    err = context.setProfile(region)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, config.DomainId, config.SupportAuthUrl)))

    context.authParams = meta.UserParams{config.SystemProjectId: &meta.UserParamValue{Value: "test", HasParsed: true}}
    err = context.setProfile(region)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithTwoParam(util.MSG_PARAM_REQUIRED_UNVALID_ERROR, config.SystemProjectId, config.SupportAuthUrl)))

    context.command.jsonInputInfo = &jsonInputInfo{content: &JsonInputMap{Path: map[string]interface{}{config.SystemProjectId: util.NullString}}}
    err = context.setProfile(region)
    util.EqualError(t, err, fmt.Sprint(util.UseError, util.GetMessageWithOneParam(util.MSG_PARAM_VALUE_IS_EMPTY_ERROR, config.SystemProjectId)))
}

func TestGetParamKeyAndValue(t *testing.T) {
    paramKey, paramValue := getParamKeyAndValue("aa")
    assert.Equal(t, util.NullString, paramKey)
    assert.Equal(t, util.NullString, paramValue)
    paramKey, paramValue = getParamKeyAndValue("--aa")
    assert.Equal(t, util.NullString, paramKey)
    assert.Equal(t, util.NullString, paramValue)
    paramKey, paramValue = getParamKeyAndValue("--=")
    assert.Equal(t, util.NullString, paramKey)
    assert.Equal(t, util.NullString, paramValue)
    paramKey, paramValue = getParamKeyAndValue("--aa=")
    assert.Equal(t, "aa", paramKey)
    assert.Equal(t, util.NullString, paramValue)
    paramKey, paramValue = getParamKeyAndValue("--aa=aa")
    assert.Equal(t, "aa", paramKey)
    assert.Equal(t, "aa", paramValue)
}

func TestSetSupportAndPrivacyStatement(t *testing.T) {
    SetSupportAndPrivacyStatement()
    assert.Equal(t, "/productdesc-hcli/hcli_01.html", supportHomeUrl)
    assert.Equal(t, "/usermanual-hcli/hcli_05_12.html", supportJsonInputUrl)
    assert.Equal(t, "/usermanual-hcli/hcli_09.html", config.SupportAuthUrl)

    meta.Environment = meta.G42GammaEnvironment
    config.SupportBaseUrl = "intl/en-us"
    privacyStatementUrl = "intl/en-us"
    tempLanguage := util.Language
    util.Language = util.LangCn
    SetSupportAndPrivacyStatement()
    assert.Equal(t, "intl/zh-cn/hcli_01.html", supportHomeUrl)
    assert.Equal(t, "intl/zh-cn/hcli_05_12.html", supportJsonInputUrl)
    assert.Equal(t, "intl/zh-cn/hcli_09.html", config.SupportAuthUrl)
    assert.Equal(t, "intl/zh-cn", privacyStatementUrl)

    config.SupportBaseUrl = "intl/zh-cn"
    privacyStatementUrl = "intl/zh-cn"
    util.Language = util.LangEn
    SetSupportAndPrivacyStatement()
    assert.Equal(t, "intl/en-us/hcli_01.html", supportHomeUrl)
    assert.Equal(t, "intl/en-us/hcli_05_12.html", supportJsonInputUrl)
    assert.Equal(t, "intl/en-us/hcli_09.html", config.SupportAuthUrl)
    assert.Equal(t, "intl/en-us", privacyStatementUrl)
    util.Language = tempLanguage
    meta.Environment = meta.BetaEnvironment
}

func TestSaveFilesFromZip(t *testing.T) {
    setOfflineModeForTest()
    tempPath, err := getZipOrTarGzForTest("zip")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    reader, err := zip.OpenReader(tempPath)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    defer func() {
        err := reader.Close()
        if err != nil {
            return
        }
    }()
    err = saveFilesFromZip(reader, meta.RootPath)
    assert.Nil(t, err)
    _, err = os.Stat(meta.GetServicesMetaPath(true))
    assert.Nil(t, err)
    removeTempCompressedPackage(tempPath)
    setOnlineModeForTest()
}

func TestSaveFilesFromTarGz(t *testing.T) {
    setOfflineModeForTest()
    tempPath, err := getZipOrTarGzForTest("tar.gz")
    assert.Nil(t, err)
    if err != nil {
        return
    }
    srcFile, err := os.Open(tempPath)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    defer func() {
        if err := srcFile.Close(); err != nil {
            return
        }
    }()

    gr, err := gzip.NewReader(srcFile)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    defer func() {
        if err := gr.Close(); err != nil {
            return
        }
    }()
    err = saveFilesFromTarGz(gr, meta.RootPath)
    assert.Nil(t, err)
    _, err = os.Stat(meta.GetServicesMetaPath(true))
    assert.Nil(t, err)
    removeTempCompressedPackage(tempPath)
    setOnlineModeForTest()
}

func TestWriteFileToLocal(t *testing.T) {
    dstPath := filepath.Join(meta.RootPath, "test.txt")
    srcPath := filepath.Join(meta.RootPath, "test.json")
    err := os.WriteFile(srcPath, []byte("test"), 0600)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    srcFile, err := os.Open(srcPath)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    defer func() {
        err = srcFile.Close()
        assert.Nil(t, err)
        if err != nil {
            return
        }
        util.RemovePath(dstPath, srcPath)
    }()
    err = writeFileToLocal(dstPath, srcFile)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    dstFileInfo, err := os.Stat(dstPath)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    assert.True(t, dstFileInfo.Size() > 0)
}

func getZipOrTarGzForTest(fileType string) (string, error) {
    fileName := meta.OfflineMetaRepo + util.Separator + fileType
    downloadUrl := originRepoUrl + "latest/" + fileName
    var contentType string
    if fileType == "zip" {
        contentType = "application/zip"
    } else if fileType == "tar.gz" {
        contentType = "application/gzip"
    }
    body, err := sendUpdateRequest(downloadUrl, contentType, downloadOfflinePackage)
    if err != nil {
        return util.NullString, err
    }
    return writePackageToTempPath(body, fileName, false)
}

func TestHandleWriteFileError(t *testing.T) {
    err := handleWriteFileError(os.ErrPermission, "test")
    assert.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CACHE_WRITE_TO_LOCAL_PERMISSION_ERROR, "test"))

    err = handleWriteFileError(os.ErrNotExist, "test")
    assert.EqualError(t, err, util.GetMessageWithOneParam(util.MSG_CACHE_WRITE_TO_LOCAL_DIR_NOT_EXIST_ERROR, "test"))

    err = handleWriteFileError(errors.New("error"), "test")
    assert.EqualError(t, err, util.GetMessageWithTwoParam(util.MSG_CACHE_WRITE_TO_LOCAL_ERROR, "test", "error"))
}

func TestSetParamValueType(t *testing.T) {
    paramValue := &meta.UserParamValue{}
    setParamValueType(paramValue, true, false)
    assert.Equal(t, meta.SystemTypeParam, paramValue.ParamType)

    setParamValueType(paramValue, false, true)
    assert.Equal(t, meta.SysAndApiTypeParam, paramValue.ParamType)

    setParamValueType(paramValue, false, false)
    assert.Equal(t, meta.ApiTypeParam, paramValue.ParamType)
}
