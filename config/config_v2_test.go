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

	"hwcloudcli/common"
	"hwcloudcli/crypto/v2"
	"hwcloudcli/securekey"
	"hwcloudcli/util"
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
		AccessKeyId:     SecureBytes(testAK),
		SecretAccessKey: SecureBytes(testSK),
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
		AccessKeyId:     SecureBytes(testAK),
		SecretAccessKey: SecureBytes(testSK),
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
		AccessKeyId:     SecureBytes(testAK),
		SecretAccessKey: SecureBytes(testSK),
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
		AccessKeyId:     SecureBytes(testAK),
		SecretAccessKey: SecureBytes(testSK),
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
		AccessKeyId:     SecureBytes(testAK),
		SecretAccessKey: SecureBytes(testSK),
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: securekey.MasterKeySourceMasterPassword,
		MasterPassword:  correctPwd,
	})
	assert.Nil(t, err)

	_, err = mgr.Load([]byte(wrongPwd))
	assert.NotNil(t, err)
	assert.True(t, IsCrypterBrokenError(err))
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
		AccessKeyId:     SecureBytes(testAK),
		SecretAccessKey: SecureBytes(testSK),
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: securekey.MasterKeySourceKeyring,
	})
	assert.Nil(t, err)

	result, err := mgr.Load(nil)
	assert.Nil(t, err)

	masterKey, err := mgr.masterKeyMgr.LoadFromKeychain()
	assert.Nil(t, err)

	result.Config.Language = "en"
	err = mgr.Save(result.Config, result.CryptKey, masterKey)
	assert.Nil(t, err)

	result2, err := mgr.Load(nil)
	assert.Nil(t, err)
	assert.Equal(t, "en", result2.Config.Language)
}

// TestV2InitAndDecryptAKSK 验证 V2 配置初始化后 AK/SK 能正确解密还原
func TestV2InitAndDecryptAKSK(t *testing.T) {
	mgr, _ := newTestV2ConfigManager(t)

	ak := testAK
	sk := testSK

	err := mgr.Init(InitParams{
		AccessKeyId:     SecureBytes(ak),
		SecretAccessKey: SecureBytes(sk),
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: securekey.MasterKeySourceKeyring,
	})
	assert.Nil(t, err)

	result, err := mgr.Load(nil)
	assert.Nil(t, err)

	decryptedAK, err := mgr.DecryptCredential(
		string(result.Config.Profiles[0].AccessKeyId),
		result.CryptKey,
		v2.AlgorithmAES256GCM,
	)
	assert.Nil(t, err)
	assert.Equal(t, ak, string(decryptedAK))

	decryptedSK, err := mgr.DecryptCredential(
		string(result.Config.Profiles[0].SecretAccessKey),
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
		AccessKeyId:     SecureBytes(testAK),
		SecretAccessKey: SecureBytes(testSK),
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
		AccessKeyId:     SecureBytes(testShortAK),
		SecretAccessKey: SecureBytes(testShortSK),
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

// TestV2LoadKeychainNotFound 验证 keychain 中 MasterKey 丢失时 Load 返回不可恢复错误
func TestV2LoadKeychainNotFound(t *testing.T) {
	mgr, _ := newTestV2ConfigManager(t)

	err := mgr.Init(InitParams{
		AccessKeyId:     SecureBytes(testAK),
		SecretAccessKey: SecureBytes(testSK),
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: securekey.MasterKeySourceKeyring,
	})
	assert.Nil(t, err)

	_ = mgr.GetMasterKeyManager().Delete()

	_, err = mgr.Load(nil)
	assert.NotNil(t, err)
	assert.True(t, IsKeychainNotFoundError(err))
	assert.True(t, IsUnrecoverableError(err, securekey.MasterKeySourceKeyring))
}

// TestV2LoadKeychainCorrupted 验证 keychain 中 MasterKey 数据损坏时 Load 返回不可恢复错误
func TestV2LoadKeychainCorrupted(t *testing.T) {
	backend := newMockKeychainBackendForV2()
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")
	extConfigPath := filepath.Join(tmpDir, "config_ext.json")
	mgr := NewV2ConfigManagerWithBackend(configPath, extConfigPath, backend)

	err := mgr.Init(InitParams{
		AccessKeyId:     SecureBytes(testAK),
		SecretAccessKey: SecureBytes(testSK),
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: securekey.MasterKeySourceKeyring,
	})
	assert.Nil(t, err)

	backend.store[securekey.KeyringService+":"+securekey.KeyringUser] = "not-valid-base64!!!"

	_, err = mgr.Load(nil)
	assert.NotNil(t, err)
	assert.True(t, IsKeychainNotFoundError(err))
	assert.True(t, IsUnrecoverableError(err, securekey.MasterKeySourceKeyring))
}

// TestV2LoadCrypterBrokenKeyring 验证 MasterKey 与 CryptKey 不匹配时 Load 返回 CrypterBroken 不可恢复错误
func TestV2LoadCrypterBrokenKeyring(t *testing.T) {
	backend := newMockKeychainBackendForV2()
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "config.json")
	extConfigPath := filepath.Join(tmpDir, "config_ext.json")
	mgr := NewV2ConfigManagerWithBackend(configPath, extConfigPath, backend)

	err := mgr.Init(InitParams{
		AccessKeyId:     SecureBytes(testAK),
		SecretAccessKey: SecureBytes(testSK),
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: securekey.MasterKeySourceKeyring,
	})
	assert.Nil(t, err)

	_ = mgr.GetMasterKeyManager().Delete()
	newKey, _ := mgr.GetMasterKeyManager().Generate()
	_ = mgr.GetMasterKeyManager().Persist(newKey)

	_, err = mgr.Load(nil)
	assert.NotNil(t, err)
	assert.True(t, IsCrypterBrokenError(err))
	assert.True(t, IsUnrecoverableError(err, securekey.MasterKeySourceKeyring))
}

// TestV2LoadPasswordRequired 验证 masterPassword 模式下未提供密码时返回可恢复错误（非不可恢复）
func TestV2LoadPasswordRequired(t *testing.T) {
	mgr, _ := newTestV2ConfigManager(t)
	pwd := generateTestPassword()

	err := mgr.Init(InitParams{
		AccessKeyId:     SecureBytes(testAK),
		SecretAccessKey: SecureBytes(testSK),
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: securekey.MasterKeySourceMasterPassword,
		MasterPassword:  pwd,
	})
	assert.Nil(t, err)

	_, err = mgr.Load(nil)
	assert.NotNil(t, err)
	assert.True(t, IsPasswordRequiredError(err))
	assert.False(t, IsUnrecoverableError(err, securekey.MasterKeySourceMasterPassword))
}

// TestV2LoadWrongPasswordCrypterBroken 验证 masterPassword 模式下错误密码返回 CrypterBroken 可恢复错误（非不可恢复）
func TestV2LoadWrongPasswordCrypterBroken(t *testing.T) {
	mgr, _ := newTestV2ConfigManager(t)
	correctPwd := generateTestPassword()
	wrongPwd := generateTestPassword()

	err := mgr.Init(InitParams{
		AccessKeyId:     SecureBytes(testAK),
		SecretAccessKey: SecureBytes(testSK),
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: securekey.MasterKeySourceMasterPassword,
		MasterPassword:  correctPwd,
	})
	assert.Nil(t, err)

	_, err = mgr.Load([]byte(wrongPwd))
	assert.NotNil(t, err)
	assert.True(t, IsCrypterBrokenError(err))
	assert.False(t, IsUnrecoverableError(err, securekey.MasterKeySourceMasterPassword))
}

// TestV2IsUnrecoverableError 验证 IsUnrecoverableError 对各类错误的判定逻辑（keyring vs masterPassword 来源差异）
func TestV2IsUnrecoverableError(t *testing.T) {
	assert.True(t, IsUnrecoverableError(securekey.ErrMasterKeyNotFound, securekey.MasterKeySourceKeyring))
	assert.True(t, IsUnrecoverableError(securekey.ErrInvalidMasterKey, securekey.MasterKeySourceKeyring))
	assert.True(t, IsUnrecoverableError(ErrV2CrypterBroken, securekey.MasterKeySourceKeyring))
	assert.False(t, IsUnrecoverableError(securekey.ErrPasswordRequired, securekey.MasterKeySourceMasterPassword))
	assert.False(t, IsUnrecoverableError(ErrV2CrypterBroken, securekey.MasterKeySourceMasterPassword))
	assert.False(t, IsUnrecoverableError(securekey.ErrMasterKeyNotFound, securekey.MasterKeySourceMasterPassword))
}

// --- 集成单元测试：loadV2ConfigurationWithMgr 恢复流程 ---

// setupV2TestPaths 将 common 路径变量指向 tmpDir，返回还原函数
func setupV2TestPaths(t *testing.T, tmpDir string) func() {
	oldConfig := common.ConfigPath
	oldExt := common.ConfigExtPath
	oldUnrec := common.ConfigUnrecoverablePath
	oldExtUnrec := common.ConfigExtUnrecoverablePath

	common.ConfigPath = filepath.Join(tmpDir, "config.json")
	common.ConfigExtPath = filepath.Join(tmpDir, "config_ext.json")
	common.ConfigUnrecoverablePath = filepath.Join(tmpDir, "config_unrecoverable.json")
	common.ConfigExtUnrecoverablePath = filepath.Join(tmpDir, "config_ext_unrecoverable.json")

	return func() {
		common.ConfigPath = oldConfig
		common.ConfigExtPath = oldExt
		common.ConfigUnrecoverablePath = oldUnrec
		common.ConfigExtUnrecoverablePath = oldExtUnrec
	}
}

// initV2ForTest 用 mock backend 在 tmpDir 中初始化 V2 配置
func initV2ForTest(t *testing.T, tmpDir string, backend *mockKeychainBackendForV2, source string, password string) *V2ConfigManager {
	mgr := NewV2ConfigManagerWithBackend(
		filepath.Join(tmpDir, "config.json"),
		filepath.Join(tmpDir, "config_ext.json"),
		backend,
	)
	err := mgr.Init(InitParams{
		AccessKeyId:     SecureBytes(testAK),
		SecretAccessKey: SecureBytes(testSK),
		Region:          "cn-north-4",
		Algorithm:       v2.AlgorithmAES256GCM,
		MasterKeySource: source,
		MasterPassword:  password,
	})
	assert.Nil(t, err)
	return mgr
}

// TestLoadV2_KeychainNotFound_BackupAndCleanup 验证 keychain 丢失时备份配置文件并清理 keychain
func TestLoadV2_KeychainNotFound_BackupAndCleanup(t *testing.T) {
	tmpDir := t.TempDir()
	restore := setupV2TestPaths(t, tmpDir)
	defer restore()

	backend := newMockKeychainBackendForV2()
	mgr := initV2ForTest(t, tmpDir, backend, securekey.MasterKeySourceKeyring, "")
	assert.FileExists(t, common.ConfigPath)

	_ = backend.Delete(securekey.KeyringService, securekey.KeyringUser)

	conf := &Conf{}
	conf.loadV2ConfigurationWithMgr(mgr)

	assert.NotNil(t, conf.GetErr)
	assert.NoFileExists(t, common.ConfigPath)
	assert.FileExists(t, common.ConfigUnrecoverablePath)

	_, keychainErr := backend.Get(securekey.KeyringService, securekey.KeyringUser)
	assert.NotNil(t, keychainErr)
}

// TestLoadV2_KeychainCorrupted_BackupAndCleanup 验证 keychain 数据损坏时备份配置文件并清理 keychain
func TestLoadV2_KeychainCorrupted_BackupAndCleanup(t *testing.T) {
	tmpDir := t.TempDir()
	restore := setupV2TestPaths(t, tmpDir)
	defer restore()

	backend := newMockKeychainBackendForV2()
	mgr := initV2ForTest(t, tmpDir, backend, securekey.MasterKeySourceKeyring, "")

	backend.store[securekey.KeyringService+":"+securekey.KeyringUser] = "not-valid-base64!!!"

	conf := &Conf{}
	conf.loadV2ConfigurationWithMgr(mgr)

	assert.NotNil(t, conf.GetErr)
	assert.NoFileExists(t, common.ConfigPath)
	assert.FileExists(t, common.ConfigUnrecoverablePath)
}

// TestLoadV2_CrypterBrokenKeyring_BackupAndCleanup 验证 Crypter 损坏时备份配置文件并清理 keychain
func TestLoadV2_CrypterBrokenKeyring_BackupAndCleanup(t *testing.T) {
	tmpDir := t.TempDir()
	restore := setupV2TestPaths(t, tmpDir)
	defer restore()

	backend := newMockKeychainBackendForV2()
	mgr := initV2ForTest(t, tmpDir, backend, securekey.MasterKeySourceKeyring, "")

	_ = mgr.GetMasterKeyManager().Delete()
	newKey, _ := mgr.GetMasterKeyManager().Generate()
	_ = mgr.GetMasterKeyManager().Persist(newKey)

	conf := &Conf{}
	conf.loadV2ConfigurationWithMgr(mgr)

	assert.NotNil(t, conf.GetErr)
	assert.NoFileExists(t, common.ConfigPath)
	assert.FileExists(t, common.ConfigUnrecoverablePath)
}

// TestLoadV2_PasswordRequired_NonInteractive 验证非交互模式下密码缺失时不备份不清理（可恢复场景）
func TestLoadV2_PasswordRequired_NonInteractive(t *testing.T) {
	tmpDir := t.TempDir()
	restore := setupV2TestPaths(t, tmpDir)
	defer restore()

	backend := newMockKeychainBackendForV2()
	mgr := initV2ForTest(t, tmpDir, backend, securekey.MasterKeySourceMasterPassword, generateTestPassword())

	oldInteractive := util.InteractiveMode
	util.InteractiveMode = false
	defer func() { util.InteractiveMode = oldInteractive }()

	conf := &Conf{}
	conf.loadV2ConfigurationWithMgr(mgr)

	assert.NotNil(t, conf.GetErr)
	assert.FileExists(t, common.ConfigPath)
	assert.NoFileExists(t, common.ConfigUnrecoverablePath)
}

// TestLoadV2_NormalSuccess 验证正常场景下 V2 配置成功加载且不触发备份/清理
func TestLoadV2_NormalSuccess(t *testing.T) {
	tmpDir := t.TempDir()
	restore := setupV2TestPaths(t, tmpDir)
	defer restore()

	backend := newMockKeychainBackendForV2()
	mgr := initV2ForTest(t, tmpDir, backend, securekey.MasterKeySourceKeyring, "")

	conf := &Conf{}
	conf.loadV2ConfigurationWithMgr(mgr)

	assert.Nil(t, conf.GetErr)
	assert.NotNil(t, conf.Configuration)
	assert.True(t, conf.Configuration.isV2Active())
	assert.FileExists(t, common.ConfigPath)
	assert.NoFileExists(t, common.ConfigUnrecoverablePath)
}

// --- backupFile 单元测试 ---

// TestBackupFile_TimestampOnConflict 验证目标备份文件已存在时使用时间戳重命名旧备份
func TestBackupFile_TimestampOnConflict(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "config.json")
	dst := filepath.Join(tmpDir, "config_unrecoverable.json")

	err := os.WriteFile(src, []byte("current"), 0600)
	assert.Nil(t, err)
	err = os.WriteFile(dst, []byte("old-backup"), 0600)
	assert.Nil(t, err)

	ok, _ := backupFile(src, dst)
	assert.True(t, ok)

	assert.FileExists(t, src)

	matches, err := filepath.Glob(filepath.Join(tmpDir, "config_unrecoverable_*.json"))
	assert.Nil(t, err)
	assert.Len(t, matches, 1)

	data, err := os.ReadFile(dst)
	assert.Nil(t, err)
	assert.Equal(t, "old-backup", string(data))
}

// TestBackupFile_SrcNotExist_NoOp 验证源文件不存在时 backupFile 为空操作并返回 true
func TestBackupFile_SrcNotExist_NoOp(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "nonexistent.json")
	dst := filepath.Join(tmpDir, "backup.json")

	ok, _ := backupFile(src, dst)
	assert.True(t, ok)

	assert.NoFileExists(t, src)
	assert.NoFileExists(t, dst)
}

// TestBackupFile_NoConflict 验证目标不存在时直接拷贝源文件到备份路径
func TestBackupFile_NoConflict(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "config.json")
	dst := filepath.Join(tmpDir, "config_unrecoverable.json")

	err := os.WriteFile(src, []byte("current"), 0600)
	assert.Nil(t, err)

	ok, _ := backupFile(src, dst)
	assert.True(t, ok)

	assert.FileExists(t, src)

	data, err := os.ReadFile(dst)
	assert.Nil(t, err)
	assert.Equal(t, "current", string(data))
}

// --- 边界路径测试 ---

// TestLoadV2_MalformedConfig_ParseError 验证配置 JSON 缺失必要字段时返回解析错误，不触发备份
func TestLoadV2_MalformedConfig_ParseError(t *testing.T) {
	tmpDir := t.TempDir()
	restore := setupV2TestPaths(t, tmpDir)
	defer restore()

	err := os.WriteFile(common.ConfigPath, []byte(`{"configVersion":"2"}`), 0600)
	assert.Nil(t, err)

	backend := newMockKeychainBackendForV2()
	mgr := NewV2ConfigManagerWithBackend(common.ConfigPath, common.ConfigExtPath, backend)

	conf := &Conf{}
	conf.loadV2ConfigurationWithMgr(mgr)

	assert.NotNil(t, conf.GetErr)
	assert.FileExists(t, common.ConfigPath)
	assert.NoFileExists(t, common.ConfigUnrecoverablePath)
}

// TestLoadV2_CrypterMissing_FallbackError 验证 Crypter 字段缺失时 Load 返回错误，不触发备份
func TestLoadV2_CrypterMissing_FallbackError(t *testing.T) {
	tmpDir := t.TempDir()
	restore := setupV2TestPaths(t, tmpDir)
	defer restore()

	backend := newMockKeychainBackendForV2()
	mgr := initV2ForTest(t, tmpDir, backend, securekey.MasterKeySourceKeyring, "")

	result, err := mgr.Load(nil)
	assert.Nil(t, err)

	result.Config.Crypter = ""
	saver := NewSaverV2(common.ConfigPath)
	err = saver.Save(result.Config)
	assert.Nil(t, err)

	conf := &Conf{}
	conf.loadV2ConfigurationWithMgr(mgr)

	assert.NotNil(t, conf.GetErr)
	assert.FileExists(t, common.ConfigPath)
	assert.NoFileExists(t, common.ConfigUnrecoverablePath)
}

// --- cleanupV2Keychain 单元测试 ---

// TestCleanupV2Keychain_Idempotent 验证重复调用 keychain 清理不会报错（幂等操作）
func TestCleanupV2Keychain_Idempotent(t *testing.T) {
	backend := newMockKeychainBackendForV2()

	cleanupV2KeychainWithBackend(backend)
	cleanupV2KeychainWithBackend(backend)

	_, err := backend.Get(securekey.KeyringService, securekey.KeyringUser)
	assert.NotNil(t, err)
}

// TestCleanupV2Keychain_DeletesExistingEntry 验证 keychain 中存在条目时清理后条目被删除
func TestCleanupV2Keychain_DeletesExistingEntry(t *testing.T) {
	backend := newMockKeychainBackendForV2()
	mgr := securekey.NewMasterKeyManager(backend)
	masterKey, _ := mgr.Generate()
	_ = mgr.Persist(masterKey)

	_, err := backend.Get(securekey.KeyringService, securekey.KeyringUser)
	assert.Nil(t, err)

	cleanupV2KeychainWithBackend(backend)

	_, err = backend.Get(securekey.KeyringService, securekey.KeyringUser)
	assert.NotNil(t, err)
}

// --- 备份失败场景测试 ---

// TestLoadV2_BackupFailed_NoKeychainDelete 验证备份失败时不删除 keychain 条目（防止数据丢失）
func TestLoadV2_BackupFailed_NoKeychainDelete(t *testing.T) {
	tmpDir := t.TempDir()
	restore := setupV2TestPaths(t, tmpDir)
	defer restore()

	backend := newMockKeychainBackendForV2()
	mgr := initV2ForTest(t, tmpDir, backend, securekey.MasterKeySourceKeyring, "")
	assert.FileExists(t, common.ConfigPath)

	_ = mgr.GetMasterKeyManager().Delete()
	newKey, _ := mgr.GetMasterKeyManager().Generate()
	_ = mgr.GetMasterKeyManager().Persist(newKey)

	common.ConfigUnrecoverablePath = filepath.Join(tmpDir, "nonexistent_subdir", "config_unrecoverable.json")
	common.ConfigExtUnrecoverablePath = filepath.Join(tmpDir, "nonexistent_subdir", "config_ext_unrecoverable.json")

	conf := &Conf{}
	conf.loadV2ConfigurationWithMgr(mgr)

	assert.NotNil(t, conf.GetErr)
	assert.FileExists(t, common.ConfigPath)
	assert.NoFileExists(t, common.ConfigUnrecoverablePath)

	_, keychainErr := backend.Get(securekey.KeyringService, securekey.KeyringUser)
	assert.Nil(t, keychainErr, "keychain entry must still exist when backup failed")

	errMsg := conf.GetErr.Error()
	assert.Contains(t, errMsg, common.ConfigPath)
}

// TestBackupFile_CopyFailure 验证目标目录不存在时 backupFile 返回 false 且源文件保留
func TestBackupFile_CopyFailure(t *testing.T) {
	tmpDir := t.TempDir()
	src := filepath.Join(tmpDir, "config.json")
	dst := filepath.Join(tmpDir, "nonexistent_subdir", "config_unrecoverable.json")

	err := os.WriteFile(src, []byte("current"), 0600)
	assert.Nil(t, err)

	ok, _ := backupFile(src, dst)
	assert.False(t, ok)
	assert.FileExists(t, src)
}

// TestBackupUnrecoverableConfig_PartialSuccess_NoDataLoss 验证部分备份失败时原文件不丢失且部分备份被清理
func TestBackupUnrecoverableConfig_PartialSuccess_NoDataLoss(t *testing.T) {
	tmpDir := t.TempDir()
	restore := setupV2TestPaths(t, tmpDir)
	defer restore()

	err := os.WriteFile(common.ConfigPath, []byte("config-data"), 0600)
	assert.Nil(t, err)
	err = os.WriteFile(common.ConfigExtPath, []byte("ext-data"), 0600)
	assert.Nil(t, err)

	common.ConfigUnrecoverablePath = filepath.Join(tmpDir, "config_unrecoverable.json")
	common.ConfigExtUnrecoverablePath = filepath.Join(tmpDir, "nonexistent_subdir", "config_ext_unrecoverable.json")

	ok := backupUnrecoverableConfig()
	assert.False(t, ok)

	assert.FileExists(t, common.ConfigPath, "config.json must still exist (copy, not move)")
	data, err := os.ReadFile(common.ConfigPath)
	assert.Nil(t, err)
	assert.Equal(t, "config-data", string(data))

	assert.FileExists(t, common.ConfigExtPath, "config_ext.json must still exist")
	data, err = os.ReadFile(common.ConfigExtPath)
	assert.Nil(t, err)
	assert.Equal(t, "ext-data", string(data))

	assert.NoFileExists(t, common.ConfigUnrecoverablePath, "partial backup copy must be cleaned up")
}
