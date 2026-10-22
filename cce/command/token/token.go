// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package token

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"

	"hwcloudcli/cce/command/config"
	"hwcloudcli/cce/internal/token"
	"hwcloudcli/util"
)

func Cmd() *cobra.Command {
	var accessKey config.SecureString
	var secretKey config.SecureString
	var securityToken config.SecureString
	var clusterId string
	var projectID string
	var region string
	var stsEndpoint string
	var tokenOnly bool

	executeToken := func() error {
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

		if stsEndpoint == "" {
			stsEndpoint = fmt.Sprintf("https://sts.%s.myhuaweicloud.com", region)
		}

		opts := &token.Options{
			AccessKey:     ak,
			SecretKey:     sk,
			SecurityToken: st,
			ProjectID:     projectID,
			ClusterID:     clusterId,
			STSEndpoint:   stsEndpoint,
			Region:        region,
			TokenOnly:     tokenOnly,
		}

		t, err := token.GenerateToken(opts)
		if err != nil {
			errMsg := fmt.Sprintf("Failed to generate token: %v\n", err)
			if _, werr := fmt.Fprint(os.Stderr, errMsg); werr != nil {
				fmt.Print(errMsg)
			}
			return err
		}

		var out string
		if tokenOnly {
			out = t.Token
		} else {
			out, err = token.FormatJSON(t)
			if err != nil {
				errMsg := fmt.Sprintf("Failed to format token json: %v\n", err)
				if _, werr := fmt.Fprint(os.Stderr, errMsg); werr != nil {
					fmt.Print(errMsg)
				}
				return err
			}
		}
		fmt.Println(out)
		return nil
	}

	cmd := &cobra.Command{
		Use:   "token",
		Short: "Generate Kubernetes authentication token",
		Long: `Generate a Kubernetes ExecCredential format authentication token using IAM credentials.
This token can be used with kubectl or other Kubernetes tools for authentication.`,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			return executeToken()
		},
	}

	cmd.Flags().Var(&accessKey, "ak", "Access Key ID")
	cmd.Flags().Var(&secretKey, "sk", "Secret Access Key")
	cmd.Flags().Var(&securityToken, "security-token", "Security token")
	cmd.Flags().StringVar(&clusterId, "cluster-id", "", "CCE Cluster Id")
	cmd.Flags().StringVar(&projectID, "project-id", "", "Project Id")
	cmd.Flags().StringVar(&region, "region", "", "Region")
	cmd.Flags().StringVar(&stsEndpoint, "sts-endpoint", "", "STS endpoint (default: https://sts.{region}.myhuaweicloud.com)")
	cmd.Flags().BoolVar(&tokenOnly, "token-only", false, "Output only the token string")

	_ = cmd.MarkFlagRequired("cluster-id")
	_ = cmd.MarkFlagRequired("project-id")
	_ = cmd.MarkFlagRequired("region")

	return cmd
}
