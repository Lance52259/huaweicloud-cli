// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSetEnvsAndGetEnv(t *testing.T) {
	defer ClearEnvs()

	SetEnvs(map[string][]byte{
		EnvAccessKey:     []byte("ak-value"),
		EnvSecretKey:     []byte("sk-value"),
		EnvSecurityToken: []byte("st-value"),
	})

	assert.Equal(t, "ak-value", GetEnv(EnvAccessKey))
	assert.Equal(t, "sk-value", GetEnv(EnvSecretKey))
	assert.Equal(t, "st-value", GetEnv(EnvSecurityToken))
}

func TestSetEnvsNilClears(t *testing.T) {
	t.Setenv(EnvAccessKey, "")

	SetEnvs(map[string][]byte{EnvAccessKey: []byte("ak-value")})
	assert.Equal(t, "ak-value", GetEnv(EnvAccessKey))

	SetEnvs(nil)
	assert.Equal(t, "", GetEnv(EnvAccessKey))
}

func TestClearEnvsZerosStoredBytes(t *testing.T) {
	t.Setenv(EnvAccessKey, "")
	t.Setenv(EnvSecretKey, "")

	ak := []byte("sensitive-ak")
	sk := []byte("sensitive-sk")

	SetEnvs(map[string][]byte{
		EnvAccessKey: ak,
		EnvSecretKey: sk,
	})

	ClearEnvs()

	assert.Equal(t, []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, ak)
	assert.Equal(t, []byte{0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0, 0}, sk)
	assert.Equal(t, "", GetEnv(EnvAccessKey))
}

func TestGetEnvFallsBackToOS(t *testing.T) {
	t.Setenv(EnvAccessKey, "os-ak")

	ClearEnvs()
	defer ClearEnvs()

	assert.Equal(t, "os-ak", GetEnv(EnvAccessKey))
}

func TestGetEnvPreferenceToInjected(t *testing.T) {
	t.Setenv(EnvAccessKey, "os-ak")
	defer ClearEnvs()

	SetEnvs(map[string][]byte{EnvAccessKey: []byte("injected-ak")})

	assert.Equal(t, "injected-ak", GetEnv(EnvAccessKey))
}

func TestGetEnvBytesReturnsCopy(t *testing.T) {
	defer ClearEnvs()

	original := []byte("ak-original")
	SetEnvs(map[string][]byte{EnvAccessKey: original})

	got := GetEnvBytes(EnvAccessKey)
	assert.Equal(t, []byte("ak-original"), got)

	got[0] = 'X'
	assert.Equal(t, "ak-original", GetEnv(EnvAccessKey))
}

func TestGetEnvBytesFallsBackToOS(t *testing.T) {
	t.Setenv(EnvAccessKey, "os-ak-bytes")

	ClearEnvs()
	defer ClearEnvs()

	assert.Equal(t, []byte("os-ak-bytes"), GetEnvBytes(EnvAccessKey))
}

func TestGetEnvBytesForMissingKey(t *testing.T) {
	t.Setenv(EnvAccessKey, "")

	ClearEnvs()
	defer ClearEnvs()

	assert.Equal(t, []byte{}, GetEnvBytes(EnvAccessKey))
}

func TestConstants(t *testing.T) {
	assert.Equal(t, "HW_ACCESS_KEY", EnvAccessKey)
	assert.Equal(t, "HW_SECRET_KEY", EnvSecretKey)
	assert.Equal(t, "HW_SECURITY_TOKEN", EnvSecurityToken)
}
