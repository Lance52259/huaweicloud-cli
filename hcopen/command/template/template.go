// Package template
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package template

import (
	"github.com/spf13/cobra"

	"hwcloudcli/hcopen/command/shared"
	"hwcloudcli/hcopen/internal"
)

// Cmd builds the `template` command group.
func Cmd(ctx shared.CommandContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "template",
		Short: "KooCLI 模板导出",
	}
	pf := cmd.PersistentFlags()
	pf.String("format", "text", "output format (text|json)")
	pf.BoolP("json", "j", false, "output JSON")

	listCmd := &cobra.Command{
		Use:   "list",
		Short: "List roadmaps as templateable items",
		Args:  cobra.NoArgs,
		RunE: func(c *cobra.Command, args []string) error {
			opts := internal.Options{Format: shared.ResolveFormat(c)}
			result := internal.RunTemplate([]string{"list"}, opts, internal.Context{CWD: ctx.CWD, DataFS: ctx.DataFS})
			shared.Emit(result)
			return nil
		},
	}

	exportCmd := &cobra.Command{
		Use:   "export <id|all>",
		Short: "Export a KooCLI-compatible template ZIP",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			opts := internal.Options{Format: shared.ResolveFormat(c)}
			if out, _ := c.Flags().GetString("out"); out != "" {
				opts.Out = out
			}
			result := internal.RunTemplate(append([]string{"export"}, args...), opts, internal.Context{CWD: ctx.CWD, DataFS: ctx.DataFS})
			shared.Emit(result)
			return nil
		},
	}
	exportCmd.Flags().String("out", "", "output directory")

	cmd.AddCommand(listCmd, exportCmd)
	return cmd
}
