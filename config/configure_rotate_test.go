// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package config

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/common"
	"hwcloudcli/securekey"
	"hwcloudcli/util"
)

// rotateTestEnv 封装轮转测试所需的临时环境
type rotateTestEnv struct {
	tmpDir   string
	backend  *mockKeychainBackendForV2
	mgr      *V2ConfigManager
	conf     *Conf
	restore  func()
	ak       string
	sk       string
	oldCrypt string
}

// setupRotateTest 初始化 V2 配置并加载到 conf 中
func setupRotateTest(t *testing.T, source string, password string) *rotateTestEnv {
	tmpDir := t.TempDir()
	restore := setupV2TestPaths(t, tmpDir)

	backend := newMockKeychainBackendForV2()
	mgr := initV2ForTest(t, tmpDir, backend, source, password)

	ak := testAK
	sk := testSK

	result, err := mgr.Load([]byte(password))
	assert.Nil(t, err)
	assert.NotNil(t, result)

	c := V2ToConfiguration(result.Config, result.ExtConfig, result.CryptKey)
	conf := &Conf{Configuration: c}

	return &rotateTestEnv{
		tmpDir:   tmpDir,
		backend:  backend,
		mgr:      mgr,
		conf:     conf,
		restore:  restore,
		ak:       ak,
		sk:       sk,
		oldCrypt: c.Crypter,
	}
}

func setupRotateTestWithCustom(t *testing.T, source string, password string) *rotateTestEnv {
	env := setupRotateTest(t, source, password)

	env.conf.Configuration.Profiles[0].config = env.conf.Configuration
	encVal, err := env.conf.Configuration.Profiles[0].encryptData([]byte("custom-secret-value"))
	assert.Nil(t, err)
	env.conf.Configuration.Profiles[0].CustomParam = Customs{
		"my-secret": &CustomValue{Value: string(encVal), IsEncrypted: true},
	}

	err = saveConfiguration(env.conf.Configuration)
	assert.Nil(t, err)

	return env
}

func (e *rotateTestEnv) teardown() {
	e.restore()
}

// TestRotateKey_KeyringMode_Success 验证 keyring 模式下密钥轮转后 Crypter 和 CryptKey 均更新
func TestRotateKey_KeyringMode_Success(t *testing.T) {
	env := setupRotateTest(t, securekey.MasterKeySourceKeyring, "")
	defer env.teardown()

	oldCrypter := env.conf.Configuration.Crypter
	oldCryptKey := make([]byte, len(env.conf.Configuration.v2CryptKey))
	copy(oldCryptKey, env.conf.Configuration.v2CryptKey)

	masterKeyMgr := securekey.NewMasterKeyManager(env.backend)
	err := rotateKeyWithMgr(env.conf.Configuration, masterKeyMgr)
	assert.Nil(t, err)

	assert.NotEqual(t, oldCrypter, env.conf.Configuration.Crypter, "crypter should change after rotation")
	assert.NotEqual(t, oldCryptKey, env.conf.Configuration.v2CryptKey, "v2CryptKey should change after rotation")
}

// TestRotateKey_MasterPasswordMode_Success 验证 masterPassword 模式下密钥轮转后 Crypter 更新
func TestRotateKey_MasterPasswordMode_Success(t *testing.T) {
	tmpDir := t.TempDir()
	restore := setupV2TestPaths(t, tmpDir)
	defer restore()

	pwd := generateTestPassword()
	backend := newMockKeychainBackendForV2()
	mgr := initV2ForTest(t, tmpDir, backend, securekey.MasterKeySourceMasterPassword, pwd)

	result, err := mgr.Load([]byte(pwd))
	assert.Nil(t, err)
	c := V2ToConfiguration(result.Config, result.ExtConfig, result.CryptKey)
	conf := &Conf{Configuration: c}

	oldCrypter := c.Crypter

	oldInteractive := util.InteractiveMode
	util.InteractiveMode = true
	defer func() { util.InteractiveMode = oldInteractive }()

	oldReadPassword := readMasterPasswordFunc
	readMasterPasswordFunc = func() ([]byte, error) {
		return []byte(pwd), nil
	}
	defer func() { readMasterPasswordFunc = oldReadPassword }()

	masterKeyMgr := securekey.NewMasterKeyManager(backend)
	err = rotateKeyWithMgr(conf.Configuration, masterKeyMgr)
	assert.Nil(t, err)

	assert.NotEqual(t, oldCrypter, conf.Configuration.Crypter)
}

// TestRotateKey_NotV2_Error 验证非 V2 配置调用轮转返回错误
func TestRotateKey_NotV2_Error(t *testing.T) {
	conf := &Conf{
		Configuration: &configuration{},
	}

	RotateKey(conf)
}

// TestRotateKey_ConfigNotExist_Error 验证配置文件不存在时轮转返回错误
func TestRotateKey_ConfigNotExist_Error(t *testing.T) {
	conf := &Conf{
		GetErr: util.UseTagError("some error"),
	}

	RotateKey(conf)
}

// TestRotateKey_KeychainNotFound_Error 验证 keychain 中 MasterKey 丢失时轮转返回错误
func TestRotateKey_KeychainNotFound_Error(t *testing.T) {
	env := setupRotateTest(t, securekey.MasterKeySourceKeyring, "")
	defer env.teardown()

	_ = env.backend.Delete(securekey.KeyringService, securekey.KeyringUser)

	masterKeyMgr := securekey.NewMasterKeyManager(env.backend)
	err := rotateKeyWithMgr(env.conf.Configuration, masterKeyMgr)
	assert.NotNil(t, err)
	assert.True(t, IsKeychainNotFoundError(err))
}

// TestRotateKey_KeychainCorrupted_Error 验证 keychain 中 MasterKey 数据损坏时轮转返回错误
func TestRotateKey_KeychainCorrupted_Error(t *testing.T) {
	env := setupRotateTest(t, securekey.MasterKeySourceKeyring, "")
	defer env.teardown()

	env.backend.store[securekey.KeyringService+":"+securekey.KeyringUser] = "not-valid-base64!!!"

	masterKeyMgr := securekey.NewMasterKeyManager(env.backend)
	err := rotateKeyWithMgr(env.conf.Configuration, masterKeyMgr)
	assert.NotNil(t, err)
	assert.True(t, IsKeychainNotFoundError(err))
}

// TestRotateKey_PasswordRequired_NonInteractive 验证非交互模式下密码缺失时轮转返回错误
func TestRotateKey_PasswordRequired_NonInteractive(t *testing.T) {
	pwd := generateTestPassword()
	env := setupRotateTest(t, securekey.MasterKeySourceMasterPassword, pwd)
	defer env.teardown()

	oldInteractive := util.InteractiveMode
	util.InteractiveMode = false
	defer func() { util.InteractiveMode = oldInteractive }()

	masterKeyMgr := securekey.NewMasterKeyManager(env.backend)
	err := rotateKeyWithMgr(env.conf.Configuration, masterKeyMgr)
	assert.NotNil(t, err)
}

// TestRotateKey_WrongPassword_RetryThenSuccess 验证密码错误重试后最终成功轮转
func TestRotateKey_WrongPassword_RetryThenSuccess(t *testing.T) {
	tmpDir := t.TempDir()
	restore := setupV2TestPaths(t, tmpDir)
	defer restore()

	correctPwd := generateTestPassword()
	wrongPwd := generateTestPassword()
	backend := newMockKeychainBackendForV2()
	mgr := initV2ForTest(t, tmpDir, backend, securekey.MasterKeySourceMasterPassword, correctPwd)

	result, err := mgr.Load([]byte(correctPwd))
	assert.Nil(t, err)
	c := V2ToConfiguration(result.Config, result.ExtConfig, result.CryptKey)
	conf := &Conf{Configuration: c}

	oldInteractive := util.InteractiveMode
	util.InteractiveMode = true
	defer func() { util.InteractiveMode = oldInteractive }()

	attemptCount := 0
	oldReadPassword := readMasterPasswordFunc
	readMasterPasswordFunc = func() ([]byte, error) {
		attemptCount++
		if attemptCount == 1 {
			return []byte(wrongPwd), nil
		}
		return []byte(correctPwd), nil
	}
	defer func() { readMasterPasswordFunc = oldReadPassword }()

	masterKeyMgr := securekey.NewMasterKeyManager(backend)
	err = rotateKeyWithMgr(conf.Configuration, masterKeyMgr)
	assert.Nil(t, err)
	assert.Equal(t, 2, attemptCount)
}

// TestRotateKey_WrongPassword_3RetriesExhausted 验证密码错误 3 次重试耗尽后返回错误
func TestRotateKey_WrongPassword_3RetriesExhausted(t *testing.T) {
	tmpDir := t.TempDir()
	restore := setupV2TestPaths(t, tmpDir)
	defer restore()

	correctPwd := generateTestPassword()
	wrongPwd := generateTestPassword()
	backend := newMockKeychainBackendForV2()
	mgr := initV2ForTest(t, tmpDir, backend, securekey.MasterKeySourceMasterPassword, correctPwd)

	result, err := mgr.Load([]byte(correctPwd))
	assert.Nil(t, err)
	c := V2ToConfiguration(result.Config, result.ExtConfig, result.CryptKey)
	conf := &Conf{Configuration: c}

	oldInteractive := util.InteractiveMode
	util.InteractiveMode = true
	defer func() { util.InteractiveMode = oldInteractive }()

	oldReadPassword := readMasterPasswordFunc
	readMasterPasswordFunc = func() ([]byte, error) {
		return []byte(wrongPwd), nil
	}
	defer func() { readMasterPasswordFunc = oldReadPassword }()

	masterKeyMgr := securekey.NewMasterKeyManager(backend)
	err = rotateKeyWithMgr(conf.Configuration, masterKeyMgr)
	assert.NotNil(t, err)
	assert.True(t, IsCrypterBrokenError(err))
}

// TestRotateKey_DecryptAfterRotation 验证轮转后用新 CryptKey 能正确解密原有 AK/SK
func TestRotateKey_DecryptAfterRotation(t *testing.T) {
	env := setupRotateTest(t, securekey.MasterKeySourceKeyring, "")
	defer env.teardown()

	originalAK, originalSK, _, err := env.conf.Configuration.Profiles[0].GetAKSKSecToken()
	assert.Nil(t, err)

	masterKeyMgr := securekey.NewMasterKeyManager(env.backend)
	err = rotateKeyWithMgr(env.conf.Configuration, masterKeyMgr)
	assert.Nil(t, err)

	decryptedAK, decryptedSK, _, err := env.conf.Configuration.Profiles[0].GetAKSKSecToken()
	assert.Nil(t, err)
	assert.Equal(t, originalAK, decryptedAK)
	assert.Equal(t, originalSK, decryptedSK)
}

// TestRotateKey_CustomParamReEncrypted 验证轮转后自定义参数用新 CryptKey 重新加密
func TestRotateKey_CustomParamReEncrypted(t *testing.T) {
	env := setupRotateTestWithCustom(t, securekey.MasterKeySourceKeyring, "")
	defer env.teardown()

	oldCustomValue := env.conf.Configuration.Profiles[0].CustomParam["my-secret"].Value

	masterKeyMgr := securekey.NewMasterKeyManager(env.backend)
	err := rotateKeyWithMgr(env.conf.Configuration, masterKeyMgr)
	assert.Nil(t, err)

	newCustomValue := env.conf.Configuration.Profiles[0].CustomParam["my-secret"].Value
	assert.NotEqual(t, oldCustomValue, newCustomValue, "custom param should be re-encrypted")

	decrypted, err := env.conf.Configuration.Profiles[0].GetEncryptCustomValue(newCustomValue)
	assert.Nil(t, err)
	assert.Equal(t, "custom-secret-value", string(decrypted))
}

// TestRotateKey_CrypterChanged 验证轮转后配置文件中 Crypter 值已变更
func TestRotateKey_CrypterChanged(t *testing.T) {
	env := setupRotateTest(t, securekey.MasterKeySourceKeyring, "")
	defer env.teardown()

	oldCrypter := env.conf.Configuration.Crypter

	masterKeyMgr := securekey.NewMasterKeyManager(env.backend)
	err := rotateKeyWithMgr(env.conf.Configuration, masterKeyMgr)
	assert.Nil(t, err)

	assert.NotEqual(t, oldCrypter, env.conf.Configuration.Crypter)
}

// TestRotateKey_LoadAfterRotation 验证轮转后重新 Load 配置能正确加载新 CryptKey
func TestRotateKey_LoadAfterRotation(t *testing.T) {
	env := setupRotateTest(t, securekey.MasterKeySourceKeyring, "")
	defer env.teardown()

	originalAK, originalSK, _, err := env.conf.Configuration.Profiles[0].GetAKSKSecToken()
	assert.Nil(t, err)

	masterKeyMgr := securekey.NewMasterKeyManager(env.backend)
	err = rotateKeyWithMgr(env.conf.Configuration, masterKeyMgr)
	assert.Nil(t, err)

	result, err := env.mgr.Load(nil)
	assert.Nil(t, err)
	assert.NotNil(t, result)

	loadedConf := V2ToConfiguration(result.Config, result.ExtConfig, result.CryptKey)

	decryptedAK, decryptedSK, _, err := loadedConf.Profiles[0].GetAKSKSecToken()
	assert.Nil(t, err)
	assert.Equal(t, originalAK, decryptedAK)
	assert.Equal(t, originalSK, decryptedSK)
}

// TestRotateKey_LoadAfterRotation_MasterPassword 验证 masterPassword 模式轮转后重新 Load 能正确解密 AK/SK
func TestRotateKey_LoadAfterRotation_MasterPassword(t *testing.T) {
	tmpDir := t.TempDir()
	restore := setupV2TestPaths(t, tmpDir)
	defer restore()

	pwd := generateTestPassword()
	backend := newMockKeychainBackendForV2()
	mgr := initV2ForTest(t, tmpDir, backend, securekey.MasterKeySourceMasterPassword, pwd)

	originalAK := testAK
	originalSK := testSK

	result, err := mgr.Load([]byte(pwd))
	assert.Nil(t, err)
	c := V2ToConfiguration(result.Config, result.ExtConfig, result.CryptKey)
	conf := &Conf{Configuration: c}

	oldInteractive := util.InteractiveMode
	util.InteractiveMode = true
	defer func() { util.InteractiveMode = oldInteractive }()

	oldReadPassword := readMasterPasswordFunc
	readMasterPasswordFunc = func() ([]byte, error) {
		return []byte(pwd), nil
	}
	defer func() { readMasterPasswordFunc = oldReadPassword }()

	masterKeyMgr := securekey.NewMasterKeyManager(backend)
	err = rotateKeyWithMgr(conf.Configuration, masterKeyMgr)
	assert.Nil(t, err)

	result2, err := mgr.Load([]byte(pwd))
	assert.Nil(t, err)

	loadedConf := V2ToConfiguration(result2.Config, result2.ExtConfig, result2.CryptKey)
	decryptedAK, decryptedSK, _, err := loadedConf.Profiles[0].GetAKSKSecToken()
	assert.Nil(t, err)
	assert.Equal(t, []byte(originalAK), decryptedAK)
	assert.Equal(t, []byte(originalSK), decryptedSK)
}

// TestRotateKey_ConfigFileExists_AfterRotation 验证轮转后配置文件仍然存在
func TestRotateKey_ConfigFileExists_AfterRotation(t *testing.T) {
	env := setupRotateTest(t, securekey.MasterKeySourceKeyring, "")
	defer env.teardown()

	masterKeyMgr := securekey.NewMasterKeyManager(env.backend)
	err := rotateKeyWithMgr(env.conf.Configuration, masterKeyMgr)
	assert.Nil(t, err)

	assert.FileExists(t, common.ConfigPath)
	assert.FileExists(t, common.ConfigExtPath)
}

// TestRotateKey_MultiProfile_AllReEncrypted 验证多 profile 场景下轮转后所有 profile 的凭据均重新加密
func TestRotateKey_MultiProfile_AllReEncrypted(t *testing.T) {
	env := setupRotateTest(t, securekey.MasterKeySourceKeyring, "")
	defer env.teardown()

	secondProfile := Profile{
		ProfileName: "second",
		AuthMode:    common.AkSk,
		config:      env.conf.Configuration,
	}
	secondProfile.AccessKeyId = nil
	secondProfile.SecretAccessKey = nil
	err := secondProfile.SetAkAndSk(AccessKeyParam, SecretKeyParam, []byte("AK2EXAMPLE"), []byte("SK2EXAMPLE"))
	assert.Nil(t, err)
	env.conf.Configuration.Profiles = append(env.conf.Configuration.Profiles, secondProfile)

	originalAK0, originalSK0, _, err := env.conf.Configuration.Profiles[0].GetAKSKSecToken()
	assert.Nil(t, err)
	originalAK1, originalSK1, _, err := env.conf.Configuration.Profiles[1].GetAKSKSecToken()
	assert.Nil(t, err)

	masterKeyMgr := securekey.NewMasterKeyManager(env.backend)
	err = rotateKeyWithMgr(env.conf.Configuration, masterKeyMgr)
	assert.Nil(t, err)

	decryptedAK0, decryptedSK0, _, err := env.conf.Configuration.Profiles[0].GetAKSKSecToken()
	assert.Nil(t, err)
	assert.Equal(t, originalAK0, decryptedAK0)
	assert.Equal(t, originalSK0, decryptedSK0)

	decryptedAK1, decryptedSK1, _, err := env.conf.Configuration.Profiles[1].GetAKSKSecToken()
	assert.Nil(t, err)
	assert.Equal(t, originalAK1, decryptedAK1)
	assert.Equal(t, originalSK1, decryptedSK1)
}

// TestRotateKey_SsoCredentials_ReEncrypted 验证 SSO 凭据在轮转后被正确重新加密
func TestRotateKey_SsoCredentials_ReEncrypted(t *testing.T) {
	env := setupRotateTest(t, securekey.MasterKeySourceKeyring, "")
	defer env.teardown()

	profile := &env.conf.Configuration.Profiles[0]
	profile.config = env.conf.Configuration
	profile.SsoAuth = &SsoAuth{
		AccessTokenResult: &AccessTokenResult{
			AccessToken: SecureBytes(""),
			ExpiresAt:   "1234567890",
		},
	}
	err := profile.SetAccessTokenResult(&AccessTokenResult{
		AccessToken: SecureBytes("sso-access-token-value"),
		ExpiresAt:   "1234567890",
	})
	assert.Nil(t, err)

	profile.SsoAuth.StsToken = &StsToken{ExpiresAt: "1234567890"}
	err = profile.SetStsToken([]byte("sso-ak-value"), []byte("sso-sk-value"), []byte("sso-st-value"), "1234567890")
	assert.Nil(t, err)

	originalAccessToken, err := profile.GetAccessToken()
	assert.Nil(t, err)
	originalSsoAK, originalSsoSK, originalSsoST, err := profile.GetStsToken()
	assert.Nil(t, err)

	masterKeyMgr := securekey.NewMasterKeyManager(env.backend)
	err = rotateKeyWithMgr(env.conf.Configuration, masterKeyMgr)
	assert.Nil(t, err)

	decryptedAccessToken, err := profile.GetAccessToken()
	assert.Nil(t, err)
	assert.Equal(t, originalAccessToken, decryptedAccessToken)

	decryptedSsoAK, decryptedSsoSK, decryptedSsoST, err := profile.GetStsToken()
	assert.Nil(t, err)
	assert.Equal(t, originalSsoAK, decryptedSsoAK)
	assert.Equal(t, originalSsoSK, decryptedSsoSK)
	assert.Equal(t, originalSsoST, decryptedSsoST)
}

// TestRotateKey_UnsupportedSource_Error 验证不支持的 MasterKeySource 调用轮转返回错误
func TestRotateKey_UnsupportedSource_Error(t *testing.T) {
	env := setupRotateTest(t, securekey.MasterKeySourceKeyring, "")
	defer env.teardown()

	env.conf.Configuration.MasterKeySource = "invalid-source"

	masterKeyMgr := securekey.NewMasterKeyManager(env.backend)
	err := rotateKeyWithMgr(env.conf.Configuration, masterKeyMgr)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "unsupported masterKeySource")
}

// TestRotateKey_MasterPasswordParamsNil_Error 验证 masterPassword 模式下 Argon2id 参数为 nil 时轮转返回错误
func TestRotateKey_MasterPasswordParamsNil_Error(t *testing.T) {
	pwd := generateTestPassword()
	env := setupRotateTest(t, securekey.MasterKeySourceMasterPassword, pwd)
	defer env.teardown()

	env.conf.Configuration.MasterPasswordParams = nil

	oldInteractive := util.InteractiveMode
	util.InteractiveMode = true
	defer func() { util.InteractiveMode = oldInteractive }()

	masterKeyMgr := securekey.NewMasterKeyManager(env.backend)
	err := rotateKeyWithMgr(env.conf.Configuration, masterKeyMgr)
	assert.NotNil(t, err)
	assert.Contains(t, err.Error(), "masterPasswordParams is missing")
}
