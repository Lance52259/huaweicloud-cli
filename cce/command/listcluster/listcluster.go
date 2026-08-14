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
	var accessKey string
	var secretKey string
	var securityToken string
	var region string
	var cceEndpoint string
	var projectID string

	executeListCluster := func() {
		var ak, sk, st []byte
		if accessKey == "" {
			ak = config.GetEnvBytes(config.EnvAccessKey)
		} else {
			ak = []byte(accessKey)
		}
		if secretKey == "" {
			sk = config.GetEnvBytes(config.EnvSecretKey)
		} else {
			sk = []byte(secretKey)
		}
		if securityToken == "" {
			st = config.GetEnvBytes(config.EnvSecurityToken)
		} else {
			st = []byte(securityToken)
		}
		defer util.ClearByteMemory(ak, sk, st)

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
			if _, werr := fmt.Fprintf(os.Stderr, errMsg); werr != nil {
				fmt.Print(errMsg)
			}
			os.Exit(1)
		}

		cluster.FprintClusters(clusters)
	}

	cmd := &cobra.Command{
		Use:   "list-cluster",
		Short: "List CCE clusters",
		Long:  `List available CCE clusters in the specified region.`,
		Run: func(cmd *cobra.Command, args []string) {
			executeListCluster()
		},
	}

	cmd.Flags().StringVar(&accessKey, "ak", "", "Access Key ID")
	cmd.Flags().StringVar(&secretKey, "sk", "", "Secret Access Key")
	cmd.Flags().StringVar(&securityToken, "security-token", "", "Security token")
	cmd.Flags().StringVar(&region, "region", "", "Region")
	cmd.Flags().StringVar(&projectID, "project-id", "", "Project Id")
	cmd.Flags().StringVar(&cceEndpoint, "cce-endpoint", "", "CCE API endpoint (default: https://cce.{region}.myhuaweicloud.com)")

	_ = cmd.MarkFlagRequired("region")
	_ = cmd.MarkFlagRequired("project-id")

	return cmd
}
