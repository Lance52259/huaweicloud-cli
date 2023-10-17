// Package common
// Copyright (c) Huawei Technologies Co., Ltd. 2023-2023. All rights reserved.
package common

import (
	"github.com/stretchr/testify/assert"
	"hwcloudcli/util"
	"testing"
)

func TestInnerParam_GetParamName(t *testing.T) {
	param := InnerParam{Name: []string{"test"}}
	assert.Equal(t, "test", param.GetParamName())
	param.Name = []string{"test", "aa.bb", util.ParamArray}
	assert.Equal(t, "test.aa.bb.[N]", param.GetParamName())
}
