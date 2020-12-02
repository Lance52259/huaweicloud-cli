// Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
package meta

import (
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

// 初始化元数据存放目录
func SetDefaultPath() error {
    homePath, err := util.GetHomePath()
    if err != nil {
        return err
    }
    setRootPath(homePath + string(os.PathSeparator) + ".hcloud" + string(os.PathSeparator))
    setMetadataPath(GetRootPath() + MetadataName + string(os.PathSeparator))
    setTemplateMetaPath(GetMetadataPath() + TemplateMeta + string(os.PathSeparator))
    setLogPath(GetRootPath() + logPathName + string(os.PathSeparator))
    return nil
}

// 获取指定服务的元数据存放路径
func GetServicePath(service string) string {
    return GetTemplateMetaPath() + strings.ToLower(service) + string(os.PathSeparator)
}

// 获取指定服务的接口列表文件路径
func GetFullFileName(service string, file string) string {
    return GetServicePath(service) + file
}

// 移除服务目录下的region_list文件夹
func removeRegionList(apiPath string) bool {
    regionFilePath := apiPath + RegionListDir + string(os.PathSeparator)
    regionListPath, err := ioutil.ReadDir(apiPath + RegionListDir)
    if err != nil {
        if os.IsNotExist(err) {
            return true
        } else if os.IsPermission(err) {
            util.Warnln(util.GetMessageWithOneParam(util.MSG_CACHE_CLEAR_FAILED_BY_PERMISSION_ERROR, Language, replaceFilePath(apiPath+RegionListDir)))
        } else {
            util.Warnln(util.GetMessage(util.MSG_CACHE_CLEAR_FAILED_UNKNOW_ERROR, Language))
        }
        return false
    }
    for _, regionFile := range regionListPath {
        if !regionFile.IsDir() && strings.Contains(regionFile.Name(), RegionListFile) {
            _ = os.Remove(regionFilePath + regionFile.Name())
        }
    }
    return true
}

// 删除模板元数据目录下的所有缓存数据
func removeTemplate() bool {
    cleanResult := true

    templatePath, err := ioutil.ReadDir(GetTemplateMetaPath())
    if err != nil {
        if os.IsNotExist(err) {
            return true
        } else if os.IsPermission(err) {
            util.CliError.Errorln(util.GetMessageWithOneParam(util.MSG_CACHE_CLEAR_FAILED_BY_PERMISSION_ERROR, Language, replaceFilePath(GetTemplateMetaPath())))
        } else {
            util.CliError.Errorln(util.GetMessage(util.MSG_CACHE_CLEAR_FAILED_UNKNOW_ERROR, Language))
        }
        return false
    }
    var tempFilePath string
    for _, serviceDir := range templatePath {
        tempFilePath = GetTemplateMetaPath() + serviceDir.Name()
        servicePath, err := ioutil.ReadDir(tempFilePath)
        if err != nil {
            if os.IsNotExist(err) {
                continue
            } else if os.IsPermission(err) {
                util.Warnln(util.GetMessageWithOneParam(util.MSG_CACHE_CLEAR_FAILED_BY_PERMISSION_ERROR, Language, replaceFilePath(tempFilePath)))
            } else {
                util.Warnln(util.GetMessage(util.MSG_CACHE_CLEAR_FAILED_UNKNOW_ERROR, Language))
            }
            cleanResult = false
            continue
        }

        apiPath := GetServicePath(serviceDir.Name())
        if !removeServiceTemplate(servicePath, apiPath) && cleanResult {
            cleanResult = false
        }
    }
    return cleanResult
}

func removeServiceTemplate(servicePath []os.FileInfo, apiPath string) bool {
    cleanResult := true
    for _, apiFile := range servicePath {
        if !apiFile.IsDir() && strings.HasSuffix(apiFile.Name(), YamlSuffix) {
            _ = os.Remove(apiPath + apiFile.Name())
            continue
        }

        if !apiFile.IsDir() {
            if apiFile.Name() == ApiListFile+JsonSuffix {
                _ = os.Remove(apiPath + ApiListFile + JsonSuffix)
                continue
            }
            if apiFile.Name() == ApiListFile+util.LANG_CN_SUFFIX+JsonSuffix {
                _ = os.Remove(apiPath + ApiListFile + util.LANG_CN_SUFFIX + JsonSuffix)
                continue
            }
            if apiFile.Name() == ApiListFile+util.LANG_EN_SUFFIX+JsonSuffix {
                _ = os.Remove(apiPath + ApiListFile + util.LANG_EN_SUFFIX + JsonSuffix)
                continue
            }
        }

        if !apiFile.IsDir() && apiFile.Name() == EndpointFile {
            _ = os.Remove(apiPath + EndpointFile)
            continue
        }

        if apiFile.IsDir() && apiFile.Name() == RegionListDir {
            if !removeRegionList(apiPath) && cleanResult {
                cleanResult = false
            }
        }
    }
    return cleanResult
}

func replaceFilePath(originPath string) string {
    split := strings.Split(originPath, ".hcloud"+string(os.PathSeparator))
    if len(split) == 2 {
        return util.GetMetadataFilePath() + split[1]
    }
    return originPath
}

// 删除服务列表缓存数据
func removeSystemCache() bool {
    metaPath, err := ioutil.ReadDir(GetMetadataPath())
    if err != nil {
        if os.IsNotExist(err) {
            return true
        }
        if os.IsPermission(err) {
            util.CliError.Errorln(util.GetMessageWithOneParam(util.MSG_CACHE_CLEAR_FAILED_BY_PERMISSION_ERROR, Language, replaceFilePath(GetMetadataPath())))
        } else {
            util.CliError.Errorln(util.GetMessage(util.MSG_CACHE_CLEAR_FAILED_UNKNOW_ERROR, Language))
        }
        return false
    }
    for _, subMeta := range metaPath {
        if !subMeta.IsDir() {
            if subMeta.Name() == ServiceListFile+JsonSuffix {
                _ = os.Remove(GetMetadataPath() + ApiListFile + JsonSuffix)
                continue
            }
            if subMeta.Name() == ServiceListFile+util.LANG_CN_SUFFIX+JsonSuffix {
                _ = os.Remove(GetMetadataPath() + ApiListFile + util.LANG_CN_SUFFIX + JsonSuffix)
                continue
            }
            if subMeta.Name() == ServiceListFile+util.LANG_EN_SUFFIX+JsonSuffix {
                _ = os.Remove(GetMetadataPath() + ApiListFile + util.LANG_EN_SUFFIX + JsonSuffix)
                continue
            }
        }
    }
    return true
}

// 删除服务列表及模板元数据目录下的所有缓存数据
func ClearMeta() {
    cleanTemplateResult := removeTemplate()
    cleanSystemCacheResult := removeSystemCache()
    if cleanTemplateResult && cleanSystemCacheResult {
        util.Infoln(util.GetMessage(util.MSG_CACHE_CLEAR_SUCCESS, Language))
    } else {
        util.Infoln(util.GetMessage(util.MSG_CACHE_CLEAR_HALF_SUCCESS, Language))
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
