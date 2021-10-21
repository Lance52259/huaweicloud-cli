// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
// +build windows

package util

import (
    "fmt"
    "os"
    "syscall"
    "time"
)

const retryInterval = 100 * time.Millisecond

// 获取文件锁
func GetFileLock(file *os.File) error {
    dll, err := syscall.LoadLibrary("kernel32.dll")
    if err != nil {
        return fmt.Errorf("failed to load kernel32.dll")
    }
    defer syscall.FreeLibrary(dll)

    lockFileFunc, err := syscall.GetProcAddress(dll, "LockFile")
    if err != nil {
        return fmt.Errorf("file lock is not supported")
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
        return fmt.Errorf("failed to load kernel32.dll")
    }
    defer syscall.FreeLibrary(dll)
    unlockFileFunc, err := syscall.GetProcAddress(dll, "UnlockFile")
    if err != nil {
        return fmt.Errorf("file lock is not supported")
    }
    result, _, _ := syscall.Syscall6(unlockFileFunc, 5, file.Fd(), 0, 0, 0, 1, 0)
    if int(result) == 0 {
        return fmt.Errorf("failed to unlock metadata file")
    }
    return nil
}
