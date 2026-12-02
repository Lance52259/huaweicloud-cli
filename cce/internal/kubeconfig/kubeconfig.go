// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package kubeconfig

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/basic"
	cce "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/cce/v3"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/cce/v3/model"
	"hwcloudcli/util"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"
)

func GenerateOrUpdateKubeconfig(opts *Options) error {
	if err := opts.Validate(); err != nil {
		return err
	}
	defer util.ClearByteMemory(opts.AccessKey, opts.SecretKey, opts.SecurityToken)

	clusterDetail, err := getCluster(opts)
	if err != nil {
		return fmt.Errorf("failed to get cluster detail: %v", err)
	}

	opts.SetDefaults(clusterDetail)

	outputDir := filepath.Dir(opts.Output)
	if err := os.MkdirAll(outputDir, 0700); err != nil {
		return fmt.Errorf("failed to create output directory: %v", err)
	}

	existingConfig, err := clientcmd.LoadFromFile(opts.Output)
	if err != nil && !os.IsNotExist(err) {
		return fmt.Errorf("failed to load existing kubeconfig: %v", err)
	}

	if existingConfig == nil {
		existingConfig = clientcmdapi.NewConfig()
	}

	startingCluster, exist := existingConfig.Clusters[clusterDetail.Name]
	if !exist {
		startingCluster = clientcmdapi.NewCluster()
	}

	clusterEndpoint, err := generateClusterEndpoint(clusterDetail, opts)
	if err != nil {
		return err
	}

	startingCluster.Server = clusterEndpoint
	clusterCA, err := base64.StdEncoding.DecodeString(clusterDetail.CertificateAuthorityData)
	if err != nil {
		return fmt.Errorf("decode cluster CA failed: %v", err)
	}
	if opts.External && !opts.ExternalTLSVerify {
		startingCluster.CertificateAuthorityData = nil
		startingCluster.InsecureSkipTLSVerify = true
	} else {
		startingCluster.CertificateAuthorityData = clusterCA
		startingCluster.InsecureSkipTLSVerify = false
	}

	user, err := generateAuthInfo(opts)
	if err != nil {
		return fmt.Errorf("generate authInfo failed: %v", err)
	}

	context := &clientcmdapi.Context{
		Cluster:  clusterDetail.Name,
		AuthInfo: opts.UserName,
	}

	existingConfig.Clusters[clusterDetail.Name] = startingCluster
	existingConfig.AuthInfos[opts.UserName] = user
	existingConfig.Contexts[opts.ContextName] = context

	existingConfig.CurrentContext = opts.ContextName

	if err := clientcmd.WriteToFile(*existingConfig, opts.Output); err != nil {
		return fmt.Errorf("failed to write kubeconfig: %v", err)
	}
	return os.Chmod(opts.Output, 0600)
}

func generateAuthInfo(opts *Options) (*clientcmdapi.AuthInfo, error) {
	exePath, err := os.Executable()
	if err != nil {
		return nil, fmt.Errorf("get the binary filepath failed: %v", err)
	}

	execConfig := &clientcmdapi.ExecConfig{
		APIVersion: "client.authentication.k8s.io/v1",
		Command:    exePath,
		Args: []string{
			"CCE",
			"token",
			fmt.Sprintf("--region=%s", opts.Region),
			fmt.Sprintf("--cluster-id=%s", opts.ClusterID),
			fmt.Sprintf("--project-id=%s", opts.ProjectID),
		},
		InteractiveMode:    clientcmdapi.IfAvailableExecInteractiveMode,
		ProvideClusterInfo: false,
	}

	return &clientcmdapi.AuthInfo{
		Exec: execConfig,
	}, nil
}

func generateClusterEndpoint(cluster *ClusterInfo, opts *Options) (string, error) {
	internalEndpoint := cluster.InternalEndpoint
	externalEndpoint := cluster.ExternalEndpoint

	if opts.External {
		if externalEndpoint != "" {
			return externalEndpoint, nil
		}
		return "", fmt.Errorf("cluster does not have external endpoint")
	}

	if internalEndpoint != "" {
		return internalEndpoint, nil
	}
	return "", fmt.Errorf("cluster does not have internal endpoint")
}

func getCluster(opts *Options) (*ClusterInfo, error) {
	ak := make([]byte, len(opts.AccessKey))
	copy(ak, opts.AccessKey)
	sk := make([]byte, len(opts.SecretKey))
	copy(sk, opts.SecretKey)
	defer util.ClearByteMemory(ak, sk)

	auth, err := basic.NewCredentialsBuilder().
		WithAk(string(ak)).
		WithSk(string(sk)).
		WithProjectId(opts.ProjectID).
		SafeBuild()
	if err != nil {
		return nil, fmt.Errorf("failed to create credentials: %w", err)
	}

	hcClient, err := cce.CceClientBuilder().
		WithEndpoint(opts.CCEEndpoint).
		WithCredential(auth).
		SafeBuild()
	if err != nil {
		return nil, fmt.Errorf("failed to create CCE client: %w", err)
	}

	client := cce.NewCceClient(hcClient)

	request := &model.ShowClusterRequest{
		ClusterId: opts.ClusterID,
	}
	response, err := client.ShowCluster(request)
	if err != nil {
		return nil, fmt.Errorf("get cluster failed: %w", err)
	}

	return parseClusterResponse(response), nil
}

func parseClusterResponse(resp *model.ShowClusterResponse) *ClusterInfo {
	uid := ""
	if resp.Metadata != nil && resp.Metadata.Uid != nil {
		uid = *resp.Metadata.Uid
	}
	name := ""
	if resp.Metadata != nil {
		name = resp.Metadata.Name
	}
	version := ""
	if resp.Spec != nil && resp.Spec.Version != nil {
		version = *resp.Spec.Version
	}
	status := ""
	if resp.Status != nil && resp.Status.Phase != nil {
		status = *resp.Status.Phase
	}
	caData := ""
	if resp.Spec != nil && resp.Spec.CertificateAuthority != nil && resp.Spec.CertificateAuthority.Data != nil {
		caData = *resp.Spec.CertificateAuthority.Data
	}

	cluster := &ClusterInfo{
		UID:                      uid,
		Name:                     name,
		Version:                  version,
		Status:                   status,
		CertificateAuthorityData: caData,
	}

	if resp.Status != nil && resp.Status.Endpoints != nil && len(*resp.Status.Endpoints) > 0 {
		for _, endpoint := range *resp.Status.Endpoints {
			if endpoint.Type != nil && endpoint.Url != nil {
				typeLower := strings.ToLower(*endpoint.Type)
				if typeLower == "internal" {
					cluster.InternalEndpoint = *endpoint.Url
				}
				if typeLower == "external" {
					cluster.ExternalEndpoint = *endpoint.Url
				}
			}
		}
	}

	return cluster
}

type ClusterInfo struct {
	UID                      string `json:"uid"`
	Name                     string `json:"name"`
	Version                  string `json:"version"`
	Status                   string `json:"status"`
	InternalEndpoint         string `json:"internalEndpoint"`
	ExternalEndpoint         string `json:"externalEndpoint"`
	CertificateAuthorityData string `json:"certificateAuthorityData"`
}
