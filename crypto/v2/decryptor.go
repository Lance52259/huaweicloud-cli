// Package v2
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package v2

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
	"fmt"

	"github.com/emmansun/gmsm/sm4"

	"hwcloudcli/securekey"
)

var (
	ErrInvalidCiphertext = errors.New("ciphertext is too short")
	ErrAuthTagMismatch   = errors.New("authentication tag mismatch")
)

type V2Decryptor struct {
	cryptKeyHolder *securekey.SecureKeyHolder
	algorithm      EncryptAlgorithm
}

func NewV2Decryptor(cryptKey []byte, algorithm EncryptAlgorithm) (*V2Decryptor, error) {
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

	return &V2Decryptor{
		cryptKeyHolder: securekey.NewSecureKeyHolder(cryptKey),
		algorithm:      algorithm,
	}, nil
}

func (d *V2Decryptor) Decrypt(ciphertext []byte) ([]byte, error) {
	if len(ciphertext) < NonceSize+16 {
		return nil, ErrInvalidCiphertext
	}

	nonce, ciphertext := d.extractNonce(ciphertext)

	var plaintext []byte
	err := d.cryptKeyHolder.WithKey(func(key []byte) error {
		var err error
		switch d.algorithm {
		case AlgorithmAES256GCM:
			plaintext, err = d.decryptAESGCM(ciphertext, key, nonce)
		case AlgorithmSM4128GCM:
			plaintext, err = d.decryptSM4GCM(ciphertext, key, nonce)
		default:
			return ErrUnsupportedAlgorithm
		}
		return err
	})
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}

func (d *V2Decryptor) decryptAESGCM(ciphertext, cryptKey, nonce []byte) ([]byte, error) {
	block, err := aes.NewCipher(cryptKey)
	if err != nil {
		return nil, err
	}
	aesGcm, err := cipher.NewGCMWithNonceSize(block, len(nonce))
	if err != nil {
		return nil, err
	}
	plaintext, err := aesGcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, ErrAuthTagMismatch
	}
	return plaintext, nil
}

func (d *V2Decryptor) decryptSM4GCM(ciphertext, cryptKey, nonce []byte) ([]byte, error) {
	block, err := sm4.NewCipher(cryptKey)
	if err != nil {
		return nil, err
	}
	sm4Gcm, err := cipher.NewGCMWithNonceSize(block, len(nonce))
	if err != nil {
		return nil, err
	}
	plaintext, err := sm4Gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, ErrAuthTagMismatch
	}
	return plaintext, nil
}

func (d *V2Decryptor) extractNonce(ciphertext []byte) ([]byte, []byte) {
	nonce := ciphertext[:NonceSize]
	rest := ciphertext[NonceSize:]
	return nonce, rest
}

func (d *V2Decryptor) Destroy() {
	d.cryptKeyHolder.Destroy()
}
