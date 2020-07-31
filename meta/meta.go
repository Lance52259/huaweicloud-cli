package meta

import (
    "fmt"
    "hwcloudcli/util"
    "io/ioutil"
    "math"
    "os"
    "strings"
)

func SetRootPath(rootPath string) {
    util.MakeDirIfNotExist(rootPath)
    RootPath = rootPath
}

func GetRootPath() string {
    return RootPath
}

func SetMetadataPath(metadataPath string) {
    util.MakeDirIfNotExist(metadataPath)
    MetadataPath = metadataPath
}

func GetMetadataPath() string {
    return MetadataPath
}

func SetTemplateMetaPath(templatePath string) {
    util.MakeDirIfNotExist(templatePath)

    TemplatePath = templatePath
}

func GetTemplateMetaPath() string {
    return TemplatePath
}

func SetCustomMetaPath(customPath string) {
    util.MakeDirIfNotExist(customPath)
    CustomPath = customPath
}

func GetCustomMetaPath() string {
    return CustomPath
}

func SetDefaultPath() {
    if util.IsWindows() {
        SetRootPath(util.GetHomePath() + "\\.hcloud\\")
        SetMetadataPath(GetRootPath() + MetaDataName + "\\")
        SetTemplateMetaPath(GetMetadataPath() + TemplateMeta + "\\")
        SetCustomMetaPath(GetMetadataPath() + CustomMeta + "\\")
    } else {
        SetRootPath(util.GetHomePath() + "/.hcloud/")
        SetMetadataPath(GetRootPath() + MetaDataName + "/")
        SetTemplateMetaPath(GetMetadataPath() + TemplateMeta + "/")
        SetCustomMetaPath(GetMetadataPath() + CustomMeta + "/")
    }
}

func GetServicePath(service string) string {
    return GetTemplateMetaPath() + strings.ToLower(service) + string(os.PathSeparator)
}

func GetFullFileName(service string, file string) string {
    return GetServicePath(service) + file
}

func removeRegionList(apiPath string) error {
    regionFilePath := apiPath + RegionList + string(os.PathSeparator)
    regionListPath, err := ioutil.ReadDir(apiPath + RegionList)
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

func removeTemplate() {

    // remove api template, api list, endpoint cache file
    templatePath, err := ioutil.ReadDir(GetTemplateMetaPath())
    if err != nil {
        util.CLIDebug(fmt.Sprintf("meta.removeTemplate failed:%v", err))
        return
    }

    for _, serviceDir := range templatePath {
        servicePath, err := ioutil.ReadDir(GetTemplateMetaPath() + serviceDir.Name())
        if err != nil {
            continue
        }

        apiPath := GetServicePath(serviceDir.Name())
        for _, apiFile := range servicePath {
            if !apiFile.IsDir() && strings.HasSuffix(apiFile.Name(), ".yaml") {
                _ = os.Remove(apiPath + apiFile.Name())
            }

            if !apiFile.IsDir() && apiFile.Name() == ApiListFile {
                _ = os.Remove(apiPath + ApiListFile)
            }

            if !apiFile.IsDir() && apiFile.Name() == EndpointFile {
                _ = os.Remove(apiPath + EndpointFile)
            }

            if apiFile.IsDir() && apiFile.Name() == RegionList {
                err = removeRegionList(apiPath)
                if err != nil {
                    util.CLIDebug(fmt.Sprintf("meta.removeRegionList failed:%v", err))
                    continue
                }
            }
        }
    }
}

func removeSystemCache() {

    // remove service list cache file
    metaPath, err := ioutil.ReadDir(GetMetadataPath())
    if err != nil {
        util.CLIDebug(fmt.Sprintf("meta.removeSystemCache failed:%v", err))
        return
    }

    for _, subMeta := range metaPath {
        if !subMeta.IsDir() && ServiceListFile == subMeta.Name() {
            _ = os.Remove(GetMetadataPath() + ServiceListFile)
        }
    }
}

func ClearMeta() {
    removeTemplate()
    removeSystemCache()
    fmt.Println(util.GetMessage(util.MSG_CACHE_CLEAR_SUCCESS, Language))
}

func SetMetaExpireTime() {

    if EnvType == "beta" {
        HelpInfoListExpireTime = 60 // 60 seconds
        TemplateExpireTime = 60
        RegionListExpireTime = 60
    } else {
        HelpInfoListExpireTime = math.MaxInt64 // never
        TemplateExpireTime = math.MaxInt64
        RegionListExpireTime = math.MaxInt64
    }
}