// Package securekey
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package securekey

import (
	"crypto/rand"
	"encoding/base64"

	"golang.org/x/crypto/argon2"
)

const (
	MasterKeyLen   = 32
	DefaultSaltLen = 16
	DefaultTime    = 3
	DefaultMemory  = 65536
	DefaultThreads = 4
)

type Argon2idParams struct {
	Salt    string
	Time    int
	Memory  int
	Threads int
}

func GenerateSalt() ([]byte, error) {
	salt := make([]byte, DefaultSaltLen)
	_, err := rand.Read(salt)
	return salt, err
}

func GenerateSaltBase64() (string, []byte, error) {
	salt, err := GenerateSalt()
	if err != nil {
		return "", nil, err
	}
	return base64.StdEncoding.EncodeToString(salt), salt, nil
}

func DefaultArgon2idParams() *Argon2idParams {
	return &Argon2idParams{
		Time:    DefaultTime,
		Memory:  DefaultMemory,
		Threads: DefaultThreads,
	}
}

func DeriveMasterKeyFromPassword(password []byte, salt []byte, params *Argon2idParams) []byte {
	if params == nil {
		params = DefaultArgon2idParams()
	}
	return argon2.IDKey(
		password,
		salt,
		uint32(params.Time),
		uint32(params.Memory),
		uint8(params.Threads),
		MasterKeyLen,
	)
}
