// Package innermeta
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package innermeta

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"hwcloudcli/model"
	"hwcloudcli/util"
)

// ---- 完全展开的 ApiDefinition JSON 读取 ----
// 数据文件：resource/innermeta/embedded/services/<Service>/<op>_<version>[_en].json

// getApiDefinition 直接消费转换期预计算的 OperationInfo，读取其展开详情 JSON 文件，
// 反序列化为 ApiDefinition。
// enPreferred 为 true 且存在英文 JSON 时优先使用英文；优先语言缺失或读取失败时自动回退到另一语言。
func getApiDefinition(svc ServiceInfo, op OperationInfo, enPreferred bool) (*model.ApiDefinition, error) {
	preferred := op.CNJSON
	fallback := op.ENJSON
	if enPreferred {
		preferred, fallback = op.ENJSON, op.CNJSON
	}
	if preferred != "" {
		if apiDef, err := readApiDefinition(svc, preferred); err == nil {
			return apiDef, nil
		}
	}
	if fallback != "" {
		if apiDef, err := readApiDefinition(svc, fallback); err == nil {
			return apiDef, nil
		}
	}
	return nil, fmt.Errorf("云服务[%s]操作[%s]详情数据缺失", svc.Name, op.Key)
}

// findOperationByKey 按展示 Key 查找 Operation（Key 与 CLI operations 列表展示格式一致：
// 多版本 name/info_version、单版本 name），精确匹配通过 keyIndex O(1) 命中，
// 大小写不敏感兜底遍历——CLI 交互模式会将用户输入转小写（cli/autocomplete.go）。
// 多版本服务必须携带版本号（未携带视为缺失版本，不命中）。
func findOperationByKey(svc ServiceInfo, key string) (OperationInfo, error) {
	_, version := splitOperationKey(key)
	// 多版本服务必须携带版本号（与 CLI 展示格式一致）
	if svc.IsMultiVersion && version == "" {
		return OperationInfo{}, fmt.Errorf("云服务[%s]为多版本服务，操作必须携带版本号（如 %s/v1）", svc.Name, key)
	}
	if idx, ok := svc.keyIndex[key]; ok {
		return svc.Operations[idx], nil
	}
	for i := range svc.Operations {
		if strings.EqualFold(svc.Operations[i].Key, key) {
			return svc.Operations[i], nil
		}
	}
	return OperationInfo{}, fmt.Errorf("云服务[%s]无操作[%s]", svc.Name, key)
}

// splitOperationKey 拆分展示 Key 为 OperationID 与版本（如 "AddBlackWhiteIpList/v1" -> AddBlackWhiteIpList, v1）
func splitOperationKey(key string) (name, version string) {
	if idx := strings.Index(key, util.RefSeparator); idx >= 0 {
		return key[:idx], key[idx+len(util.RefSeparator):]
	}
	return key, ""
}

// readApiDefinition 读取并反序列化指定 Operation 的展开详情 JSON 文件
func readApiDefinition(svc ServiceInfo, fileName string) (*model.ApiDefinition, error) {
	jsonBytes, err := fs.ReadFile(root(), path.Join("services", svc.Name, fileName))
	if err != nil {
		return nil, fmt.Errorf("读取云服务[%s]操作详情[%s]失败: %w", svc.Name, fileName, err)
	}
	var apiDef model.ApiDefinition
	if err := json.Unmarshal(jsonBytes, &apiDef); err != nil {
		return nil, fmt.Errorf("解析云服务[%s]操作详情[%s]失败: %w", svc.Name, fileName, err)
	}
	return &apiDef, nil
}
