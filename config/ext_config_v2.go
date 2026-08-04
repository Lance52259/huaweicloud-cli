// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"hwcloudcli/util"
)

var (
	ErrV2ExtConfigParseError = errors.New("v2 extension config file parse error")
)

type V2ExtConfig struct {
	ConfigVersion string         `json:"configVersion"`
	AgreePrivacy  string         `json:"agreePrivacy,omitempty"`
	Warning       string         `json:"warning,omitempty"`
	Profiles      []V2ExtProfile `json:"profiles,omitempty"`
}

type V2ExtProfile struct {
	Name             string    `json:"name"`
	SkipSecureVerify string    `json:"skipSecureVerify"`
	ReadTimeout      int       `json:"readTimeout"`
	ConnectTimeout   int       `json:"connectTimeout"`
	RetryCount       int       `json:"retryCount"`
	ProjectId        string    `json:"projectId"`
	DomainId         string    `json:"domainId"`
	AgencyDomainId   string    `json:"agencyDomainId,omitempty"`
	AgencyDomainName string    `json:"agencyDomainName,omitempty"`
	AgencyName       string    `json:"agencyName,omitempty"`
	SourceProfile    string    `json:"sourceProfile,omitempty"`
	CustomParam      Customs   `json:"customParam,omitempty"`
	SsoParam         *SsoParam `json:"ssoParam,omitempty"`
	SsoAuth          *SsoAuth  `json:"ssoAuth,omitempty"`
	AuthType         string    `json:"authType,omitempty"`
}

type LoaderV2Ext struct {
	configPath string
	fileReader func(string) ([]byte, error)
}

func NewLoaderV2Ext(configPath string) *LoaderV2Ext {
	return &LoaderV2Ext{
		configPath: configPath,
		fileReader: os.ReadFile,
	}
}

func (l *LoaderV2Ext) Load() (*V2ExtConfig, error) {
	data, err := l.fileReader(l.configPath)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrV2ExtConfigParseError, err)
	}

	var cfg V2ExtConfig
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrV2ExtConfigParseError, err)
	}

	return &cfg, nil
}

func (l *LoaderV2Ext) SetFileReader(reader func(string) ([]byte, error)) {
	l.fileReader = reader
}

type SaverV2Ext struct {
	configPath  string
	fileWriter  func(string, []byte) error
	atomicWrite bool
}

func NewSaverV2Ext(configPath string) *SaverV2Ext {
	return &SaverV2Ext{
		configPath: configPath,
		fileWriter: func(path string, data []byte) error {
			return os.WriteFile(path, data, 0600)
		},
		atomicWrite: true,
	}
}

func (s *SaverV2Ext) Save(cfg *V2ExtConfig) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if s.atomicWrite {
		return s.writeConfigFileAtomic(s.configPath, data)
	}
	return s.fileWriter(s.configPath, data)
}

func (s *SaverV2Ext) writeConfigFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmpFile, err := os.CreateTemp(dir, "config-ext-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()
	renameSucceeded := false
	defer func() {
		if !renameSucceeded {
			if rmErr := os.Remove(tmpPath); rmErr != nil {
				util.CLIDebug("Failed to remove temp config file: " + rmErr.Error())
			}
		}
	}()

	if _, err := tmpFile.Write(data); err != nil {
		tmpFile.Close()
		return err
	}
	if err := tmpFile.Sync(); err != nil {
		tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		util.CLIDebug("Failed to close temp config file: " + err.Error())
	}

	if err := os.Chmod(tmpPath, 0600); err != nil {
		return err
	}

	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}
	renameSucceeded = true
	return nil
}

func (s *SaverV2Ext) SetFileWriter(writer func(string, []byte) error) {
	s.fileWriter = writer
}

func (s *SaverV2Ext) SetAtomicWrite(atomic bool) {
	s.atomicWrite = atomic
}
