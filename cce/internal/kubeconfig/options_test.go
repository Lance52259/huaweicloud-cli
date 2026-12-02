// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package kubeconfig

import (
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"

	cfg "hwcloudcli/cce/command/config"
)

func TestOptionsValidateSuccess(t *testing.T) {
	opts := &Options{
		AccessKey: []byte("test-ak"),
		SecretKey: []byte("test-sk"),
		ClusterID: "cluster-456",
		Region:    "cn-north-4",
		ProjectID: "project-123",
	}

	err := opts.Validate()

	assert.NoError(t, err)
	assert.Equal(t, "https://cce.cn-north-4.myhuaweicloud.com", opts.CCEEndpoint)
}

func TestOptionsValidateKeepsProvidedEndpoint(t *testing.T) {
	opts := &Options{
		AccessKey:   []byte("test-ak"),
		SecretKey:   []byte("test-sk"),
		ClusterID:   "cluster-456",
		Region:      "cn-north-4",
		ProjectID:   "project-123",
		CCEEndpoint: "https://custom.cce.example.com",
	}

	err := opts.Validate()

	assert.NoError(t, err)
	assert.Equal(t, "https://custom.cce.example.com", opts.CCEEndpoint)
}

func TestOptionsValidateMissingAll(t *testing.T) {
	t.Setenv(cfg.EnvAccessKey, "")
	t.Setenv(cfg.EnvSecretKey, "")
	cfg.ClearEnvs()
	defer cfg.ClearEnvs()

	opts := &Options{}
	err := opts.Validate()

	assert.ErrorContains(t, err, "cluster-id is required")
	assert.ErrorContains(t, err, "ak is required")
	assert.ErrorContains(t, err, "sk is required")
	assert.ErrorContains(t, err, "region is required")
	assert.ErrorContains(t, err, "project-id is required")
}

func TestOptionsValidateInvalidRegion(t *testing.T) {
	opts := &Options{
		AccessKey: []byte("test-ak"),
		SecretKey: []byte("test-sk"),
		ClusterID: "cluster-456",
		Region:    "CN_NORTH_4",
		ProjectID: "project-123",
	}

	err := opts.Validate()

	assert.ErrorContains(t, err, "region must contain only lowercase letters, digits, and hyphens")
}

func TestOptionsValidateFillsCredentialsFromEnv(t *testing.T) {
	cfg.SetEnvs(map[string][]byte{
		cfg.EnvAccessKey:     []byte("env-ak"),
		cfg.EnvSecretKey:     []byte("env-sk"),
		cfg.EnvSecurityToken: []byte("env-st"),
	})
	defer cfg.ClearEnvs()

	opts := &Options{
		ClusterID: "cluster-456",
		Region:    "cn-north-4",
		ProjectID: "project-123",
	}

	err := opts.Validate()

	assert.NoError(t, err)
	assert.Equal(t, "env-ak", string(opts.AccessKey))
	assert.Equal(t, "env-sk", string(opts.SecretKey))
	assert.Equal(t, "env-st", string(opts.SecurityToken))
}

func TestSetDefaultsWithCluster(t *testing.T) {
	opts := &Options{}
	opts.SetDefaults(&ClusterInfo{Name: "my-cluster"})

	home, err := os.UserHomeDir()
	assert.NoError(t, err)
	assert.Equal(t, fmt.Sprintf("%s/.kube/config", home), opts.Output)
	assert.Equal(t, "my-cluster-context", opts.ContextName)
	assert.Equal(t, "my-cluster-user", opts.UserName)
}

func TestSetDefaultsNilCluster(t *testing.T) {
	opts := &Options{Output: "custom-output.yaml"}
	opts.SetDefaults(nil)

	assert.Equal(t, "custom-output.yaml", opts.Output)
	assert.Equal(t, "", opts.ContextName)
	assert.Equal(t, "", opts.UserName)
}

func TestSetDefaultsKeepsProvidedNames(t *testing.T) {
	opts := &Options{
		Output:      "out.yaml",
		ContextName: "ctx",
		UserName:    "usr",
	}
	opts.SetDefaults(&ClusterInfo{Name: "my-cluster"})

	assert.Equal(t, "out.yaml", opts.Output)
	assert.Equal(t, "ctx", opts.ContextName)
	assert.Equal(t, "usr", opts.UserName)
}
