// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package config

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestV2ConfigParse 验证 V2 配置 JSON 基本字段的正确解析
func TestV2ConfigParse(t *testing.T) {
	jsonData := `{
  "configVersion": "2",
  "masterKeySource": "keyring",
  "encryptAlgorithm": "AES-256-GCM"
}`

	loader := &LoaderV2{
		fileReader: func(path string) ([]byte, error) {
			return []byte(jsonData), nil
		},
	}

	cfg, err := loader.Load()
	assert.Nil(t, err)
	assert.Equal(t, "2", cfg.ConfigVersion)
	assert.Equal(t, "keyring", cfg.MasterKeySource)
	assert.Equal(t, "AES-256-GCM", cfg.EncryptAlgorithm)
}

// TestV2VersionValidation 验证版本号和 masterKeySource 的校验逻辑（合法/非法版本、非法来源）
func TestV2VersionValidation(t *testing.T) {
	testCases := []struct {
		name        string
		configJSON  string
		expectError error
	}{
		{
			name: "valid v2 config",
			configJSON: `{
				"configVersion": "2",
				"masterKeySource": "keyring"
			}`,
			expectError: nil,
		},
		{
			name: "v1 config should error",
			configJSON: `{
				"configVersion": "1",
				"masterKeySource": "keyring"
			}`,
			expectError: ErrV2IncompatibleVersionError,
		},
		{
			name: "empty version should error",
			configJSON: `{
				"configVersion": "",
				"masterKeySource": "keyring"
			}`,
			expectError: ErrV2IncompatibleVersionError,
		},
		{
			name: "invalid masterKeySource",
			configJSON: `{
				"configVersion": "2",
				"masterKeySource": "invalid"
			}`,
			expectError: ErrV2InvalidMasterKeySourceError,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			loader := &LoaderV2{
				fileReader: func(path string) ([]byte, error) {
					return []byte(tc.configJSON), nil
				},
			}

			_, err := loader.Load()
			if tc.expectError != nil {
				assert.ErrorIs(t, err, tc.expectError)
			} else {
				assert.Nil(t, err)
			}
		})
	}
}

// TestV2MasterPasswordSource 验证 masterPassword 来源的配置正确解析
func TestV2MasterPasswordSource(t *testing.T) {
	jsonData := `{
		"configVersion": "2",
		"masterKeySource": "masterPassword"
	}`

	loader := &LoaderV2{
		fileReader: func(path string) ([]byte, error) {
			return []byte(jsonData), nil
		},
	}

	cfg, err := loader.Load()
	assert.Nil(t, err)
	assert.Equal(t, "masterPassword", cfg.MasterKeySource)
}

// TestV2InvalidJSON 验证非法 JSON 格式时返回解析错误
func TestV2InvalidJSON(t *testing.T) {
	invalidJSON := `{invalid json}`

	loader := &LoaderV2{
		fileReader: func(path string) ([]byte, error) {
			return []byte(invalidJSON), nil
		},
	}

	_, err := loader.Load()
	assert.NotNil(t, err)
}

// TestV2ConfigFullFields 验证包含所有字段的完整 V2 配置 JSON 能正确解析（密文为测试占位符）
func TestV2ConfigFullFields(t *testing.T) {
	jsonData := `{
		"configVersion": "2",
		"localDea": "intl",
		"crypter": "U3F3xK==",
		"masterKeySource": "keyring",
		"encryptAlgorithm": "AES-256-GCM",
		"language": "zh-cn",
		"offline": "off",
		"current": "default",
		"profiles": [
			{
				"name": "default",
				"mode": "aksk",
				"accessKeyId": "RndOM==",
				"secretAccessKey": "Xk9Pa==",
				"securityToken": "",
				"region": "cn-north-4"
			}
		]
	}`

	loader := &LoaderV2{
		fileReader: func(path string) ([]byte, error) {
			return []byte(jsonData), nil
		},
	}

	cfg, err := loader.Load()
	assert.Nil(t, err)
	assert.Equal(t, "2", cfg.ConfigVersion)
	assert.Equal(t, "intl", cfg.LocalDea)
	assert.Equal(t, "U3F3xK==", cfg.Crypter)
	assert.Equal(t, "keyring", cfg.MasterKeySource)
	assert.Equal(t, "AES-256-GCM", cfg.EncryptAlgorithm)
	assert.Equal(t, "zh-cn", cfg.Language)
	assert.Equal(t, "off", cfg.Offline)
	assert.Equal(t, "default", cfg.Current)
	assert.Len(t, cfg.Profiles, 1)
	assert.Equal(t, "default", cfg.Profiles[0].Name)
	assert.Equal(t, "aksk", cfg.Profiles[0].Mode)
	assert.Equal(t, SecureBytes("RndOM=="), cfg.Profiles[0].AccessKeyId)
	assert.Equal(t, SecureBytes("Xk9Pa=="), cfg.Profiles[0].SecretAccessKey)
	assert.Equal(t, "cn-north-4", cfg.Profiles[0].Region)
}

// TestV2ConfigMasterPasswordParams 验证 masterPasswordParams（Argon2id 参数）的正确解析
func TestV2ConfigMasterPasswordParams(t *testing.T) {
	jsonData := `{
		"configVersion": "2",
		"masterKeySource": "masterPassword",
		"masterPasswordParams": {
			"salt": "abc123",
			"time": 3,
			"memory": 65536,
			"threads": 4
		}
	}`

	loader := &LoaderV2{
		fileReader: func(path string) ([]byte, error) {
			return []byte(jsonData), nil
		},
	}

	cfg, err := loader.Load()
	assert.Nil(t, err)
	assert.NotNil(t, cfg.MasterPasswordParams)
	assert.Equal(t, "abc123", cfg.MasterPasswordParams.Salt)
	assert.Equal(t, 3, cfg.MasterPasswordParams.Time)
	assert.Equal(t, 65536, cfg.MasterPasswordParams.Memory)
	assert.Equal(t, 4, cfg.MasterPasswordParams.Threads)
}

// TestV2InvalidEncryptAlgorithm 验证不支持的加密算法返回错误
func TestV2InvalidEncryptAlgorithm(t *testing.T) {
	jsonData := `{
		"configVersion": "2",
		"masterKeySource": "keyring",
		"encryptAlgorithm": "DES-CBC"
	}`

	loader := &LoaderV2{
		fileReader: func(path string) ([]byte, error) {
			return []byte(jsonData), nil
		},
	}

	_, err := loader.Load()
	assert.NotNil(t, err)
	assert.ErrorIs(t, err, ErrV2InvalidEncryptAlgorithm)
}

// TestV2EmptyEncryptAlgorithm 验证未指定加密算法时字段为空（由 Init 阶段设默认值）
func TestV2EmptyEncryptAlgorithm(t *testing.T) {
	jsonData := `{
		"configVersion": "2",
		"masterKeySource": "keyring"
	}`

	loader := &LoaderV2{
		fileReader: func(path string) ([]byte, error) {
			return []byte(jsonData), nil
		},
	}

	cfg, err := loader.Load()
	assert.Nil(t, err)
	assert.Equal(t, "", cfg.EncryptAlgorithm)
}
