// Copyright (c) Huawei Technologies Co., Ltd. 2022-2025. All rights reserved.
package model

import (
	"github.com/stretchr/testify/assert"
	"sort"
	"testing"
)

func TestUserParamSliceLess(t *testing.T) {
	testParamCmd := ParamNames{
		[]string{"mapping", "rules", "1", "local", "1", "params", "name"},
		[]string{"mapping", "rules", "1", "local", "2", "params", "name"},
		[]string{"mapping", "rules", "1", "remote", "1", "type"},
		[]string{"test", "rules", "1", "local", "3", "params", "name"},
		[]string{"21", "rules", "1", "local", "5", "params", "name"},
		[]string{"21", "rules", "1", "local", "5", "params", "name"},
		[]string{"22", "rules", "1", "local1", "4", "params", "name"},
		[]string{"mapping1", "rules", "1", "local", "7", "params", "name"},
		[]string{"mapping", "rules", "1", "remote", "8", "params", "name"},
		[]string{"mapping", "rules", "2", "local", "6", "params", "name"},
		[]string{"mapping", "rules", "1", "local", "14", "params", "name"},
		[]string{"mapping", "rules", "3", "local", "12", "params", "1"},
		[]string{"mapping", "rules", "3", "local", "12", "params", "1", "1"},
		[]string{"mapping", "rules", "3", "local", "12", "params", "22"}}

	expected := ParamNames{
		[]string{"21", "rules", "1", "local", "5", "params", "name"},
		[]string{"21", "rules", "1", "local", "5", "params", "name"},
		[]string{"22", "rules", "1", "local1", "4", "params", "name"},
		[]string{"mapping", "rules", "1", "local", "1", "params", "name"},
		[]string{"mapping", "rules", "1", "local", "2", "params", "name"},
		[]string{"mapping", "rules", "1", "local", "14", "params", "name"},
		[]string{"mapping", "rules", "1", "remote", "1", "type"},
		[]string{"mapping", "rules", "1", "remote", "8", "params", "name"},
		[]string{"mapping", "rules", "2", "local", "6", "params", "name"},
		[]string{"mapping", "rules", "3", "local", "12", "params", "1"},
		[]string{"mapping", "rules", "3", "local", "12", "params", "1", "1"},
		[]string{"mapping", "rules", "3", "local", "12", "params", "22"},
		[]string{"mapping1", "rules", "1", "local", "7", "params", "name"},
		[]string{"test", "rules", "1", "local", "3", "params", "name"}}
	result := testParamCmd.Len()
	assert.Equal(t, 14, result)
	flag := testParamCmd.Less(2, 3)
	assert.True(t, flag)
	sort.Sort(testParamCmd)
	assert.Equal(t, expected, testParamCmd)
}
