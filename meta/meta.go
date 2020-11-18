// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package meta

import (
    "fmt"
    "hwcloudcli/util"
    "io/ioutil"
    "math"
    "os"
    "strings"
)

func setRootPath(rootPath string) {
    _ = util.MakeDirIfNotExist(rootPath)
    RootPath = rootPath
}

// 获取根路径
func GetRootPath() string {
    return RootPath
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

func setCustomMetaPath(customPath string) {
    _ = util.MakeDirIfNotExist(customPath)
    CustomPath = customPath
}

// 获取自定义元数据路径
func GetCustomMetaPath() string {
    return CustomPath
}

// 初始化元数据存放目录
func SetDefaultPath() {
    if util.IsWindows() {
        setRootPath(util.GetHomePath() + "\\.hcloud\\")
        setMetadataPath(GetRootPath() + MetadataName + "\\")
        setTemplateMetaPath(GetMetadataPath() + TemplateMeta + "\\")
        setCustomMetaPath(GetMetadataPath() + CustomMeta + "\\")
        setLogPath(GetRootPath() + logPathName + "\\")
    } else {
        setRootPath(util.GetHomePath() + "/.hcloud/")
        setMetadataPath(GetRootPath() + MetadataName + "/")
        setTemplateMetaPath(GetMetadataPath() + TemplateMeta + "/")
        setCustomMetaPath(GetMetadataPath() + CustomMeta + "/")
        setLogPath(GetRootPath() + logPathName + "/")
    }
}

// 获取指定服务的元数据存放路径
func GetServicePath(service string) string {
    return GetTemplateMetaPath() + strings.ToLower(service) + string(os.PathSeparator)
}

// 获取指定服务的接口列表文件路径
func GetFullFileName(service string, file string) string {
    return GetServicePath(service) + file
}

func removeRegionList(apiPath string) error {
    regionFilePath := apiPath + RegionListDir + string(os.PathSeparator)
    regionListPath, err := ioutil.ReadDir(apiPath + RegionListDir)
    if err != nil {
        return err
    }
    for _, regionFile := range regionListPath {
        if !regionFile.IsDir() && strings.Contains(regionFile.Name(), RegionListFile) {
            _ = os.Remove(regionFilePath + regionFile.Name())
        }
    }
    return nil
}

// 删除模板元数据目录下的所有缓存数据
func removeTemplate() {
    templatePath, err := ioutil.ReadDir(GetTemplateMetaPath())
    if err != nil {
        util.CLIDebug(fmt.Sprintf("Failed to get template path,err: %v.", err))
        return
    }
    for _, serviceDir := range templatePath {
        servicePath, err := ioutil.ReadDir(GetTemplateMetaPath() + serviceDir.Name())
        if err != nil {
            continue
        }

        apiPath := GetServicePath(serviceDir.Name())
        removeServiceTemplate(servicePath, apiPath)
    }
}

func removeServiceTemplate(servicePath []os.FileInfo, apiPath string) {
    for _, apiFile := range servicePath {
        if !apiFile.IsDir() && strings.HasSuffix(apiFile.Name(), YamlSuffix) {
            _ = os.Remove(apiPath + apiFile.Name())
            continue
        }

        if !apiFile.IsDir() && apiFile.Name() == ApiListFile {
            _ = os.Remove(apiPath + ApiListFile)
            continue
        }

        if !apiFile.IsDir() && apiFile.Name() == EndpointFile {
            _ = os.Remove(apiPath + EndpointFile)
            continue
        }

        if apiFile.IsDir() && apiFile.Name() == RegionListDir {
            err := removeRegionList(apiPath)
            if err != nil {
                util.CLIDebug(fmt.Sprintf("Failed to remove regions,err: %v.", err))
            }
        }
    }
}

// 删除服务列表缓存数据
func removeSystemCache() {
    metaPath, err := ioutil.ReadDir(GetMetadataPath())
    if err != nil {
        util.CLIDebug(fmt.Sprintf("Failed to remove system cache,err: %v.", err))
        return
    }
    for _, subMeta := range metaPath {
        if !subMeta.IsDir() && ServiceListFile == subMeta.Name() {
            _ = os.Remove(GetMetadataPath() + ServiceListFile)
        }
    }
}

// 删除服务列表及模板元数据目录下的所有缓存数据
func ClearMeta() {
    removeTemplate()
    removeSystemCache()
    util.Infoln(util.GetMessage(util.MSG_CACHE_CLEAR_SUCCESS, Language))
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
