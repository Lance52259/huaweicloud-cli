// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package innermeta

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/util"
)

// TestFindOperationByKey 验证按展示 Key 查找展开详情 JSON 条目
func TestFindOperationByKey(t *testing.T) {
	svc, err := getService("ECS")
	if err != nil {
		t.Skip("嵌入数据缺少 ECS 服务，跳过")
	}
	firstOp := svc.Operations[0]
	if firstOp.Key == "" {
		t.Skip("Operation 无 Key，跳过")
	}

	// Key 精确匹配
	op, err := findOperationByKey(svc, firstOp.Key)
	assert.Nil(t, err)
	assert.Equal(t, firstOp.Key, op.Key)

	// Key 大小写不敏感（CLI 交互模式会将输入转小写）
	op, err = findOperationByKey(svc, strings.ToLower(firstOp.Key))
	assert.Nil(t, err)
	assert.Equal(t, firstOp.Key, op.Key)

	// 不存在的 Key
	_, err = findOperationByKey(svc, "NotExistOperation")
	assert.NotNil(t, err)

	// 空服务（无 Operations）
	_, err = findOperationByKey(ServiceInfo{}, "Any")
	assert.NotNil(t, err)
}

// TestFindOperationByKey_MultiVersion 验证多版本服务必须携带版本号
func TestFindOperationByKey_MultiVersion(t *testing.T) {
	svc, err := getService("IAM")
	if err != nil {
		t.Skip("嵌入数据缺少 IAM 服务，跳过")
	}
	firstOp := svc.Operations[0]
	if firstOp.Key == "" || !strings.Contains(firstOp.Key, util.RefSeparator) {
		t.Skip("IAM 首个 Operation 非多版本 Key，跳过")
	}

	// 多版本服务未携带版本号 → 不命中
	_, err = findOperationByKey(svc, firstOp.Name)
	assert.NotNil(t, err)

	// 携带版本号命中
	op, err := findOperationByKey(svc, firstOp.Key)
	assert.Nil(t, err)
	assert.Equal(t, firstOp.Name, op.Name)
	assert.Equal(t, firstOp.InfoVersion, op.InfoVersion)
}

// TestFindOperationByKey_CaseInsensitive 验证大小写不敏感 + 版本精确匹配：
// operationId 大小写变体（如 ELB v2 的 CreateHealthmonitor）也能按 Key 命中对应版本
func TestFindOperationByKey_CaseInsensitive(t *testing.T) {
	svc := ServiceInfo{
		Name: "ELB",
		Operations: []OperationInfo{
			{Key: "CreateHealthmonitor/v2", Name: "CreateHealthmonitor", InfoVersion: "v2", CNJSON: "CreateHealthmonitor_v2.json"},
			{Key: "CreateHealthMonitor/v3", Name: "CreateHealthMonitor", InfoVersion: "v3", CNJSON: "CreateHealthMonitor_v3.json"},
		},
	}

	// 输入转小写 + v3 版本：大小写不敏感命中 v3 大写形式
	op, err := findOperationByKey(svc, "createhealthmonitor/v3")
	assert.Nil(t, err)
	assert.Equal(t, "CreateHealthMonitor", op.Name)
	assert.Equal(t, "v3", op.InfoVersion)

	// v2 版本：命中小写变体
	op, err = findOperationByKey(svc, "createhealthmonitor/v2")
	assert.Nil(t, err)
	assert.Equal(t, "CreateHealthmonitor", op.Name)
	assert.Equal(t, "v2", op.InfoVersion)
}

// TestGetApiDefinition 验证读取并反序列化 ApiDefinition 的完整链路
func TestGetApiDefinition(t *testing.T) {
	svc, err := getService("ECS")
	if err != nil {
		t.Skip("嵌入数据缺少 ECS 服务，跳过")
	}
	if len(svc.Operations) == 0 {
		t.Skip("ECS 服务无 Operation，跳过")
	}
	op := svc.Operations[0]

	// 中文数据
	apiDef, err := getApiDefinition(svc, op, false)
	assert.Nil(t, err)
	assert.NotNil(t, apiDef)
	assert.NotEmpty(t, apiDef.Request.Method)
	assert.NotEmpty(t, apiDef.Request.Path)

	// 英文数据（存在 ENJSON 时优先英文，否则回退中文）
	enDef, err := getApiDefinition(svc, op, true)
	assert.Nil(t, err)
	assert.NotNil(t, enDef)

	// 不存在的 OperationID
	_, err = getApiDefinition(svc, OperationInfo{Name: "NotExistOperation", InfoVersion: op.InfoVersion}, false)
	assert.NotNil(t, err)

	// 不存在的版本
	_, err = getApiDefinition(svc, OperationInfo{Name: op.Name, InfoVersion: "v999"}, false)
	assert.NotNil(t, err)

	// 空服务
	_, err = getApiDefinition(ServiceInfo{}, OperationInfo{Name: "Any", InfoVersion: "v1"}, false)
	assert.NotNil(t, err)
}

// TestGetApiDefinition_InvalidFile 验证数据文件缺失/损坏时返回错误
func TestGetApiDefinition_InvalidFile(t *testing.T) {
	// Name 指向的目录下无该详情文件，ReadFile 必然失败
	svc := ServiceInfo{Name: "ECS", ProductShort: "ECS", Operations: []OperationInfo{
		{Name: "OpA", InfoVersion: "v1", CNJSON: "OpA_v1.json"},
	}}
	_, err := getApiDefinition(svc, OperationInfo{Name: "OpA", InfoVersion: "v1"}, false)
	assert.NotNil(t, err)

	// CNJSON 为空时直接失败
	svc2 := ServiceInfo{Name: "ECS", ProductShort: "ECS", Operations: []OperationInfo{
		{Name: "OpA", InfoVersion: "v1", CNJSON: ""},
	}}
	_, err = getApiDefinition(svc2, OperationInfo{Name: "OpA", InfoVersion: "v1"}, false)
	assert.NotNil(t, err)
}

// TestGetApiDefinition_InvalidFileNotFound 验证读取失败路径：CNJSON 指向不存在的文件
func TestGetApiDefinition_InvalidFileNotFound(t *testing.T) {
	svc, err := getService("ECS")
	if err != nil {
		t.Skip("嵌入数据缺少 ECS 服务，跳过")
	}
	svc.Operations = []OperationInfo{
		{Name: "OpA", InfoVersion: "v1", CNJSON: "not_exist.json"},
	}
	_, err = getApiDefinition(svc, OperationInfo{Name: "OpA", InfoVersion: "v1"}, false)
	assert.NotNil(t, err)
}

// TestGetApiDefinition_FallbackLang 验证中英文互相兜底：
// 中文环境 CNJSON 为空或读取失败时回退 ENJSON；英文环境反之；
// 两者均不可用时返回错误。
func TestGetApiDefinition_FallbackLang(t *testing.T) {
	svc, err := getService("ECS")
	if err != nil {
		t.Skip("嵌入数据缺少 ECS 服务，跳过")
	}
	if len(svc.Operations) == 0 {
		t.Skip("ECS 服务无 Operation，跳过")
	}
	op := svc.Operations[0]
	if op.ENJSON == "" {
		t.Skip("ECS 首个 Operation 无英文详情，跳过")
	}

	// 中文优先：CNJSON 为空，回退英文
	svc.Operations = []OperationInfo{
		{Name: op.Name, InfoVersion: op.InfoVersion, CNJSON: "", ENJSON: op.ENJSON},
	}
	apiDef, err := getApiDefinition(svc, svc.Operations[0], false)
	assert.Nil(t, err)
	assert.NotNil(t, apiDef)

	// 中文优先：CNJSON 指向不存在的文件，回退英文
	svc.Operations = []OperationInfo{
		{Name: op.Name, InfoVersion: op.InfoVersion, CNJSON: "not_exist.json", ENJSON: op.ENJSON},
	}
	apiDef, err = getApiDefinition(svc, svc.Operations[0], false)
	assert.Nil(t, err)
	assert.NotNil(t, apiDef)

	// 英文优先：ENJSON 指向不存在的文件，回退中文
	svc.Operations = []OperationInfo{
		{Name: op.Name, InfoVersion: op.InfoVersion, CNJSON: op.CNJSON, ENJSON: "not_exist.json"},
	}
	apiDef, err = getApiDefinition(svc, svc.Operations[0], true)
	assert.Nil(t, err)
	assert.NotNil(t, apiDef)

	// 两者均不可用：CNJSON 为空、ENJSON 指向不存在的文件
	svc.Operations = []OperationInfo{
		{Name: op.Name, InfoVersion: op.InfoVersion, CNJSON: "", ENJSON: "not_exist.json"},
	}
	_, err = getApiDefinition(svc, svc.Operations[0], false)
	assert.NotNil(t, err)
}
