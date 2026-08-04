// Package securekey
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package securekey

import (
	"errors"
	"sync"

	"hwcloudcli/util"
)

var KeyDestroyedError = errors.New("key has been destroyed")

type SecureKeyHolder struct {
	key       []byte
	mu        sync.Mutex
	destroyed bool
}

func NewSecureKeyHolder(key []byte) *SecureKeyHolder {
	keyCopy := make([]byte, len(key))
	copy(keyCopy, key)
	return &SecureKeyHolder{
		key: keyCopy,
	}
}

func (h *SecureKeyHolder) WithKey(keyFunc func(key []byte) error) error {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.destroyed {
		return KeyDestroyedError
	}

	if h.key == nil {
		return KeyDestroyedError
	}

	keyCopy := make([]byte, len(h.key))
	copy(keyCopy, h.key)
	defer util.ClearByteMemory(keyCopy)
	return keyFunc(keyCopy)
}

func (h *SecureKeyHolder) Destroy() {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.key != nil {
		util.ClearByteMemory(h.key)
		h.key = nil
	}
	h.destroyed = true
}

func (h *SecureKeyHolder) IsDestroyed() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.destroyed
}
