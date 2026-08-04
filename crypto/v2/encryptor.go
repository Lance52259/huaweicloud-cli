// Package v2
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package v2

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"fmt"

	"github.com/emmansun/gmsm/sm4"

	"hwcloudcli/securekey"
)

type EncryptAlgorithm string

const (
	AlgorithmAES256GCM EncryptAlgorithm = "AES-256-GCM"
	AlgorithmSM4128GCM EncryptAlgorithm = "SM4-128-GCM"
)

var (
	ErrUnsupportedAlgorithm = errors.New("unsupported encryption algorithm")
	ErrInvalidKeyLength     = errors.New("invalid cryptKey length for the specified algorithm")
	ErrNilCryptKey          = errors.New("cryptKey must not be nil")
)

type V2Encryptor struct {
	cryptKeyHolder *securekey.SecureKeyHolder
	nonceGenerator Noncer
	algorithm      EncryptAlgorithm
}

func NewV2Encryptor(cryptKey []byte, algorithm EncryptAlgorithm) (*V2Encryptor, error) {
	if cryptKey == nil {
		return nil, ErrNilCryptKey
	}
	expectedLen := getCryptKeyLen(algorithm)
	if expectedLen < 0 {
		return nil, ErrUnsupportedAlgorithm
	}
	if len(cryptKey) != expectedLen {
		return nil, fmt.Errorf("%w: expected %d, got %d", ErrInvalidKeyLength, expectedLen, len(cryptKey))
	}

	nonceGen := NewCryptoNonceGenerator()

	return &V2Encryptor{
		cryptKeyHolder: securekey.NewSecureKeyHolder(cryptKey),
		nonceGenerator: nonceGen,
		algorithm:      algorithm,
	}, nil
}

func (e *V2Encryptor) Encrypt(plaintext []byte) ([]byte, error) {
	nonce, err := e.nonceGenerator.GenerateNonce()
	if err != nil {
		return nil, err
	}

	var ciphertext []byte
	err = e.cryptKeyHolder.WithKey(func(key []byte) error {
		switch e.algorithm {
		case AlgorithmAES256GCM:
			ciphertext, err = e.encryptAESGCM(plaintext, key, nonce)
		case AlgorithmSM4128GCM:
			ciphertext, err = e.encryptSM4GCM(plaintext, key, nonce)
		default:
			return ErrUnsupportedAlgorithm
		}
		return err
	})
	if err != nil {
		return nil, err
	}

	result := make([]byte, len(nonce)+len(ciphertext))
	copy(result, nonce)
	copy(result[len(nonce):], ciphertext)

	return result, nil
}

func (e *V2Encryptor) encryptAESGCM(plaintext, cryptKey, nonce []byte) ([]byte, error) {
	block, err := aes.NewCipher(cryptKey)
	if err != nil {
		return nil, err
	}
	aesGcm, err := cipher.NewGCMWithNonceSize(block, len(nonce))
	if err != nil {
		return nil, err
	}
	return aesGcm.Seal(nil, nonce, plaintext, nil), nil
}

func (e *V2Encryptor) encryptSM4GCM(plaintext, cryptKey, nonce []byte) ([]byte, error) {
	block, err := sm4.NewCipher(cryptKey)
	if err != nil {
		return nil, err
	}
	sm4Gcm, err := cipher.NewGCMWithNonceSize(block, len(nonce))
	if err != nil {
		return nil, err
	}
	return sm4Gcm.Seal(nil, nonce, plaintext, nil), nil
}

func (e *V2Encryptor) Destroy() {
	e.cryptKeyHolder.Destroy()
}

// GenerateCryptKey 使用 crypto/rand 生成随机 CryptKey。
// AES-256-GCM 为 32 字节，SM4-128-GCM 为 16 字节。
func GenerateCryptKey(algorithm EncryptAlgorithm) ([]byte, error) {
	keyLen := getCryptKeyLen(algorithm)
	if keyLen < 0 {
		return nil, ErrUnsupportedAlgorithm
	}
	key := make([]byte, keyLen)
	if _, err := rand.Read(key); err != nil {
		return nil, err
	}
	return key, nil
}

// SealCryptKey 用 MasterKey 加密 CryptKey，返回 Nonce(12) ‖ Ciphertext ‖ Tag(16) 格式密文。
// MasterKey 始终为 32 字节，CryptKey 的加解密统一使用 AES-256-GCM。
// 密文经 base64 编码后存入 config.json 的 crypter 字段。
func SealCryptKey(cryptKey, masterKey []byte) ([]byte, error) {
	nonce, err := NewCryptoNonceGenerator().GenerateNonce()
	if err != nil {
		return nil, err
	}

	block, err := aes.NewCipher(masterKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCMWithNonceSize(block, len(nonce))
	if err != nil {
		return nil, err
	}
	ciphertext := gcm.Seal(nil, nonce, cryptKey, nil)

	result := make([]byte, len(nonce)+len(ciphertext))
	copy(result, nonce)
	copy(result[len(nonce):], ciphertext)

	return result, nil
}

// OpenCryptKey 用 MasterKey 解密 crypter 字段密文，返回 CryptKey 明文。
// 与 SealCryptKey 对应，始终使用 AES-256-GCM 解密。
func OpenCryptKey(crypterCiphertext, masterKey []byte) ([]byte, error) {
	if len(crypterCiphertext) < NonceSize+16 {
		return nil, ErrInvalidCiphertext
	}

	nonce := crypterCiphertext[:NonceSize]
	ciphertext := crypterCiphertext[NonceSize:]

	block, err := aes.NewCipher(masterKey)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCMWithNonceSize(block, len(nonce))
	if err != nil {
		return nil, err
	}
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, ErrAuthTagMismatch
	}
	return plaintext, nil
}

func getCryptKeyLen(algorithm EncryptAlgorithm) int {
	switch algorithm {
	case AlgorithmAES256GCM:
		return 32
	case AlgorithmSM4128GCM:
		return 16
	default:
		return -1
	}
}
