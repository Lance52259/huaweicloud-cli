// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package v2

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestGenerateNonce 验证 nonce 长度正确且每次生成结果不同
func TestGenerateNonce(t *testing.T) {
	gen := NewCryptoNonceGenerator()

	nonce1, err := gen.GenerateNonce()
	assert.Nil(t, err)
	assert.Equal(t, NonceSize, len(nonce1))

	nonce2, err := gen.GenerateNonce()
	assert.Nil(t, err)
	assert.NotEqual(t, nonce1, nonce2)
}

// TestNonceUniqueness 验证连续生成 100 个 nonce 无重复（GCM 安全性要求）
func TestNonceUniqueness(t *testing.T) {
	gen := NewCryptoNonceGenerator()
	nonces := make(map[string]bool)

	for i := 0; i < 100; i++ {
		nonce, err := gen.GenerateNonce()
		assert.Nil(t, err)
		assert.Equal(t, NonceSize, len(nonce))

		nonceStr := string(nonce)
		assert.False(t, nonces[nonceStr], "duplicate nonce found")
		nonces[nonceStr] = true
	}
}
