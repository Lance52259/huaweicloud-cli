// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package innermeta

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/model"
)

func TestLoadServiceIndex(t *testing.T) {
	idx, err := loadServiceIndex()
	if err != nil {
		t.Fatal(err)
	}
	if idx == nil {
		t.Fatal("idx should not be nil")
	}
	assert.NotEmpty(t, idx.Services)
}

func TestListServices(t *testing.T) {
	services, err := listServices()
	if err != nil {
		t.Fatal(err)
	}
	if len(services) == 0 {
		t.Fatal("services should not be empty")
	}
	for _, svc := range services {
		assert.NotEmpty(t, svc.ProductShort)
		assert.NotEmpty(t, svc.Operations)
	}
}

func TestGetService(t *testing.T) {
	// 存在：展示名
	svc, err := getService("IAM")
	if err != nil {
		t.Fatal(err)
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
	if err != nil {
		t.Fatal(err)
	}
	if len(ops) == 0 {
		t.Fatal("ops should not be empty")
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
	if err != nil {
		t.Fatal(err)
	}
	if len(endpoints) == 0 {
		t.Fatal("endpoints should not be empty")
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
	if err != nil {
		t.Fatal(err)
	}
	if len(services) == 0 {
		t.Fatal("services should not be empty")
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
	if err != nil {
		t.Fatal(err)
	}
	if len(operations.ApiList) == 0 {
		t.Fatal("operations.ApiList should not be empty")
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
	// 不存在服务
	_, err = loadServiceEndpoints(&model.Command{Service: "NotExistService"})
	assert.NotNil(t, err)
}

func TestFindOperationByKeyIndex(t *testing.T) {
	svc, err := getService("IAM")
	if err != nil {
		t.Fatal(err)
	}
	// 精确匹配命中 keyIndex
	op, err := findOperationByKey(svc, svc.Operations[0].Key)
	if err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, svc.Operations[0].Key, op.Key)
}
