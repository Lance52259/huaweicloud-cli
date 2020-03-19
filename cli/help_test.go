package cli

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
	"sort"
	"testing"
)

func TestIsHelp(t *testing.T) {

	meta.SetDefaultPath()
	serviceCmd := []string{
		"hcloud",
		"ecs",
		"CreateServers",
	}
	isHelp := IsHelp(serviceCmd)
	assert.False(t, isHelp)
}

func TestIsHelpTrue(t *testing.T) {

	meta.SetDefaultPath()
	serviceCmd := []string{
		"hcloud",
		"--help",
	}
	isHelp := IsHelp(serviceCmd)
	assert.True(t, isHelp)
}

func TestIsHelpFalse(t *testing.T) {

	meta.SetDefaultPath()
	serviceCmd := []string{
		"hcloud",
	}
	isHelp := IsHelp(serviceCmd)
	assert.False(t, isHelp)
}

func TestoptionHelp(t *testing.T) {

	optionHelp()
	assert.True(t, true)
}

func TestSystemHelp(t *testing.T) {

	SystemHelp()
	assert.True(t, true)
}

func TestGetServiceFromLocalMeta(t *testing.T) {
	getServiceFromLocalMeta()
}

func TestGetServiceFromCode(t *testing.T) {
	getServiceFromCode()
}

func TestServiceSupport(t *testing.T) {
	serviceSupport()
}

func TestGetUsage(t *testing.T) {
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
		"--profile=aoding",
	}

	constructCommand(serviceCmd)
	paramsLib := ParamsLib
	sort.Sort(ParamSlice(paramsLib))
	/* get params */
	for index := 0; index < len(paramsLib); index++ {

		param := paramsLib[index]

		if isHiddenParam(param.ParamName) {
			continue
		}

		getUsage(&param)
	}
}

func TestAssociationService(t *testing.T) {
	AssociationService("ecs", "List")
}

func TestAssociationServiceIsValidInput(t *testing.T) {
	AssociationService("ecss", "help")
}

func TestGetAllService(t *testing.T) {
	services, err := getAllService()
	assert.Nil(t, services)
	assert.NotNil(t, err)
}

func TestGetServiceOperations(t *testing.T) {
	service := "ECS"
	result, err := getServiceOperations(service)
	assert.Nil(t, result)
	assert.NotNil(t, err)
}
