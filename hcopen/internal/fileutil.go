// Package internal
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package internal

import (
	"io/fs"
	"os"
	"path/filepath"
)

func isDir(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}

func writeFile(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(content), 0o644)
}

func copyFile(srcFS fs.FS, srcPath, dstPath string) (int64, error) {
	data, err := fs.ReadFile(srcFS, srcPath)
	if err != nil {
		return 0, err
	}
	if err := os.MkdirAll(filepath.Dir(dstPath), 0o755); err != nil {
		return 0, err
	}
	if err := os.WriteFile(dstPath, data, 0o644); err != nil {
		return 0, err
	}
	return int64(len(data)), nil
}

func resolveOutputPath(cwd, out, assetPath string) string {
	fileName := filepath.Base(assetPath)
	if out == "" {
		return filepath.Join(cwd, fileName)
	}
	resolved := resolvePath(cwd, out)
	if isDir(resolved) {
		return filepath.Join(resolved, fileName)
	}
	return resolved
}

// resolvePath mirrors Node.js path.resolve(cwd, p): when p is absolute it is
// returned as-is, otherwise it is joined with cwd.
func resolvePath(cwd, p string) string {
	if filepath.IsAbs(p) {
		return p
	}
	return filepath.Join(cwd, p)
}
