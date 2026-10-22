// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package token

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/cce/command/config"
)

func TestOptionsValidateSuccess(t *testing.T) {
	opts := &Options{
		AccessKey:     []byte("test-ak"),
		SecretKey:     []byte("test-sk"),
		SecurityToken: []byte("test-st"),
		ProjectID:     "project-123",
		ClusterID:     "cluster-456",
		Region:        "cn-north-4",
	}

	err := opts.Validate()

	assert.NoError(t, err)
	assert.Equal(t, "https://sts.cn-north-4.myhuaweicloud.com", opts.STSEndpoint)
}

func TestOptionsValidateKeepsProvidedEndpoint(t *testing.T) {
	opts := &Options{
		AccessKey:   []byte("test-ak"),
		SecretKey:   []byte("test-sk"),
		ProjectID:   "project-123",
		ClusterID:   "cluster-456",
		Region:      "cn-north-4",
		STSEndpoint: "https://custom.sts.example.com",
	}

	err := opts.Validate()

	assert.NoError(t, err)
	assert.Equal(t, "https://custom.sts.example.com", opts.STSEndpoint)
}

func TestOptionsValidateMissingAll(t *testing.T) {
	t.Setenv(config.EnvAccessKey, "")
	t.Setenv(config.EnvSecretKey, "")
	config.ClearEnvs()
	defer config.ClearEnvs()

	opts := &Options{}

	err := opts.Validate()

	assert.ErrorContains(t, err, "ak is required")
	assert.ErrorContains(t, err, "sk is required")
	assert.ErrorContains(t, err, "region is required")
	assert.ErrorContains(t, err, "project-id is required")
	assert.ErrorContains(t, err, "cluster-id is required")
}

func TestOptionsValidateInvalidRegion(t *testing.T) {
	opts := &Options{
		AccessKey: []byte("test-ak"),
		SecretKey: []byte("test-sk"),
		ProjectID: "project-123",
		ClusterID: "cluster-456",
		Region:    "CN_NORTH_4",
	}

	err := opts.Validate()

	assert.ErrorContains(t, err, "region must contain only lowercase letters, digits, and hyphens")
}

func TestOptionsValidateFillsCredentialsFromEnv(t *testing.T) {
	config.SetEnvs(map[string][]byte{
		config.EnvAccessKey:     []byte("env-ak"),
		config.EnvSecretKey:     []byte("env-sk"),
		config.EnvSecurityToken: []byte("env-st"),
	})
	defer config.ClearEnvs()

	opts := &Options{
		ProjectID: "project-123",
		ClusterID: "cluster-456",
		Region:    "cn-north-4",
	}

	err := opts.Validate()

	assert.NoError(t, err)
	assert.Equal(t, "env-ak", string(opts.AccessKey))
	assert.Equal(t, "env-sk", string(opts.SecretKey))
	assert.Equal(t, "env-st", string(opts.SecurityToken))
	assert.Equal(t, "https://sts.cn-north-4.myhuaweicloud.com", opts.STSEndpoint)
}
