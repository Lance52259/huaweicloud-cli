// Package common
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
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
	_ = util.MakeDirIfNotExist(RootPath, LogPath)
	ConfigPath = filepath.Join(RootPath, configFile)
	ConfigExtPath = filepath.Join(RootPath, configExtFile)
	ConfigUnrecoverablePath = filepath.Join(RootPath, configUnrecoverableFile)
	ConfigExtUnrecoverablePath = filepath.Join(RootPath, configExtUnrecoverableFile)
	V1CipherFilePath = filepath.Join(RootPath, v1CipherFile)
	V1RootFolderPath = filepath.Join(RootPath, v1RootDir)
	MetadataPath = filepath.Join(RootPath, MetaOrigin)
	return nil
}
