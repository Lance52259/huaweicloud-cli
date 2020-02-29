package cli

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"sort"
	"testing"
)

func TestTransformInputParams(t *testing.T) {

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
		"--mode=AKSK",
		"--project_id=asdf",
	}

	inputParams := getCommandParams(serviceCmd)
	command, err := constructCommand(serviceCmd)
	assert.Nil(t, err)

	ctx := &Context{
		command: &command,
	}
	err = ctx.transformInputParams(inputParams)
	assert.Nil(t, err)

	bodyParam := []string{"--server.availability_zone=br-iaas-odin1a",
		"--server.flavorRef=c3.small.1",
		"--server.imageRef=8e52e33d-1f2f-4d65-XXXX-c42cc420edc1",
		"--server.name=hcloudTest6",
		"--server.vpcid=e142a9da-c2db-4cba-9a15-ab425748c2ff",
		"--server.nics.1.subnet_id=423ef46d-6eac-4cfa-9c78-cea28204a108",
		"--server.root_volume.volumetype=SATA"}

	sort.Strings(bodyParam)
	assert.Equal(t, bodyParam, ctx.bodyParams)

	optionParam := []string{"--mode=AKSK"}
	assert.Equal(t, optionParam, ctx.options)

	pathParam := []string{"--project_id=asdf"}
	assert.Equal(t, pathParam, ctx.pathParams)
}