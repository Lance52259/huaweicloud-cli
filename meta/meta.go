// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package meta

import (
    "fmt"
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
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_GET_CURRENT_USER_HOME_ERROR, err.Error()))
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
func SetMetadataPath() {
    if util.Offline == util.TrueStr {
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

// 移除服务目录下的\.${CliShortName}\metaRepo\template\xxx\region_list\目录下的xxx_xx_regionlist[_xx].json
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

// 删除服务列表缓存数据\.${CliShortName}\metaRepo\template\xxx\目录下的 xxx_xx_regionxx_xx.yaml; apis[_xx].json; endpoints_xx.json; region_list文件夹下的文件
func removeServiceTemplate(servicePath []os.FileInfo, apiPath string) bool {
    cleanResult := true
    for _, apiFile := range servicePath {
        if !apiFile.IsDir() {
            if isNeedRemoveServiceFile(apiFile.Name()) {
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

// 缓存文件的各服务目录下，判断当前文件是否需要删除：origin原始文件不需要删除
func isNeedRemoveServiceFile(fileName string) bool {
    return !strings.Contains(fileName, "_origin_") && strings.HasSuffix(fileName, YamlSuffix) ||
        util.IsElemInSlice(fileName, apiNeedClearFileList)
}

// 若当前目录为空，则删除目录
func removeDirIfEmpty(path string) {
    apiListPath, err := ioutil.ReadDir(path)
    if err == nil && len(apiListPath) == 0 {
        util.RemovePath(path)
    }
}

// 删除服务列表缓存数据\.${CliShortName}\metaRepo\service[_xx].json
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

func GetCacheErrMessagePrefix(cacheType CacheType) string {
    switch cacheType {
    case ServiceCacheType:
        return util.MSG_SERVICE_GET_FAILED_ERROR
    case VersionCacheType:
        return util.MSG_VERSION_LIST_GET_FAILED_ERROR
    case OperationCacheType:
        return util.MSG_APIS_GET_FAILED_ERROR
    case EndpointCacheType:
        return util.MSG_ENDPOINT_GET_FAILED_ERROR
    case ParamCacheType:
        return util.MSG_API_DETAILS_GET_FAILED_ERROR
    default:
        return util.NullString
    }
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
