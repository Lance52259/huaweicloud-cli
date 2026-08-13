// Package securekey
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package securekey

import "github.com/zalando/go-keyring"

const (
	KeyringService = "hwcloudcli"
	KeyringUser    = "masterkey"
)

type KeychainBackend interface {
	Get(service, user string) (string, error)
	Set(service, user, password string) error
	Delete(service, user string) error
}

type DefaultKeychainBackend struct{}

func (b *DefaultKeychainBackend) Get(service, user string) (string, error) {
	return keyring.Get(service, user)
}

func (b *DefaultKeychainBackend) Set(service, user, password string) error {
	return keyring.Set(service, user, password)
}

func (b *DefaultKeychainBackend) Delete(service, user string) error {
	return keyring.Delete(service, user)
}
