// Package util
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package util

import (
	"crypto/cipher"
	"errors"
	"github.com/emmansun/gmsm/sm4"
)

// Sm4Encryptor SM4加密组件结构体
type Sm4Encryptor struct {
	keyLen   int
	nonceLen int
}

// NewSM4Encryptor 创建SM4加密组件结构体
func NewSM4Encryptor() Sm4Encryptor {
	return Sm4Encryptor{keyLen: sm4GCMKeyLen, nonceLen: GCMNonceLen}
}

// SM4-GCM加密
func (se Sm4Encryptor) gcmEncrypt(text, cryptKey, nonce []byte) ([]byte, error) {
	if len(text) == 0 {
		return nil, errors.New("input text is empty")
	}
	block, err := sm4.NewCipher(cryptKey)
	if err != nil {
		return nil, err
	}
	sm4Gcm, err := cipher.NewGCMWithNonceSize(block, len(nonce))
	if err != nil {
		return nil, err
	}
	return sm4Gcm.Seal(nil, nonce, text, nil), nil
}

// SM4-GCM解密
func (se Sm4Encryptor) gcmDecrypt(cryptData, cryptKey, nonce []byte) ([]byte, error) {
	if len(cryptData) == 0 {
		return nil, errors.New("cryptData is empty")
	}
	block, err := sm4.NewCipher(cryptKey)
	if err != nil {
		return nil, err
	}
	sm4Gcm, err := cipher.NewGCMWithNonceSize(block, len(nonce))
	if err != nil {
		return nil, err
	}
	return sm4Gcm.Open(nil, nonce, cryptData, nil)
}

// Encrypt SM4加密使用GCM模式处理
func (se Sm4Encryptor) Encrypt(text, cryptKey, nonceStr []byte) ([]byte, error) {
	return se.gcmEncrypt(text, cryptKey, nonceStr)
}

// Decrypt SM4解密使用GCM模式处理
func (se Sm4Encryptor) Decrypt(cryptData, CryptKey, nonceStr []byte) ([]byte, error) {
	text, err := se.gcmDecrypt(cryptData, CryptKey, nonceStr)
	if err != nil {
		return nil, UseTagError(GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName)))
	}
	return text, nil
}

func (se Sm4Encryptor) GetKeyLen() int {
	return se.keyLen
}

func (se Sm4Encryptor) GetNonceLen() int {
	return se.nonceLen
}
