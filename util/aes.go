// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package util

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"golang.org/x/crypto/pbkdf2"
	"math/big"
)

type AesMode string

const (
	GCM            AesMode = "gcm"
	Nonce          string  = "8u2w2v1l2g2n"
	WorkCrypterLen         = 32
)

// AES加密
func AesGcmEncrypt(text, cryptKey, nonce []byte) ([]byte, error) {
	if len(text) == 0 {
		return nil, errors.New("input text is empty")
	}
	block, err := aes.NewCipher(cryptKey)
	if err != nil {
		return nil, err
	}
	gcmAsm, err := cipher.NewGCMWithNonceSize(block, len(nonce))
	if err != nil {
		return nil, err
	}
	cryptData := gcmAsm.Seal(nil, nonce, text, nil)
	return cryptData, nil
}

// AES解密
func AesGcmDecrypt(cryptData, cryptKey, nonce []byte) ([]byte, error) {
	if len(cryptData) == 0 {
		return nil, errors.New("cryptData is empty")
	}
	block, err := aes.NewCipher(cryptKey)
	if err != nil {
		return nil, err
	}

	gcmAsm, err := cipher.NewGCMWithNonceSize(block, len(nonce))
	if err != nil {
		return nil, err
	}

	text, err := gcmAsm.Open(nil, nonce, cryptData, nil)
	if err != nil {
		return nil, err
	}

	return text, nil
}

// AES加密不同模式处理
func AesEncrypt(text, cryptKey, nonceStr []byte, mode AesMode) ([]byte, error) {
	switch mode {
	case GCM:
		return AesGcmEncrypt(text, cryptKey, nonceStr)
	default:
		return text, nil
	}
}

// AES解密不同模式处理
func AesDecrypt(cryptData, CryptKey, nonceStr []byte, mode AesMode) ([]byte, error) {
	switch mode {
	case GCM:
		bytes, err := AesGcmDecrypt(cryptData, CryptKey, nonceStr)
		if err != nil {
			return nil, errors.New(GetMessageWithOneParam(MSG_CONFIG_READ_FILE_ERROR, GetMessageWithOneParam(MSG_CONFIG_DESTROYED_ERROR, CliShortName)))
		}
		return bytes, nil
	default:
		return cryptData, nil
	}
}

// 获取用于加密的根密钥
func CreateCryptKey(roots [4]string, nonce string) string {
	cryptKey := xorEncodeStr(roots[0], roots[1])
	cryptKey = xorEncodeStr(cryptKey, roots[2])
	cryptKey = xorEncodeStr(cryptKey, roots[3])
	return string(pbkdf2.Key([]byte(cryptKey), []byte(nonce), 10000, 32, sha256.New))
}

func xorEncodeStr(msg, target string) string {
	kl := len(target)
	if kl == 0 {
		return NullString
	}
	ml := len(msg)
	result := NullString
	for i := 0; i < ml; i++ {
		result += string((target[i%kl]) ^ (msg[i]))
	}
	return result
}

// 生成随机字符串
func GenerateRandomData(length int) (string, error) {

	// 规则 7.4使用crypto/rand包生成安全随机数
	// crypto/rand包提供了密码学安全伪随机数生成器。crypto/rand包中提供了Reader变量，
	// 在Unix-like系统中，Reader读取/dev/urandom生成随机数；
	// 在Linux系统中，Reader使用getrandom生成随机数；
	// 在Windows系统中，Reader使用CryptGenRandom API生成随机数。

	var letters = []rune("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")
	b := make([]rune, length)
	for i := range b {
		index, err := rand.Int(rand.Reader, big.NewInt(62))
		if err != nil {
			return NullString, errors.New(GetMessage(MSG_CONFIG_SET_FAILED))
		}
		b[i] = letters[index.Int64()]
	}
	return string(b), nil
}
