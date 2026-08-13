// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestV2SaveConfig 验证 V2 配置正确写入文件并包含必要字段
func TestV2SaveConfig(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")

	saver := NewSaverV2(configPath)

	cfg := &V2Config{
		ConfigVersion:   "2",
		MasterKeySource: "keyring",
	}

	err := saver.Save(cfg)
	assert.Nil(t, err)

	assert.FileExists(t, configPath)

	data, err := os.ReadFile(configPath)
	assert.Nil(t, err)
	assert.Contains(t, string(data), `"configVersion"`)
	assert.Contains(t, string(data), `"2"`)
	assert.Contains(t, string(data), `"keyring"`)
}

// TestV2SaveConfigAtomicWrite 验证原子写入模式下配置正确写入
func TestV2SaveConfigAtomicWrite(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")

	saver := NewSaverV2(configPath)
	saver.SetAtomicWrite(true)

	cfg := &V2Config{
		ConfigVersion:   "2",
		MasterKeySource: "masterPassword",
	}

	err := saver.Save(cfg)
	assert.Nil(t, err)

	data, err := os.ReadFile(configPath)
	assert.Nil(t, err)
	assert.Contains(t, string(data), "masterPassword")
}

// TestV2ConfigVersionSetTo2 验证 Save 时强制将 configVersion 设为 "2"
func TestV2ConfigVersionSetTo2(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")

	saver := NewSaverV2(configPath)

	cfg := &V2Config{
		ConfigVersion:   "should-be-overwritten",
		MasterKeySource: "keyring",
	}

	err := saver.Save(cfg)
	assert.Nil(t, err)

	loader := NewLoaderV2(configPath)

	loaded, err := loader.Load()
	assert.Nil(t, err)
	assert.Equal(t, "2", loaded.ConfigVersion)
}

// TestV2SaveConfigNoSecretLeak 验证空 Crypter 字段不会出现在序列化输出中（防止敏感字段泄漏）
func TestV2SaveConfigNoSecretLeak(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")

	saver := NewSaverV2(configPath)

	cfg := &V2Config{
		ConfigVersion:   "2",
		MasterKeySource: "keyring",
		Crypter:         "",
	}

	err := saver.Save(cfg)
	assert.Nil(t, err)

	data, err := os.ReadFile(configPath)
	assert.Nil(t, err)

	assert.NotContains(t, string(data), "secret")
	assert.NotContains(t, string(data), "password")
	assert.NotContains(t, string(data), "crypter")
}

// TestV2MarshalConfig 验证配置序列化结果包含必要字段
func TestV2MarshalConfig(t *testing.T) {
	saver := NewSaverV2("test.json")

	cfg := &V2Config{
		ConfigVersion:   "2",
		MasterKeySource: "keyring",
	}

	data, err := saver.marshalConfig(cfg)
	assert.Nil(t, err)
	assert.Contains(t, string(data), `"configVersion"`)
	assert.Contains(t, string(data), `"2"`)
}

// TestV2SaveConfigOverwriteExisting 验证重复 Save 会覆盖旧配置内容
func TestV2SaveConfigOverwriteExisting(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")

	saver := NewSaverV2(configPath)

	cfg1 := &V2Config{
		ConfigVersion:   "2",
		MasterKeySource: "keyring",
		Language:        "zh-cn",
	}
	err := saver.Save(cfg1)
	assert.Nil(t, err)

	cfg2 := &V2Config{
		ConfigVersion:   "2",
		MasterKeySource: "keyring",
		Language:        "en-us",
	}
	err = saver.Save(cfg2)
	assert.Nil(t, err)

	data, err := os.ReadFile(configPath)
	assert.Nil(t, err)
	assert.Contains(t, string(data), "en-us")
	assert.NotContains(t, string(data), "zh-cn")
}
