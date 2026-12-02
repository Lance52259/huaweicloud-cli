// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cce

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/cce/command"
	"hwcloudcli/cce/command/config"
)

func TestBuildRootCmd(t *testing.T) {
	rootCmd := buildRootCmd()

	assert.NotNil(t, rootCmd)
	assert.Equal(t, version, rootCmd.Version)
	assert.Equal(t, "CCE IAM Authenticator for Kubernetes", rootCmd.Short)

	sub := rootCmd.Commands()
	assert.Len(t, sub, 3)
	names := make(map[string]bool, len(sub))
	for _, c := range sub {
		names[c.Name()] = true
	}
	assert.True(t, names[command.CCECommandListCluster])
	assert.True(t, names[command.CCECommandToken])
	assert.True(t, names[command.CCECommandUpdateKubeconfig])
}

func TestBuildRootCmdWithExtraCommand(t *testing.T) {
	old := config.FeatureBuildExtraCommand
	config.FeatureBuildExtraCommand = true
	defer func() { config.FeatureBuildExtraCommand = old }()

	rootCmd := buildRootCmd()

	assert.Len(t, rootCmd.Commands(), 4)
}

func TestRunWithEnvs(t *testing.T) {
	t.Setenv(config.EnvAccessKey, "")
	t.Setenv(config.EnvSecretKey, "")
	t.Setenv(config.EnvSecurityToken, "")

	envs := map[string][]byte{
		config.EnvAccessKey:     []byte("env-ak"),
		config.EnvSecretKey:     []byte("env-sk"),
		config.EnvSecurityToken: []byte("env-st"),
	}

	RunWithEnvs([]string{"--help"}, envs)

	assert.Equal(t, "", config.GetEnv(config.EnvAccessKey))
	assert.Equal(t, "", config.GetEnv(config.EnvSecretKey))
	assert.Equal(t, "", config.GetEnv(config.EnvSecurityToken))
}

func TestRunWithNilEnvs(t *testing.T) {
	t.Setenv(config.EnvAccessKey, "")

	RunWithEnvs([]string{"--help"}, nil)

	assert.Equal(t, "", config.GetEnv(config.EnvAccessKey))
}

func TestRunHelp(t *testing.T) {
	Run([]string{"--help"})
}
