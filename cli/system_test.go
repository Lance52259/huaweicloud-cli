package cli

import (
	"github.com/stretchr/testify/assert"
	"testing"
)

func TestIsSingleSystemCommand(t *testing.T) {
	isSingleSystemCmd := IsSingleSystemCommand("version")
	assert.Equal(t, true, isSingleSystemCmd)

	isSingleSystemCmd = IsSingleSystemCommand("configure")
	assert.Equal(t, false, isSingleSystemCmd)

	isSingleSystemCmd = IsSingleSystemCommand("ecs")
	assert.Equal(t, false, isSingleSystemCmd)
}

func TestIsMultiLevelSystemCommand(t *testing.T) {
	isMultilSystemCmd := IsMultiLevelSystemCommand("version")
	assert.Equal(t, false, isMultilSystemCmd)

	isMultilSystemCmd = IsMultiLevelSystemCommand("configure")
	assert.Equal(t, true, isMultilSystemCmd)

	isMultilSystemCmd = IsMultiLevelSystemCommand("ecs")
	assert.Equal(t, false, isMultilSystemCmd)
}

func TestPreCheckInput(t *testing.T) {
	input := []string {"hcloud"}
	result := PreCheckInput(input)
	assert.Equal(t, false, result)

	input = []string {"hcloud --help"}
	result = PreCheckInput(input)
	assert.Equal(t, false, result)

	input = []string {"hcloud", "ecs", "ListServersDetails", "--offset=1"}
	result = PreCheckInput(input)
	assert.Equal(t, true, result)
}