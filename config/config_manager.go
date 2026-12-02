// Package config
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"hwcloudcli/common"
	"hwcloudcli/util"
)

const (
	DefaultProfileName = "default"
)

// NewConfigManager 创建明文读写配置管理器
func NewConfigManager(configPath string) *ConfigManager {
	return &ConfigManager{
		loader: NewLoader(configPath),
		saver:  NewSaver(configPath),
	}
}

func (m *ConfigManager) GetLoader() *Loader {
	return m.loader
}

func (m *ConfigManager) GetSaver() *Saver {
	return m.saver
}

func (m *ConfigManager) Init(params InitParams) error {
	c := &configuration{
		Language:       util.GetOsLang(),
		AgreePrivacy:   GetAgreePrivacyByEnv(),
		Warning:        util.TrueStr,
		CurrentProfile: DefaultProfileName,
		Profiles: []Profile{
			{
				ProfileName:         DefaultProfileName,
				AuthMode:            common.AkSk,
				AccessKeyId:         params.AccessKeyId,
				SecretAccessKey:     params.SecretAccessKey,
				SecurityToken:       params.SecurityToken,
				Region:              params.Region,
				CliSkipSecureVerify: util.FalseStr,
				ReadTimeout:         DefaultReadTimeout,
				ConnectTimeout:      DefaultConnectTimeout,
			},
		},
	}

	return m.saver.Save(c)
}

func (m *ConfigManager) Load() (*LoadResult, error) {
	cfg, err := m.loader.Load()
	if err != nil {
		return nil, err
	}
	return &LoadResult{Config: cfg}, nil
}

func (m *ConfigManager) SetLoader(loader *Loader) {
	m.loader = loader
}

func (m *ConfigManager) SetSaver(saver *Saver) {
	m.saver = saver
}
