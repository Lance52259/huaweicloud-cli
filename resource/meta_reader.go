// Package resource
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package resource

import (
	"hwcloudcli/model"
	"hwcloudcli/resource/innermeta"
)

// MetaReader 元数据读取器接口：提供离线模式所需的云服务/Operation/接入点/API 详情/错误码。
// 由具体数据源实现（如内置嵌入数据、磁盘 metaOrigin），入口按配置选择。
type MetaReader interface {
	// GetAllServices 返回全部云服务列表
	GetAllServices() ([]model.ServiceDefinition, error)
	// GetServiceOperations 返回云服务各版本 Operation 列表
	GetServiceOperations(command *model.Command) (*model.OperationList, error)
	// GetServiceEndpoints 返回云服务各区域接入点
	GetServiceEndpoints(command *model.Command) (*model.EndpointList, error)
	// GetApiDetails 解析指定 Operation 的 API 详情并填充到 command（Description/Params/Request）
	GetApiDetails(command *model.Command) error
	// GetServiceErrors 返回云服务错误码列表
	GetServiceErrors(serviceName string) ([]interface{}, error)
}

// GetMetaReader 返回内置元数据读取器（resource/innermeta.GetInnerMetaReader）。
// 后续新增数据源时在此扩展选择逻辑。
func GetMetaReader() MetaReader {
	return innermeta.GetInnerMetaReader()
}
