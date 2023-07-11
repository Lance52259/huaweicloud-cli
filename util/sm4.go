// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package util

import (
	"crypto/cipher"
	"errors"
	"github.com/emmansun/gmsm/sm4"
)

// SM4加密组件结构体
type Sm4Encryptor struct {
	keyLen   int
	nonceLen int
}

// 创建SM4加密组件结构体
func NewSM4Encryptor() Sm4Encryptor {
	return Sm4Encryptor{keyLen: sm4GCMKeyLen, nonceLen: GCMNonceLen}
}

// SM4-GCM加密
func (sgc Sm4Encryptor) gcmEncrypt(text, cryptKey, nonce []byte) ([]byte, error) {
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
	cryptData := sm4Gcm.Seal(nil, nonce, text, nil)
	return cryptData, nil
}

// SM4-GCM解密
func (sgc Sm4Encryptor) gcmDecrypt(cryptData, cryptKey, nonce []byte) ([]byte, error) {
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
	text, err := sm4Gcm.Open(nil, nonce, cryptData, nil)
	if err != nil {
		return nil, err
	}
	return text, nil
}

// SM4加密使用GCM模式处理
func (sgc Sm4Encryptor) Encrypt(text, cryptKey, nonceStr []byte) ([]byte, error) {
	return sgc.gcmEncrypt(text, cryptKey, nonceStr)
}

// SM4解密使用GCM模式处理
func (sgc Sm4Encryptor) Decrypt(cryptData, CryptKey, nonceStr []byte) ([]byte, error) {
	text, err := sgc.gcmDecrypt(cryptData, CryptKey, nonceStr)
	if err != nil {
		return nil, errors.New(GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName)))
	}
	return text, nil
}

func (sgc Sm4Encryptor) GetKeyLen() int {
	return sgc.keyLen
}

func (sgc Sm4Encryptor) GetNonceLen() int {
	return sgc.nonceLen
}
