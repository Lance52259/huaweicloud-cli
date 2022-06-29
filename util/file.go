// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package util

import (
    "os"
)

// 删除文件/文件夹
func RemovePath(paths ...string) {
    for _, path := range paths {
        if _, err := os.Stat(path); !os.IsNotExist(err) {
            err := os.RemoveAll(path)
            if err != nil {
                CLIDebug("Failed to delete file. File path: " + path)
            }
        }
    }
}

// 重命名文件/文件夹
func RenamePath(oldPath, newPath string) {
    if _, err := os.Stat(oldPath); err == nil {
        if err := os.Rename(oldPath, newPath); err != nil {
            CLIDebug("Failed to rename file. Current name: " + oldPath)
        }
    }
}
