// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestConfigManager_NewConfigManager 验证 NewConfigManager 返回的 manager 非空且 loader/saver 已初始化
func TestConfigManager_NewConfigManager(t *testing.T) {
	mgr := NewConfigManager(filepath.Join(t.TempDir(), "config.json"))
	assert.NotNil(t, mgr)
	assert.NotNil(t, mgr.GetLoader())
	assert.NotNil(t, mgr.GetSaver())
}

// TestConfigManager_GetLoader 验证 GetLoader 返回内部 loader 引用
func TestConfigManager_GetLoader(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	mgr := NewConfigManager(cfgPath)
	loader := mgr.GetLoader()
	assert.NotNil(t, loader)
	assert.Equal(t, cfgPath, loader.configPath)
}

// TestConfigManager_GetSaver 验证 GetSaver 返回内部 saver 引用
func TestConfigManager_GetSaver(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	mgr := NewConfigManager(cfgPath)
	saver := mgr.GetSaver()
	assert.NotNil(t, saver)
	assert.Equal(t, cfgPath, saver.configPath)
}

// TestConfigManager_Init 验证 Init 创建默认配置并通过 saver 持久化到文件
func TestConfigManager_Init(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	mgr := NewConfigManager(cfgPath)
	serr := mgr.Init(InitParams{
		AccessKeyId:     "testAK",
		SecretAccessKey: "testSK",
		Region:          "cn-north-7",
	})
	assert.Nil(t, serr)
	// 校验配置确实写入了磁盘
	_, ferr := os.Stat(cfgPath)
	assert.Nil(t, ferr)
}

// TestConfigManager_Load 验证 Load 调用 loader 解析失败时返回错误
func TestConfigManager_Load(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	mgr := NewConfigManager(cfgPath)
	loader := NewLoader(cfgPath)
	loader.SetFileReader(func(string) ([]byte, error) {
		return nil, assertAnError{}
	})
	mgr.SetLoader(loader)
	result, err := mgr.Load()
	assert.Nil(t, result)
	assert.NotNil(t, err)
}

// TestConfigManager_LoadSuccess 验证 Load 调用 loader 解析成功时返回 result
func TestConfigManager_LoadSuccess(t *testing.T) {
	cfgPath := filepath.Join(t.TempDir(), "config.json")
	mgr := NewConfigManager(cfgPath)
	loader := NewLoader(cfgPath)
	loader.SetFileReader(func(string) ([]byte, error) {
		return []byte(`{"language":"cn"}`), nil
	})
	mgr.SetLoader(loader)
	result, err := mgr.Load()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, result)
	assert.NotNil(t, result.Config)
	assert.Equal(t, "cn", result.Config.Language)
}

// TestConfigManager_SetLoader 验证 SetLoader 替换内部 loader
func TestConfigManager_SetLoader(t *testing.T) {
	mgr := NewConfigManager(filepath.Join(t.TempDir(), "config.json"))
	custom := NewLoader(filepath.Join(t.TempDir(), "custom.json"))
	mgr.SetLoader(custom)
	assert.Same(t, custom, mgr.GetLoader())
}

// TestConfigManager_SetSaver 验证 SetSaver 替换内部 saver
func TestConfigManager_SetSaver(t *testing.T) {
	mgr := NewConfigManager(filepath.Join(t.TempDir(), "config.json"))
	custom := NewSaver(filepath.Join(t.TempDir(), "custom.json"))
	mgr.SetSaver(custom)
	assert.Same(t, custom, mgr.GetSaver())
}

// assertAnError 实现 error 接口用于强制 Load 失败
type assertAnError struct{}

func (assertAnError) Error() string {
	return "forced failure"
}
