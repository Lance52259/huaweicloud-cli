// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package meta

import (
	"hwcloudcli/util"
	"io/ioutil"
	"math"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// 获取元数据存放路径
func GetMetadataPath() string {
	return MetadataPath
}

// 获取根路径
func GetLogPath() string {
	return LogPath
}

// 获取模板元数据存放路径
func GetTemplateMetaPath() string {
	return TemplatePath
}

// 初始化用户非缓存元数据文件目录
func SetDefaultPath() error {
	homePath, err := util.GetHomePath()
	if err != nil {
		return util.CliTagError(util.GetMessageWithOneParam(util.MSG_GET_CURRENT_USER_HOME_ERROR, err.Error()))
	}
	RootPath = filepath.Join(homePath, util.Separator+util.CliShortName)
	LogPath = filepath.Join(RootPath, logPathName)
	_ = util.MakeDirIfNotExist(RootPath, LogPath)
	RootsFilePath = filepath.Join(RootPath, cipherFile)
	ConfigPath = filepath.Join(RootPath, configFile)
	RootKeyPath = filepath.Join(RootPath, cipherRoot)
	return nil
}

// 初始化元数据存放目录
func SetMetadataPath(offlineMode string) {
	if offlineMode == util.TrueStr {
		MetadataPath = filepath.Join(RootPath, OfflineMetaRepo)
	} else {
		MetadataPath = filepath.Join(RootPath, OnlineMetaRepo)
	}
	TemplatePath = filepath.Join(MetadataPath, TemplateMeta)
	_ = util.MakeDirIfNotExist(MetadataPath, TemplatePath)
}

// 获取指定服务的元数据存放路径
func GetServicePath(service string) string {
	return filepath.Join(GetTemplateMetaPath(), strings.ToLower(service))
}

// 获取指定服务的接口列表文件路径
func GetFullFileName(service string, file string) string {
	return filepath.Join(GetServicePath(service), file)
}

// 更新本地operation/endpoint列表文件内容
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

// 设置元数据过期时间
func SetMetaExpireTime() {
	if !IsBetaEnv() {
		for key := range cliDataExpireTime {
			if key == ParamCacheType {
				cliDataExpireTime[key] = math.MaxInt64 // never
			} else {
				cliDataExpireTime[key] = 60 * 60 * 24 // one day
			}
		}
	}
}

// 设置cli名称及短名
func SetCliName() {
	if Environment == G42GammaEnvironment {
		util.CliName = "G42Cloud CLI"
		util.CliShortName = "g42"
	} else {
		util.CliName = "KooCLI"
		util.CliShortName = "hcloud"
	}
}

// 判断是否为内网（beta）环境
func IsBetaEnv() bool {
	return Environment == BetaEnvironment
}

// 获取services文件路径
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

// 获取服务的endpoints文件路径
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

// 获取服务的operations文件路径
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

// 判断当前目录及任意子目录下存在任意一个文件
func IsAnyFileExistInDir(dirPath, currentPath string) bool {
	fileInfo, err := os.Stat(filepath.Join(dirPath, currentPath))
	if err != nil {
		return !os.IsNotExist(err)
	}
	if !fileInfo.IsDir() {
		return true
	}
	dirPath = filepath.Join(dirPath, currentPath)
	originPath, err := ioutil.ReadDir(dirPath)
	if err != nil {
		return true
	}
	for _, path := range originPath {
		if IsAnyFileExistInDir(dirPath, path.Name()) {
			return true
		}
	}
	return false
}
