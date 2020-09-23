package cli

import (
    "github.com/stretchr/testify/assert"
    "hwcloudcli/config"
    "hwcloudcli/meta"
    "sort"
    "strings"
    "testing"
)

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
        "--cli-access-key=TESTACCESSKEYIDNUM01",
        "--cli-secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
    }

    inputParams := getCommandParams(serviceCmd)
    command, err := constructCommand(serviceCmd)
    assert.Nil(t, err)

    ctx, err := NewCLIContext(&command, inputParams)
    assert.Nil(t, err)

    bodyParam := []string{
        "--identity.methods.1=password",
        "--identity.amber_array_info.async_invoke_request.test01=test01value",
        "--identity.amber_array_info.nics.1.subnet_id=157ee789-03ea-45b1-a698-76c92660dd83",
    }

    sort.Strings(bodyParam)
    assert.Equal(t, bodyParam, ctx.bodyParams)

    pathParam := []string{"--project_id=2b31ed520xxxxxxebedb6e57xxxxxxxx"}
    assert.Equal(t, pathParam, ctx.pathParams)

    optionParam := []string{"--cli-region=br-iaas-odin1"}
    assert.Equal(t, optionParam, ctx.options)

    authParam := []string{"--cli-access-key=TESTACCESSKEYIDNUM01", "--cli-secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"}
    assert.Equal(t, authParam, ctx.authParams)
    assert.True(t, ctx.useAnonymousProfile([]string{"cli-access-key", "cli-secret-key"}))

}

func TestGetRegion(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "HWCloudCliTest",
        "CreateDCSInstance/v1",
        "--cli-region=br-iaas-odin1",
    }

    inputParams := getCommandParams(serviceCmd)
    command, err := constructCommand(serviceCmd)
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

    ctx.profile.Region = config.NullString
    ctx.options = []string{}
    _, err = ctx.getRegion()
    assert.NotNil(t, err)

    if !strings.EqualFold(meta.EnvType, "beta") {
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

func TestSetProfileFromConfig(t *testing.T) {
    var ctx Context
    err := setProfileFromConfig(&ctx)
    assert.NotNil(t, err)
}

func TestGetValueFromOptions(t *testing.T) {
    options := []string{"--cli-region=xxx", "--output=json"}
    key := "output"
    value := getValueFromOptions(key, options)
    assert.Equal(t, config.JsonFormat, value)
}

func TestUseAnonymousParamCheck(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "HWCloudCliTest",
        "CreateDCSInstance/v1",
        "--project_id=06057688bxxxxxxxxxxfc01fb35c740d",
        "--mountain=HuaShan",
        "--cli-region=br-iaas-odin1",
        "--marker=dea077a2-2454-4830-96b8-4bcf29bbc04f",
        "--capacity=1",
        "--cli-access-key=TESTACCESSKEYIDNUM01",
        "--cli-secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
    }

    inputParams := getCommandParams(serviceCmd)
    command, err := constructCommand(serviceCmd)
    assert.Nil(t, err)
    ctx, err := NewCLIContext(&command, inputParams)
    assert.Nil(t, err)
    checked := ctx.useAnonymousParamCheck(UserAuthentication)
    assert.Equal(t, 3, len(checked))
    checked = ctx.useAnonymousParamCheck(AkSkAuthentication)
    assert.Equal(t, 0, len(checked))
}

func TestAddDomainIdHeader(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "HWCloudCliTest",
        "CreateDCSInstance/v1",
        "--project_id=06057688bxxxxxxxxxxfc01fb35c740d",
        "--mountain=HuaShan",
        "--cli-region=br-iaas-odin1",
        "--marker=dea077a2-2454-4830-96b8-4bcf29bbc04f",
        "--capacity=1",
        "--cli-access-key=TESTACCESSKEYIDNUM01",
        "--cli-secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
        "--cli-domain-id=TESTdomainId",
    }
    inputParams := getCommandParams(serviceCmd)
    command, err := constructCommand(serviceCmd)
    assert.Nil(t, err)
    ctx, err := NewCLIContext(&command, inputParams)
    assert.Nil(t, err)
    cliRequest, _ := ctx.constructCLIRequest()
    err = ctx.addDomainIdHeader(&cliRequest, meta.AkSk, true)
    assert.Equal(t, 1, len(cliRequest.Headers))
    assert.Nil(t, err)
}

func TestBuildJsonInputPath(t *testing.T) {
    ctx := &Context{}
    jsonInputMap := map[string]interface{}{paramPositionPath: map[string]interface{}{userProjectId: "test123",},}
    ctx.jsonInput = jsonInputMap
    templateCtx := make(map[string]string, 10)
    path := ctx.buildJsonInputPath(templateCtx)
    assert.Equal(t, "test123", path)
    assert.Equal(t, "test123", templateCtx[userProjectId])
    jsonInputMap = map[string]interface{}{paramPositionPath: map[string]interface{}{config.SystemProjectId: "test123",},}
    ctx.jsonInput = jsonInputMap
    templateCtx = make(map[string]string, 10)
    path = ctx.buildJsonInputPath(templateCtx)
    assert.Equal(t, "test123", path)
    assert.Equal(t, "test123", templateCtx[userProjectId])
}

func TestUseAnonymousProfile(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "HWCloudCliTest",
        "CreateDCSInstance/v1",
        "--project_id=06057688bxxxxxxxxxxfc01fb35c740d",
        "--mountain=HuaShan",
        "--cli-region=br-iaas-odin1",
        "--marker=dea077a2-2454-4830-96b8-4bcf29bbc04f",
        "--capacity=1",
        "--cli-access-key=TESTACCESSKEYIDNUM01",
        "--cli-secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01",
    }

    inputParams := getCommandParams(serviceCmd)
    command, err := constructCommand(serviceCmd)
    assert.Nil(t, err)

    ctx, err := NewCLIContext(&command, inputParams)
    assert.Nil(t, err)
    authParam := []string{"--cli-access-key=TESTACCESSKEYIDNUM01", "--cli-secret-key=TESTsecretKEYIDNUM01TESTsecretKEYIDNUM01"}
    assert.Equal(t, authParam, ctx.authParams)
    assert.True(t, ctx.useAnonymousProfile([]string{"cli-access-key", "cli-secret-key"}))
}

func TestGetApiRegionList(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    operations, _, err := getServiceOperations("HWCloudCliTest")
    assert.Nil(t, err)
    contain, err := GetApiRegionList("HWCloudCliTest", "ImportApiIntoApiGroup/v1", operations.IsMultiple)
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
    apiDef, err := GetApiRegionList("HWCloudCliTest", serviceApi, operations.IsMultiple)
    assert.NotNil(t, apiDef)
    assert.Nil(t, err)

    helpCmd := []string{hCloud, "HWCloudCliTest", serviceApi, paramHelp}
    processServiceCommand(helpCmd)
}

func TestHasDuplicateReservedParam(t *testing.T) {
    var param []string
    err := hasDuplicateReservedParam(param)
    assert.Nil(t, err)
    param2 := append(param, "--aa=bb", "--aa=bb")
    err = hasDuplicateReservedParam(param, param2)
    assert.NotNil(t, err)
    param = append(param, "--aa=bb", "--aa=bb")
    err = hasDuplicateReservedParam(param)
    assert.NotNil(t, err)
}

func TestIsReservedParam(t *testing.T) {
    reservedParam, authParam := isReservedParam("aa")
    assert.False(t, reservedParam)
    assert.False(t, authParam)
    reservedParam, authParam = isReservedParam("cli-username")
    assert.True(t, reservedParam)
    assert.True(t, authParam)
    reservedParam, authParam = isReservedParam("cli-mode")
    assert.True(t, reservedParam)
    assert.False(t, authParam)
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
    jsonInputMap := map[string]interface{}{
        string(query): map[string]interface{}{
            "test1": "test",
            "test2": false,
            "test3": 1.5,
            "test4": []interface{}{
                "testAA", true, 2.2,
            },
        },
    }
    ctx.jsonInput = jsonInputMap
    err = ctx.buildQuery(&cliRequest)
    assert.Nil(t, err)
    assert.True(t, len(cliRequest.Query) > 0)
}
