// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package innermeta

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/model"
)

// TestInnerMetaReader_GetAllServices 验证内置数据源返回服务列表
func TestInnerMetaReader_GetAllServices(t *testing.T) {
	reader := GetInnerMetaReader()
	services, err := reader.GetAllServices()
	if err != nil {
		t.Fatal(err)
	}
	if len(services) == 0 {
		t.Fatal("services should not be empty")
	}
	for _, svc := range services {
		assert.NotEmpty(t, svc.Service.Text)
		assert.NotEmpty(t, svc.Category)
	}
}

// TestInnerMetaReader_GetServiceOperations 验证 Operation 列表加载（含多版本服务）
func TestInnerMetaReader_GetServiceOperations(t *testing.T) {
	reader := GetInnerMetaReader()
	command := &model.Command{Service: "IAM"}
	operations, err := reader.GetServiceOperations(command)
	if err != nil {
		t.Fatal(err)
	}
	if len(operations.ApiList) == 0 {
		t.Fatal("operations.ApiList should not be empty")
	}
	assert.True(t, command.IsMultipleVersion)

	// 不存在服务返回错误
	_, err = reader.GetServiceOperations(&model.Command{Service: "NotExistService"})
	assert.NotNil(t, err)
}

// TestInnerMetaReader_GetServiceEndpoints 验证接入点列表加载
func TestInnerMetaReader_GetServiceEndpoints(t *testing.T) {
	reader := GetInnerMetaReader()
	command := &model.Command{Service: "ECS"}
	endpoints, err := reader.GetServiceEndpoints(command)
	if err != nil {
		t.Fatal(err)
	}
	if len(endpoints.GroupList) == 0 {
		t.Fatal("endpoints.GroupList should not be empty")
	}
	for _, ep := range endpoints.GroupList {
		assert.NotEmpty(t, ep.Region)
		assert.NotEmpty(t, ep.Endpoints)
	}

	// 不存在服务返回错误
	_, err = reader.GetServiceEndpoints(&model.Command{Service: "NotExistService"})
	assert.NotNil(t, err)
}

// TestInnerMetaReader_GetApiDetails 验证 API 详情填充到 command
func TestInnerMetaReader_GetApiDetails(t *testing.T) {
	reader := GetInnerMetaReader()
	// 多版本服务：需携带版本号
	command := &model.Command{Service: "IAM", Operation: "CreateAgency/v3", IsMultipleVersion: true}
	if err := reader.GetApiDetails(command); err != nil {
		t.Fatal(err)
	}
	assert.NotEmpty(t, command.Params)
	assert.NotEmpty(t, command.Request.Path)
	assert.NotEmpty(t, command.Description)

	// 多版本服务未携带版本号 → 报错
	command2 := &model.Command{Service: "IAM", Operation: "CreateAgency", IsMultipleVersion: true}
	assert.NotNil(t, reader.GetApiDetails(command2))

	// 单版本服务：无需携带版本号（取 svc.Versions[0]）
	command4 := &model.Command{Service: "AOS", Operation: "ApplyExecutionPlan"}
	if err := reader.GetApiDetails(command4); err != nil {
		t.Fatal(err)
	}
	assert.NotEmpty(t, command4.Params)
	assert.NotEmpty(t, command4.Request.Path)

	// 不存在服务 → 报错
	command3 := &model.Command{Service: "NotExistService", Operation: "Any"}
	assert.NotNil(t, reader.GetApiDetails(command3))
}

// TestInnerMetaReader_GetServiceErrors 验证错误码列表加载
func TestInnerMetaReader_GetServiceErrors(t *testing.T) {
	reader := GetInnerMetaReader()
	errs, err := reader.GetServiceErrors("ECS")
	assert.Nil(t, err)
	assert.NotEmpty(t, errs)

	// 不存在服务返回错误
	_, err = reader.GetServiceErrors("NotExistService")
	assert.NotNil(t, err)
}
