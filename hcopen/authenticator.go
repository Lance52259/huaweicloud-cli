// Package hcopen
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package hcopen

import (
	"io/fs"
	"os"

	"github.com/spf13/cobra"

	"hwcloudcli/hcopen/command"
	"hwcloudcli/hcopen/command/shared"
)

const version = "1.0.0"

// Run executes the hcopen CLI with the given arguments.
// Output goes to stdout/stderr. On non-zero exit codes, Run calls os.Exit.
func Run(args []string) {
	rootCmd := buildRootCmd()
	rootCmd.SetArgs(args)
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}

// RunWithFS runs hcopen with an explicit data filesystem and working directory,
// intended for testing. It does not call os.Exit.
func RunWithFS(args []string, dataFS fs.FS, cwd string) error {
	rootCmd := buildRootCmdWith(shared.CommandContext{DataFS: dataFS, CWD: cwd})
	if len(args) > 0 {
		rootCmd.SetArgs(args)
	}
	return rootCmd.Execute()
}

func buildRootCmd() *cobra.Command {
	cwd, _ := os.Getwd()
	return buildRootCmdWith(shared.CommandContext{DataFS: DataRoot(), CWD: cwd})
}

func buildRootCmdWith(ctx shared.CommandContext) *cobra.Command {
	root := command.BuildRootCmd(ctx)
	root.Version = version
	return root
}
