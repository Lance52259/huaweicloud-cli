// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package util

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
)

// AES加密组件结构体
type AesEncryptor struct {
	keyLen   int
	nonceLen int
}

// 创建AES加密组件结构体
func NewAesEncryptor() AesEncryptor {
	return AesEncryptor{keyLen: aesGCMKeyLen, nonceLen: GCMNonceLen}
}

// AES-GCM加密
func (agc AesEncryptor) gcmEncrypt(text, cryptKey, nonce []byte) ([]byte, error) {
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
	cryptData := aesGcm.Seal(nil, nonce, text, nil)
	return cryptData, nil
}

// AES-GCM解密
func (agc AesEncryptor) gcmDecrypt(cryptData, cryptKey, nonce []byte) ([]byte, error) {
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
	text, err := aesGcm.Open(nil, nonce, cryptData, nil)
	if err != nil {
		return nil, err
	}
	return text, nil
}

// AES加密使用GCM模式处理
func (agc AesEncryptor) Encrypt(text, cryptKey, nonceStr []byte) ([]byte, error) {
	return agc.gcmEncrypt(text, cryptKey, nonceStr)
}

// AES解密使用GCM模式处理
func (agc AesEncryptor) Decrypt(cryptData, CryptKey, nonceStr []byte) ([]byte, error) {
	text, err := agc.gcmDecrypt(cryptData, CryptKey, nonceStr)
	if err != nil {
		return nil, errors.New(GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName)))
	}
	return text, nil
}

func (agc AesEncryptor) GetKeyLen() int {
	return agc.keyLen
}

func (agc AesEncryptor) GetNonceLen() int {
	return agc.nonceLen
}