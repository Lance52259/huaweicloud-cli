// Package meta
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package meta

import (
	"hwcloudcli/util"
	"os"
	"path/filepath"
	"strings"
	"time"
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
	CipherFilePath = filepath.Join(RootPath, cipherFile)
	ConfigPath = filepath.Join(RootPath, configFile)
	RootFolderPath = filepath.Join(RootPath, cipherRoot)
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
	return filepath.Join(GetTemplateMetaPath(), strings.ToLower(service))
}

// GetFullFileName 获取指定服务的接口列表文件路径
func GetFullFileName(service string, file string) string {
	return filepath.Join(GetServicePath(service), file)
}

// RefreshLocalCache 更新本地operation/endpoint列表文件内容
func RefreshLocalCache(service string, cacheType CacheType, date CliData) {
	var fileName string
	switch cacheType {
	case OperationCacheType:
		fileName = ApiListCnFile
		if util.RequestHeaderLang == util.RequestHeaderEn {
			fileName = ApiListEnFile
		}
	case EndpointCacheType:
		fileName = EndpointsCnFile
		if util.RequestHeaderLang == util.RequestHeaderEn {
			fileName = EndpointsEnFile
		}
	default:
		return
	}
	targetFileName := GetFullFileName(service, fileName)
	servicePath := GetServicePath(service)
	if util.MakeDirIfNotExist(servicePath) == nil {
		newCache := NewFileCache(cacheType, targetFileName, date, true)
		newCache.Write()
	}
}

func RefreshServiceLocalCache(fileName string, items []ServiceDefinition) {
	serviceList := &ServiceList{}
	serviceList.UpdateTime = time.Now().Unix()
	serviceList.Items = items
	newCache := NewFileCache(ServiceCacheType, fileName, serviceList, true)
	newCache.Write()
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
