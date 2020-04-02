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

func TestOptionHelp(t *testing.T) {

	optionHelp()
	assert.True(t, true)
}

func TestSystemHelp(t *testing.T) {

	SystemHelp()
	assert.True(t, true)
}

func TestServiceSupport(t *testing.T) {
	InnerRequestFlag = true
	serviceSupport()
}

func TestGetUsage(t *testing.T) {
	InnerRequestFlag = true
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
	InnerRequestFlag = true
	meta.SetDefaultPath()
	AssociationService("ecs", "List")
}

func TestAssociationServiceIsValidInput(t *testing.T) {
	InnerRequestFlag = true
	meta.SetDefaultPath()
	AssociationService("ecss", "help")
}

func TestGetAllService(t *testing.T) {
	InnerRequestFlag = true
	meta.SetDefaultPath()
	services, _, err := getAllService()
	assert.NotNil(t, services)
	assert.Nil(t, err)
}

func TestGetServiceOperations(t *testing.T) {
	InnerRequestFlag = true
	meta.SetDefaultPath()
	service := "ECS"
	result, _, err := getServiceOperations(service)
	assert.NotNil(t, result)
	assert.Nil(t, err)
}

func TestGetApiDetailFromRemote(t *testing.T) {
	InnerRequestFlag = true
	meta.SetDefaultPath()
	services, _, err := getAllService()
	assert.NotNil(t, services)
	assert.Nil(t, err)

	for index := 0; index < len(services); index++ {
		operations, _, err := getServiceOperations(services[index])
		assert.NotNil(t, operations)
		assert.Nil(t, err)

		for ii := 0; ii < len(operations); ii++ {
			apiDef, err := getProductTemplate(services[index], operations[ii])
			assert.NotNil(t, apiDef)
			assert.Nil(t, err)

			helpCmd := []string{"hcloud", services[index], operations[ii], "--help"}
			processServiceCommand(helpCmd)
		}
	}
}
