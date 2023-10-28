// Package cli
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package cli

import (
	"hwcloudcli/common"
	"hwcloudcli/util"
	"os"
	"path/filepath"
	"strings"
)

func Compatible() {
	// 下线记录用户历史命令功能，删除history.log文件
	util.RemovePath(filepath.Join(common.RootPath, "history.log"), filepath.Join(common.GetMetadataPath(), "custom")+string(os.PathSeparator))

	// 修改XXX.log.XXX名称为XXX.XXX.log
	logFile, err := os.ReadDir(common.GetLogPath())
	if err == nil {
		for _, fi := range logFile {
			if fi.IsDir() || !strings.HasPrefix(fi.Name(), util.CliShortName+util.CliLogFileSuffix) {
				continue
			}
			nameList := strings.Split(fi.Name(), util.Separator)
			if len(nameList) == 3 {
				newLogName := util.CliShortName + util.Separator + nameList[2] + util.CliLogFileSuffix
				_ = util.RenamePath(filepath.Join(common.GetLogPath(), fi.Name()), filepath.Join(common.GetLogPath(), newLogName))
			}
		}
	}
}
