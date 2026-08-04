// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package config

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/crypto/v2"
	"hwcloudcli/securekey"
)

const (
	testAK           = "test-ak-placeholder"
	testSK           = "test-sk-placeholder"
	testShortAK      = "test-ak"
	testShortSK      = "test-sk"
	testPlaintext    = "test-plaintext"
	testPlaintextSM4 = "test-plaintext-sm4"
)

func generateTestPassword() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

func newTestV2ConfigManager(t *testing.T) (*V2ConfigManager, string) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")
	extConfigPath := filepath.Join(tmpDir, "config_ext.json")
	backend := newMockKeychainBackendForV2()
	mgr := NewV2ConfigManagerWithBackend(configPath, extConfigPath, backend)
	return mgr, configPath
}

type mockKeychainBackendForV2 struct {
	store map[string]string
}

func newMockKeychainBackendForV2() *mockKeychainBackendForV2 {
	return &mockKeychainBackendForV2{store: make(map[string]string)}
}

func (m *mockKeychainBackendForV2) key(service, user string) string {
	return service + ":" + user
}

func (m *mockKeychainBackendForV2) Get(service, user string) (string, error) {
	val, ok := m.store[m.key(service, user)]
	if !ok {
		return "", errMockNotFound
	}
	return val, nil
}

func (m *mockKeychainBackendForV2) Set(service, user, password string) error {
	m.store[m.key(service, user)] = password
	return nil
}

func (m *mockKeychainBackendForV2) Delete(service, user string) error {
	delete(m.store, m.key(service, user))
	return nil
}

var errMockNotFound = &mockError{"mock: key not found"}

type mockError struct{ msg string }

func (e *mockError) Error() string { return e.msg }

// TestV2InitKeyringMode 验证 keyring 模式下 V2 配置初始化生成正确的配置文件
func TestV2InitKeyringMode(t *testing.T) {
	mgr, configPath := newTestV2ConfigManager(t)

	err := mgr.Init(InitParams{
		AccessKeyId:     testAK,
		SecretAccessKey: testSK,
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: securekey.MasterKeySourceKeyring,
	})
	assert.Nil(t, err)
	assert.FileExists(t, configPath)

	data, err := os.ReadFile(configPath)
	assert.Nil(t, err)
	assert.Contains(t, string(data), `"configVersion"`)
	assert.Contains(t, string(data), `"2"`)
	assert.Contains(t, string(data), `"keyring"`)
	assert.Contains(t, string(data), `"crypter"`)
}

// TestV2InitMasterPasswordMode 验证 masterPassword 模式下 V2 配置初始化包含密码派生参数
func TestV2InitMasterPasswordMode(t *testing.T) {
	mgr, configPath := newTestV2ConfigManager(t)
	pwd := generateTestPassword()

	err := mgr.Init(InitParams{
		AccessKeyId:     testAK,
		SecretAccessKey: testSK,
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: securekey.MasterKeySourceMasterPassword,
		MasterPassword:  pwd,
	})
	assert.Nil(t, err)
	assert.FileExists(t, configPath)

	data, err := os.ReadFile(configPath)
	assert.Nil(t, err)
	assert.Contains(t, string(data), `"masterPassword"`)
	assert.Contains(t, string(data), `"masterPasswordParams"`)
	assert.Contains(t, string(data), `"salt"`)
}

// TestV2LoadKeyringMode 验证 keyring 模式下 V2 配置正确加载并解密 CryptKey
func TestV2LoadKeyringMode(t *testing.T) {
	mgr, _ := newTestV2ConfigManager(t)

	err := mgr.Init(InitParams{
		AccessKeyId:     testAK,
		SecretAccessKey: testSK,
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: securekey.MasterKeySourceKeyring,
	})
	assert.Nil(t, err)

	result, err := mgr.Load(nil)
	assert.Nil(t, err)
	assert.NotNil(t, result.Config)
	assert.Equal(t, "2", result.Config.ConfigVersion)
	assert.Equal(t, securekey.MasterKeyLen, len(result.CryptKey))
}

// TestV2LoadMasterPasswordMode 验证 masterPassword 模式下 V2 配置用密码正确加载
func TestV2LoadMasterPasswordMode(t *testing.T) {
	mgr, _ := newTestV2ConfigManager(t)
	pwd := generateTestPassword()

	err := mgr.Init(InitParams{
		AccessKeyId:     testAK,
		SecretAccessKey: testSK,
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: securekey.MasterKeySourceMasterPassword,
		MasterPassword:  pwd,
	})
	assert.Nil(t, err)

	result, err := mgr.Load([]byte(pwd))
	assert.Nil(t, err)
	assert.NotNil(t, result.Config)
	assert.Equal(t, securekey.MasterKeyLen, len(result.CryptKey))
}

// TestV2LoadWrongPassword 验证错误密码加载 V2 配置时返回错误
func TestV2LoadWrongPassword(t *testing.T) {
	mgr, _ := newTestV2ConfigManager(t)
	correctPwd := generateTestPassword()
	wrongPwd := generateTestPassword()

	err := mgr.Init(InitParams{
		AccessKeyId:     testAK,
		SecretAccessKey: testSK,
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: securekey.MasterKeySourceMasterPassword,
		MasterPassword:  correctPwd,
	})
	assert.Nil(t, err)

	_, err = mgr.Load([]byte(wrongPwd))
	assert.NotNil(t, err)
}

// TestV2EncryptDecryptCredential 验证 AES-256-GCM 下凭据加密解密往返
func TestV2EncryptDecryptCredential(t *testing.T) {
	mgr, _ := newTestV2ConfigManager(t)

	cryptKey, _ := v2.GenerateCryptKey(v2.AlgorithmAES256GCM)
	plaintext := []byte(testPlaintext)

	encrypted, err := mgr.EncryptCredential(plaintext, cryptKey, v2.AlgorithmAES256GCM)
	assert.Nil(t, err)
	assert.NotEqual(t, plaintext, encrypted)

	decrypted, err := mgr.DecryptCredential(encrypted, cryptKey, v2.AlgorithmAES256GCM)
	assert.Nil(t, err)
	assert.Equal(t, plaintext, decrypted)
}

// TestV2EncryptDecryptCredentialSM4 验证 SM4-128-GCM 下凭据加密解密往返
func TestV2EncryptDecryptCredentialSM4(t *testing.T) {
	mgr, _ := newTestV2ConfigManager(t)

	cryptKey, _ := v2.GenerateCryptKey(v2.AlgorithmSM4128GCM)
	plaintext := []byte(testPlaintextSM4)

	encrypted, err := mgr.EncryptCredential(plaintext, cryptKey, v2.AlgorithmSM4128GCM)
	assert.Nil(t, err)

	decrypted, err := mgr.DecryptCredential(encrypted, cryptKey, v2.AlgorithmSM4128GCM)
	assert.Nil(t, err)
	assert.Equal(t, plaintext, decrypted)
}

// TestV2Save 验证 V2 配置修改后保存并重新加载的一致性
func TestV2Save(t *testing.T) {
	mgr, _ := newTestV2ConfigManager(t)

	err := mgr.Init(InitParams{
		AccessKeyId:     testAK,
		SecretAccessKey: testSK,
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: securekey.MasterKeySourceKeyring,
	})
	assert.Nil(t, err)

	result, err := mgr.Load(nil)
	assert.Nil(t, err)

	masterKey, err := mgr.masterKeyMgr.LoadFromKeychain()
	assert.Nil(t, err)

	result.Config.Offline = "on"
	err = mgr.Save(result.Config, result.CryptKey, masterKey)
	assert.Nil(t, err)

	result2, err := mgr.Load(nil)
	assert.Nil(t, err)
	assert.Equal(t, "on", result2.Config.Offline)
}

// TestV2InitAndDecryptAKSK 验证 V2 配置初始化后 AK/SK 能正确解密还原
func TestV2InitAndDecryptAKSK(t *testing.T) {
	mgr, _ := newTestV2ConfigManager(t)

	ak := testAK
	sk := testSK

	err := mgr.Init(InitParams{
		AccessKeyId:     ak,
		SecretAccessKey: sk,
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: securekey.MasterKeySourceKeyring,
	})
	assert.Nil(t, err)

	result, err := mgr.Load(nil)
	assert.Nil(t, err)

	decryptedAK, err := mgr.DecryptCredential(
		result.Config.Profiles[0].AccessKeyId,
		result.CryptKey,
		v2.AlgorithmAES256GCM,
	)
	assert.Nil(t, err)
	assert.Equal(t, ak, string(decryptedAK))

	decryptedSK, err := mgr.DecryptCredential(
		result.Config.Profiles[0].SecretAccessKey,
		result.CryptKey,
		v2.AlgorithmAES256GCM,
	)
	assert.Nil(t, err)
	assert.Equal(t, sk, string(decryptedSK))
}

// TestV2InitSM4Algorithm 验证 SM4 算法初始化后配置中 EncryptAlgorithm 字段正确
func TestV2InitSM4Algorithm(t *testing.T) {
	mgr, _ := newTestV2ConfigManager(t)

	err := mgr.Init(InitParams{
		AccessKeyId:     testAK,
		SecretAccessKey: testSK,
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmSM4128GCM,
		MasterKeySource: securekey.MasterKeySourceKeyring,
	})
	assert.Nil(t, err)

	result, err := mgr.Load(nil)
	assert.Nil(t, err)
	assert.Equal(t, "SM4-128-GCM", result.Config.EncryptAlgorithm)
}

// TestV2CrypterIsBase64 验证配置中的 crypter 字段是合法 base64 编码
func TestV2CrypterIsBase64(t *testing.T) {
	mgr, _ := newTestV2ConfigManager(t)

	err := mgr.Init(InitParams{
		AccessKeyId:     testShortAK,
		SecretAccessKey: testShortSK,
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: securekey.MasterKeySourceKeyring,
	})
	assert.Nil(t, err)

	result, err := mgr.Load(nil)
	assert.Nil(t, err)

	_, err = base64.StdEncoding.DecodeString(result.Config.Crypter)
	assert.Nil(t, err, "crypter should be valid base64")
}

// TestV2LoadConfigNotFound 验证配置文件不存在时 Load 返回错误
func TestV2LoadConfigNotFound(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "nonexistent.json")
	extConfigPath := filepath.Join(tmpDir, "nonexistent_ext.json")
	mgr := NewV2ConfigManagerWithBackend(configPath, extConfigPath, newMockKeychainBackendForV2())

	_, err := mgr.Load(nil)
	assert.NotNil(t, err)
}
