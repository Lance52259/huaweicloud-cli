package cli

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/config"
	"hwcloudcli/meta"
	"sort"
	"testing"
)

func TestBuildContext(t *testing.T) {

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
		"--region=cn-north-1",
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

	optionParam := []string{"--region=cn-north-1"}
	assert.Equal(t, optionParam, ctx.options)

	pathParam := []string{"--project_id=asdf"}
	assert.Equal(t, pathParam, ctx.pathParams)

	authParam := []string{"--access-key=123", "--secret-key=456"}
	assert.Equal(t, authParam, ctx.authParams)
	assert.Equal(t, true, ctx.useAnonymousProfile([]string{"access-key", "secret-key"}))

	//cliRequest, err := ctx.constructCLIRequest()
	//assert.Nil(t, err)
	//assert.Equal(t, "ecs.cn-north-1.myhuaweicloud.com", cliRequest.Host)
}

func TestGetRegion(t *testing.T) {

	meta.SetDefaultPath()
	serviceCmd := []string{
		"hcloud",
		"ecs",
		"NovaListAvailabilityZone",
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
		Region: "cn-north-1",
	}

	region, err := ctx.getRegion()
	assert.Nil(t, err)
	assert.Equal(t, "cn-north-1", region)

	ctx.profile.Region = ""
	region, err = ctx.getRegion()
	assert.NotNil(t, err)

	ctx.command.service = "iam"
	region, err = ctx.getRegion()
	assert.Nil(t, err)
	assert.Equal(t, meta.GlobalRegion, region)

	ctx.profile.Region = "cn-north-1"
	region, err = ctx.getRegion()
	assert.Nil(t, err)
	assert.Equal(t, "cn-north-1", region)

	ctx.command.service = "cdn"
	region, err = ctx.getRegion()
	assert.Nil(t, err)
	assert.Equal(t, meta.GlobalRegion, region)
}

func TestGetValueFromOptions(t *testing.T) {
	options := []string{"--region=xxx", "--output=json"}
	key := "output"
	value := getValueFromOptions(key, options)
	assert.Equal(t, "json", value)
}

//func TestGetEndPoint(t *testing.T) {
//
//	meta.SetDefaultPath()
//	var service, region, endpoint string
//
//	service = "iam"
//	region = "cn-south-1"
//	endpoint, _ = GetEndPoint(service, region)
//	assert.Equal(t, endpoint, "iam.cn-south-1.myhuaweicloud.com")
//
//	service = "iam"
//	region = "ap-southeast-1"
//	endpoint, _ = GetEndPoint(service, region)
//	assert.Equal(t, endpoint, "iam.ap-southeast-1.myhwclouds.com")
//
//	service = "iam"
//	region = "Global"
//	endpoint, _ = GetEndPoint(service, region)
//	assert.Equal(t, endpoint, "iam.myhuaweicloud.com")
//
//	service = "cdn"
//	region = "Global"
//	endpoint, _ = GetEndPoint(service, region)
//	assert.Equal(t, endpoint, "cdn.myhuaweicloud.com")
//
//	service = "ecs"
//	region = "ddddd"
//	endpoint, _ = GetEndPoint(service, region)
//	assert.Equal(t, "", endpoint)
//}

func TestTryGetServiceEndpoint(t *testing.T) {

	meta.SetDefaultPath()
	service := "ecs"
	region := "br-iaas-odin1"
	setInnerRequestFlag(region)
	_, _ = tryGetServiceEndpoint(service)

}

func TestSetInnerRequestFlag(t *testing.T) {

	region := "cn-north-1"
	setInnerRequestFlag(region)
	assert.Equal(t, false, InnerRequest)

	region = REGION_ODINL
	setInnerRequestFlag(region)
	assert.Equal(t, true, InnerRequest)
}