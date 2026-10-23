// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package innermeta

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetServiceErrors(t *testing.T) {
	errs, err := getErrors("ECS")
	if err != nil {
		t.Fatal(err)
	}
	if len(errs) == 0 {
		t.Fatal("errs should not be empty")
	}
	// 错误码条目含 error_code 字段
	if m, ok := errs[0].(map[string]interface{}); ok {
		assert.NotEmpty(t, m["error_code"])
	}
	// 不存在服务
	_, err = getErrors("NotExistService")
	assert.NotNil(t, err)
}
