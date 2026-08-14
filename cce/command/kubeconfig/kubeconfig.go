package kubeconfig

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"hwcloudcli/cce/command/config"
	"hwcloudcli/cce/internal/kubeconfig"
	"hwcloudcli/util"
)

func Cmd() *cobra.Command {
	var clusterID string
	var accessKey string
	var secretKey string
	var securityToken string
	var region string
	var output string
	var contextName string
	var userName string
	var cceEndpoint string
	var projectID string
	var external bool
	var externalTLSVerify bool

	executeKubeconfig := func() {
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

		opts := &kubeconfig.Options{
			ClusterID:             clusterID,
			AccessKey:             ak,
			SecretKey:             sk,
			SecurityToken:         st,
			Region:                region,
			Output:                output,
			ContextName:           contextName,
			UserName:              userName,
			ProjectID:             projectID,
			External:              external,
			ExternalTLSVerify:     externalTLSVerify,
			CCEEndpoint:           cceEndpoint,
			WriteAkSKToKubeconfig: config.FeatureWriteAKSKToKubeconfig,
			TLSVerify:             config.FeatureEnableTLSVerify,
		}

		if err := kubeconfig.GenerateOrUpdateKubeconfig(opts); err != nil {
			errMsg := fmt.Sprintf("Failed to generate/update kubeconfig: %v\n", err)
			if _, werr := fmt.Fprintf(os.Stderr, errMsg); werr != nil {
				fmt.Print(errMsg)
			}
			os.Exit(1)
		}

		fmt.Printf("Successfully generated/updated kubeconfig at: %s\n", opts.Output)
		fmt.Printf("Context: %s\n", opts.ContextName)
		fmt.Printf("Cluster: %s\n", opts.ClusterID)
		fmt.Printf("User: %s\n", opts.UserName)
	}

	cmd := &cobra.Command{
		Use:   "update-kubeconfig",
		Short: "Generate or update kubeconfig file for CCE cluster",
		Long: `Generate or update a kubeconfig file with CCE authentication.
Supports multi-cluster management and preserves existing configurations.`,
		Run: func(cmd *cobra.Command, args []string) {
			executeKubeconfig()
		},
	}

	cmd.Flags().StringVar(&clusterID, "cluster-id", "", "CCE cluster ID")
	cmd.Flags().StringVar(&accessKey, "ak", "", "Access Key ID")
	cmd.Flags().StringVar(&secretKey, "sk", "", "Secret Access Key")
	cmd.Flags().StringVar(&securityToken, "security-token", "", "Security token")
	cmd.Flags().StringVar(&region, "region", "", "Region")
	cmd.Flags().StringVar(&output, "output", "", "Kubeconfig output path (default: ~/.kube/config)")
	cmd.Flags().StringVar(&contextName, "context-name", "", "Context name in kubeconfig (default: {cluster-name}-context)")
	cmd.Flags().StringVar(&userName, "user-name", "", "User name in kubeconfig (default: {cluster-name}-user)")
	cmd.Flags().StringVar(&projectID, "project-id", "", "Project Id")
	cmd.Flags().StringVar(&cceEndpoint, "cce-endpoint", "", "CCE API endpoint (default: https://cce.{region}.myhuaweicloud.com)")
	cmd.Flags().BoolVar(&external, "external", false, "Whether to use the external cluster endpoint")
	cmd.Flags().BoolVar(&externalTLSVerify, "external-tls-verify", false, "Whether enable tls verify when use the external cluster endpoint")

	_ = cmd.MarkFlagRequired("cluster-id")
	_ = cmd.MarkFlagRequired("project-id")
	_ = cmd.MarkFlagRequired("region")

	return cmd
}
