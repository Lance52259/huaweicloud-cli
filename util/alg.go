// Package util
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package util

import (
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"golang.org/x/crypto/pbkdf2"
	"math/big"
)

const (
	// Deprecated: 旧版固定 Nonce，存在 GCM Nonce 重用风险。V2 加密体系使用 crypto/v2 包的随机 Nonce 生成器。
	Nonce string = "8u2w2v1l2g2n"
	aesGCMKeyLen int    = 32
	sm4GCMKeyLen int    = 16
	// Deprecated: 旧版 Nonce 长度为 32 字节（非 GCM 标准）。V2 使用 12 字节标准 Nonce。
	GCMNonceLen int = 32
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

// Deprecated: 旧版密钥派生使用 XOR 混合（无密码学扩散性）+ PBKDF2（仅 10000 次迭代）。
// V2 加密体系使用 crypto/v2.GenerateCryptKey 随机生成 CryptKey + MasterKey 加密存储。
func CreateCryptKey(localDea Dea, roots [4]string, nonce string) string {
	cryptKey := xorEncodeStr(roots[0], roots[1])
	cryptKey = xorEncodeStr(cryptKey, roots[2])
	cryptKey = xorEncodeStr(cryptKey, roots[3])
	return string(pbkdf2.Key([]byte(cryptKey), []byte(nonce), 10000, GetDeaEncryptor(localDea).GetKeyLen(), sha256.New))
}

// Deprecated: XOR 运算天然可逆，无密码学扩散效应。V2 不再使用此函数。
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

// GetDeaEncryptor 返回指定算法的加密器。
// Deprecated: UnknownDea 回退到 AES 的行为是旧版兼容逻辑，非国密站点将 LocalDea 设为 UnknownDea。
// V2 加密体系完成后将移除此回退，调用方应显式指定算法。
func GetDeaEncryptor(d Dea) DeaEncryptor {
	encryptor, ok := deaEncryptorMap[d]
	if ok && encryptor != nil {
		return encryptor
	}
	return NewAesEncryptor()
}
