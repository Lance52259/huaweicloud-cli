// Package config
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2026. All rights reserved.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type SaverV2 struct {
	configPath  string
	fileWriter  func(string, []byte) error
	atomicWrite bool
}

func NewSaverV2(configPath string) *SaverV2 {
	return &SaverV2{
		configPath: configPath,
		fileWriter: func(path string, data []byte) error {
			return os.WriteFile(path, data, 0600)
		},
		atomicWrite: true,
	}
}

func (s *SaverV2) Save(cfg *V2Config) error {
	data, err := s.marshalConfig(cfg)
	if err != nil {
		return err
	}

	if s.atomicWrite {
		return s.writeConfigFileAtomic(s.configPath, data)
	}
	return s.fileWriter(s.configPath, data)
}

func (s *SaverV2) marshalConfig(cfg *V2Config) ([]byte, error) {
	cfg.ConfigVersion = "2"
	return json.MarshalIndent(cfg, "", "  ")
}

func (s *SaverV2) writeConfigFileAtomic(path string, data []byte) error {
	dir := filepath.Dir(path)
	tmpFile, err := os.CreateTemp(dir, "config-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmpFile.Name()

	defer os.Remove(tmpPath)

	if _, err := tmpFile.Write(data); err != nil {
		tmpFile.Close()
		return err
	}
	if err := tmpFile.Close(); err != nil {
		return err
	}

	if err := os.Chmod(tmpPath, 0600); err != nil {
		return err
	}

	if err := os.Rename(tmpPath, path); err != nil {
		// Windows 上目标文件已存在时 os.Rename 可能失败，尝试先删除目标再重试
		if removeErr := os.Remove(path); removeErr != nil && !os.IsNotExist(removeErr) {
			return err
		}
		if err := os.Rename(tmpPath, path); err != nil {
			return err
		}
	}

	return nil
}

func (s *SaverV2) SetFileWriter(writer func(string, []byte) error) {
	s.fileWriter = writer
}

func (s *SaverV2) SetAtomicWrite(atomic bool) {
	s.atomicWrite = atomic
}
