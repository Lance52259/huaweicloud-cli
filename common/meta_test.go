// Copyright (c) 2026 Huawei Technologies Co., Ltd.
package common

import (
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"

	"hwcloudcli/util"
)

func TestSetDefaultPath(t *testing.T) {
	err := SetCliNameAndDefaultPath()
	assert.Nil(t, err)
	assert.Contains(t, GetLogPath(), filepath.Join(util.Separator+util.CliShortName, "log"))
}

func TestSetDefaultNonRootPath(t *testing.T) {
	err := SetCliNameAndDefaultPath()
	assert.Nil(t, err)
	assert.Contains(t, GetLogPath(), filepath.Join(util.Separator+util.CliShortName, logPathName))
}

func TestGetMetadataPath(t *testing.T) {
	err := SetCliNameAndDefaultPath()
	if err != nil {
		t.Fatalf("SetCliNameAndDefaultPath failed: %v", err)
	}
	result := GetMetadataPath()
	assert.NotEmpty(t, result)
	assert.Contains(t, result, MetaOrigin)
}

func TestGetParamName(t *testing.T) {
	ip := InnerParam{Name: []string{"vpc", "name"}}
	result := ip.GetParamName()
	assert.Equal(t, "vpc"+util.Separator+"name", result)

	ip2 := InnerParam{Name: []string{"singleParam"}}
	assert.Equal(t, "singleParam", ip2.GetParamName())

	ip3 := InnerParam{Name: []string{}}
	assert.Equal(t, util.NullString, ip3.GetParamName())
}
