// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
//go:build windows
// +build windows

package util

import (
	"errors"
	"os"
	"syscall"
	"time"
)

const retryInterval = 100 * time.Millisecond

// 获取文件锁
func GetFileLock(file *os.File) error {
	dll, err := syscall.LoadLibrary("kernel32.dll")
	if err != nil {
		return errors.New("failed to load kernel32.dll")
	}
	defer syscall.FreeLibrary(dll)

	lockFileFunc, err := syscall.GetProcAddress(dll, "LockFile")
	if err != nil {
		return errors.New("file lock is not supported")
	}
	for {
		result, _, _ := syscall.Syscall6(lockFileFunc, 5, file.Fd(), 0, 0, 0, 1, 0)
		if int(result) != 0 {
			// get lock
			break
		}
		time.Sleep(retryInterval)
	}
	return nil
}

// 释放文件锁
func ReleaseFileLock(file *os.File) error {
	dll, err := syscall.LoadLibrary("kernel32.dll")
	if err != nil {
		return errors.New("failed to load kernel32.dll")
	}
	defer syscall.FreeLibrary(dll)
	unlockFileFunc, err := syscall.GetProcAddress(dll, "UnlockFile")
	if err != nil {
		return errors.New("file lock is not supported")
	}
	result, _, _ := syscall.Syscall6(unlockFileFunc, 5, file.Fd(), 0, 0, 0, 1, 0)
	if int(result) == 0 {
		return errors.New("failed to unlock metadata file")
	}
	return nil
}

// 获取系统语言
func GetOsLang() string {
	dllKernel := syscall.NewLazyDLL("Kernel32.dll")
	proc := dllKernel.NewProc("GetUserDefaultUILanguage")
	langId, _, _ := proc.Call()
	// 此处忽略返回的error，因为可能会返回windows.ERROR_SUCCESS (0)错误，实际成功
	// 2052：此LangId在Windows系统中标识简体中文
	if langId == 2052 {
		return LangCn
	}
	return LangEn
}
