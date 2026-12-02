// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cce

import "github.com/spf13/cobra"

// Cmd returns the cobra command for token
func Cmd() *cobra.Command {
	cmd := &cobra.Command{
		Use: "CCE",
	}

	return cmd
}
