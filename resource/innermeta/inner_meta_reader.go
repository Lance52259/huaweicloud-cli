// Package innermeta
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package innermeta

import (
	"hwcloudcli/model"
	"hwcloudcli/util"
)

// GetInnerMetaReader 返回内置嵌入数据源读取器（实现 resource.MetaReader 接口）
func GetInnerMetaReader() innerMetaReader {
	return innerMetaReader{}
}

// innerMetaReader 内置嵌入数据源：读取 resource/embedded 下
// service_index.json 与 services/ 数据（索引明文、详情明文 JSON 按需读取）。
type innerMetaReader struct{}

// GetAllServices 返回全部云服务列表
func (innerMetaReader) GetAllServices() ([]model.ServiceDefinition, error) {
	services, err := loadServices()
	if err != nil {
		return nil, util.MetaTagError(err)
	}
	return services, nil
}

// GetServiceOperations 返回服务各版本 Operation 列表
func (innerMetaReader) GetServiceOperations(command *model.Command) (*model.OperationList, error) {
	operationList, err := loadOperations(command)
	if err != nil {
		return nil, util.MetaTagError(err)
	}
	return operationList, nil
}

// GetServiceEndpoints 返回服务各区域接入点
func (innerMetaReader) GetServiceEndpoints(command *model.Command) (*model.EndpointList, error) {
	endpointList, err := loadServiceEndpoints(command)
	if err != nil {
		return nil, util.MetaTagError(err)
	}
	return endpointList, nil
}

// GetApiDetails 按需解析并填充指定 Operation 的 API 详情到 command：
// 直接按展示 Key（command.Operation，多版本 name/version、单版本 name）查找并读取展开详情
func (innerMetaReader) GetApiDetails(command *model.Command) error {
	svc, err := getService(command.Service)
	if err != nil {
		return util.MetaTagError(err)
	}
	op, err := findOperationByKey(svc, command.Operation)
	if err != nil {
		return util.MetaTagError(err)
	}
	apiDef, err := getApiDefinition(svc, op, util.RequestHeaderLang == util.RequestHeaderEn)
	if err != nil {
		return util.MetaTagError(err)
	}
	command.Description = apiDef.Description
	command.Params = apiDef.Params
	command.Request = apiDef.Request
	return nil
}

// GetServiceErrors 返回云服务错误码列表
func (innerMetaReader) GetServiceErrors(serviceName string) ([]interface{}, error) {
	errors, err := getErrors(serviceName)
	if err != nil {
		return nil, util.MetaTagError(err)
	}
	return errors, nil
}
