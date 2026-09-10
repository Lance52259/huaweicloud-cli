// Package shared
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package shared

import (
	"fmt"
	"io/fs"
	"os"

	"github.com/spf13/cobra"

	"hwcloudcli/hcopen/internal"
)

// CommandContext carries the runtime dependencies injected into cobra commands.
type CommandContext struct {
	DataFS fs.FS
	CWD    string
}

// Emit writes a Result to stdout/stderr and exits with the proper code.
func Emit(r internal.Result) {
	if r.Stdout != "" {
		fmt.Fprint(os.Stdout, r.Stdout)
	}
	if r.Stderr != "" {
		fmt.Fprint(os.Stderr, r.Stderr)
	}
	if r.ExitCode != 0 {
		os.Exit(r.ExitCode)
	}
}

// ResolveFormat picks the effective output format from cobra flags.
func ResolveFormat(c *cobra.Command) string {
	if jsonFlag, _ := c.Flags().GetBool("json"); jsonFlag {
		return "json"
	}
	if f, _ := c.Flags().GetString("format"); f != "text" {
		return f
	}
	return "text"
}
