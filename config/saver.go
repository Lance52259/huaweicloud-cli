// Package config
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

type Saver struct {
	configPath  string
	fileWriter  func(string, []byte) error
	atomicWrite bool
}

func NewSaver(configPath string) *Saver {
	return &Saver{
		configPath: configPath,
		fileWriter: func(path string, data []byte) error {
			return os.WriteFile(path, data, 0600)
		},
		atomicWrite: true,
	}
}

func (s *Saver) Save(cfg *configuration) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}

	if s.atomicWrite {
		return s.writeConfigFileAtomic(s.configPath, data)
	}
	return s.fileWriter(s.configPath, data)
}

func (s *Saver) writeConfigFileAtomic(path string, data []byte) error {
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

func (s *Saver) SetFileWriter(writer func(string, []byte) error) {
	s.fileWriter = writer
}

func (s *Saver) SetAtomicWrite(atomic bool) {
	s.atomicWrite = atomic
}
