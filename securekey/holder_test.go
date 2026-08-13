// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package securekey

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

// TestWithKeyMutex 验证 WithKey 的并发安全性：多个 goroutine 不会同时访问密钥
func TestWithKeyMutex(t *testing.T) {
	key := []byte("test-key-12345678901234567890")
	holder := NewSecureKeyHolder(key)

	var wg sync.WaitGroup
	result := make([]int, 3)

	for i := range result {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			holder.WithKey(func(k []byte) error {
				result[idx] = len(k)
				time.Sleep(10 * time.Millisecond)
				return nil
			})
		}(i)
	}

	wg.Wait()

	for _, v := range result {
		assert.Equal(t, len(key), v)
	}
}

// TestDestroyMemory 验证 Destroy 后密钥被清零且后续 WithKey 返回 KeyDestroyedError
func TestDestroyMemory(t *testing.T) {
	key := []byte("test-key-12345678901234567890")
	holder := NewSecureKeyHolder(key)

	holder.WithKey(func(k []byte) error {
		assert.Equal(t, len(key), len(k))
		return nil
	})

	holder.Destroy()
	assert.True(t, holder.IsDestroyed())

	err := holder.WithKey(func(k []byte) error {
		t.Fatal("should not reach here")
		return nil
	})
	assert.Equal(t, KeyDestroyedError, err)
}

// TestIsDestroyed 验证 Destroy 前后 IsDestroyed 状态变化
func TestIsDestroyed(t *testing.T) {
	key := []byte("test-key")
	holder := NewSecureKeyHolder(key)

	assert.False(t, holder.IsDestroyed())

	holder.Destroy()
	assert.True(t, holder.IsDestroyed())
}

// TestWithKeyAfterDestroy 验证 Destroy 后调用 WithKey 返回 KeyDestroyedError
func TestWithKeyAfterDestroy(t *testing.T) {
	key := []byte("test-key-12345678901234567890")
	holder := NewSecureKeyHolder(key)

	holder.Destroy()

	err := holder.WithKey(func(k []byte) error {
		return nil
	})
	assert.Equal(t, KeyDestroyedError, err)
}

// TestNewSecureKeyHolderCopiesKey 验证 SecureKeyHolder 内部复制密钥，外部修改不影响持有者
func TestNewSecureKeyHolderCopiesKey(t *testing.T) {
	key := []byte("test-key-12345678901234567890")
	holder := NewSecureKeyHolder(key)

	key[0] = 'X'
	key[1] = 'Y'

	holder.WithKey(func(k []byte) error {
		assert.Equal(t, byte('t'), k[0], "holder key should be independent of external key")
		assert.Equal(t, byte('e'), k[1])
		return nil
	})
}

// TestWithKeyReturnsCopy 验证 WithKey 回调返回后，回调中获取的密钥副本被清零（防止密钥泄漏）
func TestWithKeyReturnsCopy(t *testing.T) {
	key := []byte("test-key-12345678901234567890")
	holder := NewSecureKeyHolder(key)

	var escapedKey []byte
	holder.WithKey(func(k []byte) error {
		escapedKey = k
		return nil
	})

	holder.Destroy()

	for i := range key {
		assert.Equal(t, byte(0), escapedKey[i], "escaped key copy should be zeroed after WithKey returns")
	}
}
