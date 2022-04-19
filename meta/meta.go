// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package meta

import (
    "hwcloudcli/util"
    "io/ioutil"
    "math"
    "os"
    "path/filepath"
    "strings"
)

func setRootPath(rootPath string) {
    _ = util.MakeDirIfNotExist(rootPath)
    util.RootPath = rootPath
}

// 获取根路径
func GetRootPath() string {
    return util.RootPath
}

func setMetadataPath(metadataPath string) {
    _ = util.MakeDirIfNotExist(metadataPath)
    MetadataPath = metadataPath
}

// 获取元数据存放路径
func GetMetadataPath() string {
    return MetadataPath
}

func setLogPath(logPath string) {
    _ = util.MakeDirIfNotExist(logPath)
    LogPath = logPath
}

// 获取根路径
func GetLogPath() string {
    return LogPath
}

func setTemplateMetaPath(templatePath string) {
    _ = util.MakeDirIfNotExist(templatePath)
    TemplatePath = templatePath
}

// 获取模板元数据存放路径
func GetTemplateMetaPath() string {
    return TemplatePath
}

// 初始化元数据存放目录
func SetDefaultPath() error {
    homePath, err := util.GetHomePath()
    if err != nil {
        return err
    }
    setRootPath(filepath.Join(homePath, ".hcloud"))
    setMetadataPath(filepath.Join(GetRootPath(), OnlineMetaRepo))
    setTemplateMetaPath(filepath.Join(GetMetadataPath(), TemplateMeta))
    setLogPath(filepath.Join(GetRootPath(), logPathName))
    return nil
}

// 获取指定服务的元数据存放路径
func GetServicePath(service string) string {
    return filepath.Join(GetTemplateMetaPath(), strings.ToLower(service))
}

// 获取指定服务的接口列表文件路径
func GetFullFileName(service string, file string) string {
    return filepath.Join(GetServicePath(service), file)
}

// 移除服务目录下的\.hcloud\metaRepo\template\xxx\region_list\目录下的xxx_xx_regionlist[_xx].json
func removeRegionList(apiPath string) bool {
    regionFilePath := filepath.Join(apiPath, RegionListDir)
    regionListPath, err := ioutil.ReadDir(regionFilePath)
    if err != nil {
        if os.IsNotExist(err) {
            return true
        } else if os.IsPermission(err) {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_CACHE_CLEAR_FAILED_BY_PERMISSION_ERROR, regionFilePath))
        } else {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_CACHE_CLEAR_FAILED_UNKNOWN_ERROR, err.Error()))
        }
        return false
    }
    for _, regionFile := range regionListPath {
        if !regionFile.IsDir() && strings.Contains(regionFile.Name(), RegionListFile) {
            util.RemovePath(filepath.Join(regionFilePath, regionFile.Name()))
        }
    }
    removeDirIfEmpty(regionFilePath)
    return true
}

// 删除模板元数据目录下的所有缓存数据
func removeTemplate() bool {
    cleanResult := true
    templateMetaPath := GetTemplateMetaPath()
    templatePath, err := ioutil.ReadDir(templateMetaPath)
    if err != nil {
        if os.IsNotExist(err) {
            return true
        } else if os.IsPermission(err) {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_CACHE_CLEAR_FAILED_BY_PERMISSION_ERROR, GetTemplateMetaPath()))
        } else {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_CACHE_CLEAR_FAILED_UNKNOWN_ERROR, err.Error()))
        }
        return false
    }
    var tempFilePath string
    for _, serviceDir := range templatePath {
        tempFilePath = filepath.Join(templateMetaPath, serviceDir.Name())
        servicePath, err := ioutil.ReadDir(tempFilePath)
        if err != nil {
            if os.IsNotExist(err) {
                continue
            } else if os.IsPermission(err) {
                util.Warnln(util.GetMessageWithOneParam(util.MSG_CACHE_CLEAR_FAILED_BY_PERMISSION_ERROR, tempFilePath))
            } else {
                util.Warnln(util.GetMessageWithOneParam(util.MSG_CACHE_CLEAR_FAILED_UNKNOWN_ERROR, err.Error()))
            }
            cleanResult = false
            continue
        }
        apiPath := GetServicePath(serviceDir.Name())
        if !removeServiceTemplate(servicePath, apiPath) && cleanResult {
            cleanResult = false
        }
    }
    removeDirIfEmpty(templateMetaPath)
    return cleanResult
}

// 删除服务列表缓存数据\.hcloud\metaRepo\template\xxx\目录下的 xxx_xx_regionxx_xx.yaml; apis[_xx].json; versions_xx.json; endpoints_xx.json; region_list文件夹下的文件
func removeServiceTemplate(servicePath []os.FileInfo, apiPath string) bool {
    cleanResult := true
    for _, apiFile := range servicePath {
        if !apiFile.IsDir() {
            if strings.HasSuffix(apiFile.Name(), YamlSuffix) || util.IsElemInSlice(apiFile.Name(), apiNeedClearFileList) {
                util.RemovePath(filepath.Join(apiPath, apiFile.Name()))
            }
        } else if apiFile.Name() == RegionListDir {
            if !removeRegionList(apiPath) && cleanResult {
                cleanResult = false
            }
        }
    }
    removeDirIfEmpty(apiPath)
    return cleanResult
}

// 若当前目录为空，则删除目录
func removeDirIfEmpty(path string) {
    apiListPath, err := ioutil.ReadDir(path)
    if err == nil && len(apiListPath) == 0 {
        util.RemovePath(path)
    }
}

// 删除服务列表缓存数据\.hcloud\metaRepo\service[_xx].json
func removeSystemCache() bool {
    metadataPath := GetMetadataPath()
    metaPath, err := ioutil.ReadDir(metadataPath)
    if err != nil {
        if os.IsNotExist(err) {
            return true
        }
        if os.IsPermission(err) {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_CACHE_CLEAR_FAILED_BY_PERMISSION_ERROR, GetMetadataPath()))
        } else {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_CACHE_CLEAR_FAILED_UNKNOWN_ERROR, err.Error()))
        }
        return false
    }
    for _, subMeta := range metaPath {
        if !subMeta.IsDir() && util.IsElemInSlice(subMeta.Name(), serviceNeedClearFileList) {
            util.RemovePath(filepath.Join(metadataPath, subMeta.Name()))
        }
    }
    removeDirIfEmpty(metadataPath)
    return true
}

// 删除服务列表及模板元数据目录下的所有缓存数据
func ClearMeta() {
    cleanTemplateResult := removeTemplate()
    cleanSystemCacheResult := removeSystemCache()
    if cleanTemplateResult && cleanSystemCacheResult {
        util.Infoln(util.GetMessage(util.MSG_CACHE_CLEAR_SUCCESS))
    } else {
        util.Infoln(util.GetMessage(util.MSG_CACHE_CLEAR_HALF_SUCCESS))
    }
}

// 设置元数据过期时间
func SetMetaExpireTime() {
    if EnvType != BetaEnvironment {
        for key := range cliDataExpireTime {
            if key == ParamCacheType {
                cliDataExpireTime[key] = math.MaxInt64 // never
            } else {
                cliDataExpireTime[key] = 60 * 60 * 24 // one day
            }
        }
    }
}

// 更新本地endpoint列表文件内容
func RefreshLocalCache(service string, cacheType CacheType, date CliData) {
    var fileName string
    switch cacheType {
    case OperationCacheType:
        apiListName := ApiListCnFile
        if util.RequestHeaderLang == util.RequestHeaderEn {
            apiListName = ApiListEnFile
        }
        fileName = GetFullFileName(service, apiListName)
    case VersionCacheType:
        versionListName := VersionsCnFile
        if util.RequestHeaderLang == util.RequestHeaderEn {
            versionListName = VersionsEnFile
        }
        fileName = GetFullFileName(service, versionListName)
    case EndpointCacheType:
        endpointsName := EndpointsCnFile
        if util.RequestHeaderLang == util.RequestHeaderEn {
            endpointsName = EndpointsEnFile
        }
        fileName = GetFullFileName(service, endpointsName)
    default:
        return
    }
    servicePath := GetServicePath(service)
    err := util.MakeDirIfNotExist(servicePath)
    if err == nil {
        newCache := NewFileCache(cacheType, fileName, date, true)
        newCache.Write()
    }
}
