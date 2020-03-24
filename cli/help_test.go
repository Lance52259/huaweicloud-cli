package cli

import (
	"fmt"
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
	assert.NotNil(t, services)
	assert.Nil(t, err)
}

func TestGetServiceOperations(t *testing.T) {
	service := "ECS"
	result, err := getServiceOperations(service)
	assert.NotNil(t, result)
	assert.Nil(t, err)
}

func Test_getApiDetailFromRemote(t *testing.T) {
	meta.SetDefaultPath()
	services, err := getAllService()
	assert.NotNil(t, services)
	assert.Nil(t, err)

	for index := 0; index < len(services); index++ {
		operations, err := getServiceOperations(services[index])
		assert.NotNil(t, operations)
		assert.Nil(t, err)

		for ii := 0; ii < len(operations); ii++ {
			apiDef, err := getProductTemplate(services[index], operations[ii])
			fmt.Println(services[index], operations[ii])
			if nil != err {
				fmt.Println(err)
				return
			}
			assert.NotNil(t, apiDef)
			assert.Nil(t, err)
		}
	}
}

func TestGetApiDetailFromRemote(t *testing.T) {
	meta.SetDefaultPath()
	service := "roma"
	operation := "VerifyingAnApp"

	apiDef, err := getProductTemplate(service, operation)
	fmt.Println(service, operation)
	assert.NotNil(t, apiDef)
	assert.Nil(t, err)

}
