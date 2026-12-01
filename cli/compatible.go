// Package cli
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"hwcloudcli/common"
	"hwcloudcli/util"
)

func Compatible() {
	// 下线记录用户历史命令功能，删除history.log文件
	util.RemovePath(filepath.Join(common.RootPath, "history.log"), filepath.Join(common.GetMetadataPath(), "custom")+string(os.PathSeparator))

	// 修改XXX.log.XXX名称为XXX.XXX.log
	logFile, err := os.ReadDir(common.GetLogPath())
	if err != nil {
		return
	}
	for _, fi := range logFile {
		if fi.IsDir() || !strings.HasPrefix(fi.Name(), util.CliShortName+util.CliLogFileSuffix) {
			continue
		}
		nameList := strings.Split(fi.Name(), util.Separator)
		if len(nameList) == 3 {
			newLogName := util.CliShortName + util.Separator + nameList[2] + util.CliLogFileSuffix
			oldPath := filepath.Join(common.GetLogPath(), fi.Name())
			newPath := filepath.Join(common.GetLogPath(), newLogName)
			if err := util.RenamePath(oldPath, newPath); err != nil {
				util.CLIDebug(fmt.Sprintf("Failed to rename log file %s -> %s: %v", oldPath, newPath, err))
			}
		}
	}
}
