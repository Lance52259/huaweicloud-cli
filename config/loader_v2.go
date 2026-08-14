// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
)

var (
	ErrV2ConfigParseError            = errors.New("v2 config file parse error")
	ErrV2IncompatibleVersionError    = errors.New("incompatible config version")
	ErrV2InvalidMasterKeySourceError = errors.New("invalid masterKeySource value")
	ErrV2InvalidEncryptAlgorithm     = errors.New("invalid encryptAlgorithm value")
)

type V2Config struct {
	ConfigVersion        string                  `json:"configVersion"`
	LocalDea             string                  `json:"localDea,omitempty"`
	Crypter              string                  `json:"crypter,omitempty"`
	MasterKeySource      string                  `json:"masterKeySource"`
	EncryptAlgorithm     string                  `json:"encryptAlgorithm,omitempty"`
	MasterPasswordParams *V2MasterPasswordParams `json:"masterPasswordParams,omitempty"`
	Language             string                  `json:"language"`
	Offline              string                  `json:"offline"`
	Current              string                  `json:"current,omitempty"`
	Profiles             []V2Profile             `json:"profiles,omitempty"`
}

type V2Profile struct {
	Name            string      `json:"name"`
	Mode            string      `json:"mode"`
	AccessKeyId     SecureBytes `json:"accessKeyId"`
	SecretAccessKey SecureBytes `json:"secretAccessKey"`
	SecurityToken   SecureBytes `json:"securityToken"`
	Region          string      `json:"region"`
	XAuthToken      SecureBytes `json:"xAuthToken,omitempty"`
	ExpiresAt       string      `json:"expiresAt,omitempty"`
}

type V2MasterPasswordParams struct {
	Salt    string `json:"salt"`
	Time    int    `json:"time"`
	Memory  int    `json:"memory"`
	Threads int    `json:"threads"`
}

type LoaderV2 struct {
	configPath string
	fileReader func(string) ([]byte, error)
}

func NewLoaderV2(configPath string) *LoaderV2 {
	return &LoaderV2{
		configPath: configPath,
		fileReader: os.ReadFile,
	}
}

func (l *LoaderV2) Load() (*V2Config, error) {
	data, err := l.fileReader(l.configPath)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrV2ConfigParseError, err)
	}

	var cfg V2Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrV2ConfigParseError, err)
	}

	if err := l.validateConfig(&cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}

func (l *LoaderV2) validateConfig(cfg *V2Config) error {
	if cfg.ConfigVersion == "" {
		return ErrV2IncompatibleVersionError
	}

	if cfg.ConfigVersion != "2" {
		return ErrV2IncompatibleVersionError
	}

	if cfg.MasterKeySource != "keyring" && cfg.MasterKeySource != "masterPassword" {
		return ErrV2InvalidMasterKeySourceError
	}

	if cfg.EncryptAlgorithm != "" &&
		cfg.EncryptAlgorithm != "AES-256-GCM" && cfg.EncryptAlgorithm != "SM4-128-GCM" {
		return ErrV2InvalidEncryptAlgorithm
	}

	return nil
}

func (l *LoaderV2) SetFileReader(reader func(string) ([]byte, error)) {
	l.fileReader = reader
}

func ReadV2ConfigFile(path string) ([]byte, error) {
	return os.ReadFile(path)
}

func ReadV2ConfigFromReader(reader io.Reader) (*V2Config, error) {
	data, err := io.ReadAll(reader)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrV2ConfigParseError, err)
	}

	var cfg V2Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrV2ConfigParseError, err)
	}

	return &cfg, nil
}
