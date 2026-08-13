// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package securekey

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/zalando/go-keyring"
)

type mockKeychainBackend struct {
	store map[string]string
}

func newMockKeychainBackend() *mockKeychainBackend {
	return &mockKeychainBackend{store: make(map[string]string)}
}

func (m *mockKeychainBackend) key(service, user string) string {
	return service + ":" + user
}

func (m *mockKeychainBackend) Get(service, user string) (string, error) {
	val, ok := m.store[m.key(service, user)]
	if !ok {
		return "", keyring.ErrNotFound
	}
	return val, nil
}

func (m *mockKeychainBackend) Set(service, user, password string) error {
	m.store[m.key(service, user)] = password
	return nil
}

func (m *mockKeychainBackend) Delete(service, user string) error {
	delete(m.store, m.key(service, user))
	return nil
}

// TestKeychainSetGetDelete 验证 mock keychain backend 的基本 CRUD 操作
func TestKeychainSetGetDelete(t *testing.T) {
	backend := newMockKeychainBackend()

	err := backend.Set(KeyringService, KeyringUser, "test-master-key-base64")
	assert.Nil(t, err)

	val, err := backend.Get(KeyringService, KeyringUser)
	assert.Nil(t, err)
	assert.Equal(t, "test-master-key-base64", val)

	err = backend.Delete(KeyringService, KeyringUser)
	assert.Nil(t, err)

	_, err = backend.Get(KeyringService, KeyringUser)
	assert.NotNil(t, err)
}

// TestKeychainGetNotFound 验证查询不存在的条目返回 keyring.ErrNotFound
func TestKeychainGetNotFound(t *testing.T) {
	backend := newMockKeychainBackend()

	_, err := backend.Get(KeyringService, KeyringUser)
	assert.NotNil(t, err)
	assert.Equal(t, keyring.ErrNotFound, err)
}

// TestKeychainDeleteNotFound 验证删除不存在的条目不报错（幂等操作）
func TestKeychainDeleteNotFound(t *testing.T) {
	backend := newMockKeychainBackend()

	err := backend.Delete(KeyringService, KeyringUser)
	assert.Nil(t, err)
}

// TestKeychainOverwrite 验证相同条目重复 Set 会覆盖旧值
func TestKeychainOverwrite(t *testing.T) {
	backend := newMockKeychainBackend()

	err := backend.Set(KeyringService, KeyringUser, "old-key")
	assert.Nil(t, err)

	err = backend.Set(KeyringService, KeyringUser, "new-key")
	assert.Nil(t, err)

	val, err := backend.Get(KeyringService, KeyringUser)
	assert.Nil(t, err)
	assert.Equal(t, "new-key", val)
}
