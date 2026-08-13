// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package v2

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

// TestEncryptDecryptAES 验证 AES-256-GCM 算法下加密后解密能还原明文
func TestEncryptDecryptAES(t *testing.T) {
	cryptKey, err := GenerateCryptKey(AlgorithmAES256GCM)
	assert.Nil(t, err)
	assert.Equal(t, 32, len(cryptKey))

	encryptor, err := NewV2Encryptor(cryptKey, AlgorithmAES256GCM)
	assert.Nil(t, err)

	plaintext := []byte("Hello, World!")

	ciphertext, err := encryptor.Encrypt(plaintext)
	assert.Nil(t, err)
	assert.Greater(t, len(ciphertext), len(plaintext))

	decryptor, err := NewV2Decryptor(cryptKey, AlgorithmAES256GCM)
	assert.Nil(t, err)

	decrypted, err := decryptor.Decrypt(ciphertext)
	assert.Nil(t, err)
	assert.Equal(t, plaintext, decrypted)
}

// TestEncryptDecryptSM4 验证 SM4-128-GCM 算法下加密后解密能还原明文
func TestEncryptDecryptSM4(t *testing.T) {
	cryptKey, err := GenerateCryptKey(AlgorithmSM4128GCM)
	assert.Nil(t, err)
	assert.Equal(t, 16, len(cryptKey))

	encryptor, err := NewV2Encryptor(cryptKey, AlgorithmSM4128GCM)
	assert.Nil(t, err)

	plaintext := []byte("Hello, SM4!")

	ciphertext, err := encryptor.Encrypt(plaintext)
	assert.Nil(t, err)
	assert.Greater(t, len(ciphertext), len(plaintext))

	decryptor, err := NewV2Decryptor(cryptKey, AlgorithmSM4128GCM)
	assert.Nil(t, err)

	decrypted, err := decryptor.Decrypt(ciphertext)
	assert.Nil(t, err)
	assert.Equal(t, plaintext, decrypted)
}

// TestNonceUniquenessEncryption 验证相同明文因随机 nonce 产生不同密文，且各自解密后均能还原
func TestNonceUniquenessEncryption(t *testing.T) {
	cryptKey, err := GenerateCryptKey(AlgorithmAES256GCM)
	assert.Nil(t, err)

	encryptor, err := NewV2Encryptor(cryptKey, AlgorithmAES256GCM)
	assert.Nil(t, err)

	plaintext := []byte("Same plaintext")

	ciphertext1, err := encryptor.Encrypt(plaintext)
	assert.Nil(t, err)

	ciphertext2, err := encryptor.Encrypt(plaintext)
	assert.Nil(t, err)

	assert.NotEqual(t, ciphertext1, ciphertext2, "same plaintext should produce different ciphertexts")

	decryptor, err := NewV2Decryptor(cryptKey, AlgorithmAES256GCM)
	assert.Nil(t, err)

	decrypted1, err := decryptor.Decrypt(ciphertext1)
	assert.Nil(t, err)
	decrypted2, err := decryptor.Decrypt(ciphertext2)
	assert.Nil(t, err)
	assert.Equal(t, plaintext, decrypted1)
	assert.Equal(t, plaintext, decrypted2)
}

// TestDifferentPlaintexts 验证不同明文产生不同密文
func TestDifferentPlaintexts(t *testing.T) {
	cryptKey, err := GenerateCryptKey(AlgorithmAES256GCM)
	assert.Nil(t, err)

	encryptor, err := NewV2Encryptor(cryptKey, AlgorithmAES256GCM)
	assert.Nil(t, err)

	plaintext1 := []byte("Plaintext 1")
	plaintext2 := []byte("Plaintext 2")

	ciphertext1, err := encryptor.Encrypt(plaintext1)
	assert.Nil(t, err)
	ciphertext2, err := encryptor.Encrypt(plaintext2)
	assert.Nil(t, err)

	assert.NotEqual(t, ciphertext1, ciphertext2)
}

// TestGenerateCryptKey 验证密钥生成结果长度正确且每次生成的密钥不同
func TestGenerateCryptKey(t *testing.T) {
	key1, err := GenerateCryptKey(AlgorithmAES256GCM)
	assert.Nil(t, err)
	assert.Equal(t, 32, len(key1))

	key2, err := GenerateCryptKey(AlgorithmAES256GCM)
	assert.Nil(t, err)
	assert.NotEqual(t, key1, key2, "generated keys should be different")

	sm4Key, err := GenerateCryptKey(AlgorithmSM4128GCM)
	assert.Nil(t, err)
	assert.Equal(t, 16, len(sm4Key))
}

// TestSealOpenCryptKey 验证 AES-256-GCM 密钥经 SealCryptKey 封装后可用 OpenCryptKey 还原
func TestSealOpenCryptKey(t *testing.T) {
	masterKey := make([]byte, 32)
	for i := range masterKey {
		masterKey[i] = byte(i)
	}

	cryptKey, err := GenerateCryptKey(AlgorithmAES256GCM)
	assert.Nil(t, err)

	sealed, err := SealCryptKey(cryptKey, masterKey)
	assert.Nil(t, err)
	assert.Equal(t, NonceSize+32+16, len(sealed))

	opened, err := OpenCryptKey(sealed, masterKey)
	assert.Nil(t, err)
	assert.Equal(t, cryptKey, opened)
}

// TestSealOpenCryptKeySM4 验证 SM4-128-GCM 密钥经 SealCryptKey 封装后可用 OpenCryptKey 还原
func TestSealOpenCryptKeySM4(t *testing.T) {
	masterKey := make([]byte, 32)
	for i := range masterKey {
		masterKey[i] = byte(i)
	}

	cryptKey, err := GenerateCryptKey(AlgorithmSM4128GCM)
	assert.Nil(t, err)

	sealed, err := SealCryptKey(cryptKey, masterKey)
	assert.Nil(t, err)
	assert.Equal(t, NonceSize+16+16, len(sealed))

	opened, err := OpenCryptKey(sealed, masterKey)
	assert.Nil(t, err)
	assert.Equal(t, cryptKey, opened)
}

// TestOpenCryptKeyWrongMasterKey 验证用错误 MasterKey 解封密钥时返回 ErrAuthTagMismatch
func TestOpenCryptKeyWrongMasterKey(t *testing.T) {
	masterKey1 := make([]byte, 32)
	masterKey2 := make([]byte, 32)
	for i := range masterKey1 {
		masterKey1[i] = byte(i)
		masterKey2[i] = byte(i + 1)
	}

	cryptKey, err := GenerateCryptKey(AlgorithmAES256GCM)
	assert.Nil(t, err)

	sealed, err := SealCryptKey(cryptKey, masterKey1)
	assert.Nil(t, err)

	_, err = OpenCryptKey(sealed, masterKey2)
	assert.Error(t, err)
	assert.Equal(t, ErrAuthTagMismatch, err)
}

// TestEncryptorDestroy 验证 Destroy 后密钥被清零且后续 Encrypt 返回错误
func TestEncryptorDestroy(t *testing.T) {
	cryptKey, err := GenerateCryptKey(AlgorithmAES256GCM)
	assert.Nil(t, err)

	encryptor, err := NewV2Encryptor(cryptKey, AlgorithmAES256GCM)
	assert.Nil(t, err)

	encryptor.Destroy()
	assert.True(t, encryptor.cryptKeyHolder.IsDestroyed())

	_, err = encryptor.Encrypt([]byte("test"))
	assert.Error(t, err)
}

// TestNewV2EncryptorInvalidKeyLength 验证 AES-256-GCM 拒绝非 32 字节密钥
func TestNewV2EncryptorInvalidKeyLength(t *testing.T) {
	shortKey := make([]byte, 16)
	_, err := NewV2Encryptor(shortKey, AlgorithmAES256GCM)
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidKeyLength)

	longKey := make([]byte, 64)
	_, err = NewV2Encryptor(longKey, AlgorithmAES256GCM)
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidKeyLength)
}

// TestNewV2EncryptorSM4KeyLength 验证 SM4-128-GCM 拒绝非 16 字节密钥
func TestNewV2EncryptorSM4KeyLength(t *testing.T) {
	wrongKey := make([]byte, 32)
	_, err := NewV2Encryptor(wrongKey, AlgorithmSM4128GCM)
	assert.Error(t, err)
	assert.ErrorIs(t, err, ErrInvalidKeyLength)
}

// TestNewV2EncryptorUnsupportedAlgorithm 验证无效算法返回 ErrUnsupportedAlgorithm 而非 ErrInvalidKeyLength
func TestNewV2EncryptorUnsupportedAlgorithm(t *testing.T) {
	key := make([]byte, 32)
	_, err := NewV2Encryptor(key, "INVALID")
	assert.ErrorIs(t, err, ErrUnsupportedAlgorithm)
}
