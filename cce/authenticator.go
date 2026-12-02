// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cce

import (
	"os"

	"github.com/spf13/cobra"

	"hwcloudcli/cce/command"
	"hwcloudcli/cce/command/config"
)

const (
	version          = "1.0.0"
	EnvAccessKey     = config.EnvAccessKey
	EnvSecretKey     = config.EnvSecretKey
	EnvSecurityToken = config.EnvSecurityToken
)

// RunWithEnvs executes the authenticator with custom environment variables.
// The envs map stores credential byte slices instead of strings for secure memory clearing.
func RunWithEnvs(args []string, envs map[string][]byte) {
	config.SetEnvs(envs)
	defer config.ClearEnvs()
	Run(args)
}

func buildRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Short:             "CCE IAM Authenticator for Kubernetes",
		Version:           version,
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
	}

	for _, commandBuilder := range command.GetRegisteredCommand() {
		rootCmd.AddCommand(commandBuilder())
	}

	if config.FeatureBuildExtraCommand {
		rootCmd.AddCommand(command.ExtraCommandBuilder())
	}

	return rootCmd
}

// Run executes the authenticator with the given arguments.
//
// If args is nil, Run uses os.Args[1:] (same as CLI behavior).
// If args is non-nil, Run uses the provided arguments as if they were
// passed on the command line.
//
// Output is written directly to stdout/stderr, identical to CLI usage.
// On error, Run calls os.Exit(1).
func Run(args []string) {
	rootCmd := buildRootCmd()
	if len(args) != 0 {
		rootCmd.SetArgs(args)
	}
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
