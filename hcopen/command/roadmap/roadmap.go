// Package roadmap
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package roadmap

import (
	"github.com/spf13/cobra"

	"hwcloudcli/hcopen/command/shared"
	"hwcloudcli/hcopen/internal"
)

// Cmd builds the `roadmap` command group.
func Cmd(ctx shared.CommandContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "roadmap",
		Short: "学习路径和最佳实践",
	}
	pf := cmd.PersistentFlags()
	pf.String("format", "text", "output format (text|json)")
	pf.BoolP("json", "j", false, "output JSON")

	cmd.AddCommand(
		buildAction(ctx, "list", "List all roadmaps", cobra.NoArgs),
		buildAction(ctx, "show", "Show a single roadmap", cobra.ExactArgs(1)),
		buildAction(ctx, "search", "Search roadmaps by keyword", cobra.ExactArgs(1)),
		buildAction(ctx, "export", "Export a roadmap to JSON", cobra.ExactArgs(1), true),
	)
	return cmd
}

func buildAction(ctx shared.CommandContext, action, short string, args cobra.PositionalArgs, addOutFlag ...bool) *cobra.Command {
	c := &cobra.Command{
		Use:   actionUsage(action),
		Short: short,
		Args:  args,
		RunE: func(c *cobra.Command, args []string) error {
			argv := append([]string{action}, args...)
			opts := internal.Options{Format: shared.ResolveFormat(c)}
			if out, _ := c.Flags().GetString("out"); out != "" {
				opts.Out = out
			}
			result := internal.RunRoadmap(argv, opts, internal.Context{CWD: ctx.CWD, DataFS: ctx.DataFS})
			shared.Emit(result)
			return nil
		},
	}
	if len(addOutFlag) > 0 && addOutFlag[0] {
		c.Flags().String("out", "", "write to file instead of stdout")
	}
	return c
}

func actionUsage(action string) string {
	switch action {
	case "list":
		return action
	case "search":
		return action + " <keyword>"
	default:
		return action + " <id>"
	}
}
