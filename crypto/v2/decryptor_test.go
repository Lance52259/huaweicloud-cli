// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package v2

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestDecryptAuthTagMismatch 验证密文被篡改后解密返回 ErrAuthTagMismatch（GCM 认证标签校验失败）
func TestDecryptAuthTagMismatch(t *testing.T) {
	cryptKey, err := GenerateCryptKey(AlgorithmAES256GCM)
	assert.Nil(t, err)

	encryptor, err := NewV2Encryptor(cryptKey, AlgorithmAES256GCM)
	assert.Nil(t, err)

	plaintext := []byte("Test message for tampering")

	ciphertext, err := encryptor.Encrypt(plaintext)
	assert.Nil(t, err)

	tamperedCiphertext := make([]byte, len(ciphertext))
	copy(tamperedCiphertext, ciphertext)

	if len(tamperedCiphertext) > 20 {
		tamperedCiphertext[20] ^= 0xFF
	}

	decryptor, err := NewV2Decryptor(cryptKey, AlgorithmAES256GCM)
	assert.Nil(t, err)

	_, err = decryptor.Decrypt(tamperedCiphertext)
	assert.Error(t, err)
	assert.Equal(t, ErrAuthTagMismatch, err)
}

// TestDecryptInvalidCiphertext 验证过短密文（无法提取 nonce）解密返回 ErrInvalidCiphertext
func TestDecryptInvalidCiphertext(t *testing.T) {
	cryptKey, err := GenerateCryptKey(AlgorithmAES256GCM)
	assert.Nil(t, err)

	decryptor, err := NewV2Decryptor(cryptKey, AlgorithmAES256GCM)
	assert.Nil(t, err)

	shortCiphertext := make([]byte, 10)
	_, err = decryptor.Decrypt(shortCiphertext)
	assert.Equal(t, ErrInvalidCiphertext, err)
}

// TestDecryptEmptyCiphertext 验证空密文解密返回 ErrInvalidCiphertext
func TestDecryptEmptyCiphertext(t *testing.T) {
	cryptKey, err := GenerateCryptKey(AlgorithmAES256GCM)
	assert.Nil(t, err)

	decryptor, err := NewV2Decryptor(cryptKey, AlgorithmAES256GCM)
	assert.Nil(t, err)

	_, err = decryptor.Decrypt([]byte{})
	assert.Equal(t, ErrInvalidCiphertext, err)
}

// TestExtractNonce 验证从密文中正确分离 nonce 和剩余部分（使用固定密钥，不涉及加解密）
func TestExtractNonce(t *testing.T) {
	ciphertext := []byte("0123456789ABabcdefghijklmnop")

	decryptor, err := NewV2Decryptor(make([]byte, 32), AlgorithmAES256GCM)
	assert.Nil(t, err)
	nonce, rest := decryptor.extractNonce(ciphertext)
	assert.Equal(t, NonceSize, len(nonce))
	assert.Equal(t, "0123456789AB", string(nonce))
	assert.Equal(t, "abcdefghijklmnop", string(rest))
}

// TestDecryptWithDifferentCryptKey 验证用不同密钥解密时返回错误（GCM 认证失败）
func TestDecryptWithDifferentCryptKey(t *testing.T) {
	cryptKey1, err := GenerateCryptKey(AlgorithmAES256GCM)
	assert.Nil(t, err)
	cryptKey2, err := GenerateCryptKey(AlgorithmAES256GCM)
	assert.Nil(t, err)

	encryptor, err := NewV2Encryptor(cryptKey1, AlgorithmAES256GCM)
	assert.Nil(t, err)

	plaintext := []byte("Secret message")

	ciphertext, err := encryptor.Encrypt(plaintext)
	assert.Nil(t, err)

	decryptor, err := NewV2Decryptor(cryptKey2, AlgorithmAES256GCM)
	assert.Nil(t, err)

	_, err = decryptor.Decrypt(ciphertext)
	assert.Error(t, err)
}

// TestDecryptorDestroy 验证 Destroy 后密钥被清零且后续 Decrypt 返回错误
func TestDecryptorDestroy(t *testing.T) {
	cryptKey, err := GenerateCryptKey(AlgorithmAES256GCM)
	assert.Nil(t, err)

	decryptor, err := NewV2Decryptor(cryptKey, AlgorithmAES256GCM)
	assert.Nil(t, err)

	decryptor.Destroy()
	assert.True(t, decryptor.cryptKeyHolder.IsDestroyed())

	_, err = decryptor.Decrypt([]byte("0123456789ABabcdefghijklmnop"))
	assert.Error(t, err)
}

// TestNewV2EncryptorNilKey 验证传入 nil 密钥时返回 ErrNilCryptKey
func TestNewV2EncryptorNilKey(t *testing.T) {
	_, err := NewV2Encryptor(nil, AlgorithmAES256GCM)
	assert.Equal(t, ErrNilCryptKey, err)
}

// TestNewV2DecryptorNilKey 验证传入 nil 密钥时返回 ErrNilCryptKey
func TestNewV2DecryptorNilKey(t *testing.T) {
	_, err := NewV2Decryptor(nil, AlgorithmAES256GCM)
	assert.Equal(t, ErrNilCryptKey, err)
}

// TestNewV2DecryptorInvalidKeyLength 验证 AES-256-GCM 拒绝非 32 字节密钥
func TestNewV2DecryptorInvalidKeyLength(t *testing.T) {
	shortKey := make([]byte, 16)
	_, err := NewV2Decryptor(shortKey, AlgorithmAES256GCM)
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidKeyLength)

	longKey := make([]byte, 64)
	_, err = NewV2Decryptor(longKey, AlgorithmAES256GCM)
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidKeyLength)
}

// TestNewV2DecryptorSM4KeyLength 验证 SM4-128-GCM 拒绝非 16 字节密钥
func TestNewV2DecryptorSM4KeyLength(t *testing.T) {
	wrongKey := make([]byte, 32)
	_, err := NewV2Decryptor(wrongKey, AlgorithmSM4128GCM)
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidKeyLength)
}

// TestNewV2DecryptorUnsupportedAlgorithm 验证无效算法返回 ErrUnsupportedAlgorithm 而非 ErrInvalidKeyLength
func TestNewV2DecryptorUnsupportedAlgorithm(t *testing.T) {
	key := make([]byte, 32)
	_, err := NewV2Decryptor(key, "INVALID")
	assert.ErrorIs(t, err, ErrUnsupportedAlgorithm)
}
