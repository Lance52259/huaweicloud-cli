// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package kubeconfig

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/cce/v3/model"
	"github.com/stretchr/testify/assert"
	"k8s.io/client-go/tools/clientcmd"
	clientcmdapi "k8s.io/client-go/tools/clientcmd/api"

	cfg "hwcloudcli/cce/command/config"
)

func strPtr(s string) *string { return &s }

func kubeconfigAPIServer(t *testing.T, body string) *httptest.Server {
	t.Helper()

	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(body)); err != nil {
			return
		}
	}))
}

const showClusterBody = `{
	"kind": "Cluster",
	"apiVersion": "v3",
	"metadata": {"name": "cluster-a", "uid": "uid-1"},
	"spec": {"version": "v1.30.0", "certificateAuthority": {"data": "Y2EtY29udGVudA=="}},
	"status": {"phase": "Available", "endpoints": [{"type": "Internal", "url": "https://10.0.0.1:5443"}]}
}`

func TestGenerateOrUpdateKubeconfigValidationError(t *testing.T) {
	t.Setenv(cfg.EnvAccessKey, "")
	t.Setenv(cfg.EnvSecretKey, "")
	cfg.ClearEnvs()
	defer cfg.ClearEnvs()

	opts := &Options{}
	err := GenerateOrUpdateKubeconfig(opts)

	assert.ErrorContains(t, err, "validation failed")
	assert.ErrorContains(t, err, "cluster-id is required")
	assert.ErrorContains(t, err, "region is required")
	assert.ErrorContains(t, err, "project-id is required")
}

func TestParseClusterResponseFull(t *testing.T) {
	resp := &model.ShowClusterResponse{
		Metadata: &model.ClusterMetadata{Name: "cluster-a", Uid: strPtr("uid-1")},
		Spec: &model.ClusterSpec{
			Version: strPtr("v1.30.0"),
			CertificateAuthority: &model.CertificateAuthority{
				Data: strPtr("ca-data"),
			},
		},
		Status: &model.ClusterStatus{
			Phase: strPtr("Available"),
			Endpoints: &[]model.ClusterEndpoints{
				{Type: strPtr("Internal"), Url: strPtr("https://10.0.0.1:5443")},
				{Type: strPtr("external"), Url: strPtr("https://192.168.1.10:5443")},
			},
		},
	}

	info := parseClusterResponse(resp)

	assert.Equal(t, "uid-1", info.UID)
	assert.Equal(t, "cluster-a", info.Name)
	assert.Equal(t, "v1.30.0", info.Version)
	assert.Equal(t, "Available", info.Status)
	assert.Equal(t, "ca-data", info.CertificateAuthorityData)
	assert.Equal(t, "https://10.0.0.1:5443", info.InternalEndpoint)
	assert.Equal(t, "https://192.168.1.10:5443", info.ExternalEndpoint)
}

func TestParseClusterResponseEmpty(t *testing.T) {
	info := parseClusterResponse(&model.ShowClusterResponse{})

	assert.Equal(t, "", info.UID)
	assert.Equal(t, "", info.Name)
	assert.Equal(t, "", info.Version)
	assert.Equal(t, "", info.Status)
	assert.Equal(t, "", info.CertificateAuthorityData)
	assert.Equal(t, "", info.InternalEndpoint)
	assert.Equal(t, "", info.ExternalEndpoint)
}

func TestParseClusterResponsePartial(t *testing.T) {
	resp := &model.ShowClusterResponse{
		Metadata: &model.ClusterMetadata{Name: "cluster-b"},
		Status: &model.ClusterStatus{
			Endpoints: &[]model.ClusterEndpoints{
				{Type: strPtr("Internal"), Url: strPtr("https://10.0.0.2")},
				{Type: strPtr("Internal")},
				{Url: strPtr("https://ignored")},
			},
		},
	}

	info := parseClusterResponse(resp)

	assert.Equal(t, "cluster-b", info.Name)
	assert.Equal(t, "https://10.0.0.2", info.InternalEndpoint)
	assert.Equal(t, "", info.ExternalEndpoint)
}

func TestGenerateAuthInfo(t *testing.T) {
	opts := &Options{
		ClusterID: "cluster-456",
		Region:    "cn-north-4",
		ProjectID: "project-123",
	}

	info, err := generateAuthInfo(opts)

	assert.NoError(t, err)
	assert.NotNil(t, info)
	assert.NotNil(t, info.Exec)
	assert.Equal(t, "client.authentication.k8s.io/v1", info.Exec.APIVersion)
	exePath, err := os.Executable()
	assert.NoError(t, err)
	assert.Equal(t, exePath, info.Exec.Command)
	assert.Equal(t, []string{
		"CCE",
		"token",
		"--region=cn-north-4",
		"--cluster-id=cluster-456",
		"--project-id=project-123",
	}, info.Exec.Args)
	assert.Equal(t, clientcmdapi.IfAvailableExecInteractiveMode, info.Exec.InteractiveMode)
}

func TestGenerateClusterEndpoint(t *testing.T) {
	endpoint, err := generateClusterEndpoint(&ClusterInfo{InternalEndpoint: "https://in.example.com"}, &Options{})
	assert.NoError(t, err)
	assert.Equal(t, "https://in.example.com", endpoint)

	externalOpts := &Options{External: true}
	endpoint, err = generateClusterEndpoint(&ClusterInfo{ExternalEndpoint: "https://ext.example.com"}, externalOpts)
	assert.NoError(t, err)
	assert.Equal(t, "https://ext.example.com", endpoint)

	_, err = generateClusterEndpoint(&ClusterInfo{}, externalOpts)
	assert.ErrorContains(t, err, "cluster does not have external endpoint")

	_, err = generateClusterEndpoint(&ClusterInfo{}, &Options{})
	assert.ErrorContains(t, err, "cluster does not have internal endpoint")
}

func TestGenerateOrUpdateKubeconfigSuccess(t *testing.T) {
	server := kubeconfigAPIServer(t, showClusterBody)
	defer server.Close()

	output := filepath.Join(t.TempDir(), "config")
	opts := &Options{
		ClusterID:   "cluster-456",
		AccessKey:   []byte("test-ak"),
		SecretKey:   []byte("test-sk"),
		Region:      "cn-north-4",
		ProjectID:   "project-123",
		CCEEndpoint: server.URL,
		Output:      output,
	}

	err := GenerateOrUpdateKubeconfig(opts)

	assert.NoError(t, err)
	assert.Equal(t, "cluster-a-context", opts.ContextName)
	assert.Equal(t, "cluster-a-user", opts.UserName)

	loaded, err := clientcmd.LoadFromFile(output)
	if err != nil {
		t.Fatal(err)
	}
	cluster := loaded.Clusters["cluster-a"]
	if cluster == nil {
		t.Fatal("cluster cluster-a not found in kubeconfig")
	}
	assert.Equal(t, "https://10.0.0.1:5443", cluster.Server)
	assert.NotEmpty(t, cluster.CertificateAuthorityData)
	assert.False(t, cluster.InsecureSkipTLSVerify)
	assert.Equal(t, "cluster-a-context", loaded.CurrentContext)
}

func TestGenerateOrUpdateKubeconfigExternal(t *testing.T) {
	const body = `{
		"metadata": {"name": "cluster-a"},
		"spec": {"certificateAuthority": {"data": "Y2EtY29udGVudA=="}},
		"status": {"endpoints": [{"type": "External", "url": "https://192.168.1.10:5443"}]}
	}`
	server := kubeconfigAPIServer(t, body)
	defer server.Close()

	output := filepath.Join(t.TempDir(), "config")
	opts := &Options{
		ClusterID:   "cluster-456",
		AccessKey:   []byte("test-ak"),
		SecretKey:   []byte("test-sk"),
		Region:      "cn-north-4",
		ProjectID:   "project-123",
		CCEEndpoint: server.URL,
		Output:      output,
		External:    true,
	}

	err := GenerateOrUpdateKubeconfig(opts)

	assert.NoError(t, err)
	loaded, err := clientcmd.LoadFromFile(output)
	if err != nil {
		t.Fatal(err)
	}
	cluster := loaded.Clusters["cluster-a"]
	if cluster == nil {
		t.Fatal("cluster cluster-a not found in kubeconfig")
	}
	assert.Equal(t, "https://192.168.1.10:5443", cluster.Server)
	assert.True(t, cluster.InsecureSkipTLSVerify)
	assert.Empty(t, cluster.CertificateAuthorityData)
}

func TestGenerateOrUpdateKubeconfigExternalTLSVerify(t *testing.T) {
	const body = `{
		"metadata": {"name": "cluster-a"},
		"spec": {"certificateAuthority": {"data": "Y2EtY29udGVudA=="}},
		"status": {"endpoints": [{"type": "External", "url": "https://192.168.1.10:5443"}]}
	}`
	server := kubeconfigAPIServer(t, body)
	defer server.Close()

	output := filepath.Join(t.TempDir(), "config")
	opts := &Options{
		ClusterID:         "cluster-456",
		AccessKey:         []byte("test-ak"),
		SecretKey:         []byte("test-sk"),
		Region:            "cn-north-4",
		ProjectID:         "project-123",
		CCEEndpoint:       server.URL,
		Output:            output,
		External:          true,
		ExternalTLSVerify: true,
	}

	err := GenerateOrUpdateKubeconfig(opts)

	assert.NoError(t, err)
	loaded, err := clientcmd.LoadFromFile(output)
	if err != nil {
		t.Fatal(err)
	}
	cluster := loaded.Clusters["cluster-a"]
	if cluster == nil {
		t.Fatal("cluster cluster-a not found in kubeconfig")
	}
	assert.NotEmpty(t, cluster.CertificateAuthorityData)
	assert.False(t, cluster.InsecureSkipTLSVerify)
}

func TestGenerateOrUpdateKubeconfigLoadExistingError(t *testing.T) {
	server := kubeconfigAPIServer(t, showClusterBody)
	defer server.Close()

	output := t.TempDir()
	opts := &Options{
		ClusterID:   "cluster-456",
		AccessKey:   []byte("test-ak"),
		SecretKey:   []byte("test-sk"),
		Region:      "cn-north-4",
		ProjectID:   "project-123",
		CCEEndpoint: server.URL,
		Output:      output,
	}

	err := GenerateOrUpdateKubeconfig(opts)

	assert.ErrorContains(t, err, "failed to load existing kubeconfig")
}

func TestGenerateOrUpdateKubeconfigBadCA(t *testing.T) {
	const body = `{
		"metadata": {"name": "cluster-a"},
		"spec": {"certificateAuthority": {"data": "not-base64!!!"}},
		"status": {"endpoints": [{"type": "Internal", "url": "https://10.0.0.1:5443"}]}
	}`
	server := kubeconfigAPIServer(t, body)
	defer server.Close()

	output := filepath.Join(t.TempDir(), "config")
	opts := &Options{
		ClusterID:   "cluster-456",
		AccessKey:   []byte("test-ak"),
		SecretKey:   []byte("test-sk"),
		Region:      "cn-north-4",
		ProjectID:   "project-123",
		CCEEndpoint: server.URL,
		Output:      output,
	}

	err := GenerateOrUpdateKubeconfig(opts)

	assert.ErrorContains(t, err, "decode cluster CA failed")
}

func TestGenerateOrUpdateKubeconfigNoInternalEndpoint(t *testing.T) {
	server := kubeconfigAPIServer(t, `{"metadata":{"name":"cluster-a"}}`)
	defer server.Close()

	output := filepath.Join(t.TempDir(), "config")
	opts := &Options{
		ClusterID:   "cluster-456",
		AccessKey:   []byte("test-ak"),
		SecretKey:   []byte("test-sk"),
		Region:      "cn-north-4",
		ProjectID:   "project-123",
		CCEEndpoint: server.URL,
		Output:      output,
	}

	err := GenerateOrUpdateKubeconfig(opts)

	assert.ErrorContains(t, err, "cluster does not have internal endpoint")
}

func TestGenerateOrUpdateKubeconfigNoExternalEndpoint(t *testing.T) {
	server := kubeconfigAPIServer(t, showClusterBody)
	defer server.Close()

	output := filepath.Join(t.TempDir(), "config")
	opts := &Options{
		ClusterID:   "cluster-456",
		AccessKey:   []byte("test-ak"),
		SecretKey:   []byte("test-sk"),
		Region:      "cn-north-4",
		ProjectID:   "project-123",
		CCEEndpoint: server.URL,
		Output:      output,
		External:    true,
	}

	err := GenerateOrUpdateKubeconfig(opts)

	assert.ErrorContains(t, err, "cluster does not have external endpoint")
}
