// +build !windows

package util

import (
    "os"
    "syscall"
)

func GetFileLock(file *os.File) error {
    return syscall.Flock(int(file.Fd()), syscall.LOCK_EX)
}

func ReleaseFileLock(file *os.File) error {
    return syscall.Flock(int(file.Fd()), syscall.LOCK_UN)
}
