// Package v2
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package v2

import (
	"crypto/rand"
)

const NonceSize = 12

type Noncer interface {
	GenerateNonce() ([]byte, error)
}

type CryptoNonceGenerator struct{}

func NewCryptoNonceGenerator() *CryptoNonceGenerator {
	return &CryptoNonceGenerator{}
}

func (g *CryptoNonceGenerator) GenerateNonce() ([]byte, error) {
	nonce := make([]byte, NonceSize)
	_, err := rand.Read(nonce)
	if err != nil {
		return nil, err
	}
	return nonce, nil
}
