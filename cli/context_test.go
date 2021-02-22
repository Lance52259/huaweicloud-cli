// Copyright (c) Huawei Technologies Co., Ltd. 2020-2021. All rights reserved.
package cli

import (
    "bytes"
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net/http"
    "testing"
)

var commonServiceCmd = []string{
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

func TestNewCLIContext(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()

    serviceCmd := []string{
        "hcloud",
        "HWCloudCliTest",
        "CreateAmberServers",
        "--cli-region=br-iaas-odin1",
        "--project_id=2b31ed520xxxxxxebedb6e57xxxxxxxx",
        "--identity.methods.1=password",
        "--identity.amber_array_info.async_invoke_request.test01=test01value",
        "--identity.amber_array_info.nics.1.subnet_id=157ee789-03ea-45b1-a698-76c92660dd83",
        "--access-key=TESTACCESSKEYIDNUM01",
        "--secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
    }
    command := &Command{service: "HWCloudCliTest", operation: "CreateAmberServers", isMultiple: false}
    region, _, err := constructCommand(serviceCmd, command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    ctx, err := NewCLIContext(command, serviceCmd, region)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    bodyParam := []string{
        "--identity.methods.1=password",
        "--identity.amber_array_info.async_invoke_request.test01=test01value",
        "--identity.amber_array_info.nics.1.subnet_id=157ee789-03ea-45b1-a698-76c92660dd83",
    }

    assert.ElementsMatch(t, bodyParam, ctx.bodyParams)

    pathParam := []string{"--project_id=2b31ed520xxxxxxebedb6e57xxxxxxxx"}
    assert.Equal(t, pathParam, ctx.pathParams)

    optionParam := []string{"--cli-region=br-iaas-odin1"}
    assert.Equal(t, optionParam, ctx.options)

    authParam := []string{"--access-key=TESTACCESSKEYIDNUM01", "--secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01", "--project_id=2b31ed520xxxxxxebedb6e57xxxxxxxx"}
    assert.ElementsMatch(t, authParam, ctx.authParams)
    assert.True(t, ctx.useAnonymousProfile([]string{"access-key", "secret-key"}))

}

func TestPutParamToCtxByPosition(t *testing.T) {
    ctx := &Context{}
    err := ctx.putParamToCtxByPosition(false, option, config.UserName, "--username=bb")
    assert.Nil(t, err)
    assert.True(t, len(ctx.inputParams) == len(ctx.authParams))
    err = ctx.putParamToCtxByPosition(false, option, userProjectId, "--project_id=cc")
    assert.Nil(t, err)
    assert.True(t, len(ctx.authParams) == 2)
    err = ctx.putParamToCtxByPosition(true, body, config.Mode, "--mode=AKSK")
    assert.Nil(t, err)
    assert.True(t, len(ctx.options) == 1)
    err = ctx.putParamToCtxByPosition(true, "aaa", "test", "--test=AKSK")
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

func TestUseAnonymousProfile(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance/v1", isMultiple: false}
    region, _, err := constructCommand(commonServiceCmd, command)
    assert.Nil(t, err)
    ctx, err := NewCLIContext(command, commonServiceCmd, region)
    assert.Nil(t, err)
    authParam := []string{"--access-key=TESTACCESSKEYIDNUM01", "--project_id=06057688bxxxxxxxxxxfc01fb35c740d", "--secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"}
    assert.ElementsMatch(t, authParam, ctx.authParams)
    assert.True(t, ctx.useAnonymousProfile([]string{"access-key", "secret-key"}))
}

func TestUseAnonymousParamCheck(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance/v1", isMultiple: false}
    region, _, err := constructCommand(commonServiceCmd, command)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    ctx, err := NewCLIContext(command, commonServiceCmd, region)
    assert.Nil(t, err)
    if err != nil {
        return
    }
    checked := ctx.useAnonymousParamCheck()
    assert.Equal(t, 3, len(checked))
}

func TestGetInputJsonFile(t *testing.T) {
    ctx := &Context{options: []string{}}
    err := ctx.getInputJsonFile()
    assert.Nil(t, err)
    ctx.options = append(ctx.options, "--cli-jsonInput=aa.bb")
    err = ctx.getInputJsonFile()
    assert.NotNil(t, err)
}

func TestGetAnonymousAKSK(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance/v1", isMultiple: false}
    region, _, err := constructCommand(commonServiceCmd, command)
    assert.Nil(t, err)
    ctx, err := NewCLIContext(command, commonServiceCmd, region)
    assert.Nil(t, err)
    accessKey, secretKey := ctx.getAnonymousAKSK()
    assert.True(t, len(accessKey) > 0)
    assert.True(t, len(secretKey) > 0)
}

func TestGetInputProjectId(t *testing.T) {
    command := Command{hasProjectIdParam: true}
    ctx := &Context{command: &command, authParams: []string{"--project-id=xxx"}}
    key, value := ctx.getInputProjectId()
    assert.Equal(t, "xxx", value)
    assert.Equal(t, "project-id", key)

    ctx.authParams = []string{"--domain-id=xxx"}
    key, value = ctx.getInputProjectId()
    assert.Equal(t, util.NullString, value)
    assert.Equal(t, util.NullString, key)

    ctx.authParams = []string{"--cli-project-id=test01", "--project-id=test02"}
    key, value = ctx.getInputProjectId()
    assert.Equal(t, "test01", value)
    assert.Equal(t, "cli-project-id", key)

    ctx.authParams = []string{"--project_id=test01", "--cli-project-id=test02"}
    key, value = ctx.getInputProjectId()
    assert.Equal(t, "test01", value)
    assert.Equal(t, "project_id", key)

    ctx.authParams = []string{"--project_id=test01", "--cli-project-id=test02", "--project-id=test03"}
    key, value = ctx.getInputProjectId()
    assert.Equal(t, "test01", value)
    assert.Equal(t, "project_id", key)

    pathJsonInput := map[string]string{"project-id": "test04"}
    jsonInput := &JsonInputMap{Path: pathJsonInput}
    ctx.jsonInput = jsonInput
    key, value = ctx.getInputProjectId()
    assert.Equal(t, "test04", value)
    assert.Equal(t, "project-id", key)

    pathJsonInput["project_id"] = "test05"
    ctx.jsonInput.Path = pathJsonInput
    key, value = ctx.getInputProjectId()
    assert.Equal(t, "test05", value)
    assert.Equal(t, "project_id", key)
}

func TestGetJsonInputProjectId(t *testing.T) {
    pathJsonInput := map[string]string{"project-id": "test01"}
    ctx := &Context{}
    key, value := ctx.getJsonInputProjectId()
    assert.Equal(t, util.NullString, key)
    assert.Equal(t, util.NullString, value)
    ctx.jsonInput = &JsonInputMap{Path: pathJsonInput}
    key, value = ctx.getJsonInputProjectId()
    assert.Equal(t, "project-id", key)
    assert.Equal(t, "test01", value)
    pathJsonInput["project_id"] = "test02"
    ctx.jsonInput.Path = pathJsonInput
    key, value = ctx.getJsonInputProjectId()
    assert.Equal(t, "project_id", key)
    assert.Equal(t, "test02", value)
}

func TestGetInputDomainId(t *testing.T) {
    command := Command{hasProjectIdParam: true}
    ctx := &Context{command: &command, authParams: []string{"--domain-id=xxx"}}
    value, key := ctx.getInputDomainId()
    assert.Equal(t, "xxx", value)
    assert.Equal(t, "domain-id", key)

    ctx.authParams = []string{"--project-id=xxx"}
    value, key = ctx.getInputDomainId()
    assert.Equal(t, util.NullString, value)
    assert.Equal(t, util.NullString, key)

    ctx.authParams = []string{"--domain-id=test02", "--cli-domain-id=test01"}
    value, key = ctx.getInputDomainId()
    assert.Equal(t, "test01", value)
    assert.Equal(t, "cli-domain-id", key)
}

func TestGetJsonInputDomainId(t *testing.T) {
    command := Command{hasProjectIdParam: true}
    ctx := &Context{command: &command}
    pathJsonInput := map[string]string{"domain-id": "test04"}
    jsonInput := &JsonInputMap{Path: pathJsonInput}
    ctx.jsonInput = jsonInput
    value, key := ctx.getInputDomainId()
    assert.Equal(t, "test04", value)
    assert.Equal(t, "domain-id", key)

    pathJsonInput["cli-domain-id"] = "test05"
    ctx.jsonInput.Path = pathJsonInput
    value, key = ctx.getInputDomainId()
    assert.Equal(t, "test04", value)
    assert.Equal(t, "domain-id", key)
}

func TestAssignmentToPath(t *testing.T) {
    srcTemplate := "/v3/projects/{{project_id}}/{{domain_id}}"
    ctx := make(map[string]string, 2)
    ctx["project_id"] = "project"
    dstSrc := assignmentToPath(srcTemplate, ctx)
    assert.Equal(t, "/v3/projects/project/{{domain_id}}", dstSrc)
    ctx["domain_id"] = "domain"
    dstSrc = assignmentToPath(srcTemplate, ctx)
    assert.Equal(t, "/v3/projects/project/domain", dstSrc)
    srcTemplate = "/v3/projects/{{project_id}}/{{domain_id}}/{{project_id}}"
    dstSrc = assignmentToPath(srcTemplate, ctx)
    assert.Equal(t, "/v3/projects/project/domain/project", dstSrc)
}

func TestIsPathValid(t *testing.T) {
    path := "/v3/projects/{{project_id}}/{{domain_id}}"
    err := isPathValid(path)
    assert.NotNil(t, err)
    if err != nil {
        assert.Equal(t, util.GetMessageWithOneParam(util.MSG_PARAM_REQUIRED_MISSING_ERROR, "project_id"), err.Error())
    }
    path = "/v3/projects/{{project_id"
    err = isPathValid(path)
    assert.NotNil(t, err)
    if err != nil {
        assert.Equal(t, util.GetMessageWithOneParam(util.MSG_PARSE_PATH_FAILED_ERROR, path), err.Error())
    }
    path = "/v3/projects/{project_id}"
    err = isPathValid(path)
    assert.NotNil(t, err)
    if err != nil {
        assert.Equal(t, util.GetMessageWithOneParam(util.MSG_PARSE_PATH_FAILED_ERROR, path), err.Error())
    }
    path = "/v3/projects/project/domain"
    err = isPathValid(path)
    assert.Nil(t, err)
}

func TestAddQueryParameters(t *testing.T) {
    values := []interface{}{"test1", 66.6, false}
    queryStr, err := addQueryParameters("test1", values)
    assert.Nil(t, err)
    assert.Equal(t, "&test1=test1&test1=66.6&test1=false", queryStr)
    values = []interface{}{22}
    _, err = addQueryParameters("test1", values)
    assert.NotNil(t, err)
}

func TestBuildQuery(t *testing.T) {
    ctx := &Context{
        queryParams: []string{
            "--test1=test11",
            "--test2=test22",
        },
    }
    cliRequest := meta.CLIRequest{
        Query: "query",
    }
    err := ctx.buildQuery(&cliRequest)
    assert.Nil(t, err)
    assert.True(t, len(cliRequest.Query) > 0)
    ctx.jsonInput = &JsonInputMap{
        Query: map[string]interface{}{
            "test1": "test",
            "test2": false,
            "test3": 1.5,
            "test4": []interface{}{
                "testAA", true, 2.2,
            },
        },
    }
    err = ctx.buildQuery(&cliRequest)
    assert.Nil(t, err)
    assert.True(t, len(cliRequest.Query) > 0)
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
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    serviceCmd := append(commonServiceCmd, "--domain-id=38xxxxxxxxxxxxxxxxxxxxxxxxxxxx28")
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance/v1", isMultiple: false}
    region, _, err := constructCommand(serviceCmd, command)
    assert.Nil(t, err)
    ctx, err := NewCLIContext(command, serviceCmd, region)
    assert.Nil(t, err)
    cliRequest, _ := ctx.constructCLIRequest()
    config.IsGlobalService = true
    err = ctx.addDomainIdHeader(&cliRequest)
    assert.Equal(t, 1, len(cliRequest.Headers))
    assert.Nil(t, err)
    config.IsGlobalService = false
}

func TestAddProjectIdHeader(t *testing.T) {
    SetInnerRequestFlag()
    _ = meta.SetDefaultPath()
    command := &Command{service: "HWCloudCliTest", operation: "CreateDCSInstance/v1", isMultiple: false}
    region, _, err := constructCommand(commonServiceCmd, command)
    assert.Nil(t, err)
    ctx, err := NewCLIContext(command, commonServiceCmd, region)
    assert.Nil(t, err)
    config.IsGlobalService = true
    cliRequest, _ := ctx.constructCLIRequest()
    config.IsGlobalService = false
    ctx.command.hasProjectIdParam = true
    err = ctx.profile.SetProjectId(config.SystemProjectId, "38xxxxxxxxxxxxxxxxxxxxxxxxxxxx28")
    assert.Nil(t, err)
    ctx.addProjectIdHeader(&cliRequest)
    assert.Equal(t, 1, len(cliRequest.Headers))
    assert.Nil(t, err)
}

func TestTransformParam(t *testing.T) {
    paramKey := "cli-username"
    paramValue := "xxxx"
    ctx := &Context{}
    err := ctx.transformParam(paramKey, paramValue, true, false)
    assert.Nil(t, err)
    expectParam := util.ParamPrefix + paramKey + util.EqualSign + paramValue
    assert.True(t, len(ctx.authParams) == 1)
    assert.Equal(t, expectParam, ctx.authParams[0])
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

func TestGetRegionAndProfileValue(t *testing.T) {
    paramSlice := []string{"--cli-region=aa", "--region=aa", "--bb=aa"}
    regionAndProfileValue, regionIndex := getRegionAndProfileValue(paramSlice)
    assert.True(t, regionIndex == config.CliRegionMark)
    assert.True(t, len(regionAndProfileValue[0]) > 0)
    paramSlice = []string{"--region=aa", "--cli-profile=aa", "--profile=aa", "--bb=aa"}
    regionAndProfileValue, regionIndex = getRegionAndProfileValue(paramSlice)
    assert.True(t, regionIndex == 0)
    assert.True(t, len(regionAndProfileValue[1]) > 0)
    assert.True(t, len(regionAndProfileValue[2]) > 0)
    paramSlice = []string{"--cli-profile=aa", "--profile=aaa"}
    regionAndProfileValue, regionIndex = getRegionAndProfileValue(paramSlice)
    assert.True(t, regionIndex == config.IndexInitValue)
    assert.Equal(t, "aa", regionAndProfileValue[2])
    assert.Equal(t, "aaa", regionAndProfileValue[3])
    paramSlice = []string{"--cli-region=aa"}
    regionAndProfileValue, regionIndex = getRegionAndProfileValue(paramSlice)
    assert.True(t, regionIndex == config.CliRegionMark)
    assert.Equal(t, "aa", regionAndProfileValue[0])
}

func TestIsSpecialServiceApi(t *testing.T) {
    isSpecialServerApi, isCustomizeBodyApi := isSpecialServiceApi("RDS", "CreateInstance/v3")
    assert.True(t, isSpecialServerApi)
    assert.False(t, isCustomizeBodyApi)
    isSpecialServerApi, isCustomizeBodyApi = isSpecialServiceApi("Meeting", "ShowMeetingFileList/v1")
    assert.True(t, isSpecialServerApi)
    assert.True(t, isCustomizeBodyApi)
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

func TestBuildRequestWhenDryRun(t *testing.T) {
    headerMap := map[string][]string{
        "key1":            {"value1a", "value1b"},
        "key2":            {"value2"},
        config.XAuthToken: {"value3"},
    }
    request := &http.Request{Header: headerMap, Method: postMethod}
    preRequest := &meta.CLIRequest{Body: `{
        "az_codes": [
            "cn-north-7a"
    ],
        "capacity": 0.125,
        "engine": "Redis",
        "engine_version": "4.0",
        "name": "abc-008",
        "no_password_access": true,
        "security_group_id": "security_group_id"
    }`}
    write := new(bytes.Buffer)
    buildRequestWhenDryRun(request, preRequest, config.ApiExplorerDomain, write)

    assert.Contains(t, write.String(), "POST https://self.wlcb1api.inhuawei.com/APIExplorerServer")
    assert.Contains(t, write.String(), "key1: value1a;value1b")
    assert.Contains(t, write.String(), "X-Auth-Token: ****")
    assert.Contains(t, write.String(), "\"security_group_id\": \"security_group_id\"")
}

func TestParseCliInputParam(t *testing.T) {
    cmd := []string{"hcloud", "configure", "set", "--profile=test", "--mode=token", "--X-Auth-Token=1"}
    targetMap := make(map[string]string)
    targetMap[config.XAuthToken] = "1"
    targetMap[config.Mode] = "token"
    targetMap[config.ProfileField] = "test"

    paramMap := parseInputParamToMap(cmd[3:])
    assert.Equal(t, targetMap, paramMap)

    cmd = []string{"hcloud", "configure", "set", "--cli-mode=token", "--cli-x-auth-token=1"}
    paramMap = parseInputParamToMap(cmd[3:])
    assert.Equal(t, map[string]string{config.ModeWithCli: "token", config.XAuthTokenWithCli: "1"}, paramMap)
}
