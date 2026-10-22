// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package command

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
)

func TestGetRegisteredCommand(t *testing.T) {
	cmds := GetRegisteredCommand()

	assert.Len(t, cmds, 3)
	assert.NotNil(t, cmds[CCECommandListCluster])
	assert.NotNil(t, cmds[CCECommandToken])
	assert.NotNil(t, cmds[CCECommandUpdateKubeconfig])

	cmds["bogus"] = func() *cobra.Command { return nil }
	again := GetRegisteredCommand()
	assert.Len(t, again, 3)
	_, ok := again["bogus"]
	assert.False(t, ok)
}

func TestExtraCommandBuilder(t *testing.T) {
	cmd := ExtraCommandBuilder()

	assert.NotNil(t, cmd)
	assert.Equal(t, "CCE", cmd.Name())

	sub := cmd.Commands()
	assert.Len(t, sub, 3)
	names := make(map[string]bool, len(sub))
	for _, c := range sub {
		names[c.Name()] = true
	}
	assert.True(t, names[CCECommandListCluster])
	assert.True(t, names[CCECommandToken])
	assert.True(t, names[CCECommandUpdateKubeconfig])
}
