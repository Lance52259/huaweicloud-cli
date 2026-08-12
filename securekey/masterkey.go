// Package securekey
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package securekey

import (
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
)

var (
	ErrMasterKeyNotFound = errors.New("master key not found in keychain")
	ErrInvalidMasterKey  = errors.New("invalid master key")
	ErrPasswordRequired  = errors.New("master password is required but not provided")
)

const (
	MasterKeySourceKeyring        = "keyring"
	MasterKeySourceMasterPassword = "masterPassword"
)

type MasterKeyManager struct {
	backend KeychainBackend
}

func NewMasterKeyManager(backend KeychainBackend) *MasterKeyManager {
	return &MasterKeyManager{backend: backend}
}

func (m *MasterKeyManager) Generate() ([]byte, error) {
	key := make([]byte, MasterKeyLen)
	_, err := rand.Read(key)
	return key, err
}

func (m *MasterKeyManager) Persist(masterKey []byte) error {
	if len(masterKey) != MasterKeyLen {
		return ErrInvalidMasterKey
	}
	encoded := base64.StdEncoding.EncodeToString(masterKey)
	return m.backend.Set(KeyringService, KeyringUser, encoded)
}

func (m *MasterKeyManager) LoadFromKeychain() ([]byte, error) {
	encoded, err := m.backend.Get(KeyringService, KeyringUser)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrMasterKeyNotFound, err)
	}
	key, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidMasterKey, err)
	}
	if len(key) != MasterKeyLen {
		return nil, fmt.Errorf("%w: expected %d, got %d", ErrInvalidMasterKey, MasterKeyLen, len(key))
	}
	return key, nil
}

func (m *MasterKeyManager) LoadFromPassword(password []byte, params *Argon2idParams) ([]byte, error) {
	if params == nil {
		params = DefaultArgon2idParams()
	}
	salt, err := base64.StdEncoding.DecodeString(params.Salt)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidMasterKey, err)
	}
	return DeriveMasterKeyFromPassword(password, salt, params), nil
}

func (m *MasterKeyManager) Load(masterKeySource string, password []byte, params *Argon2idParams) ([]byte, error) {
	switch masterKeySource {
	case MasterKeySourceKeyring:
		return m.LoadFromKeychain()
	case MasterKeySourceMasterPassword:
		if len(password) == 0 {
			return nil, ErrPasswordRequired
		}
		return m.LoadFromPassword(password, params)
	default:
		return nil, errors.New("unsupported masterKeySource: " + masterKeySource)
	}
}

func (m *MasterKeyManager) Delete() error {
	return m.backend.Delete(KeyringService, KeyringUser)
}
