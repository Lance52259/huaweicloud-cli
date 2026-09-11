// Package command
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package command

import (
	"sort"

	"github.com/spf13/cobra"

	"hwcloudcli/hcopen/command/icon"
	"hwcloudcli/hcopen/command/roadmap"
	"hwcloudcli/hcopen/command/shared"
	"hwcloudcli/hcopen/command/template"
)

// CommandBuilder builds a cobra command for a registered group.
type CommandBuilder func(ctx shared.CommandContext) *cobra.Command

// registeredCommands maps group name to its command builder.
var registeredCommands = map[string]CommandBuilder{
	"roadmap":  roadmap.Cmd,
	"icon":     icon.Cmd,
	"template": template.Cmd,
}

// RegisteredGroups returns the sorted group names.
func RegisteredGroups() []string {
	var groups []string
	for g := range registeredCommands {
		groups = append(groups, g)
	}
	sort.Strings(groups)
	return groups
}

// BuildRootCmd assembles the full hcopen cobra command tree.
func BuildRootCmd(ctx shared.CommandContext) *cobra.Command {
	root := &cobra.Command{
		Use:               "hcopen",
		Short:             "华为云开放能力官网 CLI",
		CompletionOptions: cobra.CompletionOptions{DisableDefaultCmd: true},
	}
	for _, builder := range registeredCommands {
		root.AddCommand(builder(ctx))
	}
	return root
}
