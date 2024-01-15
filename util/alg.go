// Package util
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2024. All rights reserved.
package util

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"golang.org/x/crypto/pbkdf2"
	"math/big"
)

const (
	Nonce        string = "8u2w2v1l2g2n"
	aesGCMKeyLen int    = 32
	sm4GCMKeyLen int    = 16
	GCMNonceLen  int    = 32
)

var (
	deaEncryptorMap = map[Dea]DeaEncryptor{
		IntlDea: NewAesEncryptor(),
		GMDea:   NewSM4Encryptor(),
	}
)

type DeaEncryptor interface {
	GetKeyLen() int
	GetNonceLen() int
	Encrypt(text, cryptKey, nonceStr []byte) ([]byte, error)
	Decrypt(cryptData, CryptKey, nonceStr []byte) ([]byte, error)
}

// CreateCryptKey 获取用于加密的根密钥
func CreateCryptKey(localDea Dea, roots [4]string, nonce string) string {
	cryptKey := xorEncodeStr(roots[0], roots[1])
	cryptKey = xorEncodeStr(cryptKey, roots[2])
	cryptKey = xorEncodeStr(cryptKey, roots[3])
	return string(pbkdf2.Key([]byte(cryptKey), []byte(nonce), 10000, GetDeaEncryptor(localDea).GetKeyLen(), sha256.New))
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

// GenerateRandomData 生成随机字符串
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

func GetDeaEncryptor(d Dea) DeaEncryptor {
	encryptor, ok := deaEncryptorMap[d]
	if ok && encryptor != nil {
		return encryptor
	}
	return NewAesEncryptor()
}
