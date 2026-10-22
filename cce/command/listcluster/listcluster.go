// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package listcluster

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"hwcloudcli/cce/command/config"
	"hwcloudcli/cce/internal/cluster"
	"hwcloudcli/util"
)

func Cmd() *cobra.Command {
	var accessKey config.SecureString
	var secretKey config.SecureString
	var securityToken config.SecureString
	var region string
	var cceEndpoint string
	var projectID string

	executeListCluster := func() error {
		var ak, sk, st []byte
		if accessKey.IsEmpty() {
			ak = config.GetEnvBytes(config.EnvAccessKey)
		} else {
			ak = accessKey.Bytes()
		}
		if secretKey.IsEmpty() {
			sk = config.GetEnvBytes(config.EnvSecretKey)
		} else {
			sk = secretKey.Bytes()
		}
		if securityToken.IsEmpty() {
			st = config.GetEnvBytes(config.EnvSecurityToken)
		} else {
			st = securityToken.Bytes()
		}
		defer util.ClearByteMemory(ak, sk, st)
		defer accessKey.Clear()
		defer secretKey.Clear()
		defer securityToken.Clear()

		opts := cluster.Options{
			AccessKey:     ak,
			SecretKey:     sk,
			SecurityToken: st,
			Region:        region,
			ProjectID:     projectID,
			CCEEndpoint:   cceEndpoint,
			TLSVerify:     config.FeatureEnableTLSVerify,
		}

		clusters, err := cluster.ListCluster(opts)
		if err != nil {
			errMsg := fmt.Sprintf("Failed to list cce clusters: %v\n", err)
			if _, werr := fmt.Fprint(os.Stderr, errMsg); werr != nil {
				fmt.Print(errMsg)
			}
			return err
		}

		cluster.FprintClusters(clusters)
		return nil
	}

	cmd := &cobra.Command{
		Use:           "list-cluster",
		Short:         "List CCE clusters",
		Long:          `List available CCE clusters in the specified region.`,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return executeListCluster()
		},
	}

	cmd.Flags().Var(&accessKey, "ak", "Access Key ID")
	cmd.Flags().Var(&secretKey, "sk", "Secret Access Key")
	cmd.Flags().Var(&securityToken, "security-token", "Security token")
	cmd.Flags().StringVar(&region, "region", "", "Region")
	cmd.Flags().StringVar(&projectID, "project-id", "", "Project Id")
	cmd.Flags().StringVar(&cceEndpoint, "cce-endpoint", "", "CCE API endpoint (default: https://cce.{region}.myhuaweicloud.com)")

	_ = cmd.MarkFlagRequired("region")
	_ = cmd.MarkFlagRequired("project-id")

	return cmd
}
