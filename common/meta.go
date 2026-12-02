// Package common
// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package common

import (
	"path/filepath"

	"hwcloudcli/util"
)

// GetMetadataPath 获取元数据存放路径
func GetMetadataPath() string {
	return MetadataPath
}

// GetLogPath 获取根路径
func GetLogPath() string {
	return LogPath
}

// SetCliNameAndDefaultPath 初始化用户非缓存元数据文件目录
func SetCliNameAndDefaultPath() error {
	util.SetCliName()
	return setDefaultPath()
}

func setDefaultPath() error {
	homePath, err := util.GetHomePath()
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_GET_CURRENT_USER_HOME_ERROR, err.Error()))
	}
	RootPath = filepath.Join(homePath, util.Separator+util.CliShortName)
	LogPath = filepath.Join(RootPath, logPathName)
	if err := util.MakeDirIfNotExist(RootPath, LogPath); err != nil {
		util.CLIDebug("Failed to create log directory: " + err.Error())
	}
	ConfigPath = filepath.Join(RootPath, configFile)
	MetadataPath = filepath.Join(RootPath, MetaOrigin)
	return nil
}
