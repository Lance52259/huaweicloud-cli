// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package kubeconfig

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"

	"hwcloudcli/cce/command/config"
)

func TestCmdStructure(t *testing.T) {
	cmd := Cmd()

	assert.NotNil(t, cmd)
	assert.Equal(t, "update-kubeconfig", cmd.Use)
	assert.Equal(t, "Generate or update kubeconfig file for CCE cluster", cmd.Short)

	flags := cmd.Flags()
	for _, name := range []string{"cluster-id", "ak", "sk", "security-token", "region", "output",
		"context-name", "user-name", "project-id", "cce-endpoint", "external", "external-tls-verify"} {
		if flags.Lookup(name) == nil {
			t.Fatalf("flag %s not registered", name)
		}
	}

	for _, name := range []string{"cluster-id", "project-id", "region"} {
		flag := flags.Lookup(name)
		if flag == nil {
			t.Fatalf("flag %s not found", name)
		}
		annotations := flag.Annotations[cobra.BashCompOneRequiredFlag]
		assert.Contains(t, annotations, "true", "flag %s should be required", name)
	}
}

func TestCmdExecuteMissingRequiredFlags(t *testing.T) {
	cmd := Cmd()
	cmd.SetArgs([]string{"--ak", "test-ak", "--sk", "test-sk"})

	err := cmd.Execute()

	if err == nil {
		t.Fatal("expected error for missing required flags")
	}
	assert.Contains(t, err.Error(), "required flag")
}

func TestCmdExecuteKubeconfigChildError(t *testing.T) {
	config.ClearEnvs()
	t.Setenv(config.EnvAccessKey, "")
	t.Setenv(config.EnvSecretKey, "")

	cmd := Cmd()
	cmd.SetArgs([]string{
		"--region", "cn-north-4",
		"--cluster-id", "cluster-456",
		"--project-id", "project-123",
	})
	err := cmd.Execute()
	assert.Error(t, err)
}

func TestCmdExecuteKubeconfigSuccess(t *testing.T) {
	const clusterBody = `{
		"metadata": {"name": "cluster-a"},
		"spec": {"certificateAuthority": {"data": "Y2EtY29udGVudA=="}},
		"status": {"endpoints": [{"type": "Internal", "url": "https://10.0.0.1:5443"}]}
	}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if _, err := w.Write([]byte(clusterBody)); err != nil {
			return
		}
	}))
	defer server.Close()

	output := filepath.Join(t.TempDir(), "config")
	cmd := Cmd()
	cmd.SetArgs([]string{
		"--ak", "test-ak",
		"--sk", "test-sk",
		"--region", "cn-north-4",
		"--cluster-id", "cluster-456",
		"--project-id", "project-123",
		"--cce-endpoint", server.URL,
		"--output", output,
	})

	err := cmd.Execute()

	assert.NoError(t, err)
	info, statErr := os.Stat(output)
	assert.NoError(t, statErr)
	if statErr != nil {
		return
	}
	assert.False(t, info.IsDir())
}
