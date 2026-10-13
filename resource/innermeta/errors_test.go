// Copyright (c) Huawei Technologies Co., Ltd. 2026-2026. All rights reserved.
package innermeta

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetServiceErrors(t *testing.T) {
	errs, err := getErrors("ECS")
	assert.Nil(t, err)
	if !assert.NotEmpty(t, errs) {
		return
	}
	// 错误码条目含 error_code 字段
	if m, ok := errs[0].(map[string]interface{}); ok {
		assert.NotEmpty(t, m["error_code"])
	}
	// 不存在服务
	_, err = getErrors("NotExistService")
	assert.NotNil(t, err)
}
