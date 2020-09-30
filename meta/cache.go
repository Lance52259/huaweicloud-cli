/*
Copyright (c) Huawei Technologies Co., Ltd. 2020-2020. All rights reserved.
*/
package meta

import (
    "encoding/json"
    "fmt"
    "hwcloudcli/util"
    "time"
)

type CacheType string

const (
    ServiceCacheType   CacheType = "FC_SERVICES"
    OperationCacheType CacheType = "FC_OPERATION"
    ParamCacheType     CacheType = "FC_PARAMS"
    RegionCacheType    CacheType = "FC_REGION"
)

type CliData interface {
    Get(fileName string) ([]byte, error)
    Set(cliFile *FileCache, dataByte []byte) error
}

type FileCache struct {
    FcType     CacheType
    filename   string
    dataByte   []byte
    Data       CliData
    LoadFlag   bool
    updateTime int64
}

// 创建缓存文件对象
func NewFileCache(fcType CacheType, filename string) *FileCache {
    return &FileCache{
        FcType:   fcType,
        filename: filename,
    }
}

func (fc *FileCache) load() error {
    dataByte, err := util.ReadFileWithLock(fc.filename)
    if err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CACHE_READ_FAILED_ERROR, Language, fc.filename))
    }
    if tempDataType, ok := cliDataType[fc.FcType]; ok {
        err = tempDataType.Set(fc, dataByte)
        if err != nil {
            return err
        }
    } else {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CACHE_UNKNOW_TYPE_ERROR, Language, string(fc.FcType)))
    }

    fc.dataByte = dataByte
    fc.LoadFlag = true
    return nil
}

// 获取服务列表信息
func (serviceList *ServiceList) Get(fileName string) ([]byte, error) {
    serviceList.UpdateTime = time.Now().Unix()
    dataByte, err := json.MarshalIndent(serviceList, "", "\t")
    if err != nil {
        util.CLIDebug(fmt.Sprintf("udpate help cache time failed:%v", err))
        return nil, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CACHE_UPDATETIME_ERROR, Language, string(ServiceCacheType)+" "+fileName))
    }
    return dataByte, nil
}

// 组装服务列表信息
func (serviceList *ServiceList) Set(cliFile *FileCache, dataByte []byte) error {
    tempItem := ServiceList{}
    err := json.Unmarshal(dataByte, &tempItem)
    if err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CACHE_LOAD_FAILED_ERROR, Language, string(ServiceCacheType)+" "+cliFile.filename))
    }
    cliFile.Data = &tempItem
    cliFile.updateTime = tempItem.UpdateTime
    return nil
}

// 获取接口列表信息
func (operationList *OperationList) Get(fileName string) ([]byte, error) {
    operationList.UpdateTime = time.Now().Unix()
    dataByte, err := json.MarshalIndent(operationList, "", "\t")
    if err != nil {
        util.CLIDebug(fmt.Sprintf("udpate help cache time failed:%v", err))
        return nil, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CACHE_UPDATETIME_ERROR, Language, string(ServiceCacheType)+" "+fileName))
    }
    return dataByte, nil
}

// 组装接口列表信息
func (operationList *OperationList) Set(cliFile *FileCache, dataByte []byte) error {
    operationItem := OperationList{}
    err := json.Unmarshal(dataByte, &operationItem)
    if err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CACHE_LOAD_FAILED_ERROR, Language, string(ServiceCacheType)+" "+cliFile.filename))
    }
    cliFile.Data = &operationItem
    cliFile.updateTime = operationItem.UpdateTime
    return nil
}

// 获取参数列表信息
func (paramList *ApiDefinition) Get(fileName string) ([]byte, error) {
    paramList.UpdateTime = time.Now().Unix()
    dataByte, err := json.MarshalIndent(paramList, "", "\t")
    if err != nil {
        util.CLIDebug(fmt.Sprintf("udpate help cache time failed:%v", err))
        return nil, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CACHE_UPDATETIME_ERROR, Language, string(ServiceCacheType)+" "+fileName))
    }
    return dataByte, nil
}

// 组装参数列表信息
func (paramList *ApiDefinition) Set(cliFile *FileCache, dataByte []byte) error {
    paramItem := ApiDefinition{}
    err := json.Unmarshal(dataByte, &paramItem)
    if err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CACHE_LOAD_FAILED_ERROR, Language, string(ServiceCacheType)+" "+cliFile.filename))
    }
    cliFile.Data = &paramItem
    cliFile.updateTime = paramItem.UpdateTime
    return nil
}
// 获取region列表信息
func (regionList *ApiRegionList) Get(fileName string) ([]byte, error) {
    regionList.UpdateTime = time.Now().Unix()
    dataByte, err := json.MarshalIndent(regionList, "", "\t")
    if err != nil {
        util.CLIDebug(fmt.Sprintf("udpate help cache time failed:%v", err))
        return nil, fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CACHE_UPDATETIME_ERROR, Language, string(ServiceCacheType)+" "+fileName))
    }
    return dataByte, nil
}
// 组装region列表信息
func (regionList *ApiRegionList) Set(cliFile *FileCache, dataByte []byte) error {
    regionItem := ApiRegionList{}
    err := json.Unmarshal(dataByte, &regionItem)
    if err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CACHE_LOAD_FAILED_ERROR, Language, string(ServiceCacheType)+" "+cliFile.filename))
    }
    cliFile.Data = &regionItem
    cliFile.updateTime = regionItem.UpdateTime
    return nil
}
// 更新本地缓存数据
func (fc *FileCache) UpdateTime() error {
    if !fc.LoadFlag {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CACHE_NOLOAD_ERROR, Language, fc.filename))
    }
    dataByte, err := fc.Data.Get(fc.filename)
    if err != nil {
        return err
    }
    err = util.WriteFileWithLock(fc.filename, dataByte)
    if err != nil {
        util.CLIDebug(fmt.Sprintf("udpate cache time failed:%v", err))
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_CACHE_WRITE_FAILED_ERROR, Language, fc.filename))
    }
    return nil
}
// 校验本地缓存数据是否过期
func (fc *FileCache) IsExpired() bool {
    if fileCacheExpireTime, ok := cliDataExpireTime[fc.FcType]; ok {
        if fileCacheExpireTime > time.Now().Unix()-fc.updateTime {
            return false
        }
    } else {
        util.CLIDebug(fmt.Sprintf("Unknown cache type: %s,", string(fc.FcType)))
    }
    return true
}

// 设置缓存数据
func (fc *FileCache) SetCacheData(data CliData) {
    fc.Data = data
    fc.LoadFlag = true
}

// 获取本地缓存数据
func GetTemplateCache(templatePath string, fcType CacheType) (*FileCache, error) {
    templateCache := NewFileCache(fcType, templatePath)
    err := templateCache.load()
    if err != nil {
        return nil, err
    }
    return templateCache, nil
}
