// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cluster

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	httpclient "github.com/huaweicloud/huaweicloud-sdk-go-v3/core"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/auth/basic"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/config"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/impl"
	cce "github.com/huaweicloud/huaweicloud-sdk-go-v3/services/cce/v3"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/cce/v3/model"
	"github.com/stretchr/testify/assert"

	cfg "hwcloudcli/cce/command/config"
)

func newClientWithEndpoint(t *testing.T, endpoint string) *cce.CceClient {
	t.Helper()

	auth, err := basic.NewCredentialsBuilder().
		WithAk("test-ak").
		WithSk("test-sk").
		WithProjectId("project-123").
		SafeBuild()
	if err != nil {
		t.Fatal("failed to build credentials")
	}

	hcClient := httpclient.NewHcHttpClient(impl.NewDefaultHttpClient(config.DefaultHttpConfig())).
		WithEndpoints([]string{endpoint}).
		WithCredential(auth)

	return cce.NewCceClient(hcClient)
}

func newInvalidEndpointClient(t *testing.T) *cce.CceClient {
	return newClientWithEndpoint(t, "://invalid")
}

func cceAPIServer(t *testing.T) *httptest.Server {
	t.Helper()

	const (
		listResponse = `{
			"kind": "ClusterList",
			"apiVersion": "v3",
			"items": [
				{
					"kind": "Cluster",
					"apiVersion": "v3",
					"metadata": {"name": "cluster-a", "uid": "uid-1"},
					"spec": {"version": "v1.30.0"},
					"status": {"phase": "Available"}
				},
				{
					"metadata": {"name": "cluster-b"}
				}
			]
		}`
		endpointsResponse = `{
			"status": {
				"privateEndpoint": "https://10.0.0.1:5443",
				"publicEndpoint": "https://192.168.1.10:5443"
			}
		}`
	)

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		switch {
		case strings.HasSuffix(r.URL.Path, "/openapi"):
			if _, err := w.Write([]byte(endpointsResponse)); err != nil {
				return
			}
		case strings.Contains(r.URL.Path, "/clusters"):
			if _, err := w.Write([]byte(listResponse)); err != nil {
				return
			}
		default:
			http.NotFound(w, r)
		}
	}))
}

func strPtr(s string) *string { return &s }

func TestListClusterValidationError(t *testing.T) {
	t.Setenv(cfg.EnvAccessKey, "")
	t.Setenv(cfg.EnvSecretKey, "")
	cfg.ClearEnvs()
	defer cfg.ClearEnvs()

	opts := Options{}
	clusters, err := ListCluster(opts)

	assert.Nil(t, clusters)
	assert.ErrorContains(t, err, "validation failed")
	assert.ErrorContains(t, err, "ak is required")
}

func TestListClusterValidationErrorInvalidRegion(t *testing.T) {
	t.Setenv(cfg.EnvAccessKey, "")
	t.Setenv(cfg.EnvSecretKey, "")
	cfg.ClearEnvs()
	defer cfg.ClearEnvs()

	opts := Options{
		AccessKey: []byte("ak"),
		SecretKey: []byte("sk"),
		Region:    "CN_NORTH_4",
		ProjectID: "project-123",
	}
	_, err := ListCluster(opts)

	assert.ErrorContains(t, err, "region must contain only lowercase letters, digits, and hyphens")
}

func TestFprintClustersEmpty(t *testing.T) {
	old := os.Stdout
	r, w, err := os.Pipe()
	assert.NoError(t, err)
	os.Stdout = w
	defer func() { os.Stdout = old }()

	FprintClusters(nil)

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	out, _ := io.ReadAll(r)
	assert.True(t, strings.Contains(string(out), "No CCE clusters found in the specified region."), string(out))
}

func TestFprintClustersNonEmpty(t *testing.T) {
	old := os.Stdout
	r, w, err := os.Pipe()
	assert.NoError(t, err)
	os.Stdout = w
	defer func() { os.Stdout = old }()

	clusters := []ClusterInfo{
		{UID: "uid-1", Name: "cluster-a", Version: "v1.30.0", Status: "Available", Internal: "10.0.0.1", External: "192.168.1.10"},
		{UID: "uid-2", Name: "cluster-b", Version: "v1.29.0", Status: "Creating"},
	}
	FprintClusters(clusters)

	if err := w.Close(); err != nil {
		t.Fatal(err)
	}
	out, _ := io.ReadAll(r)
	s := string(out)
	assert.True(t, strings.Contains(s, "UID"), s)
	assert.True(t, strings.Contains(s, "cluster-a"), s)
	assert.True(t, strings.Contains(s, "Internal/External"), s)
	assert.True(t, strings.Contains(s, "cluster-b"), s)
	assert.True(t, strings.Contains(s, "Internal"), s)
}

func TestFormatAccess(t *testing.T) {
	assert.Equal(t, "Internal", formatAccess(&ClusterInfo{}))
	assert.Equal(t, "Internal", formatAccess(&ClusterInfo{Internal: "10.0.0.1"}))
	assert.Equal(t, "External", formatAccess(&ClusterInfo{External: "192.168.1.10"}))
	assert.Equal(t, "Internal/External", formatAccess(&ClusterInfo{Internal: "10.0.0.1", External: "192.168.1.10"}))
}

func TestParseClusterListResponseNilItems(t *testing.T) {
	client := newInvalidEndpointClient(t)

	clusters := parseClusterListResponse(client, &model.ListClustersResponse{})

	assert.NotNil(t, clusters)
	assert.Len(t, clusters, 0)
}

func TestParseClusterListResponseFull(t *testing.T) {
	client := newInvalidEndpointClient(t)

	resp := &model.ListClustersResponse{
		Items: &[]model.Cluster{
			{
				Metadata: &model.ClusterMetadata{Name: "cluster-a", Uid: strPtr("uid-1")},
				Spec:     &model.ClusterSpec{Version: strPtr("v1.30.0")},
				Status:   &model.ClusterStatus{Phase: strPtr("Available")},
			},
			{
				Metadata: &model.ClusterMetadata{Name: "cluster-b"},
			},
		},
	}

	clusters := parseClusterListResponse(client, resp)

	assert.Len(t, clusters, 2)
	assert.Equal(t, "uid-1", clusters[0].UID)
	assert.Equal(t, "cluster-a", clusters[0].Name)
	assert.Equal(t, "v1.30.0", clusters[0].Version)
	assert.Equal(t, "Available", clusters[0].Status)
	assert.Equal(t, "", clusters[0].Internal)
	assert.Equal(t, "", clusters[0].External)
	assert.Equal(t, "", clusters[1].UID)
	assert.Equal(t, "cluster-b", clusters[1].Name)
	assert.Equal(t, "", clusters[1].Internal)
}

func TestParseClusterListResponseNilMetadata(t *testing.T) {
	client := newInvalidEndpointClient(t)

	resp := &model.ListClustersResponse{
		Items: &[]model.Cluster{
			{},
		},
	}

	clusters := parseClusterListResponse(client, resp)

	assert.Len(t, clusters, 1)
	assert.Equal(t, ClusterInfo{UID: "", Name: "", Version: "", Status: "", Internal: "", External: ""}, clusters[0])
}

func TestGetClusterEndpointsError(t *testing.T) {
	client := newInvalidEndpointClient(t)

	internal, external, err := getClusterEndpoints(client, "uid-1")

	assert.Equal(t, "", internal)
	assert.Equal(t, "", external)
	assert.Error(t, err)
}

func TestFetchEndpointsParallelNoUIDs(t *testing.T) {
	client := newInvalidEndpointClient(t)

	items := []model.Cluster{
		{Metadata: &model.ClusterMetadata{Name: "a"}},
		{},
	}
	m := fetchEndpointsParallel(client, items)

	assert.Nil(t, m)
}

func TestFetchEndpointsParallelAllFail(t *testing.T) {
	client := newInvalidEndpointClient(t)

	items := []model.Cluster{
		{Metadata: &model.ClusterMetadata{Name: "a", Uid: strPtr("uid-1")}},
		{Metadata: &model.ClusterMetadata{Name: "b", Uid: strPtr("uid-2")}},
	}
	m := fetchEndpointsParallel(client, items)

	assert.NotNil(t, m)
	assert.Len(t, m, 0)
}

func TestListClusterSuccess(t *testing.T) {
	server := cceAPIServer(t)
	defer server.Close()

	opts := Options{
		AccessKey:   []byte("test-ak"),
		SecretKey:   []byte("test-sk"),
		Region:      "cn-north-4",
		ProjectID:   "project-123",
		CCEEndpoint: server.URL,
	}

	clusters, err := ListCluster(opts)

	assert.NoError(t, err)
	assert.Len(t, clusters, 2)
	assert.Equal(t, "uid-1", clusters[0].UID)
	assert.Equal(t, "cluster-a", clusters[0].Name)
	assert.Equal(t, "v1.30.0", clusters[0].Version)
	assert.Equal(t, "Available", clusters[0].Status)
	assert.Equal(t, "https://10.0.0.1:5443", clusters[0].Internal)
	assert.Equal(t, "https://192.168.1.10:5443", clusters[0].External)
	assert.Equal(t, "", clusters[1].UID)
	assert.Equal(t, "cluster-b", clusters[1].Name)
	assert.Equal(t, "", clusters[1].Internal)
}

func TestGetClusterEndpointsSuccess(t *testing.T) {
	server := cceAPIServer(t)
	defer server.Close()

	client := newClientWithEndpoint(t, server.URL)
	internal, external, err := getClusterEndpoints(client, "cluster-456")

	assert.NoError(t, err)
	assert.Equal(t, "https://10.0.0.1:5443", internal)
	assert.Equal(t, "https://192.168.1.10:5443", external)
}

func TestGetClusterEndpointsNilStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(`{}`)); err != nil {
			return
		}
	}))
	defer server.Close()

	client := newClientWithEndpoint(t, server.URL)
	internal, external, err := getClusterEndpoints(client, "cluster-456")

	assert.NoError(t, err)
	assert.Equal(t, "", internal)
	assert.Equal(t, "", external)
}

func TestGetClusterEndpointsPartialStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(`{"status":{"privateEndpoint":"https://10.0.0.9:5443"}}`)); err != nil {
			return
		}
	}))
	defer server.Close()

	client := newClientWithEndpoint(t, server.URL)
	internal, external, err := getClusterEndpoints(client, "cluster-456")

	assert.NoError(t, err)
	assert.Equal(t, "https://10.0.0.9:5443", internal)
	assert.Equal(t, "", external)
}

func TestFetchEndpointsParallelSuccess(t *testing.T) {
	server := cceAPIServer(t)
	defer server.Close()

	client := newClientWithEndpoint(t, server.URL)
	_, _, err := getClusterEndpoints(client, "warmup")
	assert.NoError(t, err)

	items := []model.Cluster{
		{Metadata: &model.ClusterMetadata{Name: "a", Uid: strPtr("uid-1")}},
		{Metadata: &model.ClusterMetadata{Name: "b", Uid: strPtr("uid-2")}},
	}

	m := fetchEndpointsParallel(client, items)

	assert.NotNil(t, m)
	assert.Len(t, m, 2)
	ep, ok := m["uid-1"]
	assert.True(t, ok)
	assert.Equal(t, "https://10.0.0.1:5443", ep.Internal)
	assert.Equal(t, "https://192.168.1.10:5443", ep.External)
	ep2, ok := m["uid-2"]
	assert.True(t, ok)
	assert.Equal(t, "https://10.0.0.1:5443", ep2.Internal)
	assert.Equal(t, "https://192.168.1.10:5443", ep2.External)
}
