// Package hcopen
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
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
	// 始终显式设置参数，避免 cobra 在 args 为空时回退到 os.Args[1:]，
	// 否则 `go test -coverprofile=...` 注入的内部参数会被当作用户命令解析
	// （例如 -coverprofile=dbops_hcopen.out 会被拆成未知子命令 ".out"）。
	rootCmd.SetArgs(args)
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
