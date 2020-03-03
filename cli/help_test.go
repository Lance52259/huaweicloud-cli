package cli

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/meta"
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

func TestGetServiceFromLocalMeta(t *testing.T){
	getServiceFromLocalMeta()
}

func TestGetServiceFromCode(t *testing.T){
	getServiceFromCode()
}

func TestServiceSupport(t *testing.T){
	serviceSupport()
}