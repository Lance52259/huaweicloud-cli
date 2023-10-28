// Package resource
// Copyright (c) Huawei Technologies Co., Ltd. 2020-2023. All rights reserved.
package resource

import (
	"encoding/json"
	"errors"
	"hwcloudcli/common"
	"hwcloudcli/model"
	"hwcloudcli/util"
	"strings"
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

// NewFileCache 创建缓存文件对象
func NewFileCache(fcType CacheType, filename string, data CliData, loadFlag bool) *FileCache {
	return &FileCache{
		FcType:   fcType,
		filename: filename,
		Data:     data,
		LoadFlag: loadFlag,
	}
}

// Load 获取本地缓存数据
func (fc *FileCache) Load() error {
	dataByte, err := util.ReadMetadataFileWithLock(fc.filename)
	if err != nil {
		return errors.New(util.GetMessageWithTwoParam(util.MSG_READ_METADATA_FILE_ERROR, fc.filename, err.Error()))
	}
	if fc.Data == nil {
		return errors.New(util.GetMessageWithTwoParam(util.MSG_READ_METADATA_FILE_ERROR, fc.filename, "The metadata file is invalid."))
	}
	if fc.updateTime, err = fc.Data.Parse(dataByte); err != nil {
		return errors.New(util.GetMessageWithTwoParam(util.MSG_READ_METADATA_FILE_ERROR, fc.filename, err.Error()))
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
		util.CLIDebug(util.GetMessageWithTwoParam(util.MSG_SAVE_METADATA_FILE_ERROR, fc.filename, err.Error()))
	}
}

// IsExpired 校验本地缓存数据是否过期
func (fc *FileCache) IsExpired() bool {
	if fileCacheExpireTime, ok := cliDataExpireTime[fc.FcType]; ok {
		return fileCacheExpireTime < time.Now().Unix()-fc.updateTime
	}
	return true
}

// GetBytes 将ServiceList解析成byte数组
func (serviceList *ServiceList) GetBytes() ([]byte, error) {
	serviceList.UpdateTime = time.Now().Unix()
	return util.ToDefaultStyleByte(serviceList)
}

// Parse 将byte数组解析成ServiceList类型
func (serviceList *ServiceList) Parse(dataByte []byte) (updateTime int64, err error) {
	if err = json.Unmarshal(dataByte, serviceList); err == nil {
		updateTime = serviceList.UpdateTime
	}
	return updateTime, err
}

// GetBytes 将OperationList解析成byte数组
func (operationList *OperationList) GetBytes() ([]byte, error) {
	operationList.UpdateTime = time.Now().Unix()
	return util.ToDefaultStyleByte(operationList)
}

// Parse 将byte数组解析成OperationList类型
func (operationList *OperationList) Parse(dataByte []byte) (updateTime int64, err error) {
	if err = json.Unmarshal(dataByte, operationList); err == nil {
		if len(operationList.ApiList) == 0 {
			return updateTime, errors.New("no APIs available in the metadata file")
		}
		for _, v := range operationList.ApiList {
			if v.Name == util.NullString || v.Versions == nil || v.Suggests == nil {
				return updateTime, errors.New("API metadata format is invalid")
			}
		}
		updateTime = operationList.UpdateTime
	}
	return updateTime, err
}

// GetBytes 将EndPointList解析成byte数组
func (endpointList *EndpointList) GetBytes() ([]byte, error) {
	endpointList.UpdateTime = time.Now().Unix()
	return util.ToDefaultStyleByte(endpointList)
}

// Parse 将byte数组解析成EndPointList类型
func (endpointList *EndpointList) Parse(dataByte []byte) (updateTime int64, err error) {
	if err = json.Unmarshal(dataByte, endpointList); err == nil {
		if len(endpointList.GroupList) == 0 {
			return updateTime, errors.New("no endpoint available in the metadata file")
		}
		updateTime = endpointList.UpdateTime
	}
	return updateTime, err
}

// GetBytes 将ApiDefinition解析成byte数组
func (paramList *ApiDefinition) GetBytes() ([]byte, error) {
	paramList.UpdateTime = time.Now().Unix()
	return util.ToDefaultStyleByte(paramList)
}

// Parse 将byte数组解析成ApiDefinition类型
func (paramList *ApiDefinition) Parse(dataByte []byte) (updateTime int64, err error) {
	if err = json.Unmarshal(dataByte, paramList); err == nil {
		updateTime = paramList.UpdateTime
	}
	return updateTime, err
}

// 判断当前本地的metadata文件是否足够新:若某版本CLI修改了ApiDefinition文件的内容,则需要更新metadata文件,不能直接返回本地读到的内容
func (paramList *ApiDefinition) isNewEnough() bool {
	versions := model.ParamNames{strings.Split(paramList.CLIVersion, util.Separator), strings.Split("4.3.12", util.Separator)}
	return versions.Less(1, 0)
}

// RefreshLocalCache 更新本地operation/endpoint列表文件内容
func RefreshLocalCache(service string, cacheType CacheType, date CliData) {
	var fileName string
	switch cacheType {
	case OperationCacheType:
		fileName = common.ApiListCnFile
		if util.RequestHeaderLang == util.RequestHeaderEn {
			fileName = common.ApiListEnFile
		}
	case EndpointCacheType:
		fileName = common.EndpointsCnFile
		if util.RequestHeaderLang == util.RequestHeaderEn {
			fileName = common.EndpointsEnFile
		}
	default:
		return
	}
	targetFileName := common.GetFullFileName(service, fileName)
	servicePath := common.GetServicePath(service)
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
