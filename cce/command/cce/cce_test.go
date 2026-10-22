// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package cce

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCmd(t *testing.T) {
	cmd := Cmd()

	assert.NotNil(t, cmd)
	assert.Equal(t, "CCE", cmd.Use)
	assert.Empty(t, cmd.Commands())
}
