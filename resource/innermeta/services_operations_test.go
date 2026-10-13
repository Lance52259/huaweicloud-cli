// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package innermeta

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/model"
)

func TestLoadServiceIndex(t *testing.T) {
	idx, err := loadServiceIndex()
	if !assert.Nil(t, err) {
		return
	}
	if !assert.NotNil(t, idx) {
		return
	}
	assert.NotEmpty(t, idx.Services)
}

func TestListServices(t *testing.T) {
	services, err := listServices()
	if !assert.Nil(t, err) {
		return
	}
	if !assert.NotEmpty(t, services) {
		return
	}
	for _, svc := range services {
		assert.NotEmpty(t, svc.ProductShort)
		assert.NotEmpty(t, svc.Operations)
	}
}

func TestGetService(t *testing.T) {
	// 存在：展示名
	svc, err := getService("IAM")
	if !assert.Nil(t, err) {
		return
	}
	assert.Equal(t, "IAM", svc.ProductShort)
	assert.NotEmpty(t, svc.Versions)

	// 存在：大小写不敏感
	_, err = getService("iam")
	assert.Nil(t, err)

	// 不存在
	_, err = getService("NotExistService")
	assert.NotNil(t, err)
}

func TestGetServiceOperations(t *testing.T) {
	// 多版本服务
	ops, versions, err := getOperations("IAM")
	if !assert.Nil(t, err) {
		return
	}
	if !assert.NotEmpty(t, ops) {
		return
	}
	assert.Len(t, versions, len(opsV2Versions(ops, versions)))
	for _, op := range ops {
		assert.NotEmpty(t, op.Name)
		assert.NotEmpty(t, op.InfoVersion)
	}
	// 不存在服务
	_, _, err = getOperations("NotExistService")
	assert.NotNil(t, err)
}

func TestGetServiceEndpoints(t *testing.T) {
	endpoints, err := getEndpoints("ECS")
	if !assert.Nil(t, err) {
		return
	}
	if !assert.NotEmpty(t, endpoints) {
		return
	}
	for _, ep := range endpoints {
		assert.NotEmpty(t, ep.RegionID)
		assert.NotEmpty(t, ep.Endpoints)
	}
	// 不存在服务
	_, err = getEndpoints("NotExistService")
	assert.NotNil(t, err)
}

func TestIsGlobal(t *testing.T) {
	assert.True(t, isGlobal("IAM"))
	assert.False(t, isGlobal("ECS"))
	assert.False(t, isGlobal("NotExistService"))
}

// opsV2Versions 从 operations 收集出现过的版本号（辅助断言用）
func opsV2Versions(ops []OperationInfo, versions []string) []string {
	seen := make(map[string]bool)
	for _, op := range ops {
		seen[op.InfoVersion] = true
	}
	out := make([]string, 0, len(versions))
	for _, v := range versions {
		if seen[v] {
			out = append(out, v)
		}
	}
	return out
}

// ---- 领域模型加载测试 ----

func TestLoadServices(t *testing.T) {
	services, err := loadServices()
	if !assert.Nil(t, err) {
		return
	}
	if !assert.NotEmpty(t, services) {
		return
	}
	for _, svc := range services {
		assert.NotEmpty(t, svc.Service.Text)
		assert.NotEmpty(t, svc.Service.Description)
		assert.NotEmpty(t, svc.Category)
	}
}

func TestLoadOperations(t *testing.T) {
	command := &model.Command{Service: "IAM"}
	operations, err := loadOperations(command)
	if !assert.Nil(t, err) {
		return
	}
	if !assert.NotEmpty(t, operations.ApiList) {
		return
	}
	assert.True(t, command.IsMultipleVersion)
	// ApiList 以展示 key（name/info_version）为键
	for key, def := range operations.ApiList {
		assert.NotEmpty(t, key)
		assert.NotEmpty(t, def.Name)
		assert.NotEmpty(t, def.Suggests)
	}
	// 不存在服务
	_, err = loadOperations(&model.Command{Service: "NotExistService"})
	assert.NotNil(t, err)
}

func TestLoadServiceEndpoints(t *testing.T) {
	command := &model.Command{Service: "ECS"}
	endpoints, err := loadServiceEndpoints(command)
	if !assert.Nil(t, err) {
		return
	}
	if !assert.NotEmpty(t, endpoints.GroupList) {
		return
	}
	for _, ep := range endpoints.GroupList {
		assert.NotEmpty(t, ep.Region)
		assert.NotEmpty(t, ep.Endpoints)
	}
	// 不存在服务
	_, err = loadServiceEndpoints(&model.Command{Service: "NotExistService"})
	assert.NotNil(t, err)
}

func TestFindOperationByKeyIndex(t *testing.T) {
	svc, err := getService("IAM")
	if !assert.Nil(t, err) {
		return
	}
	// 精确匹配命中 keyIndex
	op, err := findOperationByKey(svc, svc.Operations[0].Key)
	if !assert.Nil(t, err) {
		return
	}
	assert.Equal(t, svc.Operations[0].Key, op.Key)
}
