// Package util
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package util

import (
	"crypto/rand"
	"errors"
	"math/big"
)

// randomLetters 随机字符串字符集
var randomLetters = []rune("0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")

// GenerateRandomData 生成随机字符串
func GenerateRandomData(length int) (string, error) {
	if length < 0 {
		return NullString, errors.New(GetMessage(MSG_RANDOM_GENERATION_FAILED))
	}
	b := make([]rune, length)
	for i := range b {
		index, err := rand.Int(rand.Reader, big.NewInt(62))
		if err != nil {
			return NullString, errors.New(GetMessage(MSG_RANDOM_GENERATION_FAILED))
		}
		b[i] = randomLetters[index.Int64()]
	}
	return string(b), nil
}
