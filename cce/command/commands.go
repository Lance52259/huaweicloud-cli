// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package command

import (
	"github.com/spf13/cobra"

	"hwcloudcli/cce/command/cce"
	"hwcloudcli/cce/command/kubeconfig"
	"hwcloudcli/cce/command/listcluster"
	"hwcloudcli/cce/command/token"
)

const (
	// CCECommandListCluster list CCE clusters
	CCECommandListCluster = "list-cluster"
	// CCECommandToken generate Kubernetes authentication token
	CCECommandToken = "token"
	// CCECommandUpdateKubeconfig generate or update kubeconfig file for CCE cluster
	CCECommandUpdateKubeconfig = "update-kubeconfig"
)

type Command func() *cobra.Command

var registeredCommand = map[string]Command{
	CCECommandListCluster:      listcluster.Cmd,
	CCECommandToken:            token.Cmd,
	CCECommandUpdateKubeconfig: kubeconfig.Cmd,
}

func GetRegisteredCommand() map[string]Command {
	commands := make(map[string]Command, len(registeredCommand))
	for k, v := range registeredCommand {
		commands[k] = v
	}
	return commands
}

// ExtraCommandBuilder extra command, registrate under CCE command
func ExtraCommandBuilder() *cobra.Command {
	cceCmd := cce.Cmd()
	for _, cmd := range registeredCommand {
		cceCmd.AddCommand(cmd())
	}
	return cceCmd
}
