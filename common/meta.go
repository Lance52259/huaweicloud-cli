// Package common
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package common

import (
	"os"
	"path/filepath"
	"strings"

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

// GetTemplateMetaPath 获取模板元数据存放路径
func GetTemplateMetaPath() string {
	return TemplatePath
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
	return nil
}

// SetMetadataPath 初始化元数据存放目录
func SetMetadataPath(offlineMode string) {
	if offlineMode == util.TrueStr {
		MetadataPath = filepath.Join(RootPath, OfflineMetaRepo)
	} else {
		MetadataPath = filepath.Join(RootPath, OnlineMetaRepo)
	}
	TemplatePath = filepath.Join(MetadataPath, TemplateMeta)
	_ = util.MakeDirIfNotExist(MetadataPath, TemplatePath)
}

// GetServicePath 获取指定服务的元数据存放路径
func GetServicePath(service string) string {
	basePath := GetTemplateMetaPath()
	fullPath := filepath.Join(basePath, strings.ToLower(service))
	// 用 filepath.Rel 精确校验路径未逃逸，允许 .. 开头的合法文件名
	rel, err := filepath.Rel(basePath, fullPath)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return basePath
	}
	return fullPath
}

// GetFullFileName 获取指定服务的接口列表文件路径
func GetFullFileName(service string, file string) string {
	return filepath.Join(GetServicePath(service), file)
}

// GetServicesMetaPath 获取services文件路径
func GetServicesMetaPath(offlineFlag bool) string {
	var servicesName string
	if offlineFlag {
		servicesName = ServiceListOriginCnFile
		if util.RequestHeaderLang == util.RequestHeaderEn {
			servicesName = ServiceListOriginEnFile
		}
	} else {
		servicesName = ServiceListCnFile
		if util.RequestHeaderLang == util.RequestHeaderEn {
			servicesName = ServiceListEnFile
		}
	}
	return filepath.Join(GetMetadataPath(), servicesName)
}

// GetEndpointsMetaPath 获取服务的endpoints文件路径
func GetEndpointsMetaPath(service string, offlineFlag bool) string {
	var endpointsName string
	if offlineFlag {
		endpointsName = EndpointsOriginCnFile
		if util.RequestHeaderLang == util.RequestHeaderEn {
			endpointsName = EndpointsOriginEnFile
		}
	} else {
		endpointsName = EndpointsCnFile
		if util.RequestHeaderLang == util.RequestHeaderEn {
			endpointsName = EndpointsEnFile
		}
	}
	return GetFullFileName(service, endpointsName)
}

// GetOperationsMetaPath 获取服务的operations文件路径
func GetOperationsMetaPath(service string, offlineFlag bool) string {
	var apisName string
	if offlineFlag {
		apisName = ApiListOriginCnFile
		if util.RequestHeaderLang == util.RequestHeaderEn {
			apisName = ApiListOriginEnFile
		}
	} else {
		apisName = ApiListCnFile
		if util.RequestHeaderLang == util.RequestHeaderEn {
			apisName = ApiListEnFile
		}
	}
	return GetFullFileName(service, apisName)
}

// IsAnyFileExistInDir 判断当前目录及任意子目录下存在任意一个文件
func IsAnyFileExistInDir(parentPath, currentPath string) bool {
	fileInfo, err := os.Stat(filepath.Join(parentPath, currentPath))
	if err != nil {
		return !os.IsNotExist(err)
	}
	if !fileInfo.IsDir() {
		return true
	}
	parentPath = filepath.Join(parentPath, currentPath)
	originPath, err := os.ReadDir(parentPath)
	if err != nil {
		return true
	}
	for _, path := range originPath {
		if IsAnyFileExistInDir(parentPath, path.Name()) {
			return true
		}
	}
	return false
}
