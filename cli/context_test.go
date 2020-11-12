// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "hwcloudcli/util"
    "net/http"
    "strings"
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

func TestBuildContext(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()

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

    inputParams := getCommandParams(serviceCmd)
    command, region, _, err := constructCommand(serviceCmd, false)
    assert.Nil(t, err)
    ctx, err := NewCLIContext(&command, inputParams, region)
    assert.Nil(t, err)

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

func TestGetRegion(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "HWCloudCliTest",
        "CreateDCSInstance/v1",
        "--region=br-iaas-odin1",
    }

    inputParams := getCommandParams(serviceCmd)
    command, _, _, err := constructCommand(serviceCmd, true)
    assert.Nil(t, err)

    ctx := &Context{
        command: &command,
    }
    err = ctx.transformInputParams(inputParams)
    assert.Nil(t, err)

    ctx.profile = &config.Profile{
        Region: "br-iaas-odin1",
    }

    region, err := ctx.getRegion()
    assert.Nil(t, err)
    assert.Equal(t, "br-iaas-odin1", region)

    ctx.profile.Region = util.NullString
    ctx.options = []string{}
    _, err = ctx.getRegion()
    assert.NotNil(t, err)

    if !strings.EqualFold(meta.EnvType, meta.BetaEnvironment) {
        ctx.command.service = iamServer
        region, err = ctx.getRegion()
        assert.Nil(t, err)
        assert.Equal(t, meta.GlobalRegion, region)

        ctx.command.service = cdnServer
        region, err = ctx.getRegion()
        assert.Nil(t, err)
        assert.Equal(t, meta.GlobalRegion, region)
    }

    ctx.profile.Region = "br-iaas-odin1"
    region, err = ctx.getRegion()
    assert.Nil(t, err)
    assert.Equal(t, "br-iaas-odin1", region)
}

func TestGetValueFromOptions(t *testing.T) {
    options := []string{"--region=xxx", "--output=json"}
    key := "output"
    value := getValueFromOptions(key, options)
    assert.Equal(t, config.JsonFormat, value)
}

func TestUseAnonymousParamCheck(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    inputParams := getCommandParams(commonServiceCmd)
    command, region, _, err := constructCommand(commonServiceCmd, false)
    assert.Nil(t, err)
    ctx, err := NewCLIContext(&command, inputParams, region)
    assert.Nil(t, err)
    checked := ctx.useAnonymousParamCheck()
    assert.Equal(t, 3, len(checked))
}

func TestAddDomainIdHeader(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    serviceCmd := append(commonServiceCmd, "--domain-id=TESTdomainId")
    inputParams := getCommandParams(serviceCmd)
    command, region, _, err := constructCommand(serviceCmd, false)
    assert.Nil(t, err)
    ctx, err := NewCLIContext(&command, inputParams, region)
    assert.Nil(t, err)
    cliRequest, _ := ctx.constructCLIRequest()
    err = ctx.addDomainIdHeader(&cliRequest, meta.AkSk, true)
    assert.Equal(t, 1, len(cliRequest.Headers))
    assert.Nil(t, err)
}

func TestBuildJsonInputPath(t *testing.T) {
    ctx := &Context{jsonInput: &JsonInputMap{Path: map[string]string{userProjectId: "test123"}}}
    templateCtx := make(map[string]string, 10)
    path := ctx.buildJsonInputPath(templateCtx)
    assert.Equal(t, "test123", path)
    assert.Equal(t, "test123", templateCtx[userProjectId])
    ctx.jsonInput = &JsonInputMap{Path: map[string]string{config.SystemProjectId: "test123"}}
    templateCtx = make(map[string]string, 10)
    path = ctx.buildJsonInputPath(templateCtx)
    assert.Equal(t, "test123", path)
    assert.Equal(t, "test123", templateCtx[userProjectId])
}

func TestUseAnonymousProfile(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    inputParams := getCommandParams(commonServiceCmd)
    command, region, _, err := constructCommand(commonServiceCmd, false)
    assert.Nil(t, err)
    ctx, err := NewCLIContext(&command, inputParams, region)
    assert.Nil(t, err)
    authParam := []string{"--access-key=TESTACCESSKEYIDNUM01", "--project_id=06057688bxxxxxxxxxxfc01fb35c740d", "--secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"}
    assert.ElementsMatch(t, authParam, ctx.authParams)
    assert.True(t, ctx.useAnonymousProfile([]string{"access-key", "secret-key"}))
}

func TestGetApiRegionList(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    operations, _, err := getServiceOperations("HWCloudCliTest")
    assert.Nil(t, err)
    contain, _, err := GetApiRegionList("HWCloudCliTest", "ImportApiIntoApiGroup/v1", operations.IsMultiple)
    assert.Nil(t, err)
    assert.NotNil(t, contain)
}

func TestGetApiRegionListFromRemote(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()

    operations, _, err := getServiceOperations("HWCloudCliTest")
    assert.NotNil(t, operations)
    assert.Nil(t, err)
    var serviceApi string
    for apiName, version := range operations.ApiList {
        if len(version) == 0 {
            serviceApi = apiName
        } else {
            serviceApi = apiName + refSeparator + version[0]
        }
        break
    }
    apiDef, _, err := GetApiRegionList("HWCloudCliTest", serviceApi, operations.IsMultiple)
    assert.NotNil(t, apiDef)
    assert.Nil(t, err)

    helpCmd := []string{hCloud, "HWCloudCliTest", serviceApi, paramHelp}
    processServiceCommand(helpCmd)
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

func TestGetAnonymousAKSK(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    inputParams := getCommandParams(commonServiceCmd)
    command, region, _, err := constructCommand(commonServiceCmd, false)
    assert.Nil(t, err)
    ctx, err := NewCLIContext(&command, inputParams, region)
    assert.Nil(t, err)
    accessKey, secretKey, domainId := ctx.getAnonymousAKSK()
    assert.True(t, len(accessKey) > 0)
    assert.True(t, len(secretKey) > 0)
    assert.True(t, len(domainId) == 0)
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
    buildRequestWhenDryRun(request, preRequest, config.ApiExplorerDomain)
    assert.True(t, true)
}
