// Copyright (c) Huawei Technologies Co., Ltd. 2020-2022. All rights reserved.
package meta

import (
    "encoding/json"
    "fmt"
    "hwcloudcli/util"
    "time"
)

type CliData interface {
    GetBytes() ([]byte, error)
    Parse(dataByte []byte) (updateTime int64, err error)
}

type FileCache struct {
    FcType     CacheType
    filename   string
    Data       CliData
    LoadFlag   bool
    updateTime int64
}

// 创建缓存文件对象
func NewFileCache(fcType CacheType, filename string, data CliData, loadFlag bool) *FileCache {
    return &FileCache{
        FcType:   fcType,
        filename: filename,
        Data:     data,
        LoadFlag: loadFlag,
    }
}

// 获取本地缓存数据
func (fc *FileCache) Load() error {
    dataByte, err := util.ReadFileWithLock(fc.filename)
    if err != nil {
        return err
    }
    if fc.Data == nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_METADATA_FILE_ERROR, "The metadata file is invalid."))
    }
    if fc.updateTime, err = fc.Data.Parse(dataByte); err != nil {
        return fmt.Errorf(util.GetMessageWithOneParam(util.MSG_READ_METADATA_FILE_FORMAT_ERROR, fc.filename))
    }
    fc.LoadFlag = true
    return nil
}

// 写本地缓存数据
func (fc *FileCache) Write() {
    if !fc.LoadFlag || fc.Data == nil {
        util.CLIDebug("Metadata file cache cannot be loaded. File name: " + fc.filename)
        return
    }

    dataByte, err := fc.Data.GetBytes()
    if err != nil {
        util.CLIDebug("Failed to obtain cached bytes. Cause: " + err.Error())
        return
    }

    if err = util.WriteFileWithLock(fc.filename, dataByte); err != nil {
        util.CLIDebug(err.Error())
    }
}

// 校验本地缓存数据是否过期
func (fc *FileCache) IsExpired() bool {
    if fileCacheExpireTime, ok := cliDataExpireTime[fc.FcType]; ok {
        if fileCacheExpireTime > time.Now().Unix()-fc.updateTime {
            return false
        }
    }
    return true
}

// 将ServiceList解析成byte数组
func (serviceList *ServiceList) GetBytes() ([]byte, error) {
    serviceList.UpdateTime = time.Now().Unix()
    return util.ToDefaultStyleByte(serviceList)
}

// 将byte数组解析成ServiceList类型
func (serviceList *ServiceList) Parse(dataByte []byte) (updateTime int64, err error) {
    if err = json.Unmarshal(dataByte, serviceList); err == nil {
        updateTime = serviceList.UpdateTime
    }
    return updateTime, err
}

// 将OperationList解析成byte数组
func (operationList *OperationList) GetBytes() ([]byte, error) {
    operationList.UpdateTime = time.Now().Unix()
    return util.ToDefaultStyleByte(operationList)
}

// 将byte数组解析成OperationList类型
func (operationList *OperationList) Parse(dataByte []byte) (updateTime int64, err error) {
    if err = json.Unmarshal(dataByte, operationList); err == nil {
        if len(operationList.ApiList) == 0 {
            return updateTime, fmt.Errorf("no APIs available in the metadata file")
        }
        for _, v := range operationList.ApiList {
            if v.Name == util.NullString || v.RegionVersionMap == nil {
                return updateTime, fmt.Errorf("API metadata format is invalid")
            }
        }
        updateTime = operationList.UpdateTime
    }
    return updateTime, err
}

// 将EndPointList解析成byte数组
func (endpointList *EndpointList) GetBytes() ([]byte, error) {
    endpointList.UpdateTime = time.Now().Unix()
    return util.ToDefaultStyleByte(endpointList)
}

// 将byte数组解析成EndPointList类型
func (endpointList *EndpointList) Parse(dataByte []byte) (updateTime int64, err error) {
    if err = json.Unmarshal(dataByte, endpointList); err == nil {
        if len(endpointList.GroupList) == 0 {
            return updateTime, fmt.Errorf("no endpoint available in the metadata file")
        }
        updateTime = endpointList.UpdateTime
    }
    return updateTime, err
}

// 将ApiDefinition解析成byte数组
func (paramList *ApiDefinition) GetBytes() ([]byte, error) {
    paramList.UpdateTime = time.Now().Unix()
    return util.ToDefaultStyleByte(paramList)
}

// 将byte数组解析成ApiDefinition类型
func (paramList *ApiDefinition) Parse(dataByte []byte) (updateTime int64, err error) {
    if err = json.Unmarshal(dataByte, paramList); err == nil {
        updateTime = paramList.UpdateTime
    }
    return updateTime, err
}

// 将ApiRegionList解析成byte数组
func (regionList *ApiRegionList) GetBytes() ([]byte, error) {
    regionList.UpdateTime = time.Now().Unix()
    return util.ToDefaultStyleByte(regionList)
}

// 将byte数组解析成ApiRegionList类型
func (regionList *ApiRegionList) Parse(dataByte []byte) (updateTime int64, err error) {
    if err = json.Unmarshal(dataByte, regionList); err == nil {
        updateTime = regionList.UpdateTime
    }
    return updateTime, err
}
