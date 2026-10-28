// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package resource

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/model"
)

func TestGetMetaReader_ReturnsNonNil(t *testing.T) {
	reader := GetMetaReader()
	assert.NotNil(t, reader)
}

func TestMetaReader_GetAllServices(t *testing.T) {
	reader := GetMetaReader()
	services, err := reader.GetAllServices()
	if err != nil {
		t.Fatal(err)
	}
	if len(services) == 0 {
		t.Fatal("services should not be empty")
	}
	for _, svc := range services {
		assert.NotEmpty(t, svc.Service.Text, "服务短名不应为空")
		assert.NotEmpty(t, svc.Category, "服务类别不应为空")
	}
}

func TestMetaReader_GetServiceOperations(t *testing.T) {
	reader := GetMetaReader()
	cmd := &model.Command{Service: "IAM"}
	operations, err := reader.GetServiceOperations(cmd)
	if err != nil {
		t.Fatal(err)
	}
	if len(operations.ApiList) == 0 {
		t.Fatal("operations.ApiList should not be empty")
	}
	assert.True(t, cmd.IsMultipleVersion, "IAM 应为多版本服务")
	assert.True(t, operations.IsMultiple, "OperationList.IsMultiple 应为 true")

	for key, op := range operations.ApiList {
		assert.NotEmpty(t, key, "Operation key 不应为空")
		assert.NotEmpty(t, op.Name, "Operation Name 不应为空")
		assert.NotEmpty(t, op.Suggests, "Operation Suggests 不应为空")
	}

	cmdErr := &model.Command{Service: "NotExistService"}
	_, err = reader.GetServiceOperations(cmdErr)
	assert.NotNil(t, err, "不存在的服务应返回错误")
}

func TestMetaReader_GetServiceEndpoints(t *testing.T) {
	reader := GetMetaReader()
	cmd := &model.Command{Service: "ECS"}
	endpoints, err := reader.GetServiceEndpoints(cmd)
	if err != nil {
		t.Fatal(err)
	}
	if len(endpoints.GroupList) == 0 {
		t.Fatal("endpoints.GroupList should not be empty")
	}
	assert.Equal(t, "ECS", endpoints.Service, "EndpointList.Service 应为 ECS")
	for _, ep := range endpoints.GroupList {
		assert.NotEmpty(t, ep.Region, "Region 不应为空")
		assert.NotEmpty(t, ep.Endpoints, "Endpoints 不应为空")
		assert.NotEmpty(t, ep.Endpoint, "默认 Endpoint 不应为空")
	}

	cmdErr := &model.Command{Service: "NotExistService"}
	_, err = reader.GetServiceEndpoints(cmdErr)
	assert.NotNil(t, err, "不存在的服务应返回错误")
}

func TestMetaReader_GetApiDetails(t *testing.T) {
	reader := GetMetaReader()
	cmd := &model.Command{Service: "IAM", Operation: "CreateAgency/v3", IsMultipleVersion: true}
	err := reader.GetApiDetails(cmd)
	if err != nil {
		t.Fatal(err)
	}
	assert.NotEmpty(t, cmd.Params, "Params 应被填充")
	assert.NotEmpty(t, cmd.Request.Path, "Request.Path 应被填充")
	assert.NotEmpty(t, cmd.Description, "Description 应被填充")

	cmdSingle := &model.Command{Service: "AOS", Operation: "ApplyExecutionPlan"}
	err = reader.GetApiDetails(cmdSingle)
	if err != nil {
		t.Fatal(err)
	}
	assert.NotEmpty(t, cmdSingle.Params, "Params 应被填充")
	assert.NotEmpty(t, cmdSingle.Request.Path, "Request.Path 应被填充")

	cmdNoVer := &model.Command{Service: "IAM", Operation: "CreateAgency", IsMultipleVersion: true}
	err = reader.GetApiDetails(cmdNoVer)
	assert.ErrorContains(t, err, "版本号", "错误信息应包含版本号提示")

	cmdNotExist := &model.Command{Service: "NotExistService", Operation: "Any"}
	err = reader.GetApiDetails(cmdNotExist)
	assert.NotNil(t, err, "不存在的服务应返回错误")
}

func TestMetaReader_GetServiceErrors(t *testing.T) {
	reader := GetMetaReader()
	errs, err := reader.GetServiceErrors("ECS")
	if err != nil {
		t.Fatal(err)
	}
	assert.NotEmpty(t, errs, "错误码列表不应为空")

	_, err = reader.GetServiceErrors("NotExistService")
	assert.NotNil(t, err, "不存在的服务应返回错误")
}
