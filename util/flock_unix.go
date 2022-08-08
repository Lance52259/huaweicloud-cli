// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
//go:build !windows
// +build !windows

package util

import (
	"os"
	"syscall"
)

// 获取文件锁
func GetFileLock(file *os.File) error {
	return syscall.Flock(int(file.Fd()), syscall.LOCK_EX)
}

// 释放文件锁
func ReleaseFileLock(file *os.File) error {
	return syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
}
