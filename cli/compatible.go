// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package cli

import (
	"hwcloudcli/meta"
	"hwcloudcli/util"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
)

func Compatible() {
	// 下线记录用户历史命令功能，删除history.log文件
	util.RemovePath(filepath.Join(meta.RootPath, "history.log"), filepath.Join(meta.GetMetadataPath(), "custom")+string(os.PathSeparator))

	// 修改XXX.log.XXX名称为XXX.XXX.log
	logFile, err := ioutil.ReadDir(meta.GetLogPath())
	if err == nil {
		for _, fi := range logFile {
			if fi.IsDir() || !strings.HasPrefix(fi.Name(), util.CliShortName+util.CliLogFileSuffix) {
				continue
			}
			nameList := strings.Split(fi.Name(), util.Separator)
			if len(nameList) == 3 {
				newLogName := util.CliShortName + util.Separator + nameList[2] + util.CliLogFileSuffix
				_ = util.RenamePath(filepath.Join(meta.GetLogPath(), fi.Name()), filepath.Join(meta.GetLogPath(), newLogName))
			}
		}
	}
}
