// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package token

import (
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"

	"hwcloudcli/cce/command/config"
)

func TestCmdStructure(t *testing.T) {
	cmd := Cmd()

	assert.NotNil(t, cmd)
	assert.Equal(t, "token", cmd.Use)
	assert.Equal(t, "Generate Kubernetes authentication token", cmd.Short)

	flags := cmd.Flags()
	for _, name := range []string{"ak", "sk", "security-token", "cluster-id", "project-id", "region", "sts-endpoint", "token-only"} {
		if flags.Lookup(name) == nil {
			t.Fatalf("flag %s not registered", name)
		}
	}

	for _, name := range []string{"cluster-id", "project-id", "region"} {
		flag := flags.Lookup(name)
		if flag == nil {
			t.Fatalf("flag %s not found", name)
		}
		annotations := flag.Annotations[cobra.BashCompOneRequiredFlag]
		assert.Contains(t, annotations, "true", "flag %s should be required", name)
	}
}

func TestCmdExecuteMissingRequiredFlags(t *testing.T) {
	cmd := Cmd()
	cmd.SetArgs([]string{"--ak", "test-ak", "--sk", "test-sk"})

	err := cmd.Execute()

	if err == nil {
		t.Fatal("expected error for missing required flags")
	}
	assert.Contains(t, err.Error(), "required flag")
}

func TestCmdExecuteTokenSuccess(t *testing.T) {
	cmd := Cmd()
	cmd.SetArgs([]string{
		"--ak", "test-ak",
		"--sk", "test-sk",
		"--security-token", "test-st",
		"--region", "cn-north-4",
		"--cluster-id", "cluster-456",
		"--project-id", "project-123",
	})

	err := cmd.Execute()

	assert.NoError(t, err)
}

func TestCmdExecuteTokenOnly(t *testing.T) {
	cmd := Cmd()
	cmd.SetArgs([]string{
		"--ak", "test-ak",
		"--sk", "test-sk",
		"--region", "cn-north-4",
		"--cluster-id", "cluster-456",
		"--project-id", "project-123",
		"--token-only",
	})

	err := cmd.Execute()

	assert.NoError(t, err)
}

func TestCmdExecuteTokenCustomEndpoint(t *testing.T) {
	cmd := Cmd()
	cmd.SetArgs([]string{
		"--ak", "test-ak",
		"--sk", "test-sk",
		"--region", "cn-north-4",
		"--cluster-id", "cluster-456",
		"--project-id", "project-123",
		"--sts-endpoint", "https://custom.sts.example.com",
	})

	err := cmd.Execute()

	assert.NoError(t, err)
}

func TestCmdExecuteTokenChildError(t *testing.T) {
	config.ClearEnvs()
	t.Setenv(config.EnvAccessKey, "")
	t.Setenv(config.EnvSecretKey, "")

	cmd := Cmd()
	cmd.SetArgs([]string{
		"--region", "cn-north-4",
		"--cluster-id", "cluster-456",
		"--project-id", "project-123",
	})
	err := cmd.Execute()
	assert.Error(t, err)
}
