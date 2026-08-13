// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package securekey

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/zalando/go-keyring"
)

func generateTestPassword() []byte {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		panic("failed to generate random test password: " + err.Error())
	}
	return b
}

// TestGenerateMasterKey 验证 MasterKey 生成长度正确且每次生成不同
func TestGenerateMasterKey(t *testing.T) {
	mgr := NewMasterKeyManager(newMockKeychainBackend())

	key1, err := mgr.Generate()
	assert.Nil(t, err)
	assert.Equal(t, MasterKeyLen, len(key1))

	key2, err := mgr.Generate()
	assert.Nil(t, err)
	assert.NotEqual(t, key1, key2, "generated keys should be different")
}

// TestPersistAndLoadFromKeychain 验证 MasterKey 持久化到 keychain 后能正确加载
func TestPersistAndLoadFromKeychain(t *testing.T) {
	backend := newMockKeychainBackend()
	mgr := NewMasterKeyManager(backend)

	masterKey, err := mgr.Generate()
	assert.Nil(t, err)

	err = mgr.Persist(masterKey)
	assert.Nil(t, err)

	loaded, err := mgr.LoadFromKeychain()
	assert.Nil(t, err)
	assert.Equal(t, masterKey, loaded)
}

// TestLoadFromKeychainNotFound 验证 keychain 中无 MasterKey 时返回 ErrMasterKeyNotFound
func TestLoadFromKeychainNotFound(t *testing.T) {
	backend := newMockKeychainBackend()
	mgr := NewMasterKeyManager(backend)

	_, err := mgr.LoadFromKeychain()
	assert.True(t, errors.Is(err, ErrMasterKeyNotFound))
}

// TestLoadFromPassword 验证通过密码派生 MasterKey 的正确性
func TestLoadFromPassword(t *testing.T) {
	mgr := NewMasterKeyManager(newMockKeychainBackend())

	salt, _ := GenerateSalt()
	saltB64 := base64.StdEncoding.EncodeToString(salt)
	params := &Argon2idParams{Salt: saltB64, Time: 1, Memory: 1024, Threads: 1}

	key, err := mgr.LoadFromPassword(generateTestPassword(), params)
	assert.Nil(t, err)
	assert.Equal(t, MasterKeyLen, len(key))
}

// TestLoadByKeyringSource 验证 keyring 来源加载 MasterKey 的正确性
func TestLoadByKeyringSource(t *testing.T) {
	backend := newMockKeychainBackend()
	mgr := NewMasterKeyManager(backend)

	masterKey, err := mgr.Generate()
	assert.Nil(t, err)
	err = mgr.Persist(masterKey)
	assert.Nil(t, err)

	loaded, err := mgr.Load(MasterKeySourceKeyring, nil, nil)
	assert.Nil(t, err)
	assert.Equal(t, masterKey, loaded)
}

// TestLoadByMasterPasswordSource 验证 masterPassword 来源加载 MasterKey 的正确性
func TestLoadByMasterPasswordSource(t *testing.T) {
	mgr := NewMasterKeyManager(newMockKeychainBackend())

	salt, _ := GenerateSalt()
	saltB64 := base64.StdEncoding.EncodeToString(salt)
	params := &Argon2idParams{Salt: saltB64, Time: 1, Memory: 1024, Threads: 1}

	loaded, err := mgr.Load(MasterKeySourceMasterPassword, generateTestPassword(), params)
	assert.Nil(t, err)
	assert.Equal(t, MasterKeyLen, len(loaded))
}

// TestLoadByMasterPasswordEmpty 验证 masterPassword 来源下空密码返回 ErrPasswordRequired
func TestLoadByMasterPasswordEmpty(t *testing.T) {
	mgr := NewMasterKeyManager(newMockKeychainBackend())

	salt, _ := GenerateSalt()
	saltB64 := base64.StdEncoding.EncodeToString(salt)
	params := &Argon2idParams{Salt: saltB64, Time: 1, Memory: 1024, Threads: 1}

	_, err := mgr.Load(MasterKeySourceMasterPassword, nil, params)
	assert.Equal(t, ErrPasswordRequired, err)
}

// TestLoadInvalidSource 验证不支持的 MasterKeySource 返回错误
func TestLoadInvalidSource(t *testing.T) {
	mgr := NewMasterKeyManager(newMockKeychainBackend())

	_, err := mgr.Load("invalid-source", nil, nil)
	assert.NotNil(t, err)
}

// TestDeleteMasterKey 验证删除 keychain 中的 MasterKey 后再加载返回 ErrMasterKeyNotFound
func TestDeleteMasterKey(t *testing.T) {
	backend := newMockKeychainBackend()
	mgr := NewMasterKeyManager(backend)

	masterKey, err := mgr.Generate()
	assert.Nil(t, err)
	err = mgr.Persist(masterKey)
	assert.Nil(t, err)

	err = mgr.Delete()
	assert.Nil(t, err)

	_, err = mgr.LoadFromKeychain()
	assert.True(t, errors.Is(err, ErrMasterKeyNotFound))
}

// TestPersistInvalidMasterKey 验证过短的 MasterKey 被拒绝持久化
func TestPersistInvalidMasterKey(t *testing.T) {
	mgr := NewMasterKeyManager(newMockKeychainBackend())

	err := mgr.Persist([]byte("too-short"))
	assert.Equal(t, ErrInvalidMasterKey, err)
}

// TestLoadFromKeychainCorruptedData 验证 keychain 中存储非法 base64 数据时加载返回错误
func TestLoadFromKeychainCorruptedData(t *testing.T) {
	backend := newMockKeychainBackend()
	backend.store[KeyringService+":"+KeyringUser] = "not-valid-base64!!!"

	mgr := NewMasterKeyManager(backend)

	_, err := mgr.LoadFromKeychain()
	assert.NotNil(t, err)
}

// TestLoadFromKeychainWrongLength 验证 keychain 中存储的 MasterKey 长度不正确时返回 ErrInvalidMasterKey
func TestLoadFromKeychainWrongLength(t *testing.T) {
	backend := newMockKeychainBackend()
	backend.store[KeyringService+":"+KeyringUser] = base64.StdEncoding.EncodeToString([]byte("short"))

	mgr := NewMasterKeyManager(backend)

	_, err := mgr.LoadFromKeychain()
	assert.ErrorIs(t, err, ErrInvalidMasterKey)
}

// TestKeychainBackendInterface 验证 DefaultKeychainBackend 和 mockKeychainBackend 均实现 KeychainBackend 接口
func TestKeychainBackendInterface(t *testing.T) {
	var _ KeychainBackend = &DefaultKeychainBackend{}
	var _ KeychainBackend = &mockKeychainBackend{}
	_ = keyring.ErrNotFound
}
