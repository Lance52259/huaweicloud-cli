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
        "ecs",
        "CreateServers",
        "--server.availability_zone=br-iaas-odin1a",
        "--server.flavorRef=c3.small.1",
        "--server.imageRef=8e52e33d-1f2f-4d65-XXXX-c42cc420edc1",
        "--server.name=hcloudTest6",
        "--server.vpcid=e142a9da-c2db-4cba-9a15-ab425748c2ff",
        "--server.nics.1.subnet_id=423ef46d-6eac-4cfa-9c78-cea28204a108",
        "--server.root_volume.volumetype=SATA",
        "--debug",
        "--region=br-iaas-odin1",
        "--project_id=asdf",
        "--access-key=123",
        "--secret-key=456",
    }

    inputParams := getCommandParams(serviceCmd)
    command, err := constructCommand(serviceCmd)
    assert.Nil(t, err)

    ctx, err := NewCLIContext(&command, inputParams)
    assert.Nil(t, err)

    bodyParam := []string{
        "--server.availability_zone=br-iaas-odin1a",
        "--server.flavorRef=c3.small.1",
        "--server.imageRef=8e52e33d-1f2f-4d65-XXXX-c42cc420edc1",
        "--server.name=hcloudTest6",
        "--server.vpcid=e142a9da-c2db-4cba-9a15-ab425748c2ff",
        "--server.nics.1.subnet_id=423ef46d-6eac-4cfa-9c78-cea28204a108",
        "--server.root_volume.volumetype=SATA"}

    sort.Strings(bodyParam)
    assert.Equal(t, bodyParam, ctx.bodyParams)

    optionParam := []string{"--region=br-iaas-odin1"}
    assert.Equal(t, optionParam, ctx.options)

    pathParam := []string{"--project_id=asdf"}
    assert.Equal(t, pathParam, ctx.pathParams)

    authParam := []string{"--access-key=123", "--secret-key=456"}
    assert.Equal(t, authParam, ctx.authParams)
    assert.Equal(t, true, ctx.useAnonymousProfile([]string{"access-key", "secret-key"}))

}

func TestGetRegion(t *testing.T) {

    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "ecs",
        "NovaListAvailabilityZones",
        "--region=br-iaas-odin1",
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

    ctx.profile.Region = ""
    ctx.options = []string{}
    _, err = ctx.getRegion()
    assert.NotNil(t, err)

    if !strings.EqualFold(meta.EnvType, "beta") {
        ctx.command.service = "iam"
        region, err = ctx.getRegion()
        assert.Nil(t, err)
        assert.Equal(t, meta.GlobalRegion, region)

        ctx.command.service = "cdn"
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
    options := []string{"--region=xxx", "--output=json"}
    key := "output"
    value := getValueFromOptions(key, options)
    assert.Equal(t, "json", value)
}

func TestGetEndpoint(t *testing.T) {
    InnerRequestFlag = true
    meta.SetDefaultPath()
    meta.SetMetaExpireTime()
    service := "ecs"
    region := "cn-north-1"
    _, err := GetEndPoint(service, region, "")
    assert.Nil(t, err)
}

func TestGetRemoteEndpoint(t *testing.T) {
    InnerRequestFlag = true
    endpointInfo, err := getRemoteEndpoint("ECS")
    assert.Nil(t, err)
    assert.Equal(t, "ECS", endpointInfo.Service)
    assert.Equal(t, "br-iaas-odin1", endpointInfo.GroupInfo[0].Region)

}

func TestGetServiceEndpoint(t *testing.T) {
    InnerRequestFlag = true
    endpointInfo, err := GetServiceEndpoint("ECS")
    assert.Nil(t, err)
    assert.Equal(t, "ECS", endpointInfo.Service)
    assert.Equal(t, "br-iaas-odin1", endpointInfo.GroupInfo[0].Region)
}

func TestUseAnonymousParamCheck(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "ecs",
        "CreateServers",
        "--server.availability_zone=br-iaas-odin1a",
        "--server.flavorRef=c3.small.1",
        "--server.imageRef=8e52e33d-1f2f-4d65-XXXX-c42cc420edc1",
        "--server.name=hcloudTest6",
        "--server.vpcid=e142a9da-c2db-4cba-XXXX-ab425748c2ff",
        "--server.nics.1.subnet_id=423ef46d-6eac-4cfa-XXXX-cea28204a108",
        "--server.root_volume.volumetype=SATA",
        "--debug",
        "--region=br-iaas-odin1",
        "--project_id=123456",
        "--access-key=abc",
        "--secret-key=456",
    }

    inputParams := getCommandParams(serviceCmd)
    command, err := constructCommand(serviceCmd)
    assert.Nil(t, err)
    ctx, err := NewCLIContext(&command, inputParams)
    assert.Nil(t, err)
    checked := ctx.useAnonymousParamCheck(UserAuthentication)
    assert.Equal(t, 3, len(checked))
    checked = ctx.useAnonymousParamCheck(AkskAuthentication)
    assert.Equal(t, 0, len(checked))
}

func TestAddDomainIdHeader(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "ecs",
        "CreateServers",
        "--server.availability_zone=br-iaas-odin1a",
        "--server.flavorRef=c3.small.1",
        "--server.imageRef=8e52e33d-1f2f-4d65-XXXX-c42cc420edc1",
        "--server.name=hcloudTest6",
        "--server.vpcid=e142a9da-c2db-4cba-XXXX-ab425748c2ff",
        "--debug",
        "--region=br-iaas-odin1",
        "--project_id=123456",
        "--access-key=abc",
        "--secret-key=456",
        "--domain-id=38735671c27648dXXXXca6cbc7e81228",
    }
    inputParams := getCommandParams(serviceCmd)
    command, err := constructCommand(serviceCmd)
    assert.Nil(t, err)
    ctx, err := NewCLIContext(&command, inputParams)
    assert.Nil(t, err)
    cliRequest, _ := ctx.constructCLIRequest()
    err = ctx.addDomainIdHeader(&cliRequest, meta.AKSK, true)
    assert.Equal(t, 1, len(cliRequest.Headers))
    assert.Nil(t, err)
}

func TestBuildJsonInputPath(t *testing.T) {
    ctx := &Context{}
    jsonInputMap := map[string]interface{}{"path": map[string]interface{}{"project_id": "test123",},}
    ctx.jsonInput = jsonInputMap
    project := ""
    templateCtx := make(map[string]string, 10)
    path := ctx.buildJsonInputPath(project, templateCtx)
    assert.Equal(t, "test123", path)
    assert.Equal(t, "test123", templateCtx["project_id"])
    jsonInputMap = map[string]interface{}{"path": map[string]interface{}{"project-id": "test123",},}
    ctx.jsonInput = jsonInputMap
    project = ""
    templateCtx = make(map[string]string, 10)
    path = ctx.buildJsonInputPath(project, templateCtx)
    assert.Equal(t, "test123", path)
    assert.Equal(t, "test123", templateCtx["project_id"])
}

func TestUseAnonymousProfile(t *testing.T) {
    SetInnerRequestFlag()
    meta.SetDefaultPath()
    serviceCmd := []string{
        "hcloud",
        "ecs",
        "CreateServers",
        "--region=br-iaas-odin1",
        "--access-key=123",
        "--secret-key=456",
    }

    inputParams := getCommandParams(serviceCmd)
    command, err := constructCommand(serviceCmd)
    assert.Nil(t, err)

    ctx, err := NewCLIContext(&command, inputParams)
    assert.Nil(t, err)
    authParam := []string{"--access-key=123", "--secret-key=456"}
    assert.Equal(t, authParam, ctx.authParams)
    assert.Equal(t, true, ctx.useAnonymousProfile([]string{"access-key", "secret-key"}))
}
