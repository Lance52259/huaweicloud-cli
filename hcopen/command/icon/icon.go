// Package icon
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package icon

import (
	"github.com/spf13/cobra"

	"hwcloudcli/hcopen/command/shared"
	"hwcloudcli/hcopen/internal"
)

// Cmd builds the `icon` command group.
func Cmd(ctx shared.CommandContext) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "icon",
		Short: "图标资源库",
	}
	pf := cmd.PersistentFlags()
	pf.String("format", "text", "output format (text|json)")
	pf.BoolP("json", "j", false, "output JSON")

	cmd.AddCommand(
		buildAction(ctx, "list", "List all icons", cobra.NoArgs),
		buildAction(ctx, "show", "Show a single icon", cobra.ExactArgs(1)),
		buildAction(ctx, "search", "Search icons by keyword", cobra.ExactArgs(1)),
		buildDownload(ctx),
		buildAction(ctx, "export", "Export an icon to JSON", cobra.ExactArgs(1), true),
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
			result := internal.RunIcon(argv, opts, internal.Context{CWD: ctx.CWD, DataFS: ctx.DataFS})
			shared.Emit(result)
			return nil
		},
	}
	if len(addOutFlag) > 0 && addOutFlag[0] {
		c.Flags().String("out", "", "write to file instead of stdout")
	}
	return c
}

func buildDownload(ctx shared.CommandContext) *cobra.Command {
	c := &cobra.Command{
		Use:   "download <id>",
		Short: "Download an icon asset",
		Args:  cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			opts := internal.Options{Format: shared.ResolveFormat(c)}
			if out, _ := c.Flags().GetString("out"); out != "" {
				opts.Out = out
			}
			if v, _ := c.Flags().GetString("variant"); v != "" {
				opts.Variant = v
			}
			result := internal.RunIcon(append([]string{"download"}, args...), opts, internal.Context{CWD: ctx.CWD, DataFS: ctx.DataFS})
			shared.Emit(result)
			return nil
		},
	}
	c.Flags().String("out", "", "output file or directory")
	c.Flags().String("variant", "", "variant id or format")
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
