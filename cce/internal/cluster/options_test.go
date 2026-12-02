// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cluster

import (
	"testing"

	"github.com/stretchr/testify/assert"

	cfg "hwcloudcli/cce/command/config"
)

func TestOptionsValidateSuccess(t *testing.T) {
	opts := Options{
		AccessKey: []byte("test-ak"),
		SecretKey: []byte("test-sk"),
		Region:    "cn-north-4",
		ProjectID: "project-123",
	}

	err := opts.Validate()

	assert.NoError(t, err)
	assert.Equal(t, "https://cce.cn-north-4.myhuaweicloud.com", opts.CCEEndpoint)
}

func TestOptionsValidateKeepsProvidedEndpoint(t *testing.T) {
	opts := Options{
		AccessKey:   []byte("test-ak"),
		SecretKey:   []byte("test-sk"),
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

	opts := Options{}
	err := opts.Validate()

	assert.ErrorContains(t, err, "ak is required")
	assert.ErrorContains(t, err, "sk is required")
	assert.ErrorContains(t, err, "region is required")
	assert.ErrorContains(t, err, "project ID is required")
}

func TestOptionsValidateInvalidRegion(t *testing.T) {
	opts := Options{
		AccessKey: []byte("test-ak"),
		SecretKey: []byte("test-sk"),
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

	opts := Options{
		Region:    "cn-north-4",
		ProjectID: "project-123",
	}

	err := opts.Validate()

	assert.NoError(t, err)
	assert.Equal(t, "env-ak", string(opts.AccessKey))
	assert.Equal(t, "env-sk", string(opts.SecretKey))
	assert.Equal(t, "env-st", string(opts.SecurityToken))
}
