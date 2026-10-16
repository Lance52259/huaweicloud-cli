// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cluster

import (
	"fmt"
	"log"
	"strings"
	"sync"

	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/basic"
	cce "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/cce/v3"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/cce/v3/model"
	"hwcloudcli/util"
)

type ClusterInfo struct {
	UID      string `json:"uid"`
	Name     string `json:"name"`
	Version  string `json:"version"`
	Status   string `json:"status"`
	Internal string `json:"internal"`
	External string `json:"external"`
}

func ListCluster(opts Options) ([]ClusterInfo, error) {
	if err := opts.Validate(); err != nil {
		return nil, err
	}
	defer util.ClearByteMemory(opts.AccessKey, opts.SecretKey, opts.SecurityToken)

	auth, err := basic.NewCredentialsBuilder().
		WithAk(string(opts.AccessKey)).
		WithSk(string(opts.SecretKey)).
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

	listRequest := &model.ListClustersRequest{}
	listResponse, err := client.ListClusters(listRequest)
	if err != nil {
		return nil, fmt.Errorf("failed to list CCE clusters: %w", err)
	}

	return parseClusterListResponse(client, listResponse), nil
}

func FprintClusters(clusters []ClusterInfo) {
	if len(clusters) == 0 {
		fmt.Println("No CCE clusters found in the specified region.")
		return
	}

	fmt.Printf("%-40s %-40s %-15s %-15s %-20s\n", "UID", "NAME", "VERSION", "STATUS", "ACCESS")
	fmt.Println(strings.Repeat("-", 130))

	for _, c := range clusters {
		access := formatAccess(&c)
		fmt.Printf("%-40s %-40s %-15s %-15s %-20s\n", c.UID, c.Name, c.Version, c.Status, access)
	}
}

func formatAccess(c *ClusterInfo) string {
	var accesses []string
	if c.Internal != "" {
		accesses = append(accesses, "Internal")
	}
	if c.External != "" {
		accesses = append(accesses, "External")
	}
	// If no access type is specified, it's considered as "Internal"
	if len(accesses) == 0 {
		return "Internal"
	}
	return strings.Join(accesses, "/")
}

// getClusterEndpoints 调用 ShowClusterEndpoints API 获取集群内网和公网访问地址
func getClusterEndpoints(client *cce.CceClient, clusterID string) (string, string, error) {
	request := &model.ShowClusterEndpointsRequest{
		ClusterId: clusterID,
	}
	response, err := client.ShowClusterEndpoints(request)
	if err != nil {
		return "", "", err
	}

	var internalEndpoint, externalEndpoint string
	if response.Status != nil {
		if response.Status.PrivateEndpoint != nil {
			internalEndpoint = *response.Status.PrivateEndpoint
		}
		if response.Status.PublicEndpoint != nil {
			externalEndpoint = *response.Status.PublicEndpoint
		}
	}
	return internalEndpoint, externalEndpoint, nil
}

func parseClusterListResponse(client *cce.CceClient, listResponse *model.ListClustersResponse) []ClusterInfo {
	if listResponse.Items == nil {
		return []ClusterInfo{}
	}

	items := *listResponse.Items
	endpointCache := fetchEndpointsParallel(client, items)

	clusters := make([]ClusterInfo, 0, len(items))
	for _, item := range items {
		uid := ""
		if item.Metadata != nil && item.Metadata.Uid != nil {
			uid = *item.Metadata.Uid
		}
		name := ""
		if item.Metadata != nil {
			name = item.Metadata.Name
		}
		version := ""
		if item.Spec != nil && item.Spec.Version != nil {
			version = *item.Spec.Version
		}
		status := ""
		if item.Status != nil && item.Status.Phase != nil {
			status = *item.Status.Phase
		}
		cluster := ClusterInfo{
			UID:     uid,
			Name:    name,
			Version: version,
			Status:  status,
		}

		if uid != "" {
			if ep, ok := endpointCache[uid]; ok {
				cluster.Internal = ep.Internal
				cluster.External = ep.External
			}
		}
		clusters = append(clusters, cluster)
	}

	return clusters
}

type endpointResult struct {
	UID      string
	Internal string
	External string
}

func fetchEndpointsParallel(client *cce.CceClient, items []model.Cluster) map[string]endpointResult {
	// Collect cluster UIDs first
	var uids []string
	for _, item := range items {
		if item.Metadata != nil && item.Metadata.Uid != nil && *item.Metadata.Uid != "" {
			uids = append(uids, *item.Metadata.Uid)
		}
	}

	if len(uids) == 0 {
		return nil
	}

	resultCh := make(chan endpointResult, len(uids))
	var wg sync.WaitGroup

	for _, uid := range uids {
		wg.Add(1)
		go func(uid string) {
			defer wg.Done()
			internalEndpoint, externalEndpoint, err := getClusterEndpoints(client, uid)
			if err != nil {
				log.Printf("Failed to get cluster endpoints for %s: %v", uid, err)
				return
			}
			resultCh <- endpointResult{
				UID:      uid,
				Internal: internalEndpoint,
				External: externalEndpoint,
			}
		}(uid)
	}

	go func() {
		wg.Wait()
		close(resultCh)
	}()

	endpointMap := make(map[string]endpointResult, len(uids))
	for result := range resultCh {
		endpointMap[result.UID] = result
	}

	return endpointMap
}
