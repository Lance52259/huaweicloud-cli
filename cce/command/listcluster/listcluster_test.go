// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package listcluster

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"

	"hwcloudcli/cce/command/config"
)

func TestCmdStructure(t *testing.T) {
	cmd := Cmd()

	assert.NotNil(t, cmd)
	assert.Equal(t, "list-cluster", cmd.Use)
	assert.Equal(t, "List CCE clusters", cmd.Short)

	flags := cmd.Flags()
	for _, name := range []string{"ak", "sk", "security-token", "region", "project-id", "cce-endpoint"} {
		if flags.Lookup(name) == nil {
			t.Fatalf("flag %s not registered", name)
		}
	}

	for _, name := range []string{"region", "project-id"} {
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

func TestCmdExecuteListClusterChildError(t *testing.T) {
	config.ClearEnvs()
	t.Setenv(config.EnvAccessKey, "")
	t.Setenv(config.EnvSecretKey, "")

	cmd := Cmd()
	cmd.SetArgs([]string{
		"--region", "cn-north-4",
		"--project-id", "project-123",
	})
	err := cmd.Execute()
	assert.Error(t, err)
}

func TestCmdExecuteListClusterSuccess(t *testing.T) {
	const listBody = `{
		"items": [
			{
				"metadata": {"name": "cluster-a", "uid": "uid-1"},
				"spec": {"version": "v1.30.0"},
				"status": {"phase": "Available"}
			}
		]
	}`
	const endpointsBody = `{
		"status": {
			"privateEndpoint": "https://10.0.0.1:5443",
			"publicEndpoint": "https://192.168.1.10:5443"
		}
	}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if strings.HasSuffix(r.URL.Path, "/openapi") {
			if _, err := w.Write([]byte(endpointsBody)); err != nil {
				return
			}
			return
		}
		if _, err := w.Write([]byte(listBody)); err != nil {
			return
		}
	}))
	defer server.Close()

	cmd := Cmd()
	cmd.SetArgs([]string{
		"--ak", "test-ak",
		"--sk", "test-sk",
		"--region", "cn-north-4",
		"--project-id", "project-123",
		"--cce-endpoint", server.URL,
	})

	err := cmd.Execute()

	assert.NoError(t, err)
}
