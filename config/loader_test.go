// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"errors"
	"fmt"
	"os"
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestNewLoader 验证 NewLoader 返回的 Loader 包含期望的 configPath 和默认 fileReader
func TestNewLoader(t *testing.T) {
	l := NewLoader("/tmp/test.json")
	assert.NotNil(t, l)
	assert.Equal(t, "/tmp/test.json", l.configPath)
	assert.NotNil(t, l.fileReader)
}

// TestLoader_LoadSuccess 验证 Loader.Load 在 JSON 合法时正确解析
func TestLoader_LoadSuccess(t *testing.T) {
	loader := NewLoader("any")
	loader.SetFileReader(func(string) ([]byte, error) {
		return []byte(`{"language":"cn"}`), nil
	})
	cfg, err := loader.Load()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.NotNil(t, cfg)
	assert.Equal(t, "cn", cfg.Language)
}

// TestLoader_LoadFileError 验证 Loader.Load 在文件读取失败时返回 ErrConfigParseError
func TestLoader_LoadFileError(t *testing.T) {
	loader := NewLoader("any")
	loader.SetFileReader(func(string) ([]byte, error) {
		return nil, errors.New("file not found")
	})
	cfg, err := loader.Load()
	assert.Nil(t, cfg)
	assert.ErrorContains(t, err, "config file parse error")
}

// TestLoader_LoadJsonError 验证 Loader.Load 在 JSON 非法时返回 ErrConfigParseError
func TestLoader_LoadJsonError(t *testing.T) {
	loader := NewLoader("any")
	loader.SetFileReader(func(string) ([]byte, error) {
		return []byte("not a json"), nil
	})
	cfg, err := loader.Load()
	assert.Nil(t, cfg)
	assert.ErrorContains(t, err, "config file parse error")
}

// TestLoader_SetFileReader 验证 SetFileReader 替换默认 fileReader
func TestLoader_SetFileReader(t *testing.T) {
	loader := NewLoader("any")
	called := false
	loader.SetFileReader(func(string) ([]byte, error) {
		called = true
		return []byte(`{}`), nil
	})
	_, err := loader.Load()
	assert.Nil(t, err)
	assert.True(t, called)
}

// TestLoader_RealFileRead 验证 Loader.Load 在真实文件读取场景下工作（集成于 os.ReadFile）
func TestLoader_RealFileRead(t *testing.T) {
	tmp, err := os.CreateTemp("", "config-loader-*.json")
	assert.Nil(t, err)
	if err != nil {
		return
	}
	defer os.Remove(tmp.Name())
	tmp.WriteString(`{"language":"en"}`)
	tmp.Close()

	loader := NewLoader(tmp.Name())
	loader.SetFileReader(os.ReadFile)
	cfg, gerr := loader.Load()
	assert.Nil(t, gerr)
	if gerr != nil {
		return
	}
	assert.Equal(t, "en", cfg.Language)
}

// TestDetectLegacyEncryptedConfig_V1TopLevel 验证嗅探可识别V1最初加密版本的顶层遗留字段
func TestDetectLegacyEncryptedConfig_V1TopLevel(t *testing.T) {
	legacyData := []byte(fmt.Sprintf(`{
  "language": "cn",
  "authEncrypt": "true",
  "localDea": "intl",
  "nonce": "ZGF0YXR1cm4",
  "warning": "true",
  "current": "default",
  "profiles": [
    {
      "name": "default",
      "mode": "AKSK",
      "accessKeyId": "%s",
      "secretAccessKey": "%s",
      "region": "cn-north-7"
    }
  ]
}`, randomCipherText(), randomCipherText()))
	assert.True(t, detectLegacyEncryptedConfig(legacyData))

	plainData := []byte(fmt.Sprintf(`{
  "language": "cn",
  "warning": "true",
  "current": "default",
  "profiles": [
    {
      "name": "default",
      "mode": "AKSK",
      "accessKeyId": "%s",
      "secretAccessKey": "%s",
      "region": "cn-north-7"
    }
  ]
}`, randomAccessKey(), randomSecretAccessKey()))
	assert.False(t, detectLegacyEncryptedConfig(plainData))

	nonLegacyData := []byte(`{
  "language": "cn",
  "warning": "true"
}`)
	assert.False(t, detectLegacyEncryptedConfig(nonLegacyData))
}

// TestDetectLegacyEncryptedConfig_SensitiveFallback 验证配置标记被抹掉后仍能依据AK/SK密文形态兜底嗅探
func TestDetectLegacyEncryptedConfig_SensitiveFallback(t *testing.T) {
	mutatedData := []byte(fmt.Sprintf(`{
  "language": "cn",
  "warning": "true",
  "current": "default",
  "profiles": [
    {
      "name": "default",
      "mode": "AKSK",
      "accessKeyId": "%s",
      "secretAccessKey": "%s",
      "region": "cn-north-7"
    }
  ]
}`, randomCipherText(), randomCipherText()))
	assert.True(t, detectLegacyEncryptedConfig(mutatedData))

	ssoData := []byte(`{
  "language": "cn",
  "warning": "true",
  "profiles": [
    {
      "name": "sso",
      "mode": "SSO",
      "accessKeyId": "",
      "secretAccessKey": "",
      "region": "cn-north-7"
    }
  ]
}`)
	assert.False(t, detectLegacyEncryptedConfig(ssoData))
}

// TestLoader_LoadLegacyEncrypted 验证 Loader.Load 对V1加密配置设置 LegacyEncrypted 内存标记
func TestLoader_LoadLegacyEncrypted(t *testing.T) {
	loader := NewLoader("any")
	loader.SetFileReader(func(string) ([]byte, error) {
		return []byte(fmt.Sprintf(`{
  "language": "cn",
  "authEncrypt": "true",
  "localDea": "intl",
  "nonce": "ZGF0YXR1cm4",
  "warning": "true",
  "profiles": [
    {
      "name": "default",
      "mode": "AKSK",
      "accessKeyId": "%s",
      "secretAccessKey": "%s",
      "region": "cn-north-7"
    }
  ]
}`, randomCipherText(), randomCipherText())), nil
	})
	cfg, err := loader.Load()
	assert.Nil(t, err)
	if err != nil {
		return
	}
	assert.True(t, cfg.LegacyEncrypted)
	assert.True(t, cfg.IsLegacyEncrypted())
}

// TestIsLegacyEncrypted 验证 configuration.IsLegacyEncrypted 行为
func TestIsLegacyEncrypted(t *testing.T) {
	var nilCfg *configuration
	assert.False(t, nilCfg.IsLegacyEncrypted())

	c := &configuration{LegacyEncrypted: true}
	assert.True(t, c.IsLegacyEncrypted())

	c = &configuration{LegacyEncrypted: false}
	assert.False(t, c.IsLegacyEncrypted())
}

// TestProfileIsLegacyEncryptedConfig 验证 Profile.IsLegacyEncryptedConfig 行为
func TestProfileIsLegacyEncryptedConfig(t *testing.T) {
	p := &Profile{}
	assert.False(t, p.IsLegacyEncryptedConfig())

	p.SetConfiguration(&configuration{LegacyEncrypted: true})
	assert.True(t, p.IsLegacyEncryptedConfig())

	p.SetConfiguration(&configuration{LegacyEncrypted: false})
	assert.False(t, p.IsLegacyEncryptedConfig())
}
