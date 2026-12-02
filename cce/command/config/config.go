// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"os"
	"sync"
)

const (
	EnvAccessKey     = "HW_ACCESS_KEY"
	EnvSecretKey     = "HW_SECRET_KEY"
	EnvSecurityToken = "HW_SECURITY_TOKEN"
)

var (
	FeatureBuildExtraCommand = false
	FeatureEnableTLSVerify   = false
)

var (
	envsMu sync.RWMutex
	envs   map[string][]byte
)

// SetEnvs sets the injected environment variables map.
// Byte slices are stored by reference; callers should not modify them after setting.
func SetEnvs(envsMap map[string][]byte) {
	envsMu.Lock()
	defer envsMu.Unlock()
	clearEnvsLocked()
	if envsMap == nil {
		return
	}
	envs = make(map[string][]byte)
	for k, v := range envsMap {
		envs[k] = v
	}
}

// ClearEnvs zeros all credential byte slices and clears the map.
func ClearEnvs() {
	envsMu.Lock()
	defer envsMu.Unlock()
	clearEnvsLocked()
}

func clearEnvsLocked() {
	for k, v := range envs {
		clearBytes(v)
		delete(envs, k)
	}
	envs = nil
}

// GetEnv retrieves environment variable from injected envs map, falling back to os.Getenv.
func GetEnv(key string) string {
	envsMu.RLock()
	defer envsMu.RUnlock()
	if envs != nil {
		if v, ok := envs[key]; ok {
			return string(v)
		}
	}
	return os.Getenv(key)
}

// GetEnvBytes retrieves environment variable as []byte from injected envs map, falling back to os.Getenv.
// Returns a copy; caller is responsible for clearing the returned slice.
func GetEnvBytes(key string) []byte {
	envsMu.RLock()
	defer envsMu.RUnlock()
	if envs != nil {
		if v, ok := envs[key]; ok {
			cp := make([]byte, len(v))
			copy(cp, v)
			return cp
		}
	}
	return []byte(os.Getenv(key))
}

func clearBytes(b []byte) {
	for i := range b {
		b[i] = 0
	}
}
