// Package innermeta
// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package innermeta

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"path"
)

// getErrors 返回云服务错误码及解决方案（直接读取 JSON 解析），
// 数据文件：resource/innermeta/embedded/services/<Service>/errors.json
func getErrors(serviceName string) ([]interface{}, error) {
	svc, err := findService(serviceName)
	if err != nil {
		return nil, err
	}
	if svc.Name == "" {
		return nil, fmt.Errorf("云服务[%s]错误码数据缺失", serviceName)
	}
	jsonBytes, err := fs.ReadFile(root(), path.Join("services", svc.Name, "errors.json"))
	if err != nil {
		return nil, fmt.Errorf("读取云服务[%s]错误码失败: %w", serviceName, err)
	}
	var errors []interface{}
	if err := json.Unmarshal(jsonBytes, &errors); err != nil {
		return nil, fmt.Errorf("解析云服务[%s]错误码失败: %w", serviceName, err)
	}
	if len(errors) == 0 {
		return nil, fmt.Errorf("云服务[%s]错误码为空", serviceName)
	}
	return errors, nil
}
