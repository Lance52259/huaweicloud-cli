// Package util
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2024. All rights reserved.
package util

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
)

// AesEncryptor AES加密组件结构体
type AesEncryptor struct {
	keyLen   int
	nonceLen int
}

// NewAesEncryptor 创建AES加密组件结构体
func NewAesEncryptor() AesEncryptor {
	return AesEncryptor{keyLen: aesGCMKeyLen, nonceLen: GCMNonceLen}
}

// AES-GCM加密
func (ae AesEncryptor) gcmEncrypt(text, cryptKey, nonce []byte) ([]byte, error) {
	if len(text) == 0 {
		return nil, errors.New("input text is empty")
	}
	block, err := aes.NewCipher(cryptKey)
	if err != nil {
		return nil, err
	}
	aesGcm, err := cipher.NewGCMWithNonceSize(block, len(nonce))
	if err != nil {
		return nil, err
	}
	return aesGcm.Seal(nil, nonce, text, nil), nil
}

// AES-GCM解密
func (ae AesEncryptor) gcmDecrypt(cryptData, cryptKey, nonce []byte) ([]byte, error) {
	if len(cryptData) == 0 {
		return nil, errors.New("cryptData is empty")
	}
	block, err := aes.NewCipher(cryptKey)
	if err != nil {
		return nil, err
	}
	aesGcm, err := cipher.NewGCMWithNonceSize(block, len(nonce))
	if err != nil {
		return nil, err
	}
	return aesGcm.Open(nil, nonce, cryptData, nil)
}

// Encrypt AES加密使用GCM模式处理
func (ae AesEncryptor) Encrypt(text, cryptKey, nonceStr []byte) ([]byte, error) {
	return ae.gcmEncrypt(text, cryptKey, nonceStr)
}

// Decrypt AES解密使用GCM模式处理
func (ae AesEncryptor) Decrypt(cryptData, CryptKey, nonceStr []byte) ([]byte, error) {
	text, err := ae.gcmDecrypt(cryptData, CryptKey, nonceStr)
	if err != nil {
		return nil, UseTagError(GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName)))
	}
	return text, nil
}

func (ae AesEncryptor) GetKeyLen() int {
	return ae.keyLen
}

func (ae AesEncryptor) GetNonceLen() int {
	return ae.nonceLen
}
