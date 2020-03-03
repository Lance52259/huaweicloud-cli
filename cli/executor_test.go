package cli

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"os"
	"testing"
)

func TestPreProcessCommand(t *testing.T) {

	inputCommandStr1 := []string{"hcloud", "--region=XXX", "ecs", "ShowServer", "--server_id=XXXX"}
	preProcessCommand(inputCommandStr1)
	assert.Equal(t, inputCommandStr1, []string{"hcloud", "ecs", "ShowServer", "--region=XXX", "--server_id=XXXX"})

	inputCommandStr2 := []string{"hcloud", "--region=XXX", "--output=XXX", "ecs", "ShowServer", "--server_id=XXXX"}
	preProcessCommand(inputCommandStr2)
	assert.Equal(t, inputCommandStr2, []string{"hcloud", "ecs", "ShowServer", "--region=XXX", "--output=XXX", "--server_id=XXXX"})
}

func TestCheckParamFormat(t *testing.T) {

	var param string
	var result bool
	param = "--region=cn-north-1"
	result = checkParamFormat(param)
	assert.Equal(t, result, true)

	param = "--help"
	result = checkParamFormat(param)
	assert.Equal(t, result, true)

	param = "--region="
	result = checkParamFormat(param)
	assert.Equal(t, result, false)

	param = "--region"
	result = checkParamFormat(param)
	assert.Equal(t, result, false)

	param = "region"
	result = checkParamFormat(param)
	assert.Equal(t, result, false)

	param = "--=cn-north-1"
	result = checkParamFormat(param)
	assert.Equal(t, result, false)

	param = "--  ="
	result = checkParamFormat(param)
	assert.Equal(t, result, false)
}

func TestHasDuplicateParam(t *testing.T) {

	params := []string {"--region=XXX", "--project=XXX"}
	err := hasDuplicateParam(params)
	assert.Nil(t, err)

	params = []string {"--region=region1", "--project=project", "--region=region2"}
	err = hasDuplicateParam(params)
	assert.NotNil(t, err)
}

func TestGetCommandParams(t *testing.T) {

	inputParams := []string{"hcloud", "update"}
	commandParams := getCommandParams(inputParams)
	assert.Equal(t, 0, len(commandParams))

	inputParams = []string{"hcloud", "update", "--help"}
	commandParams = getCommandParams(inputParams)
	assert.Equal(t, []string{ "--help"}, commandParams)

	inputParams = []string{"hcloud", "configure", "set"}
	commandParams = getCommandParams(inputParams)
	assert.Equal(t, 0, len(commandParams))

	inputParams = []string{"hcloud", "configure", "set", "--profile=test", "--output=table"}
	commandParams = getCommandParams(inputParams)
	assert.Equal(t, []string{"--profile=test", "--output=table"}, commandParams)

	inputParams = []string{"hcloud", "ecs", "ListServersDetails", "--page=2", "--profile=test", "--output=table"}
	commandParams = getCommandParams(inputParams)
	assert.Equal(t, []string{"--page=2", "--profile=test", "--output=table"}, commandParams)

	inputParams = []string{"hcloud", "ecs", "NovaListAvailabilityZone"}
	commandParams = getCommandParams(inputParams)
	assert.Equal(t, 0, len(commandParams))
}

func TestCheckServiceCommand(t *testing.T) {

	serviceCmd := []string{"hcloud", "--profile"}
	err := checkServiceCommand(serviceCmd)
	assert.NotNil(t, err)

	serviceCmd = []string{"hcloud", "asdf"}
	err = checkServiceCommand(serviceCmd)
	assert.NotNil(t, err)

	serviceCmd = []string{"hcloud", "ecs"}
	err = checkServiceCommand(serviceCmd)
	assert.NotNil(t, err)

	serviceCmd = []string{"hcloud", "ecs", "--help"}
	err = checkServiceCommand(serviceCmd)
	assert.Nil(t, err)

	serviceCmd = []string{"hcloud", "ecs", "BindServerVirtualIp"}
	err = checkServiceCommand(serviceCmd)
	assert.Nil(t, err)

	serviceCmd = []string{"hcloud", "ecs", "--output=json"}
	err = checkServiceCommand(serviceCmd)
	assert.NotNil(t, err)

}

func TestConstructCommand(t *testing.T) {

	meta.SetDefaultPath()
	serviceCmd := []string{
		"hcloud",
		"ecs",
		"CreateServers",
		"--availability_zone=br-iaas-odin1a",
		"--flavor-ref=c3.small.1",
		"--image-ref=8e52e33d-1f2f-4d65-XXXX-c42cc420edc1",
		"--name=hcloudTest6",
		"--vpc-id=e142a9da-c2db-4cba-9a15-ab425748c2ff",
		"--nics.1.subnet-id=423ef46d-6eac-4cfa-9c78-cea28204a108",
		"--root_volume.volumetype=SATA",
	}

	command, err := constructCommand(serviceCmd)
	assert.Nil(t, err)
	assert.Equal(t, "ecs", command.service)
	assert.Equal(t, "CreateServers", command.operation)
	assert.Equal(t, "ecs" + string(os.PathSeparator) + "CreateServers.yaml", command.defFile)
	assert.Equal(t, SERVICE, command.commandType)
	assert.Equal(t, false, command.isHelp)
}

func TestCheckRequiredParam(t *testing.T) {

	meta.SetDefaultPath()
	serviceCmd := []string{
		"hcloud",
		"ecs",
		"ListServersDetails",
		"--page=2",
		"--limit=5",
	}

	_, err := constructCommand(serviceCmd)
	assert.Nil(t, err)
	inputParams := getCommandParams(serviceCmd)
	err = checkRequiredParam(inputParams)
	assert.Nil(t, err)

	serviceCmd = []string{
		"hcloud",
		"ecs",
		"ListServersDetails",
		"--limit=5",
	}

	_, err = constructCommand(serviceCmd)
	assert.Nil(t, err)
	inputParams = getCommandParams(serviceCmd)
	err = checkRequiredParam(inputParams)
	assert.Equal(t, "require page", err.Error())

	serviceCmd = []string{
		"hcloud",
		"ecs",
		"CreateServers",
		"--availability_zone=br-iaas-odin1a",
		"--flavor-ref=c3.small.1",
		"--image-ref=8e52e33d-1f2f-4d65-XXXX-c42cc420edc1",
		"--name=hcloudTest6",
		"--nics.s1.subnet-id=423ef46d-6eac-4cfa-9c78-cea28204a108",
		"--vpc-id=e142a9da-c2db-4cba-9a15-ab425748c2ff",
		"--root_volume.volumetype=SATA",
	}

	_, err = constructCommand(serviceCmd)
	assert.Nil(t, err)
	inputParams = getCommandParams(serviceCmd)
	err = checkRequiredParam(inputParams)
	assert.Equal(t, "require nics.N.subnet-id", err.Error())
}

func TestReplaceDigits(t *testing.T) {

	srcParam := "server.nics.2.subnet_id"
	dstParam := replaceDigits(srcParam)
	assert.Equal(t, "server.nics.N.subnet_id", dstParam)

	srcParam = "servers.nics.1.grouip.2.id"
	dstParam = replaceDigits(srcParam)
	assert.Equal(t, "servers.nics.N.grouip.N.id", dstParam)

	srcParam = "server.root_volume.extendparam.resourceSpecCode"
	dstParam = replaceDigits(srcParam)
	assert.Equal(t, "server.root_volume.extendparam.resourceSpecCode", dstParam)
}

func TestResumeDigits(t *testing.T) {

	srcParam := "server.root_volume.extendparam.resourceSpecCode"
	dstParam := resumeDigits(srcParam, "server.root_volume.extendparam.resourceSpecCode")
	assert.Equal(t, "server.root_volume.extendparam.resourceSpecCode", dstParam)

	srcParam = "server.rootVolume.extendparam.resourceSpecCode"
	dstParam = resumeDigits(srcParam, "server.root_volume.extendparam.resourceSpecCode")
	assert.Equal(t, "server.root_volume.extendparam.resourceSpecCode", dstParam)

	srcParam = "servers.nics.1.grouip.2.id"
	dstParam = resumeDigits(srcParam, "servers.nics.N.grouip.N.id")
	assert.Equal(t, "servers.nics.1.grouip.2.id", dstParam)

	srcParam = "alias.alias.1.alias.2.alias"
	dstParam = resumeDigits(srcParam, "servers.nics.N.grouip.N.id")
	assert.Equal(t, "servers.nics.1.grouip.2.id", dstParam)

	srcParam = "alias.alias.1.alias"
	dstParam = resumeDigits(srcParam, "servers.nics.N.grouip.N.id")
	assert.Equal(t, "", dstParam)

	srcParam = "alias"
	dstParam = resumeDigits(srcParam, "paramName")
	assert.Equal(t, "paramName", dstParam)
}

func TestAnonymousProfile(t *testing.T) {

	meta.SetDefaultPath()
	serviceCmd := []string{
		"hcloud",
		"ecs",
		"ListServersDetails",
		"--access-key=H9NNF",
		"--secret-key=Mls73",
		"--region=br-iaas-odin1",
		"--project_id=060576828680d5762f20c0134588f135",
		"--page=2",
		"--limit=5",
	}

	command, err := constructCommand(serviceCmd)
	assert.Nil(t, err)

	inputParams := getCommandParams(serviceCmd)
	err = checkRequiredParam(inputParams)
	assert.Nil(t, err)

	ctx, err := NewCLIContext(&command, inputParams)
	assert.Nil(t, err)

	assert.Equal(t, "H9NNF", ctx.profile.GetEncryptAccessKeyId())
	assert.Equal(t, "Mls73", ctx.profile.GetEncryptSecretAccessKey())

	serviceCmd = []string{
		"hcloud",
		"ecs",
		"ListServersDetails",
		"--access-key=H9NNF",
		"--secret-key=Mls73",
		"--region=br-iaas-odin1",
		"--project_id=060576828680d5762f20c0134588f135",
		"--page=2",
		"--limit=5",
		"--profile=aoding",
	}

	command, err = constructCommand(serviceCmd)
	assert.Nil(t, err)

	inputParams = getCommandParams(serviceCmd)
	err = checkRequiredParam(inputParams)
	assert.Nil(t, err)

	ctx, err = NewCLIContext(&command, inputParams)
	assert.NotNil(t, err)

}
